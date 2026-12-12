# The process: `process/next` through the workflow engine

Status: design for M3, written 2026-12-12 for the implementers. Not yet decided by the owner; the points that need the
owner are in [section 9](#9-open-questions-and-not-verified). Everything else is meant to be built as written.

## How to read this

Every claim carries its source:

- **[captured]**: seen on the wire in the recorded .NET run in [`docs/m3-reference/`](../docs/m3-reference/)
  (or in [`docs/m1-reference/`](../docs/m1-reference/) where it says so).
- **[code]**: read in the source, with `file:line`. Path prefixes:
  - no prefix: `Altinn/altinn-studio` `src/App/backend/src/` at `c2519eb667` (the .NET app library);
  - `FE/`: `src/App/frontend/src/`;
  - `ST/`: `src/platform/storage/src/Storage/` (the Storage that the localtest stack runs: migrations to v0.38);
  - `WE/`: `src/Runtime/workflow-engine/src/`; `WA/`: `src/Runtime/workflow-engine-app/src/WorkflowEngine.App/`;
  - `LT/`: `ivarne-agent/localtest-research` `localtest/`;
  - `GO/`: this repository.
- **[unverified]**: inferred, not read or seen.

**The captured app and the read source are not the same version.** The capture ran the NuGet packages
`Altinn.App.* 9.0.0-preview.15` (2026-11-25, the template's pin; `c2519eb667` is not on NuGet) against the engine image
`runtime-workflow-engine-app:tt02` and the Storage the stack runs. The differences seen:

| Point | preview.15 [captured] | `c2519eb667` [code] | Go follows |
| --- | --- | --- | --- |
| Waiting for the chain | polls `GET collections/{guid}` (2–5 times per `process/next`), then `GET workflows?collectionKey=` once | SSE `collections/{guid}/events?until=Settled` | either (2.4) |
| Actor | in the enqueue's `context.actor`; the engine echoes it in each callback body; the token carries `actor_sha256` | in the token's `actor` claim | the source (2.6): the token is then self-contained |
| `PlatformAccessToken` on localtest | sent to Register and Profile | none | as today |
| Callback body | has `earlierAttemptUnsettled` (newer engine) | the model has no such field | ignore unknown fields |

In everything else that was compared (routes, bodies, step lists, keys, labels, mutation shapes, the PDF request) the
capture matched the source.

`docs/workflow-engine-integration.md` in `src/App/backend/docs/` is the .NET team's own description of the guarantees.
It agrees with the code on every point checked here except the ones listed in
[`dotnet-oddities.md`](../docs/dotnet-oddities.md) under "Process and workflow engine" (P1 and on).

Names used below: the **app** is the Go or .NET runtime, the **engine** is the Workflow Engine App, a **callback** is
the engine's `POST` to the app for one step, **service owner token** is a Maskinporten-exchanged Altinn token for the
app's org (`urn:altinn:org`).

## Contents

1. [The sequence of a `process/next`](#1-the-sequence-of-a-processnext)
2. [The engine contract](#2-the-engine-contract)
3. [Tokens](#3-tokens)
4. [Storage calls](#4-storage-calls)
5. [BPMN](#5-bpmn)
6. [Task end and task start](#6-task-end-and-task-start)
7. [Minimum for a form app, and what is left out](#7-minimum-for-a-form-app-and-what-is-left-out)
8. [Build plan](#8-build-plan)
9. [Open questions and not verified](#9-open-questions-and-not-verified)

## Decisions this design makes

These follow from the scope in the README (same frontend, same platform services, no parity) and from what the
services force. They are listed so the owner can overrule them in one place.

| # | Decision | Why |
| --- | --- | --- |
| D1 | The process moves only through the workflow engine. No in-request fallback | Storage refuses a process write by a user once the process is in its v9 shape, `processing` is the lock, and the engine is the only thing that survives a crash between "task ended" and "task started". A request-only path would be a second process model to keep in sync |
| D2 | The Go runtime uses the .NET command keys for the commands it implements, and the same step order | The keys are app-private ([code] integration doc "In-flight workflows"), but the same names make the engine's dashboard, the recorded .NET traffic and a Go run comparable step by step. Payloads are Go's own (`$type` discriminator kept, see 2.6) |
| D3 | Callback state and token are Go's own format, compatible in shape but not byte-compatible with .NET (the instance inside the state is camelCase, .NET writes it PascalCase) | A workflow is never handed from a .NET deployment to a Go deployment of the same app mid-transition (README open question 2). Shape compatibility keeps the door open |
| D4 | `process/next` checks the user's right to the action with the PDP, through the existing `internal/authorization` client | After the acquire step every write is the service owner's, so Storage never sees the user's action (4.1). This is an exception to [`authorization.md`](authorization.md); **owner question Q1** |
| D5 | Instantiation stays as M1 built it: in the request, with the user's token, no engine | It works against the stack today and .NET also creates the instance at the first task before any workflow runs ([code] `Internal/Process/ProcessEngine.cs:82-155`). Moving it into the engine is "later" (section 7) |
| D6 | Gateways evaluate `conditionExpression` only. No app gateway code (`IProcessExclusiveGateway`) | Expression conditions are the documented case; the interface can be added without design impact |
| D7 | No app process hooks (task starting/ending/abandoning, process ended) in M3 | No hook API is designed yet ([`hooks.md`](hooks.md) has none) and the form app needs none. The planner leaves room: a hook step is planned only when a handler exists, as in .NET |
| D8 | Altinn events (`app.instance.*`) are not sent | `AppSettings.RegisterEventsWithEventsComponent` defaults to false in .NET ([code] `Configuration/AppSettings.cs:69`), so the template sends none either |

---

## 1. The sequence of a `process/next`

### 1.1 What the frontend does

[code] `FE/features/process/useProcessNext.tsx`, `FE/core/queries/process/processMutations.ts`; [captured] where
`docs/m3-reference` shows it.

1. The submit button (`FE/layout/Button/ButtonComponent.tsx:34-50`) is enabled on a data task when
   `currentTask.write` is true, on a confirmation task when `currentTask.actions.confirm` is true.
2. It waits for pending PATCHes and runs its own validation. If the frontend finds an error, no request is sent
   (`FE/features/validation/.../onFormSubmitValidation.ts:23-37`). **There is no `GET validate` before submit.**
3. `PUT /{org}/{app}/instances/{party}/{guid}/process/next?language={lang}&returnInstance=true`
   - plain submit: **no body and no `Content-Type`** (body `null`), so Go must accept an empty body;
   - confirm: body `{"action":"confirm"}`, `Content-Type: application/json`;
   - headers as for every API call: cookie `AltinnStudioRuntime`, `X-XSRF-TOKEN`.
4. While the request is pending, and afterwards while `process.workflow.status == "processing"`, it may poll
   `GET .../instances/{party}/{guid}/enriched` (250 ms for 20 tries, then +1 s per try up to 30 s;
   `FE/features/instance/InstanceContext.tsx:42-67`, `FE/core/queries/usePollingWithBackoff.ts:1-24`).
   [captured] With `process/next` answering in 115–206 ms, no poll was sent in any run.
   **The frontend never calls `GET .../process`.** All process state comes from the instance.
5. On any 2xx it takes the response body as the full instance (`returnInstance=true`), puts it in its cache, and
   navigates to `currentTask.elementId`, or to `ProcessEnd` when `process.ended` is set or there is no current task.
   200 and 202 are treated alike.
6. [captured] After a move to another task it sends `GET .../enriched` and then
   `GET .../bootstrap-form/{taskId}?language=nb` (B-14/B-15, B-17/B-18). **After the end it sends nothing**: the
   receipt (`/instance/{p}/{g}/ProcessEnd`) and its PDF link are built from the `process/next` response alone (A-12,
   B-23). Clicking the link is `GET .../data/{pdfGuid}` (A-13).
   [captured] A confirmation task with a layout (Task_2 in the reference app) shows that layout instead of the
   built-in confirmation page; its `ActionButton`s send `{"action":"reject"}` and `{"action":"confirm"}`.
7. On an error status:

   | Response | Frontend |
   | --- | --- |
   | 409 with non-empty `validationIssues` | shows the issues (`processMutations.ts:60`); a 409 with an empty list falls to the next row |
   | body with `processNextState` `retrying` or `resumeRequired`, or with `workflowFailure` | refetches `enriched` and lets the `workflow` status drive the page, whatever the status code |
   | anything else | refetches `enriched`, navigates by it, and shows a toast: `process_error.instance_changed`, `process_error.concurrent_transition`, `process_error.submit_error_please_retry` (any 5xx, which covers 504), else the body's `detail` verbatim |

The response body and the `enriched` body must carry, for the frontend to work (`FE/types/shared.ts:191-350`):

| Field | Used for |
| --- | --- |
| `process.currentTask.{elementId, altinnTaskType, elementType, flow}` | navigation; `elementType: "ServiceTask"` makes it show a loader and poll; **`flow` must never decrease**, or the frontend drops the response as stale (`FE/core/queries/instance/instance.queries.ts:44-58`) |
| `process.currentTask.{read, write, actions, userActions}` | buttons: `write` and `actions.confirm` for the layout button, `userActions[].authorized` for the confirm page and `ServiceTaskFailed` |
| `process.processTasks[]` with `elementType` | a task id not in this list is "invalid task" |
| `process.workflow` | `{"status":"idle"}`, `{"status":"processing",...}`, `{"status":"failed","targetTask","failure":{kind,workflowId,occurredAt}}` |
| `process.ended` | receipt |
| `lastChanged`, `instanceOwner.party` | receipt; without `lastChanged` the receipt shows a loader forever (`FE/features/receipt/ReceiptContainer.tsx:87-166`) |
| `data[]` with `dataType == "ref-data-as-pdf"`, `filename`, `selfLinks.apps` | the receipt's PDF link is `selfLinks.apps` as is; no other PDF data type is recognised (`FE/utils/attachmentsUtils.ts:7-65`) |

Go's `enriched` today hardcodes `elementType: "Task"` and `workflow: {"status":"idle"}` (`GO/internal/api/instances.go:305-351`).
Both must change in M3.

### 1.2 Overview of one transition

[code] `Internal/Process/ProcessEngine.cs:360-601`, `Internal/WorkflowEngine/ProcessNextRequestFactory.cs`,
`WorkflowStepSet.cs`, `ProcessingStatusAcquirer.cs`, `Api/Controllers/WorkflowEngineCallbackController.cs`;
[captured] `docs/m3-reference/`.

```
browser      app (request)              engine                     app (callback)              Storage
  | PUT next  |                           |                           |                          |
  |---------->| GET instance (user)       |                           |                          |
  |           |------------------------------------------------------------------------------- ->|
  |           | PDP: may user do action?  |                           |                          |
  |           | validate task (user)      |                           |                          |
  |           | gateways (service owner)  |                           |                          |
  |           | compute transition        |                           |                          |
  |           | POST workflows (acquire)  |                           |                          |
  |           |-------------------------->|                           |                          |
  |           | wait: SSE collections/{g}/events?until=Settled [code]  |                          |
  |           |  or GET collections/{g} polls [captured preview.15]   |                          |
  |           |-------------------------->|                           |                          |
  |           |                           | POST .../AcquireProcessingStatus                     |
  |           |                           |-------------------------->| POST mutations idle->processing
  |           |                           |                           |------------------------->|
  |           |                           |       POST workflows (primary, dependsOn acquire)    |
  |           |                           |<--------------------------|                          |
  |           |                           |<---- 200 {state} ---------|                          |
  |           |                           | POST .../CommonTaskFinalization, CommitProcessState, |
  |           |                           |  CleanupGeneratedFromTask, CommonTaskInitialization, |
  |           |                           |  ReleaseProcessingStatus (one callback per step,     |
  |           |                           |  each ends in at most one POST mutations)            |
  |           |<-- snapshot: all heads Completed                      |                          |
  |           | GET instance (user)       |                           |                          |
  |<--- 200 instance (enriched) ----------|                           |                          |
```

The request holds the HTTP connection until the chain has settled; it answers 504 after 100 s
(`Internal/WorkflowEngine/WorkflowEngineService.cs:23`) and 202 when the chain is parked on a deferring service task.

[captured] The calls of one `process/next` from Task_1 through the PDF task to the end, in order
(`docs/m3-reference/exchanges/A-12-put-process-next.md`, 38 calls, 141 ms):

| # | Call | Auth |
| --- | --- | --- |
| 1 | Storage `GET instances/{p}/{g}` | user |
| 2 | PDP `POST decision` (action `write`, task `Task_1`) | none |
| 3 | Storage `GET .../data/{skjema}` (validation) | user |
| 4–5 | `GET /Home/GetTestOrgToken?...`, Storage `GET .../data/{skjema}` (gateway) | –, org |
| 6 | Access Management `authorizedparties` (purpose not traced) | user |
| 7 | Engine `POST workflows` "Mark instance as processing" | none |
| 8 | Engine `GET collections/{g}` (poll) | none |
| 9 | callback `AcquireProcessingStatus` → Storage `POST mutations` (idle → processing) → Engine `POST workflows` "Task_1 -> Task_Pdf" | callback JWT; org; none |
| 10–13 | callbacks `CommonTaskFinalization` (no save), `CommitProcessState` (save), `CleanupGeneratedFromTask`, `CommonTaskInitialization` (no saves) | |
| 14 | callback `ExecuteServiceTask` → PDF `POST /pdf` → Storage `POST mutations` (multipart, the PDF) → Engine `POST workflows` "Task_Pdf -> EndEvent_1" | |
| 15–18 | callbacks `CommonTaskFinalization`, `CommitProcessState` (save), `DeleteDataOnProcessEnd`, `ReleaseProcessingStatus` (save) | |
| 19 | Engine `GET collections/{g}` (settled), `GET workflows?collectionKey={g}` | none |
| 20 | Storage `GET instances/{p}/{g}` ×2, Register `partylist`, PDP (task actions), Engine `GET collections/{g}` (for `workflow`) | user |

### 1.3 The request part, step by step

[code] `ProcessEngine.cs:360-601`, `Api/Controllers/ProcessController.cs:135-247,374-527`.

| # | Step | Detail | Go |
| --- | --- | --- | --- |
| 1 | Read the instance with versions | `GET storage/instances/{p}/{g}` with the user's token; Storage's response headers `Instance-Version` and `Process-State-Version` are kept (`ST/Helpers/VersionPreconditionHelper.cs:50-82`). The versions go into the callback state and are what the acquire step's compare-and-set checks | `storage.GetInstanceVersioned` (new, WP3) |
| 2 | Current task check | 409 ProblemDetails `detail`: "The instance is missing process information." / "Process is ended." / "Process is not started. Use start!" / "Instance does not have current altinn task type information!" (`ProcessEngine.cs:1149-1191`) | same texts |
| 3 | Authorize | Allowed actions per task type: `data`, `feedback` and every service task → `write`; `confirmation` → `confirm`; `signing` → `sign`,`write`; `payment` → `pay`,`write`; custom → the type name (`Internal/Process/ProcessEngineAuthorizer.cs:130-148`). With an action: PDP decision for that action on the task; permitted and (in the allowed set, or `reject` listed in the task's BPMN actions) → allowed. Otherwise, and without an action: allowed if any action of the allowed set is permitted, one PDP call each. Denied → **403** `{"title":"Unauthorized","detail":"User is not authorized to perform process next. Task ID: Task_1 Task type: data Action: none."}` (`ProcessEngine.cs:392-398`) | D4; see P1 for the reject fall-through |
| 4 | Status gate | if `process.status` is not `idle` (absent counts as idle): ask the engine (`GET collections/{guid}`). Active head → 409 `processNextState: "retrying"`; failed head → 409 `"resumeRequired"`; engine idle → 409 `type: "instance-processing"` (`ProcessEngine.cs:420-430,1244-1269`) | same |
| 5 | User action | only with an action other than `reject`, when an `IUserAction` with that id exists; saves its changes as the user before validation (`ProcessEngine.cs:444-483,739-799`) | **left out** (section 7): no user action API yet. `confirm` has no handler in .NET either |
| 6 | Validate | skipped for an allowed `reject` and for service tasks. All validators of the task run, incremental and not (`ValidateInstanceAtTask(..., ignoredValidators: null, onlyIncrementalValidators: null)`, `ProcessEngine.cs:702-737`). **Blocks only on severity Error**, returns all issues | `runValidation(ctx, work, validationRequest{})` (`GO/internal/api/validation.go`) on the full task |
| 7 | Gateways and transition | read data as the **service owner**; `ProcessNavigator.GetNextTask`; compute the new process state and the instance events (section 5.4) | WP1 `process.Model.Next` + `process.Compute` |
| 8 | Enqueue | the acquire workflow (2.3) | WP2 client |
| 9 | Wait | until the chain settles (2.4) | WP4, polling `GET collections/{guid}` |
| 10 | Answer | read the instance again (user's token); if neither `currentTask.elementId` nor `flow` changed → 409 `instanceChanged` (`ProcessEngine.cs:691-700`); else 200 (202 when parked) with the enriched instance (`returnInstance=true`) or the `AppProcessState` | WP4 |

Validation failure, [captured] `docs/m3-reference/exchanges/C-03-next-required-missing.md` (9 ms, no engine call;
[code] `ProcessEngine.cs:729-736`, `ProcessController.cs:417-432`):

```json
HTTP/1.1 409 Conflict
Content-Type: application/problem+json; charset=utf-8

{"title":"Validation failed for task","status":409,"detail":"1 validation errors found for task Task_1",
 "validationIssues":[{"severity":1,"dataElementId":"<guid>","field":"navn","componentId":"navn","code":"required",
   "description":"Feltet er påkrevd","source":"Required","customTextKey":"validation_errors.required",
   "customTextParameters":{"field":"navn","layoutId":"Task_1","pageId":"Side1","componentId":"navn",
     "bindingName":"simpleBinding","pageName":"Side1","componentTitle":"Fornavn"}}]}
```

`severity` is a number (Error 1, Warning 2, Informational 3, Success 5); the issue shape is the one Go already sends
for `Required` issues in `GET validate`. Validation answers before the action is looked at: `{"action":"confirm"}` and
`{"action":"foo"}` on an invalid Task_1 get the same 409 [captured C-05, C-06].

Other 409s [captured C-09]: `{"status":409,"detail":"Process is ended.","validationIssues":null}`, with no `title`
(P20). Go writes the same fields for the current-task checks of step 2.

Without `returnInstance=true` the 200 body is the `AppProcessState` [captured C-08]; with it, the enriched instance
[captured A-12]: `process.processTasks` with `elementType` `Task`/`ServiceTask`, `process.workflow: {"status":"idle"}`,
`status.isArchived: true` and `archived` after the end.

Accepted without an action [captured C-26]: an empty `process/next` on the confirmation task completes it (the allowed
set `confirm` is checked by the PDP when no action is given). An action no task declares is accepted when the PDP
permits it and `write` [captured C-32, with localtest's permit-all PDP; P25].

### 1.4 The four transitions

Steps are command keys of the callbacks, in order. "Save" is the `POST mutations` the callback ends with; "–" means
the callback saves nothing and makes no Storage call ([code] `Internal/Data/InstanceDataUnitOfWork.cs:838-841`).
Assumed: no app hooks, `RegisterEventsWithEventsComponent` false, `onProcessEnd.confirm` false, no data type with
`autoDeleteOnProcessEnd`. Source: [code] `ProcessNextRequestFactory.cs:406-501`, `WorkflowStepSet.cs:53-138`.
(b), (c) and (d) and the tail of (a) are **[captured]**: every run had exactly these step lists, operation ids, keys,
labels and saves (`docs/m3-reference/README.md` "The workflow engine", `engine-records/*-workflows.json`); all steps
completed on the first attempt. (a) as a direct `Task_1 → EndEvent_1` was not captured (the reference process always
passes the PDF task); its primary is the tail of (c) with `CommonTaskFinalization` of Task_1 first.

Callbacks per user action [captured]: instantiate 5; data → confirmation 1 + 5; reject 1 + 4; data or confirmation →
PDF → end 1 + 5 + 4 = 10 in 3 workflows. Saves: `AcquireProcessingStatus`, `CommitProcessState`,
`ReleaseProcessingStatus` always; `CommonTaskInitialization` only when it creates data; `ExecuteServiceTask` (the
PDF). `CommonTaskFinalization` saved nothing in any run (no hidden data, no row ids in `skjema`).

**(a) Data task → end event** (`Task_1 → EndEvent_1`)

| Workflow | Steps | Save |
| --- | --- | --- |
| acquire, `operationId "Process next: Mark instance as processing"`, key `process-next-operation-{guid:N}-{instanceVersion}` | `AcquireProcessingStatus` | `expectedProcessStatus: idle`, process with `status: processing`, no events |
| primary `"Process next: Task_1 -> EndEvent_1"`, key `process-next-dependent-{acquireWorkflowId:N}`, `dependsOn: [acquire]` | `CommonTaskFinalization` | updated form data (hidden data and row ids removed), if anything changed |
| | `CommitProcessState` | `processState: {state: ended, events: [process_EndTask, process_EndEvent, Submited]}` |
| | `DeleteDataOnProcessEnd` | – (nothing to delete) |
| | `ReleaseProcessingStatus` | `processState: {state: ended, status: idle, events: []}` |

**(b) Data task → exclusive gateway → confirmation task** (`Task_1 → Gateway_1 → Task_2`)

The gateway is evaluated in the request, never in a step.

| Workflow | Steps |
| --- | --- |
| acquire | `AcquireProcessingStatus` |
| primary `"Process next: Task_1 -> Task_2"` | `CommonTaskFinalization` (Task_1), `CommitProcessState` (events `process_EndTask`, `process_StartTask`), `CleanupGeneratedFromTask` (Task_2), `CommonTaskInitialization` (Task_2: auto-create), `ReleaseProcessingStatus` |

**(c) Confirmation task → `pdf` service task → end event** (`Task_2 → Task_Pdf → EndEvent_1`)

| Workflow | Steps |
| --- | --- |
| acquire | `AcquireProcessingStatus` |
| primary `"Process next: Task_2 -> Task_Pdf"` | `CommonTaskFinalization` (Task_2), `CommitProcessState`, `CleanupGeneratedFromTask` (Task_Pdf), `CommonTaskInitialization` (Task_Pdf), `ExecuteServiceTask: 0` (`maxExecutionTime: "00:10:00"`). **No release**: the instance stays `processing` |
| next transition `"Process next: Task_Pdf -> EndEvent_1"`, enqueued by the `ExecuteServiceTask` callback before it answers, key `process-next-dependent-{primaryWorkflowId:N}`, `dependsOn: [primary]` | `CommonTaskFinalization` (Task_Pdf; nothing to do), `CommitProcessState`, `DeleteDataOnProcessEnd`, `ReleaseProcessingStatus` |

`ExecuteServiceTask` renders the PDF, stages it as a `ref-data-as-pdf` element with `generatedFromTask: Task_Pdf`, saves,
and then evaluates the BPMN from Task_Pdf (gateways in the callback, as the service owner) and enqueues the next
transition ([code] `WorkflowEngineCallbackController.cs:296-315`, `ProcessEngine.cs:1083-1109`,
`Internal/WorkflowEngine/ServiceTaskRelay.cs:54-67,207-219`). The user's `process/next` waits through all of it and
answers with the ended process: the chain is "settled" only when every head has completed.

**(d) `reject` on the confirmation task back to the data task** (`Task_2 → Gateway_2 → Task_1`, condition
`["equals", ["gatewayAction"], "reject"]`)

| Workflow | Steps |
| --- | --- |
| acquire | `AcquireProcessingStatus` |
| primary `"Process next: Task_2 -> Task_1"` | (`AbandonTask: i` per abandon stage of the task type: none for confirmation), `CommitProcessState` (events `process_AbandonTask`, `process_StartTask`; new task `flowType: "AbandonCurrentMoveToNext"`, `flow` + 1), `CleanupGeneratedFromTask` (Task_1), `CommonTaskInitialization` (Task_1: data exists, nothing created), `ReleaseProcessingStatus` |

There is **no `CommonTaskFinalization` on abandon** (`WorkflowStepSet.cs:108-116`), and no validation.

The standard frontend has no reject button on the confirmation page: reject exists only in the signing component
(`FE/layout/SigningActions/PanelSigning.tsx:36-70`) and through an `ActionButton` layout component configured with
`action: "reject"` (`FE/layout/ActionButton/ActionButtonComponent.tsx:24-39`). A form app gets reject only if its
layout has such a button.

### 1.5 What the frontend sees meanwhile

- The `PUT` is pending for the whole chain. [captured] 72–206 ms warm, in the app 13–69 ms after the last callback
  (`docs/m3-reference/README.md` "Timing").
- Each `enriched` poll asks the engine `GET collections/{guid}` (5 s budget) and returns `workflow`:
  `{"status":"processing","targetTask":"Task_2","progress":{"completed":2,"total":6},"startedAt":…}` while a head is
  active ([code] `WorkflowEngineService.cs:201-310`, `Internal/Process/Elements/AppProcessWorkflowStatus.cs:13-178`).
  While a poll shows `processing` and another task than the URL, the frontend shows its "working" page.
- During the chain, `process.status` in Storage is `processing`, and PATCH answers 409 `instance-processing`
  (Go already does, `GO/internal/api/data.go` `mutationProblem`).

---

## 2. The engine contract

### 2.1 Where things are

| What | Value |
| --- | --- |
| Engine API base | `PlatformSettings__ApiWorkflowEngineEndpoint`; localtest `http://workflow-engine.local.altinn.cloud:8000/api/v1/` (`GO/scripts/run-example.sh`); in clusters one engine per runtime cluster |
| Namespace | `{org}/{app}`, sent as one path segment `ttd%2Fgo-form-app`. The engine decodes `%2F`, trims and **lowercases** it, max 200 chars (`WE/WorkflowEngine.Data/Constants/WorkflowNamespace.cs:12-30`) |
| Collection | one per instance; key = instance guid in `D` format (hyphenated) |
| Auth from app to engine | **none** in code; clusters restrict by NetworkPolicy (`src/Runtime/workflow-engine-app/infra/kustomize/base/networkpolicy.yaml`); localtest is open |
| Callback URL | the engine's `AppCommandSettings__CommandEndpoint`, placeholders `{Org} {App} {InstanceOwnerPartyId} {InstanceGuid}` from the enqueued `context`, then `+ commandKey`. Localtest: `http://local.altinn.cloud:8000/{Org}/{App}/instances/{InstanceOwnerPartyId}/{InstanceGuid}/workflow-engine-callbacks/` (container env), which the front door forwards to the URL the app registered, with no auth of its own (`LT/localtest/Program.cs:133-155`, `LT/localtest/Proxy/Forwarder.cs:42-91`). Clusters: `http://{Org}-{App}-deployment.default.svc.cluster.local/...` (`WA/appsettings.json:43`) |

### 2.2 Enqueue

`POST {base}/{ns}/workflows` (`WE/WorkflowEngine.Core/Endpoints/EngineEndpoints.cs:31-37,429-488`).

Headers: `Idempotency-Key` (required, no length cap), `Collection-Key` (optional, max 200). The engine also accepts
them as query parameters `idempotencyKey`, `collectionKey`, but not both at once
(`WE/WorkflowEngine.Core/Metadata/MetadataExtractor.cs:25-106`). Use the headers, as .NET does.

Body (JSON, camelCase; the engine reads case-insensitively and ignores unknown fields):

```json
{
  "labels": {"processNextSourceTask":"Task_1","processNextSourceFlow":"2","processNextTargetTask":"Task_2",
             "processNextInstanceGuid":"0a1b2c3d…(N format)"},
  "context": {"actor":{"userId":30001,"authenticationLevel":3,"nationalIdentityNumber":"01019050188","language":"nb"},
              "org":"ttd","app":"go-form-app","instanceOwnerPartyId":530001,
              "instanceGuid":"0a1b2c3d-…","callbackToken":"<jwt>"},
  "workflows": [{
    "ref": null,
    "operationId": "Process next: Mark instance as processing",
    "steps": [{
      "operationId": "AcquireProcessingStatus",
      "command": {"type":"app","maxExecutionTime":null,"waitBudget":null,
                  "data":{"commandKey":"AcquireProcessingStatus","payload":"<JSON as a string>"}},
      "retryStrategy": null,
      "labels": null}],
    "startAt": null, "state": "<signed callback state>", "dependsOn": null, "links": null,
    "dependsOnHeads": true, "isHead": null, "mailbox": null}]
}
```

Limits and validation ([code] `WE/WorkflowEngine.Core/Engine.cs:249-881`, `.../Utils/ValidationUtils.cs:21-140`):
≤ 50 labels, ≤ 100 workflows, 1–50 steps per workflow, non-blank `operationId` (the column is `varchar(100)` and a
longer value is not rejected but fails in the database: keep operation ids short, P11), `command.type` must be `app`,
`maxExecutionTime` ≤ 2 h, `waitBudget` ≤ 14 days, `dependsOn` refs must be in the batch or be existing workflow ids
of the namespace, no cycles. `context` is required for the `app` command: `org`, `app` non-blank,
`instanceOwnerPartyId > 0`, `instanceGuid` non-empty, `callbackToken` non-blank (`WA/Commands/AppCommand/AppCommand.cs:54-82`).
TimeSpans are .NET constant format: `"00:10:00"` [captured, `ExecuteServiceTask: 0`]; `"1.00:00:00"` for a day
[unverified]. The body above is the captured acquire enqueue of `A-12` seq 605, ids shortened; `context.actor` is
optional for the engine and is what preview.15 sends (Go may send it too; the engine echoes it in callbacks).
Headers [captured]: `Idempotency-Key`, `Collection-Key`, `Content-Type: application/json; charset=utf-8`, no
`Authorization`.

Responses:

| Status | Body | Meaning |
| --- | --- | --- |
| 201 | `{"workflows":[{"ref":null,"databaseId":"<uuidv7>","namespace":"ttd/go-form-app"}]}` | created, in request order |
| 200 | same, the original workflows | replay of the same key with the same fingerprint |
| 400 | `application/problem+json` `{type,title,status,detail,traceId}` | invalid |
| 409 | problem, detail "Idempotency conflict: the key '…' was already used with a different request body or collection key." | same key, different fingerprint |
| 429 | problem | backpressure (≥ 500 000 active workflows) |

**Idempotency fingerprint** (`WE/WorkflowEngine.Models/WorkflowEnqueueRequest.cs:35-89`): SHA-256 over the collection
key and, per workflow, `ref`, `operationId`, `steps[{operationId, command, retryStrategy}]`, `startAt`, `dependsOn`,
`links`, `dependsOnHeads`, `isHead`, `mailbox`. **Not** `context` (so a new callback token is fine), `state`, or
labels. Scope: key and namespace; kept until retention (90 days by default).

Consequences the Go runtime must reproduce:

- The acquire key is `process-next-operation-{guid:N}-{instanceVersion}`: two requests from the same instance
  version with the same transition (a double click) join one workflow and both get its result; with a different
  transition (other action, so other steps or payload) the second gets 409 → answer 409 `concurrentTransition`
  ([code] `WorkflowEngineService.cs:150-170,917-926`). **The command payload is part of the fingerprint**, so the
  acquire payload must not contain anything that differs between two identical requests: .NET leaves `created` and
  `user` of the events null in the payload and stamps them in the acquire callback (`ProcessEngine.cs:943-982`).
- Enqueue errors: 409 → `concurrentTransition`; other 4xx → 500; no answer or 5xx → 500 (unknown whether the workflow
  exists; a retry from the same version joins it).

### 2.3 Acquire, primary, continuation

| Workflow | Enqueued by | Key | Shape |
| --- | --- | --- | --- |
| acquire | the `process/next` request | `process-next-operation-{guid:N}-{instanceVersion}` | one step `AcquireProcessingStatus`; `dependsOnHeads: true` (so it queues behind whatever the collection still runs) |
| primary | the `AcquireProcessingStatus` callback, before it answers | `process-next-dependent-{acquireId:N}` | `dependsOn: [acquireId]`, `dependsOnHeads: true`, `isHead: null`; on 409 accept it only when exactly one workflow with that key exists ([code] `WorkflowEngineService.cs:333-406`) |
| next transition after a service task | the `ExecuteServiceTask` callback that ends the task | `process-next-dependent-{primaryId:N}` | as primary, without acquire |

Every workflow that carries the chain on is enqueued from inside a step of the one before it, before that step answers,
so a collection never shows "all heads completed" while work remains. **An enqueue from anywhere else breaks the
wait** (integration doc "Waiting and failures").

Labels ([code] `ProcessNextRequestFactory.cs:370-391,462-477`): on the workflow `processNextSourceTask`,
`processNextSourceFlow` (when leaving a task), `processNextTargetTask` (when entering a task), `processNextInstanceGuid`
(`N` format); on lifecycle steps `processNextElement: <task id>`. `processNextTargetTask` is what `enriched` reports
as `workflow.targetTask`, so Go must set it.

### 2.4 Waiting for the chain

`GET {base}/{ns}/collections/{guid}/events?until=Settled`, `Accept: text/event-stream`
(`WE/.../EngineEndpoints.cs:1054-1126`). Server-sent events, each `data:` line one JSON snapshot:

```json
{"key":"0a1b…","namespace":"ttd/go-form-app",
 "heads":[{"databaseId":"…","status":"Processing","labels":{…},"stepsCompleted":2,"stepsTotal":5,
           "createdAt":"…","resumedAt":null,"waitingReason":null,"failedAttempts":0,"firstFailedAt":null}],
 "currentTime":"…"}
```

The first snapshot comes at once, then on every change and every sweep (5 s); duplicates happen. No event ids. The
stream ends after a settled snapshot (≥ 1 head, none in `Enqueued|Processing|Requeued|Waiting|Held`). 404 before the
stream: no such collection. Head statuses: `Enqueued, Processing, Requeued, Completed, Failed, Canceled,
DependencyFailed, Abandoned, Waiting, Held`. Auxiliary workflows are never heads.

The app's decision per snapshot ([code] `WorkflowEngineService.cs:455-631`, `Http/CollectionEventFollower.cs`):

| Snapshot | Decision |
| --- | --- |
| no heads | keep waiting |
| no active head and every head `Completed` | done: read the instance, answer |
| every head terminal, one not `Completed` | list the chain (`GET workflows?collectionKey=…`), primary workflows from the one this request enqueued; any still active → wait; else build the failure (below) |
| every active head `Waiting` or `Held` | list the chain; all parked and the state committed → read the instance, answer **202** |
| timeout (100 s in total) | read the instance, answer **504** `workflowFailure: {kind: "timeout"}` |

Reconnect when the stream breaks, is refused (also 404, which happens in a rolling deploy), ends early, or is silent
for 15 s; delay 100 ms doubling to 2 s with up to 50 % jitter taken off; a second silence answers 504 at once
(`CollectionEventFollower.cs:22-30,142-151`).

[captured] preview.15 does not use the stream: it polls `GET collections/{guid}` (2–5 times per `process/next`, one
poll took 53 ms, so the engine may hold the request) until no head is active, then reads `GET workflows?collectionKey=`
once, then the instance.

**Go in M3:** the decision table is the contract, not the transport. WP4 polls `GET collections/{guid}` (start at
25 ms, doubling to 250 ms) as preview.15 does, which is simpler to get right and was seen working; SSE can replace it
later without changing the table.

Failure body (500, or 504 for `timeout`), [code] `ProcessController.cs:381-413,564-592`:

```json
{"title":"Something went wrong while moving to the next task.","status":500,
 "detail":"A workflow step failed while performing the process action.",
 "workflowFailure":{"kind":"stepFailed","workflowId":"…","workflowOperationId":"Process next: Task_2 -> Task_Pdf",
   "stepOperationId":"ExecuteServiceTask: 0","commandType":"app","retryCount":3,
   "retryAction":"resumeWorkflow","retryTargetWorkflowId":"…"},
 "processStateChanged":true,"processState":{…}}
```

`kind`: `stepFailed`, `dependencyFailed` (→ answered as 409 `resumeRequired` instead), `engineFault`, `timeout`.

### 2.5 The callback

`POST {org}/{app}/instances/{party:int}/{guid}/workflow-engine-callbacks/{commandKey}`
(`Api/Controllers/WorkflowEngineCallbackController.cs:24-25,53`).

Headers from the engine (`WE/WorkflowEngine.Commands/Extensions/OutboundHeaderExtensions.cs:15-23`):
`Authorization: Bearer <callbackToken>`, `Idempotency-Key: <stepId>`, `Workflow-Id`, `Operation-Id`, `Namespace`,
`Collection-Key` (when the workflow has one), `Content-Type: application/json`. Engine-side timeout: the step's
`maxExecutionTime`, default 100 s (`WE/WorkflowEngine.Core/WorkflowExecutor.cs:61-73`).

Body ([code] `WA/Commands/AppCommand/AppCallbackPayload.cs:12-91`):

| Field | Type | Use |
| --- | --- | --- |
| `commandKey` | string | .NET ignores it and uses the route key (P4); Go: 400 if it differs |
| `actor` | object | echoed from `context.actor`; .NET ignores it, the actor comes from the token. Go: ignore |
| `payload` | string or null | the step's `command.data.payload`, verbatim |
| `workflowId`, `stepId` | guid | `stepId` is the Storage `Idempotency-Key` of this step's save |
| `executionReferenceTime` | timestamp | `workflow.startAt ?? step.createdAt`: stable across retries; the acquire stamps event times with it |
| `state` | string or null | the signed state (2.7); null → 422 |
| `retryCount`, `deferCount` | int | |
| `executionDeadline`, `firstDeferredAt`, `waitDeadline` | timestamp or null | |
| `isFinalWaitCheck` | bool | |
| `mailbox` | object | only on a receive workflow's first step; not used in M3 |
| `earlierAttemptUnsettled` | bool | [captured] sent by the running engine, not in the `c2519eb667` model; ignore |

[captured] Every callback in the capture had exactly these headers and fields; the front door adds `X-Forwarded-*`.

Response 200: `{"state":"<signed state>","defer":null}` [captured: always this shape], or
`{"state":"<incoming state>","defer":{"delay":"00:00:30","reason":"…"}}`.

How the engine reads the answer (`WA/Commands/AppCommand/AppCommand.cs:169-251`):

| App answers | Engine |
| --- | --- |
| 2xx, empty body | success, state unchanged |
| 2xx, `{"state":…}` | success; a non-null `state` becomes the next step's input. **A null state never clears it**: the next step gets the last non-null one (`WE/.../WorkflowExecutor.cs:291-304`) |
| 2xx, `{"defer":{…}}` | park; `delay` must be > 0 (a missing delay fails the step permanently); clamped to ≥ 1 s and the remaining wait budget (default 1 day) |
| 2xx, any other body (`OK`, `[]`) | **permanent failure** (P12) |
| 404 without `"nonRetryable": true` in a JSON body | retried (rolling deploys; also the front door's "no app registered") |
| 404 with the marker, any other 4xx except 408/418/429 | permanent failure |
| 408, 418, 429, 5xx, network error, timeout | retried: exponential from 1 s, max delay 5 min, ±20 % jitter, unlimited count, for 1 day (`WE/WorkflowEngine.Core/Constants/Defaults.cs:26-30`) |

What the app answers ([code] `WorkflowEngineCallbackController.cs:74-606`), and what Go must answer:

| Case | Status | Body |
| --- | --- | --- |
| success | 200 | `{"state": …}` |
| deferral (only service task stages; nothing staged) | 200 | `{"state": <incoming>, "defer": …}`; staged changes and a deferral → 422 |
| token missing or invalid, wrong instance, command not in the token's `commands`, expired | 401 | empty |
| command key unknown to the app (but listed in the token) | 404 | `{"title":…,"status":404,"nonRetryable":true}` |
| state missing, signature bad, state for another instance | 422 | `{"title":"Invalid State","detail":"Workflow callback state could not be restored for this instance.","status":422,"nonRetryable":true}` |
| Storage 412 on the save (stale), invalid payload, permanent command failure | 422 | problem with `nonRetryable: true` |
| captured binary version gone and content changed | 409 | problem, no marker |
| Storage 403 on the save | **500** on purpose (Authorization outages answer 403 too; the engine's retry would stop on 403) | problem |
| anything else, a panic | 500 | problem or empty |

Order of work in one callback ([code] controller `:74-319`):

1. validate the token (2.6) → 401;
2. state present → else 422;
3. `AcquireProcessingStatus` takes its own path (2.8);
4. find the command by route key → else 404 + marker;
5. open the state: verify the signature, check `instance.id == {party}/{guid}` → else 422;
6. build the unit of work from the state (form data from the state; binaries read lazily from Storage by the blob
   version the state lists);
7. run the command; it only stages;
8. save once: `POST mutations` with `Idempotency-Key: stepId` (4.2), unless nothing was staged;
9. on `replayed: true`, read the instance again (service owner) and continue with it;
10. seal the new state from the saved instance, the new versions and all form data;
11. if the command asks for it, enqueue the continuation (service task end);
12. 200 `{"state"}`.

### 2.6 The callback token

[code] `Internal/WorkflowEngine/Authentication/WorkflowCallbackTokenGenerator.cs:44-91`,
`WorkflowCallbackTokenValidator.cs:50-211`.

- JWT, HS256, key = the UTF-8 bytes of the app code's `Code`, no derivation. Header `{"alg":"HS256","typ":"JWT"}`
  [unverified: library default], no `kid`.
- Claims:

  ```json
  {"jti":"<instance guid, D format>","secret_id":"<AppCode.Id>",
   "actor":"{\"userId\":12345,\"authenticationLevel\":3,\"language\":\"nb\"}",
   "commands":["CleanupGeneratedFromTask","CommitProcessState","CommonTaskFinalization","CommonTaskInitialization","ReleaseProcessingStatus"],
   "iat":1765530000,"nbf":1765530000,"exp":<AppCode.ExpiresAt>}
  ```

  `actor` is a JSON **string**. Its fields (`Internal/WorkflowEngine/Models/AppCommand/Actor.cs:13-65`): `userId`,
  `orgId`, `authenticationLevel`, `nationalIdentityNumber`, `systemUserId`, `systemUserOwnerOrgNo`, `systemUserName`
  (omitted when null), `language` (always). `commands` = the distinct command keys of every step in the workflows of
  **that enqueue**, sorted ordinally: every enqueue mints its own token. [captured] the acquire's token lists only
  `["AcquireProcessingStatus"]`; the primary enqueued from the acquire callback carries a new token with
  `["CleanupGeneratedFromTask","CommitProcessState","CommonTaskFinalization","CommonTaskInitialization","ExecuteServiceTask"]`;
  the continuation from `ExecuteServiceTask` one with
  `["CommitProcessState","CommonTaskFinalization","DeleteDataOnProcessEnd","ReleaseProcessingStatus"]`.
  Lifetime: `exp` is the code's `ExpiresAt`, not a fixed TTL [captured: `exp` 32472144000, year 2999].
- [captured, preview.15] the token has `actor_sha256` (base64url SHA-256 of the actor JSON, which travels in
  `context.actor` and comes back in each callback body) instead of `actor`; header `{"alg":"HS256","typ":"JWT"}`, no
  `kid`; claims `exp, iat, nbf, jti, secret_id, actor_sha256, commands`. Go uses the `c2519eb667` form above (D3).
- Validation: read `secret_id` without verifying; find the code; refuse a code expired more than 5 min ago; verify
  HS256 with 5 min skew, `exp` required; `jti` must equal the route guid; the route command key must be in
  `commands` (ordinal); `actor` must parse. Any failure → 401.
- The engine stores the token opaquely in `context.callbackToken` and sends it as `Authorization: Bearer` on every
  callback of those workflows.

App codes ([code] `Infrastructure/Clients/Secrets/AppCodesSettings.cs`, `Internal/ProvisionedSecrets/*`):

| What | Value |
| --- | --- |
| File | `$RUNTIME_APP_SECRETS_DIR/$RUNTIME_APP_SECRETS_APPCODES_FILENAME` (studioctl: `app-codes.json`); both env vars required, no default |
| Format | `{"AppCodes":{"WorkflowEngineCallback":[{"Id":"local-dev","Code":"LOCAL-DEV-ONLY-workflow-engine-callback-secret","IssuedAt":"2020-01-01T00:00:00Z","ExpiresAt":"2999-01-01T00:00:00Z"}]}}` (the localtest value, `src/cli/internal/appsecrets/appcodes.go:30-52`) |
| Signing | the first non-expired code in file order; the operator writes newest `IssuedAt` first |
| Checking | any code whose `Id` matches and which expired less than 5 min ago |
| Reload | the file is watched; rotation needs no restart |
| Startup | fails when there is no code, every code has expired, a code is shorter than 16 bytes, or two share an `Id` (`WorkflowCallbackAppCodesValidator.cs:15-59`) |

### 2.7 The signed state

[code] `Internal/WorkflowEngine/Models/SignedWorkflowState.cs`, `WorkflowCallbackState.cs`, `WorkflowStateSigner.cs`,
`WorkflowCallbackStateService.cs`.

Three levels of JSON: `AppCallbackPayload.state` (and the enqueue's `workflows[].state`, and the callback response's
`state`) is a string holding the envelope; the envelope's `payload` is a string holding the state.

```json
{"payload":"{\"instance\":{…},\"instanceVersion\":7,\"processStateVersion\":3,\"formData\":[{\"id\":\"…\",\"dataType\":\"skjema\",\"data\":{…}}],\"mailboxes\":null}",
 "signature":"<Base64(HMAC-SHA256(UTF8(code), UTF8(payload string)))>",
 "secretId":"<AppCode.Id>"}
```

- Key: the raw UTF-8 bytes of the code (the same as the token); verification is constant-time; a code expired more
  than 5 min ago is refused; any failure → 422 "Invalid State".
- `formData`: every element whose data type has `appLogic.classRef`, as the model's JSON. A callback works against
  this copy, so a step's changes are diffed against the state, not against Storage.
- `instanceVersion`, `processStateVersion`: from Storage's response headers; they fence every save (4.2).
- .NET serializes the `instance` with System.Text.Json defaults over a Newtonsoft-attributed type, so its keys are
  **PascalCase** (`"Id"`, `"Process"`) [code] (P8). Go writes its own `instance.Instance` (camelCase) (D3).
- State is never null on a legitimate callback: every enqueue sets it.
- Size: the state rides in every engine row and every callback; form data is in it. [captured] 3 651 characters with
  one small `skjema` element. [unverified] whether the engine limits its size.
- [captured] decoded once in full in `docs/m3-reference/exchanges/A-02-post-instances.md` (seq 535): `instance`
  PascalCase, `mailboxes: null`, `signature` 44 base64 characters, `secretId: "local-dev"`.

### 2.8 Command keys

Go implements the keys marked M3. The others are reserved: the Go planner never emits them, and the callback answers
them 404 with the marker.

| Key | M3 | Payload (`command.data.payload`) | Does | Saves |
| --- | --- | --- | --- | --- |
| `AcquireProcessingStatus` | yes | `{"$type":"acquireProcessingStatus","processStateChange":{"oldProcessState":…,"newProcessState":…,"events":[…]}}` | stamps the transition: `newTask.started` (or `ended` at an end event) and every event's `created` = `executionReferenceTime`, every event's `user` from the token's actor; checks that the state's form data blob versions are unchanged; compare-and-set `idle → processing`; enqueues the primary with the re-sealed state | `{"expectedProcessStatus":"idle","processState":{"state":<process copy with status processing>,"events":[]}}` with both version headers. Lost race (412, or 409 `process_status_conflict`) → **200 with the incoming state, enqueue nothing** ("superseded") |
| `CommonTaskFinalization` | yes | none | for every form data element of the task's data types: remove `altinnRowId`s; if `AppSettings__RemoveHiddenData` (default true) and the task has layouts: remove hidden data, **deleting rows** of hidden repeating groups and honouring `removeWhenHidden` (`Internal/WorkflowEngine/Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:58-164`) | changed form data |
| `CommitProcessState` | yes | `{"$type":"processStateChange","processStateChange":{…}}` | new state must be active (`currentTask` set, no `ended`) or ended (no `currentTask`, `ended` and `endEvent` set); keeps `status: processing` | `{"expectedProcessStatus":"processing","processState":{"state":…,"events":[…]}}`. **No data element operations in the same save**: Storage refuses `processState` together with create/update/delete (`ST/Controllers/InstanceMutationsController.cs:1723-1741`) |
| `CleanupGeneratedFromTask` | yes | none | delete every element with a reference `generatedFrom`/`task` = the entered task (an earlier visit's PDF) | deletes, or nothing |
| `CommonTaskInitialization` | yes | `{"$type":"commonTaskInitialization","prefill":null}` | auto-create (6.4), then calculations on the created elements | creates |
| `ExecuteServiceTask` | yes | `{"$type":"executeServiceTask","serviceTaskType":"pdf","itemIndex":0}` | the `pdf` task (6.6); then enqueue the next transition | the PDF |
| `DeleteDataOnProcessEnd` | yes | none | delete elements of data types with `appLogic.autoDeleteOnProcessEnd`; the process must have ended | deletes, or nothing |
| `ReleaseProcessingStatus` | yes | none | `status → idle`; with application-level `autoDeleteOnProcessEnd` and an ended process, also `deleteInstance: {hard: true}` in the same save | `{"expectedProcessStatus":"processing","processState":{"state":<status idle>,"events":[]}}` |
| `ConfirmCompleteOnProcessEnd` | yes, small | none | `onProcessEnd.confirm`: `addCompleteConfirmation: true` unless the org already confirmed; before the release | confirmation |
| `StartTask`, `EndTask`, `AbandonTask` | no | `{"$type":"processTaskStage","stageIndex":i}` | task type stages; `data`, `confirmation`, `feedback` and `pdf` have none, so never planned | |
| `OnTaskStartingHook`, `OnTaskEndingHook`, `OnTaskAbandonHook`, `OnProcessEndedHook` | no (D7) | none | app hooks | |
| `EnqueueAuxiliaryWorkflows`, `InstanceCreatedAltinnEvent`, `MovedToAltinnEvent`, `CompletedAltinnEvent`, `NotifyInstanceOwnerOnInstantiation`, `MintMailbox` | no (D8, section 7) | | | |

Stamping [captured, A-12 seq 605/610/623]: the acquire payload carries the events with `created: null`, `user: null`
and the new task's `started: null`; the `CommitProcessState` payload of the primary, which the acquire callback
enqueues, has them filled (`created` and `started` = the acquire's `executionReferenceTime`, `user`
`{userId, authenticationLevel, nationalIdentityNumber}`). The continuation after the PDF task is stamped inside
`ExecuteServiceTask` with that step's `executionReferenceTime` (its `createdAt`, when the primary was enqueued), so
`process.ended` is earlier than the PDF element's `created` (P24). Go does the same: one stamp per transition, taken
from `executionReferenceTime` of the step that enqueues it.

### 2.9 Idempotency and retries: the rules a Go command must keep

1. A callback can run again after its save committed (the answer was lost). Storage replays a save with the same
   `Idempotency-Key` and the same `If-Instance-Version-Match` **without comparing the body**, and answers
   `replayed: true` with the current instance (`ST/Migration/FunctionsAndProcedures/tryreplayinstancemutation.sql:26-59`).
   The first committed attempt wins; the retry must continue from Storage's instance, not from what it computed.
2. Therefore a command must be a function of (incoming state, payload, `executionReferenceTime`, actor). No
   `time.Now()` in anything that is saved; use `executionReferenceTime`. No random ids in saved data (row ids are
   removed at task end; new elements get their ids from Storage).
3. A replay fails when the instance has moved on since (`instance_already_advanced`, 412 → 422 permanent). Retention of
   replay records: 48 h; the engine's retry budget is 1 day, inside it.
4. A callback with nothing staged makes no Storage call and answers the incoming state.
5. An enqueue from a callback (primary, continuation) uses a key derived from ids the engine gives
   (`process-next-dependent-{workflowId:N}`), so the retried callback joins the workflow its first attempt enqueued;
   on 409 accept exactly one existing match.
6. A deferral saves nothing and returns the incoming state.
7. A command reports a permanent failure as 422 + marker, a transient one as 500. A Go panic in a command is a 500
   (retried): commands must not panic on bad data; they return a permanent failure.
8. A permanent failure leaves the instance `processing`: only `ReleaseProcessingStatus` or `process/resume` gets it
   out. `process/resume` calls `POST {ns}/workflows/{id}/resume?cascade=true` on the failed primary workflow and waits
   like `process/next` (`ProcessEngine.cs:242-358`). It refuses an ended process (409), so a failure after the final
   commit needs the engine's resume API by an operator.

---

## 3. Tokens

| Call | Token | In localtest | Go today |
| --- | --- | --- | --- |
| Frontend → app (`process/next`, `enriched`, `resume`) | user JWT (cookie or bearer) | test-user login | yes (`GO/internal/auth`) |
| App → Storage: read the instance in the request, read it again after the wait | **user** | | yes |
| App → PDP (action check, `enriched` actions) | user's claims in the XACML request; the call itself needs a platform access token in real environments [unverified] | emulated, permits all | client exists, not wired (`GO/internal/authorization`) |
| App → Storage: gateway data reads in the request | **service owner** (`ProcessEngine.cs:505-511`) | | no |
| App → Storage: every callback save and read | **service owner** | [captured] `GET {platform}/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write`, no auth, answers `text/plain` with the JWT. preview.15 fetches a new one before **every** service owner call (91 times in runs B and C, P26); Go caches it until shortly before `exp` | no; only in `GO/internal/platform/storage/integration_test.go:81` |
| App → engine | none | | no client |
| Engine → app callback | callback JWT (2.6) | through the front door, untouched | no |
| App → PDF generator | none on the call; the **service owner token** goes in the request as cookie `AltinnStudioRuntime` for the page the generator opens | emulated, ignores the body | no |
| PDF generator → app (renders the frontend) | service owner token in the cookie | not in minimal mode | org principals are accepted (`auth.KindServiceOwner`); the index page and `enriched` for an org principal are untested |
| `PlatformAccessToken` header | Storage requires it only for the file-scan policy (`ST/Program.cs:308-309`); .NET does not send it on Storage calls ([code] `DataClient.cs:1056-1072`, [captured]); the source sends none in localtest (`Internal/Auth/PlatformAccessTokenGenerator.cs:15-16`), preview.15 sends it to Register and Profile [captured] | | `GO/internal/platform/accesstoken` mints it; Register and Profile get it |

The service owner token in .NET: `AuthenticationMethod.ServiceOwner()` → `MaskinportenClient.GetAltinnExchangedToken`
with scopes `altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write`
(`Features/AuthenticationMethod.cs:20,38-43`, `Features/Maskinporten/MaskinportenClient.cs:162-163,293-296,346-369`).
In localtest (`GeneralSettings__HostName` is `local.altinn.cloud`) it calls `GetTestOrgToken` on the platform base
derived from the Storage endpoint; elsewhere it gets a Maskinporten token with the JWK from
`maskinporten-settings.json` in the secrets directory and exchanges it at `{authentication}/exchange/maskinporten`
(`?test=true` for `ttd`). The localtest token: RS256 with `kid`, `iss` the localtest OpenID issuer,
`urn:altinn:org=ttd`, `urn:altinn:orgNumber=991825827`, `urn:altinn:authenticatemethod=maskinporten`,
`urn:altinn:authlevel=3`, `scope`, `client_id: localtest`, `consumer: {"authority":"iso6523-actorid-upis","ID":"0192:991825827"}`,
30 min lifetime [captured, A-12 seq 608].

[captured] In the request part of `process/next`, preview.15 reads the gateway's data element a second time with
the org token (A-12 seq 603) after reading it with the user's token for validation (seq 601). On `reject` only the org
read happens (B-16).

M3 builds the localtest source only, behind an interface; Maskinporten is M4 (section 7).

What the service owner may do decides whether callbacks work in a real environment: the policy must grant the org
`write` in every task and at the end event, and `complete` when `onProcessEnd.confirm` is set. Storage always lets the
app's org commit a process change when the instance has no current task (`ST/Authorization/ProcessAuthorizer.cs:104-117,177-182`).
The example app's policy grants the org `read, write, instantiate, complete` without a task condition
(`GO/examples/form-app/App/config/authorization/policy.xml`). In localtest minimal mode the PDP permits everything
(`LT/localtest/Emulation/Authorization/AuthorizationEmulation.cs:8-12`), so no policy is exercised.

---

## 4. Storage calls

### 4.1 Calls made during a transition

| When | Call | Token | Go client |
| --- | --- | --- | --- |
| request: read | `GET instances/{p}/{g}`, keep `Instance-Version`, `Process-State-Version` headers | user | `GetInstance` exists; **versions missing** |
| request: gateway data | `GET instances/{p}/{g}/data/{id}` | service owner | `GetData` exists (token from context) |
| request: after the wait | `GET instances/{p}/{g}` | user | exists |
| callback: every save | `POST instances/{p}/{g}/mutations` | service owner | **missing** |
| callback: binary read | `GET instances/{p}/{g}/data/{id}/versions/{blobVersionId}`, fallback `GET .../data/{id}` with `If-Match: "<blobVersionId>"` | service owner | version read **missing**; M3 needs it only if a command reads a binary (it does not: the PDF is created, not read) |
| callback: after a replay | `GET instances/{p}/{g}` | service owner | exists |
| `GET process/history` | `GET instances/{p}/{g}/process/history` | user | **missing** (pass-through) |

Storage's own process endpoints (`PUT process`, `PUT process/instanceandevents`) exist and Go's client has them
(`UpdateProcess`, `UpdateProcessAndEvents`), but the v9 path does not use them; leave them unused.

What Storage refuses while `process.status` is `processing` (409, plain string "Process status did not match expected
status. Current status: 'processing'." [code]): instance delete, `complete`, `substatus`, `presentationtexts`,
`datavalues`, every data element create/update/delete, data lock, `sign`, `PUT process`; and the mutation endpoint
unless `expectedProcessStatus` matches.

### 4.2 `POST instances/{p}/{g}/mutations`

[code] `ST/Controllers/InstanceMutationsController.cs`, `src/platform/storage/src/Storage.Interface/Models/InstanceMutationRequest.cs`,
`InstanceMutationResponse.cs`; .NET client `Infrastructure/Clients/Storage/DataClient.cs:619-693`,
`Internal/Data/InstanceDataUnitOfWork.cs:797-1432`.

Headers:

```
Authorization: Bearer <service owner token>
If-Instance-Version-Match: 7
If-Process-State-Version-Match: 3
Idempotency-Key: <stepId, a GUID>            (requires If-Instance-Version-Match)
Content-Type: application/json               (or multipart/form-data, see below)
```

Body (Newtonsoft on both sides; property names camelCase):

```json
{
  "expectedProcessStatus": "processing",
  "createDataElements": [{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf",
                          "filename":"Go skjemaapp.pdf","refs":null,"generatedFromTask":"Task_Pdf",
                          "metadata":null,"userDefinedMetadata":null,"tags":null}],
  "updateDataElements": [{"dataElementId":"…","contentPartName":"update-<guid N>","expectedCurrentBlobVersion":"<blobVersionId>",
                          "contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,
                          "metadata":null,"userDefinedMetadata":null,"tags":null}],
  "deleteDataElements": [{"dataElementId":"…"}],
  "deleteInstance": {"hard": true},
  "dataValues": {"key": "value"},
  "presentationTexts": {},
  "addCompleteConfirmation": false,
  "processState": {"state": {"status":"processing","started":"…","startEvent":"StartEvent_1",
                             "currentTask":{"flow":3,"started":"…","elementId":"Task_2","name":"Bekreft",
                                            "altinnTaskType":"confirmation","ended":null,"validated":null,
                                            "flowType":"CompleteCurrentMoveToNext"},
                             "ended":null,"endEvent":null},
                   "events": [{"instanceId":"530001/…","instanceOwnerPartyId":"530001","eventType":"process_EndTask",
                               "created":"…","user":{"userId":30001,"authenticationLevel":3,"nationalIdentityNumber":"…"},
                               "processInfo":{…}}]}
}
```

[captured] What preview.15 sends (A-12 seq 609, 614, 622, 631): every key present, empty lists as `[]`,
`dataValues`/`presentationTexts` as `{}`, `deleteInstance: null`, `processState: null` when not set; inside
`processState.state` null fields are left out. Examples, in full in `exchanges/A-12-put-process-next.md`:

| Step | Body (besides the empty keys) | Headers |
| --- | --- | --- |
| Acquire | `{"expectedProcessStatus":"idle","processState":{"state":{"status":"processing",…Task_1…},"events":[]}}` | `If-Instance-Version-Match: 9`, `If-Process-State-Version-Match: 4`, `Idempotency-Key: <acquire step id>` |
| Commit | `{"expectedProcessStatus":"processing","processState":{"state":{…Task_Pdf, started…},"events":[process_EndTask, process_StartTask]}}` | versions 10/5 |
| PDF | multipart: part `mutation` `{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","generatedFromTask":"Task_Pdf",…}]}`, part `create-0` (`application/pdf`, `filename=Kvittering.pdf`) | versions 11/6 |
| Release | `{"expectedProcessStatus":"processing","processState":{"state":{"status":"idle","started","startEvent","ended","endEvent"},"events":[]}}` | versions 13/7 |

Go may leave out empty keys (`omitempty`); Storage's Newtonsoft model reads a missing key as null/empty
[code `InstanceMutationRequest.cs`; unverified on the wire for Go].

Rules ([code] controller lines in brackets):

- `expectedProcessStatus` absent = `idle` (lowercase only). Mismatch → 409 problem `type: "process_status_conflict"`
  [586-589, 681-699].
- At least one operation [164-167]. `processState` cannot be combined with data element operations [1723-1741].
- A create needs `dataType` and `contentPartName`, so every create has content and the body is multipart
  [1003-1011]. Multipart: the **first** part is a form field named `mutation` holding the JSON; then one file part per
  `contentPartName`, with that content type and optional filename; names must match exactly [1383-1490,1516-1634].
  .NET names them `create-{n}` and `update-{guid:N}` (`InstanceDataUnitOfWork.cs:946,973`). A JSON-only body is for
  saves without content.
- An update sends back the element's `refs` and `generatedFromTask`, or Storage drops them
  (`InstanceDataUnitOfWork.cs:983-991`).
- `deleteInstance` must be `hard: true` and standalone, except in the ending release save (ended process, no current
  task, `endEvent`, `status: idle`, `expectedProcessStatus: processing`, both versions, idempotency key) [1648-1721].
- `addCompleteConfirmation` needs the org token and the `complete` action [1762-1783]; Storage refuses it in the save
  that hard-deletes.
- Data type `taskIds` are checked against the **stored** current task: 409 `task_binding_conflict`; deleting an
  `autoDeleteOnProcessEnd` type is allowed after the end [`ST/Extensions/DataTypeExtensions.cs:65-117`]. So
  finalization (before commit) may write the leaving task's data and initialization (after commit) the entered
  task's, never the other way round.
- `dataValues`/`presentationTexts`: null or empty removes the key. .NET recomputes `dataFields`/`presentationFields`
  of the application metadata on every save; Go does not have them yet (section 7).

Response 200 (headers `Instance-Version`, `Process-State-Version`):

```json
{"instance": { …full instance… }, "createdDataElementIds": ["…"], "replayed": false}
```

| Status | Body | App does |
| --- | --- | --- |
| 200 `replayed: true` | current instance, the stored created ids | read the instance again, continue from it |
| 400 | string or problem | permanent (422 to the engine) |
| 403 | problem | **500** to the engine (retry) |
| 404 | string | 500 |
| 409 problem `process_status_conflict` | | acquire: superseded; elsewhere 422 in Go (.NET: an unhandled 500, P19) |
| 409 problem `task_binding_conflict`, 409 string (locked, key used on another instance) | | 422 |
| 412 problem `instance_version_mismatch` / `process_state_version_mismatch`; 412 string (blob version) | | acquire: superseded; elsewhere 422 "stale" |
| 503 problem `authorization_unavailable` | | 500 |

The Go client must expose the problem `type` (it already parses ProblemDetails into `httpx.Error.Problem`).

Instance events are saved only through `processState.events` in a mutation. Storage sets `status.isArchived = true`
and `status.archived = processState.ended` when a save first sets `ended` [866-879]. No other call archives.

Not used in v9 and not needed: data element locking. `locked` exists on create/update and is ignored for task-bound
types; task data locking was removed in v9 (`CHANGELOG.md`, PR 22100).

---

## 5. BPMN

### 5.1 What to read

[code] `Internal/Process/ProcessReader.cs`, `Internal/Process/Elements/**`.

| Element | Read |
| --- | --- |
| `bpmn:process` | children `startEvent`, `task`, `serviceTask`, `endEvent`, `sequenceFlow`, `exclusiveGateway`; anything else is ignored (so a `bpmn:userTask` is not a task to .NET) |
| every element | `@id`, `@name`, `incoming*`, `outgoing*` |
| `task`, `serviceTask` | `extensionElements/altinn:taskExtension` (namespace `http://altinn.no/process`): `taskType`; `actions/action` (text, `@altinn:type` `processAction` default or `serverAction`); `pdfConfig/{filenameTextResourceKey, autoPdfTaskIds/taskId*}`; (`signatureConfig`, `paymentConfig`, `eFormidlingConfig`, `subformPdfConfig`: not in M3) |
| `exclusiveGateway` | `@default`; `extensionElements/altinn:gatewayExtension/altinn:connectedDataTypeId` |
| `sequenceFlow` | `@id`, `@sourceRef`, `@targetRef`, `conditionExpression` text (a JSON expression); `@altinn:flowtype` is read by .NET and never used (P13): ignore |

Go today (`GO/internal/appfiles/bpmn.go`) keeps the start event, tasks with type and actions, and throws the flows
away; any element whose name ends in `Task` is a task (so `userTask` counts, unlike .NET). M3 keeps that leniency for
reading but **startup rejects any task element other than `task` and `serviceTask`**, to match .NET's view of the
graph.

### 5.2 Startup checks

From `Internal/Process/ProcessTaskConfigurationValidationService.cs` and `PdfServiceTask.cs:52-63,126-146`, the ones
that apply to M3. Every finding is collected and the app refuses to start with all of them:

1. every task has a non-blank `taskType`; the type is one the runtime has (`data`, `confirmation`, `feedback`,
   `pdf`); `pdf` must be a `bpmn:serviceTask`, the others `bpmn:task`;
2. a `pdf` task has `autoPdfTaskIds` with a non-blank id, or `ui/{taskId}/Settings.json` names a `pdfLayoutName`
   that exists;
3. gateways: a condition on the default flow is an error; if any outgoing flow of a gateway has a condition, every
   non-default outgoing flow must have one;
4. every condition parses as an expression (Go addition: .NET finds a bad expression when it is evaluated);
5. Go additions: every flow's source and target exist; every element except end events has an outgoing flow; a
   gateway's `<outgoing>` list equals the flows whose `sourceRef` is the gateway (P10 makes .NET read the first for
   gateways and the second for tasks); `connectedDataTypeId` names a data type; a data type in `ref-data-as-pdf` role
   exists when a `pdf` task exists (6.6).

### 5.3 Navigation and gateways

[code] `Internal/Process/ProcessNavigator.cs:36-152`, `Internal/Process/ExpressionsExclusiveGateway.cs:47-125`.

```
next(from, action):
  targets = targets of flows with sourceRef == from
  result = flatten(resolve(t) for t in targets)
  len(result) == 1 → it; 0 → error "no next element"; > 1 → error "multiple next elements"
resolve(element):
  not an exclusiveGateway → [element]
  flows = outgoing flows of the gateway; default = the flow whose id is @default (may be none)
  if any flow has a condition:
     valid = [f in flows, f != default, eval(f.condition) is JSON true]   // a flow without condition counts as valid
  else:
     valid = [f in flows, f != default]                                  // (.NET: app gateway code here; D6)
  len(valid) == 1 → resolve(target of valid[0])
  len(valid) > 1 → error
  len(valid) == 0 → default ? resolve(target of default) : error
```

Evaluating a condition:

- Data: `connectedDataTypeId` of the gateway, else the `defaultDataType` of the UI folder of the **task being
  left** (`instance.process.currentTask.elementId`, also for a gateway behind a gateway), else none. The data element
  is the first element of that type, or none. A `["dataModel","x"]` without a data element fails (500 in .NET). In Go:
  `layout.NewState(nil, data).NewContext(nil, dataElementID)` and `state.Evaluate(cond, ctx, nil)`
  (`GO/internal/layout`), with a `layout.Data` whose `GatewayAction()` returns the action and whose `FormData` reads as
  the service owner.
- `["gatewayAction"]` returns the request's `action` (`"reject"`, `"confirm"`), or null when the request had none.
- **No hidden data removal** before gateway evaluation (`ExpressionsExclusiveGateway.cs:54-59` passes no task, so no
  layouts). Go mirrors this.
- The result counts as true only when it is the JSON boolean `true` (`:106`). Go: `v.AsBool()` with `ok`, not
  `BoolLoose`.
- Errors are a 500 "Could not prepare the next process transition." for the user (`ProcessEngine.cs:519-535`).

### 5.4 The transition and its events

[code] `ProcessEngine.cs:856-1021`.

Given the old process state and the target:

| Field | Value |
| --- | --- |
| new `started`, `startEvent` | copied |
| target is a task | `currentTask = {flow: old.flow + 1, elementId, name (BPMN @name), altinnTaskType, flowType: reject ? "AbandonCurrentMoveToNext" : "CompleteCurrentMoveToNext"}`; `started` stamped at acquire |
| target is an end event | `currentTask: null`, `endEvent: <id>`; `ended` stamped at acquire |
| `currentTask.ended` | **never set** by .NET (P14); Go mirrors |
| `status` | set by the steps, not by the transition |

Events, in order, each `{instanceId, instanceOwnerPartyId, eventType, created, user, processInfo}`:

| Event | When | `processInfo` |
| --- | --- | --- |
| `process_EndTask` (or `process_AbandonTask` on reject) | the old element is a task | the **old** state |
| `process_StartTask` | target is a task | the new state, with `currentTask.started` = the stamp |
| `process_EndEvent`, then `Submited` | target is an end event | the new state, with `ended` = the stamp |

`created` = `executionReferenceTime` of the acquire callback; `user` from the actor: user
`{userId, nationalIdentityNumber, authenticationLevel}`, system user `{systemUserId, systemUserOwnerOrgNo,
systemUserName, authenticationLevel}`, org `{orgId, authenticationLevel}`. Both are null in the enqueued payload (so
the fingerprint is stable, 2.2) and set by the acquire.

Storage stores them; `GET process/history` maps them to `{"processHistory":[{"eventType","elementId","occured","started","ended","performedBy"}]}`.
[captured C-27] That mapping shows only the last visit of each task, with `occured` equal to the process start for
every entry (P27); the app passes it on unchanged, and so does Go.

[captured] Events Storage holds after run A (`engine-records/A-storage-instanceevents.json`): from instantiation
`process_StartEvent`, `process_StartTask` (Task_1); then `process_EndTask` (Task_1), `process_StartTask` (Task_Pdf),
`process_EndTask` (Task_Pdf), `process_EndEvent`, `Submited`, plus Storage's own data events. A reject adds
`process_AbandonTask`.

---

## 6. Task end and task start

### 6.1 Validation gate

At `process/next` on a data or feedback task, before anything is enqueued (1.3 step 6):

- run every validator of the task: Required, Expression, schema (`DataAnnotations`, on a copy without hidden data),
  and the app's (`a.Validate`, `a.Task(..).Validate`), with no `ignoredValidators` and no incremental filter;
- block on any issue with severity Error; answer 409 with **all** issues (1.3);
- confirmation tasks validate too (the task's data types' validators run; usually there are none);
- not for an allowed `reject`, not for service tasks;
- .NET does not write `currentTask.validated`; Go does not either.

Difference to watch ([`docs/m2-result.md`](../docs/m2-result.md)): Go's schema validation raises what the frontend
raises (`enum`, `format`, `minItems`), more than .NET's data annotations, so a Go app can refuse data a .NET app
accepts. The frontend has raised the same issues already, so the user has seen them before submitting.

### 6.2 Hidden data removal (`CommonTaskFinalization`)

For each form data element of the leaving task's data types (`taskIds` contains the task, `appLogic.classRef` set):

1. remove `altinnRowId` from every row (`GO/formdata` `RemoveRowIDs`);
2. when `AppSettings__RemoveHiddenData` is not `false` (default **true**, `Configuration/AppSettings.cs:92`) and the
   task has a UI folder with layouts: `layout.State.RemoveHiddenData(formdata.DeleteRow, true)` on the task's state,
   language unset (.NET passes none, P15);
3. stage the changed documents.

`DeleteRow` removes the row and shifts later rows; `evaluateRemoveWhenHidden: true` also removes fields of components
with `removeWhenHidden`. This is the only place data is removed: at PATCH and on gateways nothing is removed. Shadow
fields (`shadowFields.prefix`, `saveToDataType`) are not in M3.

### 6.3 Data element locking

None in v9 (4.2). Storage's `taskIds` check is what stops writes to a task's data once the process left it.

### 6.4 Auto-create at task start (`CommonTaskInitialization`)

The rule of [`hooks.md`](hooks.md#auto-created-data), which matches .NET
(`Internal/WorkflowEngine/Commands/ProcessNext/TaskStart/CommonTaskInitialization.cs:56-86`): for every data type with
`appLogic.autoCreate` whose `taskIds` contain the entered task and that the instance has no element of: create the
document (Go: `DocumentSource.New`), run prefill (not in Go yet), the instantiation hooks (.NET runs
`IInstantiationProcessor.DataCreation` here on **every** task start; Go's `OnInstantiate` runs only at instantiation,
section 9 Q6), stage the element, then run calculations on the created elements.

Go has the logic in `autoCreateForTask` (`GO/internal/api/instances.go:287`), which today also saves with the user's
token. WP5 splits it into "decide and build" (pure, used by both instantiation and the callback) and "save" (the
caller's).

`CleanupGeneratedFromTask` runs before it and deletes what an earlier visit to the same task generated (data with a
reference `{relation: "GeneratedFrom", valueType: "Task", value: <taskId>}`, set by Storage from `generatedFromTask`).

### 6.5 Presentation texts and data values

.NET derives `presentationTexts` and `dataValues` from form data on every save, from `presentationFields` and
`dataFields` in the application metadata (`InstanceDataUnitOfWork.cs:1240-1324`). Go does not derive them at all
today (also not on PATCH). Not part of the process; listed in section 7.

### 6.6 PDF (`pdf` service task, `ExecuteServiceTask`)

[code] `Internal/Process/ProcessTasks/ServiceTasks/PdfServiceTask.cs`, `Internal/Pdf/PdfService.cs:142-322`,
`Infrastructure/Clients/Pdf/PdfGeneratorClient.cs:105-157`, `Internal/Pdf/PdfFileNameResolver.cs:28-43`.

1. Language: the actor's language from the token, else `nb`.
2. URL of the page to render: `{ExternalAppBaseUrl}instance/{party}/{guid}/{pdfTaskId}?pdf=1&lang={lang}` and then
   `&task={id}` per `autoPdfTaskIds` (not escaped, P16). `ExternalAppBaseUrl` is `GeneralSettings__ExternalAppBaseUrl`,
   default `http://{HostName}/{org}/{app}/`, lowercased.
3. `POST {PlatformSettings__ApiPdf2Endpoint}` (localtest `http://pdf.local.altinn.cloud:8000/pdf`), camelCase JSON:

   ```json
   {"url":"http://local.altinn.cloud:8000/ttd/go-form-app/instance/530001/<guid>/Task_Pdf?pdf=1&lang=nb&task=Task_1",
    "options":{"displayHeaderFooter":false,"headerTemplate":"<div/>","footerTemplate":"<div/>","printBackground":true,
               "format":"A4","margin":{"top":"0.75in","left":"0.75in","bottom":"0.75in","right":"0.75in"}},
    "setJavaScriptEnabled":true,"waitFor":"#readyForPrint",
    "cookies":[{"name":"AltinnStudioRuntime","value":"<service owner token>","domain":"local.altinn.cloud","sameSite":"Lax"}]}
   ```

   [captured A-12 seq 619] exactly this body (url
   `http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/{g}/Task_Pdf?pdf=1&lang=nb&task=Task_1`),
   plus a first cookie `{"name":"altinn-telemetry-traceparent","value":"00-<trace>-<span>-01",…}`; no `Authorization`
   header; `Content-Type: application/json; charset=utf-8`. Go sends the trace cookie only when it has a trace.
   Response: the PDF bytes (`application/pdf`). Non-2xx → retryable failure (500 to the engine).
4. Stage `ref-data-as-pdf`, `application/pdf`, file name from `filenameTextResourceKey` or the text
   `pdf.default_file_name` (built-in default `"{appName}.pdf"`), text variables resolved, made a file name, `.pdf`
   appended when missing; `generatedFromTask: <pdf task id>`.
5. Save (multipart mutation), then plan the next transition from the PDF task and enqueue it (2.3).

What the app must serve for the render: the frontend at `/{org}/{app}/instance/{p}/{g}/{task}?pdf=1`, and every API
call the frontend makes in PDF mode (`enriched`, `bootstrap-form/{folder}?pdf=true` for each task in `task=`,
`api/v1/texts/{lang}` when the language differs, parties), **for a service owner principal from the cookie**. The
frontend waits for `#readyForPrint` (`FE/components/ReadyForPrint.tsx:60-114`).

**In the localtest minimal stack the PDF service is emulated**: it returns the same 602-byte one-page PDF for every
request and never opens the app (`LT/localtest/Emulation/Pdf/PdfEmulation.cs:28-40`). So the request shape and the
storing can be verified, the rendering cannot (section 9).

[captured] The stored element: `dataType: "ref-data-as-pdf"`, `filename: "Kvittering.pdf"` (text `pdf.filename` of
the reference app), `references: [{"value":"Task_Pdf","relation":"GeneratedFrom","valueType":"Task"}]`, created by
the org (`createdBy: 991825827`). The data type is declared without `taskIds` and without `appLogic`:
`{"id":"ref-data-as-pdf","allowedContentTypes":["application/pdf"],"maxCount":0,"minCount":0}`. Without `taskIds`
Storage lets it be created in any task. Config in
`docs/m3-reference/config/applicationmetadata.json`.

### 6.7 Instance events and process end

- Process events are saved by `CommitProcessState` (5.4). Go's instantiation today saves none (`process_StartEvent`,
  `process_StartTask` are written by .NET's instantiation commit); M3 leaves that as is (D5, section 7).
- At the end: `CommitProcessState` with the ended state (Storage archives), `DeleteDataOnProcessEnd`,
  `ConfirmCompleteOnProcessEnd` when `onProcessEnd.confirm`, `ReleaseProcessingStatus` (hard delete with
  application-level `autoDeleteOnProcessEnd`).
- After the end, `enriched` reports `workflow: {"status":"idle"}` without asking the engine; `process/next` answers
  409 "Process is ended.".
- The receipt is the frontend's own page (1.1); the backend serves nothing extra for it.

---

## 7. Minimum for a form app, and what is left out

| Feature | M3 | Reason |
| --- | --- | --- |
| `PUT process/next`, with and without action | **yes** | the submit |
| `GET enriched` with `workflow`, `elementType`, `processTasks` | **yes** | the frontend's only source of process state |
| `POST process/resume` | **yes** | the frontend's retry after a failed service task (`FE/features/process/service/ServiceTaskFailed.tsx:59-87`) |
| `GET process` | yes, small | not used by the frontend, but public API and cheap once `enriched` exists |
| `GET process/history` | yes, pass-through | cheap |
| BPMN: start, end, `task`, `serviceTask`, exclusive gateways with conditions, default flows | **yes** | |
| Task types `data`, `confirmation`, `feedback` | **yes** | no stages; only the allowed-action table differs |
| `pdf` service task | **yes** | the template ends with it |
| Validation gate, hidden data removal, auto-create at task start | **yes** | |
| `reject` with `gatewayAction` | **yes** | small: one flag through the transition |
| Callback route, token, state, the M3 command keys (2.8) | **yes** | |
| Service owner token: localtest | **yes** | |
| Service owner token: Maskinporten | M4 | needs Maskinporten client and secrets; no test environment for Go yet |
| Instantiation through the engine (acquire, commit with `process_StartEvent`/`process_StartTask` events, auto-create as service owner) | later | Go's in-request instantiation works; the difference is the missing start events and the creating identity of the first data element (D5) |
| Gateway right after the start event | later | needs gateway evaluation at instantiation, with no data (`instance.Data` is null there) |
| App gateway code (`IProcessExclusiveGateway`) | later | D6 |
| User actions (`IUserAction`) on `process/next`, server actions (`POST actions`) | later | no API designed; `confirm` and `reject` need none |
| Process hooks (task starting/ending/abandoning, process ended) | later | D7; the planner has the slots |
| Altinn events, instantiation notification, auxiliary workflows | later | D8 |
| `signing`, `payment` task types | later | each brings its own platform clients (README "Effort") |
| `eFormidling`, `fiksArkiv`, `subformPdf` service tasks; custom service tasks with stages; deferral; mailboxes | later | only the `pdf` task, one stage, no defer |
| Shadow fields | later | few apps |
| `presentationFields`, `dataFields` | later | not process; also missing on PATCH |
| `ConfirmCompleteOnProcessEnd`, `DeleteDataOnProcessEnd`, `autoDeleteOnProcessEnd` | yes | small, and part of the process end |
| Service task without workflow (v8 restart path) | never | only for v8 instances |
| Byte compatibility of state with .NET | never (D3) | |

---

## 8. Build plan

Six work packages. WP1, WP2, WP3 and the config part of WP6 have no dependency on each other and can start at once;
WP4 and WP5 start against the agreed signatures below with fakes and are integrated last. Every package runs
`gofmt -l . ; go vet ./... ; go test -race -count=1 ./...` green and adds no dependency without asking.

| WP | Owns (files) | Depends on | Order |
| --- | --- | --- | --- |
| WP1 BPMN model, navigation, transition, plan | `internal/appfiles/bpmn.go` (+ tests), new `internal/process/` | – | 1 |
| WP2 Engine client, callback token, signed state, app codes | new `internal/platform/workflowengine/`, new `internal/workflow/` | – | 1 |
| WP3 Storage additions, service owner token, PDF client | `internal/platform/storage/` (+ `storagetest`), new `internal/platform/orgtoken/`, new `internal/platform/pdf/` | – | 1 |
| WP4 Process API (request side) and wiring | `internal/api/process.go`, `process_wait.go`, `process_status.go` (new), `internal/api/api.go`, `stubs.go`, `instances.go` (`handleEnriched` only), `instances_wire.go`, `instances_permissions.go`, `internal/config/config.go`, `app/app.go` | WP1–3 signatures | 2 |
| WP5 Callback route and commands | `internal/api/callbacks.go`, `callback_commands.go`, `unitofwork.go`, `pdftask.go` (new); `instances.go` (`autoCreateForTask` split only) | WP1–3 signatures; WP4's `Deps` fields | 2 |
| WP6 Example app, smoke script, conformance | `examples/form-app/**`, `scripts/run-example.sh`, new `scripts/smoke-m3.sh`, `docs/m3-result.md` | config first (1); smoke last (3) | 1 and 3 |

`instances.go` is touched by WP4 (`handleEnriched`) and WP5 (`autoCreateForTask`): different functions; WP5 moves
`autoCreateForTask` and `autoCreated` into a new file `internal/api/autocreate.go` first thing and WP4 does not touch
them. `api.go` belongs to WP4; WP5 tells WP4 the `Deps` fields it needs (below, already agreed).

### WP1: BPMN model, navigation, transition, plan

Pure code, no I/O. Owns `internal/appfiles/bpmn.go` and `internal/process/`.

`appfiles` additions (existing `Process.StartEvent`, `Tasks`, `Task(id)`, `TaskIDs()`, `FirstTask()` keep working):

```go
package appfiles

type ElementKind uint8

const (
	KindStartEvent ElementKind = iota + 1
	KindEndEvent
	KindTask        // bpmn:task
	KindServiceTask // bpmn:serviceTask
	KindExclusiveGateway
	KindOther // any other element; startup rejects it when a flow reaches it
)

type Element struct {
	ID, Name string
	Kind     ElementKind
	Incoming []string // flow ids from <incoming>
	Outgoing []string // flow ids from <outgoing>
}

type SequenceFlow struct {
	ID, Source, Target string
	Condition          json.RawMessage // the conditionExpression text, trimmed; nil when absent
}

type Gateway struct {
	ID, Name            string
	Default             string // flow id, "" when none
	ConnectedDataTypeID string
}

type PDFConfig struct {
	FilenameTextResourceKey string
	AutoPDFTaskIDs          []string
}

// Task gains:
//   Kind ElementKind   // KindTask or KindServiceTask
//   PDF  *PDFConfig    // pdfConfig, nil when absent

// Process gains:
//   ID        string
//   Elements  map[string]Element
//   Flows     []SequenceFlow // file order
//   Gateways  []Gateway
//   EndEvents []string
func (p *Process) Element(id string) (Element, bool)
func (p *Process) Gateway(id string) *Gateway
func (p *Process) FlowsFrom(id string) []SequenceFlow // sourceRef == id, file order
```

`process` package:

```go
package process

// Model is the process definition checked and ready to navigate. Built once at startup.
type Model struct{ /* unexported */ }

// TaskTypes says which task types the runtime has and whether each is a service task type.
type TaskTypes map[string]bool // "data": false, "confirmation": false, "feedback": false, "pdf": true

// NewModel parses the conditions and runs the startup checks of design/process.md 5.2. pdfLayout reports whether
// ui/{taskID}/Settings.json names an existing pdfLayoutName; dataTypeExists checks connectedDataTypeId.
func NewModel(p *appfiles.Process, types TaskTypes, pdfLayout func(taskID string) bool, dataTypeExists func(id string) bool) (*Model, error)

type TargetKind uint8

const (
	TargetTask TargetKind = iota + 1
	TargetServiceTask
	TargetEndEvent
)

type Target struct {
	ID, Name, TaskType string // TaskType empty for an end event
	Kind               TargetKind
}

type Gateway struct {
	ID                  string
	ConnectedDataTypeID string
}

// Condition evaluates one gateway flow condition. It returns true only for a JSON boolean true.
type Condition func(ctx context.Context, gw Gateway, cond expr.Expr) (bool, error)

// Next follows the flows from the element `from` through exclusive gateways (design/process.md 5.3).
func (m *Model) Next(ctx context.Context, from string, cond Condition) (Target, error)

func (m *Model) Task(id string) (*appfiles.Task, bool)
func (m *Model) Tasks() []*appfiles.Task       // file order, for processTasks
func (m *Model) IsServiceTask(id string) bool

// AllowedActions is ProcessEngineAuthorizer.GetActionsThatAllowProcessNext for the runtime's task types.
func AllowedActions(taskType string) []string
// RejectAllowed reports whether the task lists "reject" among its BPMN actions.
func (m *Model) RejectAllowed(taskID string) bool

// Transition is ProcessStateChange: the states before and after, and the events, with times and users unset.
type Transition struct {
	Old, New instance.ProcessState
	Events   []instance.InstanceEvent
	Target   Target
	Reject   bool
}

// Compute builds the transition from the current state to target (5.4).
func Compute(in *instance.Instance, target Target, action string) (Transition, error)

// Stamp sets started/ended and every event's created and user (ProcessEngine.ApplyExecutionContext).
func (t *Transition) Stamp(at time.Time, user instance.PlatformUser)

// Step is one engine step of a transition.
type Step struct {
	Key     string          // command key, e.g. "CommitProcessState"
	Payload json.RawMessage // command payload, nil when the command takes none
	Element string          // the processNextElement label, "" for none
}

type PlanOptions struct {
	RemoveHiddenData  bool // AppSettings__RemoveHiddenData
	ConfirmOnEnd      bool // applicationmetadata onProcessEnd.confirm
}

// Plan returns the steps of the primary workflow after AcquireProcessingStatus, in order (1.4, 2.8): end or abandon
// steps, CommitProcessState, start steps, the first service task step or ReleaseProcessingStatus, or the process end
// steps. Release reports whether the last step releases the instance.
func Plan(t Transition, o PlanOptions) (steps []Step, release bool)

// Payload types, $type discriminator as in .NET.
type AcquirePayload struct {
	Type   string     `json:"$type"` // "acquireProcessingStatus"
	Change Transition `json:"processStateChange"`
}
// ... CommitPayload ("processStateChange"), InitPayload ("commonTaskInitialization"), ServiceTaskPayload
// ("executeServiceTask", ServiceTaskType, ItemIndex)

// Labels returns the workflow labels of 2.3.
func Labels(t Transition, instanceGUID string) map[string]string
// OperationID returns "Process next: {from} -> {to}".
func OperationID(t Transition) string
```

`Transition` must marshal as .NET's `ProcessStateChange`: `{"oldProcessState","newProcessState","events"}`.

Tests: table tests of `Next` for every rule in 5.3 (default only, one condition true, two true → error, none and no
default → error, chained gateways, `gatewayAction`, a flow without condition beside conditioned ones); every startup
check in 5.2 with the message; `Compute` and `Stamp` against the [captured] commit payloads in
`docs/m3-reference/exchanges` (events, `flow`, `flowType`, timestamps); `Plan` against the captured step lists of the
four transitions; the existing `FirstTask` tests stay green. A golden test reads the reference app's
`docs/m3-reference/config/process.bpmn`.

Verifiable against the stack: nothing directly; WP6 runs it.

### WP2: engine client, callback token, signed state, app codes

Owns `internal/platform/workflowengine/` and `internal/workflow/`.

```go
package workflowengine

type Options struct {
	BaseURL string // PlatformSettings__ApiWorkflowEngineEndpoint, e.g. http://workflow-engine.local.altinn.cloud:8000/api/v1/
	HTTP    []httpx.Option
}

func New(o Options) (*Client, error)

type AppContext struct {
	Org                  string `json:"org"`
	App                  string `json:"app"`
	InstanceOwnerPartyID int    `json:"instanceOwnerPartyId"`
	InstanceGUID         string `json:"instanceGuid"`
	CallbackToken        string `json:"callbackToken"`
}

type EnqueueRequest struct {
	Labels    map[string]string `json:"labels,omitempty"`
	Context   AppContext        `json:"context"`
	Workflows []Workflow        `json:"workflows"`
}

type Workflow struct {
	Ref            *string   `json:"ref"`
	OperationID    string    `json:"operationId"`
	Steps          []Step    `json:"steps"`
	StartAt        *time.Time `json:"startAt"`
	State          *string   `json:"state"`
	DependsOn      []string  `json:"dependsOn"`
	Links          []string  `json:"links"`
	DependsOnHeads bool      `json:"dependsOnHeads"`
	IsHead         *bool     `json:"isHead"`
}

type Step struct {
	OperationID string            `json:"operationId"`
	Command     Command           `json:"command"`
	Labels      map[string]string `json:"labels"`
}

type Command struct {
	Type             string  `json:"type"` // "app"
	MaxExecutionTime *string `json:"maxExecutionTime"` // "00:10:00"
	WaitBudget       *string `json:"waitBudget"`
	Data             struct {
		CommandKey string  `json:"commandKey"`
		Payload    *string `json:"payload"`
	} `json:"data"`
}

type Enqueued struct {
	Workflows []struct {
		Ref        *string `json:"ref"`
		DatabaseID string  `json:"databaseId"`
		Namespace  string  `json:"namespace"`
	} `json:"workflows"`
	Replayed bool // 200 instead of 201
}

// Enqueue posts the request with the Idempotency-Key and Collection-Key headers. A 409 is ErrIdempotencyConflict,
// a 429 ErrBackpressure; other non-2xx are *httpx.Error.
func (c *Client) Enqueue(ctx context.Context, org, app, idempotencyKey, collectionKey string, r EnqueueRequest) (*Enqueued, error)

type Head struct {
	DatabaseID     string            `json:"databaseId"`
	Status         string            `json:"status"`
	Labels         map[string]string `json:"labels"`
	StepsCompleted *int              `json:"stepsCompleted"`
	StepsTotal     *int              `json:"stepsTotal"`
	CreatedAt      *time.Time        `json:"createdAt"`
	ResumedAt      *time.Time        `json:"resumedAt"`
	WaitingReason  *string           `json:"waitingReason"`
	FailedAttempts *int              `json:"failedAttempts"`
	FirstFailedAt  *time.Time        `json:"firstFailedAt"`
}

type Collection struct {
	Key, Namespace string
	Heads          []Head
	CurrentTime    *time.Time
}

// Collection is GET collections/{key}; nil, nil on 404.
func (c *Client) Collection(ctx context.Context, org, app, key string) (*Collection, error)

// Follow opens GET collections/{key}/events?until=Settled and calls fn for every snapshot until fn returns
// done, the stream settles, or ctx ends. It reconnects on errors (2.4). Optional in M3: WP4 polls Collection.
func (c *Client) Follow(ctx context.Context, org, app, key string, fn func(Collection) (done bool)) error

type WorkflowStatus struct { /* GET workflows/{id}: databaseId, operationId, overallStatus, labels, isHead, role,
	steps[{operationId, status, retryCount, errorHistory}] … */ }

func (c *Client) ListWorkflows(ctx context.Context, org, app string, q ListQuery) ([]WorkflowStatus, error)
func (c *Client) Workflow(ctx context.Context, org, app, id string) (*WorkflowStatus, error)
func (c *Client) Resume(ctx context.Context, org, app, id string, cascade bool) error

var ErrIdempotencyConflict, ErrBackpressure error
```

```go
package workflow

type AppCode struct {
	ID, Code            string
	IssuedAt, ExpiresAt time.Time
}

// Codes is the WorkflowEngineCallback list of app-codes.json, reread when the file changes.
type Codes interface {
	Signing(now time.Time) (AppCode, error)      // first non-expired in file order
	ByID(id string, now time.Time) (AppCode, bool) // also expired up to 5 minutes ago
}

// LoadCodes reads $dir/$file and validates it (2.6 startup rules).
func LoadCodes(dir, file string) (Codes, error)
func StaticCodes(codes ...AppCode) Codes // tests

type Actor struct {
	UserID                 *int    `json:"userId,omitempty"`
	OrgID                  *string `json:"orgId,omitempty"`
	AuthenticationLevel    *int    `json:"authenticationLevel,omitempty"`
	NationalIdentityNumber *string `json:"nationalIdentityNumber,omitempty"`
	SystemUserID           *string `json:"systemUserId,omitempty"`
	SystemUserOwnerOrgNo   *string `json:"systemUserOwnerOrgNo,omitempty"`
	SystemUserName         *string `json:"systemUserName,omitempty"`
	Language               string  `json:"language"`
}

// ActorFrom builds the actor of a request principal; an org that is not the app's service owner is an error (403).
func ActorFrom(p *auth.Principal, language string) (Actor, error)
// PlatformUser is the event user of 5.4.
func (a Actor) PlatformUser() instance.PlatformUser

func MintToken(codes Codes, instanceGUID string, actor Actor, commands []string, now time.Time) (string, error)

type TokenClaims struct {
	InstanceGUID string
	Actor        Actor
	Commands     []string
}

// ValidateToken checks a callback token for the route's instance and command (2.6). Any failure is ErrUnauthorized.
func ValidateToken(codes Codes, token, instanceGUID, commandKey string, now time.Time) (TokenClaims, error)

type FormData struct {
	ID       string          `json:"id"`
	DataType string          `json:"dataType"`
	Data     json.RawMessage `json:"data"`
}

type State struct {
	Instance            *instance.Instance `json:"instance"`
	InstanceVersion     int                `json:"instanceVersion"`
	ProcessStateVersion int                `json:"processStateVersion"`
	FormData            []FormData         `json:"formData"`
}

// Seal returns the envelope string {payload, signature, secretId}.
func Seal(codes Codes, s State, now time.Time) (string, error)
// Open verifies the envelope and checks that the state's instance is instanceID; any failure is ErrInvalidState.
func Open(codes Codes, sealed, instanceID string, now time.Time) (State, error)

var ErrUnauthorized, ErrInvalidState error
```

Tests: token round trip; each rejection (wrong guid, command not listed, expired code, unknown `secret_id`, wrong
alg, tampered); a token minted by .NET's algorithm from the captured `docs/m3-reference` token claims validates with
the localtest code; state round trip, tampered payload, other instance, expired code; `LoadCodes` startup rules and
reload; engine client against `httptest` for each status of 2.2 and an SSE stream with a reconnect and a 404 before
the stream; the enqueue body of the acquire against the captured one (field set and order of fields irrelevant).

Verifiable against the stack: `Enqueue` of a one-step workflow to a namespace nobody serves, then `Collection` and
`ListWorkflows` see it (and it retries 404s: cancel it with `POST workflows/{id}/cancel` afterwards); SSE stream of a
collection that exists.

### WP3: Storage additions, service owner token, PDF client

Owns `internal/platform/storage/`, `storagetest/`, new `internal/platform/orgtoken/`, `internal/platform/pdf/`.

```go
package storage

type Versions struct{ Instance, ProcessState int }

// GetInstanceVersioned is GetInstance plus the Instance-Version and Process-State-Version headers.
GetInstanceVersioned(ctx context.Context, instanceID string) (*instance.Instance, Versions, error)

type Mutation struct {
	ExpectedProcessStatus   instance.ProcessStatus      `json:"expectedProcessStatus,omitempty"`
	CreateDataElements      []CreateDataElement         `json:"createDataElements,omitempty"`
	UpdateDataElements      []UpdateDataElement         `json:"updateDataElements,omitempty"`
	DeleteDataElements      []DeleteDataElement         `json:"deleteDataElements,omitempty"`
	DeleteInstance          *DeleteInstance             `json:"deleteInstance,omitempty"`
	DataValues              map[string]*string          `json:"dataValues,omitempty"`
	PresentationTexts       map[string]*string          `json:"presentationTexts,omitempty"`
	AddCompleteConfirmation bool                        `json:"addCompleteConfirmation,omitempty"`
	ProcessState            *instance.ProcessStateUpdate `json:"processState,omitempty"`
}

type CreateDataElement struct {
	DataType          string               `json:"dataType"`
	ContentPartName   string               `json:"contentPartName"`
	ContentType       string               `json:"contentType,omitempty"`
	Filename          string               `json:"filename,omitempty"`
	Refs              []string             `json:"refs,omitempty"`
	GeneratedFromTask string               `json:"generatedFromTask,omitempty"`
}

type UpdateDataElement struct {
	DataElementID              string   `json:"dataElementId"`
	ContentPartName            string   `json:"contentPartName,omitempty"`
	ExpectedCurrentBlobVersion string   `json:"expectedCurrentBlobVersion,omitempty"`
	ContentType                string   `json:"contentType,omitempty"`
	Filename                   string   `json:"filename,omitempty"`
	Refs                       []string `json:"refs,omitempty"`
	GeneratedFromTask          string   `json:"generatedFromTask,omitempty"`
}

type DeleteDataElement struct{ DataElementID string `json:"dataElementId"` }
type DeleteInstance struct{ Hard bool `json:"hard"` }

type MutationPart struct {
	Name, ContentType, Filename string
	Content                     []byte
}

type MutationOptions struct {
	IfInstanceVersion     int    // required with IdempotencyKey
	IfProcessStateVersion int
	IdempotencyKey        string // the engine step id
}

type MutationResult struct {
	Instance              *instance.Instance `json:"instance"`
	CreatedDataElementIDs []string           `json:"createdDataElementIds"`
	Replayed              bool               `json:"replayed"`
	Versions              Versions           `json:"-"`
}

// Mutate posts JSON when parts is empty and multipart (first part "mutation") otherwise. It is not retried.
// Errors are *httpx.Error; ProblemType(err) gives the problem "type" ("process_status_conflict", ...).
Mutate(ctx context.Context, instanceID string, m Mutation, parts []MutationPart, o MutationOptions) (*MutationResult, error)

// ProcessHistory is GET instances/{id}/process/history, returned as Storage sent it.
ProcessHistory(ctx context.Context, instanceID string) (json.RawMessage, error)

func ProblemType(err error) string
```

The three methods join the `API` interface. `storagetest.Fake` implements them with Storage's rules that the commands
rely on: version fences (412), `expectedProcessStatus` (409 `process_status_conflict`), idempotency replay
(`replayed: true` for the same key and previous version), `processState` not combined with data operations (400),
create needs a part (400), archive on first `ended`, events kept and returned by `ProcessHistory`. It also starts
returning versions from `GetInstanceVersioned` that increase on every write.

```go
package orgtoken

// Source gives a service owner token for the app's org.
type Source interface {
	Token(ctx context.Context) (string, error)
}

// NewLocaltest fetches GET {platformBase}Home/GetTestOrgToken?org={org}&authenticationLevel=3&scopes={scopes}
// and caches the token until 60 s before its exp.
func NewLocaltest(platformBase, org string, scopes []string, http ...httpx.Option) (Source, error)

// DefaultScopes: altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write
var DefaultScopes []string
```

```go
package pdf

type Cookie struct {
	Name, Value, Domain string
	SameSite            string `json:"sameSite"`
}

type Request struct { /* the JSON of 6.6 step 3 */ }

// NewRequest fills the .NET defaults (A4, 0.75in margins, #readyForPrint, printBackground).
func NewRequest(pageURL string, cookies []Cookie) Request

type Client struct{ /* unexported */ }
func New(endpoint string, http ...httpx.Option) (*Client, error) // PlatformSettings__ApiPdf2Endpoint
func (c *Client) Generate(ctx context.Context, r Request) ([]byte, error)
```

Tests: the fake and the real Storage pass the same contract tests (extend `storagetest.Contract`): acquire-like
mutation idle→processing, commit with events, release, a multipart create with `generatedFromTask`, replay with the
same key, a stale version (412), `process_status_conflict`; `orgtoken` against `httptest` and the cache;
`pdf.Generate` against `httptest` and the request JSON against the captured one.

Verifiable against the stack: the contract tests run against localtest Storage with the localtest org token (as
`integration_test.go` does today); `orgtoken.NewLocaltest` against the front door; `pdf.Generate` against the
emulator (602 bytes, `%PDF`).

### WP4: process API (request side) and wiring

Owns `internal/api/process.go`, `process_wait.go`, `process_status.go` (new), `api.go`, `stubs.go`,
`instances.go` (`handleEnriched` only), `instances_wire.go`, `instances_permissions.go`, `internal/config/config.go`,
`app/app.go`.

`Deps` gains (WP5 uses the same fields):

```go
	Process     *process.Model
	Engine      Engine            // *workflowengine.Client satisfies it; tests fake it
	Codes       workflow.Codes
	OrgToken    orgtoken.Source
	PDF         PDFGenerator      // *pdf.Client
	Authorizer  authorization.Authorizer
	Now         func() time.Time  // tests
```

with `Engine` and `PDFGenerator` small interfaces in `internal/api` (the methods of WP2/WP3 that the handlers call).

Config (`internal/config`): `AppSettings__RemoveHiddenData` (default true), `RUNTIME_APP_SECRETS_DIR`,
`RUNTIME_APP_SECRETS_APPCODES_FILENAME`, `PlatformSettings__ApiPdf2Endpoint`, `PlatformSettings__ApiAuthorizationEndpoint`
(for the PDP client), `PdfGeneratorSettings__AppPdfPagePathTemplate` is not needed (fixed). The app refuses to start
when the app codes cannot be loaded, as .NET does.

Routes (replace the stubs):

| Route | Handler |
| --- | --- |
| `PUT /instances/{p}/{g}/process/next` | 1.3, with `?language`/`?lang`, `?returnInstance`, empty or JSON body `{action?, actionOnBehalfOf?}` (`actionOnBehalfOf` ignored) |
| `POST /instances/{p}/{g}/process/resume` | 2.9 rule 8 |
| `GET /instances/{p}/{g}/process` | `AppProcessState` |
| `GET /instances/{p}/{g}/process/history` | pass-through |

```go
// process_status.go: the workflow part of enriched and GET process (1.5), from GET collections/{guid}.
type workflowStatus struct {
	Status         string          `json:"status"` // idle | processing | failed
	TargetTask     string          `json:"targetTask,omitempty"`
	Retrying       bool            `json:"retrying,omitempty"`
	Progress       *progress       `json:"progress,omitempty"`
	StartedAt      *time.Time      `json:"startedAt,omitempty"`
	ResumedAt      *time.Time      `json:"resumedAt,omitempty"`
	WaitingReason  string          `json:"waitingReason,omitempty"`
	FailedAttempts int             `json:"failedAttempts,omitempty"`
	FirstFailedAt  *time.Time      `json:"firstFailedAt,omitempty"`
	CurrentTime    *time.Time      `json:"currentTime,omitempty"`
	Failure        *workflowFailure `json:"failure,omitempty"`
}
func (s *Server) resolveWorkflowStatus(ctx context.Context, in *instance.Instance) (workflowStatus, error)

// process_wait.go
type chainOutcome struct {
	Settled bool             // all heads completed
	Parked  bool             // 202
	Failure *workflowFailure // nil on success
}
func (s *Server) waitForChain(ctx context.Context, org, app, guid, anchorWorkflowID string) (chainOutcome, error)
```

The request part runs the gateway reads with the service owner token: `storage.WithUserToken(ctx, orgToken)` around
the `layout.Data` used for conditions.

Authorization (D4): `Authorizer.Authorize` per 1.3 step 3; `taskPermissions` (`instances_permissions.go`) switches to
`Authorizer.AuthorizeActions(read, write, task actions)` when an authorizer is configured, and keeps today's assumed
flags when not (tests, and as the fallback the owner may choose).

`enriched` changes: `elementType` from the BPMN (`ServiceTask` for `serviceTask`), `processTasks` from
`process.Model.Tasks()`, `workflow` from `resolveWorkflowStatus` (5 s budget; idle without asking the engine when
the process has ended or not started).

Tests (fakes for engine, Storage, PDP): each row of the 1.1 and 1.3 tables; validation 409 body; `retrying`,
`resumeRequired`, `instance-processing`, `concurrentTransition` (engine 409), `instanceChanged` (settled but not
moved), 504 after the deadline (use a short deadline in tests), 202 when parked; the acquire enqueue body and key;
empty body vs `{"action":"confirm"}`; `reject` not listed in BPMN → normal next with validation (P1 mirrored or not:
see Q3); `enriched` with each workflow status.

Verifiable against the stack: only together with WP5 (the engine calls back). Alone: `process/next` with a validation
error answers the 409 without enqueueing.

### WP5: callback route and commands

Owns `internal/api/callbacks.go`, `callback_commands.go`, `unitofwork.go`, `pdftask.go`, `autocreate.go` (moved from
`instances.go`).

```go
// callbacks.go
// POST /{org}/{app}/instances/{p}/{g}/workflow-engine-callbacks/{commandKey}; not behind needAuth, no CSRF
// (the engine sends a bearer token, which auth.Middleware leaves unvalidated as an Altinn token: the handler
// validates it with workflow.ValidateToken).
func (s *Server) handleCallback(w http.ResponseWriter, r *http.Request)

type callbackPayload struct {
	CommandKey             string          `json:"commandKey"`
	Payload                *string         `json:"payload"`
	WorkflowID             string          `json:"workflowId"`
	StepID                 string          `json:"stepId"`
	ExecutionReferenceTime time.Time       `json:"executionReferenceTime"`
	State                  *string         `json:"state"`
	RetryCount             int             `json:"retryCount"`
	ExecutionDeadline      *time.Time      `json:"executionDeadline"`
	DeferCount             int             `json:"deferCount"`
}

// command is one command key.
type command interface {
	Key() string
	Run(ctx context.Context, c *commandContext) commandResult
}

type commandContext struct {
	Payload   *string
	StepID    string
	WorkflowID string
	At        time.Time      // executionReferenceTime
	Actor     workflow.Actor
	Collection string        // Collection-Key header
	Work      *unitOfWork
}

type commandResult struct {
	Permanent error // 422 with nonRetryable
	Retryable error // 500
	Continue  *process.Transition // enqueue the next transition after the save (service task end)
}

// unitofwork.go: the staging area of one callback, saved with one Storage Mutate.
type unitOfWork struct{ /* instance, versions, documents from the state, staged ops */ }
func newUnitOfWork(st workflow.State, s *Server) *unitOfWork
func (u *unitOfWork) FormData(ctx context.Context, id string) (*formdata.Document, error)
func (u *unitOfWork) AddBinary(dataType, contentType, filename string, content []byte, generatedFromTask string)
func (u *unitOfWork) AddFormData(dataType string, doc *formdata.Document)
func (u *unitOfWork) Remove(id string)
func (u *unitOfWork) SetProcess(update instance.ProcessStateUpdate, expected instance.ProcessStatus)
func (u *unitOfWork) HardDelete()
func (u *unitOfWork) Confirm()
// Save builds the Mutation (diffing documents against the state), calls Mutate with the step id, applies the result
// or rereads on replay, and returns the new state.
func (u *unitOfWork) Save(ctx context.Context, stepID string) (workflow.State, error)

// autocreate.go: shared by instantiation (user token, saves itself) and CommonTaskInitialization (stages).
func (s *Server) autoCreatePlan(ctx context.Context, in *instance.Instance, taskID string) ([]autoCreated, error)
```

Commands: the M3 rows of 2.8, each in `callback_commands.go`, `ExecuteServiceTask` with the PDF part in `pdftask.go`.
The PDF page URL uses `GeneralSettings__ExternalAppBaseUrl`. The acquire callback enqueues the primary through the
same code path the request uses for the acquire (`process.Plan`, `workflow.MintToken`, `Engine.Enqueue`), with key
`process-next-dependent-{workflowId:N}`.

Every Storage call in a callback runs with `storage.WithUserToken(ctx, orgToken)`.

Tests: per command, with the fake Storage: what it stages, idempotency (run twice with the same step id: the second
is a replay and returns the same state), superseded acquire (409 and 412), a permanent failure → 422 + marker; the
route: 401 rows, 404 + marker for an unknown key listed in the token, 422 for missing or tampered state, 400 for a
body key that differs from the route; hidden data removal deletes a hidden row and a `removeWhenHidden` field; auto-create
skips an existing element; `CommitProcessState` refuses an invalid state; the release hard-deletes with
`autoDeleteOnProcessEnd`.

Verifiable against the stack: everything, with WP4 and WP6: the engine calls the Go app through the front door.

### WP6: example app, smoke script, conformance

Owns `examples/form-app/**`, `scripts/run-example.sh`, `scripts/smoke-m3.sh`, `docs/m3-result.md`.

1. (first, no dependencies) Give `examples/form-app` the process of the reference app in
   `docs/m3-reference/config/`: `Task_1` (data) → `Gateway_1` (`harKommentar == "ja"` → `Task_2`, default →
   `Task_Pdf`) ; `Task_2` (confirmation, actions `confirm`, `reject`) → `Gateway_2` (`gatewayAction == "reject"` →
   `Task_1`, default → `Task_Pdf`) ; `Task_Pdf` (`pdf`, `filenameTextResourceKey` `pdf.filename`, `autoPdfTaskIds`
   `Task_1`) → `EndEvent_1`. Copy from the reference: the `ref-data-as-pdf` data type, the policy (end user `read,
   write, delete, instantiate, confirm, reject`; org `read, write, instantiate, complete`), the `pdf.filename` text,
   and `ui/Task_2` (`defaultDataType: skjema`, two `ActionButton`s with `action: reject` and `action: confirm`; the
   first attempt in the capture failed because the frontend rejects a folder without `defaultDataType` and the
   component `Header`, see the reference README). Keep the example's Go hooks. `run-example.sh` exports
   `RUNTIME_APP_SECRETS_DIR`, `RUNTIME_APP_SECRETS_APPCODES_FILENAME`, `PlatformSettings__ApiPdf2Endpoint` and
   `GeneralSettings__ExternalAppBaseUrl`, with the localtest code (2.6) written to `scripts/.run/secrets/app-codes.json`.
2. (last) `scripts/smoke-m3.sh`: instantiate; PATCH; `process/next` with a required field empty → 409 with the
   issue; fill; `process/next` with `harKommentar = nei` → 200, ended, `ref-data-as-pdf` element present, `enriched`
   idle; a second instance through `Task_2`, `reject` back to `Task_1` (`flow` 4, `flowType`
   `AbandonCurrentMoveToNext`), `confirm` → ended; `process/history` lists the events; the engine's
   `GET workflows?collectionKey={guid}` shows the same workflows and steps as the .NET record in
   `docs/m3-reference/engine-records/`; PATCH during a transition answers 409 `instance-processing` (start a
   `process/next` in the background); `process/next` twice in parallel from the same version → both 200 with the
   same result.
3. A browser run with the standard frontend (as M1/M2): submit, the confirmation page, the receipt with the PDF link.
4. `docs/m3-result.md` with the comparison to `docs/m3-reference`.

---

## 9. Open questions and not verified

### Questions for the owner

| # | Question | Default in this design |
| --- | --- | --- |
| Q1 | Who authorizes the user's action at `process/next`? After the acquire every write is the service owner's, so Storage never checks the user's `write`/`confirm`/`reject` on the task. [`authorization.md`](authorization.md) says the runtime does not call the PDP | D4: the PDP client that exists (`internal/authorization`). Alternatives: Storage's planned "authorize actions on the instance read" (shape unknown), or a Storage endpoint that authorizes the action with the user's token |
| Q2 | May M3 depend on the workflow engine at all (README open question 1)? | yes; nothing in M3 works without it (D1) |
| Q3 | Mirror P1 (a `reject` the BPMN does not list is treated as an abandon when the user also has `write`)? | no: Go treats an unlisted `reject` as an unknown action, which needs `write`, validates and completes the task |
| Q4 | Go's callback state carries the instance in camelCase (.NET PascalCase). Is a .NET → Go switch of a running app ever required? | no (D3); then the state is Go's own |
| Q5 | Production service owner token: Maskinporten client in M4, or is there another way for an app to act as its org in a callback? | Maskinporten in M4 |
| Q6 | `IInstantiationProcessor.DataCreation` runs at every task start in .NET. Should Go's `OnInstantiate` hooks run for data auto-created at a later task, or get a separate "data created" hook? | not in M3: hooks run at instantiation only |
| Q7 | Instance events at instantiation (`process_StartEvent`, `process_StartTask`) are missing in Go (D5). Acceptable until instantiation moves into the engine? | yes |
| Q8 | The PDF render in a real environment opens the Go app with a service owner token. Does the owner want a run with real pdf3 (non-minimal localtest) in M3? | in M3 if the full stack runs on this VM (8 GiB) |
| Q9 | The engine contract is preview with one client. Contract tests on the engine side (`src/Runtime/workflow-engine-app/tests/.../Contract/`) cover .NET's model copies only. Does the Go client get a place there? | not in M3 |
| Q10 | An action that is neither in the task type's allowed set nor declared on the task (`{"action":"foo"}`) is accepted by .NET whenever the PDP permits it and `write` (P25, captured with the permit-all PDP). Refuse it? | yes: Go answers 403 as for an unauthorized action, before asking the PDP |

### Not verified

What rests on captured traffic and what on code:

| Part | Source |
| --- | --- |
| Frontend requests at submit, after a move, at the end; the `process/next` request and 200 body; the validation 409; "Process is ended." 409 | captured (runs A, B, C) and code |
| Step lists, operation ids, idempotency keys, labels, tokens' `commands`, callback headers and bodies, the acquire, commit, PDF and release mutations, the PDF request, the stamping | captured, all first-attempt successes |
| Retries, deferrals, every failure path (401, 404 + marker, 422, 500, 409 `concurrentTransition`, `retrying`, `resumeRequired`, `instanceChanged`, 202, 504), `process/resume`, replays at Storage, superseded acquire | **code only**: nothing failed in the capture |
| `GET collections/{g}/events` (SSE) | code only; preview.15 polls instead |
| Hidden data removal at task end, row id removal, auto-create at a later task | code only: the reference form had no hidden data, no rows and no data type bound to a later task |
| `onProcessEnd.confirm`, `autoDeleteOnProcessEnd`, `DeleteDataOnProcessEnd` deleting something | code only |
| Gateway with `connectedDataTypeId`, chained gateways, no valid flow | code only |

Not verified at all:

- The PDF render path: the localtest PDF service is an emulator; no page was rendered, no frontend in PDF mode was
  run against an app with a service owner cookie, for .NET or Go.
- Real authorization: the localtest PDP permits everything, so no policy rule (service owner `write` per task,
  `complete`, the user's `confirm`, a denied `foo`) was exercised.
- The `c2519eb667` form of the callback token (actor inside the token): the capture ran preview.15, whose token has
  `actor_sha256` instead.
- `"1.00:00:00"` and other TimeSpan values than `"00:10:00"`.
- Whether ASP.NET adds `type` and `traceId` to the 500/504 ProblemDetails bodies of `process/next`; the frontend does
  not read them.
- The frontend's built-in confirmation page (the reference Task_2 had its own layout), and the frontend's polling
  of `enriched` while a slow chain runs (every chain took under 210 ms).
- Engine behaviour under load, retention, the failure-storm breaker (on in the app host), rolling deploys.
- Storage's process-status gate per legacy endpoint (status code and body each), and whether `readstatus` is gated.
- Storage v0.39 (vendored in localtest-research, not running) changes error bodies to problem+json and adds
  `callerResult`; the Go client must accept both string and problem bodies.
- Maskinporten token exchange outside localtest.
