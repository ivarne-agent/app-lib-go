# M1 notes: the hook API of package `app` (and package `validation`)

Written 2026-12-08. Code: `app/hooks.go`, `app/hooks_run.go`, `app/data.go`, `app/task.go`,
`validation/validation.go`, with tests and an `Example` in `app/hooks*_test.go`, `validation/validation_test.go`.
Standard library only. Spec: `design/hooks.md`. `go vet`, `gofmt`, `go test -race` clean; coverage `app` hook files
about 94 %, `validation` 90 %.

## Public API as built

```go
// Registration, on *App (hooks.go, task.go)
func (a *App) OnDataWrite(dataType string, fn DataWriteFunc)
func (a *App) Validate(dataType string, fn DataValidateFunc, opts ...ValidateOption)
func (a *App) OnInstantiate(fn InstantiateFunc)
func (a *App) Task(taskID string) *Task
func (t *Task) ID() string
func (t *Task) OnDataWrite(fn TaskDataWriteFunc)
func (t *Task) Validate(fn TaskValidateFunc, opts ...ValidateOption)

type DataWriteFunc     func(ctx context.Context, w *DataWrite) error
type DataValidateFunc  func(ctx context.Context, v *DataValidation) ([]validation.Issue, error)
type TaskDataWriteFunc func(ctx context.Context, data DataMutator, changes Changes) error
type TaskValidateFunc  func(ctx context.Context, data DataAccessor) ([]validation.Issue, error)
type InstantiateFunc   func(ctx context.Context, in *Instantiation) error

type DataWrite struct { Instance *instance.Instance; DataElement instance.DataElement; DataType, TaskID, Language string
	Data, Previous *formdata.Document }
func (w *DataWrite) Changed(path string) bool          // either syntax; no row index = any row
func (w *DataWrite) ChangedPaths() []formdata.Path
type DataValidation struct { /* same, Data is a private copy, Previous nil when validating everything */ }
func (v *DataValidation) Changed(path string) bool     // true for every path when Previous is nil
type Instantiation struct { Data DataMutator; Created []CreatedData }   // no Prefill: nothing passes prefill yet
type CreatedData struct { DataElement instance.DataElement; DataType string; Data *formdata.Document }

type Changes struct{ /* ... */ }                        // by value, as in the design sketch
func (c Changes) Touched(dataType, path string) bool    // "" = anything in the data element
func (c Changes) Any() bool; Elements() []Change        // Change{DataElement, DataType, Created, Paths []formdata.Path}

func OnChangeOf(paths ...string) ValidateOption                    // data type validator, incremental runs only
func OnChangeOfData(dataType string, paths ...string) ValidateOption // task validator

type DataElementID = string
type DataAccessor interface { Instance(); TaskID(); Language(); DataElements(); FormData(ctx, id); FormDataOfType(ctx, dataType);
	Binary(ctx, id); Previous() DataAccessor }                        // as design/hooks.md
type DataMutator interface { DataAccessor; NewFormData; AddFormData; AddBinary; UpdateBinary; Remove }  // as design/hooks.md
var ErrDataElementNotFound, ErrMultipleDataElements error
type HookError struct { Kind, Site string; Err error }               // errors.As; Unwrap

// validation (validation/validation.go)
type Severity int  // SeverityUnspecified 0, Error 1, Warning 2, Informational 3, Fixed 4, Success 5 (the .NET numbers)
type Issue struct { Severity; DataElementID, Field, ComponentID string; RowIndexes []int; Code, Description, Source string;
	NoIncrementalUpdates bool; CustomTextKey string; CustomTextParameters map[string]string }
func Error(path, textKey string) Issue; Warning(...); Info(...)       // path in either syntax, Field is always dotted
func (Issue) WithDescription / WithCode / WithParams / WithComponent / WithRows / OnElement
```

The runner side (unexported type `hooks`, a field of `App`, reached through `App.registry()`):

```go
func (h *hooks) Instantiated(ctx, api.DataWork) (DataOutcome, error)   // api.DataHooks, the seam
func (h *hooks) DataWritten(ctx, api.DataWork) (DataOutcome, error)    // api.DataHooks, the seam
func (h *hooks) RunValidators(ctx, api.DataWork) ([]validation.Issue, error)   // M2 calls this
func (a *App) CheckRegistrations() error        // public; Run calls it first
func (h *hooks) check(files *appfiles.Files) error   // the startup check: data types, tasks and declared paths, from the parsed app files
```

`DataOutcome`, `AddedData` and `UpdatedBinary` are defined in `internal/api/hooks.go` (the seam); package `app` uses them as `api.*` and exports no alias. The handlers carry the outcome
out (`Server.saveWork` in `internal/api/data.go`): see `docs/m1-result.md`. `ErrOutcomeNotSupported` and the old `RunInstantiation`/`RunDataWrite`
are gone.

### An app's `main.go`

The full version is `Example` in `app/hooks_example_test.go`:

```go
a, _ := app.New(app.WithFiles(appFiles, "App"))

a.OnDataWrite("skjema", func(ctx context.Context, w *app.DataWrite) error {
	if !w.Changed("soker.postnummer") {
		return nil
	}
	code, _ := w.Data.Get("soker.postnummer").AsString()
	return w.Data.Set("soker.poststed", lookupCity(ctx, code))
})
a.Validate("skjema", func(ctx context.Context, v *app.DataValidation) ([]validation.Issue, error) {
	if age, ok := v.Data.Get("soker.alder").AsInt(); ok && age < 18 && v.Data.Get("verge.fnr").IsEmpty() {
		return []validation.Issue{validation.Error("verge.fnr", "verge.mangler")}, nil
	}
	return nil, nil
}, app.OnChangeOf("soker.alder", "verge.fnr"))

task := a.Task("Task_1")
task.OnDataWrite(func(ctx context.Context, data app.DataMutator, changes app.Changes) error {
	if !changes.Touched("skjema", "vedlegg.antall") { return nil }
	skjema, err := data.FormDataOfType(ctx, "skjema")  // ... summary.Set("antallVedlegg", skjema.Get("vedlegg.antall"))
	...
})
task.Validate(func(ctx context.Context, data app.DataAccessor) ([]validation.Issue, error) { ... },
	app.OnChangeOfData("skjema", "vedlegg"))
a.OnInstantiate(func(ctx context.Context, in *app.Instantiation) error { ... })
a.Run(ctx)
```

## Wiring into `app/app.go` (done in the M1 close-out)

- The registry is the field `App.hooks` (type `hooks`); `New` creates the `App` before `api.New` and passes `a.registry()` as `Deps.Hooks`. The package-level
  map, `withHooks` and `options.hooks` are deleted.
- **Startup check at `Run`.** Hooks are registered after `New` returns, so `New` cannot check them. `Run` calls `CheckRegistrations()` first and returns
  `hook registrations: <every mistake, one line each with file:line>` before it listens. A user of `Handler()` without `Run` (a test) calls
  `a.CheckRegistrations()` itself after registering; `Handler()` does not check.
- **Registration after `Run` started.** `Run` seals the registry. For a handler used without `Run`, the first request that runs a hook seals it. A registration
  (`OnDataWrite`, `Validate`, `OnInstantiate`, `Task`, `Task.OnDataWrite`, `Task.Validate`) after that is a documented no-op: dropped, with a warning in the log
  (`hook registration ignored: the app is already serving`, with the site). Registration takes a mutex; a sealed registry is read without a lock. Tests:
  `TestRegistrationAfterRunIsIgnored`, `TestFirstRunSealsRegistry` (run with `-race`). A dropped registration is not reported by `CheckRegistrations`.

## The seam in `internal/api/hooks.go` (done)

```go
type DataHooks interface {
	Instantiated(ctx, w DataWork) (DataOutcome, error)
	DataWritten(ctx, w DataWork) (DataOutcome, error)
}
type DataOutcome struct { Changed []ChangedData; Added []AddedData; Updated []UpdatedBinary; Removed []string }
```

No `prefill` parameter: nothing passes prefill (multipart instantiation is 501), so the parameter and `Instantiation.Prefill` were left out.
What the handler does is in `docs/m1-result.md` ("Wiring changes").

## Decisions where the design was open

1. **Instantiation hook is `a.OnInstantiate`, on the app.** In .NET `IInstantiationProcessor.DataCreation` is global and is
   called for every auto-created data element of every task at task start (`CommonTaskInitialization`), not only the first.
   Putting it on the first task would be wrong for the second task. It gets an `*Instantiation` (mutator, the created
   documents with their data type) and runs once per creation batch, not once per element; an app that wants
   per element loops over `in.Created`. Instantiation validation (`IInstantiationValidator`) is not built.
2. **A data type may have several hooks** (open question 2): yes, in registration order; this also lets libraries register.
3. **Incremental validation** (open question 3): `app.OnChangeOf(paths...)` for data type validators and
   `app.OnChangeOfData(dataType, paths...)` for task validators. No option: the validator runs every time. The runner
   treats a call with `w.Changed` as incremental, with none as a full validation.
4. **Registry is a field of `App`**, sealed when serving starts (above).
5. **Registration mistakes do not panic.** A nil function is recorded and reported with the site by the startup check, together
   with unknown data types and task ids (reported with `errors.Join`, one line each, file:line of the registration). An unknown
   data type or one without `appLogic` is an error, as is an unknown task id. `OnChangeOfData` data types are checked too.
6. **Read-only documents for validators: private copies**, cached per element for the request. A `Set` in a validator changes
   the copy and is lost; it does not fail. If failing is wanted, `formdata` needs a read-only flag (`doc.ReadOnly()` returning a
   view whose mutators return an error). Proposed, not required. `Previous()` documents are copies too.
7. **`DataWrite.Changed(path)` is live**: it compares `Previous` with `Data` when called, so a second hook sees what the first
   wrote. Task hooks get a `Changes` computed right before each hook for the same reason. Matching rule: a path is touched when a
   changed path is equal to it, below it or above it (a replaced parent); a query without row index matches any row.
   A path that does not parse is `false`, not an error (the signature has no place for it).
8. **Data type hooks do not run for created data elements** (`Previous == nil`), as `IDataProcessor` in .NET (only `Updated`).
   Task hooks run on every `DataWritten`, also when nothing changed (as `IDataWriteProcessor`); they get `Changes.Any() == false`.
9. **Task filter**: only the hooks of `DataWork.TaskID` run. .NET calls every `IDataWriteProcessor` and leaves the filter to the app.
10. **Sources of issues**: `data-<dataType>-<n>` and `task-<taskId>-<n>` (n is the registration number); .NET uses
    `<class full name>-<DataType>`. The runner sets `Source` always and `DataElementID` when the validator did not.
11. **JSON of `Issue`**: `severity` a number, `dataElementId`, `field`, `code`, `description`, `source` always (null when empty),
    `componentId`, `rowIndexes`, `noIncrementalUpdates`, `customTextKey`, `customTextParameters` only when set. The obsolete
    `customTextParams` is not carried. Matches `docs/m1-reference/exchanges/09-get-bootstrap-form.md`. The constructor sets `Code` and
    `CustomTextKey` to the text key; the frontend looks the key up in the texts.
12. **Pending data elements** get ids `pending-N`; they can be read, changed and removed by the hooks of the same request.
    Adding an element of an unknown data type is not checked at run time (the handler's save fails).
13. **Errors**: a hook error aborts the run and is wrapped in `*HookError{Kind, Site}` (`OnDataWrite("skjema") hook registered at
    main.go:12: ...`); `errors.Is` still finds the cause. A hook that panics is not recovered here; `net/http` and the handler
    middleware do it. A hook that should answer the user with a message (the .NET `AbandonAllChanges`) is not built.

Proposed edits to `design/hooks.md`: close open items 1-3 with decisions 1-3 above; add `OnChangeOf`/`OnChangeOfData` to the registration section; say that validators get copies;
add `DataOutcome` to "Accessor and mutator"; add that data type hooks skip created elements.

## Differences from .NET (on purpose)

- No typed models; hooks get `*formdata.Document`. No `ReplaceFormData`, `GetCleanAccessor`, `AbandonAllChanges`,
  `OverrideAuthenticationMethod` (the design).
- Only the current task's hooks run; `IDataProcessor` and `IDataWriteProcessor` are one concept in two shapes, and data
  type hooks always run before task hooks (.NET: all `IDataProcessor` first, then all `IDataWriteProcessor`, same order).
- Hooks are plain functions registered at startup, not DI services; no `ShouldRunForTask`/`TaskId == "*"` (register on the
  task, or on the data type for all tasks). A validator for every task: register the data type validator.
- `HasRelevantChanges` becomes the `OnChangeOf` option, declarative instead of a method; for logic that depends on values,
  use the document `Changed(path)` inside the validator and return nil.
- `ITaskValidator.NoIncrementalValidation = true` default in .NET: here a task validator without option also runs each time.
- Instantiation hook runs per creation batch and has no typed `data` argument.
- Source strings differ (see 10).

## Open questions

1. Should `formdata` offer a read-only view so a `Set` in a validator fails (decision 6)?
2. `RunValidators` semantics "no changes = everything" is implicit; M2 may prefer an explicit parameter.
3. Should a failing hook return a user visible message (problem details with issues)? Needs an error type that the
   handler recognises; the design leaves it out until needed.
4. `DataWork.Language` is empty when the request has no `language` query parameter; hooks must cope.
