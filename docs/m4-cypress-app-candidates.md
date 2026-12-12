# M4: which Cypress test app to convert to Go

Written 2026-12-12 from reading, not running: the Go runtime in this worktree (`m0-spike`, after M3), and
`Altinn/altinn-studio` at `c2519eb667` in `/home/agent/code/altinn-studio`. Nothing was started, built or run. Paths
under `altinn-studio/` are relative to `/home/agent/code/altinn-studio`. **[unverified]** marks what needs a run.

## Where the apps and tests are

- Tests: `altinn-studio/src/App/frontend/test/e2e/integration/<app>/*.ts`, one folder per app.
  `src/App/frontend/test/README.md` says each folder tests the app of the same name.
- App source: in the monorepo, `altinn-studio/src/test/apps/<app>/` (13 apps). Nothing needs cloning from Gitea
  or GitHub. The apps are already in the v9 layout (`App/ui/<taskId>/Settings.json` + `layouts/`, no
  `layout-sets.json`), the same layout the Go runtime reads (`internal/api/resources.go:142-144` answers
  `api/layoutsets` with 400, as v9 does).
- The URL is always `ttd/<folder name>`: `getTargetUrl` in
  `src/App/frontend/test/e2e/support/start-app-instance.ts:107-111` builds `${baseUrl}/ttd/${appName}`, and the
  names are in `test/e2e/pageobjects/app-frontend.ts:6-21` (for example `expressionValidationTest:
  'expression-validation-test'`).

## What the Go runtime has (from the route table)

Routes registered in `internal/api/api.go:164-211`, `internal/api/instances.go:25-35` and
`internal/api/process.go:42-46`:

| Area | Routes | Notes |
| --- | --- | --- |
| SPA, static | index (7 templates), `{pageName}`, `altinn-app-frontend/{path...}`, wwwroot | frontend bundle from `APP_FRONTEND_DIST`, same origin |
| App files | `applicationmetadata`, `meta/authorizationpolicy`, `meta/process`, `applicationlanguages`, `texts/{lang}`, `applicationsettings`, `footer`, `jsonschema/{id}`, `xsdschema/{id}`, `validationconfig/{dataTypeId}`, `layouts/{id}`, `layoutsettings/{id}`, `layoutsets` (400 by design) | |
| Options | `GET api/options/{id}` | **static `options/<id>.json` only** (`resources.go:156-172`); `lib**` library code lists answer 501 (`resources.go:159-162`). No app options provider hook, no instance-scoped options route, no SSB/Kartverket code lists |
| Session | `authentication/keepAlive`, `authentication/invalidatecookie` | |
| Instances | `POST instances`, `GET instances/{partyId}/active`, `GET .../enriched`, `GET .../bootstrap-form/{uiFolder}`, `GET .../validate` | |
| Data | `GET .../data/{dataGuid}` (+ `/type/{dataType}`), `PATCH .../data` (multi-patch) | GET also streams binary elements (used for the PDF). **No `POST .../data/{dataType}`, no `DELETE .../data/{id}`, no `PUT .../data/{id}`, no `.../tags`**: they fall through to 404/405 (`api.go:294-306`) |
| Parties | `GET api/v1/parties`, `PUT api/v1/parties/{partyId}`, `POST api/v1/parties/validateInstantiation` | |
| Process | `PUT process/next`, `POST process/resume`, `GET process`, `GET process/history`, engine callback | localtest only (service owner token) |
| 501 stub | `POST instances/create` (simplified instantiation) | the only entry in `internal/api/stubs.go:14-16` |

Not present at all (404): stateless and anonymous data (`v1/data`, `v1/data/anonymous`), user actions
(`instances/.../actions`), data lists, PDF preview, payment, signing, person and organisation lookup, file scan, user
defined metadata, copy instance, external APIs.

Task types: `data`, `confirmation`, `feedback`, `pdf` (service task) (`internal/process/model.go:22-33`); anything else
refuses to start the app (`model.go:86`). Exclusive gateways with expression conditions; actions `confirm`/`reject`
only where the BPMN declares them.

App hooks (`app/hooks.go:221-279`, `app/task.go:38-53`): `OnDataWrite` per data type and per task, `Validate` per data
type and per task (issues may carry a ready text with `WithDescription`, `validation/validation.go:136`),
`OnInstantiate`. No data read hook, no process hooks (task start/end, process end), no options/data list providers.

Built in: required, `validation.json`, JSON Schema (source `DataAnnotations`), `calculation.json`, hidden-data removal
at task end (`AppSettings__RemoveHiddenData`, default true), row ids. Not built: `shadowFields` (the property is
passed through to the metadata, `internal/appfiles/metadata.go:102`, but nothing strips the fields), default
data-element validation (min/max count, content type) — no code for either was found **[unverified by run]**.

## Candidates

"Tests" counts `it(` calls; for navigation-test-subform it counts the six tests two loops generate.

| App | Specs / tests | Custom C# (registered in `Program.cs`) | Process | Backend features beyond Go today | Fit |
| --- | --- | --- | --- | --- | --- |
| **expression-validation-test** | 2 / 6 | `IValidator` `AllTagsValidator` (task validator over attachment tags) | data → pdf → end | SSB code lists `kjønn`, `kommuner` (via `AddAltinnCodelists`); attachments (upload, delete, tags) in 3 of 6 tests | **Best.** 3 tests need nothing new except two static option files; all 6 need attachments |
| navigation-test-subform | 1 / 8 | none | data → pdf → confirmation → end | Subform: create and delete form data elements, validate and finalize several elements of one type; UI settings in global data passed through untouched | Good second. No C#, but subform is a feature, not a fix. Some tests (navigation component ×3, return validation) may not add subforms **[unverified]** |
| anonymous-stateless-app | 4 / 8 | `IDataProcessor` (data *read* hook), `IInstanceValidator`, `IInstantiationProcessor`, `IInstantiationValidator` | data → pdf | Whole stateless and anonymous mode: `v1/data/anonymous` GET/POST, unauthenticated index, a read hook | Small specs, but a mode the runtime does not have |
| multiple-datamodels-test | 4 / 10 | `IAppOptionsProvider`, `IDataListProvider`, `IUserAction`, `IOnTaskEndingHandler` (prefill on task end), `IDataProcessor`, `IInstantiationProcessor` | 2 data → pdf, server action | options provider, data lists, user actions, task-end hook, FileUpload | Large |
| stateless-app | 5 / 11 | `IDataProcessor`, `IInstantiationProcessor`, `IValidateQueryParamPrefill` | 3 data, feedback, 2 pdf, gateway | stateless, `instances/create` (501 stub), query-param prefill | Large |
| subform-test | 7 / 17 | `IDataWriteProcessor`, 2 `IFormDataValidator`, `IValidator`, `IDataElementValidator` | data → pdf | subform, attachments, data-element validator | Large |
| service-task | 1 / 5 | `IServiceTask` `FailServiceTask` | custom `fail`, `eFormidling`, `subformPdf` task types | custom service tasks, eFormidling, subform | Out |
| process-transition-test | 1 / 22 | `IServiceTask`, `IOnTaskEndingHandler` | `scenario` service task, `signing` | custom service task, signing, task-end hook | Out |
| signing-test, signering-brukerstyrt | 3 / 4, 2 / 2 | `IInstantiationProcessor`; `ISigneeProvider` ×2, `IProcessExclusiveGateway` | `signing` | signing | Out |
| payment-test | 1 / 5 | `IOrderDetailsCalculator`, `IDataProcessor` | `payment` | payment | Out |
| frontend-test | 44 / 250 | 22 registrations (options providers, user actions, `pdfIfRequested` service task, …) | 5 data, 2 confirmation, `pdfIfRequested`, 3 gateways | almost everything | Out |
| component-library | 28 / 85 | `IDataListProvider`, `IExternalApiClient`, `IDataWriteProcessor`, `IFormDataValidator`, `IInstantiationProcessor` | 2 data, 2 pdf | lookups, data lists, file and image upload, external API | Out |

Inventory command (registrations, task types, component types per app): read
`altinn-studio/src/test/apps/*/App/Program.cs`, `config/process/process.bpmn` and `ui/**`.

## expression-validation-test in detail (recommended)

Source: `altinn-studio/src/test/apps/expression-validation-test/App/`.

- **Custom code**: one class. `Program.cs:10` registers `AllTagsValidator`
  (`logic/Validation/AllTagsValidator.cs:8-55`): on `Task_1`, when `SF_validatetags` is true, for each option of
  `applicationdocs` not present as a tag on a `vedlegg-cv` data element, an error with the description
  `Du må laste opp '<label>'` on `root.vedlegg`. `Program.cs:41` adds `AddAltinnCodelists()`.
- **Model**: `models/skjema.schema.json` (119 lines) plus `skjema.cs`/`skjema.xsd`, which Go does not need.
  `validation.json` (78 lines) has 7 expression validations, two with `argv`, one with a `concat`/`text` message.
  Schema features: `integer` with `minimum: 15`, `format: idn-email`, arrays with `minItems: 0`.
- **Metadata**: `config/applicationmetadata.json`: `skjema` is `application/xml` (must become `application/json`),
  `shadowFields: {prefix: "SF_"}`, two attachment types `Vedlegg` and `vedlegg-cv` (pdf/png/jpeg, max 10, 25 MB),
  `onEntry.show: select-instance` (Go has `GET instances/{partyId}/active`; both specs intercept it to `[]`).
- **Process**: `Task_1` (data) → `PdfTask_Task_1` (pdf, `autoPdfTaskIds`) → end. No gateways, no actions.
- **Layouts**: `ui/Task_1/layouts/CV.json` (445 lines), `Skjul felter.json` (111). Components: Input, TextArea,
  Datepicker, Dropdown, Radiobuttons, Checkboxes, RepeatingGroup (nested, with `hiddenRow`), FileUpload ×2,
  NavigationBar/Buttons, Button. Options: `kjønn` (`CV.json:102`) and `kommuner` (`CV.json:172`) come from the SSB
  code list providers (`src/App/codelists/src/Altinn.Codelists/SSB/Extensions/ServiceCollectionExtensions.cs:22,31`,
  an outbound call to SSB); `applicationdocs` and `cert` are static files in `options/`. FileUpload `vedlegg-cv`
  (`CV.json:205-223`, list binding `root.vedlegg`, tags from `applicationdocs`) is outside the group; `Vedlegg`
  (`CV.json:351-368`, tags from `cert`) is inside the `arbeidserfaring` group.
- **Settings**: `AppSettings.RemoveHiddenData`, `RequiredValidation`, `ExpressionValidation` are true
  (`appsettings.json:13-15`), the Go defaults.

Tests (`src/App/frontend/test/e2e/integration/expression-validation-test/`):

| Test | Lines | Needs beyond Go today |
| --- | --- | --- |
| `expression-validation.ts` "should show validation messages" | 15-65 | `kjønn` ("Mann") and `kommuner` (/Oslo/) options; submit to receipt |
| "should ignore hidden fields" | 67-105 | the same; expects exactly 6 items in the error report (frontend issues; backend `Required`/`Expression`/`DataAnnotations` are ignored by the frontend, `src/App/frontend/src/features/validation/index.ts:24-28`) |
| "should show validation messages for repeating groups" | 107-167 | **upload** in group row (`:133-135`) and **tag** (`:136`) |
| "should work with hiddenRow" | 169-259 | **upload** (`:226-228`) and **tag** (`:230`) |
| "should handle component lookups and hidden state in repeating groups" | 261-317 | nothing new (rewrites `validationconfig` in the browser) |
| `tags-validation.ts` "should update validations when saving tags" | 11-82 | **upload** ×3, **tags** ×4, the ported `AllTagsValidator` re-run after a tag change; checks the C# description text verbatim |

Backend-specific assumptions in the tests: none on XML or Swagger. The only backend text checked is the validator's
description in `tags-validation.ts:18-20` (a Go validator can return the same with `WithDescription`). The submit
in tests 1–2 goes through `process/next`, where Go runs its stricter JSON Schema validation (`format`, `enum`,
`minItems`; `docs/m2-schema-validation-notes.md`); the data the tests submit should pass **[unverified]**.

## navigation-test-subform in detail (second)

Source: `altinn-studio/src/test/apps/navigation-test-subform/App/`. No `logic/` folder; `Program.cs` registers nothing.
Data types `model` (autoCreate) and `subform` (maxCount 10, `allowInSubform`); folders `ui/Task_1` (14 pages),
`ui/subform` (3 pages); `ui/Settings.json` has `taskNavigation` with a receipt entry. Process: data → pdf →
confirmation (`confirm`) → end.

Spec `navigation-test-subform/navigation.ts` (757 lines): "preserves UI settings through the backend" (`:11-56`,
asserts that `altinnAppGlobalData.ui.folders.*.pages` keeps `navigationTitle`, `hideAppNameInPdf`,
`groups[].expandedByDefault`, then adds a car), "navigation component on desktop/tablet/mobile" (`:68-`),
"navigation with subform on …" (`:330-`, adds and edits subform rows), "validates returns, …" (`:575-757`).
Percy snapshots are no-ops without a token.

Gap: `POST .../data/type/{dataType}` for a form data type with the JSON body and `DataPostResponse`
(`src/App/frontend/src/core/queries/queries.ts:120`), `DELETE .../data/{id}` (`queries.ts:132`), validation and task
finalization over several elements of the subform type with the `subform` folder's layout, and checking that global
data passes the folder settings through. Size: M (1–2 weeks). It is the better target after attachments, since
subform reuses the same create/delete routes.

## anonymous-stateless-app (third)

Small specs (4 files, 177 lines), but every test runs without a user (`cyUser: null`) against
`v1/data/anonymous?dataType=default` (`anonymous.ts:32`), with a C# `ProcessDataRead` that fills fields
(`logic/DataProcessing/DataProcessor.cs`). Gap: the anonymous index and app files, stateless GET/POST data, a data
read hook, stateless validation. Size: M. No Storage or process is involved, so it tests little of M1–M3.

## Recommendation

Convert **expression-validation-test** to a Go app, in two steps:

1. **Now, no runtime change**: the three tests that do not upload (`expression-validation.ts` tests 1, 2 and 5).
   They exercise what M1–M3 built: instantiate, PATCH, required, `validation.json` (with `argv`), JSON Schema, hidden
   components and fields, nested repeating groups with `hiddenRow`, hidden-data removal, `process/next` with the
   backend validation, the PDF task and the receipt. The only thing to replace is the SSB code lists, which become
   two static files in the app (`options/kjønn.json`, `options/kommuner.json`), a conversion choice and not a runtime
   feature. The suite has no test filter, so either run the whole file and expect tests 3–4 to fail, or run a local
   copy of the spec with `it.skip` on 3–4 (not committed to the monorepo).
2. **Then attachments**, the M4 item the README already lists (`README.md:239`), to run all 6 tests. That
   gives the M4 attachments work a ready conformance test.

No other app has a subset that runs on today's runtime with no runtime change.

### Gap list

Step 1 (3 tests):

| Item | Where | Size |
| --- | --- | --- |
| G1 Static `kjønn` (`1` Mann, `2` Kvinne) and `kommuner` (at least an `0301` Oslo entry, ideally the SSB list frozen once) option files | the converted app's `App/options/` | XS |
| G2 Run script for another app: `scripts/run-example.sh` hard-codes `APP=go-form-app` and `examples/form-app` (`scripts/run-example.sh:25-28`); add `APP`/`EXAMPLE_DIR` parameters or a second script | `scripts/` | XS |
| G3 Check that `api/options/kj%C3%B8nn` resolves to `options/kjønn.json` (ServeMux unescapes path values) | `internal/api/resources.go:158` | XS **[unverified]** |

Step 2 (all 6 tests):

| Item | .NET reference | Size |
| --- | --- | --- |
| G4 `POST .../data/{dataType}` and `/data/type/{dataType}` for binary data types: raw body, filename from `Content-Disposition`, allowed content types, `maxSize`, `maxCount`, `DataPostResponse` (`newDataElementId`, `instance`, `validationIssues`, `newDataModels`) or `DataPostErrorResponse`; Storage `CreateData` already exists | `src/App/backend/src/Altinn.App.Api/Controllers/DataController.cs:178-`, `Models/DataPostResponse.cs` | M (3–5 days) |
| G5 `DELETE .../data/{dataGuid}` for attachments (with the same response type); Storage `DeleteData` exists | `DataController.cs:750-` | S (1–2 days) |
| G6 `PUT .../data/{dataGuid}/tags` with incremental validation in the response (`SetTagsResponse`); a Storage client call to update the data element's tags | `Controllers/DataTagsController.cs:243-` (calls `_dataClient.Update`, then `ValidateIncrementalFormData`) | S–M (2–3 days) |
| G7 Re-run task validators after upload, delete and tag change, and give task validators the current data elements with tags (the Go accessor has `Instance()`) | `ValidationService.ValidateIncrementalFormData` | S |
| G8 Port `AllTagsValidator` as `a.Task("Task_1").Validate(...)`, reading `options/applicationdocs.json` itself (no options service for app code) and returning `WithDescription("Du må laste opp '…'")` | `AllTagsValidator.cs:17-54` | XS |
| G9 Optional: default data-element validation (min/max count, content type) at `process/next`, and `shadowFields` stripping at task end. The tests do not need them | `DataElementValidator`, shadow fields in .NET task end | S each |

## Conversion plan

1. In this worktree, add `examples/expression-validation-test/` beside `examples/form-app/`: a `main.go` that calls
   `app.New(app.WithFiles(os.DirFS("."), "."))` and `a.Run`, and an `App/` copied from
   `altinn-studio/src/test/apps/expression-validation-test/App/` keeping only `config/`, `models/skjema.schema.json`,
   `models/skjema.validation.json`, `options/`, `ui/` and `wwwroot/`. Drop `*.cs`, `*.xsd`, `App.csproj`,
   `Program.cs`, `appsettings*.json`, `Properties/`, `JWTValidationCert.cer`.
2. In `config/applicationmetadata.json`, change `skjema.allowedContentTypes` to `["application/json"]`. Keep
   `id: ttd/expression-validation-test` (the tests navigate there), `classRef` (the frontend reads the schema root
   from it) and `shadowFields`.
3. Add `options/kjønn.json` and `options/kommuner.json` (G1).
4. Users: the tests log in as `default` = Ola Nordmann, party `12345.512345`
   (`test/e2e/config/localtest.json:6-8`), by `POST /Home/LogInTestUser` with `action=reauthenticate`
   (`test/e2e/support/auth.ts:198-215`). That user is in the stack's built-in seed
   (`localtest-research/localtest/components/register/testdata/testData.json`: userId 12345, partyId 512345). Whether
   minimal mode loads that seed is **[unverified]**; if not, add a `wwwroot/testData.json` with him, the way the
   form app adds Gunnar Skjema.
5. Generalise the run script (G2), start the stack and the app the same way as `go-form-app`
   (`scripts/localtest-up.sh`, then the run script), check that `PUT localtest/api/apps/ttd/expression-validation-test`
   answers 200. The Go app serves the frontend bundle itself from `APP_FRONTEND_DIST` on the same origin, so no
   frontend dev server or `--dev-frontend` route is needed; the bundle must be built from the same commit as the
   specs (the copy in `scripts/.run/frontend-dist` is what M3 used).
6. Smoke by hand in Chromium (fill, submit, receipt), then run Cypress (below) for tests 1, 2 and 5.
7. Build G4–G8 with unit tests, port `AllTagsValidator` into `main.go`, run all 6 tests. Record the result in an
   `m4-…-result.md` the way M1–M3 did.

### Running the Cypress tests against the Go app

From `altinn-studio/src/App/frontend` (in a frontend worktree; the main checkout has no `node_modules` and no
`dist`):

```sh
yarn --immutable
yarn cypress install                 # once per Cypress version: package.json pins 15.20.1, ~/.cache/Cypress has only 15.15.0
yarn build                           # only if the bundle the Go app serves should be this checkout's
yarn cy:run:localtest --browser "$CHROME_PATH" \
  --spec 'test/e2e/integration/expression-validation-test/expression-validation.ts'
```

- `cy:run:localtest` is `cypress run --env environment=localtest` (`package.json:22`); it reads
  `test/e2e/config/localtest.json`, base URL `http://local.altinn.cloud:8000`. The localtest-research stack has the
  same wrapper, `localtest-research/localtest/run-cypress.sh` (set `MONOREPO` when running from a worktree).
- Cypress finds Chromium only by path: pass `--browser "$CHROME_PATH"` (here
  `/usr/local/libexec/agent-browser/chrome`).
- The app is found as `ttd/expression-validation-test`, so the Go app must be registered under that name, and no
  .NET app of the same name may be registered at the same time.
- The suite fails a test on any console error (`test/e2e/support/index.ts:14,48`), so a 404/501 the frontend logs
  counts as a failure.
- The test README's `studioctl run --dev-frontend` path is for .NET apps; with the Go app it is replaced by the run
  script.

## Not verified

Nothing here was run. In particular: that the Go runtime renders this app's layouts without a startup refusal
(it refuses to start on files it cannot use), that the three step-1 tests pass, the user seed in minimal mode, the
JSON Schema validation at `process/next` on the submitted data, and the size estimates (judgement from the .NET
controllers and the Go Storage client, not from a breakdown).
