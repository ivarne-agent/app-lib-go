# M3 WP1: BPMN model, navigation, transition, plan

WP1 of [`design/process.md`](../design/process.md) section 8: the extended BPMN reader in `internal/appfiles/bpmn.go`
and the pure package `internal/process/`. No I/O; gateway conditions are evaluated by the caller.

## Exported API as built

`appfiles` (the existing `Process.StartEvent`, `Tasks`, `Task(id)`, `TaskIDs()` and `FirstTask()` are unchanged):

- as designed: `ElementKind` with `KindStartEvent … KindOther`, `Element{ID, Name, Kind, Incoming, Outgoing}`,
  `SequenceFlow{ID, Source, Target, Condition}`, `Gateway{ID, Name, Default, ConnectedDataTypeID}`,
  `PDFConfig{FilenameTextResourceKey, AutoPDFTaskIDs}`, `Task.Kind`, `Task.PDF`, `Process.ID`, `Elements`, `Flows`,
  `Gateways`, `EndEvents`, `Element(id)`, `Gateway(id)`, `FlowsFrom(id)`.
- added: `Element.Tag` (local XML name, so a `userTask` can be named in errors), `Process.DuplicateIDs`,
  `ElementKind.String()`, `ParseProcess(data)` (the reader without `Load`). `SequenceFlow.Condition` is nil when
  absent and empty (non-nil) when blank. `Task.Kind` is `KindOther` for `userTask` and other `*Task` elements.

`process`:

- as designed: `Model`, `TaskTypes`, `NewModel(p, types, pdfLayout, dataTypeExists)`, `TargetKind`
  (`TargetTask`, `TargetServiceTask`, `TargetEndEvent`), `Target`, `Gateway`, `Condition`, `(*Model).Next`, `Task`,
  `Tasks`, `IsServiceTask`, `RejectAllowed`, `AllowedActions(taskType)`, `Transition{Old, New, Events, Target, Reject}`,
  `Compute(in, target, action)`, `(*Transition).Stamp(at, user)`, `Step{Key, Payload, Element}`, `PlanOptions`,
  `Plan(t, o) (steps, release)`, `AcquirePayload`, `CommitPayload`, `InitPayload`, `ServiceTaskPayload`,
  `Labels(t, guid)`, `OperationID(t)`.
- added to `Step`: `OperationID` (`"ExecuteServiceTask: 0"` differs from the key) and `MaxExecutionTime`
  (`10m` on `ExecuteServiceTask`, `"00:10:00"` on the wire; 0 = send null), and `(Step).Labels()` (the
  `processNextElement` step label or nil).
- added helpers: `AcquireStep(t)` (the acquire workflow's one step with its payload), `AcquireOperationID`,
  `AcquireIdempotencyKey(guid, instanceVersion)`, `DependentIdempotencyKey(workflowID)`, `DefaultTaskTypes()`,
  `(*Model).Process()`, `ErrNoCurrentTask`, and constants for command keys (`Key…`), payload `$type`s (`Payload…`),
  labels (`Label…`), event types (`Event…`), flow types, task types, actions, `PDFDataType`, `ServiceTaskTimeout`.
- `Transition` marshals as `{"oldProcessState","newProcessState","events"}` (`Target`, `Reject` are `json:"-"`) and has
  an `UnmarshalJSON` that derives `Target` (from the new state; a service task when the type is a built-in service
  task type, i.e. `pdf`) and `Reject` (a `process_AbandonTask` event). So the acquire callback can unmarshal the
  `AcquirePayload`, `Stamp` it and `Plan` it.
- `Plan` returns nil steps if the transition cannot be marshalled (only an `Extra` member with invalid JSON can cause
  it); the engine then refuses the enqueue. The signature stays as designed.
- `PlanOptions.RemoveHiddenData` does not change the steps: `CommonTaskFinalization` is always planned and reads the
  setting when it runs.

## Verified against the capture

`internal/process/capture_test.go` replays five captured `process/next` (A-12, B-13, B-16, B-20, B-23) on the reference
app's `process.bpmn`: `Next` through `Gateway_1`/`Gateway_2` with a stub condition (no data), `Compute`, then

- the acquire step: operation id, key, payload (equal after dropping .NET's null members), workflow operation id,
  `Idempotency-Key` from the instance version in the state summary, workflow labels;
- the transition read back from that payload (`Target`, `Reject` derived), stamped with the captured time and user,
  `Plan`: every step's operation id, command key, `maxExecutionTime`, step labels and payload (the stamped
  `CommitProcessState` payload included), `release`; `OperationID`; workflow labels; the primary's
  `process-next-dependent-{acquireId:N}` key from the acquire response;
- for the two PDF runs, the continuation from `Task_Pdf` (from the stamped new state of the primary):
  `Next` to `EndEvent_1`, `Compute`, `Stamp` with the captured end time, `Plan`, operation id, labels, key.

That covers transitions (b), (c) with its continuation, (d), and (c)'s tail as the end of (a). The golden reader test
(`internal/appfiles/bpmn_test.go`) checks every element, flow, condition, gateway and task of the reference
`process.bpmn`.

## Deviations from the design

- `Step` has two more fields and `Transition` an `UnmarshalJSON` (above); helpers added.
- Gateway startup check follows .NET, which is stricter than 5.2 item 3: for a gateway without conditions (Go has
  no app gateway code, D6) every non-default flow must also have a condition unless the gateway has one flow and no
  default (`ProcessTaskConfigurationValidationService.cs` `ValidateExclusiveGateways`). Messages are .NET's.
- Additional startup findings (Go additions): a `default` that is not an outgoing flow; duplicate ids; a task,
  gateway or flow without id; a flow without `sourceRef`/`targetRef`; a flow touching an unsupported element;
  gateways that loop only through gateways (navigation also guards against it).
- 5.2 item 2: `pdfLayout` is a bool, so "pdfLayoutName set but its layout missing" cannot be told from "not set"; with
  `autoPdfTaskIds` present such a task passes, where .NET refuses it (`PdfServiceTask.cs` `GetUnrenderableConfigurationReason`).
  The caller should report a missing named layout itself, or the callback could become tri-state.
- `Model.Tasks()` lists `bpmn:task` elements before `bpmn:serviceTask` elements, as .NET does
  (`ProcessReader.cs:65`), not in file order. The reference app's order is the same either way.
- `oldProcessState` is a copy of `started`, `startEvent` and `currentTask` only (no `status`, `ended`, `endEvent`), as
  .NET builds it (`ProcessEngine.cs:868-873`) and as the capture shows.
- A nil `pdfLayout` answers false; a nil `dataTypeExists` skips the data type checks; a nil `types` means
  `DefaultTaskTypes()`.
- `AllowedActions` and `Transition.UnmarshalJSON` know the service task types from `DefaultTaskTypes()`, not from the
  `TaskTypes` given to `NewModel`. Fine while `pdf` is the only service task type.

## Not verified

- Transition (a) as a direct `Task_1 → EndEvent_1`: never captured; tested against the design's step list.
- Gateway conditions with real data: the capture test stubs them; the evaluator (`layout`, service owner reads) is WP4.
- `ConfirmCompleteOnProcessEnd` position (before the release) is from the .NET source only.
- Org and system user actors in `Stamp`: only the user actor was captured.
- The `$type`-less `null` payload steps: compared as "no payload"; WP2 decides how a nil payload is written (`null`).

## For docs/dotnet-oddities.md

- **processTasks order is element type, not file order.** `Internal/Process/ProcessReader.cs:65` returns
  `[.. Tasks, .. ServiceTasks]`, so a service task before a user task in the file is listed after it in
  `processTasks`. Go mirrors.
- **A `reject` action with surrounding whitespace is not recognised.** `Internal/Process/ProcessReaderExtensions.cs:22`
  compares the raw XML text of `<altinn:action>`; `<altinn:action> reject </altinn:action>` does not allow reject.
  Go trims action ids (existing `appfiles` behaviour).
- **A gateway `default` that names no outgoing flow is silently no default.** `Internal/Process/ProcessNavigator.cs:92`
  finds nothing and the gateway errors only when no condition holds; startup
  (`ProcessTaskConfigurationValidationService.cs` `ValidateExclusiveGateways`) does not report it. Go refuses it at
  startup.
- **A flow to a non-existent element is dropped silently.** `Internal/Process/ProcessReader.cs:176-179` adds nothing
  for an unknown `targetRef`, so the transition fails later with "Next process element was unexpectedly null"
  (`ProcessEngine.cs:862-864`), a 500. Go refuses it at startup.
- **A gateway without conditions and without outgoing flows contributes nothing instead of failing.**
  `ProcessNavigator.cs:136-145` only throws for an empty choice when a gateway filter ran; without one the gateway
  yields no element, and the error surfaces as "unexpectedly null" as above. Go reports the gateway by id.
