# Review: M2 validation and calculation

Reviewed 2026-12-12 against the .NET reference in `altinn-studio/src/App/backend/src` (read-only). Scope:
`internal/api/validation.go`, `formlogic.go`, `calculation.go` and their callers in `data.go`, `bootstrap.go` and
`instances.go`; `internal/validate`; `internal/calculate`; `internal/schemavalidation`; `app/hooks_run.go`
(`Validate`). Every finding below was proved with a throwaway test in the package (since deleted). Nothing in the
code was changed.

## Confirmed findings

| ID | Severity | Where | What happens | How verified | Suggested fix |
| --- | --- | --- | --- | --- | --- |
| V-1 | medium | `internal/schemavalidation/regex.go:16`, `:77-80` | `matchTimeout` (100 ms, in practice 200 ms) applies to each matched value, not to the request. With a schema pattern that backtracks (`^(a+)+$`) and a user who stores `"aaaa…a!"` (40 `a`) in a repeating group field, `GET validate` takes 0.2 s with 1 row, 2.0 s with 10 rows and 10.1 s with 50 rows. Every `PATCH` that does not ignore `DataAnnotations`, and every `bootstrap-form`, pays the same. The work does not stop when the client disconnects, because `Validator.Validate` takes no context. Strings are not checked against `pattern` on write, so a user can store such values with ordinary PATCH requests. | An `api_test` probe overrode `models/skjema.schema.json` with the pattern on `varer[].navn`, seeded N rows and timed `GET /validate`. | Give one `Validate` call a total regex time budget, or a deadline from the request context, and stop matching once it is spent. Alternatively, count timeouts and stop after the first few. |
| V-2 | medium | `internal/api/validation.go:44-58` (`evalData.TextResources`), called by `layout.(*State).textResource` | Each text lookup marshals and unmarshals the language's whole text resource file. Required calls `Translate` twice per issue (page name and title), and `describe` calls it once more. With 3000 texts, `GET validate` takes 2.2 s for 400 empty required rows, against 7.7 ms with 2 texts. Cost grows with issues × texts, and the user controls the number of rows. Bootstrap and expression `text` lookups go through the same path. | An `api_test` probe with a 3000-entry `resource.nb.json` and 100 or 400 rows with `navn: null`, timed. A CPU profile shows 67% of the run in `evalData.TextResources`. | Parse each language's text resources into `[]layout.TextResource` once at startup in `formLogic`, or cache them per language, and return the shared slice. |
| V-3 | low | `internal/api/validation.go:187-209` | `ignoredValidators` and `onlyIncrementalValidators=false` are applied after the app's validators have run. An ignored validator still costs its work. If it returns an error, or an issue whose data element is missing or wrong, the whole request fails with 500. `GET validate?ignoredValidators=task-Task_1-1`, where that validator errors, gives 500. `onlyIncrementalValidators=false` runs every app validator, then returns `[]`. .NET removes ignored validators before it runs any (`ValidationService.cs:51-64`, `:126-132`). | An `api_test` probe with `recordingHooks.onValidate` returning an error: 500 in both cases, and the hook ran each time. | Pass the ignored sources and the incremental flag into `DataHooks.Validate`, so the hooks skip a registration whose source is not wanted before running it. |
| V-4 | low | `internal/calculate/run.go:247`, `:303`, via `config.go:133-142` (`property`, `EqualFold`) | In `mergeRows`, a result row's `altinnRowId` is found without regard to case, but `mergeObject` (`run.go:166`) compares exactly. Take the result `[{AltinnRowId: id2, total: 2}, {AltinnRowId: id1, total: 1}]` on rows `[id1, id2]`. Go reorders the rows to `[id2, id1]`, then logs "Could not set … rows[0].AltinnRowId". .NET uses `JsonElement.TryGetProperty("altinnRowId")`, which is case-sensitive (`DataModelFieldCalculator.cs:251`), so it merges by position and keeps the order. | A `calculate_test` probe with `["object","AltinnRowId",…]` rows printed the reordered list and two warnings. | Look up `altinnRowId` with an exact name match in `mergeRows`, both for result rows and for current rows. Keep `property` (case-insensitive) for the config parser only. |
| V-5 | low | `internal/api/validation.go:294-299` (`validationFailed`), used by `handleValidate` and `bootstrap.go:73` | The comment promises "the Storage status when reading data failed", but every failure becomes 500. A Storage 403 on `GetData` during `GET validate` returns 500. .NET returns the Storage status (`ValidateController.cs:106-113`), and the PATCH path here maps Storage errors with `httpx.StatusOf` (`data.go:533`). The frontend then sees a server error where it should see forbidden, not found or rate limited. | An `api_test` probe with `store.Fail` returning 403 for `GetData`: the response was 500. | Use `httpx.StatusOf(err)` and `s.storageError`, as the calculation branch of `handlePatchData` does, and keep 500 for the rest. Do not copy .NET's echo of the Storage body (see below). |

## Checked and found sound

- **Order of PATCH steps:** patch, hooks, calculations, save, then validation, as in .NET.
  - A failure in hooks or calculations stops the request before anything is saved.
  - Validation runs after the save. A failure there is 500, with the data saved, as in .NET.
- **Documents seen by each step:** the calculations and the validators see the documents the hooks changed.
  - `newLoader` hands out the same `*formdata.Document` objects as `work.Changed`, and `unit.load` shares them.
  - Calculations on elements outside the patch are added to `outcome.Changed`, then saved and returned in `newDataModels`.
  - An element that is calculated and then no longer changes is neither written nor returned. A test covers this.
- **Elements added or removed by hooks:**
  - After the save, `in.Data` holds the new ids and no longer holds removed elements, so `instanceElement` accepts issues on added elements.
  - Validation and calculation skip removed elements.
- **Tokens:** every Storage read in validation and calculation goes through `work.Loader` with the request's context, which is the user's token.
  - The `platformEnv` fake rejects any other token, and the tests pass.
  - The documents and the hook unit belong to one request. Nothing request-specific is kept on `Server`.
- **Validators cannot change saved data:** validators get read-only copies (`newUnit(w, true)` hands out `view` clones and clones `Previous`).
- **Concurrency:** state shared between requests is safe.
  - `formLogic`, `ExpressionConfig`, `calculate.Config` and `layout.Model` are not changed after startup.
  - `schemavalidation.Validator` guards its lazily compiled subschemas with a mutex.
  - `regexp2` pools its runners.
  - Each request creates its own `layout.State`.
- **Wire format:** each incremental pair has `issues: []`, never `null`.
  - Sources are named only when the validator ran, so the frontend drops issues correctly.
  - `ignoredValidators` is matched without regard to case, as in .NET.
  - Bootstrap splits issues by data element as `PartitionInitialValidationIssues` does.
- **Issue checks:** `EnsureIssuesReferenceDataElements` matches .NET for app validators (field without element, unknown element).
- **Expression validator:**
  - Parsing (definitions, `ref` order, null handling, severity) matches the rules of `ExpressionValidator.cs`.
  - A null value is skipped.
  - The hidden check uses a prefix, so a hidden `rows[1]` also hides `rows[10]`. This mirrors .NET and is listed as V2 in `dotnet-oddities.md`.
  - The row context and `argv` match .NET.
- **Required:** the emptiness rules, the order of child issues and the custom text parameters match `RunLayoutValidationsForRequiredRecurs`.
- **Hidden-data removal before DataAnnotations:** uses `SetToNull` without `removeWhenHidden`, as `GetCleanAccessor` does, and works on clones. .NET's `RemoveHiddenData` defaults to true.
- **Number exponents:** a huge exponent such as `1e999999` cannot be stored through PATCH, because `CheckShape` returns 422. It therefore cannot reach the `big.Rat` work in schema validation.
- **Calculations:**
  - Run after the app's hooks and before the save, on PATCH and at instantiation, only for task-bound form data.
  - Evaluation errors are logged, and the field keeps its value.
  - Merging rows and planning positions follows `MergeRows` and `PlanRows`, apart from V-4.
- **Tests:** the M2 tests reviewed (`validation_test.go`, `calculation_test.go`, `validate/*_test.go`, `calculate_test.go`, `hooks_validate_test.go`) all check their results. None asserts nothing.

## For docs/dotnet-oddities.md

- **`ValidateController.ValidateInstance` returns the Storage response body to the client.**
  - Where: `Altinn.App.Api/Controllers/ValidateController.cs:106-113`.
  - On a `PlatformHttpException`, it answers with the Storage status and `detail: exception.Message`.
  - That message is built by `PlatformHttpResponse.BuildMessage` (`Altinn.App.Core/Helpers/PlatformHttpResponse.cs:120-133`) as `"<status> - <reason> - <Storage response body>"`.
  - The Go port returns 500 with no detail (see V-5). The fix suggested in V-5 keeps the Storage status but not the body.

## Fixes

- **V-1:** one validation has one pattern time budget (`schemavalidation.PatternBudget`, 500 ms, or `WithPatternBudget`) and stops matching when it is spent or its context is done; the values left get no issue, and the new `ValidateContext` returns the issues with an error wrapping `ErrPatternBudget` or the context's cause, which `runValidation` logs. It gets the request context. Each concurrent validation uses its own compilation of the schema, kept for reuse. Tests: `TestPatternBudgetIsPerValidation` (`internal/schemavalidation`), `TestValidatePatternBudget` (`internal/api`).
- **V-2:** `formLogic` parses the text resources of every language once at startup (`parseTexts`, with `appfiles.Files.TextLanguages`), and `evalData.TextResources` returns the shared slice. Test: `TestTextResourcesParsedOnce` (`internal/api/formlogic_internal_test.go`), no allocations per lookup.
- **V-3:** `DataHooks.Validate` takes a `wants func(source string) bool`; `runValidation` passes `validationRequest.wants`, and `app` skips an unwanted validator before it runs, and an element whose validators are all unwanted before its data is read. Tests: `TestValidateSkipsUnwantedValidators` (`app`), `TestValidateEndpointFilterReachesAppValidators` (`internal/api`).
- **V-4:** `mergeRows` and `setRowID` find `altinnRowId` by exact name (`rowIDOf`, the last such property, as `TryGetProperty`); `property` stays case-insensitive for the configuration. Test: `TestRun/an_id_in_another_case_does_not_match_rows_by_id` (`internal/calculate`).
- **V-5:** `validationFailed` answers a Storage error with `storageError` (`httpx.StatusOf`), without the Storage body, and 500 for the rest. Test: `TestValidateEndpoint/storage_refuses_reading_the_data` (`internal/api`). The .NET body echo is A12 in `docs/dotnet-oddities.md`.
