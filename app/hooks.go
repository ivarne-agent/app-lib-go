package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/validation"
)

// DataWriteFunc is a data type hook that runs after a user's change to a data element, before it is saved. It
// may change w.Data in place. A returned error aborts the request.
type DataWriteFunc func(ctx context.Context, w *DataWrite) error

// DataValidateFunc is a data type validator for one data element.
type DataValidateFunc func(ctx context.Context, v *DataValidation) ([]validation.Issue, error)

// TaskDataWriteFunc is a task hook that runs once per request that wrote data while the instance is in the task.
type TaskDataWriteFunc func(ctx context.Context, data DataMutator, changes Changes) error

// TaskValidateFunc is a task validator over all data of the task.
type TaskValidateFunc func(ctx context.Context, data DataAccessor) ([]validation.Issue, error)

// InstantiateFunc is an instantiation hook; see [App.OnInstantiate].
type InstantiateFunc func(ctx context.Context, in *Instantiation) error

// DataWrite is what a data type hook receives: the data element a request changed, the document as it is now and
// as it was before the request.
type DataWrite struct {
	Instance    *instance.Instance
	DataElement instance.DataElement
	DataType    string
	TaskID      string
	Language    string
	// Data is the document after the change, including what earlier hooks wrote. Change it in place.
	Data *formdata.Document
	// Previous is the document before the request. Do not change it.
	Previous *formdata.Document
}

// ChangedPaths returns the paths where Data differs from Previous now, including what hooks before this one wrote.
func (w *DataWrite) ChangedPaths() []formdata.Path { return formdata.ChangedPaths(w.Previous, w.Data) }

// Changed reports whether path, or anything below or above it, differs from Previous. path is in either syntax;
// a row index is optional: "varer.pris" asks about the field in any row, "varer[1].pris" about row 1. A path
// that does not parse is never changed.
func (w *DataWrite) Changed(path string) bool { return touches(w.ChangedPaths(), path) }

// DataValidation is what a data type validator receives: one data element of the instance.
type DataValidation struct {
	Instance    *instance.Instance
	DataElement instance.DataElement
	DataType    string
	TaskID      string
	Language    string
	// Data is a private copy of the document: setting a value changes the copy, not the stored data.
	Data *formdata.Document
	// Previous is the document before the request, or nil when validating all data and not a change.
	Previous *formdata.Document
}

// Changed reports whether path differs from Previous, as [DataWrite.Changed]. When there is no Previous, every path
// counts as changed.
func (v *DataValidation) Changed(path string) bool {
	return v.Previous == nil || touches(formdata.ChangedPaths(v.Previous, v.Data), path)
}

// Instantiation is what an instantiation hook receives.
type Instantiation struct {
	// Data reaches all data of the instance, and can add data elements.
	Data DataMutator
	// Created are the form data elements the runtime created for the task, with their initial (prefilled)
	// documents. Change the documents in place.
	Created []CreatedData
	// Prefill is the prefill the client sent when it started the instance, by data model path. It is nil when
	// the handler does not pass it on.
	Prefill map[string]string
}

// CreatedData is a form data element created at instantiation.
type CreatedData struct {
	DataElement instance.DataElement
	DataType    string
	Data        *formdata.Document
}

// ValidateOption narrows when a validator needs to run for a change.
type ValidateOption func(*validatorOpts)

type validatorOpts struct {
	// relevant, when set, are the data types and paths a change must touch for an incremental run.
	relevant map[string][]string
	set      bool
}

// OnChangeOf makes a data type validator run in an incremental validation only when one of paths changed in the
// document. Without the option it runs every time.
func OnChangeOf(paths ...string) ValidateOption {
	return func(o *validatorOpts) { o.set, o.relevant = true, map[string][]string{"": paths} }
}

// OnChangeOfData is [OnChangeOf] for a task validator: it runs in an incremental validation only when one of
// paths changed in a data element of dataType. Use it more than once to name several data types.
func OnChangeOfData(dataType string, paths ...string) ValidateOption {
	return func(o *validatorOpts) {
		if o.relevant == nil {
			o.relevant = map[string][]string{}
		}
		o.set = true
		o.relevant[dataType] = append(o.relevant[dataType], paths...)
	}
}

func buildOpts(opts []ValidateOption) validatorOpts {
	var o validatorOpts
	for _, f := range opts {
		f(&o)
	}
	return o
}

// site is where a hook was registered.
type site struct {
	file string
	line int
}

func (s site) String() string { return fmt.Sprintf("%s:%d", filepath.Base(s.file), s.line) }

// callerSite returns the site that called an exported registration method; skip counts the frames above it.
func callerSite(skip int) site {
	_, file, line, _ := runtime.Caller(skip + 1)
	return site{file, line}
}

type dataWriteReg struct {
	fn   DataWriteFunc
	site site
}

type dataValidateReg struct {
	fn   DataValidateFunc
	opts validatorOpts
	site site
}

type instantiateReg struct {
	fn   InstantiateFunc
	site site
}

// hooks is the registry of an app. The zero value is ready to use. Registration is for startup, before the app
// serves; the registry is not safe for registering while requests run.
type hooks struct {
	dataWrite    map[string][]dataWriteReg
	dataValidate map[string][]dataValidateReg
	instantiate  []instantiateReg
	tasks        map[string]*Task
	taskOrder    []string
	errs         []error // registration mistakes, reported by the startup check
}

// registries holds the registry of every App until the App struct gets a field for it (docs/m1-hooks-notes.md).
var (
	registriesMu sync.Mutex
	registries   = map[*App]*hooks{}
)

// registry returns the hook registry of the app, creating it on first use.
func (a *App) registry() *hooks {
	registriesMu.Lock()
	defer registriesMu.Unlock()
	h := registries[a]
	if h == nil {
		h = &hooks{}
		registries[a] = h
	}
	return h
}

func (h *hooks) fail(s site, format string, args ...any) {
	h.errs = append(h.errs, fmt.Errorf("%s: %s", s, fmt.Sprintf(format, args...)))
}

// OnDataWrite registers a data type hook: fn runs after a user's change to a data element of dataType, once
// per changed element, before the change is saved. Use it for simple work on one document, such as calculating a
// field from others. Hooks of a data type run in registration order, and before the task hooks of the task that
// holds the data type, which therefore see what they wrote. A data type may have several hooks.
//
// The data type must exist in the application metadata and have appLogic; this is checked at startup.
// A returned error aborts the request; it is logged and the user sees a server error, so return an error only for
// failure, not for invalid input, which is a validator's job.
func (a *App) OnDataWrite(dataType string, fn DataWriteFunc) {
	h, s := a.registry(), callerSite(1)
	if fn == nil {
		h.fail(s, "OnDataWrite(%q): fn is nil", dataType)
		return
	}
	if h.dataWrite == nil {
		h.dataWrite = map[string][]dataWriteReg{}
	}
	h.dataWrite[dataType] = append(h.dataWrite[dataType], dataWriteReg{fn, s})
}

// Validate registers a data type validator: fn runs for each data element of dataType when the task's data is
// validated, and returns the issues it finds. The document in v is a copy, validators cannot change data. Use
// [OnChangeOf] to skip the validator in incremental validation when the fields it reads did not change.
//
// The data type must exist in the application metadata and have appLogic; this is checked at startup.
func (a *App) Validate(dataType string, fn DataValidateFunc, opts ...ValidateOption) {
	h, s := a.registry(), callerSite(1)
	if fn == nil {
		h.fail(s, "Validate(%q): fn is nil", dataType)
		return
	}
	if h.dataValidate == nil {
		h.dataValidate = map[string][]dataValidateReg{}
	}
	h.dataValidate[dataType] = append(h.dataValidate[dataType], dataValidateReg{fn, buildOpts(opts), s})
}

// OnInstantiate registers an instantiation hook, the counterpart of IInstantiationProcessor.DataCreation. It
// runs when the runtime creates the initial form data of a task, after prefill and before the data is saved,
// and receives the created documents and the prefill. The hooks run in registration order.
//
// It is registered on the app and not on the first task because instantiation is not a task event: the data is
// created when the process starts, and in .NET the same processor also runs when a later task creates its data.
// Check in.Data.TaskID() when a hook is only for one task.
func (a *App) OnInstantiate(fn InstantiateFunc) {
	h, s := a.registry(), callerSite(1)
	if fn == nil {
		h.fail(s, "OnInstantiate: fn is nil")
		return
	}
	h.instantiate = append(h.instantiate, instantiateReg{fn, s})
}

// Task returns the registration point for the hooks of a task, by the id of the task in process.bpmn. It
// returns the same *Task for the same id, so hooks can be registered from several places.
func (a *App) Task(taskID string) *Task {
	h, s := a.registry(), callerSite(1)
	if h.tasks == nil {
		h.tasks = map[string]*Task{}
	}
	t := h.tasks[taskID]
	if t == nil {
		t = &Task{id: taskID, h: h, site: s}
		h.tasks[taskID] = t
		h.taskOrder = append(h.taskOrder, taskID)
	}
	return t
}

// DataTypeInfo is what the startup check needs to know about a data type of the application metadata.
type DataTypeInfo struct {
	ID          string
	HasAppLogic bool
}

// check verifies the registrations against the application metadata and the tasks of process.bpmn. It reports
// every problem at once, each with the place it was registered.
func (h *hooks) check(dataTypes []DataTypeInfo, taskIDs []string) error {
	errs := slices.Clone(h.errs)
	known := map[string]DataTypeInfo{}
	for _, d := range dataTypes {
		known[d.ID] = d
	}
	checkType := func(kind, dataType string, s site) {
		switch d, ok := known[dataType]; {
		case !ok:
			errs = append(errs, fmt.Errorf("%s: %s(%q): no data type with that id in applicationmetadata.json", s, kind, dataType))
		case !d.HasAppLogic:
			errs = append(errs, fmt.Errorf("%s: %s(%q): the data type has no appLogic, so it holds no form data", s, kind, dataType))
		}
	}
	for _, dt := range sortedKeys(h.dataWrite) {
		for _, r := range h.dataWrite[dt] {
			checkType("OnDataWrite", dt, r.site)
		}
	}
	for _, dt := range sortedKeys(h.dataValidate) {
		for _, r := range h.dataValidate[dt] {
			checkType("Validate", dt, r.site)
		}
	}
	for _, id := range h.taskOrder {
		t := h.tasks[id]
		if !slices.Contains(taskIDs, id) {
			errs = append(errs, fmt.Errorf("%s: Task(%q): no task with that id in process.bpmn (tasks: %v)", t.site, id, taskIDs))
		}
		for _, r := range t.validate {
			for dt := range r.opts.relevant {
				if dt != "" {
					checkType("Task("+id+").Validate OnChangeOfData", dt, r.site)
				}
			}
		}
	}
	return errors.Join(errs...)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// checkHooks is what app.New or Run calls with the data types of applicationmetadata.json and the task ids of
// process.bpmn.
func (a *App) checkHooks(dataTypes []DataTypeInfo, taskIDs []string) error {
	return a.registry().check(dataTypes, taskIDs)
}

// HookError wraps the error a hook returned with what kind of hook it was and where it was registered.
type HookError struct {
	Kind string // for example OnDataWrite("skjema") or Task("Task_1").Validate
	Site string // file:line of the registration
	Err  error
}

func (e *HookError) Error() string {
	return fmt.Sprintf("%s hook registered at %s: %v", e.Kind, e.Site, e.Err)
}
func (e *HookError) Unwrap() error { return e.Err }
