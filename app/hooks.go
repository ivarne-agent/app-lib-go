package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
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
// that does not parse is never changed. When there is no Previous, every path counts as changed.
func (w *DataWrite) Changed(path string) bool { return changed(w.Previous, w.Data, path) }

func changed(prev, cur *formdata.Document, path string) bool {
	return prev == nil || touches(formdata.ChangedPaths(prev, cur), path)
}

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
	return changed(v.Previous, v.Data, path)
}

// Instantiation is what an instantiation hook receives.
type Instantiation struct {
	// Data reaches all data of the instance, and can add data elements.
	Data DataMutator
	// Created are the form data elements the runtime created for the task, with their initial documents. Change
	// the documents in place.
	Created []CreatedData
}

// CreatedData is a form data element created at instantiation.
type CreatedData struct {
	DataElement instance.DataElement
	DataType    string
	Data        *formdata.Document
}

// DataValidateOption narrows when a data type validator runs; see [App.Validate] and [OnChangeOf].
type DataValidateOption func(*dataValidateReg)

// TaskValidateOption narrows when a task validator runs; see [Task.Validate] and [OnChangeOfData].
//
// The two option types are different on purpose: an option is only meaningful for one kind of validator, so the
// wrong one does not compile.
//
//	a.Validate("skjema", fn, app.OnChangeOf("alder"))                      // ok
//	a.Task("Task_1").Validate(fn, app.OnChangeOfData("skjema", "alder"))   // ok
//	a.Validate("skjema", fn, app.OnChangeOfData("skjema", "alder"))        // compile error
//	a.Task("Task_1").Validate(fn, app.OnChangeOf("alder"))                 // compile error
type TaskValidateOption func(*taskValidateReg)

// OnChangeOf makes a data type validator run in an incremental validation only when one of paths changed in the
// document. Without the option it runs every time. The paths are checked against the data model at startup.
func OnChangeOf(paths ...string) DataValidateOption {
	return func(r *dataValidateReg) { r.filtered, r.paths = true, paths }
}

// OnChangeOfData makes a task validator run in an incremental validation only when one of paths changed in a data
// element of dataType. Use it more than once to name several data types. The paths are checked against the data
// model of dataType at startup. A data type without appLogic (attachments) can be named without paths: the
// validator then runs when an element of it is uploaded, deleted or gets new tags.
func OnChangeOfData(dataType string, paths ...string) TaskValidateOption {
	return func(r *taskValidateReg) {
		if r.relevant == nil {
			r.relevant = map[string][]string{}
		}
		r.filtered = true
		r.relevant[dataType] = append(r.relevant[dataType], paths...)
	}
}

// site is where a hook was registered.
type site struct {
	file string
	line int
}

func (s site) String() string { return fmt.Sprintf("%s:%d", filepath.Base(s.file), s.line) }

// callerSite returns the site that called the exported registration method that called it.
func callerSite() site {
	_, file, line, _ := runtime.Caller(2)
	return site{file, line}
}

type dataWriteReg struct {
	fn   DataWriteFunc
	site site
}

type dataValidateReg struct {
	fn       DataValidateFunc
	site     site
	filtered bool     // OnChangeOf was given
	paths    []string // OnChangeOf: the paths a change must touch; none means any change
}

type instantiateReg struct {
	fn   InstantiateFunc
	site site
}

// hooks is the registry of an app, a field of [App]; the zero value is ready to use. Registration is for startup:
// the registry is sealed by [App.Run], or by the first request that runs a hook when the handler is used without Run,
// and a registration after that is ignored with a warning in the log. A sealed registry is only read, so requests
// need no lock.
type hooks struct {
	log *slog.Logger // nil: slog.Default()

	mu     sync.Mutex  // held while registering and sealing
	sealed atomic.Bool // set under mu; once true the maps below never change again

	dataWrite    map[string][]dataWriteReg
	dataValidate map[string][]dataValidateReg
	instantiate  []instantiateReg
	tasks        map[string]*Task
	taskOrder    []string
	errs         []error // registration mistakes, reported by the startup check

	fileAnalyzers  map[string]fileAnalyzerReg
	fileValidators map[string]fileValidatorReg

	optionsProviders []optionsProviderReg // app/optionsprovider.go
}

// registry returns the hook registry of the app.
func (a *App) registry() *hooks { return &a.hooks }

// seal ends registration. It is cheap after the first call.
func (h *hooks) seal() {
	if h.sealed.Load() {
		return
	}
	h.mu.Lock()
	h.sealed.Store(true)
	h.mu.Unlock()
}

// register runs add under the lock unless the registry is sealed, in which case it warns and drops the registration.
// what names the call for the warning.
func (h *hooks) register(s site, what string, add func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.sealed.Load() {
		l := h.log
		if l == nil {
			l = slog.Default()
		}
		l.Warn("hook registration ignored: the app is already serving", "registration", what, "site", s.String())
		return
	}
	add()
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
	h, s := a.registry(), callerSite()
	h.register(s, "OnDataWrite("+dataType+")", func() {
		if fn == nil {
			h.fail(s, "OnDataWrite(%q): fn is nil", dataType)
			return
		}
		if h.dataWrite == nil {
			h.dataWrite = map[string][]dataWriteReg{}
		}
		h.dataWrite[dataType] = append(h.dataWrite[dataType], dataWriteReg{fn, s})
	})
}

// Validate registers a data type validator: fn runs for each data element of dataType when the task's data is
// validated, and returns the issues it finds. The document in v is a copy, validators cannot change data. Use
// [OnChangeOf] to skip the validator in incremental validation when the fields it reads did not change.
//
// The data type must exist in the application metadata and have appLogic; this is checked at startup.
func (a *App) Validate(dataType string, fn DataValidateFunc, opts ...DataValidateOption) {
	h, s := a.registry(), callerSite()
	h.register(s, "Validate("+dataType+")", func() {
		if fn == nil {
			h.fail(s, "Validate(%q): fn is nil", dataType)
			return
		}
		if h.dataValidate == nil {
			h.dataValidate = map[string][]dataValidateReg{}
		}
		r := dataValidateReg{fn: fn, site: s}
		for _, o := range opts {
			o(&r)
		}
		h.dataValidate[dataType] = append(h.dataValidate[dataType], r)
	})
}

// OnInstantiate registers an instantiation hook, the counterpart of IInstantiationProcessor.DataCreation. It
// runs when the runtime creates the initial form data of a task, before the hooks' changes are saved, and receives
// the created documents. The hooks run in registration order. (Prefill is not built yet, so there is none to pass.)
//
// It is registered on the app and not on the first task because instantiation is not a task event: the data is
// created when the process starts, and in .NET the same processor also runs when a later task creates its data.
// Check in.Data.TaskID() when a hook is only for one task.
func (a *App) OnInstantiate(fn InstantiateFunc) {
	h, s := a.registry(), callerSite()
	h.register(s, "OnInstantiate", func() {
		if fn == nil {
			h.fail(s, "OnInstantiate: fn is nil")
			return
		}
		h.instantiate = append(h.instantiate, instantiateReg{fn, s})
	})
}

// Task returns the registration point for the hooks of a task, by the id of the task in process.bpmn. It
// returns the same *Task for the same id, so hooks can be registered from several places. Like every
// registration it belongs before Run; see [App.Run].
func (a *App) Task(taskID string) *Task {
	h, s := a.registry(), callerSite()
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[taskID]
	if t == nil {
		t = &Task{id: taskID, h: h, site: s}
		if !h.sealed.Load() { // after sealing the Task is detached: its registrations warn and are dropped
			if h.tasks == nil {
				h.tasks = map[string]*Task{}
			}
			h.tasks[taskID] = t
			h.taskOrder = append(h.taskOrder, taskID)
		}
	}
	return t
}

// check verifies the registrations against the application metadata and the tasks of process.bpmn. It reports
// every problem at once, each with the place it was registered.
func (h *hooks) check(files *appfiles.Files) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	errs := slices.Clone(h.errs)
	var taskIDs []string
	if p := files.Process(); p != nil {
		taskIDs = p.TaskIDs()
	}
	checkType := func(kind, dataType string, s site) {
		switch d := files.DataType(dataType); {
		case d == nil:
			errs = append(errs, fmt.Errorf("%s: %s(%q): no data type with that id in applicationmetadata.json", s, kind, dataType))
		case !d.IsFormData():
			errs = append(errs, fmt.Errorf("%s: %s(%q): the data type has no appLogic, so it holds no form data", s, kind, dataType))
		}
	}
	// checkPaths reports the paths the data model of dataType does not have, or that are not valid paths.
	checkPaths := func(what func(string) string, dataType string, paths []string, s site) {
		schema := files.Schema(dataType)
		if schema == nil {
			return
		}
		for _, p := range paths {
			path, err := formdata.Parse(p)
			if err == nil {
				_, err = schema.Lookup(path)
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %s: %w", s, what(p), err))
			}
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
			checkPaths(func(p string) string { return fmt.Sprintf("Validate(%q) OnChangeOf(%q)", dt, p) }, dt, r.paths, r.site)
		}
	}
	for _, id := range h.taskOrder {
		t := h.tasks[id]
		if !slices.Contains(taskIDs, id) {
			errs = append(errs, fmt.Errorf("%s: Task(%q): no task with that id in process.bpmn (tasks: %v)", t.site, id, taskIDs))
		}
		for _, r := range t.validate {
			for _, dt := range sortedKeys(r.relevant) {
				// A binary data type (attachments) can be named without paths: the validator then runs when an
				// element of it is uploaded, deleted or retagged.
				if d := files.DataType(dt); d != nil && !d.IsFormData() && len(r.relevant[dt]) == 0 {
					continue
				}
				checkType("Task("+id+").Validate OnChangeOfData", dt, r.site)
				checkPaths(func(p string) string { return fmt.Sprintf("Task(%q).Validate OnChangeOfData(%q, %q)", id, dt, p) }, dt, r.relevant[dt], r.site)
			}
		}
	}
	errs = append(errs, h.checkFileHooks(files.DataTypes())...)
	return errors.Join(errs...)
}

func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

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
