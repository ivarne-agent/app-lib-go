package app

import (
	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
)

// Task is the registration point for the hooks of one task, from [App.Task]. A task hook reaches all data of the
// instance through an accessor or mutator, so it can work across data elements; use [App.OnDataWrite] for work on
// one document.
type Task struct {
	id       string
	h        *hooks
	site     site
	write    []taskWriteReg
	validate []taskValidateReg
}

type taskWriteReg struct {
	fn   TaskDataWriteFunc
	site site
}

type taskValidateReg struct {
	fn       TaskValidateFunc
	site     site
	filtered bool                // OnChangeOfData was given
	relevant map[string][]string // OnChangeOfData: the paths of each data type a change must touch
}

// ID returns the task id.
func (t *Task) ID() string { return t.id }

// OnDataWrite registers a task hook: fn runs once per request that wrote data while the instance is in the task,
// after the data type hooks, and sees what they wrote. It receives a mutator for all data of the instance and the
// changes of the request. Documents are changed in place, and what the hook adds or removes is saved after the last hook.
// Hooks of a task run in registration order. A returned error aborts the request.
func (t *Task) OnDataWrite(fn TaskDataWriteFunc) {
	s := callerSite()
	t.h.register(s, "Task("+t.id+").OnDataWrite", func() {
		if fn == nil {
			t.h.fail(s, "Task(%q).OnDataWrite: fn is nil", t.id)
			return
		}
		t.write = append(t.write, taskWriteReg{fn, s})
	})
}

// Validate registers a task validator: fn runs when the data of the task is validated and gets a read-only accessor
// for all data of the instance, so it can return issues that span data elements, attachments included. Return the
// data element an issue is about with validation.Issue.OnElement. Use [OnChangeOfData] to skip the validator
// in incremental validation when the data it reads did not change.
func (t *Task) Validate(fn TaskValidateFunc, opts ...TaskValidateOption) {
	s := callerSite()
	t.h.register(s, "Task("+t.id+").Validate", func() {
		if fn == nil {
			t.h.fail(s, "Task(%q).Validate: fn is nil", t.id)
			return
		}
		r := taskValidateReg{fn: fn, site: s}
		for _, o := range opts {
			o(&r)
		}
		t.validate = append(t.validate, r)
	})
}

// Changes describes what the request changed, for a task hook.
type Changes struct {
	elements []Change
}

// Change is the change of one data element.
type Change struct {
	DataElement instance.DataElement
	DataType    string
	// Created is true for a data element that did not exist before the request; every path counts as touched.
	Created bool
	// Deleted is true for a data element the request deletes, such as an attachment the user removed. The element
	// is not in DataElements; its content is still readable through Previous.
	Deleted bool
	// Binary is true for a data element without form data (an attachment): it was uploaded (Created), deleted
	// (Deleted) or got new tags (neither). It has no Paths; [Changes.Touched] with an empty path reports it.
	Binary bool
	// Paths are the paths that differ from the state before the request, see [formdata.ChangedPaths].
	Paths []formdata.Path
}

// Elements lists the changed data elements, in the order of the request.
func (c Changes) Elements() []Change { return c.elements }

// Any reports whether any data element changed.
func (c Changes) Any() bool {
	for _, e := range c.elements {
		if e.Created || e.Deleted || e.Binary || len(e.Paths) > 0 {
			return true
		}
	}
	return false
}

// Touched reports whether path, or anything below or above it, changed in a data element of dataType. path is in
// either syntax; a row index is optional: "vedlegg.antall" asks about the field in any row of vedlegg,
// "vedlegg[1].antall" about row 1. A path that does not parse is never touched. An empty path asks whether the
// data element changed at all, which includes an attachment that was uploaded, deleted or retagged. A created or
// deleted element counts as touched at every path.
func (c Changes) Touched(dataType, path string) bool {
	for _, e := range c.elements {
		if e.DataType != dataType {
			continue
		}
		if e.Created || e.Deleted || touches(e.Paths, path) || (e.Binary && path == "") {
			return true
		}
	}
	return false
}

// touches reports whether any changed path is the same as, below or above the path asked about.
func touches(changed []formdata.Path, path string) bool {
	if path == "" {
		return len(changed) > 0
	}
	q, err := formdata.Parse(path)
	if err != nil {
		return false
	}
	for _, c := range changed {
		if q.Overlaps(c) {
			return true
		}
	}
	return false
}
