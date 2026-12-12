package app

import (
	"context"
	"fmt"
	"slices"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/validation"
)

var _ api.DataHooks = (*hooks)(nil)

func hookErr(kind string, s site, err error) error {
	return &HookError{Kind: kind, Site: s.String(), Err: err}
}

// Instantiated runs the instantiation hooks for the documents that w.Changed lists as created (Previous is nil),
// and returns what the hooks did besides changing those documents.
func (h *hooks) Instantiated(ctx context.Context, w api.DataWork) (api.DataOutcome, error) {
	h.seal()
	if len(h.instantiate) == 0 {
		return api.DataOutcome{}, ctx.Err()
	}
	u := newUnit(w, false)
	for _, r := range h.instantiate {
		if err := ctx.Err(); err != nil {
			return api.DataOutcome{}, err
		}
		in := &Instantiation{Data: mutator{u}}
		for _, c := range u.w.Changed { // with the ids the unit assigned
			if c.Previous == nil {
				in.Created = append(in.Created, CreatedData{c.DataElement, c.DataType, c.Current})
			}
		}
		if err := r.fn(ctx, in); err != nil {
			return api.DataOutcome{}, hookErr("OnInstantiate", r.site, err)
		}
	}
	return u.outcome(), nil
}

// DataWritten runs the data type hooks for each changed data element, then the hooks of the current task. The
// documents in w.Changed are changed in place; the rest of what the hooks did is returned.
func (h *hooks) DataWritten(ctx context.Context, w api.DataWork) (api.DataOutcome, error) {
	h.seal()
	for _, c := range w.Changed {
		if c.Previous == nil { // like IDataProcessor in .NET, not run for created data elements
			continue
		}
		for _, r := range h.dataWrite[c.DataType] {
			if err := ctx.Err(); err != nil {
				return api.DataOutcome{}, err
			}
			dw := &DataWrite{Instance: w.Instance, DataElement: c.DataElement, DataType: c.DataType, TaskID: w.TaskID,
				Language: w.Language, Data: c.Current, Previous: c.Previous}
			if err := r.fn(ctx, dw); err != nil {
				return api.DataOutcome{}, hookErr(fmt.Sprintf("OnDataWrite(%q)", c.DataType), r.site, err)
			}
		}
	}
	t := h.tasks[w.TaskID]
	if t == nil || len(t.write) == 0 {
		return api.DataOutcome{}, ctx.Err()
	}
	u := newUnit(w, false)
	for _, r := range t.write {
		if err := ctx.Err(); err != nil {
			return api.DataOutcome{}, err
		}
		if err := r.fn(ctx, mutator{u}, u.changes()); err != nil {
			return api.DataOutcome{}, hookErr(fmt.Sprintf("Task(%q).OnDataWrite", t.id), r.site, err)
		}
	}
	return u.outcome(), nil
}

// changes describes the request's changes against the current state of the documents, so a hook sees what the
// hooks before it wrote.
func (u *unit) changes() Changes {
	var c Changes
	for _, cd := range u.w.Changed {
		ch := Change{DataElement: cd.DataElement, DataType: cd.DataType, Created: cd.Previous == nil}
		if cd.Previous != nil {
			ch.Paths = formdata.ChangedPaths(cd.Previous, cd.Current)
		}
		c.elements = append(c.elements, ch)
	}
	for _, e := range u.w.Elements {
		c.elements = append(c.elements, Change{DataElement: e.DataElement, DataType: e.DataType, Binary: true,
			Created: e.Kind == api.ElementCreated, Deleted: e.Kind == api.ElementDeleted})
	}
	return c
}

// RunValidators runs the data type validators and the validators of the current task and returns their issues.
//
// With len(w.Changed) == 0 it validates everything: data type validators run for every form data element of
// their type in the instance, and every task validator runs. With changes it validates incrementally: data type
// validators run for the changed elements, a validator that has an [OnChangeOf] option runs only when one of its
// paths changed. Each issue gets the data element of its validator and a source naming the validator.
func (h *hooks) RunValidators(ctx context.Context, w api.DataWork) ([]validation.Issue, error) {
	run, err := h.Validate(ctx, w, nil)
	return run.Issues, err
}

// Validate is RunValidators with the sources of the validators that ran, in the order they ran. An incremental
// response needs them: the frontend replaces its issues of every source the response names, so a validator that ran
// and found nothing must be named, and one that did not run must not. A validator whose source wants rejects is
// skipped before it runs, as ValidationService removes ignored validators (nil wants every source).
func (h *hooks) Validate(ctx context.Context, w api.DataWork, wants func(source string) bool) (api.ValidatorRun, error) {
	issues, ran, err := h.runValidators(ctx, w, wants)
	if err != nil {
		return api.ValidatorRun{}, err
	}
	return api.ValidatorRun{Sources: ran, Issues: issues}, nil
}

func (h *hooks) runValidators(ctx context.Context, w api.DataWork, wants func(string) bool) ([]validation.Issue, []string, error) {
	h.seal()
	wanted := func(source string) bool { return wants == nil || wants(source) }
	u := newUnit(w, true)
	// An upload, delete or tag change is incremental too: the validators of form data that did not change do not
	// run (in .NET HasRelevantChanges says no for them).
	incremental := w.Incremental()
	changed := map[string]api.ChangedData{}
	for _, c := range w.Changed {
		changed[c.DataElement.ID] = c
	}
	var issues []validation.Issue
	var ran []string
	mark := func(source string) string {
		if !slices.Contains(ran, source) {
			ran = append(ran, source)
		}
		return source
	}

	for _, el := range u.DataElements() {
		regs := h.dataValidate[el.DataType]
		if len(regs) == 0 || (incremental && changed[el.ID].Current == nil) {
			continue
		}
		source := func(n int) string { return fmt.Sprintf("data-%s-%d", el.DataType, n+1) }
		anyWanted := false
		for n := range regs {
			anyWanted = anyWanted || wanted(source(n))
		}
		if !anyWanted {
			continue
		}
		var prev *formdata.Document
		if incremental {
			prev = changed[el.ID].Previous
		}
		doc, err := u.FormData(ctx, el.ID)
		if err != nil {
			return nil, nil, err
		}
		// What the request changed, found once for all validators of the element and before any of them runs.
		var changedPaths []formdata.Path
		if incremental && prev != nil {
			changedPaths = formdata.ChangedPaths(prev, doc)
		}
		for n, r := range regs {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			if !wanted(source(n)) || incremental && r.filtered && prev != nil && !touchesAny(changedPaths, r.paths) {
				continue
			}
			var prevCopy *formdata.Document // validators cannot change the Previous of the handler
			if prev != nil {
				prevCopy = prev.Clone()
			}
			v := &DataValidation{Instance: w.Instance, DataElement: el, DataType: el.DataType, TaskID: w.TaskID,
				Language: w.Language, Data: doc, Previous: prevCopy}
			got, err := r.fn(ctx, v)
			if err != nil {
				return nil, nil, hookErr(fmt.Sprintf("Validate(%q)", el.DataType), r.site, err)
			}
			issues = appendIssues(issues, got, el.ID, mark(source(n)), func(id string) *formdata.Document {
				if id == el.ID {
					return doc
				}
				return nil
			})
		}
	}

	t := h.tasks[w.TaskID]
	if t == nil {
		return issues, ran, ctx.Err()
	}
	var ch Changes
	if incremental {
		ch = u.changes()
	}
	for n, r := range t.validate {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		source := fmt.Sprintf("task-%s-%d", t.id, n+1)
		if !wanted(source) || incremental && r.filtered && !taskRelevant(ch, r.relevant) {
			continue
		}
		got, err := r.fn(ctx, u)
		if err != nil {
			return nil, nil, hookErr(fmt.Sprintf("Task(%q).Validate", t.id), r.site, err)
		}
		issues = appendIssues(issues, got, "", mark(source), func(id string) *formdata.Document {
			doc, _ := u.FormData(ctx, id) // an element that cannot be read leaves the path as written
			return doc
		})
	}
	return issues, ran, nil
}

func taskRelevant(ch Changes, relevant map[string][]string) bool {
	for dt, paths := range relevant {
		if len(paths) == 0 && ch.Touched(dt, "") {
			return true
		}
		for _, p := range paths {
			if ch.Touched(dt, p) {
				return true
			}
		}
	}
	return false
}

func touchesAny(changed []formdata.Path, paths []string) bool {
	for _, p := range paths {
		if touches(changed, p) {
			return true
		}
	}
	return len(paths) == 0 && len(changed) > 0
}

// appendIssues adds the issues of one validator. An issue gets elementID when it names no data element, and
// source. A JSON Pointer that cannot be turned into a dotted path without the data (a number-like token) is
// resolved against the document of the issue's data element, docOf; when that is not possible it is left as written.
func appendIssues(all, got []validation.Issue, elementID, source string, docOf func(id string) *formdata.Document) []validation.Issue {
	for _, i := range got {
		if i.DataElementID == "" {
			i.DataElementID = elementID
		}
		i.Source = source
		if i.NeedsResolve() {
			if doc := docOf(i.DataElementID); doc != nil {
				if p, err := doc.Resolve(i.Field); err == nil {
					if d, err := p.Dotted(); err == nil {
						i.Field = d
					}
				}
			}
		}
		all = append(all, i)
	}
	return all
}
