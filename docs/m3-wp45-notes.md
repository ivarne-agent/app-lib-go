# M3 WP4 and WP5: the process API, the callbacks and the commands

Written 2026-12-12 for [`design/process.md`](../design/process.md) section 8, WP4 and WP5, built together. Claims are
marked **[stack]** (run against the localtest-v2 stack: real Storage and workflow engine, emulated PDF and PDP),
**[capture]** (compared with `docs/m3-reference`), **[fake]** (handler tests with `storagetest.Fake`,
`workflowengine.Fake` and fake org token, PDF and PDP), **[code]** or **[not verified]**.

## 1. What was built

| File | What |
| --- | --- |
| `internal/api/process.go` | routes; `PUT process/next` (1.3), `POST process/resume` (2.9 rule 8), `GET process`, `GET process/history`; action check (D4); status gate; validation gate; gateway conditions as the service owner (5.3); the callback state; enqueue of a workflow with a token minted for its commands; `NewProcessModel` (startup checks of 5.2) |
| `internal/api/process_wait.go` | the wait for a chain: polls `GET collections/{guid}` (25 ms doubling to 250 ms, 100 s budget) and decides each snapshot by the table of 2.4; `ScopeToCurrentChain`, `HasCommittedProcessState`, `BuildWorkflowFailure`; the 500/504 failure body |
| `internal/api/process_status.go` | `process.workflow` of `enriched`, `GET process` and the `process/next` answer (`ResolveWorkflowTaskStatus`, 5 s budget); `elementType` and `processTasks` from the BPMN model |
| `internal/api/callbacks.go` | `POST /{org}/{app}/instances/{p}/{g}/workflow-engine-callbacks/{commandKey}` (2.5); `AcquireProcessingStatus` (stamp, idle → processing, enqueue the primary); the dependent enqueue with the 409 rule; the transition after a service task |
| `internal/api/callback_commands.go` | `CommonTaskFinalization`, `CommitProcessState`, `CleanupGeneratedFromTask`, `CommonTaskInitialization`, `DeleteDataOnProcessEnd`, `ConfirmCompleteOnProcessEnd`, `ReleaseProcessingStatus` |
| `internal/api/pdftask.go` | `ExecuteServiceTask` for the `pdf` task: page URL, generator call with the service owner cookie, file name, the staged `ref-data-as-pdf` |
| `internal/api/unitofwork.go` | the staging area of one callback, saved with one `Mutate` (step id as `Idempotency-Key`, both version fences), replay handling, error classification |
| `internal/api/autocreate.go` | `autoCreatePlan` (decide and build, no I/O) shared by instantiation (saves with the user's token) and `CommonTaskInitialization` (stages) |
| `internal/api/instances_permissions.go` | the task flags and actions from the PDP (`AuthorizeActions`) when an authorizer is configured |
| `internal/api/api.go`, `stubs.go`, `instances.go` (`handleEnriched`), `instances_wire.go`, `instances_common.go` (`loadInstanceVersioned`), `validation.go` (`evalData.action` for `["gatewayAction"]`) | wiring |
| `internal/config/config.go` | `AppSettings__RemoveHiddenData`, `RUNTIME_APP_SECRETS_DIR`, `RUNTIME_APP_SECRETS_APPCODES_FILENAME`, `PlatformSettings__ApiPdf2Endpoint`, `PlatformSettings__ApiAuthorizationEndpoint`, `GeneralSettings__ExternalAppBaseUrl` (+ `FormattedExternalAppBaseURL`) |
| `internal/appfiles/model.go` | `appLogic.autoDeleteOnProcessEnd`, application `autoDeleteOnProcessEnd`, `onProcessEnd.confirm` (three getters; not in the design's file list, needed by the process end commands) |
| `app/app.go` | the clients: engine, app codes (start fails when the variables are set and the file is unusable), localtest service owner token, PDF (5 min timeout), PDP; `NewProcessModel` (start fails on a process that fails the checks) |
| `scripts/smoke-m3.sh` | the end-to-end checks (section 4) |

## 2. Routes and status codes

`PUT {org}/{app}/instances/{p}/{g}/process/next?language|lang&returnInstance`, empty body or `{"action", "actionOnBehalfOf"}`:

| Status | When | Body |
| --- | --- | --- |
| 200 | settled and moved | enriched instance (`returnInstance=true`) or the enriched process state |
| 202 | every active workflow of the chain is `Waiting`/`Held` and the state is committed | same |
| 400 | body not JSON, `returnInstance` not a bool | validation problem |
| 403 | the action check fails (incl. an action neither in the task type's set nor declared, Q10) | `{"title":"Unauthorized","status":403,"detail":"User is not authorized to perform process next. Task ID: … Task type: … Action: …."}` |
| 404 | instance not found or not under the path's party/app | as every instance route |
| 409 | no process / ended / not started / no task type | `{"status":409,"detail":"Process is ended.","validationIssues":null}` (C-09 shape) |
| 409 | status not idle: engine active / failed / idle | `processNextState: "retrying"` / `"resumeRequired"` / `type: instance-processing` |
| 409 | validation errors | `{"title":"Validation failed for task","status":409,"detail":"N validation errors found for task T","validationIssues":[…all issues…]}` (C-03 shape) |
| 409 | engine 409 on the acquire key | `processNextState: "concurrentTransition"` |
| 409 | settled but the task and flow did not change (superseded acquire) | `processNextState: "instanceChanged"` |
| 409 | idle in a service task | Go only, see deviations |
| 409 | the chain failed with `dependencyFailed` | `resumeRequired` |
| 500 / 504 | a step failed / the wait timed out | `{"title":"Something went wrong while moving to the next task.","status":…,"detail":…,"workflowFailure":{…},"processStateChanged":true,"processState":{…}}` |
| 500 | gateway or transition error | `{"title":"The process could not move on from the current task.","status":500,"detail":"Could not prepare the next process transition."}` |
| 501 | no Storage, no process model, or no engine/app codes/org token | problem |

`POST …/process/resume`: 200/202 with the process state; 403; 409 ended etc., `retrying`, `"Task does not need to be resumed."`; 500/504 failure body titled "Something went wrong while resuming the current task.". `GET …/process`: 200 enriched process state (`includeWorkflowStatus=false` leaves `workflow` out). `GET …/process/history`: Storage's body as is.

`POST …/workflow-engine-callbacks/{commandKey}` (no CSRF exemption; the engine never sends a cookie):

| Status | When |
| --- | --- |
| 503 empty | the app has no engine, codes, org token or process model (retried) |
| 404 empty | route org/app is not this app, party not a positive number, guid not a GUID |
| 401 empty | token missing, bad signature, expired code, `jti` ≠ route guid, command not in `commands` (checked before the body is read) |
| 413 / 400 + marker | body over 33 MiB / not JSON, `commandKey` ≠ route, `stepId`/`workflowId` not GUIDs, no `executionReferenceTime` |
| 422 + marker | state missing ("Missing State"); state signature bad, for another instance or another app ("Invalid State"); invalid payload; a command's permanent failure; a save Storage refuses for good (400, 409, 412, 422) |
| 404 + marker | a key the token lists that this runtime does not implement |
| 500 | a retryable failure: org token, Storage 403/404/5xx/transport, PDF generator, engine enqueue, a panic in a command |
| 200 | `{"state":…,"defer":null}`; the incoming state when nothing was staged or the acquire was superseded |

## 3. Deviations from the design, and decisions

1. **Unlisted `reject` (Q3) and unknown actions (Q10).** An action that is neither in the task type's set nor declared on
   the task is 403 before the PDP is asked. `read` and `write` count as declared on every task (the task's action
   list shows them), so `{"action":"write"}` on a confirmation task behaves as in .NET (falls through to `confirm`).
   An unlisted `reject` is such an action and therefore 403, where the design's Q3 default says "validates and
   completes the task": Q10 decides it, and it removes the case where `["gatewayAction"]` is `"reject"` although the
   task is not abandoned. Consequence: capture C-06 (`{"action":"foo"}` on an invalid Task_1) is 403 in Go, 409 in .NET.
2. **Idle in a service task**: .NET starts the task again (the v8 restart path); Go answers 409 "Service task restart is
   not supported." (design 7: "never").
3. **`GatewayCondition`** uses `layout.State.NewContext(nil, id).Evaluate(cond, nil)` (the design named
   `state.Evaluate`, which does not exist).
4. **The process model** is built by `app.New` (start refused) and, when `Deps.Process` is nil, by `api.New`, which
   only logs a failure and disables the process routes (some M1 tests use processes that fail the M3 checks).
5. **`pdfLayout` tri-state** (WP1 note): `NewProcessModel` reports a `pdfLayoutName` without its layout itself, with
   .NET's text.
6. **The acquire's form data check** (blob versions changed under the captured state) answers 422 permanent; .NET
   throws (500, retried for a day with the same result).
7. **Replay**: on `replayed: true` (or a response without versions) the unit of work reads the instance and every form
   data element again as the service owner and seals that, instead of what it computed (first attempt wins).
8. **The callback state's form data**: every form data element, read as the service owner in the request, written as
   the completed document (`formdata` JSON, every schema property). `CommonTaskFinalization` diffs against those bytes.
9. **No row ids on auto-created documents in a callback** (.NET `GetDataElementChanges(initializeAltinnRowId: false)`);
   instantiation keeps adding them as before.
10. **Calculations on documents created at task start** run with the documents as temporary elements
    (`pending-N`) of a copy of the instance.
11. **Enriched with the engine down** answers 500 (as .NET's enricher throws); `GET process` too.
12. **`context.actor`** is sent in the enqueue (as preview.15 does) besides the actor in the token (as the source does).
13. **Callback answers for an unconfigured app** are 503 (retried), not a .NET answer (.NET cannot run without them).
14. **The PDP is called for the task flags** whenever `PlatformSettings__ApiAuthorizationEndpoint` is set, which
    `run-example.sh` already exports: `enriched`, `GET process` and the `process/next` answer now ask the PDP
    (`AuthorizeActions`) instead of assuming. Localtest permits everything, so smoke M1/M2 are unchanged.
15. **Storage's older mutation rules** (WP3 note): commands never combine `processState` with data element operations;
    `Save` refuses that combination itself (422) instead of relying on Storage.

## 4. Verified

**[stack]** (`scripts/run-example.sh`, then curl as `smoke-m2.sh` authenticates; `scripts/smoke-m3.sh`):

- Run A (navn filled, harKommentar "nei"): `PUT process/next?returnInstance=true`, empty body → 200 in ~170 ms with the
  ended instance: `process.ended`, `endEvent` EndEvent_1, `status.isArchived`, `ref-data-as-pdf` "Kvittering.pdf"
  602 bytes with reference GeneratedFrom/Task/Task_Pdf, created by 991825827; `workflow.status` idle. A second
  `process/next` → 409 `{"status":409,"detail":"Process is ended.","validationIssues":null}`.
- Run B: Task_1 → Task_2 (flow 3, actions confirm/reject), reject → Task_1 (flow 4, `AbandonCurrentMoveToNext`),
  next → Task_2 (flow 5), confirm → ended with the PDF. `process/history` performedBy is the user's national identity
  number (from the profile).
- Validation 409 with the captured body shape.
- **Engine records [stack vs capture]**: `GET workflows?collectionKey=` of run A and run B, compared with
  `engine-records/A-workflows.json` and `B-workflows.json` after leaving out .NET's instantiation workflow
  (`StartEvent_1 -> Task_1`, D5): the same workflows in the same order with the same operation ids, idempotency key
  forms, labels, overall statuses, and the same steps (operation ids, `processNextElement` labels, command type,
  status) in the same order. Identical, run A 3 workflows / 10 steps, run B 9 workflows.
- `smoke-m0.sh`, `smoke-m1.sh`, `smoke-m2.sh` PASS unchanged.

**[fake]**: section 6. **[capture]**: the handler tests compare GET process with C-02, the validation 409 with C-03,
the ended 409 with C-09, and the enqueued workflows with `A-workflows.json` / `B-workflows.json`.

## 5. Known gaps and not verified

- The PDF render path (the localtest generator is an emulator; the frontend in PDF mode with a service owner cookie
  was not run).
- Real authorization: the localtest PDP permits everything, so no 403 from the PDP was seen on the stack.
- Retries, deferrals, replays at Storage, superseded acquires, failures, `process/resume`, 202 and 504 on the stack:
  fakes only (nothing failed in the runs).
- SSE (`collections/{g}/events`) is not used; the wait polls.
- Prefill at task start, `IInstantiationProcessor.DataCreation` at later tasks (Q6), app hooks (D7), Altinn events
  (D8), user actions, signing/payment, service task deferral and mailboxes: not built.
- `presentationTexts`/`dataValues` are not derived on saves.
- Maskinporten service owner token (M4): outside localtest the process routes answer 501.
- With application-level `autoDeleteOnProcessEnd` the submit that ends the process answers **404**: the instance is
  hard deleted by the release, and the read after the wait finds nothing (`process_wait.go` `waitAndRefetch`). .NET
  reads the instance again the same way, so presumably the same [not verified]; the frontend then shows an error
  instead of the receipt.
- Instantiation still writes no `process_StartEvent`/`process_StartTask` events (D5, Q7).

## 6. Handler tests [fake]

Fixture `internal/api/testdata/process-app/App` (the reference app of `docs/m3-reference/config`, id
`ttd/go-process-app`), captured bodies in `testdata/process-app/captured/`. `process_helpers_test.go` has an
in-process engine driver: it runs each enqueued workflow's steps through the callback route with the minted token and
the chained state, keeps the fake engine's heads and statuses truthful, and can pause, repeat a step, fail a workflow
and run a resumed one. Every request asserts the token of each Storage call (user, except the gateway/state reads of
`process/next`; org only in callbacks).

| Test (`process_test.go`, `callbacks_test.go`, `process_commands_test.go`) | Covers |
| --- | --- |
| `TestProcessNextDataTaskToEnd` | Task_1 → Task_Pdf → end: 3 workflows as A-workflows.json, keys, `commands` claims, unstamped acquire payload, stamps (acquire time; continuation time = `process.ended`), dependsOn chain, events and users, PDF URL and org cookie, 10 callbacks, then the C-09 409 |
| `TestProcessNextConfirmationAndReject` | Task_1 → Task_2 (flow 3, actions), reject → Task_1 (flow 4, abandon, no finalization, no validation), → Task_2, confirm → end; 9 workflows as B-workflows.json |
| `TestProcessNextValidationFailure` | C-03 body, nothing enqueued, nothing changed |
| `TestProcessNextDoubleSubmit` | same body twice concurrently: one workflow, both 200 alike; confirm vs reject: 409 `concurrentTransition` |
| `TestProcessBusyWhileProcessing` | PATCH 409 `instance-processing`, next 409 `retrying`, enriched `processing` with targetTask |
| `TestProcessNextStepFailedAndResume` | PDF step fails: 500 `stepFailed` with `processStateChanged`; enriched `failed`; next `resumeRequired`; resume with cascade, then the end |
| `TestProcessNextTimeout` | 504 `timeout` |
| `TestProcessNextForbidden` | PDP denies: 403 with the .NET detail; `{"action":"foo"}`: 403 without the PDP, nothing enqueued |
| `TestGetProcessAndHistory` | C-02 body; history passed through byte for byte |
| `TestCallbackRefusals` | bad/missing token, other instance, command not in claim, other app, tampered and foreign state, missing state, key mismatch, unknown listed key: status and body, no Storage call, token/state never in answers or the debug log |
| `TestCallbackAcquireSuperseded` | 412 and 409 `process_status_conflict`: 200 with the incoming state, nothing enqueued |
| `TestCallbackReplayedStep` | CommitProcessState twice with one step id: one change, the second continues from Storage; a replayed acquire joins its primary |
| `TestTaskEndRemovesHiddenData` | hidden field and hidden row and row ids removed when leaving Task_1; reject leaves data byte-identical; `RemoveHiddenData=false` keeps them |
| `TestTaskStartAutoCreate` | a type bound to Task_2 created once (also with the step repeated), not again after reject and re-entry |
| `TestProcessEndDeletes` | `appLogic.autoDeleteOnProcessEnd` elements deleted; application-level hard delete in the release save |

Not covered by tests: the 202 parked path, `dependencyFailed`, `ConfirmCompleteOnProcessEnd`, the 409 fallback of the
dependent enqueue (the fake engine replays a retried enqueue), Storage's `taskIds` binding (not in the fake).

## For docs/dotnet-oddities.md

1. **Reading an instance depends on the workflow engine.** `ProcessStateEnricher.Enrich` asks the engine for
   `process.workflow` on every `enriched`, `GET process` and `process/next` answer and turns a failure or the 5 s budget
   into an exception (`Internal/Process/ProcessStateEnricher.cs:115,145`), so an engine outage makes the frontend's
   main read a 500 even for an idle instance with a current task. Go mirrors it.
2. **The PDF file name depends on the host OS.** `AsFileName(false)` replaces `Path.GetInvalidFileNameChars()`
   (`Helpers/Extensions/StringExtensions.cs:21`): only `/` and NUL on Linux, also `\ : * ? " < > |` and control
   characters on Windows. Go replaces `/` and NUL, as on Linux.
