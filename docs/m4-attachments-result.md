# M4 attachments (A1–A5): result

Done 2026-12-13. Part 3 of [`design/m4.md`](../design/m4.md), work packages A1–A5, with the open questions O7–O12 at
their recommended defaults. Target: all six Cypress tests of the converted app `examples/expression-validation-test`
(step 2 of [`m4-cypress-app-candidates.md`](m4-cypress-app-candidates.md), gaps G4–G9).

Result: **all six tests pass**, three times each (one run of each spec right after the build, then two more of each
spec), against the frontend's own unmodified specs. `scripts/smoke-m4-attachments.sh` passes (66 checks) against the
same app on localtest. Nothing was committed.

## Cypress

Run as in [`m4-cypress-app-result.md`](m4-cypress-app-result.md): from `/home/agent/code/.worktrees/as-cypress`
(altinn-studio at `c2519eb667`), `yarn cy:run:localtest --browser "$CHROME_PATH" --spec <spec>`, one spec per run,
app started with `EXAMPLE=expression-validation-test scripts/run-example.sh` (port 5006).

| Spec | Test | Before (step 1) | Now |
| --- | --- | --- | --- |
| `expression-validation.ts` | should show validation messages | pass | **pass** (3 of 3 runs) |
| | should ignore hidden fields | pass | **pass** (3 of 3) |
| | should show validation messages for repeating groups | fail: upload 405 | **pass** (3 of 3) |
| | should work with hiddenRow | fail: upload 405 | **pass** (3 of 3) |
| | should handle component lookups and hidden state in repeating groups | pass | **pass** (3 of 3) |
| `tags-validation.ts` | should update validations when saving tags | fail: no AllTagsValidator, then 405 | **pass** (3 of 3) |

The spec of `expression-validation.ts` takes 45 s, `tags-validation.ts` 8 s. No test needed a retry.

## What was built

### Routes (`internal/api/attachments.go`, registered from `instanceRoutes` in `instances.go`)

| Route | .NET | Go |
| --- | --- | --- |
| `POST instances/{p}/{g}/data/{dataType}` and `.../data/type/{dataType}` | `DataController.Post` (`DataController.cs:177-415`) | `handleUpload` |
| `DELETE instances/{p}/{g}/data/{dataGuid}` | `DataController.Delete` (`:750-846`) | `handleDeleteData` |
| `PUT instances/{p}/{g}/data/{dataGuid}/tags` | `DataTagsController.SetTags` (`DataTagsController.cs:243-310`) | `handleSetTags` |

Every route starts with the Storage read of the instance with the user's token (`loadInstance`), as
`design/authorization.md` requires: its 401/403/404 is the answer, before the data type, the body or anything else is
looked at (`TestAttachmentRoutesReadStorageFirst`).

**Upload**, in .NET's order: Storage read → data type (unknown: 400 "Data Type Not Found") → a form data type
(classRef) answers **501** (see differences) → `GetCreateProblem` checks: `ref-data-as-pdf` 403, task binding 409
"Conflict with Current Task", archived/deleted 409, `allowedContributors` 403, process not idle 409
"Instance mutation blocked." (`instance-processing`), `maxCount` reached 409 "Max Count Exceeded",
`disallowUserCreate` for a non service owner 400 → no current task 409 → `DataRestrictionValidation` (first failure
400 "File validation failed", detail "Common checks failed", `uploadValidationIssues` with .NET's codes and texts,
source `DataRestrictionValidation`): no Content-Disposition, `Content-Length` above `maxSize`, no file name, no dot,
no Content-Type, Content-Type neither `application/octet-stream` nor the extension's MIME type or alias (the table of
`MimeTypeMap.cs`, generated into `internal/api/mimetypes.go`), Content-Type not in `allowedContentTypes` →
missing Content-Type 400 → body read through `http.MaxBytesReader` with `maxSize` (2000 MB without one): over 413
"Request too large", empty 400 "Invalid data" → the app's file analysers and validators (400 "File validation
failed" / "File validation failed") → `CreateData` with the user's token → the app's task `OnDataWrite` hooks with the
new element as an element change, calculations and the save of what they changed → validation only when
`ignoredValidators` is given → 200 `DataPostResponse` (`newDataElementId`, `instance`, `validationIssues`,
`newDataModels`).

File name (O7): `filename*` before `filename`, quotes trimmed, **percent-decoded** (`url.PathUnescape`, raw when it
does not decode), then `/` and NUL replaced by `_` (Linux `Path.GetInvalidFileNameChars`). The frontend's
`encodeURIComponent("Mitt vedlegg æ.pdf")` is stored as `Mitt vedlegg æ.pdf` (checked in Storage by the smoke
script).

**Delete**: Storage read → element (404 "Data Element Not Found") → `GetDeleteProblem` (the common checks, the main
form data element with min = max = 1: 400 "Cannot Delete main data element", `disallowUserDelete` 400) → no current
task 409 → task `OnDataWrite` hooks with the deletion (the element is gone from `DataElements()` and readable in
`Previous()`) → `DeleteData` → save of what the hooks changed → validation when `ignoredValidators` is given → 200
`{instance, validationIssues, newDataModels}`. Form data elements other than the main one can be deleted, as in .NET.

**Tags**: Storage read → body (`{"tags": [...]}` required; each tag `^[\p{L}\-_]+$`, else 400 "Invalid tag name") →
element (404 "Data element not found") → data type (500 when missing) → the common checks → tags made distinct
(ordinal) → `UpdateDataElement` (Storage `PUT dataelements/{id}`) → the new tags on the instance the validators see →
with `ignoredValidators` (the frontend always sends it) an incremental validation → 200 `{tags, validationIssues?}`
(`validationIssues` left out when no validation ran, as .NET's `WhenWritingNull`).

Locks: like .NET, neither delete nor tags looks at `locked` (oddity A22); Storage ignores the lock too
(`IgnoreLock = true`). PATCH now runs the same common checks (`dataAccessProblem`, .NET `GetUpdateProblem`), so it also
refuses `ref-data-as-pdf` and a data type with `allowedContributors` for a user, which it did not before.

### Storage client and fake (`internal/platform/storage`)

- `UpdateDataElement(ctx, instanceID, el)`: `PUT instances/{id}/dataelements/{dataId}` with the whole element, as
  `DataClient.Update`. Storage copies only `locked, refs, references, tags, userDefinedMetadata, metadata,
  deleteStatus, lastChanged, lastChangedBy` from the body (`ST/Controllers/DataController.cs:1196-1340`).
- File names: Storage URL-decodes the Content-Disposition file name once (`ST/Helpers/DataElementHelper.cs:112,126`),
  so the client now sends it percent-encoded (`storage.ContentDisposition`); before, `a+b.pdf` would have been stored
  as `a b.pdf`. Checked against the localtest Storage: `my file+æ.pdf` round-trips.
- Fake: `UpdateDataElement` with Storage's rules (path/body mismatch 400, data type change 400, 404, non-idle process
  409 as `updatedataelement.sql:86-89`, only the listed properties copied); optional `TaskBindings` and
  `AutoDeleteOnProcessEnd` maps make `CreateData`, `ReplaceData`, `DeleteData` and `UpdateDataElement` refuse a
  task-bound data type outside its tasks with 409 `task_binding_conflict`, as Storage does.
- Checked by hand against the running localtest Storage with the app and Ola Nordmann's token on an own instance:
  upload (201 from Storage, decoded name stored), tags (stored, distinct), refused uploads (no Storage call), delete
  (gone). The smoke script repeats all of it.

### Application metadata (`internal/appfiles/model.go`)

New fields of `DataType`: `minCount`, `maxSize` (`*int`, MB), `allowedContentTypes`, `allowedContributors` /
`allowedContributers` (the older one wins when set, as `AllowedContributorsHelper.cs:12-21`), `actionRequiredToRead`,
`actionRequiredToWrite` (passed through: Storage checks them with the PDP), `enableFileScan`,
`validationErrorOnPendingFileScan`, `enabledFileAnalysers`, `enabledFileValidators`, and `appLogic.disallowUserCreate`,
`disallowUserDelete`, `shadowFields {prefix, saveToDataType}`. Startup refuses negative `maxCount`/`minCount`/`maxSize`,
`minCount > maxCount` (when `maxCount > 0`), a contributor entry without `kind:` (A24) and
`shadowFields.saveToDataType` (not supported).

### Public hooks (`app/files.go`, `app/task.go`, `app/hooks*.go`, `internal/api/hooks.go`)

- `a.FileAnalyzer(id, func(ctx, *app.File) (app.FileAnalysis, error))` and
  `a.FileValidator(id, func(ctx, *app.FileCheck) ([]validation.Issue, error))`, registered and checked like the other
  hooks (file:line in errors, sealing). `FileCheck` has the file **and its bytes** (O10) and the analyses. A validator
  refuses with an issue of severity error; the refusing validators' issues are returned with the validator id as
  source and their text key translated. Startup refuses an id a data type lists but nobody registered (A23), a second
  registration of an id, an empty id, a nil function. See `design/hooks.md`, section Files.
- `api.FileChecker` is an optional interface of `DataHooks` (`CheckFile`), so existing `DataHooks` implementations did
  not change.
- `api.DataWork.Elements` (`ElementCreated`, `ElementDeleted`, `ElementTagsChanged`) carries an upload, delete or tag
  change; `DataWork.Incremental()` is true for it. This fixes the "validate all" trap of 3.3: such a request no longer
  runs every data type validator, only the task validators (and the built-in ones the request does not ignore).
- `app.Change` has `Binary` and `Deleted`; `Changes.Touched(dataType, "")` and `Any()` report element changes;
  `OnChangeOfData("vedlegg")` without paths is allowed for a data type without appLogic.

### Built-in validators (`internal/validate/datacount.go`, A4)

`DefaultTaskValidator` (`TooManyDataElementsOfType`, `TooFewDataElementsOfType`) and `DefaultDataElementValidator`
(`MissingContentType`, `ContentTypeNotAllowed`, `DataElementTooLarge`, `DataElementFileInfected`,
`DataElementFileScanPending`) with .NET's codes, text keys, parameters and sources
(`Altinn.App.Core.Features.Validation.Default.DefaultTaskValidator-*`, `...DefaultDataElementValidator-*`), only for
data types bound to the task (A15). They are not incremental (`NoIncrementalValidation`), so they run in
`GET validate` and `process/next` and not after a write or in bootstrap; `onlyIncrementalValidators=false` selects
them. The built-in nb/nn/en texts of `BuiltInValidationIssues.cs` become the description, with `{param}` filled in
(`TestDataCountValidation`: "At least 1 items of type vedlegg must be added.").

### G7: validators after upload, delete and tags

The task validators run again after a tag change (the frontend sends `ignoredValidators`), with the instance's new
tags. After an upload or a delete the frontend sends no `ignoredValidators`, so, as in .NET, the response has
`validationIssues: []`; the validators run with the PATCH the frontend makes right after to add or remove the
element id in the bound list (`root.vedlegg`). Both paths are what `tags-validation.ts` exercises.

### G8: `AllTagsValidator`

Ported in `examples/expression-validation-test/main.go` as `a.Task("Task_1").Validate(allTags(docs))`: when
`root.SF_validate-tags` is true, each option of `options/applicationdocs.json` (read once at startup) that no
`vedlegg-cv` element has as a tag gives an error on `root.vedlegg`, code `MissingContentType`, the skjema element, and
the description "Du må laste opp '<label>'".

### G9: shadow fields

Built (small): at task end, after the row ids and the hidden data, every property whose name starts with
`appLogic.shadowFields.prefix`, at any depth, is set to null (`formdata.Document.RemovePrefixed`; deleted in a
document without a schema), in `cmdTaskFinalization` (`internal/api/callback_commands.go`). Null rather than removed
keeps the stored shape complete and is what the .NET model reads back. `saveToDataType` is refused at startup. The
smoke script checks the stored `skjema` after the end: every `SF_` field null, the rest kept.

### Smoke script

`scripts/smoke-m4-attachments.sh` (against the converted app on 5006): 66 checks, about 1 s, cleans up its
instances. Upload with an encoded name and the stored name, the alias route, every refusal of the upload (the codes
above, 0 bytes, chunked over the limit 413), unknown/form/PDF data types, `maxCount` (11th: 409), tags (distinct,
invalid, unknown element, validation, Storage), the app's `AllTagsValidator` through PATCH and tags, delete (gone from
Storage, again 404, main element 400), submit, the shadow fields after the end, and 409 for upload, tags and delete
after the process ended. `shellcheck -x` is clean (run from `scripts/`; from the root it gives the same SC1091 note
as the other smoke scripts).

## Manual walk in Chromium

Playwright with Chromium, as Ola Nordmann (runtime cookie from `GetTestUserToken`), a new instance of the converted
app. Screenshots in [`m4-evidence/attachments/`](m4-evidence/attachments/):

1. "Ja" to tag validation: the three "Du må laste opp …" messages appear ([1](m4-evidence/attachments/1-tag-validation-before-upload.png)).
2. Upload of `Søknad om jobb.pdf` (`POST data/vedlegg-cv` 200, then the frontend's PATCH of `root.vedlegg`), tag
   "Søknad", Lagre (`PUT …/tags?ignoredValidators=…` 200): the Søknad message is gone, the row shows the decoded
   name, 299 B, "Søknad", "Ferdig lastet" ([2](m4-evidence/attachments/2-uploaded-and-tagged.png)).
3. Rediger → Slett vedlegg (`DELETE data/{id}` 200, then a PATCH): the row is gone and "Du må laste opp 'Søknad'" is
   back ([3](m4-evidence/attachments/3-deleted-message-back.png)).
4. "Nei", the seven fields hidden on "Skjul felter", Send inn: receipt ([4](m4-evidence/attachments/4-receipt.png)).

Every request answered 2xx; the console had 0 messages (0 errors, 0 warnings). A refused upload was not tried in the
browser: the frontend checks endings, size and count itself before it sends, so the server refusals are covered by
the smoke script and the handler tests.

## Files

New: `internal/api/attachments.go`, `internal/api/attachments_test.go`, `internal/api/mimetypes.go` (generated from
`MimeTypeMap.cs`), `app/files.go`, `app/files_test.go`, `internal/validate/datacount.go`,
`internal/validate/datacount_test.go`, `internal/appfiles/model_test.go`, `formdata/shadow.go`,
`formdata/shadow_test.go`, `scripts/smoke-m4-attachments.sh`, `docs/m4-attachments-result.md`,
`docs/m4-evidence/attachments/`.

Changed: `internal/api/instances.go` (one route line), `internal/api/data.go` (`mutationProblem` replaced by
`dataAccessProblem`), `internal/api/hooks.go`, `internal/api/validation.go`, `internal/api/callback_commands.go`
(shadow fields), `internal/appfiles/model.go`, `app/hooks.go`, `app/hooks_run.go`, `app/data.go`, `app/task.go`,
`internal/platform/storage/{storage.go,storage_test.go}`, `storagetest/{fake.go,fake_test.go,contract.go}`,
`internal/validate/doc.go`, `examples/expression-validation-test/main.go`, `design/hooks.md`. None of the files of the
concurrent process work (`api.go`, `process*.go`, `callbacks.go`, `unitofwork.go`, `app/app.go`, `app/options.go`,
`internal/config`, `examples/form-app`) was edited.

## Not verified

- **File analysers and validators against the real stack**: unit and handler tests only. Neither the converted app nor
  `go-form-app` registers one (`go-form-app` and its `main.go` belong to the concurrent process work, so the planned
  `vedlegg` type with `kun-a4` in `go-form-app` was not added).
- **`minCount` at `process/next` on localtest**: the converted app has `minCount 0`; the 409 with
  `TooFewDataElementsOfType` is covered by a handler test of `GET validate` only.
- **File scan**: `enableFileScan` is false everywhere (O12); pending/infected issues are unit-tested only.
- **`allowedContributors`, `disallowUserCreate/Delete` with a service owner token**: handler tests with a user only.
- **A real PDP** (`actionRequiredToWrite`): Storage's job, nothing run against a denying PDP.
- **Atomicity**: an upload is stored before the task hooks run; a failing hook leaves the element (500). The save of
  what hooks change is one Storage call per element, as for PATCH (O8).

## Differences from .NET

1. **POST of a form data type answers 501** instead of creating a form data element from the body (the subform
   route); the binary route never writes form data, and PATCH never writes binary data.
2. **File name decoded** (O7, A13); .NET stores `Mitt%20vedlegg%20%C3%A6.pdf`.
3. **Tags: Storage read before the body check**; .NET checks the tag names first (`DataTagsController.cs:267`) and
   reads the instance after (`:276`).
4. **Upload without Content-Length**: read up to the limit, 413 above it; .NET answers 500 (A18).
5. **Delete without a current task**: 409 "No current task"; .NET throws (`DataController.cs:799`), 500.
6. **Unknown file analyser/validator ids and malformed contributor entries stop the start**; .NET skips the ids (A23)
   and throws per request on the entry (A24).
7. **File validators get the bytes** (O10); source is the validator id, not the C# class name.
8. Upload: the element is written before the task hooks run, not staged in one unit of work (O8).
9. `shadowFields.saveToDataType` is refused at startup.

## For docs/dotnet-oddities.md

Candidates from 3.4 checked by this work, and new ones. `NET/` = `altinn-studio/src/App/backend/src/`,
`ST/` = `src/platform/storage/src/Storage/`, at `c2519eb667`.

- **A13 (confirmed by reading, decoded in Go)**: the frontend sends `filename=<encodeURIComponent(name)>`; .NET takes
  `FileNameStar ?? FileName`, trims quotes and stores it undecoded (`NET/Api/Helpers/RequestHandling/DataRestrictionValidation.cs:152-165,184-190`).
  Go decodes. No shared test.
- **A14 (refined)**: `application/octet-stream` in `allowedContentTypes` lets any upload through
  (`DataRestrictionValidation.cs:128-131`), but `DefaultDataElementValidator` compares content types literally
  (`NET/Core/Features/Validation/Default/DefaultDataElementValidator.cs:36-49`), so such an element then fails
  `ContentTypeNotAllowed` at submit. Go mirrors both.
- **A16**: `maxCount` reached is a 409 ProblemDetails (`NET/Core/Internal/Data/DataElementAccessChecker.cs:181-190`), so
  the frontend shows only its generic message. Mirrored.
- **A19**: missing Content-Disposition has code `ContentTypeNotAllowed`, missing or mismatching Content-Type
  `InvalidFileNameFormat`, and a Content-Type with parameters (`application/pdf; x=y`) never matches the MIME map
  (`DataRestrictionValidation.cs:34,102,112,117`). Mirrored (`TestUploadRefusals`).
- **A22**: neither delete nor tags checks `locked` (`DataElementAccessChecker.cs:236-273`); Storage uses
  `IgnoreLock = true` for both (`ST/Controllers/DataController.cs:239,1285`). Mirrored.
- **A23, A24**: as planned; Go refuses at startup.
- **New: upload and delete validate only with `ignoredValidators`** (`NET/Api/Controllers/DataController.cs:379,818`),
  which the frontend never sends for them, so `validationIssues` is always `[]`; validators that depend on attachments
  only refresh through the frontend's follow-up PATCH (or not at all when the component has no data model binding).
  Mirrored.
- **New: `maxSize` 0** blocks every upload with a body in `DataRestrictionValidation` (`ContentLength > 0`,
  `DataRestrictionValidation.cs:43-44`) and `ReadBodyAsByteArray(0)`, while `DefaultDataElementValidator` treats 0 as
  no limit (`DefaultDataElementValidator.cs:61-63`). Go mirrors both.
- **New: a pending file scan with `validationErrorOnPendingFileScan: false` gives no issue at all**, not a warning
  (`DefaultDataElementValidator.cs:89-97`). Mirrored.
- **New: `allowedContributers` (obsolete spelling) wins over `allowedContributors` when both are set**
  (`NET/Core/Helpers/AllowedContributorsHelper.cs:12-21`). Mirrored.
- **New: SetTags checks the body before the instance read** (`NET/Api/Controllers/DataTagsController.cs:267,276`): a
  caller without access learns whether tag names are valid. Go reads first.
- **New: Delete with no current task throws** `InvalidOperationException("Instance have no process")`
  (`DataController.cs:799`) → 500; Go 409.
- **New (Storage): `PUT data/{id}` writes `/filename` from the header**, so a replace without Content-Disposition clears
  the file name (`ST/Controllers/DataController.cs:1061`); and Storage URL-decodes the file name of every upload
  (`ST/Helpers/DataElementHelper.cs:112,126`), so a client that sends a raw `a+b.pdf` gets `a b.pdf`. The Go client
  encodes.
- **New: the `ContentTypeNotAllowed` issue can come twice**: `BuiltInValidationIssues.cs` notes that
  `MimeTypeValidator` in Altinn.FileAnalyzers raises the same code and text key.

## For docs/to-discuss.md

- **Form data through `POST data/{type}`** (subforms): 501 now. Build it with prefill and `OnInstantiate`-like hooks,
  or keep subforms out of scope?
- **Locked elements**: .NET and Storage let a user delete or retag a locked element (A22). Mirror (done) or refuse in
  Go?
- **Validation after upload/delete**: mirror .NET's "only with `ignoredValidators`" (done), or always validate
  incrementally, which would refresh attachment-only validators without a follow-up PATCH?
- **Upload atomicity**: the element is created before the task hooks run; a hook error leaves it. Stage it (needs
  the `mutations` endpoint, O8) or accept?
- **PATCH got stricter**: it now runs the full `GetUpdateProblem` (PDF type, `allowedContributors`), as .NET does.
- **A file validator in `go-form-app`** (A5's `kun-a4`): not added, since `examples/form-app` was owned by the
  concurrent process work. Add it once that work is merged, with a smoke check on the real stack.
- **Instances left in Storage**: the Cypress runs (about 20 more) and the manual walk created instances of
  `ttd/expression-validation-test` for party 512345 that were not deleted; the smoke script deletes its own.
