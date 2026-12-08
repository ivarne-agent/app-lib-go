# M1 reference HTTP contract: real .NET v9 app, real frontend, real platform stack

Captured 2026-12-08 from a **running .NET app** (not derived from source), driven by the standard frontend in Chromium.
Anything not marked *derived* below was seen on the wire or in the app's log.

## How it was made

| Item | Value |
|---|---|
| App | `ttd/dotnet-form-app`, port 5006, template `src/App/template/v9/src/App` (altinn-studio `c2519eb667`) copied to scratch, config from `examples/form-app/App` (app id changed only; the texts still say "Go skjemaapp") |
| App library | NuGet `Altinn.App.Api` / `Altinn.App.Core` **9.0.0-preview.15** (the template csproj pins it; restored from the local NuGet cache), `net11.0` |
| SDK | .NET SDK 11.0.100 (the template's `global.json`) |
| Model class | hand-written `models/skjema.cs` (`Altinn.App.Models.skjema.skjema`, `varer` row class with `AltinnRowId`, `ShouldSerializeAltinnRowId`) |
| Frontend bundle | the **same file for both apps**: the Go example's `scripts/.run/frontend-dist/altinn-app-frontend.js` (md5 `d382c6a6060a630588984704b5a665b4`, 2026-11-20 build). The .NET app is pointed at a copy via `AppSettings__AppFrontendAssetBaseUrl=http://localhost:8081` (Development only) served by `cors_server.py`. The bundle shipped in the NuGet (`9.0.0-preview.15`, md5 `2d8b5221...`, 2026-11-25) is a different build and was *not* used. Go serves the same file under `/ttd/go-form-app/altinn-app-frontend/`. |
| Browser | Chrome for Testing 155.0.8059.12, Playwright (global install) driving it with `capture/flow.js` + `capture/lib.js` (`NODE_PATH=$(npm root -g) node flow.js`) |
| Platform | localtest-v2 minimal mode at `http://local.altinn.cloud:8000`, untouched. Register/Profile/Auth/PDP emulated, real Storage and workflow engine |
| Build | `dotnet build -m:1 -c Release --artifacts-path <scratch>/artifacts -p:UseSharedCompilation=false`, 4 s (packages were cached), then `dotnet build-server shutdown` |
| Run | `docs/m1-reference/run-dotnet-reference.sh` (sets all env vars; `AppSettings__RuntimeSecretsDirectory`/`RUNTIME_APP_SECRETS_*` point at an `app-codes.json` holding the `WorkflowEngineCallback` code, copied from the stack's test secrets, which is what `studioctl run` provisions; v9 refuses to start without it. `AccessTokenSettings__*` use the shared test pfx) and registers with `PUT /localtest/api/apps/ttd/dotnet-form-app` |
| Logging | `Logging__LogLevel__Default=Debug`, `System.Net.Http.HttpClient=Information` (every outgoing request line), `Microsoft.AspNetCore.Hosting.Diagnostics=Information` (every incoming request line) |

Files here: `flow.har` (209 KB, JS/CSS/fonts omitted, cookies/set-cookie/XSRF header values redacted), `exchanges/NN-*.md` (every
frontend-to-app exchange of one run, 39 files, in order; the first two are front door calls for the login), `index.html`,
`index-global-data.json`, `app-calls-by-request.md` (outgoing calls per incoming request, from the app log),
`workflow-engine-record.json` (the engine's own record of the instantiate workflow), `compare-go.md`, `capture/`.
Instance guid in the files: `5ace6c3b-...` (flow run); the second instance in the flow (exchanges 26-32) is the "open the app root again" instantiate.

## What happened, in order (exchange numbers = `exchanges/NN`)

Login: test-user picker `POST /Home/LogInTestUser` (level 3, with `AppPathSelection=ttd/dotnet-form-app`) -> 302 + cookies `AltinnPartyId, AltinnPartyUuid, AltinnStudioRuntime, altinnsession`, then the browser landed on the app.

1. 03 `GET /ttd/dotnet-form-app/` index HTML (sets `AS-XSRF-TOKEN`, `XSRF-TOKEN` cookies)
2. 04 `POST /instances?instanceOwnerPartyId=530001&language=nb` -> **201** instance JSON (no body sent; `onEntry.show = new-instance` and the single allowed party made the frontend instantiate at once, no party/instance selection shown)
3. 05, 06 `GET /instances/530001/{guid}/enriched` (twice, 200)
4. 07 `GET /api/v1/parties?allowedtoinstantiatefilter=true`
5. 08 `GET /api/authentication/keepAlive` (200, empty, refreshes the `AltinnStudioRuntime` cookie)
6. 09 `GET /instances/530001/{guid}/bootstrap-form/Task_1?language=nb` -> layouts + model schema + initial data + initial validation issues. **Form shown.** (The browser URL became `/instance/530001/{guid}/Task_1/Side1`.)
7. 10-20 eleven `PATCH /instances/530001/{guid}/data?language=nb`, one per field change (navn, etternavn, alder, radio ja, kommentar, radio nei, add row, row navn, row antall, clear navn, refill navn)
8. 21-25 reload: `GET /instance/.../Task_1/Side1` (index HTML), `enriched`, `parties`, `keepAlive`, `bootstrap-form` -> the data came back (`initialData` has navn Kari, alder 42, row Epler/3; seen in the form too)
9. 26-32 `GET /ttd/dotnet-form-app/` again: **creates another instance** (POST instances) and repeats 03-09 (the app root always instantiates when `onEntry.show` is `new-instance`)
10. 33-35 `/party-selection/explained` (index HTML, `parties`, `keepAlive`): page "Hvem vil du sende inn for?" with the one party
11. 36-39 `/instance-selection` (index HTML, `parties`, `GET /instances/530001/active`, `keepAlive`): page "Du har allerede startet å fylle ut dette skjemaet."

**There are no separate calls for layouts, layout settings, texts, application metadata, schema, footer, process or validation config.** All of it
arrives in `window.altinnAppGlobalData` (index) and `bootstrap-form`. There were **no `/process` calls** and no `/validate`, `/data/{id}` GET,
`/options`, `/api/v1/applicationmetadata` calls from this bundle for this form. Not submitted, so `process/next` was not exercised.

## Table: endpoint -> when -> request -> response -> status

All JSON responses: `Content-Type: application/json; charset=utf-8`, `Cache-Control: no-store,no-cache`. Every API request carries
the cookies and `Accept: application/json, text/plain, */*`; mutating ones carry `X-XSRF-TOKEN` (value of the `XSRF-TOKEN` cookie).

| Endpoint | Called when | Request | Response | Status seen |
|---|---|---|---|---|
| `GET /{org}/{app}/` and every SPA route (`/instance/..`, `/party-selection/..`, `/instance-selection`) | page load/reload | cookies | HTML with `window.org/app/featureToggles/altinnAppGlobalData` + bundle tags; sets `AS-XSRF-TOKEN` + `XSRF-TOKEN` | 200 |
| `POST /instances?instanceOwnerPartyId={party}&language=nb` | app root opened, `new-instance` | empty body, `X-XSRF-TOKEN` | full `Instance` JSON incl. `instanceOwner.party`, `process` (idle, `currentTask` Task_1 without `actions`), `data[]` with the auto-created `skjema` element (size 93 = `{"navn":null,...}`); header `Location: https://local.altinn.cloud:8000/{org}/{app}/instances/{party}/{guid}` (note `https` and the front door port) | 201 |
| `GET /instances/{party}/{guid}/enriched` | after instantiate (2x), each reload | - | `Instance` with `process.currentTask.{actions,userActions,read,write,elementType}`, `process.processTasks`, `process.workflow.status` | 200 |
| `GET /api/v1/parties?allowedtoinstantiatefilter=true` | every page load | - | array of `Party` (`partyId, partyUuid, partyTypeName, orgNumber, ssn` masked `010190*****`, `name, isDeleted, onlyHierarchyElementWithNoAccess, person:null, organization:null, childParties:[]`) | 200 |
| `GET /api/authentication/keepAlive` | every page load | - | empty; `Set-Cookie: AltinnStudioRuntime` | 200 |
| `GET /instances/{party}/{guid}/bootstrap-form/{task}?language=nb` | form load, reload | - | `{layouts:{<page>:{$schema,data:{hidden,layout[]}}}, dataModels:{<dataType>:{schema,initialData,dataElementId,writable,initialValidationIssues?}}, staticOptions:{}}`; `initialValidationIssues` only present on the first load (when `navn` required: one issue `code:"required"`, `source:"Required"`, `severity:1`, `customTextKey:"validation_errors.required"`), absent when the data was filled | 200 |
| `PATCH /instances/{party}/{guid}/data?language=nb` | every field change (debounced, one request per change here) | `{"patches":[{"dataElementId","patch":[...]}],"ignoredValidators":[...]}` | `{"validationIssues":[],"newDataModels":[{"dataElementId","data":{full model}}],"instance":{...}}` | 200 |
| `GET /instances/{party}/active` | `/instance-selection` | - | array of `{id:"party/guid", presentationTexts:null, dueBefore:null, lastChanged, lastChangedBy}` (newest first; `lastChangedBy` is `""` for an instance last touched by the system, the user's name otherwise) | 200 |

## PATCH details (exchanges 10-20)

Endpoint: **one** multi-patch endpoint `PATCH /instances/{party}/{guid}/data?language=nb`, `Content-Type: application/json`. Body always
`{"patches":[<one item>],"ignoredValidators":["DataAnnotations","Required","Expression"]}` (exactly these three, in this order, on every request). Each item is
`{"dataElementId":"<guid>","patch":[<RFC 6902 ops>]}`. No `previousValues` field. Every patch starts with a `test` op on the same path as the change:

```
set text            [{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Ola"}]
number              [{"op":"test","path":"/alder","value":null},{"op":"replace","path":"/alder","value":42}]      (number, not string)
radio ja -> nei     [{"op":"test","path":"/harKommentar","value":"ja"},{"op":"replace","path":"/harKommentar","value":"nei"}]
add row             [{"op":"test","path":"/varer","value":null},{"op":"replace","path":"/varer","value":[{"altinnRowId":"d139c69b-7b19-4182-94c7-83f80623dd56"}]}]
row field           [{"op":"test","path":"/varer/0/navn","value":null},{"op":"replace","path":"/varer/0/navn","value":"Epler"}]
clear a field       [{"op":"test","path":"/navn","value":"Ola"},{"op":"remove","path":"/navn"}]
```

The row guid (`altinnRowId`) is generated by the frontend. An unset value is `null` in the `test` (not absent: the .NET model always serializes all properties as `null`).
Not seen: `add` op, multi-item `patches`, `move`/`copy`.

Response (always 200 here): `validationIssues` was `[]` every time, even after clearing the required `navn`, because `Required` is in `ignoredValidators`
(the frontend validates required fields itself). `newDataModels` has **one entry per changed data element with the full model after the patch**, every
property present, unset ones `null` (`"varer":null`), row objects `{"altinnRowId","navn","antall"}`, numbers as JSON numbers (`42`, `3`). The `instance` is the
instance **without** `instanceOwner.party`, without `process.currentTask.actions`, with updated `lastChanged/lastChangedBy`, new `data[0].blobStoragePath/blobVersionId/size/lastChanged`
and `status.readStatus` 1; the `data` element's `size` grew (93 -> 94 -> ... 188). The hidden field: after "ja" the frontend showed the TextArea; after switching to "nei" it
was hidden **but `kommentar` was not removed from the data** (stays `"Hei kommentar"` in every later `newDataModels` and after reload); the frontend only strips hidden data on submit (not exercised).

## Instantiation and the workflow engine (observed)

From the app's HTTP client log, the engine's own record (`workflow-engine-record.json`, read with `GET workflows?instanceGuid=`) and its collection API:

1. `POST /instances` in the app: Register `POST partylist`, PDP `POST /authorization/api/v1/decision`, Access Management `authorizedparties`, **Storage `POST /storage/api/v1/instances?*`**, `GET` the instance back, then
2. **`POST http://workflow-engine.local.altinn.cloud:8000/api/v1/ttd%2Fdotnet-form-app/workflows`** (enqueue `Process next: StartEvent_1 -> Task_1`, idempotency key `process-next-operation-{guidN}-1`, labels `processNextTargetTask`, `processNextInstanceGuid`, role `Primary`; the request body itself was not captured, the engine's record shows its fields) and then **polls `GET .../collections/{guid}`** until the workflow is Completed (about 170 ms in total).
3. The engine calls back the app **five times**, `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/<command>`, content type `application/json; charset=utf-8`, with a bearer callback JWT (validated by `WorkflowEngineCallbackAuthenticationHandler`), in this order: `AcquireProcessingStatus`, `CommitProcessState`, `CleanupGeneratedFromTask` (nothing to save), `CommonTaskInitialization` (instantiates the app model: this is what writes the initial `skjema` data), `ReleaseProcessingStatus`. Four of them (all but Cleanup) end in **Storage `POST /storage/api/v1/instances/{party}/{guid}/mutations`** with a Maskinporten-style org token from `GET /Home/GetTestOrgToken?*` (the app signs `PlatformAccessToken` itself; the token call is the localtest emulation). Steps in the engine: all `command.type: "app"`, status Completed, 0 retries/defers.
4. After `ReleaseProcessingStatus` the app reads `GET workflows?*` and `GET` the instance from Storage, and the original `POST /instances` returns 201 with the instance that has `process.status: "idle"`, `currentTask.elementId: "Task_1"`.

The data element `createdBy` is `991825827` (the org) because the callback saved it with the org token. `enriched` shows `process.workflow.status: "idle"` (from `GET collections/{guid}`, called on each `enriched`).
**PATCH does not touch the workflow engine.**

## Storage calls per request (observed in the app log; attribution by log order, concurrent requests can blur it, see `app-calls-by-request.md`)

| Incoming | Outgoing |
|---|---|
| `GET /` | Profile `GET users/30001`, Access Management `GET enduser/authorizedparties`, `GET https://altinncdn.no/orgs/altinn-orgs.json` (first call only) |
| `POST /instances` | Register partylist, PDP decision, authorizedparties, Storage `POST /instances?*`, `GET /instances/{party}/{guid}`, workflow `POST workflows` + `GET collections/{guid}` |
| `GET /enriched` | PDP decision, Storage `GET instance`, `PUT /instances/{party}/{guid}/readstatus?*`, Register partylist, PDP decision, workflow `GET collections/{guid}` |
| `GET /bootstrap-form/Task_1` | PDP decision, Storage `GET instance`, `GET /instances/{party}/{guid}/data/{dataGuid}` |
| `PATCH /data` | PDP decision, Storage `GET instance`, `GET .../data/{dataGuid}`, **Storage `POST /instances/{party}/{guid}/mutations`** (one request, the save; no PUT of the data element and no instance re-read) |
| `GET /active` | Storage `GET /instances?*`, Register `GET organizations/991825827` |
| `GET /parties` | Access Management `authorizedparties` |
| `GET /keepAlive` | Authentication `GET /authentication/api/v1/refresh` |

The request/response **bodies** of the Storage calls (e.g. the mutations payload) were not captured (no proxy in between); only method and URL are observed.

Also seen: because the process is named `Altinn.Application`, studioctl-server auto-discovers it and probes
`GET /org/app/api/v1/applicationmetadata?checkOrgApp=false`, re-provisioning the front door periodically (the log shows repeated
`GET /ttd/dotnet-form-app/api/v1/{applicationmetadata,meta/authorizationpolicy,applicationlanguages,texts/*}` and `/testData.json`) with no
effect on the flow. The Go example avoids that by its binary name.

## Observed vs derived

Observed (ran and saw): all 39 exchanges and the bodies in `exchanges/`; index HTML and global data; PATCH payloads and responses; reload restores data; instantiate -> workflow engine
sequence (callbacks, engine record); outgoing call sequences (URLs only); everything in `compare-go.md` (curl against both running apps); the bundle md5s.

Derived or not verified:
- Storage mutation payloads, workflow enqueue body and callback bodies (not captured; the research docs in `research/` describe them from source).
- Submit / `process/next`, validation endpoint (`GET /validate`), file upload, options, PDF, signing: not exercised. Required-field validation here ran client-side only (the PATCH ignores `Required`), so server-side issues were not seen apart from the initial `required` issue in `bootstrap-form`.
- Behaviour with a second user, other party types, authentication level other than 3, or a non-`ttd` org.
- That the NuGet-bundled frontend (2026-11-25) behaves like the bundle used (2026-11-20).
- Timing/debounce of the PATCHes (my script waited 1.8 s after each action, so each change produced its own request; real typing may batch several changes in one PATCH, since `patches` is an array).
- Authorization decisions (minimal mode permits everything).
