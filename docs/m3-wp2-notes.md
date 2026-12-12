# M3 WP2: engine client, callback token, signed state, app codes

Built 2026-12-12 for [`design/process.md`](../design/process.md) section 8, WP2. Packages
`internal/platform/workflowengine` and `internal/workflow`.

## Exported API as built

Where nothing is said, the signature and type are as in the design.

`internal/platform/workflowengine`

| Item | As built | Differs from the design |
| --- | --- | --- |
| `Options`, `New`, `Client` | as designed | `Options.HTTP` is applied after the client's own options (16 MiB body limit), so a caller can override them |
| `AppContext` | adds `Actor json.RawMessage` (`actor,omitempty`) | the captured enqueue has `context.actor`; nil leaves it out |
| `EnqueueRequest` | as designed; adds method `CommandKeys() []string` | `CommandKeys` is the token's `commands` claim for that enqueue (distinct app command keys, sorted ordinally) |
| `Workflow` | adds `Mailbox json.RawMessage` (`mailbox`, written as `null`) | the captured body has `mailbox: null` |
| `Step` | adds `RetryStrategy json.RawMessage` (`retryStrategy`, written as `null`) | the captured body has `retryStrategy: null` |
| `Command.Data` | named type `CommandData{CommandKey, Payload}` instead of an anonymous struct | assignable both ways; helper `AppCommand(key, payload) Command`; constant `CommandTypeApp` |
| `Enqueued.Workflows` | named type `[]EnqueuedWorkflow{Ref, DatabaseID, Namespace}` | same fields |
| `Collection` | JSON tags; adds `CreatedAt`, `UpdatedAt` | the engine sends them |
| `Head` | as designed | |
| `WorkflowStatus` | the whole `WorkflowStatusResponse`: `DatabaseID, CollectionKey, OperationID, IdempotencyKey, Namespace, CreatedAt, UpdatedAt, ExecutionStartedAt, StartAt, BackoffUntil, Labels, OverallStatus, Dependencies, Dependents, Links (map id → status), InitialState, IsHead, Role, Steps []StepStatus` | design left it open |
| `StepStatus`, `ErrorEntry` | new: `DatabaseID, OperationID, ProcessingOrder, UpdatedAt, ExecutionStartedAt, Labels, Command{Type}, Status, RetryCount, FirstFailedAt, DeferCount, FirstDeferredAt, LastDeferReason, StateOut, RetryStrategy, ErrorHistory[{Timestamp, Message, HTTPStatusCode, WasRetryable}]` | |
| `ListQuery` | new: `CollectionKey, Labels map[string]string (label=k:v), Statuses []string, Role, PageSize int, IncludeState bool` | design left it open. `IncludeState` false sends `includeState=false` (the engine's default is true: with states one page was 53–84 KB in the capture) |
| `ListWorkflows` | follows `nextCursor` through every page (max 100 pages), 204 → empty | as .NET |
| `Workflow(id)` | sends `includeState=false`; nil, nil on 404 | |
| `Resume` | `error`; 404 and 409 are `*httpx.Error`; not retried | |
| `Cancel(ctx, org, app, id) error` | **new**: `POST workflows/{id}/cancel`, for the integration test and operators | |
| `Follow` | **not built** (optional in M3; WP4 polls `Collection`). httpx buffers bodies, so SSE needs its own `http.Client`; adding it later needs an `Options` field for it | |
| `ErrIdempotencyConflict`, `ErrBackpressure` | as designed; the error also unwraps to the `*httpx.Error` (`httpx.StatusOf` works) | |
| Status constants `StatusEnqueued … StatusHeld`, `Active(status) bool` | new: `Active` = Enqueued, Processing, Requeued, Waiting, Held (the engine's "not settled") | |
| `TimeSpan(d) string` | new: .NET constant format, `"00:10:00"`, `"1.00:00:00"` | |
| `CallbackRequest`, `CallbackResponse`, `Defer` | **new**: the callback wire types (engine → app body; app's 200 body), for WP5 | not in the design's WP2 list |
| `API` interface, `Fake`, `NewFake` | **new**: `*Client` and `*Fake` implement `API`. `Fake` keeps the engine's idempotency rule (same key + fingerprint → original ids, `Replayed`; other fingerprint → `ErrIdempotencyConflict`; fingerprint leaves out context, state and labels), records `Enqueues`, `Resumed`, `Canceled`, serves `Collections` and `Workflows` maps, and calls `OnEnqueue` so a test can drive heads | |

`internal/workflow`

| Item | As built | Differs from the design |
| --- | --- | --- |
| `AppCode`, `Codes`, `StaticCodes` | as designed | |
| `LoadCodes(dir, file) (Codes, error)` | returns a `*FileCodes` (exported) with `Reload() error` and `ReloadError() error` | the file is reread at most once a second on use (no goroutine, no watcher); content compared byte for byte, so a Kubernetes `..data` symlink swap is seen |
| `ErrNoSigningCode` | new: `Signing` when every code has expired | |
| `Actor`, `ActorFrom`, `PlatformUser` | as designed; `ErrActorForbidden` for an organisation token without `urn:altinn:org` | `ActorFrom` cannot fill `NationalIdentityNumber` (not in the token; .NET reads the profile): **the caller sets it**. An empty language becomes `nb`; for a user the caller passes the profile language when the request has none. System users: `internal/auth` has no such principal kind yet |
| `MintToken`, `TokenClaims`, `ValidateToken`, `ErrUnauthorized` | as designed | `MintToken` refuses an empty command list |
| `FormData`, `State` | `State` adds `Mailboxes json.RawMessage` (`mailboxes`, written as `null`) | shape of .NET's payload |
| `Seal`, `Open`, `ErrInvalidState` | as designed | |

## Deviations from the design, and why

1. **No go-jose for the token.** go-jose v4 refuses HMAC keys shorter than 32 bytes
   (`go-jose/v4@v4.1.9/symmetric.go:507-511`); .NET and studioctl allow 16. The JWT is built and checked with the
   standard library (`crypto/hmac`, strict unpadded base64url, `hmac.Equal`).
2. **Header check.** `alg` must be exactly `HS256`; `typ`, if present, exactly `JWT`; a `crit` header is refused.
   Any other header member is ignored. `exp` and `nbf` must be JSON numbers (a string is refused; .NET's handler
   would also refuse it).
3. **App codes file.** Also refused at load: a code with an empty `Id` (.NET does not check; an empty `secret_id`
   would otherwise match it). Dates must be RFC 3339 (.NET configuration binding is more lenient). A changed file
   that fails validation is **not taken**: the codes read last stay in use and `ReloadError` says why. In .NET the
   same reload makes `IOptionsMonitor.CurrentValue` throw on every use (see oddities below); keeping the last good
   set means a rotation that removes a compromised code and is broken at the same time keeps the old code alive
   until the file is fixed.
4. **The namespace path segment.** `httpx` refuses `%` in a request path and `JoinPath` would re-escape it, so the
   client builds `{org}/{app}/…` as two segments and a request hook rewrites the URL's `RawPath` to
   `{org}%2F{app}/…`. Org and app may not contain `/`, `%` or `\`; collection keys also not `?` or `#`; workflow
   ids must be GUIDs, all checked before a request is made.
5. **Retries.** Enqueue is marked idempotent for `httpx` (transport errors, 502, 503, 504 are retried with the
   same key, which joins the first attempt's workflows). `Resume` is not retried (a second resume is a 409).
   `Cancel` is (the engine answers 200 for a repeated cancel).
6. **State instance check** is case-insensitive on the whole `{party}/{guid}`, as .NET (`OrdinalIgnoreCase`). The
   token's `jti` is compared exactly with the lower-cased route guid, as .NET compares it with `Guid.ToString()`.

## Verified against the capture (`docs/m3-reference`, tests read `raw/proxy-logs.jsonl.gz` and `engine-records/`)

- Every captured enqueue body (instantiate, acquire, primary, continuation) decodes into `EnqueueRequest` with
  unknown fields refused, and re-marshals to the same JSON value: the Go types have exactly .NET's field set.
  Every captured 201 answer decodes into `Enqueued`.
- `EnqueueRequest.CommandKeys()` equals the `commands` claim of the token .NET minted for each captured enqueue.
- The acquire enqueue of A-12 (seq 605), built field by field with the Go types, marshals to the captured JSON
  value (token and state taken over from the capture).
- Every captured `GET collections/{guid}` answer and every `engine-records/*-collection.json` decodes into
  `Collection` with unknown fields refused; every `engine-records/*-workflows.json` and every list answer the log
  kept whole decodes into the list page of `WorkflowStatus` with unknown fields refused.
- Every captured callback body decodes into `CallbackRequest` with unknown fields refused, except
  `earlierAttemptUnsettled` (newer engine, ignored as the design says); every app answer decodes into
  `CallbackResponse` and re-marshals to the same JSON value.
- **The state HMAC is byte-compatible with .NET**: the 157 sealed states in captured callback requests (their
  `signature` is not redacted) verify with the localtest code; with another code they do not. They do not *open*:
  .NET's instance is PascalCase with numeric enums (`"ReadStatus":2`), which `instance.Instance` cannot read (D3).
- **The token**: the captured tokens' signatures are redacted. The header and claims of every captured callback
  token, re-signed with the localtest code, are **refused** as they are (preview.15 has `actor_sha256` and no
  `actor`), and **accepted** for their own instance and each of their commands at their `iat` once the source's
  `actor` claim (the captured `context.actor`) is added; a command outside the claim is refused.

## Verified against the live engine (`go test -tags integration ./internal/platform/workflowengine`)

Against `runtime-workflow-engine-app:tt02` in the running localtest stack, namespace `ttd/go-wp2-probe` (no app):
enqueue (201) of a one-step workflow with headers and `%2F` namespace; the same key with another callback token
joins it (200, `Replayed`); the same key with another `operationId` is `ErrIdempotencyConflict`; `Collection` shows
the head active with its labels; unknown collection → nil; `ListWorkflows` by collection key without state, and
with `IncludeState` returning the enqueued state; an unknown key → empty (204); `Workflow` by id and an unknown
id → nil; `Cancel` → head `Canceled`; `Resume` of the canceled workflow; `Cancel` again → `Canceled`. The
workflow's callbacks hit the front door, which answers 404 without the marker, so it retries until cancelled.

## Not verified

- A callback from the engine carrying a token minted by `MintToken` and validated by `ValidateToken` end to end
  (needs WP5's route).
- The engine's 400 and 429 answers (400 seen only in source, 429 needs 500 000 active workflows); covered with
  `httptest` only.
- `Resume` with `cascade=true` on a real `DependencyFailed` chain.
- The SSE stream (`Follow` not built).
- Whether the engine limits the size of `state` (design 2.7: unverified).
- File reload under a real Kubernetes secret mount (tested with a `..data` symlink swap in a temp directory).
- Fuzzing: `FuzzValidateToken`, `FuzzOpen` (30 s each, about 2.4 M executions each) and `FuzzParseCodes` (15 s)
  found nothing; the seeds run in every `go test`.

## For docs/dotnet-oddities.md

1. **A code rotation can fail callbacks permanently across replicas.** The signing code is the first unexpired one
   in file order; `IssuedAt` is never read (`Altinn.App.Core/Internal/WorkflowEngine/Authentication/WorkflowCallbackSecretProvider.cs:31-45`).
   Replicas see a rotated, polled secret file at different times. A token minted by a pod that already has the new
   code, whose callback lands on a pod that does not, fails `secret_id` lookup → 401
   (`WorkflowCallbackTokenValidator.cs:89-99`), and the engine treats a 401 as permanent
   (`workflow-engine-app/src/WorkflowEngine.App/Commands/AppCommand/AppCommand.cs:218-224`). Only a rotation that
   adds the new code below the old one first, and moves it up later, is safe; nothing in the code says so. Go
   behaves the same (file order, `IssuedAt` unused).
2. **A broken rotated app codes file breaks every mint and every callback with an exception, not a 401.** The
   validator is registered as `IValidateOptions<AppCodesSettings>` with `ValidateOnStart`
   (`Internal/WorkflowEngine/DependencyInjection/ServiceCollectionExtensions.cs:45-47`) and the options reload on
   change (`Internal/ProvisionedSecrets/ProvisionedSecrets.cs`, `reloadOnChange: true`). After a reload that fails
   validation, `IOptionsMonitor.CurrentValue` throws `OptionsValidationException`, which the token validator
   (`WorkflowCallbackTokenValidator.cs:67`) and the state signer (`WorkflowStateSigner.cs:83`) do not catch (they
   catch `WorkflowCallbackSecretNotFoundException` only), so callbacks answer 500 (retried for a day) and
   `process/next` fails at enqueue. [code, not run] Go keeps the last valid codes and reports the reload error.
3. **`ListWorkflows` reads every workflow with its full state.** `BuildListWorkflowsUrl` never sends
   `includeState` (`Internal/WorkflowEngine/Http/WorkflowEngineClient.cs:415-450`), and the engine defaults it to
   true (`workflow-engine/src/WorkflowEngine.Core/Endpoints/EngineEndpoints.cs:550`), so every
   `GET workflows?collectionKey=` after a `process/next` carries the `initialState` of every workflow and the
   `stateOut` of every step of the instance's whole history: 18 KB after instantiation, 53 KB and 84 KB later in
   the capture (raw log seq 37, 117, 156), growing with every transition. The app reads only statuses. Go sends
   `includeState=false`.
4. **The token and the state share one key without domain separation.** Both are HMAC-SHA256 under the raw code
   bytes (`WorkflowCallbackTokenGenerator.cs:48`, `WorkflowStateSigner.cs:132-135`: the callback-state domain has
   no tag "so old state blobs still verify"). A JWT signing input (`base64url.base64url`) can never parse as a
   state payload (JSON), and the reverse, so it is not exploitable today; it is the separation the mailbox domain
   already has. Go does the same, for compatibility of shape.
