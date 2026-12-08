# 02 – Process engine, instance lifecycle and the app-developer extension model

Research for the Go runtime evaluation. Source: `Altinn/altinn-studio` at commit `c2519eb667` (app library version
`9.0.0-preview.*`). All paths are relative to the altinn-studio repo root unless they start with `apps/` or
`altinn-studio-docs/`. LOC numbers are `wc -l` on `*.cs` files, so they include comments and blank lines.

## Summary of conclusions

Framing from the decision maker: full feature parity is not needed. The Go runtime has to do enough to work with the
same backend services (Storage, PDP, the workflow engine, …) and the same frontend.

1. **Recommendation: target the workflow engine.** On `main` (v9) it is not an option but the only execution model.
   `AddWorkflowEngineIntegration()` is registered unconditionally (`Altinn.App.Core/Extensions/ServiceCollectionExtensions.cs`
   l. 223), there is no feature flag and no in-request fallback, and the app refuses to start without a
   `WorkflowEngineCallback` app code. The v8 in-request engine is no longer in the repo, and Storage's `processing`
   status and aggregate mutation endpoint are built for this model. Caveat: v9 is still `9.0.0-preview.*`, and the
   engine runs in prod for `ttd` only.
2. **The engine is a generic durable step runner, not a process engine.** It queues workflows in PostgreSQL, runs
   their steps in order, retries, defers, orders work per instance and holds mailboxes. It knows nothing about BPMN,
   tasks, gateways, authorization or Storage. For Altinn apps every step is the `app` command: an HTTP POST back to
   the app. So orchestration is *shared*: the engine owns durability and sequencing, the app owns all meaning.
3. **What the Go runtime must provide to the engine** (section 2): an enqueue client, an SSE reader for collection
   events, one callback endpoint that dispatches about 20 command keys, a callback JWT (HS256, app-minted), an
   HMAC-signed callback state, idempotent commands that stage changes and save once through Storage's
   `instances/{party}/{guid}/mutations`, and the response-code contract (200 / 200+defer / 401 / 404 / 409 / 422 /
   500). C# reference: `Internal/WorkflowEngine`, 96 files / 9 697 LOC, plus a 607-line callback controller.
4. **What the Go runtime is spared** compared with porting an in-app engine: a durable job system, retry and backoff,
   timers and polling loops, per-instance locking and ordering, crash recovery, waiting for external replies, and
   operator tooling (dashboard, resume/abandon, alerts). What is *not* spared: BPMN reading and navigation, the
   transition planner, hooks, task types, validation, authorization and events. BPMN support is small (start/end
   event, `task`, `serviceTask`, `exclusiveGateway`, sequence flows with expression conditions; navigator 158 lines).
5. **Minimum to work with the frontend and platform** (section 8.2): BPMN reader/navigator, transition planning,
   the engine integration, instance/data unit of work with Storage mutation, instantiation with prefill, validation,
   data write processors, the `pdf` service task, PDP authorization and the extension registry. Roughly 45 000–50 000
   LOC of C# to re-express, about half of Core + Api (judgement-based sum, see 8.2).
6. **Not needed for that** (sections 6 and 8.3–8.4): signing, payment, eFormidling, FIKS, correspondence,
   notifications, Maskinporten — about 24 000 LOC — plus copy instance, stateless apps, mailboxes/external stages and
   the obsolete interfaces.
7. **Extension model**: 37 interfaces marked `[ImplementableByApps]`, resolved lazily from DI by
   `AppImplementationFactory`. The library registers its own built-ins through the same interfaces. It maps to Go
   interfaces with explicit registration on an app value, against a dynamic document model. The two sample apps use
   7 of the 37.
8. **Size**: `Altinn.App.Core` 816 files / 82 085 LOC, `Altinn.App.Api` 105 / 17 918, tests 630 files / 177 139 LOC
   with 3 666 `[Fact]`/`[Theory]` methods.

## 1. Instance lifecycle

### 1.1 Overview of a transition in v9

`docs` here means `src/App/backend/docs/workflow-engine-integration.md`, which is the authoritative description.

| Phase | Where | What happens |
| --- | --- | --- |
| Request | `Internal/Process/ProcessEngine.cs` `ProcessNext` (l. 360) | Authorize action, run `IUserAction` handler, validate task, evaluate gateways, compute `ProcessStateChange` + instance events. Nothing is written yet. |
| Acquire | `Internal/WorkflowEngine/ProcessingStatusAcquirer.cs` | A one-step workflow `AcquireProcessingStatus` moves `process.status` from `idle` to `processing` with compare-and-set in Storage, then enqueues the primary workflow. |
| Leave task | `WorkflowStepSet.GetTaskEndSteps` / `GetTaskAbandonSteps` | `EndTask: n` stages of the task type → `CommonTaskFinalization` → `OnTaskEndingHook`; or `AbandonTask: n` → `OnTaskAbandonHook`. |
| Commit | `Commands/CommitProcessState.cs` | Saves the new `process` object and instance events. Commit boundary: steps before it write as the old task, steps after as the new. |
| Enter task | `WorkflowStepSet.GetTaskStartSteps` | `CleanupGeneratedFromTask` → `OnTaskStartingHook` → `CommonTaskInitialization` → `StartTask: n` stages. |
| Service task | `Commands/ExecuteServiceTask.cs`, `ServiceTaskRelay.cs` | Each pipeline item is the last step of its own workflow; completion enqueues the next item or the next transition. |
| Process end | `WorkflowStepSet.GetProcessEndSteps` | `OnProcessEndedHook` → `DeleteDataOnProcessEnd` → optional `ConfirmCompleteOnProcessEnd`. |
| Release | `Commands/ReleaseProcessingStatus.cs` | `process.status` back to `idle`; hard-deletes the instance if `autoDeleteOnProcessEnd` on the application. |
| Auxiliary | `Commands/AltinnEvents/*`, `NotifyInstanceOwnerOnInstantiation.cs` | Events and notification, as separate unordered workflows after commit. |

All paths in the table are under `src/App/backend/src/Altinn.App.Core/`. The request then waits on the engine's
collection event stream until the chain settles (`Http/CollectionEventFollower.cs`) and reads the instance back from
Storage. It answers 504 after a fixed time and 202 when the chain is parked on a waiting service task.

Rules that follow from the design and that a Go runtime must reproduce (all from the integration doc):

- Every command is idempotent, the engine retries steps (at-least-once).
- Commands and app hooks stage changes on the `IInstanceDataMutator` unit of work and never write to Storage
  themselves; one save per callback through Storage's aggregate mutation endpoint, with the engine step ID as
  `Idempotency-Key`.
- Callbacks save as the service owner, so `policy.xml` must grant the service owner the needed rights.
- While `processing`, Storage rejects data and process writes that are not the workflow's own save.
- An app "cannot work without" the engine: process reads fail with 500 if the engine does not answer.

### 1.2 Instantiation

Controller: `src/App/backend/src/Altinn.App.Api/Controllers/InstancesController.cs` (2 383 lines).

| Endpoint | Purpose |
| --- | --- |
| `POST {org}/{app}/instances` | Multipart: optional instance template, prefilled data parts, optional instantiation notification. |
| `POST {org}/{app}/instances/create` | Simplified JSON (`InstansiationInstance`) with `prefill` dictionary and optional `sourceInstanceId` (copy). |
| `GET /{org}/{app}/legacy/instances/{party}/{guid}/copy` | Copy from the Altinn 2-style message box, redirects. |

Sequence for `POST instances` (l. 330–640): check `partyTypesAllowed`/instantiation permissions → look up party →
authorize `instantiate` with PDP → `IsPartyAllowedToInstantiate` → **`IInstantiationValidator.Validate`** →
`IProcessEngine.CreateInitialProcessState` (computes start event + first task, evaluating any gateway after the start
event) → create instance in Storage → store posted data parts (prefill + `IInstantiationProcessor.DataCreation`,
l. 2085–2088) → `SubmitInitialProcessState`, which enqueues the instantiation workflow. If the workflow is not
accepted, the created instance is hard-deleted again (`TryHardDeleteCreatedInstance`, l. 1849).

Auto-created data models are **not** created by the controller but by the `CommonTaskInitialization` step
(`Internal/WorkflowEngine/Commands/ProcessNext/TaskStart/CommonTaskInitialization.cs`): for every data type bound to
the entered task with `appLogic.autoCreate == true` and no existing element, it creates the model, runs
`IPrefill.PrefillDataModel` (with the query/`prefill` dictionary), runs `IInstantiationProcessor.DataCreation`, adds
the element and runs the expression-based field calculations. Note that this runs at **every task start**, not only at
instantiation, so `IInstantiationProcessor` is in practice "on data creation".

| Feature | Implementation | Notes |
| --- | --- | --- |
| Prefill | `Implementation/PrefillSI.cs` | `{dataType}.prefill.json` with sources `ER`, `DSF`, `UserProfile`, `allowOverwrite`; plus external prefill dictionary. Needs Register and Profile clients. |
| Query-param prefill | `StatelessDataController.cs` l. 131, `IValidateQueryParamPrefill` | Optional validator for values coming from the URL. |
| Copy instance | `InstancesController.cs` l. 644–990 and 998–1230 | Needs `copyInstanceSettings.enabled`, source must be archived; `ICopyInstanceValidator`; excluded data types/fields, optional attachments, included data values and presentation texts. |
| Stateless apps | `StatelessDataController.cs` (463 lines), `Models/OnEntry.cs` | `GET/POST {org}/{app}/v1/data` and anonymous variants; prefill + `IInstantiationProcessor` + `IDataProcessor`, no instance and no process. |
| Notification at instantiation | `Features/Notifications`, `NotifyInstanceOwnerOnInstantiation.cs` | Auxiliary workflow; `ICancelInstantiationNotification` default `SendOnProcessNotEnded`. |

### 1.3 Process API

`src/App/backend/src/Altinn.App.Api/Controllers/ProcessController.cs`:

| Endpoint | Behaviour |
| --- | --- |
| `GET .../process` | Process state enriched with authorized actions, task type list and live workflow status (`ProcessStateEnricher.cs`). |
| `PUT .../process/next` | Body `{ action?, actionOnBehalfOf? }`; runs `ProcessEngine.Next`. 409 with `processNextState` for concurrency outcomes (`retrying`, `resumeRequired`, `concurrentTransition`, `instanceChanged`). |
| `POST .../process/resume` | Resumes a failed primary workflow with cascade. Refuses an ended process. |
| `GET .../process/history` | Process history from Storage. |

There is no `process/start` and no `completeProcess` endpoint in this version; the process is started as part of
instantiation.

### 1.4 Task types

`IProcessTask` (`Internal/Process/ProcessTasks/IProcessTask.cs`) is the unit: `Type`, optional
`ValidateConfiguration`, and three lifecycle pipelines `DefineStart/End/Abandon`. `IServiceTask` adds `DefineExecute`.
Registration is in `Extensions/ServiceCollectionExtensions.cs` l. 353–388.

| `altinn:taskType` | BPMN element | Class | Start / End / Abandon stages | Action that allows `next` |
| --- | --- | --- | --- | --- |
| `data` | `task` | `DataProcessTask` | none | `write` |
| `confirmation` | `task` | `ConfirmationProcessTask` | none | `confirm` |
| `feedback` | `task` | `FeedbackProcessTask` | none | `write` |
| `signing` | `task` | `SigningProcessTask` (323 l.) | start: resolve signees, delegate rights, notify; end: revoke rights, store signing PDF; abandon: abort delegated signing | `sign`, `write` |
| `payment` | `task` | `PaymentProcessTask` (227 l.) | start/abandon: terminate existing payment; end: store receipt PDF | `pay`, `write` |
| `pdf` | `serviceTask` | `ServiceTasks/PdfServiceTask` (162 l.) | execute: one stage | `write` |
| `subformPdf` | `serviceTask` | `ServiceTasks/SubformPdfServiceTask` (214 l.) | execute: one stage | `write` |
| `eFormidling` | `serviceTask` | `ServiceTasks/EFormidlingServiceTask` (427 l.) | execute: `SendShipment`, then `AwaitDelivery` polling with `Defer`, wait budget 2.5 h | `write` |
| `fiksArkiv` | `serviceTask` | `Altinn.App.Clients.Fiks/FiksArkiv/FiksArkivServiceTask.cs` | execute: one `ExternalStage` (send, wait for reply in a mailbox) | `write` |
| custom | `task` or `serviceTask` | app's `IProcessTask` / `IServiceTask` | app-defined | the task type name itself (`ProcessEngineAuthorizer.GetActionsThatAllowProcessNext`), or `write` for a service task |

The action table is `Internal/Process/ProcessEngineAuthorizer.cs` l. 130–148 and `ProcessEngine.ConvertTaskTypeToAction`
(l. 1118). App startup fails if a BPMN task has no `taskType`, a type nothing resolves, or the wrong element kind
(`ProcessTaskConfigurationValidationService.cs`, 508 lines; `docs/service-task-pipelines.md`).

Service task pipeline vocabulary (`Features/Process/`, 28 files, 1 868 LOC): `PipelineBuilder.ServiceTask.Stage(...)`
and `.ExternalStage(send, onReply, timeout, onTimeout)`; results `Completed()`, `EndTask(action?)`,
`Defer(delay, reason?)`, `FailedRetryable`, `FailedPermanent`, and for reply handlers `AwaitNextReply()`. Each stage
has `ProcessStepOptions` (`MaxExecutionTime`, `RetryStrategy`, `WaitBudget`). External replies are delivered through
`IServiceTaskReplyForwarder` into an engine "mailbox".

### 1.5 Gateways and sequence flows

`Internal/Process/ProcessNavigator.cs` (158 lines):

- From the current element, follow outgoing flows; a non-gateway target is the next element.
- For an `exclusiveGateway`: if any outgoing flow has a `conditionExpression`, use the built-in
  `ExpressionsExclusiveGateway`; otherwise look for an app `IProcessExclusiveGateway` whose `GatewayId` equals the
  gateway's BPMN id; with neither, all non-default flows are valid.
- More than one valid flow throws; zero valid flows takes the gateway's `default` flow, or throws if none.
- Gateways chain recursively. The result must be exactly one task or end event.

`ExpressionsExclusiveGateway.cs` (126 lines) parses `conditionExpression` as an Altinn JSON expression and evaluates
it with the layout evaluator state, with `gatewayAction` set to the action. The data type comes from
`<altinn:connectedDataTypeId>` on the gateway, or else the default data type of the current task's UI folder.
Gateways read data as the service owner.

### 1.6 User actions

Two kinds, declared per task in BPMN `<altinn:actions><altinn:action altinn:type="processAction|serverAction">`
(`Elements/AltinnExtensionProperties/AltinnAction.cs`):

| Kind | Entry point | Behaviour |
| --- | --- | --- |
| Process action | `PUT process/next` with `action` | Authorize the action on the task; unless `reject`, run the matching `IUserAction` (by `Id`, case-insensitive, `Features/Action/UserActionService.cs`), save its changes, then validate and move on. The action is passed to gateways. |
| Server action | `POST .../actions` (`ActionsController.cs`, 340 l.) | Authorize, run `IUserAction`, save; returns updated data models, validation issues, `clientActions` or `redirectUrl`. Does not move the process. |

Built-in actions: `sign` (`Features/Action/SigningUserAction.cs`), `pay` (`PaymentUserAction.cs`), and the reserved
`reject`, which abandons the task (no handler, no validation, flow type `AbandonCurrentMoveToNext`, only honoured if
the BPMN task lists it), plus `confirm`/`write` as plain authorization actions. `UniqueSignatureAuthorizer` is
registered as an `IUserActionAuthorizer` for `sign` in all tasks.

### 1.7 Hooks

| Hook | Step | Runs |
| --- | --- | --- |
| `IOnTaskStartingHandler` | `OnTaskStartingHook` | After commit, after generated-data cleanup, before auto-create/prefill and the task type's start stages. |
| `IOnTaskEndingHandler` | `OnTaskEndingHook` | Before commit, after the task type's end stages and `CommonTaskFinalization`. |
| `IOnTaskAbandoningHandler` | `OnTaskAbandonHook` | Before commit on `reject`, after the task type's abandon stages. |
| `IOnProcessEndedHandler` | `OnProcessEndedHook` | After the commit of the final transition, before auto-delete of data. |

At most one handler may match a task (otherwise the step fails permanently and startup validation reports it). Hooks
return `HandlerResult.Success() | FailedRetryable | FailedPermanent`, get an `IInstanceDataMutator`, `WorkflowId` and
`StepId` (use as idempotency key), and may declare `StepOptions`. A hook step is only planned if a handler matches.

`CommonTaskFinalization` (`Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs`) removes `altinnRowId`s, removes
hidden data when `AppSettings.RemoveHiddenData` (default true) and strips or moves shadow fields. Task data locking
was removed in v9 (`CHANGELOG.md`, PR 22100): Storage enforces data type `taskIds` against the current task instead.

### 1.8 Other lifecycle features

| Feature | Implementation |
| --- | --- |
| Events to platform | `app.instance.created`, `app.instance.process.movedTo.{taskId}`, `app.instance.process.completed` through `IEventsClient`, only if `AppSettings.RegisterEventsWithEventsComponent`; step ID is the idempotency key (`Commands/AltinnEvents/`). |
| Instance events | `process_StartEvent`, `process_StartTask`, `process_EndTask`, `process_AbandonTask`, `process_EndEvent`, `Submited`; created in `ProcessEngine.ComputeNextTransition` and saved with the commit. |
| Locking | No app-side lock. `process.status` `idle`/`processing` in Storage (`src/platform/storage/src/Storage.Interface/Enums/ProcessStatus.cs`), claimed by compare-and-set; acquire workflow keyed on instance version. |
| Auto-delete | Data: `dataType.appLogic.autoDeleteOnProcessEnd` → `DeleteDataOnProcessEnd`. Instance: `applicationmetadata.autoDeleteOnProcessEnd` → hard delete in the release save. |
| Complete confirmation | `onProcessEnd.confirm` → `ConfirmCompleteOnProcessEnd`; also `POST .../complete` for the service owner. |
| Substatus | `PUT .../substatus` (`InstancesController.cs` l. 1290), forwarded to Storage; service owner only. |
| Presentation texts / data values | `presentationFields` and `dataFields` in application metadata are derived from form data on save; hooks and processors may set other keys on `mutator.Instance.DataValues/PresentationTexts`; changing a derived key fails the save (`Internal/Data/InstanceDataUnitOfWork.cs` l. 1063–1090). |
| Delete instance | `DELETE .../instances/{party}/{guid}` (soft/hard). |

## 2. The workflow engine service and what the app must provide

Sources: `src/Runtime/workflow-engine/README.md` and `docs/technical-guide.md`, `src/Runtime/workflow-engine-app/README.md`,
`src/App/backend/docs/workflow-engine-integration.md`, and the integration code in
`src/App/backend/src/Altinn.App.Core/Internal/WorkflowEngine/` (called `WFE/` below) and
`src/App/backend/src/Altinn.App.Api/Controllers/WorkflowEngineCallbackController.cs`.

### 2.1 What the service is

| Aspect | Fact |
| --- | --- |
| Nature | A .NET class library (`workflow-engine`, 357 files / 79 712 LOC incl. tests) hosted as a web app by `workflow-engine-app` (31 files / 3 560 LOC), which adds the `app` command. One deployment per runtime cluster, shared by that cluster's apps. |
| Storage | PostgreSQL is the only queue; workers claim work with `FOR UPDATE SKIP LOCKED`, so several replicas can run. |
| Unit of work | A *workflow* = ordered *steps*. A step runs a *command* identified by a type string. Delivery is at least once. |
| Grouping | *Namespace* = `{org}/{app}` (opaque to the engine). *Collection* = one per instance; workflows in a collection are chained through a dependency graph, so an instance's transitions run in order. |
| Primary / auxiliary | A primary workflow is one the process waits on (`isHead` true/unset). An auxiliary workflow (`isHead: false`) runs beside it; its failure never blocks the instance. |
| Retry | Per-step retry strategy with backoff; a workflow that cannot finish ends in an explicit failed state and can be resumed, abandoned, nudged or failed through the API. |
| Deferral | A step may answer "not yet" with a delay; the engine parks the workflow and runs the step again later, bounded by a wait budget. |
| Mailboxes | A durable inbox a workflow can park on until an external message is delivered or a deadline passes. |
| Operations | Dashboard, failure-storm circuit breaker per namespace, OpenTelemetry, health endpoints, retention. |
| What it does **not** know | BPMN, tasks, gateways, actions, authorization, Storage, instances. "The engine knows nothing about what a step does." |

### 2.2 Engine API used by the app

Base `PlatformSettings.ApiWorkflowEngineEndpoint` (default `http://localhost:9090/api/v1/`), then
`{namespace}` with the slash percent-encoded (`ttd%2Fmy-app`). Calls are in `WFE/Http/WorkflowEngineClient.cs`
(458 lines); routes are mapped in `src/Runtime/workflow-engine/src/WorkflowEngine.Core/Endpoints/EngineEndpoints.cs`.
The client sends no `Authorization` header to the engine.

| Call | Used for | Needed for minimum |
| --- | --- | --- |
| `POST /{ns}/workflows` with headers `Idempotency-Key` and `Collection-Key` | Enqueue one or more workflows and their dependency graph atomically. 201 created, 200 replay of same key, 409 key reused for different work, 429 backpressure. | Yes |
| `GET /{ns}/collections/{key}/events?until=Settled` (`text/event-stream`) | Wait for an instance's chain to settle after `process/next` or instantiation; each event is a collection snapshot. | Yes |
| `GET /{ns}/collections/{key}` | Current heads and their status, for `GET process` (running / failed / waiting reason). | Yes |
| `GET /{ns}/workflows?collectionKey=&status=&label=` and `GET /{ns}/workflows/{id}` | Find the failed workflow in a chain and report the failure kind. | Yes |
| `POST /{ns}/workflows/{id}/resume?cascade=true` | `process/resume`. | Yes (or leave resume to operators at first) |
| `POST /{ns}/workflows/{id}/cancel` | Cancel. | Later |
| `POST /{ns}/mailboxes`, `DELETE /{ns}/mailboxes/{id}`, `POST /{ns}/mailboxes/{id}/deliveries` | External stages of service tasks. | No |

Enqueue body (`WFE/Models/Engine/`): `{ labels, context, workflows: [{ ref, operationId, steps: [{ operationId,
command: { type: "app", maxExecutionTime, waitBudget, data: { commandKey, payload } }, retryStrategy, labels }],
startAt, state, dependsOn, links, dependsOnHeads, isHead, mailbox }] }`. `context` is `AppWorkflowContext`:
`org`, `app`, `instanceOwnerPartyId`, `instanceGuid`, `callbackToken`. The engine's idempotency fingerprint covers
the work (steps, commands, options, dependencies), not `context`, `state` or `labels`.

### 2.3 What the app hosts: the callback endpoint

One route: `POST {org}/{app}/instances/{instanceOwnerPartyId}/{instanceGuid}/workflow-engine-callbacks/{commandKey}`.
The engine builds the URL from `AppCommandSettings.CommandEndpoint`
(`http://{Org}-{App}-deployment.default.svc.cluster.local/{Org}/{App}/instances/…/workflow-engine-callbacks/`,
`src/Runtime/workflow-engine-app/src/WorkflowEngine.App/appsettings.json`), so a Go app only has to be reachable
under the same service name and path.

Request body (`WFE/Models/AppCommand/AppCallbackPayload.cs`): `commandKey`, `payload`, `workflowId`, `stepId`,
`executionReferenceTime`, `state`, `retryCount`, `executionDeadline`, `deferCount`, `firstDeferredAt`, `waitDeadline`,
`isFinalWaitCheck`, and `mailbox` (only on a receive workflow's first step). Response body
(`AppCallbackResponse.cs`): `state`, and optionally `defer: { delay, reason }`.

| Response | Meaning to the engine |
| --- | --- |
| 200 | Step succeeded; returned `state` goes to the next step |
| 200 with `defer` | Park the workflow, run the step again after `delay` |
| 401 | Callback token missing/invalid/expired or not covering instance or command (permanent) |
| 404 with `nonRetryable: true` | Unknown command key (permanent). A 404 *without* the marker is retried, to survive rolling deploys |
| 409 | A binary element changed and its captured version is gone |
| 422 with `nonRetryable: true` | Permanent failure (invalid state, stale save) |
| 500, 408, 418, 429 | Retryable |

What each callback does (integration doc, "Callbacks"): check the token → verify and restore the signed state → run
the command → save everything it staged in one Storage mutation → return the re-signed state.

**Callback token** (`WFE/Authentication/WorkflowCallbackTokenGenerator.cs`, `…TokenValidator.cs`): a JWT the app
mints at enqueue, signed HS256 with the newest `WorkflowEngineCallback` app code. Claims: `jti` = instance guid, the
app code's secret id, the actor (user id / org / system user, authentication level, language) and the list of command
keys it may run; it expires with the app code. The engine stores it opaquely and sends it as `Authorization: Bearer`.
App codes (`Infrastructure/Clients/Secrets/AppCodesSettings.cs`: `Id`, `Code`, `IssuedAt`, `ExpiresAt`) are
provisioned and rotated by the runtime operator (`src/Runtime/operator/internal/controller/appcodesync`).

**Callback state** (`WFE/Models/WorkflowCallbackState.cs`, `SignedWorkflowState.cs`, `WorkflowStateSigner.cs`):
`{ payload, signature, secretId }` where the payload holds the full `Instance`, `instanceVersion`,
`processStateVersion`, the form data of every model as JSON, and open mailboxes. The signature is
Base64(HMAC-SHA256) with a key derived per domain from the app code. A callback therefore never reads the process
from Storage.

**Command keys** the app must answer (`WFE/DependencyInjection/ServiceCollectionExtensions.cs`):

| Group | Command keys | Minimum |
| --- | --- | --- |
| State | `AcquireProcessingStatus`, `CommitProcessState`, `ReleaseProcessingStatus`, `EnqueueAuxiliaryWorkflows` | Yes |
| Task start | `CleanupGeneratedFromTask`, `OnTaskStartingHook`, `CommonTaskInitialization`, `StartTask` | Yes |
| Task end | `EndTask`, `CommonTaskFinalization`, `OnTaskEndingHook` | Yes |
| Task abandon | `AbandonTask`, `OnTaskAbandonHook` | With `reject` |
| Service task | `ExecuteServiceTask` | Yes (the template ends with a `pdf` task) |
| Process end | `OnProcessEndedHook`, `DeleteDataOnProcessEnd`, `ConfirmCompleteOnProcessEnd` | Yes / yes / optional |
| Events | `InstanceCreatedAltinnEvent`, `MovedToAltinnEvent`, `CompletedAltinnEvent` | Only if events are enabled |
| Other | `NotifyInstanceOwnerOnInstantiation`, `MintMailbox` | No |

Command keys, payloads and step lists are written by the enqueueing app version and read by whatever version runs
later ("In-flight workflows" in the integration doc). They are private to one app library, so a Go runtime may pick
its own keys and payloads, as long as an instance is never handed from a .NET deployment to a Go deployment of the
same app mid-transition.

### 2.4 The other half: Storage

Every callback saves through `POST {storage}/instances/{party}/{guid}/mutations`
(`Infrastructure/Clients/Storage/DataClient.cs` l. 620; request model `Internal/Storage/InstanceMutationModels.cs`):
create/update/delete data elements, data values, presentation texts, process state + instance events, complete
confirmation and instance delete in one atomic request, with `expectedProcessStatus` and the engine step ID as
`Idempotency-Key`. Storage replays a save with the same key, rejects other data and process writes while the instance
is `processing`, and checks data type `taskIds` against the stored current task. Callbacks save as the service owner.

### 2.5 Status of the integration in the .NET library

| Question | Finding |
| --- | --- |
| Default, opt-in or experimental? | **Default and mandatory in v9.** Registered unconditionally by `AddAppServices`; no configuration switch found. Startup fails without a usable `WorkflowEngineCallback` code (`WorkflowCallbackAppCodesValidator`). |
| Is there an in-request fallback? | No. `ProcessEngine.cs` only plans; `HandleMoveToNext` always goes through `IWorkflowEngineService`. Process reads fail with 500 if the engine does not answer ("an app cannot work without it"). |
| Release status | Library version `9.0.0-preview.*`; the changelog has several "a workflow that an earlier v9 preview queued fails after the upgrade" entries (PR 22251, 22100), so the app-side format is not frozen. |
| Where it runs | at23, tt02 and prod syncroots; in prod only `ttd` has an engine database. Local development: studioctl/localtest runs the tt02 build of the engine. |
| Contract ownership | "The engine owns the wire contract"; contract tests in `src/Runtime/workflow-engine-app/tests/WorkflowEngine.App.Tests/Contract/` keep the .NET app's model copies aligned. A Go client would need the same treatment. |

### 2.6 Delegating to the engine versus porting an in-app engine

| Concern | With the workflow engine | With an in-app engine (v8 style) |
| --- | --- | --- |
| BPMN parsing, navigation, gateways | App | App |
| Authorizing the action, running `IUserAction`, validating the task | App, in the request | App, in the request |
| Deciding the steps of a transition | App (`WorkflowStepSet`, `ProcessNextRequestFactory`) | App, as straight-line code |
| Running hooks, task lifecycle, PDF, auto-create/prefill, hidden-data removal | App, as idempotent callback commands | App, inline |
| Durability across crashes and deploys | **Engine** | App would need its own job store, or accept v8's "failed half-way" states |
| Retry, backoff, timeouts | **Engine** | App |
| Waiting and polling (eFormidling, payment status, external replies) | **Engine** (defer, wait budget, mailbox) | App: timers or background workers |
| Ordering and mutual exclusion per instance | **Engine** collections + Storage `processing` compare-and-set | App: locks |
| Background side effects (events, notifications) | **Engine** auxiliary workflows | App: fire-and-forget or outbox |
| Operator tooling (dashboard, resume, abandon, alerts) | **Engine** | To be built |
| Extra work the model imposes | Engine client, SSE wait, callback endpoint, token and state signing, state carry, idempotent commands, single-save discipline, policy must grant the service owner | None of these |
| Fits Storage as it is on `main` | Yes | Unclear: Storage now expects `processing` status and the mutation endpoint for transitions (not verified whether the old endpoints still accept an in-request transition) |
| Reference implementation to port from | Yes, on `main` | No, only in the v8 branch/history |

Conclusion: target the workflow engine. The code supports it, it is the only model the current library, Storage and
operator are built around, and it removes the parts that are hardest to get right in a new runtime (durable
execution, retries, waiting, ordering). It does not remove the process logic. The integration is the largest single
block of the minimum, and its trickiest parts are the idempotency and replay rules, not the HTTP.

## 3. BPMN parsing, process state and authorization

### 3.1 Parsing

`Internal/Process/ProcessReader.cs` (222 lines) deserializes `config/process/process.bpmn` once at startup with
`XmlSerializer` into `Elements/Definitions.cs`. Only these elements are read; everything else in the file (including
`bpmndi`) is ignored.

| Element | Attributes / children read |
| --- | --- |
| `bpmn:definitions` | `id`, `targetNamespace`, one `process` |
| `bpmn:process` | `id`, `isExecutable`, lists of `startEvent`, `task`, `serviceTask`, `endEvent`, `sequenceFlow`, `exclusiveGateway` |
| all flow elements | `id`, `name`, `incoming`, `outgoing` |
| `bpmn:sequenceFlow` | `id`, `sourceRef`, `targetRef`, `conditionExpression` (text), `altinn:flowtype` attribute |
| `bpmn:exclusiveGateway` | `default`, `extensionElements/altinn:gatewayExtension/altinn:connectedDataTypeId` |
| `bpmn:task`, `bpmn:serviceTask` | `extensionElements/altinn:taskExtension` |

Altinn extension elements (namespace `http://altinn.no/process`), from
`Internal/Process/Elements/AltinnExtensionProperties/`:

| Element under `altinn:taskExtension` | Content |
| --- | --- |
| `taskType` | Required string, matched case-sensitively against registered task types |
| `actions/action` | Action id; attribute `altinn:type` = `processAction` (default) or `serverAction` |
| `signatureConfig` | `dataTypesToSign/dataType`, `signatureDataType`, `uniqueFromSignaturesInDataTypes/dataType`, `signeeProviderId`, `signeeStatesDataTypeId`, `signingPdfDataType`, `correspondenceResource[@env]`, `runDefaultValidator` |
| `paymentConfig` | `paymentDataType`, `paymentReceiptPdfDataType` |
| `pdfConfig` | `filenameTextResourceKey`, `autoPdfTaskIds/taskId` |
| `subformPdfConfig` | `filenameTextResourceKey`, `subformUiFolder` |
| `eFormidlingConfig` | per-environment (`env` attribute) `disabled`, `receiver`, `process`, `standard`, `typeVersion`, `type`, `securityLevel`, `dpfShipmentType`, `dataTypes/dataType` |

In Go this is a small `encoding/xml` struct set; the namespaces need care because `encoding/xml` handles prefixes
less conveniently than `XmlSerializer`.

### 3.2 Process state

Stored on the Storage instance as `process` (`src/platform/storage/src/Storage.Interface/Models/ProcessState.cs`,
`ProcessElementInfo.cs`):

| Field | Meaning |
| --- | --- |
| `status` | `idle` (or absent) / `processing`; new in the workflow-engine model |
| `started`, `startEvent` | Process start |
| `currentTask.elementId`, `name`, `altinnTaskType` | Current task |
| `currentTask.flow` | Counter incremented on every task entry (a loop back to the same task is a new visit) |
| `currentTask.flowType` | `CompleteCurrentMoveToNext` or `AbandonCurrentMoveToNext` |
| `currentTask.started`, `ended` | Timestamps |
| `ended`, `endEvent` | Process end |

The app also carries a signed **callback state** through the engine between steps
(`Internal/WorkflowEngine/Models/WorkflowCallbackState.cs`, `WorkflowStateSigner.cs`), so a callback never reads the
process from Storage. The API returns `AppProcessState` (`Elements/AppProcessState.cs`), which adds `actions`,
`userActions`, `hasReadAccess`/`hasWriteAccess`, `processTasks` and `workflow` status.

### 3.3 Authorization per task and action

- Decisions come from the platform PDP (XACML `policy.xml`), with resource attributes app, instance, **task id** and
  the **action** (`Internal/Auth/AuthorizationService.cs`, `Infrastructure/Clients/Authorization`).
- `process/next` (`ProcessEngineAuthorizer.cs`): if an action is given, it must be authorized on the current task;
  if that action is one that allows `next` for the task type (table in 1.4), or an allowed `reject`, done. Otherwise
  at least one of the task type's actions must be authorized.
- After the PDP says yes, every `IUserActionAuthorizer` registered for that action and/or task must also say yes
  (`AuthorizationService.AuthorizeAction`, registration helpers in
  `Internal/Process/Authorization/UserActionAuthorizerServiceCollectionExtension.cs`).
- `GET process` asks the PDP for `read`, `write` and every action declared on the task in one multi-decision request
  (`ProcessStateEnricher.cs`).
- Data endpoints use policies `InstanceRead`/`InstanceWrite`; Storage additionally enforces data type `taskIds`.
- Workflow callbacks are authenticated with the app-minted callback JWT and write to Storage as service owner.

## 4. Extension points

"Marker" = the internal `[ImplementableByApps]` attribute (`Altinn.App.Core/AppImplementationFactory.cs`). Usage
columns: **Apps** = number of the two apps in `/home/agent/code/apps` (`askespredning-soknad` on 8.12.9, `ra0419-02`
on 9.0.0-preview.14) that implement it; **Docs** = number of Markdown files in `altinn-studio-docs/content` that
mention it. Two apps is a very small sample; the docs count is a rough proxy for how prominent the interface is.
Multiplicity: *all* = every registration runs; *one* = a single registration is expected; *by id* = selected by key.

### 4.1 Instantiation and data

| Interface | Essentials | Invoked | Mult. | Apps | Docs |
| --- | --- | --- | --- | --- | --- |
| `IInstantiationValidator` | `Validate(Instance) → InstantiationValidationResult?` | Before an instance is created (all three instantiation paths) | one (default `NullInstantiationValidator`) | 0 | 9 |
| `IInstantiationProcessor` | `DataCreation(Instance, object data, prefill)`; newer overload takes `IInstanceDataMutator` | When a form data element is created: posted parts, auto-create at each task start, copy, stateless | one (default null impl.) | 1 | 15 |
| `ICopyInstanceValidator` | `Validate(IInstanceDataAccessor source) → InstantiationValidationResult?` | Before copying an archived instance | one, optional | 1 | 5 |
| `IValidateQueryParamPrefill` | `PrefillFromQueryParamsIsValid(dict) → ValidationIssue?` | Stateless data with query-param prefill, and instantiation with prefill | one, optional | 0 | 4 |
| `IDataProcessor` | `ProcessDataRead(instance, dataId, data, lang)`, `ProcessDataWrite(instance, dataId, data, previous, lang)` | Read: `FormDataReader` on form data GET. Write: on every PATCH/PUT of form data, not for created or deleted elements (`Api/Helpers/Patch/InternalPatchService.cs` l. 264–290) | all | 2 | 11 |
| `IDataWriteProcessor` | `ProcessDataWrite(IInstanceDataMutator, taskId, DataElementChanges, lang)` | After `IDataProcessor` on every data write; can change any data element | all (built-in: `DataModelFieldCalculatorProcessor`) | 1 | 8 |
| `IExternalApiClient` | `Id`, `GetExternalApiData(instanceId, queryParams) → object?` | `GET .../api/external/{id}` from the frontend | by id | 0 | 5 |

Helper base class: `GenericDataProcessor<TModel>` (`Features/DataProcessing/GenericDataProcessor.cs`).

### 4.2 Validation

| Interface | Essentials | Invoked | Apps | Docs |
| --- | --- | --- | --- | --- |
| `IValidator` | `TaskId` (`*` = all), `Validate(IInstanceDataAccessor, taskId, lang)`, `HasRelevantChanges(...)`, flags `NoIncrementalValidation`, `ShouldRunAfterRemovingHiddenData` | Base interface; on PATCH (incremental), `GET validate`, and `process/next` | 0 | 9 |
| `IFormDataValidator` | `DataType`, `ValidateFormData(instance, dataElement, data, lang)`, `HasRelevantChanges(current, previous)` | Wrapped to `IValidator`; per form data element | 1 | 5 |
| `IDataElementValidator` | `DataType`, `ValidateDataElement(instance, dataElement, dataType, lang)` | Wrapped; per element (attachments), not incremental by default | 0 | 4 |
| `ITaskValidator` | `TaskId`, `ValidateTask(instance, taskId, lang)` | Wrapped; not incremental by default | 1 | 7 |
| `IInstanceValidator` | `ValidateData(object, ModelStateDictionary)`, `ValidateTask(...)` | **Obsolete** (`[Obsolete]`), wrapped by `LegacyIInstanceValidator*` | 0 | 5 |
| `IFileAnalyzer` | `Id`, `Analyze(Stream, filename) → FileAnalysisResult` | On attachment upload, if listed in `enabledFileAnalysers` | 0 | 4 |
| `IFileValidator` | `Id`, `Validate(DataType, results) → (bool, issues)` | On attachment upload, if listed in `enabledFileValidators` | 0 | 4 |

All apply with multiplicity *all* (file analyzers/validators *by id*). Built-in validators registered through the
same interfaces (`ServiceCollectionExtensions.cs` l. 238–262): `DataAnnotationValidator`, `DefaultDataElementValidator`,
`DefaultTaskValidator`, `SigningTaskValidator`, `SignatureHashValidator`, `RequiredLayoutValidator`,
`ExpressionValidator`, `XsdValidator` (the last three behind `AppSettings` switches). Helper base class:
`GenericFormDataValidator<TModel>`, which both sample apps use. `process/next` blocks on any issue with severity
`Error` (`ProcessEngine.GetValidationError`).

### 4.3 Process

| Interface | Essentials | Invoked | Mult. | Apps | Docs |
| --- | --- | --- | --- | --- | --- |
| `IOnTaskStartingHandler` | `ShouldRunForTask(taskId)`, `Execute(ctx) → HandlerResult`, `StepOptions` | Engine step at task start | one per task | 0 | 8 |
| `IOnTaskEndingHandler` | same shape | Engine step at task end | one per task | 0 | 4 |
| `IOnTaskAbandoningHandler` | same shape | Engine step on `reject` | one per task | 0 | 3 |
| `IOnProcessEndedHandler` | `Execute(ctx) → HandlerResult` | Engine step after process end | one | 0 | 4 |
| `IProcessExclusiveGateway` | `GatewayId`, `Filter(flows, instance, IInstanceDataAccessor, info) → flows` | Gateway without condition expressions and with matching id | by id | 0 | 7 |
| `IUserAction` | `Id`, `HandleAction(UserActionContext) → UserActionResult` | `process/next` with action, or `POST actions` | by id | 0 | 7 |
| `IUserActionAuthorizer` | `AuthorizeAction(ctx) → bool` | After PDP, for matching action/task | all | 0 | 1 |
| `IUserActionAuthorizerProvider` | `Action`, `TaskId`, `Authorizer` | Registration wrapper for the above | all | 0 | 0 |
| `IProcessTask` | `Type`, `ValidateConfiguration`, `DefineStart/End/Abandon(PipelineBuilder.Lifecycle)` | Custom user task type | by type | 0 | 5 |
| `IServiceTask` | `IProcessTask` + `DefineExecute(PipelineBuilder.ServiceTask)` | Custom service task | by type | 0 | 8 |

`IServiceTaskReplyForwarder` is a library service the app *calls* (not implements) to deliver an external reply.

### 4.4 Options, data lists, payment, signing, integrations

| Interface | Essentials | Invoked | Apps | Docs |
| --- | --- | --- | --- | --- |
| `IAppOptionsProvider` | `Id`, `GetAppOptions(lang, keyValuePairs) → AppOptions` | `GET .../api/options/{id}` | 1 (via `Altinn.Codelists`) | 6 |
| `IInstanceAppOptionsProvider` | `Id`, `GetInstanceAppOptions(instanceId, lang, kv)` | `GET .../instances/.../options/{id}` | 0 | 4 |
| `IAppOptionsFileHandler` | `ReadOptionsFromFile(optionId)` | Replaces reading `options/{id}.json` | 0 | 1 |
| `IDataListProvider` | `Id`, `GetDataList(lang, kv) → DataList` | `GET .../api/datalists/{id}` | 0 | 3 |
| `IInstanceDataListProvider` | `Id`, `GetInstanceDataList(instanceId, lang, kv)` | Instance-scoped data list | 0 | 3 |
| `IOrderDetailsCalculator` | `CalculateOrderDetails(instance, lang, ct) → OrderDetails` | Payment task; required when a payment task exists | 0 | 5 |
| `IPaymentProcessor` | `PaymentProcessorId`, `StartPayment`, `TerminatePayment`, `GetPaymentStatus` | Alternative to Nets Easy | 0 | 5 |
| `ISigneeProvider` | `Id`, `GetSignees(params) → SigneeProviderResult` | Signing task start, runtime-delegated signing | 0 | 15 |
| `IEFormidlingMetadata` | `GenerateEFormidlingMetadata(accessor) → (filename, stream)` | eFormidling send (arkivmelding) | 0 | 11 |
| `IEFormidlingReceivers` | `GetEFormidlingReceivers(accessor, receiverFromConfig)` | eFormidling send | 0 | 11 |
| `IFiksArkivPayloadGenerator` | Fiks package | Fiks Arkiv send | 0 | 4 |
| `IFiksArkivMessageHandler` | Fiks package | Fiks Arkiv replies | 0 | 2 |

Other replaceable services, not marked as app extension points but registered with `TryAdd*` so an app can override
them: `IPdfService`, `IAppModel`, `IPrefill`, `IAppMetadata`, `IAppResources`, `IProcessEngine` (internal),
`IDataElementAccessChecker` (`ServiceCollectionExtensions.cs` l. 165–236).

### 4.5 Obsolete or removed

| Interface | Status at this commit | Replacement |
| --- | --- | --- |
| `IInstanceValidator` | Present, `[Obsolete]` | `ITaskValidator`, `IDataElementValidator`, `IFormDataValidator` |
| `IInstantiationProcessor.DataCreation(Instance, …)` | Present; the `IInstanceDataMutator` overload defaults to it | New overload |
| `IProcessTaskStart`, `IProcessTaskEnd`, `IProcessTaskAbandon` | Not in source; v8 only. Still in 10 / 7 / 3 docs files | `IOnTaskStartingHandler` etc. (v9 upgrade guide, `altinn-studio-docs/content/altinn-studio/v9/new-in-v9/upgrade/_index.nb.md` l. 239–306) |
| `IProcessEnd` | Not in source; v8 only | `IOnProcessEndedHandler` |
| `IAppEvents` (`OnStartAppEvent`, `OnEndAppEvent`) | Interface and default still registered (`Internal/App/IAppEvents.cs`), but nothing calls it | none; dead code |
| `IPdfFormatter`, `IEventHandler`, `IPageOrder`, `IProcessTaskDataLocker` | Not in source (grep finds no file); still mentioned in v8 docs | – |

## 5. Registration model and a Go equivalent

### 5.1 How it works in .NET

`src/App/template/v9/src/App/Program.cs` has one function for app code:

```csharp
void RegisterCustomAppServices(IServiceCollection services, IConfiguration config, IWebHostEnvironment env)
{
    services.AddTransient<IDataProcessor, DataProcessor>();
}
```

followed by fixed boilerplate: `AddAltinnAppControllersWithViews()`, the custom registrations, then
`AddAltinnAppServices(config, env)`, and `UseAltinnAppCommonConfiguration()`. The app's registrations come *first*, so
the library's `TryAdd*` calls do not replace them, while list-style interfaces are plain `Add*` and accumulate.

Library code never takes app implementations as constructor dependencies. It asks
`AppImplementationFactory` (`Altinn.App.Core/AppImplementationFactory.cs`, 50 lines) with `GetAll<T>()`, `Get<T>()` or
`GetRequired<T>()` at the point of use. The factory resolves from the current request's service scope when there is
one, else from the root provider. The purpose is lifetime hygiene (singletons in the library must not capture scoped
app services), and it gives lazy construction: an implementation is only built when its hook runs. Selection by key
(`Id`, `GatewayId`, `Type`, `DataType`, `TaskId`) is done by scanning `GetAll<T>()`.

Consequences worth carrying over: (a) app implementations get their own dependencies injected (`IDataClient`,
`IAppMetadata`, `HttpClient`, options) — both sample apps do this; (b) misconfiguration is partly caught at startup
(`ServiceTaskRegistrationValidator`, `ProcessTaskConfigurationValidationService`) and partly at build time by Roslyn
analyzers (`Altinn.App.Analyzers`, 53 files, 9 795 LOC), which a Go version would replace with startup checks.

### 5.2 Idiomatic Go

No container is needed. Suggested shape:

- One small interface per extension point, taking `context.Context` first and returning `error`.
- An `App` value built with functional options or `Register*` methods; registrations are values or factories.
- Dependencies handed to implementations explicitly: the app author constructs their struct with the clients they
  need from a `Services` struct the runtime provides.
- Hook signatures work on a dynamic document; optional generic adapters give typed access (the role
  `GenericDataProcessor<T>` and `GenericFormDataValidator<T>` play in C#).
- Keyed lookups become maps built at startup, which also makes duplicate ids a startup error instead of "first wins".
- Defaults that C# expresses as default interface members (`ShouldRunForTask`, `NoIncrementalValidation`,
  `ValidationSource`) become optional interfaces checked with a type assertion, or fields on a registration struct.

Sketch (API illustration only, nothing here exists). It covers the modern interfaces only: the data hook is the
`IDataWriteProcessor` shape (not `IDataProcessor`), the validator is the `IValidator` shape (not `IInstanceValidator`
or the per-type wrappers), and the process hook is the v9 idempotent handler. Hooks work against a **dynamic
document** addressed by data model path, so no generated model types are required; a generic typed wrapper is an
optional layer on top.

```go
package main

import (
	"context"
	"log"

	"github.com/altinn/app-lib-go/altinn"
)

// Data write processor on a dynamic document. Runs after every form data write and may change any element.
type sumProcessor struct{}

func (sumProcessor) ProcessDataWrite(ctx context.Context, m altinn.InstanceDataMutator, taskID string,
	changes altinn.DataElementChanges, lang string) error {
	for _, c := range changes.FormData("model") { // changed elements of data type "model"
		doc := c.Current() // altinn.Document: path-addressed, untyped
		a, _ := doc.Number("belop.a")
		b, _ := doc.Number("belop.b")
		if err := doc.Set("belop.sum", a+b); err != nil {
			return err
		}
		for i := range doc.Len("personer") { // repeating group
			if name, ok := doc.String(altinn.Path("personer[%d].navn", i)); ok && name == "" {
				doc.Remove(altinn.Path("personer[%d].navn", i))
			}
		}
	}
	return nil
}

// Validator on a dynamic document. Every issue names the data element and the field path.
type epostValidator struct{}

func (epostValidator) TaskID() string { return "Task_1" } // "*" = all tasks

func (epostValidator) Validate(ctx context.Context, d altinn.InstanceDataAccessor, taskID, lang string,
) ([]altinn.ValidationIssue, error) {
	var issues []altinn.ValidationIssue
	for _, el := range d.DataElements("model") {
		doc, err := d.FormData(ctx, el)
		if err != nil {
			return nil, err
		}
		if v, _ := doc.String("kontakt.epost"); v == "" {
			issues = append(issues, altinn.ValidationIssue{
				Severity: altinn.SeverityError, DataElementID: el.ID,
				Field: "kontakt.epost", CustomTextKey: "epost.required",
			})
		}
	}
	return issues, nil
}

// Optional interface: without it the validator runs on every write (the safe default).
func (epostValidator) HasRelevantChanges(ctx context.Context, d altinn.InstanceDataAccessor, taskID string,
	changes altinn.DataElementChanges) (bool, error) {
	return changes.Touches("model", "kontakt.epost"), nil
}

func main() {
	app := altinn.NewApp(altinn.WithAppFiles(".")) // config/, ui/, models/*.schema.json …

	app.RegisterDataWriteProcessor(sumProcessor{})
	app.RegisterValidator(epostValidator{})

	// Keyed registrations fail at startup on duplicate ids.
	app.RegisterOptions("kommuner", func(ctx context.Context, q altinn.OptionsQuery) (altinn.Options, error) {
		return altinn.Options{Items: []altinn.Option{{Value: "0301", Label: "Oslo"}}}, nil
	})

	// Process hook; must be idempotent because the workflow engine retries steps. h.StepID is the idempotency key.
	app.OnTaskEnding("Task_1", func(ctx context.Context, h altinn.TaskHookContext) altinn.HookResult {
		return altinn.HookSuccess()
	})

	if err := app.Run(context.Background()); err != nil { // validates registrations against process.bpmn first
		log.Fatal(err)
	}
}
```

Optional typed layer, for apps that want a struct. The adapter decodes the document into `T` before the call and
writes the difference back afterwards, so the runtime itself never depends on generated types:

```go
type Skjema struct {
	Belop struct{ A, B, Sum float64 } `altinn:"belop"`
}

app.RegisterDataWriteProcessor(altinn.Typed("model",
	func(ctx context.Context, cur, prev *Skjema, m altinn.InstanceDataMutator) error {
		cur.Belop.Sum = cur.Belop.A + cur.Belop.B
		return nil
	}))

app.RegisterValidator(altinn.TypedValidator("model", "Task_1",
	func(ctx context.Context, v *altinn.FormValidation[Skjema]) error {
		if v.Data.Belop.Sum < 0 {
			v.AddError("belop.sum", "sum.negative")
		}
		return nil
	}))
```

The dynamic document matches what the library already does internally: expressions, calculations, hidden-data
removal, `dataFields`/`presentationFields` and the frontend's JSON patch all address data by path, and C# needs
`IFormDataWrapper` plus a source generator to get that on top of typed classes.

Points that need a decision rather than a translation:

| Topic | .NET today | Go consideration |
| --- | --- | --- |
| Data model | C# classes generated from XSD/JSON schema, reflection, a source generator for `IFormDataWrapper` | Dynamic path-addressed document as the primary form (typed models are not a requirement); JSON schema drives type coercion and validation. Optional generic typed adapter. Owned by the data-model researcher. |
| Per-request scope | DI scope | `context.Context` plus an explicit per-request `Services` value |
| Lifetime of app implementations | Transient, constructed per use | Values registered once; must be safe for concurrent use. Offer a factory form for per-request state. |
| Overriding built-ins | `TryAdd` + register first | Explicit `altinn.WithPdfService(...)` options; smaller surface by default |
| Build-time checks | Roslyn analyzers | `app.Run` startup validation; optionally a `go vet` analyzer later |

## 6. Heavy features

Paths under `src/App/backend/src/Altinn.App.Core/` unless noted. LOC are C# source without tests.

| Feature | Main code | Files / LOC | External dependencies | Defer? |
| --- | --- | --- | --- | --- |
| Workflow engine integration | `Internal/WorkflowEngine`, `Api/Controllers/WorkflowEngineCallbackController.cs` | 97 / 10 304 | Workflow Engine App HTTP API (section 2), Storage aggregate mutation endpoint, operator-provisioned `WorkflowEngineCallback` app codes | **No**; only the mailbox parts (~600 LOC) can wait |
| Process core | `Internal/Process`, `Features/Process`, `Features/Action`, `Models/Process`, `Models/UserAction`, process + actions controllers | 100 / 10 238 | PDP | No (but signing/payment/eFormidling task classes inside it can) |
| Signing incl. delegation | `Features/Signing`, `Internal/Sign`, `SigningProcessTask`, `SigningController`, `Internal/AccessManagement`, clients | 49 / 4 984 | Storage sign API, Access Management (delegate/revoke instance rights), Register, Profile, Correspondence, Notifications, PDF | Yes |
| Correspondence | `Features/Correspondence` | 47 / 3 816 | Altinn Correspondence API, Maskinporten token | Yes |
| Notifications | `Features/Notifications`, `Models/Notifications`, callback controller | 28 / 2 488 | Altinn Notifications API | Yes |
| Payment | `Features/Payment`, `PaymentProcessTask`, `PaymentController` | 40 / 3 170 | Nets Easy API + webhook secret, PDF for receipt | Yes |
| eFormidling | `EFormidling/`, `EFormidlingServiceTask`, BPMN config | 21 / 2 961 | eFormidling integration point, arkivmelding XML, polling with `Defer` | Yes |
| FIKS IO / Arkiv | `src/App/backend/src/Altinn.App.Clients.Fiks` | 52 / 4 616 | NuGet `KS.Fiks.IO.Client`, `KS.Fiks.Arkiv.Models.V1` (AMQP, encryption/ASiC-E, Maskinporten); long-lived `BackgroundService` subscriber | Yes; hardest to port, no KS Go client verified |
| Maskinporten client | `Features/Maskinporten` | 20 / 1 972 | JWK from provisioned secrets, token exchange with Altinn Authentication, well-known refresh background service | Soon after MVP; needed by correspondence, Fiks, custom integrations |
| Secrets | `Internal/Secrets`, `Internal/ProvisionedSecrets`, `Infrastructure/Clients/KeyVault` | 8 / 671 | Azure Key Vault (`Azure.Identity`), provisioned secret files, local `secrets.json` | Key Vault client can wait; provisioned secret files are needed for callback codes |
| Feature flags | `Features/FeatureFlags.cs`, `Internal/App/FrontendFeatures.cs` | 2 / ~60 | `FeatureManagement` config section, passed to the frontend | Trivial |
| Telemetry | `Features/Telemetry`, `Api/Infrastructure/Telemetry` | 46 / 2 719 | OpenTelemetry SDK, OTLP and Azure Monitor exporters | Basic OTel from the start (Go SDK exists); parity of span/metric names can wait |
| PDF | `Internal/Pdf`, PDF service tasks, `PdfController`, client | 11 / 1 336 | Platform PDF generator, which renders the app frontend with the user's/app's credentials | No (template process ends with a `pdf` task) |
| Validation | `Features/Validation`, `Internal/Validation`, `Models/Validation` | 36 / 3 698 | Expression engine, layouts, XSD (optional) | No |
| Expressions and layout model | `Internal/Expressions`, `Models/Expressions`, `Models/Layout` | 34 / 6 330 | – | No (gateways, required/expression validation, hidden data removal, calculations) |
| Data unit of work and data API | `Internal/Data`, `Features/DataProcessing`, `DataController`, `Helpers/Patch` | 30 / 7 458 | Storage | No |

Background and out-of-request work: in v9 almost all of it moved to the workflow engine (hooks, service tasks,
events, notifications). What remains in-process are hosted services: startup validators
(`ServiceTaskRegistrationValidator`, `WorkflowStepOptionsValidator`, `MaskinportenSettingsStartupCheck`,
`ProvisionedSecretsStartupCheck`, `LocaltestValidation`), `MaskinportenWellKnownRefreshService`, and the Fiks
subscriber. In Go these are goroutines started from `app.Run`.

## 7. Size numbers

### 7.1 Source

| Project | Files | LOC |
| --- | --- | --- |
| `Altinn.App.Core` | 816 | 82 085 |
| `Altinn.App.Api` | 105 | 17 918 |
| `Altinn.App.Clients.Fiks` | 52 | 4 616 |
| `Altinn.App.Analyzers` (+ internal) | 54 | 10 287 |

`Altinn.App.Core` by top-level folder:

| Folder | Files | LOC |
| --- | --- | --- |
| `Internal/` | 282 | 31 554 |
| `Features/` | 322 | 27 469 |
| `Models/` | 101 | 8 771 |
| `Helpers/` | 36 | 4 850 |
| `Infrastructure/` (platform clients) | 19 | 3 906 |
| `EFormidling/` | 19 | 2 273 |
| `Extensions/` | 16 | 1 625 |
| `Implementation/` | 4 | 802 |
| `Configuration/` | 6 | 410 |
| `Constants/`, `Exceptions/`, root | 11 | 425 |

`Internal/` (largest first): `WorkflowEngine` 96 / 9 697; `Process` 56 / 6 077; `Data` 21 / 4 965; `Expressions`
11 / 3 352; `App` 17 / 1 794; `Texts` 8 / 823; `Validation` 9 / 736; `Pdf` 7 / 574; `AccessManagement` 14 / 546;
`Instances` 3 / 490; `ProvisionedSecrets` 5 / 478; `Auth` 8 / 435; `Storage` 3 / 305; the rest under 250 each.

`Features/` (largest first): `Correspondence` 47 / 3 816; `Signing` 26 / 3 180; `Payment` 38 / 2 620; `Telemetry`
43 / 2 574; `Validation` 19 / 2 424; `Maskinporten` 20 / 1 972; `Auth` 8 / 1 910; `Process` 28 / 1 868; top-level
interface files 29 / 1 531; `Notifications` 14 / 1 419; `Bootstrap` 5 / 1 354; `Options` 17 / 922; `Action` 5 / 634;
`DataProcessing` 4 / 572; `DataLists`, `FileAnalysis`, `Redirect`, `ExternalApi`, `AccessManagement` under 250 each.

`Altinn.App.Api`: `Controllers` 39 / 11 977 (largest: `InstancesController` 2 383, `CustomOpenApiController` 1 719,
`DataController` 1 432, `WorkflowEngineCallbackController` 607, `ProcessController` 593); `Models` 27 / 1 794;
`Extensions` 12 / 1 579; `Helpers` 12 / 1 329; `Infrastructure` 14 / 1 191; `Mappers` 1 / 48.

Workflow engine itself (not part of the port, stays .NET): `src/Runtime/workflow-engine` 357 files / 79 712 LOC incl.
tests; `src/Runtime/workflow-engine-app` 31 files / 3 560 LOC.

### 7.2 Tests (`src/App/backend/test`)

| Project | Files | LOC | `[Fact]`/`[Theory]` |
| --- | --- | --- | --- |
| `Altinn.App.Core.Tests` | 324 | 92 235 | 2 512 |
| `Altinn.App.Api.Tests` | 114 | 36 216 | 579 |
| `Altinn.App.Integration.Tests` | 70 | 12 020 | 46 |
| `Altinn.App.Analyzers.Tests` | 35 | 8 664 | 299 |
| `Altinn.App.SourceGenerator.Integration.Tests` | 21 | 10 062 | 48 |
| `Altinn.App.SourceGenerator.Tests` | 17 | 6 967 | 35 |
| `Altinn.App.Clients.Fiks.Tests` | 29 | 6 287 | 147 |
| `Altinn.App.Tests.Common` | 20 | 4 688 | 0 |
| **Total** | **630** | **177 139** | **3 666** |

A `[Theory]` counts once regardless of its data rows. There are 406 `*.verified.*` snapshot files. For this topic:
`Core.Tests/Internal/Process` 27 files / 10 023 LOC / 283 tests; `Core.Tests/Internal/WorkflowEngine` 49 / 20 101 /
527; `Integration.Tests/WorkflowEngine` 14 / 3 452 / 20 (these run against a real engine in containers and are
language-neutral in principle, since they drive the app over HTTP).

## 8. Assessment

### 8.1 Framing

The target is not parity with .NET but "works with the same frontend and the same platform services". Section 2
covers the workflow engine; this section sorts the rest into *minimum* and *not needed*.

### 8.2 Minimum to work with the frontend and platform services

The path is the v9 template: instantiate → fill → validate → submit → `pdf` service task → end.

| Block | Talks to | C# reference (LOC) | Notes |
| --- | --- | --- | --- |
| BPMN model, reader, navigator, startup checks | – | ~1 500 | Without signing/payment/eFormidling config |
| Transition planning, action authorizer, process state for the frontend | PDP, engine | ~1 800 | `ProcessEngine.cs` 1 280, authorizer 149, enricher 152 |
| Workflow engine integration without mailboxes | Engine, Storage | ~9 000 | Section 2. Mailbox parts (`MintMailbox`, reply forwarder, envelope, mailbox models) are roughly 600 LOC of the 10 304 |
| Instance data unit of work, Storage mutation, data API, patch | Storage, frontend | ~7 500 | Shared with the data researcher; simpler on a dynamic model |
| Instantiation + prefill | Storage, Register, Profile | ~2 500 | `POST instances/create`; multipart, copy and stateless can wait |
| Validation service + built-in validators | frontend | ~3 700 | Needs expressions for required/expression validation |
| Expressions and layout model | – | ~6 300 | Gateways, hidden data, calculations, validation |
| `pdf` service task + PDF client | PDF service | ~1 300 | |
| Platform clients (Storage, Register, Profile, Events, PDP, Authentication) | platform | ~3 900 | |
| Auth context, tokens, PDP integration | Authentication, PDP | ~2 700 | |
| Extension registry, hooks, user actions, options/data lists | frontend | ~3 000 | Modern interfaces only (section 5.2) |
| App resources, metadata, texts | frontend | ~2 600 | |
| Remaining frontend-facing controllers (bootstrap, texts, parties, profile, …) | frontend | ~4 000 | Owned by the API researcher |

Order of magnitude: 45 000–50 000 LOC of C# to re-express, roughly half of Core + Api. The rows are folder sizes with
judgement-based deductions.

Process endpoints the frontend needs from this area: `GET process`, `PUT process/next`, `POST process/resume`,
`POST instances/create`, `POST actions` (only with server actions), plus the engine callback route.

### 8.3 Not needed for the minimum

One line each; sizes and dependencies are in section 6, affected users in 8.4.

| Feature | Entry |
| --- | --- |
| Signing | Task type + `sign` action + delegation, correspondence and notifications; ~5 000 LOC plus dependencies. Add when a signing app is to run on Go. |
| Payment | Task type + `pay` action + Nets Easy; ~3 200 LOC. |
| eFormidling | Service task with send and deferred polling; ~3 000 LOC. Fits the engine's defer model well once wanted. |
| FIKS IO / Arkiv | Separate package, KS client libraries, external stage with mailbox; ~4 600 LOC. Last. |
| Correspondence, notifications, access management, Maskinporten, Key Vault | Only needed by the features above or by custom integrations; ~9 000 LOC together. |
| Mailboxes / external stages | Engine feature only FIKS uses in-tree. |
| Copy instance, stateless apps, substatus, complete confirmation, data tags, user-defined metadata | Instance features outside the main path. |
| Compatibility code | Obsolete interfaces, shadow fields, legacy copy endpoint, v8 service-task restart path, in-flight compatibility with earlier previews. |
| Tooling | Roslyn analyzers (9 800 LOC) and `studioctl app upgrade` rewrites; replaced by startup validation. |
| Tests | 3 666 test methods and 406 snapshots are .NET-bound; only `Altinn.App.Integration.Tests` (drives the app over HTTP against a real engine) is reusable in principle. |

### 8.4 Candidates to leave out

The Go runtime does not have to copy every .NET feature. These are the candidates in this report's area, with the
evidence found and who would notice. "Docs" counts are from section 4; none of this is backed by a survey of real
apps (see "Not verified").

Extension points:

| Leave out | Why | Who is affected |
| --- | --- | --- |
| `IInstanceValidator` | `[Obsolete]`, works on ASP.NET `ModelStateDictionary` | Old apps not migrated since v7/early v8; they would not move to Go unchanged anyway |
| `IProcessTaskStart`, `IProcessTaskEnd`, `IProcessTaskAbandon`, `IProcessEnd` | Removed in v9, superseded by the `IOn…Handler` hooks | Nobody on v9. v8 apps must already migrate these for v9 |
| `IAppEvents`, `IPdfFormatter`, `IEventHandler`, `IPageOrder`, `IProcessTaskDataLocker` | Dead (`IAppEvents`) or already removed | Nobody on v9 |
| `IDataProcessor` | Superseded by `IDataWriteProcessor` for writes; its typed `object data` signature assumes generated classes. `ProcessDataRead` (change data on read) has no modern counterpart | **Many**: both sample apps use it and it is the most-registered data hook in docs/tests. Not a silent drop: offer `IDataWriteProcessor` only and document that on-read mutation is gone |
| `IFormDataValidator`, `IDataElementValidator`, `ITaskValidator` as separate interfaces | All three are wrapped to `IValidator` internally (`Features/Validation/Wrappers/`) | Nobody functionally, if Go offers one `Validator` interface plus small helper constructors. Both sample apps use the per-type forms, so helpers matter |
| `IInstantiationProcessor.DataCreation(Instance, …)` overload | Superseded by the `IInstanceDataMutator` overload | Nobody, if the mutator form is offered |
| `IAppOptionsFileHandler` | Replaces how option files are read; 1 docs file, 2 registrations in the whole monorepo | Very few |
| `IUserActionAuthorizerProvider` | Registration plumbing for DI; 0 docs files | Nobody, if Go registers an authorizer with action/task directly |
| `IExternalApiClient` | Proxy for frontend calls to external APIs; 5 docs files, no sample app | Apps that fetch external data from the frontend; can be added later without design impact |
| `IPaymentProcessor` (custom processor) | Only needed to replace Nets Easy | Apps with another payment provider; only relevant once payment exists |
| Overriding internals by DI (`IPdfService`, `IAppModel`, `IPrefill`, `IAppResources`, …) | Not a documented extension point; makes internals a public contract | Apps with unusual customisation; expose narrow options if demand appears |

Task types and process features:

| Leave out | Why | Who is affected |
| --- | --- | --- |
| `eFormidling` service task | 2 961 LOC, per-environment BPMN config, arkivmelding XML, polling | Service owners delivering to public archives via eFormidling (mostly state agencies); they stay on .NET until ported |
| `fiksArkiv` / FIKS IO | 4 616 LOC, KS NuGet clients, long-lived subscriber | Municipal-sector apps archiving through KS Fiks |
| `payment` task | 3 170 LOC, Nets Easy | Apps with fees |
| `signing` task, at least runtime-delegated signing with `ISigneeProvider`, correspondence receipts and notifications | ~5 000 LOC plus correspondence (3 816) and access management | Multi-party signing apps. Simple "user signs own data" could come first if signing is wanted early |
| `subformPdf` task | Niche variant of `pdf` | Apps with subforms that need one PDF per entry |
| `feedback` task | No stages; only meaningful with a service owner system moving the process | Apps waiting for case handling in the same instance. Cheap to include (a task type with no stages), so leaving it out saves nothing |
| External stages / mailboxes / `IServiceTaskReplyForwarder` | Only Fiks Arkiv uses them in-tree | Custom service tasks that wait for an external message |
| "Service task without workflow" restart path, in-flight compatibility with earlier previews | Exists only to carry v8 and preview instances forward | Nobody, if Go apps start with fresh instances |
| Shadow fields, backend `RemoveHiddenData` | Code comments mark backend removal as deprecated in favour of the frontend | Apps relying on shadow-field prefixes (few); hidden-data removal needs a deliberate decision because it changes stored data |
| Legacy copy endpoint `GET /legacy/instances/.../copy`, `Submited` instance event | Altinn 2 message box compatibility | Users copying from the old message box; systems still reading the Altinn 2-style event |
| Copy instance as a whole (`ICopyInstanceValidator`, `copyInstanceSettings`) | ~700 lines of controller code | Recurring-report apps; one of the two sample apps (`ra0419-02`) uses it, so this is "later", not "never" |
| Stateless and anonymous stateless apps | Separate controller and data path | Lookup-style apps without instances |
| Multipart `POST instances` with prefilled XML data parts | The simplified `POST instances/create` with `prefill` covers the frontend | System integrations that instantiate with data. Depends on the XML decision |
| Custom `IProcessExclusiveGateway` code | Expression conditions on flows cover the documented cases | Apps with gateway logic too complex for expressions; small to add (interface + lookup by id) |
| Roslyn analyzers, `studioctl app upgrade` rewrites | .NET-specific | Replaced by startup validation in Go |

Not candidates, although they may look like it: `IInstantiationProcessor` and `IInstantiationValidator` (widely
documented, one sample app), the four `IOn…Handler` hooks, `IUserAction`, `IServiceTask` with plain stages,
`IAppOptionsProvider`/`IInstanceAppOptionsProvider`, `IDataListProvider`, file analyzers/validators (needed for
attachment MIME checks), and the `confirmation` task.

### 8.5 Risks specific to this area

- Two moving contracts (workflow engine, Storage mutation endpoint) with a single existing client. Any change must
  now land in two runtimes.
- Idempotency and replay rules (Storage replay by `Idempotency-Key`, binary blob versions kept seven days, 48-hour
  replay record) are subtle and are where a second implementation is most likely to diverge.
- The v9 model is not yet in general production; a Go runtime on v9 would be validated against an engine that itself
  has little production mileage.
- The app developer contract for hooks changed in v9 (idempotent, result values instead of exceptions, no direct
  Storage writes). A Go API should adopt the v9 contract from the start, whichever engine model is chosen.

## Not verified

- **v8 behaviour.** The v8 process engine source is not in this checkout. Statements about v8 (`IProcessTaskStart`
  etc., in-request execution) come from the v9 upgrade guide and v8 docs pages, not from code.
- **How commonly each extension point is used.** Only two apps were available locally, one on 8.12.9 and one on
  9.0.0-preview.14. The "Apps" column is therefore anecdotal, and the "Docs" column counts file mentions (nb and en
  pages counted separately), not usage. A survey of real app repositories was not done.
- **`IAppOptionsProvider` in `ra0419-02`** is inferred from `AddSSBClassificationCodelistProvider` (package
  `Altinn.Codelists`); the package source was not read.
- **Workflow engine wire format details** (exact JSON of enqueue requests, token claims, state signature layout) were
  read from the docs and file lists, not traced field by field. `WorkflowEngineService.cs` (939 l.),
  `ProcessNextRequestFactory.cs` (687 l.) and `ServiceTaskRelay.cs` (489 l.) were not read in full.
- **Signing, payment, eFormidling, Fiks, correspondence internals**: sized and outlined from file structure, DI
  registration and task classes; the service classes were not read.
- **External dependency claims** for Fiks (AMQP, ASiC-E) come from general knowledge of `KS.Fiks.IO.Client`, not
  from reading the package. Whether a Go client for Fiks IO exists was not checked.
- **Where exactly `IValidateQueryParamPrefill` runs for stateful instantiation**: seen in
  `StatelessDataController.cs`; the second `Get<IValidateQueryParamPrefill>` call site was counted but not opened.
- **Minimum-core LOC estimates** in 8.2 are sums of folder sizes with judgement-based deductions, not measured.
- **Test counts** are attribute greps; `[Theory]` data rows are not expanded and nothing was executed.
- **Production rollout status** of the workflow engine is quoted from `src/Runtime/workflow-engine-app/README.md` as
  of this commit.
- **Engine enqueue parameters**: the .NET client sends `Idempotency-Key` and `Collection-Key` as headers, while the
  engine's technical guide words them as query parameters. The engine's `EnqueueWorkflows` handler signature was not
  read to see which forms it accepts.
- **App-to-engine authentication**: the client code adds no credentials; whether network policy or a gateway protects
  the engine API in the clusters was not checked.
- **Whether Storage still accepts a v8-style in-request transition** was not checked; this affects only the rejected
  alternative in 2.6.
- **"No configuration switch"** for the engine integration is based on the unconditional DI registration and a grep
  for flags, not on an exhaustive read of every settings class.
- No code was built or run for this report.
