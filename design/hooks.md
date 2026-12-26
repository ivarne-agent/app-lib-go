# Hooks: data processors and validators

Status: direction chosen by the decision maker on 2026-12-08. The API below is a sketch; M1 builds the first part.

## Decisions

1. There are two shapes of hook, and both are kept:
   - a **data type hook** for simple manipulation of one data type. It gets that data element's document.
   - a **task hook** for work across the whole task. It gets an accessor or mutator for all data of the instance,
     the Go counterpart to `IInstanceDataAccessor` and `IInstanceDataMutator` in .NET.
2. Task hooks are registered per task.
3. Form data is the dynamic document of [`form-data-document.md`](form-data-document.md) in both shapes.
4. (2026-12-08) A form data document that a hook adds gets the schema of its data type: `DataMutator.AddFormData` attaches
   it (and fails with the data type and the first problem when the content does not fit), and `DataMutator.NewFormData(dataType)`
   returns a new empty document that has it, so the common case has no phase without a schema. Strict mode (a path the schema
   does not have fails, typed readers fail on a type mismatch) is switched on by `APP_STRICT_FORMDATA`, and applies to every
   document the runtime hands to hooks.

## Registration

```go
// Data type hooks: one data type, one document.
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
})

// Task hooks: everything the task holds.
task := a.Task("Task_1")

task.OnDataWrite(func(ctx context.Context, data app.DataMutator, changes app.Changes) error {
	skjema, err := data.FormDataOfType(ctx, "skjema")
	if err != nil {
		return err
	}
	if changes.Touched("skjema", "vedlegg.antall") {
		summary, err := data.FormDataOfType(ctx, "oppsummering")
		if err != nil {
			return err
		}
		return summary.Set("antallVedlegg", skjema.Get("vedlegg.antall"))
	}
	return nil
})

task.Validate(func(ctx context.Context, data app.DataAccessor) ([]validation.Issue, error) {
	// issues across data elements, attachments included
	return nil, nil
})
```

## The two shapes

| | Data type hook | Task hook |
| --- | --- | --- |
| Registered with | `a.OnDataWrite(dataType, fn)`, `a.Validate(dataType, fn)` | `a.Task(taskID).OnDataWrite(fn)`, `a.Task(taskID).Validate(fn)` |
| Receives | The document of the data element that the request concerns, and its previous state | `DataMutator` or `DataAccessor` for the instance, and the list of changes |
| Runs | Once per changed data element of that type | Once per request, when the instance is in that task |
| Can reach other data | No | Yes: other form data, attachments, add and remove data elements |
| .NET counterpart | `IFormDataValidator`; the old `IDataProcessor` | `IDataWriteProcessor`, `ITaskValidator`, `IValidator` |

A data type belongs to tasks through `taskIds` in the application metadata, so a data type hook needs no task
argument. Order within a request: data type hooks first, in registration order, then the task hooks of the current
task, in registration order. A task hook therefore sees what the data type hooks wrote.

Startup checks (returned from `a.Run`): the data type exists and has `appLogic`; the task id exists in
`process.bpmn`.

## Auto-created data

Decided 2026-12-08: auto create runs when the instance enters a task. For every data type with `appLogic.autoCreate`
whose `taskIds` in the application metadata include the task being entered, a data element is created if the
instance has no data element of that data type yet.

- Instantiation is entering the first task, so it uses the same rule, and `OnInstantiate` hooks run after it.
- The rule is idempotent: entering a task again, for example after a return from a later task, creates nothing and
  keeps the data that is there.
- A data type bound to several tasks is created at the first of them the instance enters.
- Only `taskIds` binds a data type to tasks. The runtime does not read the older single `taskId`, and its data
  type model has no such field.

## Accessor and mutator

```go
// DataAccessor is the read side. Validators get it.
type DataAccessor interface {
	Instance() *instance.Instance
	TaskID() string
	Language() string
	DataElements() []instance.DataElement
	FormData(ctx context.Context, id DataElementID) (*formdata.Document, error)
	FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error) // exactly one element of the type
	Binary(ctx context.Context, id DataElementID) ([]byte, error)
	Previous() DataAccessor // the state before this request's changes
}

// DataMutator is the write side. Data write processors and instantiation hooks get it.
type DataMutator interface {
	DataAccessor
	NewFormData(dataType string) (*formdata.Document, error) // empty, complete, schema attached
	AddFormData(dataType string, doc *formdata.Document) (DataElementID, error) // attaches the schema of dataType
	AddBinary(dataType, contentType, filename string, content []byte) (DataElementID, error)
	UpdateBinary(id DataElementID, contentType string, content []byte) error
	Remove(id DataElementID) error
}
```

It is one unit of work per request: data elements are loaded on first use and cached, hooks change documents in
place, and the runtime saves once after the last hook by comparing each document with its previous state. A
validator's accessor returns private copies of the documents, so a `Set` in a validator changes the copy and never the stored data.

Differences from .NET, on purpose:

| .NET | Go |
| --- | --- |
| `ReplaceFormData(id, model)` swaps the typed object | Not needed: the document is changed in place |
| `GetFormData<T>()` selects by class | Selection by data element id or data type id. A typed helper can come with typed models |
| `AbandonAllChanges(issues)` | Left out until needed. A processor that must reject the request returns an error type that carries issues |
| `OverrideAuthenticationMethod` | Left out until restricted data types are supported |
| `GetCleanAccessor` (hidden data removed) | Comes with the expression engine, M2 |

## Files (attachments)

Added in M4 (`app/files.go`, `docs/m4-attachments-result.md`). File analysers and validators are registered by id,
like `IFileAnalyzer` and `IFileValidator`, and run on an upload to every data type that lists the id in
`enabledFileAnalysers` / `enabledFileValidators`, in the order of that list:

```go
a.FileAnalyzer("mime", func(ctx context.Context, f *app.File) (app.FileAnalysis, error) { ... })
a.FileValidator("kun-a4", func(ctx context.Context, c *app.FileCheck) ([]validation.Issue, error) { ... })
```

- `app.File` has the data type, the sanitized and percent-decoded file name, the content type, the bytes and the
  language. `app.FileCheck` is the file plus the analyses; unlike .NET a validator sees the bytes too (O10).
- A validator refuses an upload by returning an issue of severity error. The upload then answers 400
  `uploadValidationIssues` with every issue of the validators that refused, source = the validator id. Issues of a
  validator that returns no error are dropped, as .NET drops the errors of a validator that reports success.
- An id a data type lists and no registration has stops the start (.NET skips it silently, A23); so does a second
  registration of an id.
- Uploads, deletes and tag changes reach the task hooks and task validators as `app.Change` with `Binary` (and
  `Created` / `Deleted`); `Changes.Touched(dataType, "")` reports them. `OnChangeOfData` accepts a data type without
  appLogic when it is given no paths. Such a request is incremental: data type validators of form data that did not
  change do not run.

## Options providers

Added in M5 (`app/optionsprovider.go`, `docs/m5-ssb-codelists-result.md`). A code list can come from code,
registered by options id like `IAppOptionsProvider`:

```go
a.OptionsProvider("frukt", func(ctx context.Context, r *app.OptionsRequest) (*app.OptionList, error) {
	// r.Language, r.Query (every query parameter, language included)
	return &app.OptionList{Options: []app.OptionItem{{Value: "eple", Label: "Eple"}}}, nil
})
```

- Ids match ignoring case, as `AppOptionsFactory` does; an id may be registered once (a second registration stops
  the start, .NET takes the first one registered).
- At `api/options/{id}` a provider wins over `options/<id>.json`. The form bootstrap does the reverse, as .NET: the
  file when there is one, otherwise the provider for ids whose components have no `mapping` and no
  `queryParameters`, in the user's language with no query parameters; a failing provider is left out there.
- A nil `*OptionList` is 404; an error is logged and answered 500. `Parameters` become the
  `Altinn-DownstreamParameters` header, sorted by key.
- Instance options providers (`IInstanceAppOptionsProvider`, `instances/{party}/{guid}/options/{id}`) are not built.
- `codelists/ssb` registers SSB KLASS classifications through it, the SSB part of `AddAltinnCodelists()`.

## Open

1. Whether instantiation hooks are registered on the app (`a.OnInstantiate`) or on the first task.
2. Whether a data type hook may be registered more than once for the same data type. The sketch allows it.
3. Incremental validation: which option tells the runtime that a validator only needs to run when given paths change
   (`app.OnChangeOf(...)` in the form data design).
