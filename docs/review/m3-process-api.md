# Review: M3 process API and workflow engine callbacks

Written 2026-12-12. Scope: `internal/api` `process.go`, `process_wait.go`, `process_status.go`, `callbacks.go`,
`callback_commands.go`, `unitofwork.go`, `pdftask.go`, `autocreate.go`, the M3 changes in `api.go`, `instances*.go`,
`validation.go`, and the wiring in `app/app.go` and `internal/config/config.go`, against `design/process.md`,
`design/authorization.md` and the .NET source at `src/App/backend/src/`. The deviations listed in
`docs/m3-wp45-notes.md` section 3 and the gaps in section 5 are not repeated here.

Every finding below was reproduced: with a handler test in `internal/api` on the existing harness (written, run and
deleted), or live against the localtest stack and the example app (`ttd/go-form-app`) on instances created for the
probe and hard deleted afterwards.

## Findings

| Id | Severity | Where | What happens | How verified | Suggested fix |
| --- | --- | --- | --- | --- | --- |
| PA-1 | medium | `internal/api/process.go:202-205,259`, `internal/workflow/token.go:19,93` | `language` of `PUT process/next` goes unchecked into the actor, and the actor goes into the callback token. A token over 8 KiB fails `ValidateToken` ("missing or oversized token"), so every callback of that enqueue answers 401, which the engine treats as permanent. `PUT …/process/next?language=<1300 × "<">` (JSON-escaped to `<` twice in the token claims) → 500 `stepFailed` on `AcquireProcessingStatus` ("AppCommand failed with client error Unauthorized"). Storage stays `idle`, but the instance cannot be moved again. A second `process/next` with `language=nb` reuses the acquire key `process-next-operation-{guid}-{version}`, so the engine hands back the failed workflow (500 again). After a PATCH (new version), the new acquire depends on the failed head and becomes `DependencyFailed` (409 `resumeRequired`). `process/resume` reruns the failed acquire with the oversized token it was enqueued with (500 again). Any user who may submit the instance can disable it for good with one request. Only work in the engine's database gets it out | live, instance `fe98a64e…`: the sequence above step by step, with the engine records (`Failed` acquire at version 4, `DependencyFailed` acquire at version 5); then hard deleted | Bound `language` at the request (for example, at most 16 characters matching `[A-Za-z-]`; anything else is treated as unset) before it reaches the actor, and make `MintToken` refuse a token that `ValidateToken` would reject. See also the .NET oddity 1 below, which makes any permanent acquire failure this final |
| PA-2 | medium (latent: outside localtest the process routes answer 501 today) | `internal/api/process.go:458-461` (`permits`), `app/app.go:334-340`, `internal/config/config.go:80-82` | Without `PlatformSettings__ApiAuthorizationEndpoint` the action check of `process/next` and `process/resume` lets everything through, and nothing reports it at startup. All writes of the transition are made with the service owner's token, so Storage never sees the user's action either (D4). The user's token reaches Storage only in reads. So any user who may read an instance can submit it, confirm it or reject it. `processReady` requires the engine, the codes and the org token, but not the authorizer | handler test with `Authorizer: nil`: `process/next` (Task_1 → Task_2) and `{"action":"reject"}` (→ Task_1, flow 4) both 200. The user-token Storage calls in the two requests were only `GetInstanceVersioned`, `GetData` and `GetInstance`, with 0 PDP requests | Make the authorizer part of `processReady` (501 without it, as for the engine), or refuse to start when the engine is configured and the PDP is not. Keep "assume permitted" for the display flags only |
| PA-3 | low | `internal/api/unitofwork.go:168-171,216-221`, `callbacks.go:134-137` | With application-level `autoDeleteOnProcessEnd`, the `ReleaseProcessingStatus` that hard-deletes the instance can be delivered again, for example when its first answer was lost (design 2.9 rule 1). The retry's `Mutate` then gets 404 from Storage, and `classifySave` treats it as retryable. The callback answers 500, and the engine retries the step for a day before failing it. Because of that 404, the replay branch in `reread` (`404 && hardDelete` → done) is never reached | handler test with the driver's `Twice` on that release: first attempt 200, second attempt 500 `Callback Failed` (ops `[Mutate]`) | In `Save`, when `u.hardDelete` is staged and `Mutate` answers 404, return the incoming state as saved, as `reread` already intends |

## Checked and found sound

Callback route (`callbacks.go`, `internal/workflow`):

- Nothing is done before the token is checked except the 503 for an unconfigured app and the 404 for a route that
  does not name this app or a well-formed party and GUID. The body is read only after `ValidateToken`. Live: no token,
  a user bearer, a service owner bearer → 401; a 40 MB body without a token → 401 in 4 ms; another app's path → 404.
- Token: HS256 only, `crit` refused, constant-time MAC, `secret_id` lookup with the 5-minute expiry grace, `exp`
  required, `jti` = route GUID, exact match on the command key in `commands`. The auth middleware's validator refuses
  HMAC and rate-limits key refetches, so callback bearers cannot make it fetch keys over and over.
- State: MAC checked before parsing, instance id = route `{party}/{guid}` (case-insensitive), and `appId` = this app.
  A token for instance A, or a state for A, cannot be used on B. A state cannot be passed off as a token, or the other
  way round (different MAC inputs and formats).
- CSRF: the route is not exempt. A cookie-authenticated POST without the XSRF pair gets 400 before the handler (live),
  and with the pair it still needs a callback token. Neither the token nor the state is written to a log or put into an
  answer (`TestCallbackRefusals`). Error bodies to the engine carry the command's error text, never the state.
- Replays: a repeated step reuses the step id as `Idempotency-Key`, and `replayed: true` re-reads the instance as the
  service owner (first attempt wins). A step delivered after a later step meets the version fences (412 → 422). A step
  with nothing staged makes no Storage call. Steps are deterministic: they are stamped with
  `executionReferenceTime` and the token's actor. The dependent enqueue key is derived from the workflow id, and on a
  409 it accepts only a workflow with the same key, source task and flow, and a dependency on this workflow.
- Acquire: version and status fences, superseded on 412 / `process_status_conflict`, the blob-version check, and
  `Collection-Key` = the instance GUID. These match `ProcessingStatusAcquirer.cs:47-172`. The transition payload is not
  bound to the state, and .NET does not bind it either. That only matters to someone who already holds engine-side
  secrets.
- PDF task: only for a `pdf` service task with item index 0. The page URL is built from the state's instance id and
  config, and `lang` is query-escaped. The file name is quoted and RFC 5987-encoded in the multipart header
  (`storage/mutation.go:267-298`), so form-data text variables cannot inject headers.

User routes (`process.go`, `process_status.go`, `instances_common.go`):

- `process/next`, `process/resume`, `GET process` and `process/history` all start with the Storage read with the
  user's token. A party, GUID or app that does not match the fetched instance is 404. Only the 64 KiB body and the
  `returnInstance` parse come first, and they have no effects.
- The action check (D4) comes before the status gate, validation, the profile read, the org-token reads and the
  enqueue. Unknown actions, `reject` where the task does not list it, and `confirm` on a data task are 403 without the
  PDP. A denied action does not fall through to the allowed set, as in `ProcessEngineAuthorizer.cs:61-90`.
- An ended or not-started instance, or one without a task type, is 409. A `processing` instance gets 409
  `retrying`/`resumeRequired`/`instance-processing`. An idle service task is 409 unless `reject` is listed. Validation
  runs as the user with every validator, and only `reject` skips it.
- A PATCH between the read and the acquire bumps `Instance-Version` (Storage `updatedataelement.sql:111-113`,
  `insertdataelement.sql:67`), so the acquire 412s and the request answers `instanceChanged`. Validated data therefore
  cannot be swapped before the acquire. Double submit: the same transition joins one workflow, and a different one is
  409 `concurrentTransition` (`TestProcessNextDoubleSubmit`).
- The service owner token in the request is used only for the gateway reads and the callback state. Neither result
  reaches the user. App validators get the user's context. No app hook runs in a callback, and calculations at task
  start are the app's expression files.
- Hidden-data removal and auto-create act on the state's instance: the task being left (before the commit) or the task
  entered (after it), and only elements of that task's data types (plus, for hidden data, what the task's layouts
  bind, as .NET).
- Engine down: enqueue fails → 500 with nothing changed, and Storage stays idle. Timeout → 504 with the state when it
  was committed. The instance stays `processing` only while a workflow owns it, and a failed workflow can be resumed.
  PA-1 is the exception.
- Gateways: only a JSON `true` holds (`expr.Value.AsBool`). An evaluation error is 500 "Could not prepare the next
  process transition." with nothing enqueued. Gateway-to-gateway cycles are refused (`navigate.go:90-92`), and the
  default flow is taken only when no other flow is valid.

## For docs/dotnet-oddities.md

1. **A permanently failed acquire blocks the instance for good.** The acquire workflow uses the default
   `DependsOnHeads = true` (`Internal/WorkflowEngine/Models/Engine/WorkflowRequest.cs:64`, built at
   `Internal/WorkflowEngine/ProcessNextRequestFactory.cs:185-193`), and its key is per instance version. After a
   permanent failure before the commit, Storage is still `idle`. A new `process/next` from the same version gets the
   failed workflow back. From a newer version, its acquire is `DependencyFailed` on the failed head. A resume reruns
   the same step with the same token, payload and state. Go mirrors this; PA-1 is one way to trigger it.
2. **The release that hard-deletes is not idempotent.** A repeated `ReleaseProcessingStatus` after the hard delete
   gets 404, which `InstanceDataUnitOfWork.cs:880-884` does not handle (it maps only 412), so the callback fails as
   retryable. Go has the same behaviour (PA-3).
3. **The engine's read API hands out the sealed state.** `GET {ns}/workflows?collectionKey=` and `GET {ns}/workflows/{id}`
   return `initialState`, the signed callback state with every form data document of the instance, without
   authentication (seen on the localtest engine). In clusters only the NetworkPolicy protects it. The callback token
   is not returned.

## Fixes

Made 2026-12-12, each with a regression test that failed before the change and passes after it.

- **PA-1.** `process/next` answers 400 (`errors.language`) when `language`, or `lang` when `language` is empty, is
  not 2 to 16 ASCII letters and hyphens starting with a letter (`validLanguage`, `internal/api/process.go`). The check
  comes before the Storage read, so nothing is read or enqueued. `process/next` is the only route whose language
  reaches the callback token or state: `process/resume` takes none, and the callbacks reuse the actor of the token.
  The only other language check in `internal/api` (`GET texts/{language}`, exactly two characters) is .NET's and too
  narrow for `nb-NO`, so it was left alone. `workflow.MintToken` (`internal/workflow/token.go`) now refuses a token
  over `maxTokenSize`, so a too-large actor from any source (for example a profile language) fails the user's request
  with 500 before the enqueue, not every callback with 401. Tests: `TestProcessNextLanguage`
  (`internal/api/process_test.go`), the `oversized` case of `TestMintTokenRefuses`
  (`internal/workflow/token_test.go`).
- **PA-2.** The PDP is part of `processReady`: without an Authorizer, `process/next` and `process/resume` answer 501
  ("authorization (PDP) is not configured in this runtime."), as they do without the engine or the service owner
  token. `permits` refuses instead of permitting when it has no PDP, as a second guard. `GET process` and the task
  flags still assume every action is permitted without a PDP. `app/app.go` logs a warning at startup when the engine
  is configured and `PlatformSettings__ApiAuthorizationEndpoint` is not. The app still starts, as for the missing
  codes and service owner token. Doc comments in `internal/api/api.go` and `internal/config/config.go` updated.
  Tests: `TestProcessRoutesNeedAuthorizer` (`internal/api/process_test.go`, harness option `noAuthorizer` in
  `process_helpers_test.go`), `TestNewWarnsWithoutAuthorizer` (`app/app_test.go`).
- **PA-3.** `unitOfWork.Save` (`internal/api/unitofwork.go`) returns the incoming state as saved when a hard delete is
  staged and `Mutate` answers 404, as `reread` already does for a replayed mutation. The replayed release answers 200
  with one Storage call. Test: the `application, release replayed` case of `TestProcessEndDeletes`
  (`internal/api/process_commands_test.go`).

The behaviour changes and defaults are listed in `docs/to-discuss.md`. The three items under "For
docs/dotnet-oddities.md" are not in that file yet.
