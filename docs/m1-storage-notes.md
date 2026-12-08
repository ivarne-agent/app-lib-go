# M1: Storage client, platform access token, HTTP helper

Written 2026-12-08. Claims are marked **[code]** (read in source), **[run]** (run against the localtest-v2 stack at
`http://local.altinn.cloud:8000`, real Storage image `localtest-storage:sha-ed6d018`) or **[not verified]**.
Sources: .NET app lib `altinn-studio@c2519eb667` (`Core/Infrastructure/Clients/Storage/*`, `Core/Extensions/HttpClientExtension.cs`,
`Core/Internal/Auth/PlatformAccessTokenGenerator.cs`), `altinn-storage@614192ce` (controllers, OpenAPI snapshot
`test/UnitTest/OpenApi/OpenApiTests.VerifyFullSwagger.verified.json`), `.reference/altinn-accesstoken`,
`src/Runtime/platform-proxy/internal/accesstoken`.

## 1. What was built

| Package | Content |
| --- | --- |
| `internal/httpx` | `Client` (base URL join, JSON in/out, per-attempt timeout, per-attempt request hooks, bounded retry, `slog` debug logging without headers or query), `*Error` (status, decoded `ProblemDetails`, 512-byte body excerpt, response headers), `*TransportError`, `StatusOf`/`IsStatus` |
| `internal/platform/accesstoken` | `LoadCredentials`/`ParseCredentials` (PEM, or unencrypted PKCS #12 with `encoding/asn1`), `Generator` (mint, cache, renew 60 s before expiry, mutex), `Generator.Apply` as `httpx.RequestHook` |
| `instance` | Storage models (`Instance`, `InstanceOwner`, `DataElement`, `ProcessState`, `ProcessElementInfo`, `InstanceStatus`, `Substatus`, `CompleteConfirmation`, `Reference`, `DeleteStatus`, `KeyValueEntry`, `ResourceLinks`, `ValidationStatus`, `QueryResponse`, `ProcessStateUpdate`, `InstanceEvent`, `PlatformUser`, `DataValues`, `PresentationTexts`) |
| `internal/platform/storage` | `API` interface, `Client`, `WithUserToken`, integration tests (`-tags integration`) |
| `internal/platform/storage/storagetest` | `Fake` (in-memory `storage.API`) and `Contract` (the same flow run against the fake and the real Storage) |

### 1.1 Interface the handlers code against

```go
package storage // altinn.studio/app-lib-go/internal/platform/storage

type API interface {
    CreateInstance(ctx, org, app string, template instance.Instance) (*instance.Instance, error)
    GetInstance(ctx, instanceID string) (*instance.Instance, error)             // instanceID = "{partyId}/{guid}" = Instance.ID
    QueryInstances(ctx, query url.Values) ([]instance.Instance, error)          // follows `next`
    ActiveInstances(ctx, org, app string, partyID int) ([]instance.Instance, error)
    DeleteInstance(ctx, instanceID string, hard bool) (*instance.Instance, error)
    UpdateProcess(ctx, instanceID string, state instance.ProcessState) (*instance.Instance, error)
    UpdateProcessAndEvents(ctx, instanceID string, u instance.ProcessStateUpdate) (*instance.Instance, error)
    UpdateDataValues(ctx, instanceID string, values map[string]string) (*instance.Instance, error)
    UpdatePresentationTexts(ctx, instanceID string, texts map[string]string) (*instance.Instance, error)
    CreateData(ctx, instanceID, dataType, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error)
    GetData(ctx, instanceID, dataID string) (*DataContent, error)               // {Bytes, ContentType, BlobVersionID}
    ReplaceData(ctx, instanceID, dataID, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error)
    DeleteData(ctx, instanceID, dataID string, delay bool) error
}
type DataOptions struct{ Filename, GeneratedFromTask string }

func New(Options) (*Client, error)          // Options{BaseURL, SubscriptionKey, PlatformAccessToken func()(string,error), TokenFromContext, HTTP []httpx.Option}
func WithUserToken(ctx, token string) context.Context
var ErrNoToken error
```

Wiring for the integration agent (one line, decoupled from `internal/auth`):

```go
storage.New(storage.Options{
    BaseURL: cfg.Platform.Storage, SubscriptionKey: cfg.Platform.SubscriptionKey,
    TokenFromContext: func(ctx context.Context) (string, bool) {
        if p, ok := auth.FromContext(ctx); ok { return p.Token, true }
        return "", false
    },
})
```

Errors are `fmt.Errorf("storage <operation>: %w", *httpx.Error)`; handlers map them with `httpx.StatusOf(err)` (404 -> 404,
403 -> 403, 409 -> 409 with `errors.As(err, &*httpx.Error)` and `.Problem`). `storagetest.Fake.Fail` injects such errors.

Not built (not needed for M1): `mutations` endpoint, `If-*-Version-Match`/`If-Match`/`Idempotency-Key` preconditions (the
response version headers `Instance-Version`, `Process-State-Version` are not surfaced yet), data element metadata PUT, lock,
`complete`, `readstatus`, `substatus`, process history, streaming download of large attachments (`GetData` buffers, limit 64 MiB).

## 2. Storage calls

Base = `PlatformSettings:ApiStorageEndpoint` (`…/storage/api/v1/`). **Token column**: all calls send
`Authorization: Bearer <token of the current request>` (`StorageAuthenticationMethod.CurrentUser`, .NET default). The same
`Accept: application/json, application/xml` and `Ocp-Apim-Subscription-Key: <PlatformSettings:SubscriptionKey>` are default headers
of the .NET HttpClients and are sent here too. **No .NET Storage call sends `PlatformAccessToken`** (only Register, Access
Management, Events, notifications and eFormidling clients do; the Storage `DataClient.cs:995` passes `platformAccessToken: null`
explicitly). The Go client sends it only if `Options.PlatformAccessToken` is set.

| Go method | HTTP | Query | Request body / content type | Response | .NET source |
| --- | --- | --- | --- | --- | --- |
| `CreateInstance` | `POST instances` | `appId={org}/{app}` | `Instance` template, `application/json` | `201` `Instance`; headers `Instance-Version`, `Process-State-Version`, `Location` | `InstanceClient.cs:CreateInstanceWithStorageMetadata` |
| `GetInstance` | `GET instances/{party}/{guid}` | - | - | `200` `Instance` | `InstanceClient.GetInstanceWithStorageMetadata` |
| `QueryInstances` / `ActiveInstances` | `GET instances` | `appId`, `instanceOwner.partyId`, `status.isArchived=false`, `status.isSoftDeleted=false`; then the query of `next` until it is null | - | `200` `{count,self,next,instances[]}` | `InstanceClient.GetInstances`; active query from `InstancesController.GetActiveInstances` (Api, l. 1435) |
| `DeleteInstance` | `DELETE instances/{party}/{guid}` | `hard={bool}` | - | `200` `Instance` | `InstanceClient.DeleteInstance` |
| `UpdateProcess` | `PUT instances/{id}/process` | `deleteGeneratedElements=false` | `ProcessState` | `200` `Instance` | `InstanceClient.UpdateProcess` |
| `UpdateProcessAndEvents` | `PUT instances/{id}/process/instanceandevents` | `deleteGeneratedElements=false` | `{"state":ProcessState,"events":[InstanceEvent]}`, each event gets `instanceId` | `200` `Instance` | `InstanceClient.UpdateProcessAndEventsWithStorageMetadata` |
| `UpdateDataValues` | `PUT instances/{id}/datavalues` | - | `{"values":{k:v}}` | `200` `Instance` | `InstanceClient.UpdateDataValuesWithStorageMetadata` |
| `UpdatePresentationTexts` | `PUT instances/{id}/presentationtexts` | - | `{"texts":{k:v}}` | `200` `Instance` | `InstanceClient.UpdatePresentationTextsWithStorageMetadata` |
| `CreateData` | `POST instances/{id}/data` | `dataType={t}`, optional `generatedFromTask={task}` | raw bytes; `Content-Type` = element type; `Content-Disposition: attachment; filename=…` (RFC 5987 `filename*` for non-ASCII) when a name is given | `201` `DataElement`; headers `Instance-Version`, `Process-State-Version` | `DataClient.cs` l. ~770-830 (`InsertBinaryData…`) |
| `GetData` | `GET instances/{id}/data/{dataGuid}` | - | - | `200` bytes, stored `Content-Type`, `ETag: "<blobVersionId>"` | `DataClient.GetBinaryData` |
| `ReplaceData` | `PUT instances/{id}/data/{dataGuid}` | - | raw bytes + `Content-Type` (+ `Content-Disposition`) | `200` `DataElement` (new `blobVersionId`, `size`) | `DataClient.UpdateBinaryData…` (l. ~869) |
| `DeleteData` | `DELETE instances/{id}/data/{dataGuid}` | `delay={bool}` | - | `200` `DataElement` (the .NET client only checks the status) | `DataClient.DeleteDataWithStorageMetadata` (l. 581) |

Retries (httpx defaults: 2 retries, 100 ms doubling, only transport errors/502/503/504, never after the caller's context ended):
GET and PUT are retried; `POST` (create instance/data) and `DELETE` are marked `NoRetry` because a repeat after a lost response
would create a duplicate or answer 404 for work that was done. Versioned `If-*` preconditions are the safe way to retry writes and
come with the mutations work.

Retry of `QueryInstances` pages: the `next` link carries Storage's public host name (`https://platform.local.altinn.cloud/…` in
localtest, `http://local.altinn.cloud:8000/…` for `self`), so only its query string is used against the configured base URL.
.NET passes the absolute link to `HttpClient`, which works only when that host is reachable from the pod.

## 3. Platform access token

**[run]** Verified against the real Storage: `GET instances/{id}/dataelementexists/{dataGuid}` (`[Authorize(Policy="PlatformAccess")]`,
`DataController.cs:1303`) answers 200 `true` with a token minted by `accesstoken.Generator` from the shared test certificate,
401 without the header, 401 with the last four signature characters changed.

- Header `PlatformAccessToken`. JWT, header `{"alg":"RS256","kid":"<SHA-1 of cert DER, upper hex>","typ":"JWT","x5t":"<same, base64url>"}`;
  claims `iss` = org (service owner code, e.g. `ttd`), `aud` `platform.altinn.no`, `urn:altinn:app` = app name without org, `nbf` = now-5 s,
  `exp` = now+300 s, `iat`. Same as `AccessTokenGenerator` and the platform-proxy issuer. (`mint-platform-access-token.sh` in the
  localtest repo puts the base64url value in `kid`; Storage accepts both, as it validates against the certificate it holds for any issuer in localtest.)
- Cache: .NET caches for lifetime minus 5 s; the Go generator renews 60 s before expiry (half the lifetime if that is shorter).
  `Token()` is mutex-protected; the unit test mints once for 32 concurrent callers.
- Signing key: `AccessTokenSettings:AccessTokenSigningCertificateFullPath` (the app runner sets
  `AccessTokenSettings__AccessTokenSigningCertificateFullPath=~/m0-home/data/infra/localtest-v2/certs/localtest-accesstoken.pfx`; default in the .NET
  library `accesstoken/accesstokencredentials.pfx`). The file is a password-less PKCS #12. Go's standard library has no PKCS #12 reader and
  the module may only depend on go-jose, so `ParseCredentials` reads **PEM (key + certificate) and PKCS #12 whose bags are not encrypted**
  (the localtest file is, via `encoding/asn1`; the MAC is not verified). An encrypted PKCS #12 (what production certificates are) returns
  `accesstoken.ErrEncryptedPKCS12` with the `openssl pkcs12 -nodes` hint. Under runtime version 9 the platform proxy adds the header and none of this is needed.
- .NET sends **no** token on localtest (`PlatformAccessTokenGenerator.GenerateAccessToken` returns null when `IsLocaltestPlatform()`), although localtest's
  Storage does validate one on its PlatformAccess endpoints. Nothing in M1 needs it; it is there for Register/Access Management clients later.

## 4. Instantiation without the workflow engine (item 5)

**Answer: `POST instances` takes the `process` object in the instance template. One call, as the end user, no engine, no
service owner token.** **[run]** (`TestIntegrationInstantiateInTask1`).

Evidence, from Storage source and from the stack:

- `InstancesController.Post` (**[code]** l. 355-515) authorizes only with the PDP decision `instantiate` on org/app/party, then
  `CreateInstanceFromTemplate` copies `InstanceOwner`, `Status`, `DueBefore`, `VisibleAfter`, **`Process`**, `DataValues`, `PresentationTexts` from the template
  (l. 1144-1175). It does not validate the process. `Created`, `CreatedBy`, `AppId`, `Org`, ids are set by Storage.
- `PUT instances/{id}/process` and `…/process/instanceandevents` (`ProcessController.cs`) are `[Authorize]` and then `ProcessAuthorizer.AuthorizeProcessNext`:
  the caller passes if its token's `urn:altinn:org` equals the instance's org ("the app that owns the instance is always allowed", `IsCalledByApp`);
  otherwise it is denied when the instance has **no current task**, and when it has one the PDP must permit the task type's action
  (`write` for `data`, `confirm`, `sign`/`write`, `pay`/`write`, …) on the **current** task (or `reject` for abandon). So an end user can never start a process
  on a process-less instance. **[run]** with the permit-all PDP: instance without process, `PUT process` as user -> `403`, `PUT process/instanceandevents` as user -> `403`;
  as service owner (`GET /Home/GetTestOrgToken/ttd`, claim `urn:altinn:org=ttd`) -> `200` and `currentTask.elementId == Task_1`
  (`TestIntegrationProcessEndpointNeedsTheApp`).
- What the v9 .NET app does: it sets `instanceTemplate.Process = null` (`InstancesController.cs` l. ~484), creates the instance **without** a process, stores prefill data,
  and `SubmitInitialProcessState` makes the **workflow engine** commit the process state with service owner tokens. v8 apps called `PUT …/process/instanceandevents`
  with the process start events right after creating the instance. Both need the app's service owner identity (Maskinporten, M3). Posting the process in the template avoids that
  for M1.
- Real-environment caveats: (a) Storage trusts the `process` in the POST body, so a caller that reaches Storage directly with an end-user token (the platform API is public
  through APIM) could create an instance in any task; only the instantiate PDP decision stands in the way. The .NET design (process `null`, service owner commits) does not have that
  gap. Acceptable for M1 and local development, to be replaced by the engine in M3. (b) The `instantiate` decision needs the user's token to have the right role and authentication level
  (`policy.xml`; localtest's PDP always permits, **[not verified]** against a real PDP). (c) Data creation then needs `CanWrite` (`dataType.actionRequiredToWrite`, empty in the example) and,
  for a data type with `taskIds`, a current task that is one of them (409 `task_binding_conflict` otherwise, **[code]** `DataTypeExtensions.GetTaskBindingConflict`). **The running Storage image
  drops `taskIds` from the application metadata** (`GET applications/ttd/go-form-app` has no `taskIds`), so this check cannot be observed on the stack: creating form data on a
  process-less instance returned 201 **[run]**.

What .NET sets (v9 `ProcessEngine.ProcessStart` + `ComputeNextTransition` + `ApplyExecutionContext`, **[code]** `Internal/Process/ProcessEngine.cs` l. 800-960), which the template mirrors:

| Field | Value |
| --- | --- |
| `process.started` | now (UTC) |
| `process.startEvent` | id of the start event in `process.bpmn` (`StartEvent_1` in the example) |
| `process.currentTask.flow` | `1` on the start event, then `previous + 1`: **the first task has `flow: 2`** |
| `process.currentTask.elementId` / `name` / `altinnTaskType` | task id (`Task_1`), `name` attribute of the bpmn task (`Utfylling`), `altinn:taskType` (`data`) |
| `process.currentTask.flowType` | `CompleteCurrentMoveToNext` (`AbandonCurrentMoveToNext` for reject) |
| `process.currentTask.started` | now |
| `process.status` | not set by the app; the stack never returns it (research 02 says "idle or absent") |
| events (only via `…/instanceandevents`) | `process_StartEvent` (`processInfo` = the start state, `user`, `created`), then `process_StartTask` (`processInfo` = the first task state) |

The events are not needed when the process comes in the template; **[not verified]** whether Storage derives any event from a template process (it does not in
`Post`: only `InstanceEventType.Created` is dispatched), so the instance event log has no `process_StartEvent`/`process_StartTask` entries. Nothing in the frontend path reads
them; if the inbox/history must show them, use `UpdateProcessAndEvents` with the service owner token after creation.

### 4.1 Captured exchanges **[run]** (Gunnar Skjema, user 30001, party 530001; ids are throwaway)

Create instance with process: `POST /storage/api/v1/instances?appId=ttd/go-form-app`, `Authorization: Bearer <user JWT>`, `Content-Type: application/json`

```json
{"instanceOwner":{"partyId":"530001"},
 "process":{"started":"2026-12-08T10:00:00Z","startEvent":"StartEvent_1",
  "currentTask":{"flow":2,"started":"2026-12-08T10:00:00Z","elementId":"Task_1","name":"Skjema","altinnTaskType":"data","flowType":"CompleteCurrentMoveToNext"}}}
```

`201 Created`, `Instance-Version: 1`, `Process-State-Version: 1`, `Location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/7f594f26-…`

```json
{"id":"530001/7f594f26-e3c7-4334-8683-902b338a9dcd","instanceOwner":{"partyId":"530001"},"appId":"ttd/go-form-app","org":"ttd",
 "selfLinks":{"platform":"https://platform.local.altinn.cloud/storage/api/v1/instances/530001/7f594f26-e3c7-4334-8683-902b338a9dcd"},
 "visibleAfter":"2026-12-08T14:46:04.8794209Z",
 "process":{"started":"2026-12-08T10:00:00Z","startEvent":"StartEvent_1","currentTask":{"flow":2,"started":"2026-12-08T10:00:00Z","elementId":"Task_1","name":"Skjema","altinnTaskType":"data","flowType":"CompleteCurrentMoveToNext"}},
 "status":{"isArchived":false,"isSoftDeleted":false,"isHardDeleted":false,"readStatus":"Unread"},
 "data":[],"created":"2026-12-08T14:46:04.8794209Z","createdBy":"30001","lastChanged":"2026-12-08T14:46:04.87942Z","lastChangedBy":"30001"}
```

Create form data: `POST …/instances/530001/7f594f26-…/data?dataType=skjema`, `Content-Type: application/json`, body `{"navn":"Ola"}` ->
`201`, `Instance-Version: 2`, `Process-State-Version: 1`

```json
{"id":"de09c372-b082-4aab-8d78-de26239e9c4c","instanceGuid":"7f594f26-e3c7-4334-8683-902b338a9dcd","dataType":"skjema","contentType":"application/json",
 "blobStoragePath":"ttd/go-form-app/7f594f26-…/data-elements/AaJWH1-ZdCqtWb0Jqdd5mg",
 "selfLinks":{"platform":"https://platform.local.altinn.cloud/storage/api/v1/instances/530001/7f594f26-…/data/de09c372-…"},
 "size":14,"blobVersionId":"AaJWH1-ZdCqtWb0Jqdd5mg","locked":false,"isRead":true,"tags":[],"fileScanResult":"NotApplicable","references":[],
 "created":"2026-12-08T14:47:06.3901262Z","createdBy":"30001","lastChanged":"2026-12-08T14:47:06.390126Z","lastChangedBy":"30001"}
```

`GET …/data/de09c372-…` -> `200`, `Content-Type: application/json`, `ETag: "AaJWH1-ZdCqtWb0Jqdd5mg"`, body `{"navn":"Ola"}`. `PUT` same URL with a new body -> `200` DataElement with a new `blobVersionId`
and `size`, the `ETag` follows. `DELETE …?delay=false` -> `200` DataElement without `selfLinks`/`references`; afterwards `GET data/…` is 404 and `instance.data` is `[]` (the element is marked hard deleted, filtered for end users).
The list call `GET instances?appId=…&instanceOwner.partyId=530001&status.isArchived=false&status.isSoftDeleted=false` returns `{"count":1,"self":"http://local.altinn.cloud:8000/storage/api/v1/instances?…","next":null,"instances":[…]}`.

`DELETE instances/{id}?hard=true` marks `isSoftDeleted` and `isHardDeleted` (rows stay in Storage, visible to the service owner, invisible to the active query), so test instances are "self-cleaned" in that sense only.

## 5. Models and unknown fields

- Field set and JSON names come from the OpenAPI snapshot and were checked against real responses (every property of the captured instance and data element has a field; `Extra` was empty).
- Every struct has `Extra map[string]json.RawMessage` (`json:"-"`), filled by a custom `UnmarshalJSON` with the properties that have no field (matched case-insensitively like `encoding/json`) and written back by `MarshalJSON` (known fields win).
  So read-modify-write of `Instance`, `ProcessState`, `DataElement` etc. keeps properties a newer Storage adds, at any depth (unit test `TestUnknownPropertiesSurviveReadModifyWrite`). Costs: a reflect pass per decode, and an object with `Extra` is re-emitted with sorted keys.
- Booleans and numbers that .NET always writes have no `omitempty` (`locked`, `isRead`, `size`, `isArchived`, `isSoftDeleted`, `isHardDeleted`, `canCompleteTask`, `authenticationLevel`): `DataElement.IsRead` defaults to **true** in .NET, so omitting a `false` would flip its meaning.
  `DataElement.UnmarshalJSON` defaults `IsRead` to true when the property is absent. Strings, times and maps use `omitempty`; times are `*time.Time` (Storage writes 7 fractional digits, Go parses and re-emits them).
- Enumerations are string types with constants (`ReadStatus`, `ProcessStatus`, `FileScanResult`, `ReferenceType`, `RelationType`); Storage writes enums as strings.
- `DataElement.Refs` is `[]string` (guids in .NET). `ProcessElementInfo.Flow` is `*int` (absent vs 0).

## 6. Config values for `internal/config` (integration agent)

| Needed | Env var (.NET binding name) | Notes |
| --- | --- | --- |
| Storage base URL | `PlatformSettings__ApiStorageEndpoint` | already in `Platform.Storage` |
| Subscription key | `PlatformSettings__SubscriptionKey` | **missing**; optional string, sent as `Ocp-Apim-Subscription-Key` when non-empty (a placeholder under localtest; empty is fine) |
| Platform access token certificate | `AccessTokenSettings__AccessTokenSigningCertificateFullPath` | **missing**; optional. If empty, the generator is not created. Optional extras with .NET defaults: `AccessTokenSettings__TokenLifetimeInSeconds` (300), `AccessTokenSettings__ValidFromAdjustmentSeconds` (-5), `AccessTokenSettings__AccessTokenSigningKeysFolder` (`accesstoken/`) + `AccessTokenSigningCertificateFileName` (`accesstokencredentials.pfx`) |
| org, app | from `id` of `applicationmetadata.json` (`ttd/go-form-app`) | already known to M0 code; `accesstoken.Config{Org, App}` |
| Timeout/retry | none required | defaults 30 s per attempt, 2 retries; `httpx.WithTimeout/WithRetries` if a config key is wanted |
| Workflow engine (M3) | `PlatformSettings__ApiWorkflowEngineEndpoint` | not used in M1 |

Wiring: `gen, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: creds, Org: org, App: app})`, pass `gen.Token` as `storage.Options.PlatformAccessToken` only if a Storage PlatformAccess endpoint is ever called
(the app endpoints do not need it) and `gen.Apply` as an `httpx` request hook for Register/Access Management clients.

## 7. Corrections to the research reports

1. **04 section 0.2, "Delete data … -"**: `DELETE data/{id}?delay=` answers `200` with the `DataElement`, not an empty body. `POST data` answers `201` and `PUT data` `200`, both with the `DataElement` and the version headers. `GET data` carries `ETag: "<blobVersionId>"`.
2. **04 section 0.2 "Query instances … follow `next` until empty"**: `next` is JSON `null` on the last page; the link's host is Storage's public name, not necessarily reachable (localtest: `platform.local.altinn.cloud`); use its query string only.
3. **04 section 0.2 "Presentation texts, data values"**: the bodies are `{"texts":{…}}` and `{"values":{…}}` (not shown in the table). `DELETE instances/{id}?hard=true` as an end user only marks the instance; it is not purged.
4. **04 section 0.6 / 0.2 "every request … Bearer"**: correct for Storage; but note the .NET Storage clients never send `PlatformAccessToken` (not under localtest, and not in production either, where APIM/the proxy adds it). Under localtest Storage **does** validate it on its `PlatformAccess` endpoints (`dataelementexists`, `filescanstatus`), verified with a Go-minted token.
5. **04 section 0.6 "Token format": ** `kid` is the upper-hex SHA-1 thumbprint (what .NET's `X509SecurityKey` writes), `x5t` its base64url; the localtest script uses base64url for both, and both validate there.
6. **02 section 3.2 / instantiation (lines 88-92)**: the "create instance in Storage" step happens with `process = null`; the first process state is committed afterwards by the workflow engine. Storage's `POST instances` does accept a template `process` (not mentioned), and is the only way to put an instance in `Task_1` as an end user: `PUT process` by a non-app caller is denied when the instance has no current task.
7. **02 section 3.2**: the first task is `flow: 2` (start event is flow 1); `status` is not returned by this Storage even though the interface model has it.
8. **Runbook 3**: "unverified: calling Storage with a platform access token minted from the PEM key" is now verified (section 3), with the PFX through `accesstoken.LoadCredentials`.
9. **Runbook / metadata**: this Storage image drops `taskIds` from the application metadata (`dataTypes[].taskIds` absent in `GET applications/{org}/{app}`), so v9 task binding is not enforced on the stack.

## 8. Not verified

- Authorization with a real PDP: instantiate/write/read decisions, minimum authentication level; everything here ran with the permit-all PDP. In particular that a real `instantiate` decision lets `POST` carry a `process`.
- Task-binding 409 (`taskIds`), `actionRequiredToWrite`, `maxCount`/`autoDeleteOnProcessEnd` delayed delete (`delay=true`), file scan, attachments with `Content-Disposition` for types other than JSON (the non-ASCII `filename*` form was accepted for `skjema` and stored as `søknad.json`), `generatedFromTask`, large bodies/streaming.
- Preconditions (`If-Instance-Version-Match`, …), `mutations`, locking, `complete`, substatus, read status: not implemented.
- Instance events written for a template-supplied process (none expected, see section 4); behaviour of Storage when two process updates race.
- Encrypted PKCS #12 (production certificate format) and certificates Go's `x509.ParseCertificate` rejects (the platform-proxy code has a lenient path, not ported).
- Behaviour behind APIM/the platform proxy (header injection, URL shapes); `SubscriptionKey` is only unit-tested.
- Retry behaviour against real 502/503/504 from the front door (tested with `httptest` only).

## 9. Test results

```
$ go test -race -cover ./internal/httpx/... ./internal/platform/... ./instance/...
ok  altinn.studio/app-lib-go/internal/httpx                              coverage: 90.5% of statements
ok  altinn.studio/app-lib-go/internal/platform/accesstoken               coverage: 81.4% of statements
ok  altinn.studio/app-lib-go/internal/platform/storage                   coverage: 86.8% of statements
ok  altinn.studio/app-lib-go/internal/platform/storage/storagetest       coverage: 81.9% of statements
ok  altinn.studio/app-lib-go/instance                                    coverage: 78.9% of statements

$ go test -tags integration -count=1 -v -run Integration ./internal/platform/storage
--- PASS: TestIntegrationContract                 (user token; create in Task_1, data CRUD, active list, values/texts, delete)
--- PASS: TestIntegrationContractAsServiceOwner   (same contract, service owner token)
--- PASS: TestIntegrationInstantiateInTask1
--- PASS: TestIntegrationProcessEndpointNeedsTheApp
--- PASS: TestIntegrationFileName
--- PASS: TestIntegrationPlatformAccessToken
PASS  ok  altinn.studio/app-lib-go/internal/platform/storage
```

The integration tests need `scripts/run-example.sh` (registers `ttd/go-form-app`), read the cert from `AccessTokenSettings__AccessTokenSigningCertificateFullPath`
or `~/m0-home/data/infra/localtest-v2/certs/localtest-accesstoken.pfx`, and mark their instances hard deleted afterwards.
`internal/platform/accesstoken/testdata/` holds copies of the (non-secret) localtest certificate files, plus `encrypted.pfx`, the same key exported with a password.
