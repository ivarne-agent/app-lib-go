# M3 reference HTTP contract: a .NET v9 app through its whole process, with bodies

Captured 2026-12-12 from a **running .NET app** behind logging reverse proxies, driven by the standard frontend in
Chromium (runs A, B) and by curl (run C). Every request between frontend, app, workflow engine, Storage, the PDF
generator and the other platform services was recorded with headers and bodies. Anything not marked *derived* was seen
on the wire.

## How it was made

| Item | Value |
|---|---|
| App | `ttd/dotnet-process-app`, port 5006, template `src/App/template/v9/src/App` (altinn-studio `c2519eb667`), config in `config/` (BPMN, metadata, policy, texts, layouts for Task_1 and Task_2), the M2 `skjema` model (schema, calculation, validation) with a hand-written class `config/models/skjema.cs` |
| App library | **NuGet** `Altinn.App.Api` / `Altinn.App.Core` **9.0.0-preview.15** (the template's pin), restored from nuget.org (`dotnet restore` succeeded, so no ProjectReferences were needed), `net11.0`. Note: preview.15 is not byte-identical to `c2519eb667` sources; where they differ (example: the platform access token, see "Surprises") the capture shows preview.15 |
| SDK / build | .NET SDK 11.0.100; `dotnet build -m:1 -c Release --artifacts-path <scratch>/artifacts -p:UseSharedCompilation=false`, then `dotnet build-server shutdown` |
| Run | `run-dotnet-reference.sh` (scratch dir as `DOTNET_REF_DIR`; builds the scratch dir from the template + `config/` when missing). The app is started through neutrally named symlinks (`dotnet exec ... refapp.dll`) because studioctl-server adopts any listening process whose command line contains `Altinn.Application`/`Altinn.App` and would re-register it at its own port, bypassing the inbound proxy |
| Secrets | `WorkflowEngineCallback` code from studioctl's `app-codes.golden.json` (`local-dev`, the code `studioctl run` provisions); access token pfx `localtest/certs/localtest-accesstoken.pfx` |
| Proxies | `capture/proxy` (Go, `httputil.ReverseProxy`, `FlushInterval: -1`), one process, four listeners, global sequence numbers: **inbound** `0.0.0.0:5106 -> 127.0.0.1:5006` (front door and engine callbacks; the app was registered with `PUT /localtest/api/apps/ttd/dotnet-process-app {"url":"http://host.docker.internal:5106"}`), **platform** `:5110 -> local.altinn.cloud:8000` (all `PlatformSettings__Api*Endpoint` except below, `AppSettings__OpenIdWellKnownEndpoint`; also `GetTestOrgToken`, whose base URL is the authority of `ApiStorageEndpoint`), **engine** `:5111 -> workflow-engine.local.altinn.cloud:8000` (`ApiWorkflowEngineEndpoint`), **pdf** `:5112 -> pdf.local.altinn.cloud:8000` (`ApiPdf2Endpoint`). `GeneralSettings__HostName=local.altinn.cloud` is what makes the app treat the platform as localtest. The proxy drops `Accept-Encoding` on the way out so that bodies stay readable |
| Frontend | `scripts/.run/frontend-dist/altinn-app-frontend.js` (md5 `67bc79e0183077dc6c4e141a37730c0a`, **not** the M1 bundle `d382c6a6...`), served by `capture/cors_server.py` on :8081, `AppSettings__AppFrontendAssetBaseUrl=http://localhost:8081` |
| Browser | Chrome for Testing (`$CHROME_PATH`), global Playwright, `capture/browser/flow.js A|B` + `lib.js` |
| Platform | localtest-v2 minimal mode, untouched: real Storage and workflow engine; Register/Profile/Auth/PDP/PDF emulated by localtest (the PDF "generator" returns a fixed 602-byte PDF, md5 `69a30df4...`, header `X-Localtest-Emulated: pdf3`) |
| Redaction | Cookie values and `X-XSRF-TOKEN` replaced by `<redacted>`; every JWT keeps header and payload, signature replaced by `<sig>` (claims are shown decoded); the HMAC `signature` of the engine's signed state replaced by `<hmac>` |

Files: `exchanges/` (one file per request that reached the app from outside, per run, with every call the app made and
every engine callback it served, bodies included), `calls-by-request.md` (the call tables of all exchanges on one page),
`engine-records/` (per run: the engine's `workflows?collectionKey=`, `collections/{guid}`, and Storage's instance and
`instanceevents` read with a service owner token), `config/`, `flow.har` (runs A and B, 41 entries, JS/CSS/fonts/images
left out, cookies redacted), `raw/proxy-logs.jsonl.gz` (all proxy entries of the session, redacted, for re-analysis),
`screenshots/`, `capture/` (proxy, browser flow, `run-c.sh`, `fetch-records.sh`, `render.py` that produced
`exchanges/`, `har-merge.py`), `run-dotnet-reference.sh`.

Instances: A `36d311dc-e87e-40bf-be5d-04977d3edb73`, B `52ed00fa-b727-4a89-87d0-bd145e51113b`, C1 `10b7d229-...`,
C2 `ab840711-...`, C3 `54ca8e5a-...` (party 530001, user 30001 "Gunnar Skjema", authentication level 3). The raw log also
holds a first run B (seq 8-267, instance `3df93d8a-...`) made with a Task_2 layout the frontend rejected (missing
`defaultDataType`, `Header` instead of `Heading`); it is not in `exchanges/`.

## The process (`config/process.bpmn`)

```
StartEvent_1 -> Task_1 (data) -> Gateway_1 --["equals",["dataModel","harKommentar"],"ja"]--> Task_2
                                           \--default---------------------------------------> Task_Pdf
Task_2 (confirmation, actions confirm, reject) -> Gateway_2 --["equals",["gatewayAction"],"reject"]--> Task_1
                                                            \--default------------------------------> Task_Pdf
Task_Pdf (serviceTask, taskType pdf, pdfConfig: filenameTextResourceKey pdf.filename, autoPdfTaskIds [Task_1]) -> EndEvent_1
```

Gateway_1 has no `connectedDataTypeId`; the app takes the data type from `ui/Task_1/Settings.json` `defaultDataType`
(`skjema`). Application metadata: `ref-data-as-pdf` (the PDF task's fixed data type, `application/pdf`, max 0) and
`skjema` (`application/json`, Task_1, autoCreate). Policy: the integration-test policy from
`_testapps/basic/_scenarios/workflow-engine-generated-from-task-cleanup` (end user: read, write, delete, instantiate,
confirm, reject; service owner: read, write, instantiate, complete). Task_2 has a layout (`ui/Task_2`, `defaultDataType`
skjema, two `ActionButton`s with `action: reject` and `action: confirm`), so the frontend shows a page with both buttons
instead of its built-in confirmation page (which has no reject).

## What happened, in order

### Run A: harKommentar = nei, submit -> Gateway_1 default -> PDF -> end (`exchanges/A-*`)

1. Login at the test user picker (front door, only in `flow.har`), then A-01 index, **A-02 `POST /instances`** (201,
   77 ms; app: Register partylist, PDP, authorizedparties, Storage `POST instances`, `GET instance`, engine enqueue
   "StartEvent_1 -> Task_1", polls `GET collections/{guid}`, the engine calls back 5 times, `GET workflows?collectionKey=`,
   `GET instance`), A-03/04 `enriched` (twice), A-05 `parties`, A-06 `keepAlive`, A-07 `bootstrap-form/Task_1`.
2. A-08..11 four `PATCH data` (navn, etternavn, alder, radio nei).
3. **A-12 `PUT process/next?language=nb&returnInstance=true`**, empty body, cookie auth + XSRF: **200 after 141 ms with
   the ended instance** (`process.ended`, `endEvent: EndEvent_1`, `currentTask: null`, `status.isArchived: true`, data
   `skjema` + `ref-data-as-pdf` "Kvittering.pdf" 602 bytes with `references [{value: Task_Pdf, relation: GeneratedFrom,
   valueType: Task}]`). The app answered after the whole chain had settled: 10 callbacks in 3 engine workflows (below),
   one PDF call, 4 Storage mutations.
4. **The frontend made no further request**: no `/process`, no `enriched`, no polling. It rendered the receipt
   ("Skjemaet er sendt inn", PDF link) from the `process/next` response. Click -> receipt visible: 221 ms.
5. A-13 `GET data/{pdfGuid}` (the PDF link, download) -> 200 `application/pdf`, the app reads it from Storage.

### Run B: harKommentar = ja -> Task_2 -> reject -> Task_1 -> Task_2 -> confirm -> PDF -> end (`exchanges/B-*`)

1. B-01..07 as A (instantiate 200 ms), B-08..12 five PATCHes (navn, etternavn, alder, radio ja, kommentar).
2. **B-13 `PUT process/next?...&returnInstance=true`**, empty body -> 200, 137 ms, instance at Task_2 (6 callbacks,
   2 workflows). Then B-14 `GET enriched` (now with `currentTask.actions {read, write, confirm, reject}` and
   `userActions`), B-15 `GET bootstrap-form/Task_2`. Page "Bekreft innsendingen" with Avvis/Bekreft. Click -> page: 306 ms.
3. **B-16 `PUT process/next` with `{"action":"reject"}`** (from the ActionButton; `Content-Type: application/json`)
   -> 200, 206 ms, instance back at Task_1 (5 callbacks, 2 workflows). B-17 `enriched`, B-18 `bootstrap-form/Task_1`:
   the form came back with the data kept (navn Kari, kommentar "Første kommentar"). Storage event `process_AbandonTask`
   for Task_2.
4. B-19 PATCH kommentar, **B-20 `PUT process/next`** (empty) -> Task_2 again (115 ms), B-21 `enriched`, B-22
   `bootstrap-form/Task_2`.
5. **B-23 `PUT process/next` with `{"action":"confirm"}`** -> 200, 152 ms, ended instance with the PDF (10 callbacks,
   3 workflows). No request after it; receipt shown. B-24 PDF download.

### Run C: curl with a user token (`GET /Home/GetTestUserToken?userId=30001&authenticationLevel=3`) (`exchanges/C-*`)

| File | Request | Status | Response |
|---|---|---|---|
| C-01-create | `POST /instances?instanceOwnerPartyId=530001` | 201 | instance at Task_1 |
| C-02-get-process | `GET .../process` | 200 | `{currentTask:{actions:{read,write},userActions:[{id,authorized,type:"ProcessAction"}],read,write,elementType,flow,started,elementId,name,altinnTaskType,ended,validated,flowType}, processTasks:[{altinnTaskType,elementId,elementType}], workflow:{status:"idle"}, status:"idle", started, startEvent, ended, endEvent}` |
| **C-03-next-required-missing** | `PUT .../process/next` (navn empty) | **409** | `application/problem+json`: `{"title":"Validation failed for task","status":409,"detail":"1 validation errors found for task Task_1","validationIssues":[{"severity":1,"dataElementId":"<guid>","field":"navn","componentId":"navn","code":"required","description":"Feltet er påkrevd","source":"Required","customTextKey":"validation_errors.required","customTextParameters":{"field":"navn","layoutId":"Task_1","pageId":"Side1","componentId":"navn","bindingName":"simpleBinding","pageName":"Side1","componentTitle":"Fornavn"}}]}`; 9 ms, no engine call |
| C-04-get-history | `GET .../process/history` | 200 | `{processHistory:[{eventType,elementId,occured,started,ended,performedBy}]}` (from Storage) |
| C-05 / C-06 | `PUT .../process/next` `{"action":"confirm"}` / `{"action":"foo"}` on invalid Task_1 | 409 | the same validation failure: validation answers before the action is looked at |
| C-07 | PATCH navn | 200 | |
| C-08-next-ok | `PUT .../process/next` | 200 | **without `returnInstance` the body is the process state** (`{currentTask:null, processTasks, workflow:{status:"idle"}, status:"idle", started, startEvent, ended, endEvent}`), 126 ms, Task_1 -> Gateway_1 default -> PDF -> end |
| **C-09-next-on-ended** | `PUT .../process/next` | **409** | `{"status":409,"detail":"Process is ended.","validationIssues":null}` (no `title`), 4 ms |
| C-10 / C-11 | `GET process`, `GET process/history` on the ended instance | 200 | |
| C-20..23 | create, PATCH navn + harKommentar ja, next -> Task_2, `GET process` | 200 | at Task_2 `actions {read,write,confirm,reject}` |
| C-24-next-reject | `{"action":"reject"}` | 200 | back at Task_1, 73 ms |
| C-25 | next | 200 | Task_2 |
| **C-26-next-no-action-on-task2** | `PUT process/next`, **no action**, on the confirmation task | 200 | **completes Task_2** (Gateway_2 default) -> PDF -> end, 128 ms |
| C-27 | history | 200 | |
| C-30..33 | create, PATCH (valid, ja), **`{"action":"foo"}` on valid Task_1** | **200** | **moved to Task_2**: an action that no task declares is accepted (the localtest PDP said Permit to `foo`, see "Surprises") |
| C-34 | `{"action":"confirm"}` on Task_2 | 200 | ended |
| C-36-next-action-sign-on-ended | `{"action":"sign"}` (on the now ended process) | 409 | `Process is ended.` |

## The workflow engine: callbacks per transition (observed, all runs agree)

Each `process/next` is split by the app into engine workflows, chained with `dependsOn`. The gateways are resolved in the
app before enqueueing (no workflow or callback for Gateway_1/Gateway_2; the workflow is named `Task_1 -> Task_2`). The
callbacks for one workflow share one trace id and one callback JWT (`commands` claim = exactly that workflow's commands).

| Transition | Workflow (`operationId`, enqueued by) | Callbacks (command keys, in order) |
|---|---|---|
| instantiate | `Process next: StartEvent_1 -> Task_1` (by `POST /instances`) | AcquireProcessingStatus, CommitProcessState, CleanupGeneratedFromTask, CommonTaskInitialization, ReleaseProcessingStatus |
| every `process/next` starts with | `Process next: Mark instance as processing` (by the `process/next` request; idempotency key `process-next-operation-{guidN}-{n}`) | AcquireProcessingStatus (inside it the app enqueues the next workflow, idempotency key `process-next-dependent-{previous workflow id N}`, `dependsOn: [previous]`) |
| data -> confirmation (Task_1 -> Gateway_1 -> Task_2) | `Process next: Task_1 -> Task_2` | CommonTaskFinalization, CommitProcessState, CleanupGeneratedFromTask, CommonTaskInitialization, ReleaseProcessingStatus |
| reject (Task_2 -> Gateway_2 -> Task_1) | `Process next: Task_2 -> Task_1` | CommitProcessState, CleanupGeneratedFromTask, CommonTaskInitialization, ReleaseProcessingStatus (**no CommonTaskFinalization**; Storage event `process_AbandonTask`) |
| data -> PDF (Task_1 -> Gateway_1 -> Task_Pdf) and confirm -> PDF (Task_2 -> Gateway_2 -> Task_Pdf) | `Process next: Task_1 -> Task_Pdf` / `Task_2 -> Task_Pdf` | CommonTaskFinalization, CommitProcessState, CleanupGeneratedFromTask, CommonTaskInitialization, **ExecuteServiceTask** (step `ExecuteServiceTask: 0`, `maxExecutionTime 00:10:00`, payload `{"$type":"executeServiceTask","serviceTaskType":"pdf","itemIndex":0}`; inside it the app calls the PDF generator, stores the PDF with a mutation, then enqueues the next workflow) |
| PDF -> end | `Process next: Task_Pdf -> EndEvent_1` (enqueued inside ExecuteServiceTask) | CommonTaskFinalization, CommitProcessState, DeleteDataOnProcessEnd, ReleaseProcessingStatus |

So per user action: data -> end via PDF = 1 + 5 + 4 = **10 callbacks in 3 workflows**; data -> confirmation = 1 + 5 = 6;
reject = 1 + 4 = 5; confirm -> PDF -> end = 1 + 5 + 4 = 10; instantiate = 5. All steps `command.type: "app"`,
`Completed`, 0 retries, 0 defers (`engine-records/*-workflows.json`).

Storage mutations: AcquireProcessingStatus, CommitProcessState, CommonTaskInitialization (only when it creates data:
the `skjema` element at instantiation, multipart), ExecuteServiceTask (the PDF, multipart) and ReleaseProcessingStatus
each end in one `POST /storage/api/v1/instances/{party}/{guid}/mutations`; CommonTaskFinalization, CleanupGeneratedFromTask,
DeleteDataOnProcessEnd and CommonTaskInitialization on Task_2, Task_Pdf and on Task_1 after reject (data element already there) made no outgoing call here.

### Enqueue request (`POST {engine}/api/v1/ttd%2Fdotnet-process-app/workflows`, no auth header)

Headers `Idempotency-Key`, `Collection-Key: {instanceGuid}`, `Content-Type: application/json; charset=utf-8`, `traceparent`.
Body keys (full example in `exchanges/A-02-post-instances.md` seq 533 and `A-12` seq 605, 610, 623):

```
{ labels: {processNextSourceTask?, processNextSourceFlow?, processNextTargetTask?, processNextInstanceGuid},
  context: {actor: {userId, authenticationLevel, nationalIdentityNumber, language}, org, app, instanceOwnerPartyId,
            instanceGuid, callbackToken: <HS256 JWT>},
  workflows: [ { ref, operationId, startAt, state: <signed state JSON string>, dependsOn: [workflowId]|null, links,
                 dependsOnHeads: true, isHead, mailbox,
                 steps: [ { operationId, command: {type: "app", maxExecutionTime, waitBudget,
                                                   data: {commandKey, payload: <JSON string>|null}},
                            retryStrategy, labels: {processNextElement}? } ] } ] }
```

Response 201 `{"workflows":[{"ref":null,"databaseId":"<uuid v7>","namespace":"ttd/dotnet-process-app"}]}`. Callback JWT
(HS256, signed with the `WorkflowEngineCallback` code): `{exp: 32472144000 (2999-01-01, the code's expiry), iat, nbf,
jti: <instanceGuid>, secret_id: "local-dev", actor_sha256, commands: [...]}`.

Signed state (`state` in the enqueue, the callbacks and the engine record): a JSON string
`{"payload": "<JSON string>", "signature": "<44-char base64 HMAC>", "secretId": "local-dev"}`, payload
`{instance: <Instance in PascalCase>, instanceVersion, processStateVersion, formData: [{id, dataType, data}], mailboxes}`.
Decoded in full once in `exchanges/A-02-post-instances.md` (seq 535) and `A-12`/`A-02` seq 533 (enqueue).

### Callbacks (engine -> front door -> app)

`POST /ttd/dotnet-process-app/instances/530001/{guid}/workflow-engine-callbacks/{CommandKey}`, headers
`Authorization: Bearer <callback JWT>`, `Collection-Key`, `Idempotency-Key: <step id>`, `Namespace`, `Operation-Id`,
`Workflow-Id`, `traceparent`. Body keys: `commandKey, actor, payload (JSON string|null), workflowId, mailbox, stepId,
executionReferenceTime, state, retryCount, executionDeadline, deferCount, firstDeferredAt, waitDeadline, isFinalWaitCheck,
earlierAttemptUnsettled`. Response always 200 `{"state": "<new signed state>", "defer": null}`. Payload `$type`s seen:
`acquireProcessingStatus` (on the Mark-as-processing step; null at instantiation), `processStateChange` (CommitProcessState:
`{oldProcessState, newProcessState, events[]}`), `commonTaskInitialization` (`{prefill: null}`), `executeServiceTask`.

### Storage mutations (`POST /storage/api/v1/instances/{party}/{guid}/mutations`, org token)

Headers `Idempotency-Key: <engine step id>` (the callback's), `If-Instance-Version-Match: n`,
`If-Process-State-Version-Match: m`. JSON body `{expectedProcessStatus: "idle"|"processing", createDataElements,
updateDataElements, deleteDataElements, deleteInstance, dataValues, presentationTexts, addCompleteConfirmation,
processState: {state, events[]}|null}`; with new data it is `multipart/form-data` with a `mutation` part and `create-0`
content parts (`createDataElements[{dataType, contentPartName, contentType, filename, refs, generatedFromTask, ...}]`).
Response `{instance, createdDataElementIds, replayed}`. The PATCH from the frontend also saves through `mutations`, with
the user JWT. Acquire sets `processing`, Release sets `idle` (both with empty `processState.events`).

## Timing (observed, warm app)

| Request | App time | Callbacks | App after the last callback |
|---|---|---|---|
| `POST /instances` | 67-82 ms (200 ms in B, 456 ms cold at session start) | 5 | 22-62 ms (polls, `GET workflows`, `GET instance`) |
| `process/next` Task_1 -> Task_2 | 72-137 ms | 6 | 17-65 ms |
| `process/next` reject | 73-206 ms | 5 | 20-69 ms |
| `process/next` -> PDF -> end | 126-154 ms | 10 | 13-47 ms |
| `process/next` validation failure / on ended | 4-9 ms | 0 | |

The app answers `process/next` **synchronously after the chain settled**: it polls `GET collections/{guid}` 2-5 times
until the collection is idle, reads `GET workflows?collectionKey={guid}` once, then reads the instance and (with
`returnInstance=true`) Register's party list. The frontend never polls; its next view comes from that response
(end -> receipt with no request; Task_2/Task_1 -> `enriched` + `bootstrap-form/{task}`).

## Calls per incoming request (observed; every block with bodies in `exchanges/`, all tables in `calls-by-request.md`)

| Incoming | Calls the app made (in order), auth |
|---|---|
| `GET /` (index) | AccessMgmt `authorizedparties` (user JWT); Profile `users/30001` (user JWT + platform access token) only once per app process |
| `POST /instances` | Register `POST partylist` (user JWT + platform access token), PDP `decision` (none), AccessMgmt `authorizedparties` (user JWT), Storage `POST instances?appId=` (user JWT), `GET instance` (user JWT), Engine `POST workflows` (none), `GET collections/{g}` x2-4 (none), [5 callbacks], Engine `GET workflows?collectionKey=` (none), Storage `GET instance` (user JWT) |
| `GET enriched` | PDP, Storage `GET instance`, `PUT readstatus?status=read` (first time), Register partylist, PDP, Engine `GET collections/{g}` |
| `GET bootstrap-form/{task}` | PDP, Storage `GET instance`, `GET data/{d}` (user JWT, `If-Match`) |
| `PATCH data` | PDP, Storage `GET instance`, `GET data/{d}`, `POST mutations` (user JWT) |
| `PUT process/next` | Storage `GET instance` (user JWT), PDP `decision` for the action (`write` when none, else the action), Storage `GET data/{d}` (user JWT; for validation, absent on reject), `GetTestOrgToken`, **`GET data/{d}` again with the org token**, AccessMgmt `authorizedparties`, Engine `POST workflows` (Mark as processing), `GET collections` polls, [callbacks], Engine `GET workflows?collectionKey=`, Storage `GET instance` x2, and with `returnInstance=true` Register partylist, PDP (task actions), Engine `GET collections/{g}` (for `process.workflow`) |
| `GET process` | PDP (task actions), Storage `GET instance` |
| `GET process/history` | PDP, Storage `GET .../process/history` |
| `GET data/{pdf}` | PDP, Storage `GET instance`, `GET data/{d}` (user JWT), `PUT readstatus?status=read` |
| each callback | `GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write` (none) then Storage `POST mutations` (org token); ExecuteServiceTask: token, PDF `POST /pdf` (no auth header), token, `POST mutations` (multipart PDF), Engine `POST workflows` |

Auth kinds per outbound call (all runs): **user JWT** = the caller's token passed on (Storage reads, `POST instances`,
`readstatus`, `process/history`, PATCH's `mutations`, Register, AccessMgmt, Profile, Authentication `refresh`);
**org token** (the `GetTestOrgToken` JWT: `urn:altinn:org ttd`, `urn:altinn:orgNumber 991825827`, scopes serviceowner,
`authenticatemethod maskinporten`) = every `mutations` from a callback and the second `GET data` in `process/next`;
**platform access token** (`PlatformAccessToken` header, RS256, `{urn:altinn:app, iss: ttd, aud: platform.altinn.no}`) =
only Register `partylist` and Profile; **none** = engine (all calls), PDP `decision`, `GetTestOrgToken`, PDF (the
org token goes in the body as the `AltinnStudioRuntime` cookie for the page the generator renders:
`url: http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/{g}/Task_Pdf?pdf=1&lang=nb&task=Task_1`,
`waitFor: #readyForPrint`, A4, 0.75in margins). **callback JWT** = engine -> app. Frontend -> app: cookie
`AltinnStudioRuntime` (user JWT) + `X-XSRF-TOKEN` on mutating requests; curl: `Authorization: Bearer`.

User JWT claims (RS256, localtest): `sub urn:altinn:party:uuid:...530001, sid, iss http://local.altinn.cloud:8000/authentication/api/v1/openid/,
urn:altinn:party:uuid, jti, urn:altinn:partyid 530001, urn:altinn:userid 30001, urn:altinn:username GunnarSkjema,
originaliss idporten, acr idporten-loa-substantial, actual_iss localtest, urn:altinn:authlevel 3, amr [TestID],
urn:altinn:authenticatemethod IdportenTestId, auth_time, nbf, exp, iat`.

## Surprises (with evidence)

1. **An action no task declares is accepted.** `{"action":"foo"}` on a valid Task_1 moved the process to Task_2
   (`exchanges/C-32-next-action-unknown-valid.md`). The app only asks the PDP (seq 1030: action `foo`, task `Task_1`)
   and the localtest PDP answered Permit although the policy has no `foo` rule. *Derived:* with the real PDP this would
   be a 403; the app does not itself check the action against the task's `<altinn:actions>`.
2. **Validation runs before the action check**: `confirm`/`foo` on an invalid Task_1 give the validation 409, not an
   action error (C-05, C-06).
3. **No action needed on the confirmation task**: an empty `process/next` on Task_2 completes it (C-26).
4. **Reject skips `CommonTaskFinalization`** of Task_2 (engine record B/C2, `Task_2 -> Task_1`), Storage logs
   `process_AbandonTask`; the data of Task_1 is kept (B-18 `bootstrap-form` initial data).
5. **A new service owner token per Storage call**: `GetTestOrgToken` is called before every service-owner request,
   91 times from the start of run B to the end of run C (no caching in the localtest path of `MaskinportenClient`).
6. **The process ends before the PDF exists in Storage's timeline**: run A `process.ended` and the events `process_EndTask
   Task_Pdf`/`process_EndEvent`/`Submited` carry 21:27:15.052, the time the `Task_1 -> Task_Pdf` workflow was created,
   while the PDF data element was created at 15.096 (`engine-records/A-storage-instanceevents.json`). Same in B and C.
7. **`process/history` (Storage) shows only the last visit of a task** and odd times: C2 history has Task_1 and Task_2
   once each (the second visits), `occured` equal to the process start for every entry, and Task_Pdf `started` equal to
   the process start (`exchanges/C-27-get-history.md`). The app passes Storage's answer on.
8. The two 409 bodies differ in shape: validation failure has `title`, "Process is ended." has none.
9. Platform access token: preview.15 sends `PlatformAccessToken` to Register and Profile even on localtest; the
   `c2519eb667` source (`PlatformAccessTokenGenerator`) returns null on localtest. The library version differs from the
   source the design is read from.
10. `process/next` reads the data element twice, once with the user token (validation) and once with the org token (A-12 seq 601, 603); on reject only the org-token read happens (B-16).
11. The callback JWT expires with the callback code (year 2999), not after the workflow.
12. Process events are named `Submited` (Storage's enum).

## Observed vs derived

Observed: every request/response in `exchanges/`, `flow.har`, `raw/`; the engine's and Storage's records in
`engine-records/`; callback order and payloads; enqueue, callback and mutation bodies; validation-failure and
ended-process responses; timings (proxy timestamps, `durationMs` per call); the frontend's requests from each click until
the next view (`flow.har`, Playwright log); the PDF download (602 bytes, md5 `69a30df4d78f72d8455c33f0a93a263e`, the
localtest emulation's fixed PDF).

Derived or not verified:
- That a real PDP would deny `foo` (surprise 1) and how the app reacts to a PDP Deny on `process/next` (not exercised).
- The PDF content: the localtest PDF emulation does not render the page, so the PDF request is real but the bytes are a stub.
- Retries, defers, callback failures and the engine's behaviour on a callback error: everything completed first time.
- Run C's behaviour through the frontend (it used curl); the frontend's built-in confirmation page (Task_2 had a layout here).
- Authentication level other than 3, other parties, a second user; signing/payment tasks; `autoDeleteOnProcessEnd`.
- Proxy attribution: calls are attached to the incoming request by W3C trace id (the app continues the caller's trace,
  the engine gives each workflow one trace), so attribution is exact for the app's own calls; callbacks are attached to
  the user request whose time window contains them (runs were sequential, no overlap).
- The browser console showed one 404 at login for a resource outside the app (not in the proxy log; not identified).
