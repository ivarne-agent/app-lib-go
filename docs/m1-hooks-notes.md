# M1 notes: the hook API of package `app` (and package `validation`)

Written 2026-12-08. Code: `app/hooks.go`, `app/hooks_run.go`, `app/hooks_startup.go`, `app/data.go`, `app/task.go`,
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
type Instantiation struct { Data DataMutator; Created []CreatedData; Prefill map[string]string }
type CreatedData struct { DataElement instance.DataElement; DataType string; Data *formdata.Document }

type Changes struct{ /* ... */ }                        // by value, as in the design sketch
func (c Changes) Touched(dataType, path string) bool    // "" = anything in the data element
func (c Changes) Any() bool; Elements() []Change        // Change{DataElement, DataType, Created, Paths []formdata.Path}

func OnChangeOf(paths ...string) ValidateOption                    // data type validator, incremental runs only
func OnChangeOfData(dataType string, paths ...string) ValidateOption // task validator

type DataElementID = string
type DataAccessor interface { Instance(); TaskID(); Language(); DataElements(); FormData(ctx, id); FormDataOfType(ctx, dataType);
	Binary(ctx, id); Previous() DataAccessor }                        // as design/hooks.md
type DataMutator interface { DataAccessor; AddFormData; AddBinary; UpdateBinary; Remove }  // as design/hooks.md
var ErrDataElementNotFound, ErrMultipleDataElements error
type HookError struct { Kind, Site string; Err error }               // errors.As; Unwrap

// validation (validation/validation.go)
type Severity int  // SeverityUnspecified 0, Error 1, Warning 2, Informational 3, Fixed 4, Success 5 (the .NET numbers)
type Issue struct { Severity; DataElementID, Field, ComponentID string; RowIndexes []int; Code, Description, Source string;
	NoIncrementalUpdates bool; CustomTextKey string; CustomTextParameters map[string]string }
func Error(path, textKey string) Issue; Warning(...); Info(...)       // path in either syntax, Field is always dotted
func (Issue) WithDescription / WithCode / WithParams / WithComponent / WithRows / OnElement
```

The runner side (unexported type `hooks`, methods promoted through `App.registry()`):

```go
func (h *hooks) Instantiated(ctx, api.DataWork) error           // api.DataHooks as it is today
func (h *hooks) DataWritten(ctx, api.DataWork) error            // api.DataHooks as it is today
func (h *hooks) RunInstantiation(ctx, w api.DataWork, prefill map[string]string) (DataOutcome, error)
func (h *hooks) RunDataWrite(ctx, w api.DataWork) (DataOutcome, error)
func (h *hooks) RunValidators(ctx, w api.DataWork) ([]validation.Issue, error)   // M2 calls this
func (a *App) checkHooks(dataTypes []DataTypeInfo, taskIDs []string) error
func (a *App) checkHooksFromFiles(dataTypesJSON, processBPMN []byte) error
```

`Instantiated` and `DataWritten` satisfy today's seam, but return `ErrOutcomeNotSupported` when a hook added, removed
or loaded-and-changed data, because that result cannot travel through `error`. Hooks that only change the documents of
`DataWork.Changed` in place work with the seam unchanged.

### An app's `main.go`

The full version is `Example` in `app/hooks_example_test.go`:

```go
a, _ := app.New(app.WithFiles(appFiles, "App"))

a.OnDataWrite("skjema", func(ctx context.Context, w *app.DataWrite) error {
	if !w.Changed("soker.postnummer") {
		return nil
	}
	code, _ := w.Data.Get("soker.postnummer").String()
	return w.Data.Set("soker.poststed", lookupCity(ctx, code))
})
a.Validate("skjema", func(ctx context.Context, v *app.DataValidation) ([]validation.Issue, error) {
	if age, ok := v.Data.Get("soker.alder").Int(); ok && age < 18 && v.Data.Get("verge.fnr").IsEmpty() {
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

## Wiring into `app/app.go` (not edited by me)

`App` needs state for the registry, and `app.go` is not mine, so `App.registry()` keeps it in a package-level
`map[*App]*hooks` behind a mutex. It works as delivered; it only keeps an `App` alive for the life of the process,
which for an app server is the process. To remove the table, do both of:

```go
// 1. in type App:
hooks hooks
// 2. in app/hooks.go replace the body of registry() (and delete `registries`, `registriesMu`):
func (a *App) registry() *hooks { return &a.hooks }
```

The handlers are built in `New`, before the app developer can register anything, so the handlers must get the registry
object, which fills while the app starts. Today's `options.hooks` / `withHooks` is not needed any more. In `New`:

```go
a := &App{log: log, addr: cfg.ListenAddr, files: files}   // create it before api.New (add the `files *appfiles.Files` field)
...
h, err := api.New(api.Deps{ /* ... */ Hooks: a.registry() })   // was: Hooks: o.hooks
...
a.handler = h
return a, nil
```

In `Run`, first thing, so a bad registration stops the deploy with every mistake listed:

```go
dataTypes, _ := a.files.ApplicationMetadata(nil, false).Get("dataTypes")
if err := a.checkHooksFromFiles(dataTypes, a.files.Process()); err != nil {
	return fmt.Errorf("hook registrations: %w", err)
}
```

(`Handler()` used in tests without `Run` skips the check; call `a.checkHooksFromFiles` from `New`'s caller or in the
test helper if wanted.)

## Seam extension needed in `internal/api/hooks.go` (not edited)

The hooks can add, replace and remove data elements and change documents the request did not touch; the handler has to
execute that. Smallest change: the two methods return an outcome. Move `DataOutcome`, `AddedData` and `UpdatedBinary`
from `app/data.go` into `package api` (exact code, same as in `app`), and in `app` replace them with aliases
(`type DataOutcome = api.DataOutcome`, ...):

```go
type DataHooks interface {
	Instantiated(ctx context.Context, w DataWork, prefill map[string]string) (DataOutcome, error)
	DataWritten(ctx context.Context, w DataWork) (DataOutcome, error)
}

type DataOutcome struct {
	// Changed are documents of data elements outside DataWork.Changed that a hook loaded and changed.
	Changed []ChangedData
	// Added are data elements to create; Document is set for form data, Content for binary data.
	Added []AddedData
	// Updated are new contents for existing binary data elements.
	Updated []UpdatedBinary
	// Removed are the ids of existing data elements to delete.
	Removed []string
}
type AddedData struct {
	TempID, DataType, ContentType, Filename string
	Document *formdata.Document
	Content  []byte
}
type UpdatedBinary struct{ ID, ContentType string; Content []byte }
// noHooks returns (DataOutcome{}, nil).
```

In `app`, rename `RunInstantiation` to `Instantiated` and `RunDataWrite` to `DataWritten` and delete the two
`error`-only methods and `ErrOutcomeNotSupported`. `prefill` is the prefill of the instantiation request (nil if none).
`api.NewHooks`-style adapters are not needed: `*hooks` implements the interface directly.

What the handler does with the result, after the hooks return and before it saves:

1. Documents in `DataWork.Changed` were changed in place (`Current`); save each that is not `Equal` to `Previous` (as now).
2. `Outcome.Changed`: save these too, the same way (they were loaded through the `Loader`, `Previous` is a copy taken at load).
3. `Outcome.Removed`: delete these data elements, and do not save any document of the same id from 1 or 2.
4. `Outcome.Added`: create each; `TempID` (`pending-N`) is a request-local name, replace it with the id Storage returns. Documents
   are final at this point (a hook may have changed one after adding it).
5. `Outcome.Updated`: replace the binary content of the element.
6. A created element that arrived in `DataWork.Changed` with `Previous == nil` and an empty `DataElement.ID` is known to
   the hooks under a temporary id; the handler does not need to do anything about it.
7. The response of a PATCH must list what changed: use `Changed` of the work, plus `Outcome.Changed`.

Also `DataWork` should carry, for validation (M2), the full list of form data elements of the task when the validators
run on everything: today `RunValidators` takes `len(w.Changed) == 0` to mean "validate all form data of the instance".

## Decisions where the design was open

1. **Instantiation hook is `a.OnInstantiate`, on the app.** In .NET `IInstantiationProcessor.DataCreation` is global and is
   called for every auto-created data element of every task at task start (`CommonTaskInitialization`), not only the first.
   Putting it on the first task would be wrong for the second task. It gets an `*Instantiation` (mutator, the created
   documents with their data type, prefill) and runs once per creation batch, not once per element; an app that wants
   per element loops over `in.Created`. Instantiation validation (`IInstantiationValidator`) is not built.
2. **A data type may have several hooks** (open question 2): yes, in registration order; this also lets libraries register.
3. **Incremental validation** (open question 3): `app.OnChangeOf(paths...)` for data type validators and
   `app.OnChangeOfData(dataType, paths...)` for task validators. No option: the validator runs every time. The runner
   treats a call with `w.Changed` as incremental, with none as a full validation.
4. **Registry without a field in `App`** (above): `registry()` side table now, one field later.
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
