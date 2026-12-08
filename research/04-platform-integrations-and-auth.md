# 04 – Platform integrations, authentication and authorization

Research for a Go runtime replacing `Altinn.App.Api` / `Altinn.App.Core`. Sources read: the `altinn-studio` monorepo at
commit `c2519eb667` (paths below are relative to that repo root unless another repo is named), `altinn-storage`
(`614192ce`), `altinn-auth` (`189fab6d7`), and `.reference/altinn-accesstoken` (`2dcfaeb`).

Path shorthand: **Core** = `src/App/backend/src/Altinn.App.Core`, **Api** = `src/App/backend/src/Altinn.App.Api`,
**Fiks** = `src/App/backend/src/Altinn.App.Clients.Fiks`.

## Summary of conclusions

- Scope: the Go runtime only has to use the same backend services and the same frontend. Section 0 gives the
  contracts for that minimum set; the rest of the report is reference material and a list of what can be left out.
- The workflow engine is part of the minimum set in this branch, and it drags two things with it: a callback endpoint
  authenticated by an app-minted HS256 token, and service owner tokens (Maskinporten + Altinn exchange) for all
  Storage calls made inside callbacks.
- The app talks to about 20 outbound services, but a plain form app needs only six: Storage, Authorization PDP
  (`POST decision`), Access Management (`enduser/authorizedparties`), Register, Profile and the Authentication OIDC
  metadata. In this branch the process engine also depends on the new Workflow Engine, and PDF on the PDF generator.
- All the outbound HTTP client code is small: about 3 900 lines in `Core/Infrastructure/Clients`, plus about 2 000
  for Maskinporten and 1 900 for the `Authenticated` model. The clients are hand-written, thin, and have **no retry or
  resilience policy at all** (no Polly or resilience handler anywhere in Core, Api or Fiks).
- There are two deployment setups in the chart `charts/app`. The existing one (runtime version 0, every v8 app) gives
  the pod a subscription key and the `accesstoken` certificate. **Runtime version 9** gives the pod neither: platform
  URLs point to a Go **platform proxy** (`src/Runtime/platform-proxy`) that adds `Ocp-Apim-Subscription-Key` and
  `PlatformAccessToken` based on the pod's Linkerd identity. A Go runtime that targets only the version 9 contract
  can skip platform-access-token signing, PFX loading and the subscription key entirely.
- The version 9 contract is machine-readable (`src/common/app-contract/runtime-versions/9.json`) and already has a Go
  model (`src/common/go/domain/app`). It lists the exact environment variables, mounted files and configuration keys.
  The .NET library at this commit still reads the older `RUNTIME_APP_SECRETS_DIR` variables and does not reference
  `ALTINN_RUNTIME_DIRECTORY`; the contract is ahead of the library.
- Inbound authentication is JWT validation against one OIDC metadata document (Altinn Authentication), token taken
  from `Authorization: Bearer` or a cookie. Issuer and audience are not validated. This is simple to port.
- Authorization is entirely delegated to the platform PDP. The app builds XACML JSON requests (about 1 050 lines of
  .NET to port: `DecisionHelper` 807 + `MultiDecisionHelper` 244) and enforces the minimum-authentication-level
  obligation itself. The app never parses `policy.xml`.
- Storage publishes an OpenAPI 3.0.4 document that is checked in as a test snapshot (48 paths, 68 schemas). The shared
  models are 49 files / 3 029 lines. Generating Go types from the snapshot is feasible; the client itself is better
  hand-written because of streaming, multipart and custom headers.
- Storage does not inspect form data. It stores the bytes and the request's `Content-Type` as given, so a JSON-only Go
  runtime works against Storage without changes there (details in section 6.3).
- Reusable Go code exists: platform access token issuer, Maskinporten JWT grant and JWK handling, OpenTelemetry
  setup, the app contract model, and the PDF request types.

## 0. The minimum set: contracts for the Go clients

Scope decided by the decision maker: the Go runtime does not need feature parity. It must use the same backend
services and serve the same frontend. This section is the core of the report. It gives the contract for the seven
things that scope requires. Everything else is one table row in sections 1 and 7.3.

| # | Integration | Go work | Reuse |
|---|---|---|---|
| 1 | Inbound token validation | JWKS fetch + JWT check, three token sources | `go-jose/v4` is already a dependency in the monorepo |
| 2 | Storage | hand-written client, generated models | OpenAPI snapshot in `altinn-storage` |
| 3 | PDP | request builders + obligation check | none |
| 4 | Access Management party list, Register, Profile | three small clients | none |
| 5 | Authentication refresh | one call | none |
| 6 | Platform access token + subscription key | none under runtime version 9; a round-tripper otherwise | `src/Runtime/platform-proxy/internal/accesstoken` |
| 7 | Workflow engine | client, callback endpoint, callback token | wire models have contract tests on the .NET side |

### 0.1 Inbound token validation

1. Take the token from `Authorization: Bearer <jwt>`; if absent, cookie `.ALTINNTOKEN`; if absent, cookie
   `AltinnStudioRuntime` (configuration key `AppSettings:RuntimeCookieName`).
2. Fetch `{AppSettings:OpenIdWellKnownEndpoint}.well-known/openid-configuration` (the endpoint value ends with
   `/openid/`), then its `jwks_uri`. Cache; refetch when a `kid` is unknown.
3. Verify the signature. Require `exp`. Allow 10 s skew on `nbf` and `exp`. Do not check `iss` or `aud` (the .NET
   handler does not).
4. Classify the caller from claims, in this order: `authorization_details` of type `urn:altinn:systemuser` → system
   user; `urn:altinn:org` → service owner; `urn:altinn:orgNumber` → organisation; `urn:altinn:userid` → user;
   otherwise unknown. For the frontend flow only the user case is needed: `urn:altinn:userid`, `urn:altinn:partyid`,
   `urn:altinn:authlevel`, `urn:altinn:authenticatemethod`, optional `urn:altinn:username`, `scope`.
5. Selected party: cookie `AltinnPartyId` (`GeneralSettings:AltinnPartyCookieName`).
6. For cookie-authenticated unsafe requests, enforce CSRF: the frontend sends the value of cookie `XSRF-TOKEN` in
   header `X-XSRF-TOKEN`. The .NET pairing with cookie `AS-XSRF-TOKEN` is ASP.NET antiforgery; a Go runtime needs
   its own equivalent scheme with the same cookie and header names towards the frontend.

Details and sources are in section 2.

### 0.2 Storage

Base: `PlatformSettings:ApiStorageEndpoint` (ends with `/storage/api/v1/`). Every request: `Authorization: Bearer`
with the user's token (or a service owner token in background work), `Accept: application/json`. Responses are JSON
in the Storage interface models (section 6). Verified against the OpenAPI snapshot
`altinn-storage: test/UnitTest/OpenApi/OpenApiTests.VerifyFullSwagger.verified.json`.

| Operation | Request | Response |
|---|---|---|
| Create instance | `POST instances?appId={org}/{app}`, body `Instance` template (JSON) | `Instance` |
| Get instance | `GET instances/{partyId}/{guid}` | `Instance` (includes `data[]` and `process`) |
| Query instances | `GET instances?{query}`; follow `next` until empty | `QueryResponse<Instance>` |
| Delete instance | `DELETE instances/{partyId}/{guid}?hard={bool}` | `Instance` |
| Update process + events | `PUT instances/{id}/process/instanceandevents`, body `ProcessStateUpdate` (`state`, `events[]`); optional `?deleteGeneratedElements=false` | `Instance` |
| Process history | `GET instances/{id}/process/history` | `ProcessHistoryList` |
| Presentation texts, data values | `PUT instances/{id}/presentationtexts`, `PUT …/datavalues` | `Instance` |
| Substatus, read status, complete | `PUT …/substatus`, `PUT …/readstatus?status=`, `POST …/complete` | `Instance` |
| Create data element | `POST instances/{id}/data?dataType={id}[&generatedFromTask={task}]`, body = raw bytes, `Content-Type` = the element's type, `Content-Disposition` with file name for attachments | `DataElement` |
| Read data | `GET instances/{id}/data/{dataId}` (stream) | bytes with the stored content type |
| Replace data | `PUT instances/{id}/data/{dataId}`, raw bytes + `Content-Type` | `DataElement` |
| Delete data | `DELETE instances/{id}/data/{dataId}?delay={bool}` | – |
| Update data element metadata | `PUT instances/{id}/dataelements/{dataId}`, body `DataElement` | `DataElement` |
| Lock / unlock data element | `PUT` / `DELETE instances/{id}/data/{dataId}/lock` | `DataElement` |
| Batched change | `POST instances/{id}/mutations`. Body is JSON `InstanceMutationRequest`, or `multipart/form-data` with part `mutation` (JSON) plus one named part per new blob | `InstanceMutationResponse` (`instance`, `createdDataElementIds`, `replayed`) |

Concurrency and idempotency headers on writes (`Core/Internal/Storage/StorageVersionMetadata.cs`; the same names are
in `altinn-storage: src/Storage/Helpers/StorageHeaders.cs`): `If-Instance-Version-Match`,
`If-Process-State-Version-Match`, `If-Match: "<blobVersionId>"`, `Idempotency-Key: <guid>`. Responses carry the
matching version metadata. A process-status conflict has its own error shape
(`Core/Internal/Storage/StorageProcessStatusConflictException.cs`).

The newer .NET code paths (workflow engine commands) use `mutations` with these preconditions. A Go runtime that uses
the engine should implement `mutations` first and the single-element calls second.

Form data content type: see section 6.3. Storage accepts and returns whatever content type the app sends.

### 0.3 Authorization (PDP)

`POST {PlatformSettings:ApiAuthorizationEndpoint}decision`, `Content-Type: application/json`, no bearer token, header
`x-forwarded-for` copied from the inbound request. Serialised with web defaults (PascalCase property names as the
XACML JSON profile defines them: `Request`, `AccessSubject`, `Action`, `Resource`, `Attribute`, `AttributeId`,
`Value`, `DataType`, `Issuer`, `IncludeInResult`, `MultiRequests`, `RequestReference`, `ReferenceId`; the exact
casing on the wire must be confirmed against a captured request, see Not verified).

Single decision request, in outline:

```json
{ "Request": {
  "AccessSubject": [ { "Attribute": [
      { "AttributeId": "urn:altinn:userid", "Value": "1337", "DataType": "string", "Issuer": "<claim issuer>" },
      { "AttributeId": "urn:altinn:authlevel", "Value": "2", "DataType": "string", "Issuer": "<claim issuer>" } ] } ],
  "Action": [ { "Attribute": [
      { "AttributeId": "urn:oasis:names:tc:xacml:1.0:action:action-id", "Value": "read",
        "DataType": "string", "Issuer": "Altinn" } ] } ],
  "Resource": [ { "Attribute": [
      { "AttributeId": "urn:altinn:partyid", "Value": "500000" },
      { "AttributeId": "urn:altinn:instance-id", "Value": "500000/<guid>" },
      { "AttributeId": "urn:altinn:org", "Value": "ttd" },
      { "AttributeId": "urn:altinn:app", "Value": "my-app" },
      { "AttributeId": "urn:altinn:task", "Value": "Task_1" } ] } ] } }
```

Rules (full detail and sources in section 3):

- Subject: exactly one identity attribute (person uuid, else user id, else party id, else system user uuid alone,
  else organisation number), plus every other claim whose type is a URN, plus `scope` as `urn:scope` and `sid`/`jti`
  as `urn:altinn:sessionid`.
- Multi decision: subject id `s1`, resource id `r1`, actions `a1..aN` with `IncludeInResult: true`, and
  `MultiRequests.RequestReference` = one `{ "ReferenceId": ["s1","aN","r1"] }` per action. After process end the
  resource has `urn:altinn:end-event` instead of `urn:altinn:task`.
- Response: `Response[]` of results with `Decision`, `Obligations[]`, `Category[]`. Authorized means `Permit` **and**
  the obligation `urn:altinn:minimum-authenticationlevel` (if present) is not above the token's
  `urn:altinn:authlevel`. For multi decisions, read the action id from each permitted result's `Category`.
- Frontend mapping: `currentTask.actions`, `currentTask.read`, `currentTask.write`, `currentTask.userActions`
  (section 3.4).

### 0.4 Party list, Register and Profile as the frontend needs them

| Need | Call | Auth | Response |
|---|---|---|---|
| Parties the user can act for (party selection, instantiation check) | `GET {ApiAccessManagementEndpoint}enduser/authorizedparties` with the seven `include…=true` query parameters listed in section 1.1 | user token | `{ "data": [AuthorizedParty…] }`; the app maps it to `Party` with child parties and `onlyHierarchyElementWithNoAccess` (`AuthorizedPartyMapper`, `PartyListHelper` in Core) |
| A party by id (instance owner, selected party) | `GET {ApiRegisterEndpoint}parties/{partyId}` | user token (+ PAT) | `Party` |
| A party by org number or SSN (instantiation by identifier) | `POST {ApiRegisterEndpoint}parties/lookup`, body `{ "orgNo": … }` or `{ "ssn": … }` | user token (+ PAT) | `Party` |
| The user's profile (name, language preference) | `GET {ApiProfileEndpoint}users/{userId}` | user token (+ PAT) | `UserProfile` (with `party` and `profileSettingPreference.language`); cached 540 s in .NET |

"+ PAT" means the `PlatformAccessToken` header, which the platform proxy adds under runtime version 9.

### 0.5 Authentication refresh

`GET {ApiAuthenticationEndpoint}refresh` with the user's token. The body is the new JWT. The app's own endpoint
(`Api/Controllers/AuthenticationController.cs`) writes it to the runtime cookie and returns an empty 200.

### 0.6 Platform access token and subscription key

| Deployment | What the Go runtime does |
|---|---|
| Runtime version 9 (platform proxy) | Nothing. Send requests to the proxy URLs from configuration. The proxy forwards only the ten platform APIs in its route table, replaces `PlatformAccessToken`, and adds or strips `Ocp-Apim-Subscription-Key` (`src/Runtime/platform-proxy/internal/proxy/route.go`) |
| Localtest | Nothing. The .NET generator returns no token against localtest, and the template's subscription key is a placeholder |
| Existing setup (chart runtime version 0), or direct calls to `platform.{env}.altinn.no` | Add `Ocp-Apim-Subscription-Key: {PlatformSettings:SubscriptionKey}` and a self-signed `PlatformAccessToken` |

Token format, if needed (section 2.3 has sources): JWT, header `{"alg":"RS256","kid":"<cert SHA-1 thumbprint, upper
hex>","typ":"JWT","x5t":"<same thumbprint, base64url>"}`, claims `iss` = service owner code, `aud` =
`platform.altinn.no`, `urn:altinn:app` = app name, `nbf` = now − 5 s, `exp` = now + 300 s, `iat`. Signed with the
private key in `/accesstoken/accesstokencredentials.pfx` (PKCS #12, no password). The platform proxy's
`accesstoken` package implements exactly this in Go.

### 0.7 Workflow engine

The engine is `src/Runtime/workflow-engine` (a .NET library and service); apps talk to its host
`src/Runtime/workflow-engine-app`. In this branch the .NET process engine uses it to start a process, move to the
next task, resume a failed transition and continue after a service task
(`Core/Internal/WorkflowEngine/README.md`). The design document is
`src/App/backend/docs/workflow-engine-integration.md` (not read in full, see Not verified).

**App → engine.** Base `PlatformSettings:ApiWorkflowEngineEndpoint`
(`http://workflow-engine-app.runtime-workflow-engine-app.svc.cluster.local/api/v1/` in clusters). `{ns}` is
`{org}/{app}`, URL-escaped as one segment. The app sends **no credentials**; the client sets no `Authorization`
header (`Core/Internal/WorkflowEngine/Http/WorkflowEngineClient.cs`). How the engine restricts callers was not
established.

| Operation | Request | Response |
|---|---|---|
| Enqueue | `POST {ns}/workflows`, headers `Idempotency-Key` (required) and `Collection-Key` (optional), body `WorkflowEnqueueRequest` | `{ "workflows": [ { "ref", "databaseId", "namespace" } ] }` |
| Get / list | `GET {ns}/workflows/{id}`; `GET {ns}/workflows?collectionKey=&label=k:v&status=&cursor=` (204 = none) | `WorkflowStatusResponse`, paginated list |
| Cancel / resume | `POST {ns}/workflows/{id}/cancel`; `POST {ns}/workflows/{id}/resume?cascade={bool}` | result records |
| Collection | `GET {ns}/collections/{key}` (404 = none); `GET {ns}/collections/{key}/events?until=Settled` with `Accept: text/event-stream` | detail; server-sent events until the collection settles |
| Mailboxes (external replies to service tasks) | `POST {ns}/mailboxes`; `DELETE {ns}/mailboxes/{id}`; `POST {ns}/mailboxes/{id}/deliveries` | 400 and 429 have defined meanings on mint |

`WorkflowEnqueueRequest` (JSON, camelCase; `Core/Internal/WorkflowEngine/Models/Engine`):

| Field | Content |
|---|---|
| `labels` | string map |
| `context` | `AppWorkflowContext`: `org`, `app`, `instanceOwnerPartyId`, `instanceGuid`, `callbackToken` |
| `workflows[]` | `ref`, `operationId`, `steps[]`, `startAt`, `state`, `dependsOn[]`, `links[]`, `dependsOnHeads`, `isHead`, `mailbox` |
| `steps[]` | `operationId`, `command`, `retryStrategy`, `labels` |
| `command` | `type` (`"app"` for a callback into the app), `maxExecutionTime`, `waitBudget`, `data` = `{ "commandKey", "payload" }` |
| `retryStrategy` | `backoffType`, `baseInterval`, `maxRetries`, `maxDelay`, `maxDuration`, `nonRetryableHttpStatusCodes` (default 400, 401, 403, 404, 405, 409, 422) |

**Engine → app (callback).** For each step with command type `app`, the engine calls

`POST http://{org}-{app}-deployment.default.svc.cluster.local/{org}/{app}/instances/{instanceOwnerPartyId}/{instanceGuid}/workflow-engine-callbacks/{commandKey}`

(the template is `AppCommandSettings:CommandEndpoint` in
`src/Runtime/workflow-engine-app/src/WorkflowEngine.App/appsettings.json`), with `Authorization: Bearer
<callbackToken>` taken from the workflow context, and workflow metadata headers. So a Go app must keep the Kubernetes
Service name `{org}-{app}-deployment` (the chart does this) and expose that route.

| | Content |
|---|---|
| Request body (`AppCallbackPayload`) | `commandKey`, `payload`, `workflowId`, `stepId`, `executionReferenceTime`, `state`, `retryCount`, `executionDeadline`, `deferCount`, `firstDeferredAt`, `waitDeadline`, `isFinalWaitCheck`, `mailbox` (`id`, `seq`, `delivery`, `disposedReason`) |
| Success response (`AppCallbackResponse`) | 200 with `{ "state": "<opaque string carried to the next step>", "defer": { "delay", "reason" } }`; `defer` asks the engine to call again later |
| Failure | Non-2xx. The engine retries according to the step's retry strategy unless the status is in the non-retryable list. A 404 is treated as "no route matched" unless the body carries the app's non-retryable marker (`AppCommand.cs` in the engine app) |

**Callback token** (`Core/Internal/WorkflowEngine/Authentication`): the app mints it when enqueuing and validates it
on every callback.

| Aspect | Value |
|---|---|
| Algorithm | HS256. Key = UTF-8 bytes of the `code` of an entry in `AppCodes:WorkflowEngineCallback` |
| Secret source | provisioned file `app-codes.json`: lists `NotificationCallback`, `PaymentsCallback`, `WorkflowEngineCallback`, each entry `{ id, code, issuedAt, expiresAt }` (`Core/Infrastructure/Clients/Secrets/AppCodesSettings.cs`). The runtime operator writes and rotates it |
| Claims | `jti` = instance guid; `secret_id` = id of the code used; `actor` = serialised `Actor` (`userId`, `orgId`, `authenticationLevel`, `nationalIdentityNumber`, `systemUserId`, `systemUserOwnerOrgNo`, `systemUserName`, `language`); `commands` = sorted list of command keys in the enqueued workflows; `iat`; `exp` = the code's `expiresAt` |
| Validation | Find the code by `secret_id`; reject if the code expired (5 min skew); verify HS256; `jti` must equal the route's instance guid; the route's `commandKey` must be in `commands` (`WorkflowCallbackTokenValidator.cs`, `Api/Infrastructure/Authentication/WorkflowEngineCallbackAuthenticationHandler.cs`) |
| Identity inside the callback | No user. The .NET library represents the caller as `Authenticated.App` and switches every "current user" outbound call to a **service owner token** (Maskinporten + Altinn exchange). In localtest that token comes from `GET /Home/GetTestOrgToken` |

Consequence: with the workflow engine in the minimum set, Maskinporten and the exchange (section 2.4) are in the
minimum set for real environments too, because Storage writes made inside callbacks need a token.

The engine has an OpenAPI test (`src/Runtime/workflow-engine/tests/WorkflowEngine.Integration.Tests/
OpenApiDocTests.cs`); I did not locate or read its output. The .NET app keeps hand-written copies of the wire models
and contract tests in `src/Runtime/workflow-engine-app/tests/WorkflowEngine.App.Tests/Contract`.

## 1. Inventory of outbound dependencies

"Min" = needed for a minimal form app (instantiate, fill in, submit, receipt PDF). Auth abbreviations: **U** = the
caller's token forwarded as `Authorization: Bearer`; **SO** = service owner token (Maskinporten token exchanged at
Altinn Authentication); **PAT** = `PlatformAccessToken` header; **Key** = `Ocp-Apim-Subscription-Key` header.
All `PlatformSettings:*` keys are in `Core/Configuration/PlatformSettings.cs`.

### 1.1 Altinn platform services

| Service | Base URL key | Endpoints called (relative to base) | Auth | Client (LOC) | Min |
|---|---|---|---|---|---|
| Storage – application | `ApiStorageEndpoint` | `GET applications/{org}/{app}` | Key only | `Core/Infrastructure/Clients/Storage/ApplicationClient.cs` (66) | No (metadata is read from the local file) |
| Storage – instances | same | `GET instances/{party}/{guid}`; `GET instances?…` (follows `next`); `POST instances?appId=`; `DELETE instances/{id}?hard=`; `POST …/complete`; `PUT …/readstatus?status=`; `PUT …/substatus`; `PUT …/presentationtexts`; `PUT …/datavalues`; `PUT …/process`; `PUT …/process/instanceandevents` | U (default) or SO; Key | `…/Storage/InstanceClient.cs` (651) | Yes |
| Storage – data | same | `GET/PUT/DELETE instances/{id}/data/{dataId}` (`?delay=` on delete); `GET …/data/{dataId}/versions/{blobVersionId}`; `POST instances/{id}/data?dataType=&generatedFromTask=`; `GET …/dataelements`; `PUT …/dataelements/{dataId}`; `PUT`/`DELETE …/data/{dataId}/lock`; `POST instances/{id}/mutations` (JSON or multipart) | U or SO; Key | `…/Storage/DataClient.cs` (1 087) | Yes |
| Storage – process history | same | `GET instances/{id}/process/history` | U; Key | `…/Storage/ProcessClient.cs` (88) | Yes (frontend reads it) |
| Storage – instance events | same | `GET`/`POST instances/{id}/events` | U; Key | `…/Storage/InstanceEventClient.cs` (140) | Partly (events are normally sent with `instanceandevents`) |
| Storage – signing | same | `POST instances/{id}/sign` | U; Key | `…/Storage/SignClient.cs` (100) | No |
| Authorization PDP | `ApiAuthorizationEndpoint` | `POST decision` (XACML JSON) | Key; `x-forwarded-for` copied from the inbound request; **no bearer token** | `altinn-auth: src/pkgs/Altinn.Authorization.PEP/…/Clients/AuthorizationApiClient.cs` (96) + `Implementation/PDPAppSI.cs` (71), wrapped by `Core/Infrastructure/Clients/Authorization/AuthorizationClient.cs` (320) | Yes |
| Access Management – party list | `ApiAccessManagementEndpoint` | `GET enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true` | U; Key | `AuthorizationClient.cs` (same file) | Yes (party selection, instantiation) |
| Access Management – instance delegation | same | `POST app/delegations/resource/{resourceId}/instance/{instanceId}`; `POST app/delegationrevoke/resource/{resourceId}/instance/{instanceId}` | PAT only (the proxy sends no Key to `/accessmanagement/api/v1/app/`) | `Core/Infrastructure/Clients/AccessManagement/AccessManagementClient.cs` (184), `Core/Internal/AccessManagement` (546) | No (user-delegated signing) |
| Authentication – refresh | `ApiAuthenticationEndpoint` | `GET refresh` | U; Key | `Core/Infrastructure/Clients/Authentication/AuthenticationClient.cs` (64) | Yes (frontend keep-alive) |
| Authentication – exchange | same | `GET exchange/maskinporten` (`?test=true` when org is `ttd`) | Maskinporten token as Bearer; Key | `Core/Features/Maskinporten/MaskinportenClient.cs` (753) | No |
| Authentication – OIDC metadata | `AppSettings:OpenIdWellKnownEndpoint` | `GET {endpoint}.well-known/openid-configuration` and the JWKS it points to | none | `altinn-auth: src/pkgs/JWTCookieAuthentication` (774 total) | Yes |
| Register – parties | `ApiRegisterEndpoint` | `GET parties/{partyId}`; `POST parties/lookup`; `POST apps/parties/query?fields=id,user.id` (URN lookup); `POST parties/partylist?fetchSubUnits=true` | U or SO; PAT; Key | `Core/Infrastructure/Clients/Register/AltinnPartyClient.cs` (233), `Core/Internal/Registers/RegisterClient.cs` (144) | Yes |
| Register – organisations | same | `GET organizations/{orgNr}` | U; PAT; Key | `…/Register/RegisterERClient.cs` (95) | No (prefill) |
| Register – persons | same | `GET persons` with headers `X-Ai-NationalIdentityNumber`, `X-Ai-LastName` (base64) | U; PAT; Key | `…/Register/PersonClient.cs` (115) | No |
| Profile | `ApiProfileEndpoint` | `GET users/{userId}`; `POST users` (body: SSN as JSON string); `GET users/byuuid/{uuid}` | U or SO; PAT; Key | `…/Profile/ProfileClient.cs` (196) + `ProfileClientCachingDecorator.cs` (105) | Yes (language, user info) |
| Events | `ApiEventsEndpoint` | `POST app` (CloudEvent) | U; PAT; Key | `…/Events/EventsClient.cs` (117) | No (only when `AppSettings:RegisterEventsWithEventsComponent` is true) |
| Notifications | `ApiNotificationEndpoint` | `POST orders/email`; `POST orders/sms`; `POST future/orders`; `PUT orders/{id}/cancel` | PAT only (no Key, no bearer) | `Core/Features/Notifications` (1 419) | No |
| Correspondence | `ApiCorrespondenceEndpoint` | `POST correspondence`; `GET correspondence/{id}/details`; `POST attachment`; `POST attachment/{id}/upload`; `GET attachment/{id}` | SO with scope `altinn:correspondence.write` (or custom token); Key | `Core/Features/Correspondence` (3 816; client 473) | No |
| eFormidling integration point | `EFormidlingClientSettings:BaseUrl` | `POST messages/out`; `PUT messages/out/{id}?title=`; `POST messages/out/{id}`; `GET statuses?messageId=` | SO as Bearer; PAT in header `AltinnIntegrationPointToken`; Key | `Core/EFormidling` (2 273; client 274) | No |

### 1.2 Runtime-cluster and external services

| Service | Base URL key | Endpoints called | Auth | Client (LOC) | Min |
|---|---|---|---|---|---|
| PDF generator (`src/Runtime/pdf3`, Go) | `PlatformSettings:ApiPdf2Endpoint` | `POST` to the endpoint itself. Body: `url`, `waitFor`, `options`, `cookies`. The user's token is passed as a cookie for the app's own host, and trace context as `altinn-telemetry-traceparent`/`-tracestate` cookies | none sent by the app | `Core/Infrastructure/Clients/Pdf/PdfGeneratorClient.cs` (173), `Core/Internal/Pdf` (574) | Yes if the process has a PDF step |
| Workflow Engine App (`src/Runtime/workflow-engine-app`) | `PlatformSettings:ApiWorkflowEngineEndpoint` | `POST {ns}/workflows` (headers `Idempotency-Key`, `Collection-Key`); `GET {ns}/workflows`, `GET {ns}/workflows/{id}`; `POST …/cancel`, `POST …/resume?cascade=`; `GET {ns}/collections/{key}`; `GET …/collections/{key}/events?until=Settled` (server-sent events); `POST {ns}/mailboxes`, `DELETE {ns}/mailboxes/{id}`, `POST …/mailboxes/{id}/deliveries` | none outbound. The engine calls back into the app with an HS256 token the app minted from its `app-codes.json` secret | `Core/Internal/WorkflowEngine` (9 697 in total; client 458) | **Yes in this branch**: the process engine starts and advances the process through it (`Core/Internal/WorkflowEngine/README.md`) |
| Maskinporten | `MaskinportenSettings:authority` (provisioned secret file) | `GET {authority}/.well-known/oauth-authorization-server`; `POST {authority}/token` (`grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer`) | JWT grant signed RS256 with the client's JWK | `Core/Features/Maskinporten` (1 972) | No |
| Altinn CDN | hard-coded `https://altinncdn.no/orgs/altinn-orgs.json` | `GET` | none | `Core/Internal/AltinnCdn/AltinnCdnClient.cs` | Partly (org name and logo) |
| Altinn 3 library code lists | `PlatformSettings:Altinn3LibraryApiEndpoint` | `GET {org}/code_lists/{id}/{version}.json` | none | `Core/Features/Options/Altinn3LibraryCodeList` (client 65) | No |
| Nets Easy payment | `NetsPaymentSettings:BaseUrl` | `POST v1/payments` (not shown in my grep, see Not verified); `GET /v1/payments/{id}`; `PUT v1/payments/{id}/terminate` | secret key in `Authorization`; header `CommercePlatformTag: Altinn 3` | `Core/Features/Payment` (2 620; Nets client 76) | No |
| FIKS IO / FIKS Arkiv | `FiksIOSettings` (`apiHost`, `amqpHost`, account and integration ids, private key) | KS's `KS.Fiks.IO.Client` NuGet library: HTTP API and an **AMQP** subscription | Maskinporten token through the app's Maskinporten client; integration password; account private key | **Fiks** (4 616) | No |
| Azure Key Vault | `kvSetting` (`SecretUri`, `ClientId`, `ClientSecret`, `TenantId`) | Key Vault SDK: get secret, key, certificate. Also an optional configuration provider with a 5-minute reload | client secret credential | `Core/Infrastructure/Clients/KeyVault/SecretsClient.cs` (76), `SecretsLocalClient.cs` (80, reads `secrets.json`), `Api/Extensions/HostBuilderExtensions.cs` | No |
| Telemetry | `OTEL_EXPORTER_OTLP_ENDPOINT`, or `ApplicationInsights__ConnectionString` | OTLP (gRPC) or Azure Monitor exporter | – | `Api/Extensions/ServiceCollectionExtensions.cs`, `Core/Features/Telemetry` (2 574) | No (but expected in a cluster) |
| Localtest only | derived from `GeneralSettings:HostName` | `GET /Home/Localtest/Version`; `GET /Home/GetTestOrgToken?org=&authenticationLevel=3&scopes=` (replaces Maskinporten + exchange in a local run) | none | `Core/Internal/LocaltestValidation.cs`, `MaskinportenClient.cs` | Local only |

### 1.3 Things that are not outbound calls from the app

| Topic | Finding |
|---|---|
| Texts | No Storage call. The app serves texts from its own files (`Api/Controllers/TextsController.cs`). Storage has text endpoints, but they are for deploy, not for the running app. |
| Application metadata | Read from `config/applicationmetadata.json`. `ApplicationClient.GetApplication` exists but is not on the normal path. |
| File scan / ClamAV | The app never calls a scanner. Storage sets `FileScanResult` on a data element (`Pending` when the data type has `enableFileScan`), and the app reads it from the instance (`Api/Controllers/FileScanController.cs`, `Core/Features/Validation/Default/DefaultDataElementValidator.cs`). |
| Dialogporten | No client and no call in Core or Api. The only references are text in correspondence and notification models. Synchronisation is driven from Storage (`altinn-storage: src/Storage.Interface/Models/SyncAdapterSettings.cs` is part of the application metadata model). |
| Receipt | No call to a receipt service found in Core or Api. |
| Policy (`policy.xml`) | Never read by the running app (see section 3.4). |

## 2. Authentication

### 2.1 Inbound token validation

Configured in `Api/Extensions/ServiceCollectionExtensions.cs` (`AddAuthenticationScheme`), implemented by the
`JWTCookieAuthentication` package (`altinn-auth: src/pkgs/JWTCookieAuthentication/src/Altinn.Common.Authentication/
JwtCookie/JwtCookieHandler.cs`).

| Aspect | Behaviour |
|---|---|
| Token source, in order | `Authorization: Bearer …` header; cookie `.ALTINNTOKEN` (`JwtCookieDefaults.AltinnTokenCookie`); cookie `AltinnStudioRuntime` (`Core/Constants/General.cs`, also `AppSettings:RuntimeCookieName`) |
| Signing keys | From `{AppSettings:OpenIdWellKnownEndpoint}.well-known/openid-configuration` (suffix added in `JwtCookiePostConfigureOptions.cs`). Metadata is refreshed when the key id is unknown |
| Validation parameters | Signature: yes. Expiry required and checked with 10 s clock skew (the handler overrides the app's `ClockSkew = Zero`). **Issuer: not validated. Audience: not validated** |
| Multiple issuers | The handler supports a map `OidcProviderSettings` (issuer → well-known endpoint). `AppSettings:AppOidcProvider` exists for apps with their own OIDC provider |
| CSRF | Antiforgery cookie `AS-XSRF-TOKEN`, header `X-XSRF-TOKEN`, cookie `XSRF-TOKEN` read by the frontend. Enforced only when the request was authenticated by cookie (`Api/Infrastructure/Filters/ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter.cs`); `AppSettings:DisableCsrfCheck` turns it off |
| Second scheme | `WorkflowEngineCallback`: a selector scheme forwards workflow callback endpoints to a handler that validates an app-minted HS256 token bound to the instance guid (`jti`) and command key in the route (`Api/Infrastructure/Authentication/WorkflowEngineCallbackAuthenticationHandler.cs`, `Core/Internal/WorkflowEngine/Authentication`) |
| Scope check | `Api/Infrastructure/Middleware/ScopeAuthorizationMiddleware.cs` requires `altinn:instances.read`/`.write`, the service owner variants, `altinn:portal/enduser`, or scopes configured in application metadata `apiScopes` (with `[app]` substitution), per endpoint |

### 2.2 Claim model: `Authenticated`

`Core/Features/Auth/Authenticated.cs` (1 284 lines) parses the token once per request and caches the result on the
HTTP context (`AuthenticationContext.cs`, 238 lines). Claim names come from `altinn-auth: …/Constants/
AltinnCoreClaimTypes.cs`.

| Variant | Chosen when | Key fields | Lazy lookups |
|---|---|---|---|
| `None` | request is not authenticated | token issuer, scopes | – |
| `User` | `urn:altinn:userid` present | user id, user party id (`urn:altinn:partyid`), auth level (`urn:altinn:authlevel`), auth method (`urn:altinn:authenticatemethod`), username, selected party (cookie `AltinnPartyId`), `InAltinnPortal` | Profile, Register party, authorized party list |
| `User` with `IsSelfIdentified` | a `User` whose auth level is 0 | – | – |
| `Org` | `urn:altinn:orgNumber` present without `urn:altinn:org` | org number, auth level, method | Register `parties/lookup` |
| `ServiceOwner` | `urn:altinn:org` present | org code, org number, auth level, method | Register |
| `SystemUser` | `authorization_details` claim of type `urn:altinn:systemuser` | system user ids, system id, system user org, supplier org (from `consumer`) | Register |
| `App` | request authenticated by the workflow callback scheme | app id, instance id from route, the actor the callback acts for | Profile |
| `Unknown` | authenticated but none of the above (custom app authentication) | – | – |

Other rules a port must copy:

- Order of checks: system user, then service owner, then org, then user.
- `TokenIssuer` is derived heuristically from `iss` (contains `studio`, `idporten.no`, `maskinporten.no`), the auth
  method claim, `acr`, and the scope `altinn:portal/enduser`. `TokenIsExchanged` is derived the same way.
- A token from ID-porten or Maskinporten that has Altinn instance scopes but no Altinn claims raises an error telling
  the caller to exchange it first.
- Localtest has a legacy token format with its own parser (`FromOldLocalTest`). Newer localtest tokens carry
  `actual_iss: localtest` and go through the normal parser.

### 2.3 Platform access token

The app generates it with the `Altinn.Common.AccessTokenClient` package (version 1.1.5), wrapped by
`Core/Internal/Auth/PlatformAccessTokenGenerator.cs`, which returns `null` against localtest. Verified against
`.reference/altinn-accesstoken`:

| Aspect | Value | Source (altinn-accesstoken repo) |
|---|---|---|
| Certificate | PKCS #12 file without password. Path is `AccessTokenSettings:AccessTokenSigningCertificateFullPath`, or else `{parent of working directory}/accesstoken/accesstokencredentials.pfx` | `src/Altinn.Common.AccessTokenClient/Services/SigningCredentialsResolver.cs`, `Configuration/AccessTokenSettings.cs` |
| How it gets there | Kubernetes Secret `accesstoken` mounted at `/accesstoken` (the app's working directory is `/App`) | `charts/app/values.yaml`, `src/App/template/v9/src/Dockerfile` (altinn-studio) |
| Algorithm | RS256 with `X509SigningCredentials` (so `kid` is the certificate thumbprint and `x5t` is set) | `AccessTokenGenerator.cs` |
| Claims | `iss` = service owner code (the app passes `application.Org`), `aud` = `platform.altinn.no`, `urn:altinn:app` = app name, `nbf` = now − 5 s, `exp` = now + 300 s | `AccessTokenGenerator.cs` |
| Caching | per `issuer:app:kid`, for lifetime − 5 s | `AccessTokenGenerator.cs` |
| Header | `PlatformAccessToken` | `src/Altinn.Common.AccessToken/Configuration/AccessTokenSettings.cs` |
| Platform-side validation | Reads `iss` from the token, checks it against approved issuers, loads the public certificate from Key Vault secret `{issuer}-access-token-public-cert` (cached 3 600 s), validates signature and lifetime. Issuer and audience are otherwise not validated | `src/Altinn.Common.AccessToken/AccessTokenHandler.cs`, `Services/PublicSigningKeyProvider.cs` |

The certificate does **not** come from Key Vault on the app side; it is a mounted file. Key Vault is only used on the
platform side for the public certificate.

A Go implementation already exists: `src/Runtime/platform-proxy/internal/accesstoken/issuer.go` (178 lines) and
`credentials.go` (214 lines). It produces the same header (`alg`, `kid` = uppercase hex SHA-1 thumbprint, `typ`,
`x5t`) and claims, renews at half the lifetime, and has a lenient PKCS #12 parser because the clusters' certificates
break RFC 5280 rules that Go's parser enforces. Its README says the equality with the .NET token is not covered by
tests and must be compared by hand.

Which calls carry the token today: Register, Profile, Events, Notifications, Access Management delegation and
eFormidling. Storage, the PDP and `authorizedparties` calls do not.

### 2.4 Maskinporten and Altinn token exchange

`Core/Features/Maskinporten/MaskinportenClient.cs`.

| Step | Detail |
|---|---|
| Settings | `MaskinportenSettings`: `authority`, `clientId`, `jwk` (or `jwkBase64`). Read from the provisioned secret file `maskinporten-settings.json`, which the runtime operator writes. Not from the app's own configuration |
| Audience | `issuer` from `{authority}/.well-known/oauth-authorization-server`; refreshed by a background service; falls back to the authority URL for 30 s after a failed fetch |
| Grant | JWT with `iss` = client id, `aud`, `iat`, `exp` = +2 min, `jti`, `scope` (space separated), optional `consumer_org`, `resource`, `authorization_details` (system user). Signed RS256 with the JWK |
| Token request | `POST {authority}/token`, form encoded, `grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer`, `assertion=…`. 30 s timeout |
| Exchange | `GET {ApiAuthenticationEndpoint}exchange/maskinporten` with the Maskinporten token as Bearer and the subscription key. `?test=true` when the org is `ttd`. Response body is the Altinn token |
| Cache | `HybridCache`, keyed by authority kind + scopes (+ consumer org, resource, system user). Expiry = token expiry − 30 s |
| Localtest | No Maskinporten. `GET /Home/GetTestOrgToken` on localtest returns a service owner token |

`AuthenticationMethod` (`Core/Features/AuthenticationMethod.cs`) is the single switch every client uses:
`CurrentUser`, `ServiceOwner(scopes…)` (default scopes `altinn:serviceowner`, `altinn:serviceowner/instances.read`,
`altinn:serviceowner/instances.write`), `Maskinporten(scopes…)` and `Custom(func)`.
`Core/Internal/Auth/AuthenticationTokenResolver.cs` (73 lines) resolves it. Inside a workflow callback there is no
user, so `CurrentUser` is rewritten to `ServiceOwner`. This means **an app using the workflow engine needs a working
Maskinporten client with service owner scopes** for anything the engine runs in the background.

Reusable Go: `src/Runtime/operator/internal/maskinporten/http_api_client.go` already does the well-known lookup and
the JWT-bearer token request, and `src/Runtime/operator/internal/crypto` (`jwt.go`, `jwks.go`) handles JWK and JWT
with `go-jose/v4`. It lives under `internal/`, so it would have to be moved or copied.

## 3. Authorization

### 3.1 Where decisions are requested

| Place | What is asked | Source |
|---|---|---|
| Endpoint policies `InstanceRead`, `InstanceWrite`, `InstanceDelete`, `InstanceInstantiate`, `InstanceComplete` | action `read`/`write`/`delete`/`instantiate`/`complete` on org, app, and the party id and instance guid from the route. No task | `Api/Extensions/ServiceCollectionExtensions.cs` (`AddAuthorizationPolicies`); handler `altinn-auth: …/Altinn.Authorization.PEP/Authorization/AppAccessHandler.cs`. 21 controller attributes use them |
| Instantiation, copy, stateless data | `instantiate` or `read` for a party, without instance | `Api/Controllers/InstancesController.cs`, `StatelessDataController.cs` (private `AuthorizeAction`) |
| Process next and user actions | the specific action on instance + current task | `Core/Internal/Process/ProcessEngineAuthorizer.cs`, `Api/Controllers/ActionsController.cs` |
| Data element read/write | the data type's required action, if configured | `Core/Internal/Data/DataElementAccessChecker.cs` |
| Process state shown to the frontend | multi-decision: `read`, `write` and every action on the current task | `Core/Internal/Process/ProcessStateEnricher.cs` |
| App-specific rules | `IUserActionAuthorizerProvider` implementations run after a Permit, matched by task and action | `Core/Internal/Auth/AuthorizationService.cs` |

### 3.2 Building the XACML JSON request

Single decision: `DecisionHelper.CreateDecisionRequest` (`altinn-auth: src/pkgs/Altinn.Authorization.PEP/src/
Altinn.Authorization.PEP/Helpers/DecisionHelper.cs`, 807 lines). The app uses package version 5.0.0; the repo's
`Version.props` also says 5.0.0.

| Category | Attributes |
|---|---|
| AccessSubject | Built from the token's claims. Exactly one identity attribute is kept, in this priority: `urn:altinn:person:uuid`, `urn:altinn:userid`, `urn:altinn:partyid`, resource id, `urn:altinn:systemuser:uuid` (which clears all other attributes), legacy org number (`urn:altinn:organizationnumber` plus `urn:altinn:organization:identifier-no`), `urn:altinn:organization:identifier-no`. Also: every `scope` claim as `urn:scope`, `sid` or `jti` as `urn:altinn:sessionid`, and any other claim whose type is a valid URN, passed through with the claim's issuer |
| Action | `urn:oasis:names:tc:xacml:1.0:action:action-id` = action name, data type `string`, issuer `Altinn` |
| Resource | `urn:altinn:partyid` (instance owner), `urn:altinn:instance-id` = `{partyId}/{guid}`, `urn:altinn:org`, `urn:altinn:app`, `urn:altinn:task` (when given) |

Multi decision: `Core/Helpers/MultiDecisionHelper.cs` (244 lines). One subject `s1`, one resource `r1`, one action
category per action (`a1`…`aN`, with `IncludeInResult = true`), and `MultiRequests.RequestReference` with one entry
per action. The resource carries `urn:altinn:task` for the current task, or `urn:altinn:end-event` when the process
has ended, plus instance id, party id, org and app.

A third request shape exists for key-role lookups (`AuthorizationClient.GetKeyRoleOrganizationParties`): action
`access` on resource `altinn_keyrole_access` per organisation number.

### 3.3 Handling the response

- A null response (HTTP status other than 200, or an exception) is treated as "not authorized" for app-level checks,
  and as an exception in the endpoint policy handler.
- Single decision: exactly one result is required, and it must be `Permit` (`ValidatePdpDecision`).
- Multi decision: for each result that passes the check, the action id returned in the result's category marks that
  action as authorized. All others stay `false`.
- **Obligations are enforced by the app, not by the PDP.** `ValidateAuthenticationLevelObligations`:
  - Finds the obligation attribute with category `urn:altinn:minimum-authenticationlevel` and compares it to the
    user's `urn:altinn:authlevel` claim.
  - A system user always counts as level 3.
  - A caller with `urn:altinn:org` may instead satisfy `urn:altinn:minimum-authenticationlevel-org`.
  - A system user may instead satisfy `urn:altinn:minimum-authenticationlevel-systemuser`.
  - On failure, `ValidatePdpDecisionDetailed` returns the required level, which the API returns to the frontend so it
    can send the user to `PlatformFrontendSettings:UpgradeAuthenticationLevelUrl`.

### 3.4 What the frontend sees, and what `policy.xml` means to the app

`ProcessStateEnricher.Enrich` turns the multi-decision result into `AppProcessState.CurrentTask`:

| Field | Content |
|---|---|
| `actions` | map of action id → bool, for process actions only |
| `read`, `write` (`HasReadAccess`, `HasWriteAccess`) | result for `read` and `write` |
| `userActions` | list of `{id, authorized, type}` for every action on the task, including server actions |

The action list comes from the BPMN task's `altinn:actions` extension, with `read` and `write` always added.

The running app never opens `policy.xml`. Everything in it is evaluated by the platform PDP after deploy. What the
app must agree with is naming only:

| In `policy.xml` | Must match in the app |
|---|---|
| Resource attributes `urn:altinn:org`, `urn:altinn:app`, `urn:altinn:task`, `urn:altinn:end-event` | the attribute ids the request builder sends |
| Action ids (`read`, `write`, `instantiate`, `complete`, `delete`, `sign`, `pay`, `confirm`, `reject`, custom) | the built-in policy actions and the action names in `process.bpmn` |
| Obligation `urn:altinn:minimum-authenticationlevel` (and the `-org`, `-systemuser` variants) | the obligation check in 3.3 |

Subjects, roles, access packages and delegation rules in the policy matter only to the PDP.

## 4. Configuration model

### 4.1 Sections bound by the library

| Section | Class | Notes |
|---|---|---|
| `AppSettings` | `Core/Configuration/AppSettings.cs` | `OpenIdWellKnownEndpoint`, `RuntimeCookieName`, `AppOidcProvider`, `DisableCsrfCheck`, `RegisterEventsWithEventsComponent`, `EFormidlingSender`, `AppVersion`, `RemoveHiddenData`, `RequiredValidation`, `ExpressionValidation`, `XsdValidation`, `UseOpenTelemetry`, `UseOpenTelemetryCollector`, `AppFrontendAssetBaseUrl`, `CacheResourceLifeTimeInSeconds`, and several legacy file-name settings |
| `GeneralSettings` | `Core/Configuration/GeneralSettings.cs` | `HostName` (also decides "is this localtest": `local.altinn.cloud` or `altinn3local.no`), `ExternalAppBaseUrl` (template with `{hostName}`, `{org}`, `{app}`), `AltinnPartyCookieName`, validation prefixes, `DisableLocaltestValidation` |
| `PlatformSettings` | `Core/Configuration/PlatformSettings.cs` | 11 endpoint URLs, `SubscriptionKey`, `Altinn3LibraryApiEndpoint`. The same section is also bound to the PEP package's own `PlatformSettings` |
| `PlatformFrontendSettings` | `Core/Configuration/PlatformFrontendSettings.cs` | 16 URLs handed to the frontend (login, logout, level upgrade, inbox, access management, CDN assets) |
| `FrontEndSettings` | `Core/Configuration/FrontEndSettings.cs` | free-form string map passed to the frontend |
| `CacheSettings` | `Core/Configuration/CacheSettings.cs` | `ProfileCacheLifetimeSeconds` (540) |
| `PEPSettings` | PEP package | bound, not otherwise used by the app code I read |
| `AccessTokenSettings` | AccessTokenClient package | certificate path, lifetime 300 s, nbf adjustment −5 s |
| `PdfGeneratorSettings` | Core | `WaitForSelector`, `WaitForTime`, app PDF page URI template |
| `kvSetting` | AccessToken package's `KeyVaultSettings` | only outside Development |
| `NetsPaymentSettings` | Core | Nets client is registered only if the section exists |
| `EFormidlingClientSettings` | Core | `BaseUrl` |
| `MaskinportenSettings`, `AppCodes` | provisioned secret files | read through a private channel, never from the app's configuration root (`Core/Internal/ProvisionedSecrets`) |
| `ApplicationInsights` | – | `InstrumentationKey`, `ConnectionString`; outside Development read only from environment variables |
| `Kestrel:EndPoints:Http:Url` | ASP.NET | `http://*:5005` in the template |

### 4.2 Load order in the .NET library today

From `Api/Extensions/WebHostBuilderExtensions.cs` and `Core/Extensions/ConfigurationBuilderExtensions.cs`, later
sources win:

1. `appsettings.json`, `appsettings.{Environment}.json` (ASP.NET defaults).
2. In-memory defaults, and the environment `studioctl app env --json` prints for a local run.
3. Every `*.json` in the directory named by `RUNTIME_APP_SECRETS_DIR` (alphabetical, files with `override` in the
   name last), excluding the provisioned secret files. Polled for changes, because Kubernetes swaps a symlink.
4. `/altinn-appsettings-secret/altinn-appsettings-secret.json` (optional).
5. Environment variables (`Section__Key` form), then command line, then `appsettings.Local.json`.

### 4.3 What the deployment injects

| | Existing setup (chart `runtimeVersion: 0`, all v8 apps) | Runtime version 9 |
|---|---|---|
| Source of truth | `charts/app/templates/deployment.yaml`, `infra/runtime/apps-config/**` | `src/common/app-contract/runtime-versions/9.json`, same chart |
| Environment variables | `envFrom` ConfigMap `apps-runtime-common-config-env` (all `PlatformSettings__*`, `GeneralSettings__HostName`, `PlatformFrontendSettings__*`, `AppSettings__OpenIdWellKnownEndpoint`, `ASPNETCORE_ENVIRONMENT`, `RUNTIME_APP_SECRETS_DIR=/mnt/app-secrets`, `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME`, `RUNTIME_APP_SECRETS_APPCODES_FILENAME`) and a Secret; `ALTINN_KEYS_DIRECTORY=/mnt/keys`; `POD_UID`; `OTEL_RESOURCE_ATTRIBUTES` | `ASPNETCORE_ENVIRONMENT`, `ALTINN_ENVIRONMENT`, `ALTINN_APP_VERSION`, `ALTINN_RUNTIME_DIRECTORY=/mnt/altinn-runtime`, `ALTINN_KEYS_DIRECTORY=/mnt/keys`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_PROTOCOL=grpc`, `OTEL_METRIC_EXPORT_INTERVAL`, `OTEL_SERVICE_NAME`, `OTEL_RESOURCE_ATTRIBUTES` |
| Files | `/mnt/app-secrets/*` (projected: release secret, optional common config and secrets), `/accesstoken/accesstokencredentials.pfx`, `/mnt/keys` (persistent volume for data protection keys) | under `/mnt/altinn-runtime`: `runtime-config/10-common.json`, `20-environment.json`, optional `30-service-owner.json`; `app-secrets/secrets.json`; `provisioned-secrets/app-codes.json`, optional `maskinporten-settings.json`. Plus `/mnt/keys` and a writable `/tmp` |
| Platform URLs | `https://platform.{env}.altinn.no/{api}/api/v1/` | `http://platform-proxy.runtime-platform-proxy.svc.cluster.local/{api}/api/v1/` for Storage, Register, Profile, Authentication, Authorization, Events, Notifications, Access Management, Correspondence and eFormidling. `OpenIdWellKnownEndpoint` and the frontend URLs stay public |
| Subscription key | in the pod's environment (`PlatformSettings__SubscriptionKey`; see Not verified for where it is set) | not in the pod. The chart writes it to a Secret in the proxy's namespace; the proxy adds it |
| Platform access token | the app signs it with the mounted certificate | the proxy signs and replaces any token the app sent |
| Application Insights | `ApplicationInsights__ConnectionString`/`__InstrumentationKey` written by the operator (`src/Runtime/operator/internal/controller/secretsync/types.go`) | OTLP to `otel-router.runtime-obs.svc.cluster.local:4317` |
| Container contract | port 5005, uid 1000, `/health` | port `http` 5005, route `/{org}/{app}/`, startup/readiness/liveness on `/health`, uid 1654, read-only root file system, no service account token |
| Configuration precedence | as in 4.2 | `libraryDefaults`, `appSettings`, `developmentSettings`, `environmentVariables`, `commandLine`, `appSecrets`, `runtimeConfiguration` (last wins) |

Per-environment values are Kustomize overlays in `infra/runtime/apps-config/{at22,at23,at24,yt01,tt02,prod}`.

Mismatch to be aware of: the .NET library at this commit reads `RUNTIME_APP_SECRETS_DIR` and the two file-name
variables, and nothing in `src/App/backend/src` references `ALTINN_RUNTIME_DIRECTORY`. The version 9 contract
therefore describes a target that the .NET library has not fully adopted here.

### 4.4 What a Go runtime must read to be drop-in deployable (version 9 contract)

1. The startup environment variables listed above.
2. JSON files under `$ALTINN_RUNTIME_DIRECTORY`, merged in the contract's order, with reload on change (the contract
   marks most keys `appliesWhileRunning: true`).
3. Keys: all `PlatformSettings:Api*Endpoint`, `GeneralSettings:HostName`, `GeneralSettings:ExternalAppBaseUrl`,
   `GeneralSettings:AltinnPartyCookieName`, `AppSettings:OpenIdWellKnownEndpoint`, `AppSettings:RuntimeCookieName`,
   the `PlatformFrontendSettings:*` URLs, and for the optional features `EFormidlingClientSettings:BaseUrl`,
   `AppSettings:EFormidlingSender`, `PlatformFrontendSettings:BrokerApiBaseUrl`.
4. `provisioned-secrets/app-codes.json` (callback codes for notifications, payments and the workflow engine) and
   `maskinporten-settings.json`.
5. `app-secrets/secrets.json` for the app's own secrets (replaces Key Vault access).
6. Listen on 5005, serve under `/{org}/{app}/`, answer `/health`, run as non-root with a read-only root file system.

The contract uses .NET-style names (`Section:Key`, `ASPNETCORE_ENVIRONMENT`). A Go runtime can read them as plain
JSON paths; no .NET is needed. The contract file has a `formsApp` section "for the forms app library, which apps of
other kinds can leave alone" (`src/common/app-contract/README.md`), so a Go runtime is either a second consumer of
that section or needs its own.

## 5. HTTP client cross-cutting concerns

| Concern | .NET behaviour | Source |
|---|---|---|
| Client construction | One typed `HttpClient` per client class through `IHttpClientFactory`. Base address and default headers are set in each constructor | `Core/Extensions/ServiceCollectionExtensions.cs` (`AddPlatformServices`) |
| Header helpers | Extension methods add `Authorization: Bearer`, optional `PlatformAccessToken`, optional `Idempotency-Key` | `Core/Extensions/HttpClientExtension.cs` (290) |
| Retry / resilience | **None.** No Polly, no resilience handler, no retry loop in the platform clients. The only waiting loop is polling for a correspondence attachment to be published | grep over Core, Api, Fiks |
| Timeouts | Ad hoc: a per-operation timeout in `DataClient`, 30 s in Maskinporten, 5 s budget for workflow status. Otherwise `HttpClient`'s default 100 s | the respective clients |
| Optimistic concurrency | Storage writes can send `If-Instance-Version-Match`, `If-Process-State-Version-Match`, `If-Match` (blob version) and `Idempotency-Key`; responses carry version metadata; a process-status conflict is a typed exception | `Core/Internal/Storage/StorageVersionMetadata.cs`, `StorageProcessStatusConflictException.cs` |
| Error model | `PlatformHttpException` carrying the response; several older methods log and return `null` instead | throughout |
| Header forwarding | Only the PDP client forwards `x-forwarded-for`. Nothing else from the inbound request is forwarded except the token | `AuthorizationApiClient.cs` |
| Trace propagation | Outbound: standard `HttpClient` instrumentation (W3C `traceparent`). Inbound: trace context is **dropped** so requests start new root traces, unless the header `X-Altinn-IsPdf` is present | `Api/Extensions/ServiceCollectionExtensions.cs` (`ConfigureRootRequestPropagation`) |
| Telemetry backends | Application Insights SDK by default; OpenTelemetry when `AppSettings:UseOpenTelemetry` is true, exporting to Azure Monitor or OTLP (`UseOpenTelemetryCollector`) | same file |
| JSON | Mixed: Newtonsoft for Storage models, `System.Text.Json` elsewhere, with a "permissive" reader | clients |

Caches:

| Cache | Key | Lifetime | Source |
|---|---|---|---|
| User profile | user id / SSN / user uuid | 540 s (`CacheSettings`) | `ProfileClientCachingDecorator.cs` |
| Maskinporten and exchanged tokens | authority + scopes (+ extras) | token expiry − 30 s | `MaskinportenClient.cs` |
| Platform access token | issuer + app + kid | 295 s | AccessTokenClient package |
| Altinn CDN org list | fixed key | 24 h | `AltinnCdnClient.cs` |
| Altinn 3 library code lists | org, id, version | 15 min | `Altinn3LibraryCodeListService.cs` |
| OIDC metadata and keys | – | ASP.NET configuration manager defaults | JWTCookieAuthentication |
| Authentication info | per request | request | `AuthenticationContext.cs` |

There is no cache for Register parties, the authorized party list, PDP decisions, instances or data. App metadata,
texts and layouts are local files.

### Suggested Go design

- One small package per platform API (`storage`, `authorization`, `accessmanagement`, `register`, `profile`,
  `authentication`, `events`, `notifications`, `correspondence`, `pdf`, `workflowengine`), each taking a shared
  `*http.Client` and a base URL from configuration.
- One shared `http.RoundTripper` chain for: OpenTelemetry (`otelhttp`), and (only if runtime version 0 must be
  supported) subscription key and platform access token.
- A `TokenSource` abstraction that mirrors `AuthenticationMethod`: current user (from `context.Context`), service
  owner, Maskinporten, custom.
- Decide retries deliberately. The .NET library has none, so adding retries is a behaviour change; it is safe only for
  idempotent reads and for writes that carry `Idempotency-Key`.
- Request-scoped memoisation of the `Authenticated` value in `context.Context`.
- Reuse `src/common/go/telemetry` (1 942 non-test lines in `src/common/go` in total) for OpenTelemetry setup.

### OpenAPI availability

| Service | Spec found locally | Usable for generation |
|---|---|---|
| Storage | `altinn-storage: test/UnitTest/OpenApi/OpenApiTests.VerifyFullSwagger.verified.json` (OpenAPI 3.0.4, 48 paths, 68 schemas, about 186 kB, UTF-8 BOM) plus `VerifyApimSwagger` and `VerifyPublicDocSwagger` variants | Yes for models. It includes `POST …/mutations`, the lock endpoints and `sign`. Custom headers and multipart bodies need checking |
| Authorization, Access Management, Authentication, Register, Profile | No checked-in OpenAPI file found in `altinn-auth` with the search I ran | Not established |
| Notifications, Correspondence, Events | Source repos not available locally | Not established |
| PDF generator | No OpenAPI; Go types in `src/Runtime/pdf3/internal/types/pdf.go` | Reuse the Go types |
| Workflow engine | The app keeps its own copies of the wire models, held in sync by contract tests | Hand-write, with the same contract tests |

No Go module in the monorepo uses an OpenAPI client generator today (`go.mod` files contain only indirect
`go-openapi` dependencies from Kubernetes libraries).

## 6. Models shared with the platform

### 6.1 Where they are defined

| Package (version used) | Content | Source | Size |
|---|---|---|---|
| `Altinn.Platform.Storage.Interface` (5.0.0-rc.4) | `Instance`, `DataElement`, `ProcessState`, `ProcessElementInfo`, `Application`, `DataType`, `InstanceEvent`, `InstanceOwner`, `InstanceStatus`, `Signee`, `SignRequest`, `SignDocument`, `InstanceMutationRequest`/`Response`, `InstanceLockRequest`/`Response`, `TextResource`, `MessageBoxConfig`, `SyncAdapterSettings`, `ApiScopes`, … | `altinn-storage: src/Storage.Interface/Models` and `Enums` | 49 files, 3 029 lines. `Application` 278, `DataElement` 204, `DataType` 187, `Instance` 141, `InstanceEvent` 99, `ProcessState` 55 |
| `Altinn.Platform.Models` (1.6.1) | Register and Profile models: `Party`, `Organization`, `Person`, `UserProfile`, `ProfileSettingPreference` | Source repo not available locally | Not measured |
| `Altinn.Common.PEP` (5.0.0) | `XacmlJsonRequestRoot`, `XacmlJsonRequest`, `XacmlJsonCategory`, `XacmlJsonAttribute`, `XacmlJsonResponse`, `XacmlJsonResult`, obligations, URN constants | `altinn-auth: src/pkgs/Altinn.Authorization.PEP` (1 931 lines) and the XACML JSON model package it references | small |
| App-owned copies | Authorized parties response and mapper, correspondence, notification orders, workflow engine wire models, Maskinporten, Nets | Core | – |

The app extends `Application` with its own `ApplicationMetadata` class, and `Instance`/`DataElement` JSON is also the
shape the frontend receives, so these models are part of the app's public API as well as the Storage contract.

### 6.2 How to produce a Go version

| Model set | Recommendation | Reason |
|---|---|---|
| Storage models | Generate from the Storage OpenAPI snapshot, then review by hand; pin with golden-file tests against JSON produced by Storage and localtest | 68 schemas; the snapshot is kept current by Storage's own tests. Watch: Newtonsoft serialisation (camelCase, null handling, enum-as-string or number, date format) must be matched exactly because the frontend consumes the same JSON |
| XACML JSON | Hand-write (about 10 structs) | Small and stable; field names are fixed by the XACML JSON profile |
| Register / Profile | Hand-write only the fields the runtime and frontend use | No spec located |
| Workflow engine | Hand-write, reuse the existing contract-test approach | Contract is owned by the engine and still moving |

### 6.3 Storage and the content type of form data

Checked in `altinn-storage: src/Storage/Controllers/DataController.cs` and `src/Storage/Helpers/DataElementHelper.cs`:

- On create and replace, Storage takes the content type from the request (or from the multipart section) and stores
  it on the data element (`DataElementCreateOptions.ContentType = contentType`). On read it returns the blob with
  `dataElement.ContentType`.
- Storage does not parse the body. `AllowedContentTypes` is not referenced anywhere in `src/Storage` outside the
  interface models, so Storage does not even check the content type against the data type.
- The XML/XSLT code in Storage (`A2OndemandFormattingService`) and the special cases in `DataController` apply only to
  migrated Altinn 1/2 instances (app ids containing `/a1-` or `/a2-`).

So Storage is indifferent to whether a form data element is XML or JSON. The choice is made in the app:

- `Core/Helpers/Serialization/ModelSerializationService.cs` picks the format from the existing data element's content
  type, or else the first of `application/xml` / `application/json` in the data type's `allowedContentTypes`,
  defaulting to XML.
- JSON form data is therefore already a supported mode in .NET when the data type lists `application/json`.
- The older `DataClient.UpdateData<T>` path always sends `application/xml` and refuses JSON data types.

Consequences for a JSON-only Go runtime: it can store `application/json` data elements without any Storage change.
It cannot read instances whose form data was stored as XML by a .NET version of the same app, and downstream
consumers that fetch the data element from Storage expecting XML (service owner systems, eFormidling and FIKS Arkiv
payloads, anything validating against the XSD) would get JSON instead.

## 7. Assessment

### 7.1 Minimal set for a first Go app

| Integration | Localtest | tt02 | Comment |
|---|---|---|---|
| OIDC metadata + JWT validation (header and cookies) | Yes | Yes | Localtest emulates it (`src/Runtime/localtest/src/Controllers/Authentication/OpenIdController.cs`) |
| `Authenticated` for `User` (plus `None`) | Yes | Yes | Add `ServiceOwner`, `Org`, `SystemUser` next; they are needed for API users, not for the browser flow |
| Storage: instances, data, process update, process history | Yes | Yes | Localtest has the same controllers, including mutations, locks and sign (`…/Controllers/Storage`) |
| PDP single and multi decision, with the auth-level obligation | Yes | Yes | Localtest has `Authorization/DecisionController.cs` |
| Access Management `enduser/authorizedparties` | Yes | Yes | Localtest has `AccessManagement/AuthorizedPartiesController.cs` |
| Register `parties/{id}`, `parties/lookup`; Profile `users/{id}` | Yes | Yes | |
| Authentication `refresh` | Yes | Yes | |
| Configuration loading per the version 9 contract | Via `studioctl` | Yes | |
| OpenTelemetry (OTLP) | Optional | Yes | Reuse `src/common/go/telemetry` |
| Subscription key + platform access token | No (not checked locally; the .NET generator returns no token against localtest) | **Only if not behind the platform proxy** | Depends on the decision in 7.3 |
| PDF generator | Yes if the app has a PDF step | Same | |
| Workflow engine | Depends on whether the Go runtime adopts the engine-based process model | Same | The .NET code calls a v9 app "codependent on the workflow engine" (`ProcessStateEnricher.cs`) |
| Maskinporten + exchange | No (localtest issues test org tokens) | Needed as soon as anything runs without a user: workflow callbacks, service tasks, correspondence, eFormidling | |

### 7.2 Deferred set

Events publishing, notifications, correspondence, signing with delegation (Access Management `app/delegations`),
eFormidling, payment (Nets), FIKS IO / Arkiv, Altinn 3 library code lists, Key Vault client, person and organisation
lookup, custom OIDC provider.

### 7.3 Candidates to leave out

Each row is something the .NET library carries that a Go runtime could choose not to port.

| Candidate | Why it is a candidate | Who would be affected |
|---|---|---|
| Platform access token signing in the app, PFX loading, `AccessTokenSettings` | Runtime version 9 moves it to the platform proxy; a Go issuer already exists there | Nobody, if Go apps are deployed only as runtime version 9 or later. Any Go app deployed on the old setup, or run against a real platform from outside a cluster, would be rejected by Register, Profile, Events and Notifications |
| `PlatformSettings:SubscriptionKey` handling | Same reason; the proxy adds it | Same as above |
| Application Insights SDK path (`UseOpenTelemetry = false`, instrumentation key) | It is the legacy default; version 9 exports OTLP | Service owners with dashboards or alerts built on the classic Application Insights schema |
| Azure Key Vault `ISecretsClient` and the Key Vault configuration provider | Version 9 mounts `app-secrets/secrets.json`; the .NET client uses the retired `AzureServiceTokenProvider`/`KeyVaultClient` SDK | Apps that fetch keys or certificates (not only secrets) from Key Vault at run time, for example for their own signing or decryption |
| Legacy localtest token parser (`Authenticated.FromOldLocalTest`) and hostname `altinn3local.no` | Newer localtest tokens use the normal format | Developers on an old localtest version |
| Cookie `.ALTINNTOKEN` as a token source | Fallback in the shared handler, not set by Altinn Authentication for apps as far as the code I read shows | Not established; see Not verified |
| Custom OIDC provider (`AppSettings:AppOidcProvider`, `OidcProviderSettings`) and `Authenticated.Unknown` | Used only by apps with their own login | The few apps that authenticate users with a non-Altinn identity provider |
| Legacy organisation-number subject attribute (`urn:altinn:organizationnumber` sent alongside the new one) | Kept in the PEP for old tokens | Possibly policies that still match on the legacy attribute; needs confirmation from the authorization team |
| `GetKeyRoleOrganizationParties` (PDP resource `altinn_keyrole_access`) | Narrow use | Apps with signing by key-role holders of an organisation |
| Old notification clients (`orders/email`, `orders/sms`) | `future/orders` is the newer API and covers both | App code written against `IEmailNotificationClient`/`ISmsNotificationClient`; a Go app has no such code |
| `InstanceEventClient` as a separate client; `PUT …/process` without events | `process/instanceandevents` and `mutations` cover the normal flow | Custom app code that reads or writes instance events directly |
| `ApplicationClient` (application metadata from Storage) | Metadata is read from the local file | None found |
| Obsolete `DataClient` overloads: XML-only `UpdateData<T>`, `InsertBinaryData(HttpRequest)`, non-streaming reads | Already marked obsolete or superseded by `mutations` | None for new Go apps |
| XML as form data storage format | Storage does not care (section 6.3) | Existing instances stored as XML; service owner systems, eFormidling and FIKS Arkiv receivers that expect XML |
| FIKS IO / FIKS Arkiv | Depends on a KS .NET library and AMQP; no Go client located | Municipal-sector apps that archive through FIKS |
| eFormidling | Enabled only in tt02 and production by the contract; needs SBD/XML payloads | Apps that send to public archives through eFormidling |
| Nets payment and the fake payment processor | Self-contained feature | Apps with a payment task |
| Register `persons` lookup, `organizations/{orgNr}` | Used for prefill and validation of named persons | Apps that use ER/DSF prefill or person lookup components |
| `PEPSettings`, legacy `AppSettings` file-name settings (`FormLayoutJSONFileName`, `RuntimeAppFileName`, …), `ServiceRepositorySettings` | Bound or injected but not used by the code paths I read | None expected |
| Multiple `AuthenticationMethod` choices on every client call | Convenience for app code | App developers who call Storage as service owner from custom code; keep at least user and service owner |

Not candidates, although they may look optional: the auth-level obligation check (the PDP does not enforce it),
`x-forwarded-for` on PDP requests (kept until the authorization team says it is unused), the scope middleware
(API users rely on it), and CSRF protection for cookie-authenticated requests.

### 7.4 Risks

1. **Deployment contract in motion.** Version 9 and the platform proxy are new; the .NET library has not fully
   adopted the contract's `ALTINN_RUNTIME_DIRECTORY`. Building the Go runtime only for version 9 is the simplest
   path but ties its schedule to the platform proxy being rolled out in every environment that Go apps must run in.
2. **Workflow engine coupling.** In this branch, process transitions and background work go through the engine, and
   background work needs service owner tokens. That pulls Maskinporten and the app-codes secret into the "minimal"
   set earlier than expected.
3. **Wire compatibility of models.** The frontend and Storage consume the same JSON. Differences in null handling,
   casing, enums or dates between Newtonsoft and Go's `encoding/json` will show up as frontend bugs.
4. **Security-relevant logic to re-implement exactly:** subject attribute selection, obligation handling, the
   `Authenticated` classification, scope checks, CSRF. These have many branches and few written specifications; the
   .NET tests are the specification.
5. **No resilience today.** Whatever the Go runtime does (retry or not) will differ from, or equal, a baseline that
   has no retries; idempotency must be considered per endpoint.
6. **Missing specs.** Only Storage has a locally verifiable OpenAPI document.
7. **PKCS #12 quirk.** If the Go runtime ever signs platform access tokens itself, it inherits the certificate
   parsing problem already solved in the platform proxy.

## Not verified

- I did not run anything; all findings are from reading code. No request was made against localtest or tt02.
- The exact JSON property casing of the PDP request on the wire. The client serialises with
  `JsonSerializerDefaults.Web`, but the XACML JSON model's own property-name attributes were not read; capture a real
  request before writing the Go structs.
- Workflow engine: how the engine authenticates or restricts callers (the app sends no credentials); the engine's
  OpenAPI output; the status and collection response shapes; the workflow metadata headers on callbacks; the
  non-retryable marker's exact form. I read the app-side client, models and token code, and only grep output of the
  engine app. `src/App/backend/docs/workflow-engine-integration.md` was not read.
- The JSON shape of `AuthorizedParty` from Access Management and the mapping to `Party`.
- The `Content-Disposition` requirements of Storage's data upload (stated from the .NET client's behaviour, not
  checked line by line).
- Where `PlatformSettings__SubscriptionKey` is injected for existing (runtime version 0) apps. I saw it used and saw
  the version 9 proxy Secret, but did not find the manifest that sets it for v8 pods.
- Whether the platform access token is required, or only accepted, by each platform API. The proxy's comment says
  any API "can start requiring it"; I did not read each platform service's authorization setup.
- Rollout status of runtime version 9 and the platform proxy per environment.
- OpenAPI availability for Authorization, Access Management, Authentication, Register, Profile, Notifications,
  Correspondence and Events. I searched `altinn-auth` only by file name and found nothing; the other repos are not
  available locally.
- The source and size of `Altinn.Platform.Models`.
- The Nets create-payment endpoint and the exact `Authorization` header format (I read only the grep output of
  `NetsClient.cs`).
- The FIKS client's actual network behaviour; it is inside KS's NuGet packages. Whether a Go FIKS IO client exists.
- Whether the PDF generator requires an API key from apps. `src/Runtime/pdf3/cmd/proxy/main.go` can require one
  (`PDF3_API_KEYS_FILE`), and `PdfGeneratorClient.cs` sends none.
- Whether any environment actually sets the `.ALTINNTOKEN` cookie for app requests.
- Dialogporten: I confirmed only that the app makes no calls. I did not read `.reference/altinn-dialogporten-adapter`.
- That the PEP source in `altinn-auth` at `189fab6d7` is byte-identical to the published `Altinn.Common.PEP` 5.0.0
  package; only the version number matches.
- The exact Storage authorization behaviour for service owner tokens versus user tokens, and Storage-side scope
  checks.
- LOC figures are raw `wc -l` counts including comments and blank lines.
- Localtest coverage of Notifications and Correspondence beyond the existence of the folders
  (`src/Runtime/localtest/src/Notifications`, `Controllers/Correspondence`); whether a local stack includes the
  workflow engine.
