# M2 result

Run 2026-12-12, worktree `app-lib-go-m2`, localtest stack (minimal mode, real Storage) at `http://local.altinn.cloud:8000`. Only what
was run is claimed. The parts are described in their own notes: [`m2-expressions-notes.md`](m2-expressions-notes.md),
[`m2-schema-validation-notes.md`](m2-schema-validation-notes.md), [`m2-validators-notes.md`](m2-validators-notes.md) and
[`m2-calculation-notes.md`](m2-calculation-notes.md). Behaviour of .NET that looked odd on the way is in
[`dotnet-oddities.md`](dotnet-oddities.md).

## What was run

```sh
gofmt -l . ; go vet ./... ; go test -race -count=1 ./...     # all green, nothing listed
go test -v -run TestShared ./internal/sharedtests/           # the shared tests, table below
shellcheck scripts/*.sh                                      # clean
scripts/localtest-up.sh ; scripts/run-example.sh             # stack, build, start on 5005, register ttd/go-form-app (HTTP 200)
scripts/smoke-m0.sh ; scripts/smoke-m1.sh ; scripts/smoke-m2.sh   # PASS, PASS, PASS (M2: 35 checks)
playwright-cli open --browser=chromium http://local.altinn.cloud:8000/ttd/go-form-app/     # Gunnar Skjema, level 3
playwright-cli run-code ... ; playwright-cli console ; playwright-cli requests
```

The frontend bundle is a build of `src/App/frontend` at `Altinn/altinn-studio` commit `c2519eb667`, the commit the shared tests are
copied from (`yarn build`, copied to `scripts/.run/frontend-dist`).

## Shared tests

`testdata/expression-tests/` is an unchanged copy of `src/common/expression-tests` (see its `SOURCE.md`). The Go runners read the files
as they are, with the conventions of the .NET runners (`expectsFailureBackend`, `disabledBackend`, failure as a part of the message).

| Folder | Files | Run | Passed | Skipped |
| --- | ---: | ---: | ---: | --- |
| `evaluation/functions` | 722 | 654 files, 937 cases | 937 | 68 files: the folders the .NET runner skips (`authContext`, `externalApi`, `value`: not in the .NET backend; `_experimentalSelectAndMap`, `displayValue`, `linkToComponent`, `linkToPage`, `optionLabel`: frontend only) and 10 files with `disabledBackend` |
| `evaluation/invalid` | 11 | 11 | 11 | none |
| `evaluation/context-lists` | 19 | 19 | 19 | none |
| `validation` | 11 | 10 | 10 | `value-function.json` (`disabledBackend`) |
| `calculation` | 60 | 60 files, 107 cases | 106 | 1 case: `null/null-into-value-type.json`, where .NET writes the default of a non-nullable C# value type and the dynamic document stores null |

The calculation case is the only one skipped because Go behaves differently, and the difference is the dynamic model, not the
engine. A test fails when a function folder is neither run nor on the skip list.

## What the runtime does now

| Part | Package | What |
| --- | --- | --- |
| Expressions | `internal/expr`, `internal/expr/datefmt` | Every function of the .NET `ExpressionFunction` enum, the value type with .NET's coercion rules, `formatDate` without ICU (nb, nn, en) |
| Layout model | `internal/layout` | Layout sets, pages, components, repeating groups and the other containers of .NET, contexts with row indexes, hidden, required, text resources with variables, hidden-data removal |
| JSON Schema validation | `internal/schemavalidation` | `santhosh-tekuri/jsonschema/v6` with `dlclark/regexp2` (ECMAScript) for patterns; issues shaped as the frontend's own schema validation, source `DataAnnotations` |
| Required, Expression | `internal/validate` | Ports of `RequiredLayoutValidator` and `ExpressionValidator` |
| Calculations | `internal/calculate` | `calculation.json`: results written into the form data after the app's data write hooks and before the save, on PATCH and at instantiation, as `DataModelFieldCalculator` |
| Validation service | `internal/api/validation.go` | `ValidationService`: built-in validators, then the app's (`a.Validate`, `a.Task(..).Validate`), `ignoredValidators`, `onlyIncrementalValidators`, descriptions from the app's texts or the built-in text |

Routes:

| Route | Before | Now |
| --- | --- | --- |
| `GET /instances/{p}/{g}/validate` | 501 | 200, all issues of the current task; 409 without a current task |
| `PATCH /instances/{p}/{g}/data` | `validationIssues: []` | one entry per validator that ran and is not ignored, also when it found nothing |
| `GET /instances/{p}/{g}/bootstrap-form/{folder}` | no validation | `initialValidationIssues` per data model and `validationIssues` for the task, left out when empty; equal to the .NET capture (`TestBootstrapForm` compares with exchange 09, where the issue was removed from the comparison before) |

Startup: layouts, JSON schemas and `validation.json` are parsed when the app starts, and a file that cannot be used stops the start
with its name. .NET reads them when validation first runs.

## Flow in the browser

Evidence in [`m2-evidence/`](m2-evidence/). Console: 0 messages after the run. No 4xx or 5xx. Requests: instantiate, the usual
loads, 7 `PATCH`, all 200.

| Step | Result |
| --- | --- |
| New instance | Form shown, no message (`01-new-instance.png`). The bootstrap carries the Required issue for `navn`; the frontend shows required fields on submit |
| Fornavn `Ola`, Etternavn `ola`, Alder `12`, radio Ja | The warning "Etternavnet er likt fornavnet" (the frontend's own evaluation of `skjema.validation.json`) and, on the comment field, "Skriv en kommentar når alderen er under 18 år", the issue of the example's Go validator, which came in the PATCH response (`02-app-validator-and-expression.png`) |
| Write a comment | The validator's message is gone: the PATCH response named the validator with an empty list |
| Alder `200`, add row `Sprit` / `0` | The frontend's own schema and expression messages on the three fields (`03-schema-and-row.png`) |
| `GET validate` from the page | The backend says the same four things: `Expression etternavn`, `Expression varer[0].navn`, `DataAnnotations alder maximum` ("Største gyldig tall er 150"), `DataAnnotations varer[0].antall minimum` ("Minste gyldig tall er 1") |
| Reload | Data and messages are back (`04-after-reload.png`) |

Found on the way: the frontend evaluates an expression validation also when the field is null, the backends skip it
(`validation/ignore-value-null.json` is `disabledFrontend`). The example's condition therefore tests for null itself.

## Known gaps and assumptions

- No `process/next` (M3), so the gate that makes backend validation authoritative does not exist yet, and nothing was submitted.
- Every validator is incremental. .NET's `ITaskValidator` and `IDataElementValidator` are not (`noIncrementalUpdates`); the Go hook API has no such option yet.
- A data type validator's source (`data-<type>-<n>`) is per registration, not per data element: with several elements of a type, an incremental answer for one element makes the frontend drop that source's issues for the others.
- App validators see the full data. There is no clean accessor (hidden data removed) for them; the schema validation does run on a copy without hidden data.
- Descriptions: only `validation_errors.required` of the built-in texts is ported; text variables of the data source `customTextParameters` are not supported in descriptions.
- Schema validation raises what the frontend raises, not what data annotations raise (see its notes): `required` of the schema gives nothing, `enum`, `format`, `minItems` and others do.
- File and data element validation (content type, size, count per data type) are not ported: there is no upload yet.
- Culture: month and weekday names for nb, nn and en only; string functions compare ordinally.
- An unknown function name in `validation.json` or a layout is found when it is evaluated, as in .NET, not at startup.
- Calculations were added after the browser run: they are covered by the shared tests, handler tests and one smoke check (`initialer`), not by the browser.
- Options: static options from `options/*.json` as before; no options providers, no `optionLabel` on the backend (frontend only in .NET too).

## Measured

- Binary 17.7 MB (M1: 15.3 MB). RSS 37.9 MB (`ps`) after `smoke-m0`, `smoke-m2` and the browser flow on the same process (M1: 33.7 MB after its smoke runs).
- Code: about 23,600 lines of Go and 19,800 lines of tests in the module (M1: about 29,000 together).

## Not verified

- Anything under load; `-race` only in `go test`.
- The differential test of schema validation against the frontend's Ajv (in `internal/schemavalidation/testdata`) was run by the agent that wrote it, not again for this result.
- Rendering of a backend `DataAnnotations` or `Required` issue in the browser: the frontend ignores those sources on PATCH and shows its own, so only the app validator's issue was seen rendered from the backend.
- Other languages than nb in the browser; the second test user; a user without write access.
- Subforms, several layout sets and several data elements of one type against the stack (unit tests only).
