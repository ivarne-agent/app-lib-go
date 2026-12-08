package app

import (
	"context"
	"errors"
	"fmt"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/validation"
)

// ErrOutcomeNotSupported is returned by the api.DataHooks methods when hooks added, removed or loaded-and-changed
// data that the handler cannot save yet; the handler must use RunInstantiation and RunDataWrite for that.
var ErrOutcomeNotSupported = errors.New("hooks changed data that this handler does not save")

var _ api.DataHooks = (*hooks)(nil)

// Instantiated implements api.DataHooks. It fails with [ErrOutcomeNotSupported] when the hooks did more than
// change the documents in w in place, because that part of the result is lost through this interface.
func (h *hooks) Instantiated(ctx context.Context, w api.DataWork) error {
	o, err := h.RunInstantiation(ctx, w, nil)
	return noLoss(o, err)
}

// DataWritten implements api.DataHooks, with the same limit as Instantiated.
func (h *hooks) DataWritten(ctx context.Context, w api.DataWork) error {
	o, err := h.RunDataWrite(ctx, w)
	return noLoss(o, err)
}

func noLoss(o DataOutcome, err error) error {
	if err == nil && !o.Empty() {
		return ErrOutcomeNotSupported
	}
	return err
}

func hookErr(kind string, s site, err error) error {
	return &HookError{Kind: kind, Site: s.String(), Err: err}
}

// RunInstantiation runs the instantiation hooks for the documents that w.Changed lists as created (Previous is
// nil), and returns what the hooks did besides changing those documents. prefill may be nil.
func (h *hooks) RunInstantiation(ctx context.Context, w api.DataWork, prefill map[string]string) (DataOutcome, error) {
	if len(h.instantiate) == 0 {
		return DataOutcome{}, ctx.Err()
	}
	u := newUnit(w, false)
	for _, r := range h.instantiate {
		if err := ctx.Err(); err != nil {
			return DataOutcome{}, err
		}
		in := &Instantiation{Data: mutator{u}, Prefill: prefill}
		for _, c := range w.Changed {
			if c.Previous == nil {
				in.Created = append(in.Created, CreatedData{c.DataElement, c.DataType, c.Current})
			}
		}
		if err := r.fn(ctx, in); err != nil {
			return DataOutcome{}, hookErr("OnInstantiate", r.site, err)
		}
	}
	return u.outcome(), nil
}

// RunDataWrite runs the data type hooks for each changed data element, then the hooks of the current task. The
// documents in w.Changed are changed in place; the rest of what the hooks did is returned.
func (h *hooks) RunDataWrite(ctx context.Context, w api.DataWork) (DataOutcome, error) {
	for _, c := range w.Changed {
		if c.Previous == nil { // like IDataProcessor in .NET, not run for created data elements
			continue
		}
		for _, r := range h.dataWrite[c.DataType] {
			if err := ctx.Err(); err != nil {
				return DataOutcome{}, err
			}
			dw := &DataWrite{Instance: w.Instance, DataElement: c.DataElement, DataType: c.DataType, TaskID: w.TaskID,
				Language: w.Language, Data: c.Current, Previous: c.Previous}
			if err := r.fn(ctx, dw); err != nil {
				return DataOutcome{}, hookErr(fmt.Sprintf("OnDataWrite(%q)", c.DataType), r.site, err)
			}
		}
	}
	t := h.tasks[w.TaskID]
	if t == nil || len(t.write) == 0 {
		return DataOutcome{}, ctx.Err()
	}
	u := newUnit(w, false)
	for _, r := range t.write {
		if err := ctx.Err(); err != nil {
			return DataOutcome{}, err
		}
		if err := r.fn(ctx, mutator{u}, u.changes()); err != nil {
			return DataOutcome{}, hookErr(fmt.Sprintf("Task(%q).OnDataWrite", t.id), r.site, err)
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
	return c
}

// RunValidators runs the data type validators and the validators of the current task and returns their issues.
//
// With len(w.Changed) == 0 it validates everything: data type validators run for every form data element of
// their type in the instance, and every task validator runs. With changes it validates incrementally: data type
// validators run for the changed elements, a validator that has an [OnChangeOf] option runs only when one of its
// paths changed. Each issue gets the data element of its validator and a source naming the validator.
func (h *hooks) RunValidators(ctx context.Context, w api.DataWork) ([]validation.Issue, error) {
	u := newUnit(w, true)
	incremental := len(w.Changed) > 0
	changed := map[string]api.ChangedData{}
	for _, c := range w.Changed {
		changed[c.DataElement.ID] = c
	}
	var issues []validation.Issue

	for _, el := range u.DataElements() {
		regs := h.dataValidate[el.DataType]
		if len(regs) == 0 || (incremental && changed[el.ID].Current == nil) {
			continue
		}
		var prev *formdata.Document
		if incremental {
			prev = changed[el.ID].Previous
		}
		for n, r := range regs {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			doc, err := u.FormData(ctx, el.ID)
			if err != nil {
				return nil, err
			}
			if incremental && r.opts.set && prev != nil && !touchesAny(formdata.ChangedPaths(prev, doc), r.opts.relevant[""]) {
				continue
			}
			v := &DataValidation{Instance: w.Instance, DataElement: el, DataType: el.DataType, TaskID: w.TaskID,
				Language: w.Language, Data: doc, Previous: prev}
			got, err := r.fn(ctx, v)
			if err != nil {
				return nil, hookErr(fmt.Sprintf("Validate(%q)", el.DataType), r.site, err)
			}
			issues = appendIssues(issues, got, el.ID, fmt.Sprintf("data-%s-%d", el.DataType, n+1))
		}
	}

	t := h.tasks[w.TaskID]
	if t == nil {
		return issues, ctx.Err()
	}
	var ch Changes
	if incremental {
		ch = u.changes()
	}
	for n, r := range t.validate {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if incremental && r.opts.set && !taskRelevant(ch, r.opts.relevant) {
			continue
		}
		got, err := r.fn(ctx, u)
		if err != nil {
			return nil, hookErr(fmt.Sprintf("Task(%q).Validate", t.id), r.site, err)
		}
		issues = appendIssues(issues, got, "", fmt.Sprintf("task-%s-%d", t.id, n+1))
	}
	return issues, nil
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

func appendIssues(all, got []validation.Issue, elementID, source string) []validation.Issue {
	for _, i := range got {
		if i.DataElementID == "" {
			i.DataElementID = elementID
		}
		i.Source = source
		all = append(all, i)
	}
	return all
}
