package app

import (
	"strconv"
	"strings"
	"unicode"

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
	fn   TaskValidateFunc
	opts validatorOpts
	site site
}

// ID returns the task id.
func (t *Task) ID() string { return t.id }

// OnDataWrite registers a task hook: fn runs once per request that wrote data while the instance is in the task,
// after the data type hooks, and sees what they wrote. It receives a mutator for all data of the instance and the
// changes of the request. Documents are changed in place, and what the hook adds or removes is saved after the last hook.
// Hooks of a task run in registration order. A returned error aborts the request.
func (t *Task) OnDataWrite(fn TaskDataWriteFunc) {
	s := callerSite(1)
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
func (t *Task) Validate(fn TaskValidateFunc, opts ...ValidateOption) {
	s := callerSite(1)
	t.h.register(s, "Task("+t.id+").Validate", func() {
		if fn == nil {
			t.h.fail(s, "Task(%q).Validate: fn is nil", t.id)
			return
		}
		t.validate = append(t.validate, taskValidateReg{fn, buildOpts(opts), s})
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
	// Paths are the paths that differ from the state before the request, see [formdata.ChangedPaths].
	Paths []formdata.Path
}

// Elements lists the changed data elements, in the order of the request.
func (c Changes) Elements() []Change { return c.elements }

// Any reports whether any data element changed.
func (c Changes) Any() bool {
	for _, e := range c.elements {
		if e.Created || len(e.Paths) > 0 {
			return true
		}
	}
	return false
}

// Touched reports whether path, or anything below or above it, changed in a data element of dataType. path is in
// either syntax; a row index is optional: "vedlegg.antall" asks about the field in any row of vedlegg,
// "vedlegg[1].antall" about row 1. A path that does not parse is never touched. An empty path asks whether the
// data element changed at all.
func (c Changes) Touched(dataType, path string) bool {
	for _, e := range c.elements {
		if e.DataType == dataType && (e.Created || touches(e.Paths, path)) {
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
	qt := tokens(q)
	for _, c := range changed {
		if related(qt, tokens(c)) {
			return true
		}
	}
	return false
}

func tokens(p formdata.Path) []string {
	if p.IsRoot() {
		return nil
	}
	return strings.Split(p.Pointer()[1:], "/")
}

func isIndex(tok string) bool {
	if tok == "" {
		return false
	}
	_, err := strconv.Atoi(tok)
	return err == nil && !strings.ContainsFunc(tok, func(r rune) bool { return !unicode.IsDigit(r) })
}

// related walks both token lists; a query without a row index matches a changed path with one.
func related(q, c []string) bool {
	i, j := 0, 0
	for i < len(q) && j < len(c) {
		switch {
		case q[i] == c[j]:
			i++
			j++
		case isIndex(c[j]) && !isIndex(q[i]):
			j++
		default:
			return false
		}
	}
	return true
}
