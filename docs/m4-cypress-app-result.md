# M4 step 1: expression-validation-test on the Go runtime

Done 2026-12-12. Step 1 of the plan in [`m4-cypress-app-candidates.md`](m4-cypress-app-candidates.md): convert the
Cypress test app `ttd/expression-validation-test` to a Go app with no runtime change, walk it by hand in Chromium, and
run its Cypress specs against it. Nothing under `app/`, `internal/` or the other public packages was changed.

Result: **the three tests that do not upload pass unchanged**, against the frontend's own specs and the bundle in
`scripts/.run/frontend-dist` (built from `c2519eb667`). The three others fail where expected: the first upload
(`POST .../data/Vedlegg` answers 405) and the missing port of `AllTagsValidator`.

## Cypress results

Run from a worktree of `Altinn/altinn-studio` at `c2519eb667` (`/home/agent/code/.worktrees/as-cypress`), unmodified
specs (no `it.skip` was needed: the specs were run whole and the upload tests fail on their own):

```sh
cd /home/agent/code/.worktrees/as-cypress/src/App/frontend
yarn --immutable && yarn cypress install
yarn cy:run:localtest --browser "$CHROME_PATH" --spec test/e2e/integration/expression-validation-test/expression-validation.ts
yarn cy:run:localtest --browser "$CHROME_PATH" --spec test/e2e/integration/expression-validation-test/tags-validation.ts
```

No environment variable had to change: `test/e2e/config/localtest.json` already points at
`http://local.altinn.cloud:8000`, the app URL is `${baseUrl}/ttd/expression-validation-test`
(`test/e2e/support/start-app-instance.ts:107-111`), and the default user Ola Nordmann (`12345.512345`) logs in with
`POST /Home/LogInTestUser`, `action=reauthenticate`.

| Spec | Test | Result | Reason |
| --- | --- | --- | --- |
| `expression-validation.ts` | should show validation messages | **pass** (2 of 2 runs) | |
| | should ignore hidden fields | **pass** (2 of 2) | |
| | should show validation messages for repeating groups | fail (both attempts, both runs) | Upload: `Timed out ... Expected to find element: input[id^=attachment-tag]` at `expression-validation.ts:136`. The upload at `:133-135` got **405** from `POST /ttd/expression-validation-test/instances/512345/{guid}/data/Vedlegg?language=nb`; the frontend shows "Filen test.pdf kunne ikke lastes opp" and logs `Failed to upload attachment: Request failed with status code 405`. [Screenshot](m4-evidence/cypress-repeating-groups-failed.png) |
| | should work with hiddenRow | fail (both) | The same 405 at `:226-228`, then the same timeout at `:229`. [Screenshot](m4-evidence/cypress-hiddenrow-failed.png) |
| | should handle component lookups and hidden state in repeating groups | **pass** (2 of 2) | |
| `tags-validation.ts` | should update validations when saving tags | fail (both attempts) | Fails before any upload: `Unable to find an element with the text: Du må laste opp 'Vitnemål'` at `tags-validation.ts:17`. That issue comes from the C# `AllTagsValidator`, which is a TODO in `examples/expression-validation-test/main.go` (G8). Had it been ported, the test would stop at the upload at `:22` (405, as above). [Screenshot](m4-evidence/cypress-tags-validation-failed.png) |

Screenshots of the latest runs are in `as-cypress/src/App/frontend/test/screenshots/` and JUnit reports in
`.../test/reports/`; copies of the first attempt of each failure are in [`m4-evidence/`](m4-evidence/). Videos are
off (`cypress.config.js:148` records only with `CYPRESS_RECORD_VIDEO=true` in `.env`).

Running both specs in one `cypress run` crashed Cypress when it opened the browser for the second spec
(`Error: * is not a valid URL` from `chrome-remote-interface/lib/chrome.js:94`, Cypress 15.20.1 with Chrome for
Testing 158). Each spec run on its own works, so run them one `--spec` at a time here. This is the Cypress/Chromium
combination of this machine, not the app.

## Manual walk in Chromium

As Ola Nordmann through the front door, with the normal login form (screenshots:
[filled CV page](m4-evidence/manual-cv-filled.png), [receipt](m4-evidence/manual-receipt.png)). No console message and
no failed request in either instance, apart from the uploads, which were not tried by hand.

- Instantiation: `GET instances/512345/active` → 200 `[]`, `POST instances` → 201, then `enriched`,
  `bootstrap-form/Task_1`, and a first PATCH from the frontend (`/root`: `null` → `{"SF_validate-tags": false}`, the
  default of the radio group).
- Options: `kjønn` (Mann/Kvinne) and `kommuner` (Oslo first) fill the dropdowns.
- `validation.json`: the under-18 warning with `argv` (17 and 15 show it, 14 and 18 not), "E-post må slutte med
  '@altinn.no'", the `concat`/`text` message "Telefonnummer må starte med '9'", "Beskrivelse kan ikke være flink" and
  "... kult" in the nested group, the date comparison in the group row.
- JSON Schema: "Minste gyldig tall er 15" for 14, "Feil format eller verdi" for the e-mail `asdf`.
- Instance 1, everything filled → `PUT process/next` → 200, receipt with the PDF link.
- Instance 2: one `arbeidserfaring` row with errors (`flink`, from after to, a project with `kult`), all seven
  personal fields hidden with the checkboxes, and the whole row hidden through "Skjul rad basert på stilling" →
  submit → 200 and receipt, so the backend skipped the issues of hidden components and the hidden row. Stored data
  after the end: `arbeidserfaring: []` (the hidden row was removed at task end), the hidden personal fields `null`,
  **and the `SF_` fields still there** (see gap 3).

## What was converted, file by file

Source: `altinn-studio/src/test/apps/expression-validation-test/App/` at `c2519eb667`. Target:
`examples/expression-validation-test/`.

| File | How |
| --- | --- |
| `main.go` | New. `app.New(app.WithFiles(os.DirFS("."), "."))` and `a.Run`, nothing else. A TODO with the spec of `AllTagsValidator` and a sketch with `a.Task("Task_1").Validate` |
| `App/config/applicationmetadata.json` | Copied. One change: `skjema.allowedContentTypes` `application/xml` → `application/json`. `id`, `classRef` (`Altinn.App.Models.skjema`), `shadowFields`, `onEntry.show: select-instance`, the attachment types `Vedlegg` and `vedlegg-cv` and the all-false `partyTypesAllowed` (= all allowed) unchanged |
| `App/config/process/process.bpmn` | Copied unchanged: data `Task_1` → pdf service task `PdfTask_Task_1` (`autoPdfTaskIds` `Task_1`) → end. The Go BPMN reader takes it as it is |
| `App/config/authorization/policy.xml` | Copied unchanged (the old example policy: REGNA/DAGL and `[ORG]`; the localtest PDP permits everything, so it is not exercised) |
| `App/config/texts/resource.nb.json` | Copied unchanged |
| `App/models/skjema.schema.json`, `skjema.validation.json` | Copied unchanged. The schema is already the one the runtime uses; `skjema.cs` and `skjema.xsd` are dropped |
| `App/options/applicationdocs.json`, `cert.json` | Copied unchanged |
| `App/options/kjønn.json`, `kommuner.json` | **New** (G1), replacing `services.AddAltinnCodelists()` (`Program.cs:41`). Frozen once from SSB KLASS on 2026-12-12 (`data.ssb.no/api/klass/v1/classifications/{2,131}/codesAt?date=2026-12-12&language=nb`), mapped as .NET's `ClassificationCodelistProvider` does: `value` = `code`, `label` = `name` (no description). 2 and 358 entries; Oslo is `0301` "Oslo - Oslove" (the test matches `/Oslo/`) |
| `App/ui/` | Copied unchanged: `Task_1/Settings.json`, `Task_1/layouts/CV.json`, `Task_1/layouts/Skjul felter.json`, `footer.json`. The runtime accepts every component of both layouts at startup |
| `App/wwwroot/login.html` | Copied unchanged (Cypress placeholder page; served at `/ttd/expression-validation-test/login.html`) |
| no `wwwroot/testData.json` | Deliberate: the .NET app has none either. With no test data from this app the localtest Register adds its built-in seed (Ola Nordmann `12345`/`512345` and the others) to the users of `go-form-app` |
| Dropped | `App.csproj`, `Program.cs`, `appsettings*.json` (`RemoveHiddenData`, `RequiredValidation`, `ExpressionValidation` are true, the Go defaults), `Properties/`, `models/skjema.cs`, `models/skjema.xsd`, `logic/Validation/AllTagsValidator.cs` (TODO, see G8) |

What could not be carried over one to one:

- **SSB code lists** become static files. .NET fetches them live, per request date, and takes query parameters
  (`level`, `variant`, `selectCodes`, `orderBy`, `parentCode`, `date`, `language`; the fallback to `nb` for other
  languages). The Go app answers only the frozen `nb` list; `?language=en` gets the same Norwegian labels. The layouts
  here pass no parameters.
- **AllTagsValidator**: not ported (attachments are step 2). Everything it needs except the attachments themselves
  exists today: `a.Task("Task_1").Validate` runs in the PATCH response, `instance.DataElement.Tags`, and
  `validation.Issue.WithDescription`; the options file must be read by the app itself.
- **FileUpload**: both components stay in the layouts. Without an upload the frontend makes no request for them and
  shows "Antall filer 0/10"; an upload gets the 405 above and an error message under the component.

## Scripts

`scripts/run-example.sh` and `scripts/stop-example.sh` take `EXAMPLE` (a folder under `examples/`, default
`form-app`). Org and app come from the `id` of the example's `applicationmetadata.json`; the port defaults to 5005
for `form-app` and 5006 for `expression-validation-test` (`PORT` overrides, and other examples must set it); the binary
is `scripts/.run/$EXAMPLE`. Without `EXAMPLE` both scripts do what they did (`ttd/go-form-app`, 5005,
`scripts/.run/form-app`, the same pid and log files), so the smoke scripts are unchanged. The default path was not
re-run, to leave the running `go-form-app` alone; `shellcheck` is clean.

```sh
EXAMPLE=expression-validation-test scripts/run-example.sh    # build, start on 5006, register ttd/expression-validation-test
EXAMPLE=expression-validation-test scripts/stop-example.sh   # deregister and stop
```

G3 holds: `GET api/options/kj%C3%B8nn`, `.../kj%c3%b8nn` and the raw `.../kjønn` all answer 200 with the two
entries (ServeMux unescapes the path value before `resources.go` looks the file up).

## Runtime gaps and behaviour differences

Most important first.

1. **No `POST .../data/{dataType}` (G4).** The frontend uploads with
   `POST {org}/{app}/instances/{partyId}/{instanceGuid}/data/{dataTypeId}?language=nb`, the raw file as body,
   `Content-Type` from the file and `Content-Disposition: attachment; filename=<encoded name>`
   (`src/App/frontend/src/core/queries/queries.ts:57-75`), and expects `DataPostResponse`
   (`newDataElementId`, `instance`, `validationIssues`, `newDataModels`). Go answers **405 with an empty body**: the path
   matches the pattern `GET .../data/{dataGuid}` (`internal/api/instances.go:30`), so `emptyUnmatched`
   (`internal/api/api.go:300-`) gives 405. .NET: `DataController.Post`, `[HttpPost("{dataType}")]` and
   `[HttpPost("type/{dataType}")]` (`src/App/backend/src/Altinn.App.Api/Controllers/DataController.cs:178-190`), 201
   with `DataPostResponse`. Blocks tests 3, 4 and `tags-validation.ts`.
2. **`AllTagsValidator` not ported (G8)** and, behind the upload, **no `PUT .../data/{id}/tags` (G6)** and **no
   `DELETE .../data/{id}` (G5)** (`queries.ts:85-117`; .NET `DataTagsController.cs:243`, `DataController.cs:750-759`).
   Not reached in this run, since the upload fails first. `tags-validation.ts` also needs the task validator re-run
   after an upload, a tag change and a delete, with the current tags (G7).
3. **`shadowFields` are not stripped at task end (G9).** After `process/next` the stored `skjema` still has
   `SF_skjul-felter`, `SF_skjul-arbeidsgiver`, `SF_skjul-prosjekt` and `SF_validate-tags`. .NET removes every property
   whose JSON name starts with the prefix, at any depth, when the task ends, and with `saveToDataType` saves the
   stripped copy as a new element instead (`Altinn.App.Core/Internal/WorkflowEngine/Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:126-163`,
   `Helpers/JsonSerializerIgnorePrefix.cs:20-45`). The metadata passes `shadowFields` through
   (`internal/appfiles/metadata.go:102`) but nothing reads it. No Cypress test checks the stored data, so the tests do
   not see it.
4. **No `GET instances/{partyId}/{instanceGuid}`** (404; only `/enriched` exists, `internal/api/instances.go:27`).
   .NET: `InstancesController.cs:149`. The frontend of this commit does not call it (it uses `enriched`); a script or
   another client would.
5. **No app options providers.** Fine for this app after the conversion, but any app that registers code lists in
   code (SSB, Kartverket, `IAppOptionsProvider`) has to freeze them as files, losing query parameters, dates and
   languages (see above).

Checked and the same as .NET, as far as this app shows: the initial form data (`{"root": null}`), `null` for every
schema property in `newDataModels` (the recorded .NET app does the same, `docs/m1-reference/flow.har`), the backend
ignoring issues of hidden components and hidden rows at `process/next`, hidden-row removal at task end, the stricter
JSON Schema check at `process/next` (the submitted data of tests 1, 2 and the manual runs passed it), the PDF task and
the receipt.

## For docs/dotnet-oddities.md

- **Frontend: an empty integer field shows a minimum error on load.** `alder` is `null` in the data from the backend
  (both runtimes send the `null`), and the frontend's schema validation runs Ajv with `coerceTypes: true`
  (`src/App/frontend/src/features/validation/schemaValidation/schemaValidationUtils.ts:17`), which turns `null` into
  `0` for `type: integer`. So the untouched "Alder" field is marked invalid with "Minste gyldig tall er 15" as soon
  as the form opens. The Go runtime does the same as .NET here (it sends `null`); no shared test covers it. The tests
  only look at the field after typing, so they pass.
- **.NET shadow-field stripping also drops every `null`.** `JsonSerializerIgnorePrefix` serializes with
  `DefaultIgnoreCondition = WhenWritingNull` (`Altinn.App.Core/Helpers/JsonSerializerIgnorePrefix.cs:31`) and
  deserializes back, so it is a no-op for the nulls of a C# model, but a Go port that strips on JSON must not copy the
  null-dropping by accident (or must, if the stored JSON is compared). Its comment says "TODO: Use reflection or code
  generation instead of JsonSerializer" (`CommonTaskFinalization.cs:127`).
- **`AllTagsValidator` reads `SF_validatetags`**, the C# name of the JSON property `SF_validate-tags`
  (`logic/Validation/AllTagsValidator.cs:23`, `models/skjema.cs`); a Go port reads the JSON name. Not a bug, but a
  reminder that app code ported from C# must translate property names.

## For docs/to-discuss.md

- **Frozen SSB lists.** The Go app ships a copy of SSB's `kjønn` and `kommuner` as of 2026-12-12. Keep that for test
  apps, or should the runtime get a small code-list provider (an `options` hook, or a built-in SSB client like
  `Altinn.Codelists`)? Apps in production use `AddAltinnCodelists` and expect current lists.
- **Test users of the converted app.** The app has no `testData.json`, as the .NET app, so the localtest Register now
  serves its whole seed beside `go-form-app`'s two users while this app is registered (the Register rule: only when
  every app posts test data is the seed left out). Should the Go example rather ship a `testData.json` with Ola
  Nordmann, to keep the user list small and deterministic?
- **Keeping the frontend worktree.** `/home/agent/code/.worktrees/as-cypress` (altinn-studio at `c2519eb667`, with
  `node_modules` and the Cypress 15.20.1 binary in `~/.cache/Cypress`) was left for step 2, which re-runs all six
  tests. Remove it with `git -C /home/agent/code/altinn-studio worktree remove --force /home/agent/code/.worktrees/as-cypress`
  when no longer needed.
- **Instances left in Storage.** The Cypress runs and the manual walk created about 20 instances of
  `ttd/expression-validation-test` for party 512345 that were not deleted (the specs do not clean up; the smoke scripts
  do). Harmless in localtest.

## Next

Step 2 of the plan: G4–G7 in the runtime with unit tests, then G8 in `main.go`, then all six tests. G9
(shadow fields) is independent and small.
