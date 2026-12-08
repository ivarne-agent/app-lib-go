# M1 notes: HTTP handlers for instances, parties and form data

Package `internal/api`; files `instances*.go`, `data.go`, `bootstrap.go`, `parties.go`, tests `*_test.go` next to them,
fixtures `internal/api/testdata/form-app/` (`App/` is the form app as the .NET captures were taken with it, frozen; it started as a copy of
`examples/form-app/App`, which has grown since, and a test lists the files that may differ; `captured/` are bodies copied from
`docs/m1-reference/exchanges`, see its README). Smoke test: `scripts/smoke-m1.sh`.

Verified: `go test -race ./internal/api/` (fakes: `storagetest.Fake`, register, profile, accessmanagement), and
`scripts/smoke-m1.sh` against the running stack (real Storage), run twice: `SMOKE M1: PASS`, 33 checks.

## Routes

All under `/{org}/{app}`. Every handler answers 401 without a caller and 501 problem JSON when a client it needs is nil.
"Storage calls" are in order. Every instance endpoint starts with the Storage read; its 401/403/404 is the answer
(design/authorization.md), 5xx and transport errors are 502. An instance of another app is 404.

| Route | Status | Storage calls | Checked against | Known differences from .NET |
|---|---|---|---|---|
| `POST /instances?instanceOwnerPartyId&language` | 201, `Location` | `POST instances` (template with `process`), `POST data` per auto-created type, `GET instance` | ex. 04 (`post-instances.response.json`), size 93 of the stored model | no workflow engine; no multipart/prefill (501), no `IInstantiationValidator`, no prefill from `models/*.prefill.json`; no PDP `instantiate` decision (Storage does it); `createdBy` of the data element is the user, not the org; `isRead` true |
| `POST /instances/create` | 501 stub | | | the frontend uses it only for `InstantiationButton` with prefill |
| `GET /instances/{p}/{g}/enriched` | 200 | `GET instance` (+ Register `GET party`) | ex. 05/06 | flags from `taskPermissions` (see below); `workflow.status` always `idle`; the read status is not set to read (no `readstatus` call in `storage.API`) |
| `GET /instances/{p}/active` | 200 | `GET instances` (follows `next`), Register `partylist`/Profile for the names | ex. 38 | sorted newest first by `lastChanged` instead of relying on Storage's order |
| `GET /instances/{p}/{g}/bootstrap-form/{folder}` | 200 | `GET instance`, `GET data` per referenced form data type | ex. 09 and 25 | no validation (M2): no `validationIssues`, no `initialValidationIssues`; `expressionValidationConfig`/`calculationConfig` are the app files passed through, not re-serialized through .NET types; static options only from `options/*.json`; the hooks' read-side changes (`ProcessDataRead`) do not exist yet |
| `GET /instances/{p}/{g}/data/{d}` (+ `/type/{t}`) | 200 | `GET instance`, `GET data` (`PUT data` only to store row ids with `includeRowId=true`) | ex. 25 shape | binary data is passed through with the stored content type and `Content-Disposition` for a filename; the read status is not set |
| `PATCH /instances/{p}/{g}/data?language` | 200 / 400 / 404 / 409 / 422 | `GET instance`, `GET data` per patched element, `PUT data` per changed element | ex. 10, 16, 19 (`patch-*.json`) | `validationIssues` always `[]` (M2); `expectedProcessStateVersion` is ignored; no per-data-type contributor/`actionRequiredToWrite` check (Storage's) |
| `GET /api/v1/parties[?allowedtoinstantiatefilter]` | 200 | Profile, Register, Access Management (one `LoadUserDetails`) | ex. 07 | only for users; org callers 501 |
| `PUT /api/v1/parties/{id}` | 200 `text/plain` "Party successfully updated" | none | `PartiesController.UpdateSelectedParty` | sets `AltinnPartyId` as `PartySelectionCookie.Set`; csrf-exempt as in .NET |
| `POST /api/v1/parties/validateInstantiation` | 200 | as parties | `PartiesController` | obsolete in .NET, cheap here |
| `GET validate`, `PUT process/next`, `POST process/resume`, `POST instances/create` | 501 | | | M2/M3 stubs kept in `stubs.go` |

Errors use problem JSON with the .NET titles (`writeTitled`): "Instance Not Found"/"Data Element Not Found"/"Data Type Not Found",
"Conflict with Current Task" (409), "Instance Not Active" (409), "Instance mutation blocked." (409, type `instance-processing`),
"UI folder not found", "Data type mismatch", "Missing data element ID". Where .NET answers plain text (`NotFound("...")`,
`StatusCode(403, "...")` at instantiation) the body is `text/plain` too.

## The shape of the stored model (important)

.NET serializes its model with every property, `null` where unset, and the frontend's patches start with
`{"op":"test","path":"/navn","value":null}`. A test of a missing path fails with 422. Since 2026-12-08 the rule lives in
`formdata`, not in the handlers (`formdata/complete.go`): a document with a schema always has every schema property, `null`
when unset, in every object and row, and the package keeps it so at parse, `New`, `AttachSchema`, `Set`, `AddRow`,
`Remove` and `ApplyPatch`. `Server.shape` and the `CheckShape` error filter are gone: `docOptions` gives every document the
schema and strict mode, `CheckShape` accepts null for any property, and a patched document is checked with `CheckShape` as is.
Matches the capture: `{}` becomes the 93 byte document of the capture, a removed property is null again (ex. 19), a new row is
`{altinnRowId, navn: null, antall: null}` (ex. 16), an unset list is `null` (`"varer":null`), an unset object is `null` and
becomes an object of nulls when something is written below it (the capture's model has no nested object; .NET writes null for
an unset reference property). Row objects get `altinnRowId` first (`InitializeRowIDs`) before the save and in `bootstrap-form`;
`GET data` without `includeRowId` strips them. A property order after a remove through a patch differs from .NET (appended);
JSON-equal. `Document.Remove` nulls in place.

## Instantiate sequence (as implemented)

1. caller, clients, process definition (first task after the start event of `process.bpmn`, read by `appfiles` at startup, no engine; a gateway directly after the start event is a 500 with a clear log line, gateways are not evaluated yet).
2. Party: query `instanceOwnerPartyId` or a JSON template (`instanceOwner.partyId|personNumber|organisationNumber`; both -> 400).
   Register `GetParty` with the user's token (404 text on failure), `IsPartyAllowedToInstantiate` with `partyTypesAllowed` (403 text),
   `disallowUserInstantiation` in Production (403 text).
3. `CreateInstance` with `process` = {`status: idle`, started, startEvent, currentTask {flow 2, elementId, name, altinnTaskType, flowType}} and
   `readStatus` Read (not for service owners).
4. `autoCreateForTask(ctx, model, instance, firstTaskID)` (see below): creates the form data elements, initial document = every schema property null.
5. `hooks.Instantiated(DataWork{Instance, TaskID, Language, Loader, Changed})` on the created elements (`Previous` nil, `DataElement` with its id) returns a
   `DataOutcome`; `saveWork` stores a changed document with `ReplaceData` and carries out the outcome (added elements created, removed deleted, binaries replaced);
   then `GetInstance` for the response.
6. A failure after step 3 (hook, data creation) hard-deletes the instance (best effort) and answers 500 for hooks or the Storage status.

## Auto creation of form data: `autoCreateForTask` (decision of the project owner)

One function, `Server.autoCreateForTask(ctx, model, inst, taskID)` (`instances.go`), called by instantiation for the first task and meant to be called by
process next (M3) for later tasks. For every data type with `appLogic.classRef` and `appLogic.autoCreate == true` whose `taskIds` include the task it creates, with `CreateData` as `application/json`, an element holding the initial document, **only if the instance has no
element of that type** (checked on `inst.Data`, which the function keeps up to date, so a second call creates nothing). Tests: `instances_autocreate_test.go`
(bound and missing, present, other task, autoCreate false/absent, several `taskIds`, no binding, no app logic, two types, idempotent, Storage count;
`TestLegacyTaskIDIsNotRead`: a data type that only has the v8 `taskId` binds nothing).

Difference from .NET (read: `CommonTaskInitialization.Execute`, `InstancesController.Post`, `DataTypeExtensions`):
- .NET runs it **at task start inside the workflow engine's `CommonTaskInitialization` callback**, so for instantiation and every later task alike, with the service owner's
  token (the elements' `createdBy` is the org); not in `Post`. Same condition on `AutoCreate == true` and "no element of the type yet".
- .NET binds with `IsBoundToTask`: `taskIds` only. The v8 `taskId` binds nothing in v9 (the method's comment says so), and so it is here (owner's decision, `design/hooks.md`):
  the Go data type model (`dataType` in `instances_model.go`) has no `TaskID` field and nothing reads the property. The application metadata pass-through (`appfiles/metadata.go`)
  still emits `taskId` because .NET serializes it (output parity only, see `docs/m1-result.md`).
- .NET then prefills (`IPrefill`, `models/*.prefill.json`, `prefill` of the request), runs `IInstantiationProcessor.DataCreation`, saves, and runs the calculators over the created
  elements. Here: no prefill, no calculation; the `Instantiated` hooks run afterwards on the created elements.
- .NET `Post` also stores multipart prefill parts (`StoreParts`) for data types in the request; not supported (501).
- The Go order is: element created with the initial document, then the hooks, then a `ReplaceData` if a hook changed the document (.NET adds the element to the mutator and saves once).

## PATCH sequence and error mapping

Body `{patches:[{dataElementId,patch}], ignoredValidators, expectedProcessStateVersion}`: bad JSON/missing `patches`/non-GUID id/same
element twice/`move`/`copy`/malformed op -> 400 (ValidationProblemDetails-like). Then: instance read; element and data type exist
(404, 500 for a type missing in the metadata), element is form data (400); mutation checks (task binding 409, archived/deleted 409, process
status not idle 409, no current task 409). Then per element: `GetData` -> parse with schema (complete) -> clone -> `ApplyPatch`:
`ErrPatchTestFailed` -> **409** "Precondition in patch failed" with `previousModel`, `dataElementId`, `patchOperationIndex`;
`ErrPatchFailed` (a test of a missing path included) -> **422** "Patch Operation Failed" (same extensions); non-fitting value/unknown
property (`CheckShape`) -> **422** "Patch operation did not deserialize". All patches are applied before anything is written (all or none).
Then `hooks.DataWritten` (returns a `DataOutcome`), `saveWork` (`Adopt` of the added documents, `saveChanges`: `PUT data` for every document whose bytes differ from its previous state, then
the outcome: added elements created, binaries replaced, removed elements deleted), response
`{validationIssues: [], newDataModels: [every patched element, in request order, unchanged ones too; then the outcome's changed documents; then the added form data with its real id; never a removed element], instance}` where the instance has no owner party and no
enrichment, with the written elements and `lastChanged` taken from Storage's answers (no re-read, as .NET).

**Save with several elements.** `ReplaceData` once per changed element, in order. If the second write fails the first stays written and the request answers the
failure (Storage status, 502 for 5xx). The .NET library uses Storage's aggregate `mutations` endpoint (all or nothing, and one `If-Match` over the instance);
the Go client has none: **gap**, to close when `storage.API` gets `mutations`. `saveWork`/`saveChanges` (`data.go`) are the single place to change; the hooks' extra changed documents, added, updated and removed elements are carried out there, equally non-atomic.

**Concurrency.** No locks. Two PATCHes of the same element rely on the `test` operations (as .NET) and on Storage. Without `If-Match` on `ReplaceData` two
requests that touch different fields can still overwrite each other (read-modify-write); `GetData` returns the blob version and `DataOptions` should get an
`IfMatch` so a stale write is a 412 (-> 409). Not done in M1.

## XSRF

The frontend sends `X-XSRF-TOKEN` (value of the `XSRF-TOKEN` cookie) on every mutating call (captured requests). `POST instances` and `PATCH data` go through the
existing `csrfCheck` (cookie callers need the header; bearer callers do not): tests `TestInstantiateErrors/no xsrf header`, `TestPatchErrors/anonymous and missing xsrf`,
smoke check "patch without X-XSRF-TOKEN -> 400". `PUT parties/{id}` and `validateInstantiation` are exempt in `csrf.go` as in .NET (tests send no header).

## Frontend: `GET /api/v1/parties` called about 150 times per second after an error (M0)

Not reproduced in this step (no browser); what the source says (`src/App/frontend`):
- `src/core/queries/queryClient.ts`: `retry: false`, `staleTime: 10 min`, but a query in the error state has no data and is therefore stale.
- `PartyProvider` (`src/features/party/PartiesProvider.tsx`) renders `<Loader>` while `isPending`, `<DisplayError>` on `error`, otherwise its children;
  `PartyPrefetcher` (`src/core/queries/party/PartyPrefetcher.ts`, mounted next to it in `src/routes/app/app.route.tsx`) is a second observer of the same key;
  the `instance-selection`/`party-selection` loaders call `prefetchQuery` for it on every run.
- TanStack Query v5 resets a query without data to `pending` when a fetch starts, and refetches an errored query whenever an observer mounts
  (`retryOnMount` defaults to true) or a loader prefetches again. A failing response therefore flips `PartyProvider` between Loader and error, and anything that
  remounts under it or re-runs a loader repeats the request. In M0 the failing instantiate (501) and the failing parties (501) were both in play.
It is **independent of the backend's status code**: any non-2xx for this endpoint can start it, and the exact remount trigger is not confirmed. Mitigation here:
the endpoint answers 200 whenever .NET does, in particular a failing Access Management gives the user's own party (`LoadUserDetails`, test
`TestPartiesDegradeInsteadOfFailing`), and the instantiate that precedes it works. Remaining non-2xx cases: 401 (no caller), 500 (profile or Register unusable,
as .NET), 501 (client not configured). **Browser step: check that none of these loops; if one does, it is a frontend bug to report upstream.**

## Assumptions and open points

- **Authorization flags (open: where the actions come from, design/authorization.md "State of the code").** One function, `Server.taskPermissions` (`instances_permissions.go`), is used by every handler
  that emits `read`/`write`/`actions`/`userActions`: read and write are true, the actions are read, write and those the task declares in `process.bpmn`, all
  authorized (type `ProcessAction`/`ServerAction`). Wrong for a user who may read but not write. Replace with the actions Storage returns with the instance read
  (planned: `GetInstance(ctx, id, storage.AuthorizeActions(...))`). The runtime never calls the PDP and does not import `internal/authorization`.
- **Validation is empty (M2)**, **no workflow engine (M3)**: the process state is in the template; the data element and instance events `process_StartEvent`/`StartTask`
  are not written (storage notes, item 5). `workflow.status` is `idle`.
- Storage's `process` in the template is trusted by Storage (design/authorization.md risk 1).
- `readStatus` is serialized as a number (as .NET); Storage's string is mapped (Unread 0, Read 1, UpdatedSinceLastReview 2). The app never calls `readstatus`.
- `selfLinks.apps` is `https://` + request host + path up to `/instances` (SelfLinkHelper), also behind a plain-http front door, as in the capture.
- The Fake Storage does not set `platform` links on data elements or `isRead: false`; the comparison with the capture normalises those.

## What `appfiles` answers

The handlers do not read the application metadata or `process.bpmn` themselves. `appfiles.Load` parses them once, and the files that cannot be parsed
(metadata, `process.bpmn`, JSON schemas, options, texts, layouts, settings) fail `Load` with the file name: `Files.DataTypes()`/`DataType(id)`
(`ID`, `TaskIDs`, `AppLogic` with `ClassRef`/`AutoCreate`/`AllowAnonymousOnStateless`, `IsFormData()` = non-empty `classRef`), `PartyTypesAllowed()`,
`DisallowUserInstantiation()`, `PromptForParty()`, `OnEntryShow()`, `Schema(dataType)` (the parsed JSON schema), `Process()` (start event, tasks with
`altinn:taskType` and actions, `FirstTask()`), `Options(id)`. `analyzeLayouts` (data types and options referenced by layouts, `LayoutAnalysisService`)
is still in `api`, with the layout-set handling.

## Open questions

1. Where do the user's actions come from (above)? 2. `mutations`/`If-Match` in the Storage client for atomic multi-element saves and lost-update protection.
3. Should `GET bootstrap-form` store the row ids it generates? Now it does not; the frontend's patches carry the ids, and ids are added on the first write.
4. Instance events and the `readstatus` call for the inbox (storage notes).
5. `POST instances` for organisations/service owners (party by org number works through the template; `GET parties` for them is 501).
