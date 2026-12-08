# 01 – The HTTP API surface an Altinn app exposes

Research for the "Go runtime for Altinn apps" evaluation. Scope: the HTTP contract that `Altinn.App.Api` (on top of
`Altinn.App.Core`) exposes today, which a Go runtime must reproduce for the existing app frontend and for service
owners' and end users' system integrations to keep working.

Source: `Altinn/altinn-studio` at commit `c2519eb667` (library version `9.0.0-preview.*`, i.e. the v9 line; see
`src/App/backend/src/Directory.Build.props:32`). All paths below are relative to that repository root. `Api/` is short
for `src/App/backend/src/Altinn.App.Api/`, `Core/` for `src/App/backend/src/Altinn.App.Core/`, `FE/` for
`src/App/frontend/`.

## Summary of conclusions

- **Required contract (section 0).** With the scope limited to "works with the same frontend and backend services",
  the Go runtime must host: the index HTML with its embedded global data, the frontend bundle, **15 API endpoints
  the frontend always uses**, up to 23 more that are each tied to one app feature (attachments, subforms, options,
  actions, stateless, PDF preview, payment, signing, lookup), and **one callback endpoint for the workflow engine**
  (plus `/health`; the notification and Nets webhooks only for apps using those features). The PDF generator needs no
  endpoint of its own; it loads the normal frontend with the user's token. Everything else is optional.
- **Size of the whole surface.** 32 MVC controllers expose **84 method+route combinations** (77 operations in the
  Swagger snapshot, plus 7
  that are hidden from it), plus `/health`, Swagger JSON/UI and static files. Everything is attribute-routed under
  `/{org}/{app}/…`; there are no minimal-API endpoints and no events-receiver controller in this version.
- **The frontend needs far less than that.** Production frontend code calls **38 API method+route combinations** plus
  the index HTML routes; about 20 of them are enough for an ordinary form app (no payment, signing, lookup, stateless
  or subforms). 2 more are used only by the devtools. The other ~40 are for system integrations, callbacks, metadata,
  or are legacy. The frontend has no generated client; all its API types are handwritten.
- **v9 has moved work from the browser to the server.** The index HTML now embeds a `window.altinnAppGlobalData`
  blob (application metadata, UI settings, texts, profile, selected party, footer, frontend settings), and a single
  `bootstrap-form` call returns layouts, schemas, initial data, static options and validation issues. The frontend
  bundle is shipped inside the `Altinn.App.Api` NuGet package and served by the app itself, so backend and frontend
  are version-locked. A Go runtime must reproduce these aggregates, not only the classic REST endpoints.
- **Few endpoints are pass-throughs.** About a dozen are thin wrappers over Storage/Register/Profile or static file
  readers. The heavy ones – instantiation, data PATCH/POST/PUT/DELETE, `process/next`, `actions`, `validate`,
  `bootstrap-form`, PDF, signing, payment and the workflow-engine callback – are thin HTTP shells over the bulk of
  `Altinn.App.Core` (data unit of work, data processors, validators, expressions, process engine).
- **A machine-readable contract exists but is not sufficient.** Two OpenAPI 3.0.4 snapshots are verified in CI
  (`SaveJsonSwagger`: 67 paths / 77 operations / 145 schemas; `SaveCustomOpenApiSpec`: per-app, 32 paths for the test
  app). They are generated from the .NET code, describe status codes loosely, have no security schemes in the full
  document, and type form data and several bodies as free-form. Roughly 250 full HTTP request/response snapshots from
  the integration tests are a better conformance corpus.
- **XML can be dropped with limited blast radius for the frontend** (it only uses XML in a devtools button), but XML is
  today the default *storage* format for form data and the documented format for many system integrations; see
  "Candidates to leave out".
- **Hard parts:** ASP.NET-specific error shapes (a mix of ProblemDetails, plain strings, bare lists and empty bodies
  that differ per endpoint), the antiforgery token format, System.Text.Json quirks on Storage models, the
  per-endpoint authorization patchwork (several endpoints have no `[Authorize]` and rely on Storage rejecting the
  forwarded token), and the asynchronous workflow engine behind `process/next` (200 vs 202, 409/412 state conflicts).

## 0. The required contract

Scope decision: the Go runtime only has to work with the unmodified frontend and the same backend services. This
section is therefore the part that matters; everything in sections 1–7 that is not listed here is optional. Shapes
list the fields the frontend **reads or sends**, taken from its handwritten types (`FE/src/types/shared.ts`,
`FE/src/core/api-client/*.ts`, `FE/src/global.ts`), not the full .NET DTOs. `{i}` is
`{instanceOwnerPartyId}/{instanceGuid}`; all paths are under `/{org}/{app}`.

### 0.1 Required by the frontend – always

| # | Endpoint | Frontend sends | Frontend reads |
|---|---|---|---|
| F1 | GET index HTML on `/`, `/instance-selection`, `/party-selection[/*]`, `/{pageKey}`, `/instance/{partyId}/{instanceGuid}[/*]` | Cookies; query `lang`, `returnUrl`, `pdf=1` | HTML that sets `window.org`, `window.app`, `window.featureToggles`, `window.altinnAppGlobalData` (section 4) and loads the bundle; cookie `XSRF-TOKEN`; 302 to login when unauthenticated; 302 to `/party-selection/403` or `/party-selection/explained` |
| F2 | GET `/altinn-app-frontend/altinn-app-frontend.{js,css}` and the bundle's other assets | – | Static files. The frontend also derives a schema URL from the script's `src` (devtools only) |
| F3 | GET `/instances/{i}/enriched` | – | `IInstance` + `process`: `id`, `appId`, `org`, `instanceOwner`, `data[]` (each: `id`, `dataType`, `contentType`, `filename`, `size`, `tags`, `locked`, `fileScanResult`, `selfLinks.apps`, `created`, `lastChanged`, …), `status`, `selfLinks`, `process.currentTask` (`elementId`, `altinnTaskType`, `actions`, `userActions`, `read`, `write`, …), `process.processTasks[]`, `process.ended`, `process.workflow.status` (`idle`/`processing`/`failed`) and failure facts. 403 with a body containing `RequiredAuthenticationLevel` starts step-up |
| F4 | POST `/instances?instanceOwnerPartyId=&language=` | No body | 201 with the same shape as F3. 403 with `{valid, message, customTextKey?, validParties?}` is displayed; 403 with `RequiredAuthenticationLevel` starts step-up |
| F5 | POST `/instances/create?language=` | `{instanceOwner: {partyId}, prefill: {…}}` | As F4 |
| F6 | GET `/instances/{partyId}/active` | – | `[{id, lastChanged, lastChangedBy, …}]` (`ISimpleInstance`) |
| F7 | GET `/instances/{i}/bootstrap-form/{uiFolder}?dataElementId=&pdf=&language=` | – | `{layouts, dataModels: {<dataType>: {schema, initialData, dataElementId?, writable, expressionValidationConfig?, calculationConfig?, initialValidationIssues?}}, staticOptions: {<id>: {options, downstreamParameters?}}, validationIssues?}` |
| F8 | GET `/instances/{i}/data/{dataGuid}?includeRowId=true&language=` | – | The form data model as JSON (with `altinnRowId` on repeating rows). Same URL as a plain link/image source for attachments: needs correct `Content-Type` and `Content-Disposition` |
| F9 | PATCH `/instances/{i}/data?language=` | `{patches: [{dataElementId, patch: [{op, path, value?}]}], ignoredValidators: ["DataAnnotations","Required","Expression"]}`; ops used: `add`, `remove`, `replace`, `test` | `{newDataModels: [{dataElementId, data}], validationIssues: [{source, issues[]}], instance}`. Any non-2xx aborts the save |
| F10 | GET `/instances/{i}/validate?language=&onlyIncrementalValidators=` | – | `[{severity (number), code, description, field, dataElementId, source, customTextKey, customTextParameters, noIncrementalUpdates, …}]` |
| F11 | PUT `/instances/{i}/process/next?language=&returnInstance=true` | `{action}` or no body | 200 or 202 with the F3 shape. Problem body fields: `validationIssues` (409 = validation rejected), `processNextState` (`retrying`/`resumeRequired`/`instanceChanged`/`concurrentTransition`), `workflowFailure`, `detail` |
| F12 | POST `/instances/{i}/process/resume` | – | Process state; same problem fields as F11 |
| F13 | GET `/api/authentication/keepAlive` | – | 2xx + refreshed cookie. Any error sends the browser to the login URL. Skipped for anonymous apps and in PDF mode |
| F14 | PUT `/api/authentication/invalidatecookie` | No body | Result ignored |
| F15 | GET `/api/v1/parties?allowedtoinstantiatefilter=true` | – | `Party[]`: `partyId`, `partyUuid`, `partyTypeName`, `name`, `ssn`, `orgNumber`, `unitType`, `isDeleted`, `onlyHierarchyElementWithNoAccess`, `childParties[]` |
| F16 | PUT `/api/v1/parties/{partyId}` | No body | Body must equal the string `Party successfully updated`; sets the selected-party cookie |
| F17 | GET `/api/v1/texts/{language}` | – | `{language, resources: [{id, value, variables?}]}` – only when the user switches language |

Behaviour that goes with these, and is equally required:

- Cookie authentication with `AltinnStudioRuntime`; 401 on API calls without it.
- `X-XSRF-TOKEN` header check against whatever the index page put in the `XSRF-TOKEN` cookie (the mechanism behind
  it is free, section 3.2).
- `selfLinks.apps` on data elements must be URLs the browser can GET (section 3.7).
- `window.altinnAppGlobalData` with all twelve properties (section 4), including `platformFrontendSettings`, from
  which the frontend takes every URL outside the app.
- Accepting the frontend's own cookie `lang_<partyId>` (a JSON-encoded string) when choosing the embedded texts.

### 0.2 Required by the frontend – only when the app uses the feature

| Feature | Endpoint | Frontend sends | Frontend reads |
|---|---|---|---|
| Attachments | POST `/instances/{i}/data/{dataType}?language=` | Raw file; `Content-Type`; `Content-Disposition: attachment; filename=<url-encoded name>` | `{newDataElementId, instance, validationIssues, newDataModels}`; on error `uploadValidationIssues[]` |
| Attachments, subforms | DELETE `/instances/{i}/data/{dataGuid}[?language=]` | – | Success/failure only |
| Attachment tags | PUT `/instances/{i}/data/{dataGuid}/tags?ignoredValidators=…` | `{tags: []}` | Exactly 200 with `{tags, validationIssues}` |
| Malware scan | F3 | – | `data[].fileScanResult`, polled every 5 s while `Pending` |
| Subforms | POST `/instances/{i}/data/type/{dataType}` | JSON model (or `{}`) | `instance.data`, `newDataElementId`; 409 = max count reached |
| Code lists | GET `/api/options/{id}` and `/instances/{i}/options/{id}` with `language` + mapped query parameters | – | `[{value, label, description?, helpText?}]` and response header `Altinn-DownstreamParameters` |
| List component | GET `/api/datalists/{id}` and `/instances/{i}/datalists/{id}` with `size`, `page`, `sortColumn`, `sortDirection` | – | `{listItems: [], _metaData: {…}}` |
| Custom buttons, sign, pay, reject | POST `/instances/{i}/actions?language=` | `{action, buttonId?, metadata?, ignoredValidators?, onBehalfOf?}` | `{instance, updatedDataModels, updatedValidationIssues, clientActions, redirectUrl}`; on error `error.message`; 409 on `pay` reloads the page |
| External API in expressions | GET `/instances/{i}/api/external/{id}` | – | Any JSON |
| Stateless apps | GET `/api/bootstrap-form/{uiFolder}?language=&prefill=`; GET and POST `/v1/data[/anonymous]?dataType=&includeRowId=true&language=[&prefill=]` | Header `party: partyid:<id>` (not on `/anonymous`); POST body is the JSON model | F7 shape; the JSON model |
| PDF preview button | GET `/instances/{i}/pdf/preview?language=&taskId=&dataElementId=` | – | 200 with `Content-Type: application/pdf` |
| Payment | GET `/instances/{i}/payment`, `/payment/order-details` | – | `PaymentInformation`, `OrderDetails` |
| Signing | GET `/instances/{i}/signing`, `/signing/organizations`, `/signing/data-elements` | – | Zod-validated: `signeeStates[]`, `organizations[]`, `dataElements[]` |
| Person/organisation lookup components | POST `/api/v1/lookup/person`, GET `/api/v1/lookup/organisation/{orgNr}` | `{socialSecurityNumber, lastName}` | `{success, personDetails \| organisationDetails}`; 403 and 429 handled |

### 0.3 Required by backend services calling into the app

| Caller | Endpoint the app must host | Contract | Needed when |
|---|---|---|---|
| Workflow engine (`src/Runtime/workflow-engine`, `src/Runtime/workflow-engine-app`) | POST `/instances/{i}/workflow-engine-callbacks/{commandKey}` | The engine's default endpoint template is `http://{Org}-{App}-deployment.default.svc.cluster.local/{Org}/{App}/instances/{InstanceOwnerPartyId}/{InstanceGuid}/workflow-engine-callbacks/…` (`src/Runtime/workflow-engine-app/src/WorkflowEngine.App/Constants/Defaults.cs:11`). `Authorization: Bearer <token the app minted when it enqueued the workflow>`; body `AppCallbackPayload` (`commandKey`, `payload`, `workflowId`, `stepId`, `state`, `retryCount`, deadlines, `mailbox`, …; `Core/Internal/WorkflowEngine/Models/AppCommand/AppCallbackPayload.cs`); response `{state}` or a ProblemDetails whose status tells the engine whether to retry | Always in v9: instantiation and `process/next` both submit work to the engine, which drives the process by calling back |
| PDF generator (`src/Runtime/pdf3`) | The **index HTML** (F1) and, through the frontend running in the headless browser, F3, F7, F8 and the option endpoints | The app asks the generator to open `…/instance/{i}/{taskId}?pdf=1&lang=…` with the caller's token as cookie and `altinn-telemetry-traceparent`/`-tracestate` cookies, and to wait for `#readyForPrint` (`Core/Internal/Pdf/PdfService.cs:171-196`, `Core/Infrastructure/Clients/Pdf/PdfGeneratorClient.cs:105-149`). The frontend then sends `X-Altinn-IsPdf: true` and `traceparent` on its API calls and asks for `bootstrap-form?pdf=true` | Apps with a PDF service task or the preview button |
| Altinn Notifications | GET `/api/v1/notification-webhook-listener/{i}?code=` → `{sendNotification}` | Signed `code` | Only apps using instantiation notifications |
| Nets Easy | POST `/instances/{i}/payment/nets-webhook-listener` | Shared secret in `Authorization` | Only payment apps |
| Kubernetes | GET `/health` | 200 | Deployment |
| Events | none | The app only publishes events; it hosts no receiver in this version | – |
| Storage, PDP, Register, Profile, Authentication | none | Outbound only | – |

Callers of `/api/v1/applicationmetadata`, `/api/v1/meta/authorizationpolicy` and `/api/v1/meta/process` outside the
frontend were not traced (see "Not verified"); treat them as required until that is checked, they are trivial.

### 0.4 Not required

Everything else in section 1: the plain instance GET, delete/complete/substatus, legacy copy, PUT and obsolete
POST/PATCH on data, the `/type/{dataType}` GET/PUT aliases, single-tag endpoints, user-defined metadata, file scan
result, GET process and history, all `/api/…` resource and metadata readers except texts, profile, current party,
redirect validation, `validateInstantiation`, `set-query-params`, `customOpenapi.json`, Swagger, XML in any form,
custom `Index.cshtml`, and the custom API scope middleware. Section 7 says who is affected by each omission.

## 1. Endpoint inventory

The full inventory, required or not. The **FE** column and section 0 say what is required.

How the app is wired: an app's `Program.cs` (template: `src/App/template/v9/src/App/Program.cs`) calls
`AddAltinnAppControllersWithViews()`, `AddAltinnAppServices()`, Swashbuckle's `AddSwaggerGen`, then `UseSwagger`,
`UseSwaggerUI` and `UseAltinnAppCommonConfiguration()`. The latter maps the controllers
(`Api/Extensions/WebApplicationBuilderExtensions.cs:16-39`). All controllers live in `Api/Controllers/`.

Legend for the tables:

- **Auth**: `A` = `[Authorize]` (any valid Altinn token); `R`/`W`/`D`/`C` = policy `InstanceRead`/`InstanceWrite`/
  `InstanceDelete`/`InstanceComplete` (an `AppAccessRequirement` evaluated by `AppAccessHandler` from the
  `Altinn.Common.PEP` package against the PDP, registered in `Api/Extensions/ServiceCollectionExtensions.cs:518-542`);
  `PDP` = the action calls the PDP itself; `Anon` = `[AllowAnonymous]`; `none` = no authorization attribute at all, so
  the app accepts anonymous requests and relies on downstream calls failing; `+X` = the antiforgery filter is on the
  controller (section 3.2).
- **FE**: `yes` = called by production frontend code; `dev` = only from the frontend devtools; `link` = only reached
  by browser navigation or `<a href>`; `no` = no reference in `FE/src`. File references for the frontend are in
  section 2.
- **XML**: where XML is accepted or produced today.
- `{i}` = `{instanceOwnerPartyId:int}/{instanceGuid:guid}`. All routes are prefixed with `/{org}/{app}`.
- **Kind**: `P` = pass-through or static (little logic beyond a platform call or a file read); `L` = real app logic.

### 1.1 Index HTML and static content

| Method and route | Purpose | Auth | Response | FE | Kind |
|---|---|---|---|---|---|
| GET `/`, `/instance-selection`, `/party-selection`, `/party-selection/{errorCode}`, `/{pageName:int}`, `/instance/{partyId}/{instanceGuid}`, `/instance/{partyId}/{instanceGuid}/{*rest}` | Serve the single-page app. Query: `dontChooseReportee`, `returnUrl`, `lang`, `frontendVersion`. One action, seven route templates (`HomeController.cs:80-87`) | none; redirects to platform authentication when anonymous use is not allowed | `text/html; charset=utf-8`, or 302 | link (all SPA routes) | L |
| GET `/set-query-params` | Stateless apps: copies allow-listed query parameters into `sessionStorage` through an inline script, then redirects to the app (`HomeController.cs:179-246`) | none | `text/html` with a nonce CSP header; 400 `text/plain` | no (entry link from outside) | L |
| GET `/altinn-app-frontend/*`, `/custom-css/*`, `/custom-js/*` and other `wwwroot` files | Static files, `UseStaticFiles("/{org}/{app}")` | none | file | yes | P |
| GET `/health` (not under `/{org}/{app}`) | Health check, always healthy (`Api/Infrastructure/Health/HealthCheck.cs`) | none | `text/plain` "Healthy" | no (Kubernetes) | P |
| GET `/swagger/v1/swagger.json`, `/swagger/*` | Swashbuckle document and UI, registered in the app's own `Program.cs` | none | JSON / HTML | no | P |
| GET `/v1/customOpenapi.json` | Per-app OpenAPI document built by hand (`CustomOpenApiController.cs:79`, 1 700 lines) | none | JSON | no | L |

### 1.2 Instances

| Method and route | Purpose | Auth | Request | Response | XML | FE | Kind |
|---|---|---|---|---|---|---|---|
| GET `/instances/{i}` | Read instance; marks it read unless the caller is the service owner (`InstancesController.cs:148-216`) | A + PDP `read` +X | – | 200 `InstanceResponse` | – | no | P |
| GET `/instances/{i}/enriched` | Instance plus enriched process state (authorized actions, read/write, task metadata, live workflow status). Query `includeWorkflowStatus` (`:231-306`) | A + PDP `read` +X | – | 200 `EnrichedInstanceResponse` | – | **yes** (polled) | L |
| POST `/instances?instanceOwnerPartyId=&language=` | Instantiate. Body empty, JSON instance template, or `multipart/form-data` with part `instance` (JSON), optional part `notification`, and one part per data type as prefill (`:322-620`). `[RequestSizeLimit(2000 MB)]` | A + PDP `instantiate` +X | none / JSON / multipart | 201 `InstanceResponse` + `Location`; 400/403/404/409 strings; 403 `InstantiationValidationResult`; 500 `WorkflowInitializationProblemDetails` | prefill parts may be XML or JSON | **yes** (no body) | L |
| POST `/instances/create?language=` | "Simplified" instantiation: JSON `InstantiationInstance` (`instanceOwner`, `dueBefore`, `visibleAfter`, `prefill` map, `sourceInstanceId`, `notification`) (`:636-970`) | A + PDP +X | JSON | as above | – | **yes** | L |
| GET `/legacy/instances/{i}/copy?language=` | Copy an archived instance and 302 to the new one in the UI. A mutating GET, users only, called from the Altinn inbox (`:986-1200`) | A + PDP | – | 302; 400/403/409/500 | – | no | L |
| POST `/instances/{i}/complete` | Service owner confirms the instance complete | C +X | – | 200 `Instance`; 409 problem | – | no | P |
| PUT `/instances/{i}/substatus` | Service owner sets substatus (`label`, `description`); requires org claim equal to the app owner | A +X | JSON `Substatus` | 200 `Instance`; 400; 403; 409 | – | no | P |
| DELETE `/instances/{i}?hard=` | Soft or hard delete | D +X | – | 200 `Instance`; 409 problem | – | no | P |
| GET `/instances/{partyId}/active` | Active instances of the app for a party, with "last changed by" names resolved (`:1434-1495`) | A +X | – | 200 `SimpleInstance[]` | – | **yes** | P |

### 1.3 Data elements (form data and attachments)

Controller: `DataController.cs`, route prefix `/instances/{i}/data`, all `+X`, `[RequestSizeLimit(2000 MB)]` on the
body-reading actions.

| Method and route | Purpose | Auth | Request | Response | XML | FE | Kind |
|---|---|---|---|---|---|---|---|
| POST `/data?dataType=` (`:102-170`) | Obsolete create. Same implementation as below, but 400 is a bare `ValidationIssueWithSource[]` and 201 is the `DataElement` | W | as below | 201 `DataElement` + `Location` | as below | no | L |
| POST `/data/type/{dataType}` and POST `/data/{dataType}` (`:177-214`) | Create a data element. Form data type: body is the model (or empty for a blank model), prefill and data processors run. Attachment type: raw bytes with `Content-Type` and `Content-Disposition: attachment; filename=…`, file analysis and validation run. Query: `ignoredValidators`, `language` | W | JSON or XML model; or binary | 200 `DataPostResponse` (`newDataElementId`, `instance`, `validationIssues`, `newDataModels`); 400 `DataPostErrorResponse` (`uploadValidationIssues`); 404/409/413 problem | form data body may be XML | **yes** – `/data/{dataType}` for attachments, `/data/type/{dataType}` for subform rows | L |
| GET `/data/{dataGuid}` and `/data/{dataGuid}/type/{dataType}` (`:441-507`) | Form data: the model as JSON after `IDataProcessor.ProcessDataRead`; `includeRowId=true` also persists generated row ids. Attachment: the file stream with `Content-Disposition` | R | – | 200 model JSON, or binary with stored content type | `Accept: application/xml` returns the model as XML (MVC XML formatter) | **yes** (first route; also as download link) | L |
| PUT `/data/{dataGuid}` and `/data/{dataGuid}/type/{dataType}` (`:523-585`) | Replace form data (whole model) or binary content | W | JSON or XML model; or binary + `Content-Disposition` | form data: 201 `DataElement`, or 200 `CalculationResult` with `changedFields` if data processors changed something; binary: 201 `DataElement` | yes, both directions | dev (XML upload button) | L |
| PATCH `/data/{dataGuid}` (`:601-640`) | Obsolete single-element JSON Patch | W | `DataPatchRequest` | 200 `DataPatchResponse` | – | no | L |
| PATCH `/data` (`:656-735`) | JSON Patch (RFC 6902 subset: `add`, `remove`, `replace`, `test`) on one or more form data elements, then data processors and incremental validation | W | `DataPatchRequestMultiple`: `patches[{dataElementId, patch[]}]`, `ignoredValidators[]`, `expectedProcessStateVersion` | 200 `DataPatchResponseMultiple` (`validationIssues`, `newDataModels`, `instance`); 409 (`test` failed, or conflict), 412 (process state version), 422, 404, 400 problem | – | **yes** (the save path) | L |
| DELETE `/data/{dataGuid}` (`:749-840`) | Delete a data element, run data processors and validation. Query `ignoredValidators`, `language` | W | – | 200 `DataDeleteResponse` | – | **yes** | L |
| GET `/data/{dataGuid}/tags` | Read tags (`DataTagsController.cs:73`) | R | – | 200 `{tags}` | – | no | P |
| POST `/data/{dataGuid}/tags` | Add one tag; body is a JSON string (`:129`) | W | `"tag"` | 201 `{tags}` | – | no | P |
| DELETE `/data/{dataGuid}/tags/{tag}` | Remove one tag (`:198`) | W | – | 204 | – | no | P |
| PUT `/data/{dataGuid}/tags?ignoredValidators=&language=` | Replace all tags and return validation issues (`:243`) | W | `{tags[]}` | 200 `{tags, validationIssues}` | – | **yes** | L |
| GET `/data/{dataGuid}/user-defined-metadata` | Read key/value metadata (`UserDefinedMetadataController.cs:66`) | R | – | 200 `{userDefinedMetadata[]}` | – | no | P |
| PUT `/data/{dataGuid}/user-defined-metadata` | Replace metadata; rejects duplicate and reserved keys (`:109`) | W | same DTO | 200; 400; 404; 409 | – | no | P |
| GET `/instances/{i}/filescanresult` | Aggregate malware scan status of all data elements (`FileScanController.cs:35-58`) | A | – | 200 `InstanceFileScanResult` | – | no (reads `fileScanResult` from the instance) | P |

`DataTagsController`, `UserDefinedMetadataController` and the two lookup controllers declare
`[Consumes("application/json")]` and `[Produces("application/json")]`, so they never negotiate XML.

### 1.4 Stateless data

Controller: `StatelessDataController.cs`, prefix `/v1/data`, `+X`. Used by apps whose `onEntry.show` is a UI folder
instead of an instance.

| Method and route | Purpose | Auth | Request | Response | XML | FE | Kind |
|---|---|---|---|---|---|---|---|
| GET `/v1/data?dataType=&includeRowId=&language=&prefill=` (`:83-158`) | New prefilled model for the party in header `party: partyid:123 \| person:<ssn> \| org:<orgnr>` (default: the selected party) | A + PDP `read` | – | 200 model; 400 strings; 403 | response negotiable | **yes** | L |
| POST `/v1/data?dataType=…` (`:244-317`) | Run prefill and data processing on a posted model ("calculate") | A + PDP `read` | JSON or XML model | 200 model | request and response | **yes** (JSON) | L |
| GET `/v1/data/anonymous?dataType=…` (`:198-227`) | As GET above, no user, no prefill | Anon | – | 200 model | response negotiable | **yes** | L |
| POST `/v1/data/anonymous?dataType=…` (`:319-359`) | As POST above, no user | Anon | JSON or XML model | 200 model | request and response | **yes** (JSON) | L |

### 1.5 Process

Controller: `ProcessController.cs`, prefix `/instances/{i}/process`, class-level `A +X`.

| Method and route | Purpose | Auth | Request | Response | FE | Kind |
|---|---|---|---|---|---|---|
| GET `/process?includeWorkflowStatus=` (`:75-118`) | Enriched process state | R | – | 200 `AppProcessState` | no (uses `/enriched`) | L |
| PUT `/process/next?language=&lang=&elementId=&returnInstance=` (`:135-250`) | Move the process forward: authorize the action, validate, end task, start next, run service tasks through the workflow engine | A (action authorized inside the engine) | optional `{action, actionOnBehalfOf}` | 200 or **202** (workflow parked) with `AppProcessState`, or `EnrichedInstanceResponse` when `returnInstance=true`; 409 problem with `validationIssues` and/or `processNextState`; 403/500/504 problem with `workflowFailure` | **yes** (`returnInstance=true`) | L |
| POST `/process/resume` (`:252-321`) | Resume a task whose workflow failed | A | – | 200/202 `AppProcessState`; 409 | **yes** | L |
| GET `/process/history` (`:323-360`) | Process history from Storage | R | – | 200 `ProcessHistoryList` | no | P |
| POST `/instances/{i}/workflow-engine-callbacks/{commandKey}` (`WorkflowEngineCallbackController.cs:53`) | The workflow engine calls back into the app to run one process command (task start/end hooks, service tasks, state commit). Carries an opaque `state` blob and a `Collection-Key` header | own scheme: `Authorization: Bearer <app-minted callback token>` bound to instance and command (`Api/Infrastructure/Authentication/WorkflowEngineCallbackAuthenticationHandler.cs`) | `AppCallbackPayload` | 200 `AppCallbackResponse{state}`; 404/409/422/500 problem | no (workflow engine) | L |

### 1.6 Validation and user actions

| Method and route | Purpose | Auth | Request | Response | FE | Kind |
|---|---|---|---|---|---|---|
| GET `/instances/{i}/validate?ignoredValidators=&onlyIncrementalValidators=&language=` (`ValidateController.cs:48-113`) | Run all validators for the current task | A | – | 200 `ValidationIssueWithSource[]`; 409 problem when no task | **yes** | L |
| POST `/instances/{i}/actions?language=` (`ActionsController.cs:68-246`) | Run a custom `IUserAction` (also built-in `sign`, `pay`, `reject` style actions), save changed data, validate | A + authorizes the action against the PDP; users and system users only; +X | `UserActionRequest` (`action`, `buttonId`, `metadata`, `ignoredValidators`, `onBehalfOf`) | 200 `UserActionResponse` (`instance`, `updatedDataModels`, `updatedValidationIssues`, `clientActions`, `redirectUrl`, `error`); 400 problem; 401; 403; 404/409/500 `UserActionResponse`; 409 plain text or problem | **yes** | L |

### 1.7 Options, data lists and external APIs

| Method and route | Purpose | Auth | Response | FE | Kind |
|---|---|---|---|---|---|
| GET `/api/options/{optionsIdOrLibraryRef}?language=&<any>` (`OptionsController.cs:54-103`) | Code list from an `IAppOptionsProvider`, an `options/*.json` file, or the Altinn 3 library when the id is `lib**org**codeListId**version`. All other query parameters are passed to the provider | none | 200 `AppOption[]` + header `Altinn-DownstreamParameters`; 404 | **yes** | L |
| GET `/instances/{i}/options/{optionsIdOrLibraryRef}` (`:120-183`) | Same, with instance context (`IInstanceAppOptionsProvider`), falling back to the non-instance providers | R | as above | **yes** | L |
| GET `/api/datalists/{id}?language=&<any>` (`DataListsController.cs:33-47`) | Paged/sorted list from an `IDataListProvider` (`size`, `page`, `sortColumn`, `sortDirection` are ordinary query keys) | none | 200 `DataList`; 404 | **yes** | L |
| GET `/instances/{i}/datalists/{id}` (`:59-82`) | Same, with instance context | R | as above | **yes** | L |
| GET `/instances/{i}/api/external/{externalApiId}?<any>` (`ExternalApiController.cs:36-80`) | Data from an app-defined `IExternalApiClient`, for expressions in the UI | R | 200 any JSON; 400/500 `text/plain` | **yes** | L |

### 1.8 UI resources, texts and metadata

| Method and route | Purpose | Auth | Response | XML | FE | Kind |
|---|---|---|---|---|---|---|
| GET `/instances/{i}/bootstrap-form/{uiFolder}?dataElementId=&pdf=&language=` (`FormBootstrapController.cs:74-152`) | Everything a form needs in one call: `layouts`, `dataModels{schema, initialData, dataElementId, writable, expressionValidationConfig, calculationConfig, initialValidationIssues}`, `staticOptions`, `validationIssues` | R +X | 200 `FormBootstrapResponse`; 400/404/409 problem. `Cache-Control: no-store` | – | **yes** | L |
| GET `/api/bootstrap-form/{uiFolder}?language=&prefill=` (`:168-270`) | Stateless variant; anonymous only if every referenced data type allows it, otherwise PDP `read` on the selected party | none + conditional PDP +X | as above; 403 | – | **yes** | L |
| GET `/api/layouts/{id}` (`ResourceController.cs:62-68`) | All layout files of a UI folder as one JSON string | none | 200 JSON | – | dev | P |
| GET `/api/layoutsettings/{id}` | `Settings.json` of a UI folder | none | 200 JSON | – | no | P |
| GET `/api/layoutsets` | Obsolete; always 400 with an explanation (`:93-104`) | none | 400 | – | no | P |
| GET `/api/jsonschema/{id}` | JSON schema of a data model | none | 200 JSON | – | no | P |
| GET `/api/xsdschema/{id}` | XSD of a data model | none | 200 `application/xml`; 404 | XML only | no | P |
| GET `/api/validationconfig/{dataTypeId}` | Expression validation config | none | 200 JSON | – | no | P |
| GET `/api/v1/footer` | `footer.json` | none | 200 JSON; 204 | – | no | P |
| GET `/api/v1/texts/{language}` (`TextsController.cs:35-58`) | Text resources; falls back to `nb`; language must be two characters | none | 200 `TextResource`; 400; 404 | – | **yes** (on language change) | P |
| GET `/api/v1/applicationlanguages` | Languages that have a text resource file | none | 200 `[{language}]` | – | no | P |
| GET `/api/v1/applicationmetadata?checkOrgApp=` (`ApplicationMetadataController.cs:41-58`) | `applicationmetadata.json` plus library-added fields; `Cache-Control: public, max-age=60`; 409 `text/plain` if org/app in the URL is not this app | Anon | 200 `ApplicationMetadata` | – | no | P |
| GET `/api/v1/meta/authorizationpolicy` | The XACML policy file | Anon | 200 `text/xml` | XML only | no | P |
| GET `/api/v1/meta/process` | The BPMN file | Anon | 200 `text/xml` | XML only | no | P |
| GET `/api/v1/applicationsettings` | `FrontEndSettings` dictionary, keys camel-cased (`ApplicationSettingsController.cs:36-50`) | none | 200 JSON | – | no | P |

### 1.9 Authentication, party and profile

| Method and route | Purpose | Auth | Response | FE | Kind |
|---|---|---|---|---|---|
| GET `/api/authentication/keepAlive` (`AuthenticationController.cs:35-56`; the template is `api/[controller]/keepAlive`, routing is case-insensitive) | Calls platform authentication `refresh` with the current token and sets the `AltinnStudioRuntime` cookie again | A | 200 empty + `Set-Cookie`; 400 | **yes** (every 10 min and on focus) | P |
| PUT `/api/authentication/invalidatecookie` (`:64-72`) | Deletes the runtime cookie | A (no antiforgery filter on this controller) | 200 | **yes** (before step-up) | P |
| GET `/api/authorization/parties/current?returnPartyObject=` (`AuthorizationController.cs:47-107`) | Selected party id, or the party object; 204 and clears the party cookie when the user cannot represent it | A | 200 int or `Party`; 204; 401 | no (from `altinnAppGlobalData`) | P |
| GET `/api/v1/parties?allowedToInstantiateFilter=` (`PartiesController.cs:41-73`) | Parties the user can represent, SSN masked | A | 200 `Party[]` | **yes** | P |
| POST `/api/v1/parties/validateInstantiation?partyId=` (`:86-180`) | Obsolete: may this party instantiate? | A | 200 `InstantiationValidationResult` | no | L |
| PUT `/api/v1/parties/{partyId}` (`:195-244`) | Select party: validates and sets the `AltinnPartyId` cookie on the host domain | A (no antiforgery filter) | 200 the JSON string `"Party successfully updated"`; 400 | **yes** (compares the body to that exact string) | P |
| GET `/api/v1/profile/user` (`ProfileController.cs:33-47`) | Profile of the logged-in user, SSN masked | A | 200 `UserProfile`; 400 for non-users | no (from `altinnAppGlobalData`) | P |
| GET `/api/v1/lookup/organisation/{orgNr}` (`LookupOrganizationController.cs:44-62`) | Organisation name from Register | none +X | 200 `{success, organisationDetails}`; 500 problem | **yes** | P |
| POST `/api/v1/lookup/person` (`LookupPersonController.cs:43-62`) | Person lookup by national id + last name in Register | none +X | 200 `{success, personDetails}`; 403/429/500 problem | **yes** | P |
| GET `/api/v1/redirect?url=` (`RedirectController.cs:22-39`) | Validates a base64 return URL against the host name | Anon | 200 decoded URL; 400 | no (`returnUrl` is in `altinnAppGlobalData`) | P |

`AuthorizationController.ValidateSelectedParty` (`AuthorizationController.cs:118-120`) has `[HttpGet]` with no route
template on a controller with no `[Route]`. With only `MapControllers()` it has no route, and it is absent from the
Swagger snapshot, so it is dead code.

### 1.10 PDF, payment, signing and callbacks

| Method and route | Purpose | Auth | Response | FE | Kind |
|---|---|---|---|---|---|
| GET `/instances/{i}/pdf/preview?taskId=&dataElementId=&language=` (`PdfController.cs:72-190`) | Render a preview PDF for the current task, a PDF service task or a subform. Rate limited (fixed window, one shared partition; 429 with `Retry-After`) | A | 200 `application/pdf`; 400/404 `text/plain`; 429 | **yes** (preview button, raw `fetch`) | L |
| GET `/instances/{i}/payment?language=&taskId=` (`PaymentController.cs:63-175`) | Payment status and order for a payment task; starts the payment if needed | none +X | 200 `PaymentInformation`; 400 problem | **yes** | L |
| GET `/instances/{i}/payment/order-details?language=` (`:190-225`) | Order lines from the app's `IOrderDetailsCalculator` | none +X | 200 `OrderDetails` | **yes** | L |
| POST `/instances/{i}/payment/nets-webhook-listener` (`:238-322`) | Nets Easy webhook; shared secret in the `Authorization` header; reads the instance as service owner. Hidden from Swagger | Anon | 200; 400; 401 | no (Nets) | L |
| GET `/instances/{i}/signing?language=&taskId=` (`SigningController.cs:69-172`) | Signee list and status for a signing task. `Cache-Control: no-store` | none +X | 200 `SigningStateResponse`; 400/409 problem | **yes** (every 60 s) | L |
| GET `/instances/{i}/signing/organizations` (`:185-261`) | Organisations the user may sign on behalf of | none +X; 401 unless a user | 200 | **yes** | L |
| GET `/instances/{i}/signing/data-elements` (`:273-320`) | Data elements to be signed | none +X | 200 `SigningDataElementsResponse` | **yes** | L |
| GET `/api/v1/notification-webhook-listener/{i}?code=` (`NotificationCallbackController.cs:35-95`) | Altinn Notifications "send condition" callback for instantiation notifications; a signed `code` authenticates it. Hidden from Swagger | Anon | 200 `{sendNotification}`; 401; 500 | no (Notifications) | L |

### 1.11 Count

| Group | Method+route combinations |
|---|---|
| In the Swagger snapshot | 77 (8 of them HTML routes of `HomeController`) |
| Hidden from Swagger: `customOpenapi.json`, legacy copy, Nets webhook, notification webhook | 4 |
| Removed from Swagger by a document filter, but routed: POST `/data/{dataType}`, GET and PUT `/data/{dataGuid}/type/{dataType}` (`Api/Extensions/SwaggerFilterExtensions.cs:124-129`) | 3 |
| **Total MVC** | **84**, in 32 controllers |
| Outside MVC | `/health`, Swagger JSON + UI, static files |

There is no events-receiver controller in this version; a search for `EventsReceiver` in `src/App/backend/src` finds
nothing. Events are only pushed out through `IEventsClient`.

## 2. Who calls what

### 2.1 The frontend

The frontend uses a small `fetch` wrapper, not axios (`src/common/ts/http-client/src/httpClient.ts`), configured in
`FE/src/core/httpClient.ts`. URLs are built in `FE/src/utils/urls/appUrlHelper.ts` and `FE/src/core/api-client/*.ts`;
the call sites are in `FE/src/core/queries/`. There is no generated client.

| Endpoint | Where in the frontend | What it depends on |
|---|---|---|
| GET `/instances/{i}/enriched` | `FE/src/core/api-client/instance.api.ts:30-32`, `FE/src/core/queries/instance/instance.queries.ts:60-72` | The only source of instance and process state. Polled every 250 ms (20 times, then with backoff) while a process change is pending or `process.workflow.status` is `processing`, and every 5 s while a file scan is pending. A 403 whose body contains `RequiredAuthenticationLevel` starts the step-up flow |
| POST `/instances?instanceOwnerPartyId=&language=` | `instance.api.ts:48-52` | No body. 403 with an `InstantiationValidationResult` body is shown to the user |
| POST `/instances/create` | `instance.api.ts:63-64` | JSON `{instanceOwner: {partyId}, prefill}` |
| GET `/instances/{partyId}/active` | `instance.api.ts:37` | – |
| POST `/data/{dataType}?language=` | `appUrlHelper.ts:30-33`, `FE/src/core/queries/queries.ts:57-74` | Raw file body, `Content-Type` from the file, `Content-Disposition: attachment; filename=<url-encoded>`. Reads `uploadValidationIssues` from an error body |
| POST `/data/type/{dataType}` | `appUrlHelper.ts:58-59`, `queries.ts:119-129` | Subform rows; reads `instance.data` and `newDataElementId`; 409 means max count reached |
| GET `/data/{dataGuid}?includeRowId=true&language=` | `appUrlHelper.ts:50-51`, `FE/src/core/queries/formData/formData.queries.ts` | Also used as download link and image source through `selfLinks.apps` |
| DELETE `/data/{dataGuid}` | `appUrlHelper.ts:55-62`, `queries.ts:108-136` | Attachments and subform rows |
| PATCH `/data?language=` | `appUrlHelper.ts:53`, `FE/src/core/queries/formData/save.ts:122` | Sends `ignoredValidators: ["DataAnnotations","Required","Expression"]` (the validators the frontend runs itself). Reads `newDataModels`, `validationIssues`, `instance` |
| PUT `/data/{dataGuid}/tags?ignoredValidators=…` | `appUrlHelper.ts:35-39`, `queries.ts:85-106` | Requires exactly 200 |
| GET/POST `/v1/data`, `/v1/data/anonymous` | `appUrlHelper.ts:41-48`, `save.ts:104-116` | Header `party: partyid:<id>` when a party is selected |
| PUT `/process/next?language=&returnInstance=true` | `appUrlHelper.ts:90-96`, `FE/src/core/queries/process/processMutations.ts:56-68` | Body `{action}` or none. Interprets `validationIssues`, `processNextState` (`retrying`, `resumeRequired`, `instanceChanged`, `concurrentTransition`) and `workflowFailure` in problem bodies (`FE/src/core/api-client/process.types.ts`) |
| POST `/process/resume` | `appUrlHelper.ts:98`, `processMutations.ts:89-97` | Same error handling |
| GET `/validate?language=&onlyIncrementalValidators=` | `FE/src/core/api-client/backendValidation.api.ts:11-15` | – |
| POST `/actions?language=` | `appUrlHelper.ts:64-67`, `FE/src/core/api-client/actions.api.ts:38-54` | Custom buttons, `sign`, `pay`. Follows `redirectUrl`; reads `error.message` |
| GET options and datalists (both variants) | `appUrlHelper.ts:136-219` | Reads the `Altinn-DownstreamParameters` response header (`FE/src/features/options/useGetOptions.ts:173`) |
| GET bootstrap-form (both variants) | `appUrlHelper.ts:221-263`, `FE/src/core/queries/formBootstrap/index.ts` | – |
| GET `/api/v1/texts/{language}` | `FE/src/core/api-client/textResources.api.ts:6` | Only when the language differs from the embedded one |
| GET `keepAlive`, PUT `invalidatecookie` | `appUrlHelper.ts:9-11`, `FE/src/core/queries/auth/index.tsx:25-54` | Any keepAlive error redirects to the login URL |
| GET `/api/v1/parties?allowedtoinstantiatefilter=true`, PUT `/api/v1/parties/{id}` | `FE/src/core/api-client/party.api.ts:9-14` | – |
| Lookup organisation / person | `FE/src/core/api-client/lookup.api.ts:81,112` | Bodies validated with Ajv; 403 and 429 have their own messages |
| GET `/pdf/preview` | `appUrlHelper.ts:81-88`, `FE/src/utils/pdfPreview/generatePdfPreview.ts:17-26` | Requires 200 and `Content-Type: application/pdf` |
| GET payment, order-details | `appUrlHelper.ts:20-28` | – |
| GET signing (3 endpoints) | `FE/src/core/api-client/signing.api.ts`, `signingDocuments.api.ts` | Bodies validated with Zod |
| GET `/api/external/{id}` | `queries.ts:195` | – |
| GET `/api/layouts/{uiFolder}` | `appUrlHelper.ts:74`, `queries.ts:163` | Devtools PDF preview only |
| GET/PUT `/data/{dataGuid}` as XML | `FE/src/features/devtools/components/DownloadXMLButton/DownloadXMLButton.tsx:39,58` | Devtools only; the only XML use in the frontend |

The frontend router (basename `/{org}/{app}`, `FE/src/routesBuilder.ts:9-21`) has the client routes `/`,
`instance-selection`, `party-selection/*`, `:pageKey` and `instance/:partyId/:instanceGuid[/…]`, so a reload on any of
them must return the index HTML. That matches the seven `HomeController` templates.

The frontend also calls URLs outside the app, all taken from `altinnAppGlobalData.platformFrontendSettings`
(`Core/Configuration/PlatformFrontendSettings.cs`): the Altinn logo and postal code registry on the CDN, the Broker
API (file transfer component, tus upload), and navigation targets such as login, logout, step-up, inbox and access
management. A Go runtime must supply the same settings object.

### 2.2 System integrations (service owners and end-user systems)

Not referenced by the frontend, but documented for API clients – most are in the per-app `customOpenapi.json`
(section 5): GET and DELETE `/instances/{i}`, multipart POST `/instances`, POST `/complete`, PUT `/substatus`,
GET/PUT `/data/{dataGuid}[/type/{dataType}]`, POST `/data/type/{dataType}`, GET `/process`, GET `/process/history`,
the tags and user-defined-metadata endpoints, GET `/filescanresult`, GET `/api/v1/applicationmetadata`,
`/api/v1/meta/*`, `/api/jsonschema`, `/api/xsdschema`. These clients authenticate with a bearer token, not a cookie.

### 2.3 Platform and third-party callers

- Workflow engine: POST `…/workflow-engine-callbacks/{commandKey}`.
- Altinn Notifications: GET `/api/v1/notification-webhook-listener/{i}`.
- Nets Easy: POST `…/payment/nets-webhook-listener`.
- Altinn inbox (browser navigation): GET `/legacy/instances/{i}/copy`, and the index routes.
- Platform authorization, Studio and others read `/api/v1/meta/authorizationpolicy`, `/api/v1/meta/process` and
  `/api/v1/applicationmetadata` (who exactly is listed under "Not verified").
- The PDF generator loads the index HTML in a headless browser, so in PDF mode the frontend itself is the caller
  (header `X-Altinn-IsPdf: true`).
- Kubernetes: `/health`.

### 2.4 Legacy, deprecated or dead

- `[Obsolete]`: POST `/data?dataType=`, PATCH `/data/{dataGuid}`, POST `/api/v1/parties/validateInstantiation`,
  GET `/api/layoutsets` (always 400).
- Superseded for the v9 frontend by `altinnAppGlobalData` and `bootstrap-form`: `/api/layouts`, `/api/layoutsettings`,
  `/api/jsonschema`, `/api/validationconfig`, `/api/v1/footer`, `/api/v1/applicationlanguages`,
  `/api/v1/applicationsettings`, `/api/v1/profile/user`, `/api/authorization/parties/current`, `/api/v1/redirect`,
  GET `/process`.
- Dead: `AuthorizationController.ValidateSelectedParty`.

## 3. Cross-cutting HTTP behaviour

### 3.1 Middleware order

`Api/Extensions/WebApplicationBuilderExtensions.cs:16-39`, preceded by Swagger middleware from the app's `Program.cs`:

1. Developer exception page (Development only).
2. `SecurityHeadersMiddleware`: adds `X-Frame-Options: deny`, `X-Content-Type-Options: nosniff`,
   `X-XSS-Protection: 0`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store,no-cache` to **every** response
   (`Api/Infrastructure/Middleware/SecurityHeadersMiddleware.cs:30-41`).
3. Routing.
4. Static files under `/{org}/{app}`.
5. Authentication, then authorization.
6. `TelemetryEnrichingMiddleware`: tags the request span and metrics with authentication type, token issuer, party id,
   instance id and data element id.
7. `ScopeAuthorizationMiddleware` (section 3.3).
8. Rate limiter (only the PDF preview policy).
9. Endpoints (`MapControllers`).
10. Health checks at `/health`.

MVC-wide filters: `InstanceStateConflictExceptionFilter` and `TelemetryEnrichingResultFilter`
(`Api/Extensions/ServiceCollectionExtensions.cs:54-59`). There is no CORS configuration and no response compression in
the library; a search for `Cors` in `src/App/backend/src` finds nothing.

### 3.2 Authentication and XSRF

- **Scheme.** The default scheme forwards to `JwtCookie` (package `JwtCookieAuthentication`, not in this repository)
  for everything except workflow callbacks (`ServiceCollectionExtensions.cs:544-592`). It accepts the JWT from the
  cookie `AltinnStudioRuntime` (`Core/Constants/General.cs:21`) or from `Authorization: Bearer`. Validation: signing
  key from the OpenID metadata at `AppSettings:OpenIdWellKnownEndpoint`, lifetime with zero clock skew; issuer and
  audience are **not** validated.
- **Who is calling.** `IAuthenticationContext.Current` (`Core/Features/Auth/AuthenticationContext.cs`,
  `Authenticated.cs`) classifies the token as `None`, `User`, `Org`, `ServiceOwner`, `SystemUser` or `App` (workflow
  callback), with a special parser for old localtest tokens. Several endpoints branch on this type.
- **Keep-alive.** GET `keepAlive` exchanges the token at platform authentication `refresh` and re-issues the cookie
  with `Domain=<GeneralSettings:HostName>`, `HttpOnly`, `Secure`, `SameSite=Lax`. The frontend calls it every 10
  minutes.
- **Selected party.** Cookie `AltinnPartyId` (name overridable), set by PUT `/api/v1/parties/{partyId}` on the host
  domain and expired on parent domains (`Api/Helpers/PartySelectionCookie.cs`). It is read on every user request to
  resolve the selected party.
- **Unauthenticated browser.** The index action redirects to
  `{ApiAuthenticationEndpoint}authentication?goto=<app url>[&iss=<AppOidcProvider>][&DontChooseReportee=true]`
  (`HomeController.cs:144-159`). API endpoints answer 401.
- **XSRF.** ASP.NET antiforgery with cookie `AS-XSRF-TOKEN` and header `X-XSRF-TOKEN`
  (`ServiceCollectionExtensions.cs:594-609`). The index action issues the request token in a second, script-readable
  cookie `XSRF-TOKEN` (`HomeController.cs:95-107`); the frontend copies it to the header on same-origin requests
  (`src/common/ts/http-client/src/xsrfToken.ts`). Validation runs only when all of these hold
  (`Api/Infrastructure/Filters/ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter.cs:62-89`): the controller
  has `[AutoValidateAntiforgeryTokenIfAuthCookie]`, the method is not GET/HEAD/OPTIONS/TRACE, the request carries the
  `AltinnStudioRuntime` cookie, and `AppSettings:DisableCsrfCheck` is false. Bearer-token clients are therefore
  exempt. Controllers with the filter: Actions, Data, DataTags, FormBootstrap, Instances, LookupOrganization,
  LookupPerson, Payment, Process, Redirect, Signing, StatelessData, UserDefinedMetadata. Mutating endpoints
  **without** it: PUT `invalidatecookie`, PUT `/api/v1/parties/{partyId}`, POST `validateInstantiation`.
- **Workflow callbacks** use their own bearer scheme with an app-minted token bound to the instance guid and command
  key.

### 3.3 Authorization

Four mechanisms coexist:

1. `[Authorize]` – any authenticated principal.
2. `[Authorize(Policy = InstanceRead|InstanceWrite|InstanceDelete|InstanceComplete)]` – a PDP decision for the action
   `read`/`write`/`delete`/`complete` on the instance in the route (handler in `Altinn.Common.PEP`).
3. Explicit PDP calls in the action: instance GET and instantiation (`InstancesController.cs:1875-1913`), stateless
   data, `actions` (through `IAuthorizationService.AuthorizeAction` with the current task), `process/next` (inside
   the process engine).
4. Nothing: payment, signing, lookup, non-instance options/datalists, texts, resources, application settings and
   languages have no authorization attribute, and no fallback policy is configured. The instance-bound ones are only
   protected because the Storage call made with the caller's token fails.

On top of that, `ScopeAuthorizationMiddleware` (`Api/Infrastructure/Middleware/ScopeAuthorizationMiddleware.cs`)
enforces custom API scopes when `applicationmetadata.json` defines `apiScopes`. At startup it walks every endpoint;
endpoints that are instance-related (route has `instanceGuid`/`instanceOwnerPartyId`, or belong to
`InstancesController`, plus the stateless data GET/POST) get a read or write scope requirement by HTTP method.
Users need the configured scope or `altinn:portal/enduser`; service owners need the configured scope. Failure is a
403 ProblemDetails with a translated `detail`. A Go runtime needs an equivalent per-route table.

Data-element level access (`IDataElementAccessChecker`: `actionRequiredToRead/Write`, `disallowUserCreate/Delete`,
allowed contributors) is applied inside the data endpoints and filters `instance.data` in responses.

### 3.4 Error shapes

There is no single error contract. A client sees, depending on the endpoint and branch:

- **RFC 7807 ProblemDetails** as JSON. Most new code builds it explicitly and returns it with
  `StatusCode(status, problem)`, which yields `application/json` (or `application/problem+json` only where
  `ProcessStatusProblemResult` is used: the 409 "instance mutation blocked" response,
  `Api/Controllers/ProcessStatusProblemResult.cs`). Extensions in use: `validationIssues`, `processNextState`,
  `workflowFailure`, `processStateChanged`, `processState` (process), `expectedVersion`/`actualVersion` (412),
  `uploadValidationIssues` (`DataPostErrorResponse`), `previousModel`/`dataElementId`/`patchOperationIndex`
  (`DataPatchError`), `issue` (prefill validation), and the dozen fields of `WorkflowInitializationProblemDetails`
  (`Api/Models/WorkflowInitializationProblemDetails.cs`).
- **Plain strings**: `InstancesController`, `StatelessDataController`, `PartiesController`, `ExternalApiController`,
  `PdfController` and others return `BadRequest("…")`, `NotFound("…")`, `StatusCode(403, "…")`, `Conflict("…")`.
- **Domain objects on error status**: 403 `InstantiationValidationResult`; 403 with a list of failed XACML
  obligations (this is where the frontend finds `RequiredAuthenticationLevel`); 404/409/500 `UserActionResponse`;
  400 bare `ValidationIssueWithSource[]` on the obsolete data POST.
- **Empty bodies** from `Forbid()`, `NotFound()`, `Conflict()`, `Unauthorized()`.
- **HTML**: 403 on instance copy when the request prefers `text/html` (`InstancesController.cs:2275-2364`).
- **Framework-generated**: on `[ApiController]` controllers, model binding failures and bare status results are
  turned into ProblemDetails by ASP.NET, including a `traceId` extension and a `type` URL. 5 controllers lack
  `[ApiController]` (Home, Texts, ApplicationLanguage, Authentication, Authorization) and behave differently.
- Global conflict mapping: `InstanceStateConflictException` anywhere becomes 409 or 412 ProblemDetails
  (`Api/Controllers/InstanceStateConflictResult.cs`).

Upstream platform errors are generally mapped by status: `PlatformHttpException` 403 → `Forbid()`, 404 → 404,
409 → 409, anything else → the same status code with the message.

### 3.5 JSON

- Output and input use System.Text.Json with `PropertyNamingPolicy = CamelCase`
  (`ServiceCollectionExtensions.cs:66-79`). Nulls are **written** (no ignore condition), except on types with their
  own attributes and in the index page blob (`WhenWritingNull`). Dictionary keys are not renamed. Input property
  matching is case-insensitive (ASP.NET web defaults).
- A custom output formatter is used for all library controllers; it switches the encoder to
  `UnsafeRelaxedJsonEscaping`, so non-ASCII characters (æøå) and `<`/`>` are not `\u`-escaped
  (`Api/Controllers/Conventions/AltinnApiJsonFormatter.cs:29-43`).
- Enums are numbers unless the type opts in to strings. Example: validation `severity` is forced to a number
  (`Core/Models/Validation/ValidationIssue.cs:24`), while other enums carry string converters. Each one has to be
  checked against the OpenAPI snapshot.
- The Storage models (`Instance`, `DataElement`, `ProcessState`, …) come from the
  `Altinn.Platform.Storage.Interface` package and are annotated for Newtonsoft. Towards Storage they are serialized
  with Newtonsoft, towards API clients with System.Text.Json. The multipart instance template is also parsed with
  Newtonsoft (`InstancesController.cs:2140-2165`). Property names agree, but date formats, null handling and unknown
  members can differ between the two paths.
- `ApplicationSettingsController` uses its own options (`DictionaryKeyPolicy = CamelCase`), and several endpoints
  return a pre-serialized JSON **string** through `Ok(string)` (layouts, layout settings, JSON schema, footer,
  validation config).
- Form data models are app-specific C# classes generated from the schema; their JSON names come from
  `[JsonPropertyName]`, and the row id property `altinnRowId` is added when `includeRowId=true`.
- JSON Patch has its own converter and supports only `add`, `remove`, `replace`, `test`
  (`Api/Models/JsonPatchOperation.cs`).

### 3.6 XML

- `AddXmlSerializerFormatters()` is registered globally (`ServiceCollectionExtensions.cs:68`). Any action returning
  an object without `[Produces]` can therefore be negotiated to XML with `Accept: application/xml`; in practice this
  matters for form data GET and the stateless data endpoints.
- Form data **requests** (POST/PUT data, stateless POST, multipart prefill parts) are read by
  `ModelSerializationService.DeserializeSingleFromStream` (`Core/Helpers/Serialization/ModelSerializationService.cs:170-214`):
  no content type or `application/xml` means XML, `application/json` means JSON, anything else is 415.
- Form data is **stored** in Storage as XML unless the data type's `allowedContentTypes` lists `application/json`
  and not XML first (`ModelSerializationService.cs:361-380`); the app template declares
  `"allowedContentTypes": ["application/xml"]` (`src/App/template/v9/src/App/config/applicationmetadata.json:19`).
- Inherently XML: `/api/v1/meta/authorizationpolicy`, `/api/v1/meta/process`, `/api/xsdschema/{id}`.
- The frontend only uses XML in the devtools download/upload button.

### 3.7 Model binding and request handling quirks

- `[DisableFormValueModelBinding]` on instantiation, data and stateless endpoints: the body is read as a raw stream,
  multipart is parsed by hand (`Api/Helpers/RequestHandling/MultipartRequestReader.cs`).
- `[FromQuery] Dictionary<string,string> queryParams` on options, datalists and external API binds **all** query
  parameters, including `language`.
- `process/next` accepts `language` and the alias `lang` (`ProcessController.cs:330-333`). The default language
  differs: `"nb"` for bootstrap-form and instance options, the user's profile language for PDF preview, `null`
  elsewhere.
- Attachment uploads require `Content-Disposition` with a file name and a `Content-Type` allowed by the data type
  (`Api/Helpers/RequestHandling/DataRestrictionValidation.cs`); file names may be quoted or `filename*` encoded.
- `Request.ContentType == null` on a form data POST means "create an empty model".
- Request size: `[RequestSizeLimit(2000 * 1024 * 1024)]` on the body-reading actions; attachments are additionally
  limited by the data type's `maxSize` (413 problem). Other endpoints use Kestrel's default limit. Kestrel
  `AllowSynchronousIO` is enabled (`ServiceCollectionExtensions.cs:122-125`).
- Route constraints `:int` and `:guid` make malformed ids a 404, not a 400.
- `SelfLinkHelper` rewrites `selfLinks.apps` on instances and data elements to
  `https://{request host}/{org}/{app}/instances/…` (always https; `Core/Helpers/SelfLinkHelper.cs:19`). The frontend
  uses these links for downloads.
- A successful instance or form data GET by anyone but the service owner triggers a "mark as read" call to Storage.

### 3.8 Language

`language` is a query parameter on almost every endpoint that produces text. The index page picks text resources in
this order: `lang` query, cookie `lang_<userPartyId>` (a JSON-encoded string written by the frontend), the user's
profile language, `nb`, then any available language (`Core/Features/Bootstrap/BootstrapGlobalService.cs:150-207`).
No `Accept-Language` handling exists.

### 3.9 Caching

Every response gets `Cache-Control: no-store,no-cache` from the security headers middleware. `[ResponseCache]`
attributes add their own value on application metadata (public, 60 s), bootstrap-form and signing (no-store). Because
the middleware appends before MVC sets its header, the exact resulting header on those endpoints should be captured
from a running app rather than assumed. Static frontend assets are served by the static file middleware with
`ETag`/`Last-Modified`.

### 3.10 Telemetry

Application Insights by default, OpenTelemetry when `AppSettings:UseOpenTelemetry` is true
(`ServiceCollectionExtensions.cs:102-112`). With OpenTelemetry, incoming `traceparent` is **ignored** so every request
starts a root trace, except when the header `X-Altinn-IsPdf` is present (`:353-442`); the frontend sends that header
plus `traceparent`/`tracestate` in PDF mode. `/health` is excluded from traces. Graceful shutdown: 5 s drain delay,
20 s timeout.

## 4. Index HTML and frontend bootstrapping

`HomeController.Index` (`Api/Controllers/HomeController.cs:80-160`):

1. Always issues the antiforgery cookie pair.
2. Decides whether to show the app: authenticated, or a stateless app whose entry data type has
   `allowAnonymousOnStateless`. Otherwise 302 to platform authentication.
3. For users outside `/party-selection` and `/instance/…`, may 302 to `/party-selection/403` (selected party invalid
   or no party may instantiate) or `/party-selection/explained` (several parties and `promptForParty` or the profile
   says to ask) (`:249-325`).
4. If the app has `views/Home/Index.cshtml` (`Core/Internal/App/AppFilesLoader.cs:30`), renders that Razor view with
   `ViewBag.org`/`ViewBag.app` – the pre-v9 mechanism, where the page loaded the frontend from the Altinn CDN
   (`src/App/template/v8/src/App/views/Home/Index.cshtml`). This requires a Razor engine.
5. Otherwise generates the page in code (`Core/Internal/App/IndexPageGenerator.cs:30-88`):
   - `<link>` to `{base}/altinn-app-frontend.css` and `<script>` to `{base}/altinn-app-frontend.js`, where `{base}`
     is `/{org}/{app}/altinn-app-frontend` by default. The bundle is packed into the `Altinn.App.Api` NuGet package
     and exposed as static web assets (`Api/Altinn.App.Api.csproj:63-72`, `Api/packaging/Altinn.App.Api.targets`).
   - `?frontendVersion=<v>` switches `{base}` to `https://altinn.studio/designer/app-dist/<v>`, only in Development
     and Staging (`Core/Internal/App/FrontendVersionOverride.cs`); `AppSettings:AppFrontendAssetBaseUrl` does the
     same in Development.
   - Extra tags from `config/assets.json` (external stylesheets and scripts) and one tag per file in
     `wwwroot/custom-css/` and `wwwroot/custom-js/`.
   - An inline script that sets `window.org`, `window.app`, `window.featureToggles` (from the `FeatureManagement`
     configuration section) and `window.altinnAppGlobalData`.

`altinnAppGlobalData` (`Core/Features/Bootstrap/Models/BootstrapGlobalResponse.cs`, built by
`BootstrapGlobalService.cs:42-90`; frontend type in `FE/src/global.ts:18-31`): `applicationMetadata`, `footer`, `ui`
(UI folders and their settings), `frontendSettings`, `platformFrontendSettings`, `availableLanguages`, `textResources`,
`userProfile`, `selectedParty`, `returnUrl` (validated), `orgName`, `orgLogoUrl` (from the Altinn CDN org list). Building
it calls Profile, Register/Authorization and the CDN on every page load.

Consequences for a Go runtime: the frontend bundle version is tied to the backend package version, so a Go runtime
must ship or pin a matching frontend build and keep `altinnAppGlobalData`, `bootstrap-form` and `/enriched` in step
with it. The JSON is embedded in a `<script>` element; how `</script>` inside text resources is escaped depends on the
serializer's encoder and must be handled deliberately.

## 5. Machine-readable contract

| Artefact | Location | Content | Limits |
|---|---|---|---|
| Full Swagger snapshot | `src/App/backend/test/Altinn.App.Api.Tests/OpenApi/OpenApiSpecChangeDetection.SaveJsonSwagger.verified.json` | OpenAPI 3.0.4, 67 paths, 77 operations, 145 schemas, templated on `{org}/{app}` | Generated by Swashbuckle from the controllers of a test app. No servers, no security schemes. Omits 7 routed combinations (section 1.11), `/health` and static files. Form data and "stringly" endpoints are untyped. Error responses are only as good as the `[ProducesResponseType]` attributes, which miss many of the plain-string and empty-body cases. Includes the HTML routes |
| Per-app OpenAPI snapshot | same folder, `…SaveCustomOpenApiSpec.verified.json` | OpenAPI 3.0.4 built by `CustomOpenApiController`: 32 paths / 39 operations / 67 schemas for the test app, one path per data type, bearer security scheme `AltinnToken`, servers for local/TT02/production | Aimed at system integrators; covers only instances, data, process next, validate, options, PDF preview and metadata. Also documents two platform endpoints that are not the app's |
| Snapshot test | `src/App/backend/test/Altinn.App.Api.Tests/OpenApi/OpenApiSpecChangeDetection.cs` | Fails CI when either document changes | – |
| HTTP exchange snapshots | `src/App/backend/test/Altinn.App.Integration.Tests/*/_snapshots/` (243 files), `src/App/backend/test/Altinn.App.Api.Tests/Controllers/*.verified.txt` (16) | Full requests and responses (status, headers, bodies) for instantiation variants, patch, process next, uploads, authentication types and custom scopes, run against a real app through localtest | Scenario coverage, not endpoint coverage; scrubbed values |
| Frontend types | `FE/src/types/shared.ts`, `FE/src/core/api-client/*.ts` (some with Zod/Ajv schemas) | What the frontend actually reads | Handwritten, not generated from OpenAPI |

Assessment: the Swagger snapshot is good enough to generate Go route stubs and DTO structs and to diff a Go
implementation's own OpenAPI output against, but it does not pin behaviour. A realistic conformance strategy is to
run the existing integration scenarios (and the frontend's Cypress suite) against the Go runtime and compare with
the .NET snapshots. The integration test harness starts apps through `studioctl`, so reusing it for a Go app depends
on `studioctl` being able to run one.

## 6. Assessment

### 6.1 Pass-through versus real logic

- **Thin (roughly 35 of 84):** instance GET/delete/complete/substatus/active, process history, tags GET/POST/DELETE,
  user-defined metadata, file scan result, texts, languages, application metadata, policy, process file, schemas,
  layouts, layout settings, footer, validation config, application settings, keepAlive, invalidate cookie, parties,
  profile, current party, lookups, redirect validation, health, static files. Even these carry small rules (SSN
  masking, read-status update, self-link rewriting, data element filtering, cookie handling).
- **Heavy (the rest):** every endpoint that touches form data or the process goes through the same core machinery –
  load instance with version metadata, open a data unit of work, deserialize the typed model, run `IDataProcessor`/
  `IDataWriteProcessor`, compute changes, save to Storage with optimistic concurrency, run validators, enrich the
  process state. The HTTP layer is perhaps 10 % of the work; the other research topics cover the rest.

### 6.2 Proposed minimal subset for a first working Go app

Target: one stateful app with a data task and a confirmation or end event, attachments, JSON only, cookie login
through localtest, unmodified frontend.

| # | Endpoint | Why |
|---|---|---|
| 1 | GET index routes (7 templates) incl. XSRF cookies, auth redirect, `altinnAppGlobalData` | Nothing loads without it |
| 2 | Static files `/altinn-app-frontend/*` | The frontend bundle |
| 3 | GET `/api/v1/parties`, PUT `/api/v1/parties/{partyId}` | Party selection |
| 4 | GET `/instances/{partyId}/active` | Instance selection / entry |
| 5 | POST `/instances` (no body), POST `/instances/create` | Instantiation |
| 6 | GET `/instances/{i}/enriched` | Instance and process state, polled |
| 7 | GET `/instances/{i}/bootstrap-form/{uiFolder}` | Layouts, schema, data, options, validation |
| 8 | GET `/instances/{i}/data/{dataGuid}` | Form data reload and attachment download |
| 9 | PATCH `/instances/{i}/data` | Saving |
| 10 | GET `/instances/{i}/validate` | Validation before submit |
| 11 | PUT `/instances/{i}/process/next`, POST `/process/resume` | Submit |
| 12 | GET `/api/options/{id}`, GET `/instances/{i}/options/{id}` | Dynamic code lists |
| 13 | POST `/data/{dataType}`, DELETE `/data/{dataGuid}`, PUT `/data/{dataGuid}/tags` | Attachments |
| 14 | GET `/api/v1/texts/{language}` | Language switch |
| 15 | GET `keepAlive`, PUT `invalidatecookie` | Session |
| 16 | GET `/api/v1/applicationmetadata`, `/api/v1/meta/authorizationpolicy`, `/api/v1/meta/process`, `/health` | Expected by the platform and deployment around the app |

That is about 24 method+route combinations plus the index routes. Next tier, each gated by a feature: `actions`
(custom buttons), subforms (`POST /data/type/{dataType}`), datalists, external API, PDF preview, stateless
(`/v1/data*`, `/api/bootstrap-form`), lookup, signing, payment, then the system-integration endpoints.

### 6.3 Risks and quirks that are hard to reproduce

1. **Antiforgery tokens.** The frontend only echoes a cookie, so a Go runtime can use its own double-submit scheme –
   but only if no client depends on ASP.NET's token format and the two cookie names are kept.
2. **Error bodies.** The frontend depends on specific shapes: `RequiredAuthenticationLevel` in a 403 obligation list,
   `uploadValidationIssues`, `validationIssues`/`processNextState`/`workflowFailure` in process problems,
   `error.message` in action responses, the literal `"Party successfully updated"`. Each must be matched by hand; the
   OpenAPI document does not describe them fully.
3. **Asynchronous process engine.** `process/next` may return 202 and the frontend then polls `/enriched` for
   `process.workflow.status`. The app must also expose the callback endpoint the workflow engine calls, with its own
   token scheme and state blob, and return 409/412 on stale state.
4. **Aggregated payloads.** `altinnAppGlobalData`, `bootstrap-form` and `/enriched` are large composite objects whose
   shape is defined by .NET classes and the handwritten frontend types, and they change with the frontend.
5. **Serialization of Storage models** through two different serializers; date/time formats and null handling need
   byte-level comparison against snapshots.
6. **Authorization patchwork.** Reproducing which endpoints are open, which use a policy, which call the PDP inside,
   plus the scope table and data-element access rules. Copying the gaps (payment/signing without `[Authorize]`)
   faithfully is safer for compatibility; closing them is safer for security – a decision is needed.
7. **Content negotiation and `[ApiController]` conventions** (automatic 400 ProblemDetails with `traceId`, 406/415
   behaviour, XML formatters) are framework behaviour with no specification in this repository.
8. **Custom `Index.cshtml`.** Apps that still ship a Razor index view cannot be supported without a Razor engine;
   the generated page (plus `assets.json`, `custom-css`, `custom-js`) is the portable path.
9. **Typed form data.** Every data endpoint (and `/v1/data`) round-trips an app-specific model class; in Go this
   needs generated structs or a schema-driven document model, and decides how JSON Patch, row ids and XML are done.
10. **Frontend/back-end version lock.** The bundle is served from the backend package; a Go runtime needs a release
    process that pins a frontend build per runtime version.

## 7. Candidates to leave out

Following the scope decision that a Go runtime need not copy every .NET feature and may be JSON-only. "Affected" says
who would notice if a Go runtime omitted the item.

### 7.1 XML

| Item | Today | Frontend use | Affected if omitted |
|---|---|---|---|
| XML response negotiation (`Accept: application/xml`) on form data GET, stateless data, and any other untyped object result | Global XML formatters | Devtools "download XML" button only | System integrations that read form data as XML from the app API (the v8 default documentation path); the devtools button |
| XML request bodies on POST/PUT form data, stateless POST, multipart instantiation prefill parts | XML is the default when the content type is missing or `application/xml` | Devtools "upload XML" button only | Service owners that instantiate with XML prefill or submit XML through the API; note that a missing content type currently means XML, so JSON-only changes that default |
| XML as the storage format of form data | Default; chosen from `allowedContentTypes` | None directly (the frontend never sees stored bytes) | Everything downstream of Storage that reads the data element: service owners downloading from the **Storage** API, eFormidling/Fiks shipments, existing archives. Existing apps' data types declare `application/xml`; a JSON-only runtime needs data types that declare `application/json` and cannot serve instances created by the .NET runtime without conversion |
| GET `/api/xsdschema/{id}` | Serves the model XSD | no | Integrators who fetch the XSD from the app; pointless without XML |
| GET `/api/v1/meta/authorizationpolicy`, `/api/v1/meta/process` | Serve the XACML and BPMN files as `text/xml` | no | These are XML documents by nature and are metadata, not data. Keep unless the platform consumers are confirmed gone |

### 7.2 Obsolete or superseded endpoints

| Item | Status in code | Frontend use | Affected if omitted |
|---|---|---|---|
| POST `/data?dataType=` | `[Obsolete]` | no | Old API clients that have not moved to `/data/type/{dataType}` |
| PATCH `/data/{dataGuid}` (single element) | `[Obsolete]` | no | Pre-multi-patch frontends (v3/early v4) and API clients |
| POST `/api/v1/parties/validateInstantiation` | `[Obsolete]` | no | Older frontends |
| GET `/api/layoutsets` | Always returns 400 | no | Nobody |
| `AuthorizationController.ValidateSelectedParty` | Unroutable | no | Nobody |
| PUT `/data/{dataGuid}` for form data (whole-model replace, returns `CalculationResult` with `changedFields`) | Live; the pre-PATCH save flow | Devtools only | System integrations that update form data with PUT – likely the most common write path for API clients, so "legacy for the frontend" but not for integrators |
| PUT `/data/{dataGuid}` for binary data | Live; source has a TODO questioning it (`DataController.cs`, `PutBinaryData`) | no | API clients replacing an attachment in place |
| `/data/{dataGuid}/type/{dataType}` aliases (GET/PUT) and POST `/data/type/{dataType}` vs `/data/{dataType}` | Two spellings of the same actions | Frontend uses **both** POST spellings | Keep both POST routes. The GET/PUT `/type/` aliases only matter to clients generated from `customOpenapi.json` |
| GET `/api/layouts`, `/api/layoutsettings`, `/api/jsonschema`, `/api/validationconfig`, `/api/v1/footer`, `/api/v1/applicationlanguages`, `/api/v1/applicationsettings`, `/api/v1/profile/user`, `/api/authorization/parties/current`, `/api/v1/redirect` | Live | no (`/api/layouts` devtools only) | Older frontend versions, Studio preview or other tooling that still reads them; any app with custom frontend code |
| GET `/process` | Live | no | API clients polling process state without the instance |
| Tags: GET, POST one, DELETE one | Live | no (frontend uses PUT) | API clients tagging attachments |
| GET `/filescanresult` | Live | no | API clients waiting for malware scan results |
| GET `/legacy/instances/{i}/copy` | Live, intentionally kept | no | The "copy" button in the Altinn inbox for apps with `copyInstanceSettings` enabled |
| GET `/set-query-params` | Live | no | Stateless apps linked with prefill query parameters |
| Custom `views/Home/Index.cshtml` | Supported fallback | – | Apps upgraded from v8 that kept a customized index page |
| `/v1/customOpenapi.json`, Swagger UI | Live | no | Integrators reading API docs from the app; a Go runtime could serve a static or generated document instead |
| `frontendVersion` override, old-localtest token parser | Development/test aids | – | Developers testing frontend builds; apps run against old localtest |

### 7.3 Feature-gated groups that can come later (not legacy)

Stateless (`/v1/data*`, `/api/bootstrap-form`), payment (incl. Nets webhook), signing, lookup, datalists, external
API, PDF preview, user-defined metadata, notification webhook, custom API scopes. Each is only needed by apps that
use the feature.

## Not verified

- **External packages.** `JwtCookieAuthentication` (cookie/bearer extraction, challenge and forbid behaviour) and
  `Altinn.Common.PEP` (`AppAccessHandler`, `DecisionHelper`) are NuGet dependencies whose source is not in this
  repository. Statements about them (bearer header accepted, what 401/403 responses look like, how route values feed
  the PDP request) are inferred from how they are configured and used.
- **ASP.NET Core framework behaviour** was not tested by running an app: the automatic ProblemDetails for
  `[ApiController]` (including `traceId`), 406/415 handling, case-insensitive input binding, the exact
  `Cache-Control` header where `[ResponseCache]` and the security middleware both write it, content type of
  `StatusCode(n, ProblemDetails)` (`application/json` vs `application/problem+json`), static-file caching headers,
  the default Kestrel body size limit, and that `ValidateSelectedParty` is unroutable (supported by its absence
  from the Swagger snapshot).
- **XML negotiation scope.** That `Accept: application/xml` works on form data GET is inferred from the global XML
  formatter and from the devtools button doing exactly that; which other endpoints produce usable XML was not
  tested.
- **Who calls the metadata endpoints** (`applicationmetadata`, `authorizationpolicy`, `process`) from the platform,
  Studio or deployment tooling was not traced; only that the frontend does not.
- **The frontend cross-reference** was produced by a delegated search over `src/App/frontend/src` and
  `src/common/ts`; I spot-checked `instance.api.ts`, `appUrlHelper.ts`, `queries.ts`, `xsrfToken.ts` and the XML
  devtools button, not every row. "Not called" means no reference was found in production code, not that no
  dynamic URL can reach it (links from `selfLinks.apps` do reach data GET). The subagent also reported that the
  frontend treats 410 on instantiation as "instantiation closed"; I found no 410 in the app controllers and did not
  trace where it would come from.
- **Field lists in section 0** come from the frontend's TypeScript types (spot-checked for `IData`, `IParty`,
  `ISimpleInstance`, `BackendValidationIssue`, `ITask`); a type listing a field does not prove the frontend needs
  it, and fields read through untyped access are not covered. The exact minimum should be established by running
  the frontend's Cypress suite against a Go runtime.
- **Workflow engine and PDF generator** were checked only at their contact points with the app (endpoint template,
  bearer header, payload type, PDF page URL and cookies), not end to end. Whether other platform components call
  the app was checked only by searching this repository for the callback routes.
- **Counts.** 84 = 77 Swagger operations + 7 routed combinations I identified as missing from it; "about 35 thin
  endpoints" and "about 24 for a minimal app" are my classification, not measured.
- **System-integration usage** (section 2.2 and the "affected" columns in section 7) is inferred from the per-app
  OpenAPI document and from which caller types the code handles; no usage statistics were available.
- **Enum serialization** was checked for validation severity only; other enums need checking against the snapshot.
- **`</script>` escaping** in the embedded `altinnAppGlobalData` JSON was not tested.
- The pre-v9 behaviour described for `Index.cshtml` is based on the v8 template file only.
- Workflow-engine callback semantics, signing, payment and PDF internals were read only at the controller level.
