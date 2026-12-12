package process

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Command keys of the workflow engine steps (design/process.md 2.8).
const (
	KeyAcquireProcessingStatus     = "AcquireProcessingStatus"
	KeyCommonTaskFinalization      = "CommonTaskFinalization"
	KeyCommitProcessState          = "CommitProcessState"
	KeyCleanupGeneratedFromTask    = "CleanupGeneratedFromTask"
	KeyCommonTaskInitialization    = "CommonTaskInitialization"
	KeyExecuteServiceTask          = "ExecuteServiceTask"
	KeyDeleteDataOnProcessEnd      = "DeleteDataOnProcessEnd"
	KeyConfirmCompleteOnProcessEnd = "ConfirmCompleteOnProcessEnd"
	KeyReleaseProcessingStatus     = "ReleaseProcessingStatus"
)

// Payload $type discriminators.
const (
	PayloadAcquire     = "acquireProcessingStatus"
	PayloadCommit      = "processStateChange"
	PayloadInit        = "commonTaskInitialization"
	PayloadServiceTask = "executeServiceTask"
)

// Workflow and step labels (design/process.md 2.3).
const (
	LabelSourceTask   = "processNextSourceTask"
	LabelSourceFlow   = "processNextSourceFlow"
	LabelTargetTask   = "processNextTargetTask"
	LabelInstanceGUID = "processNextInstanceGuid"
	LabelElement      = "processNextElement"
)

// AcquireOperationID is the operationId of the acquire workflow.
const AcquireOperationID = "Process next: Mark instance as processing"

// ServiceTaskTimeout is the maxExecutionTime of an ExecuteServiceTask step (.NET ExecuteServiceTask
// DefaultServiceTaskTimeout).
const ServiceTaskTimeout = 10 * time.Minute

// Step is one engine step of a transition.
type Step struct {
	Key     string          // command key, e.g. "CommitProcessState"
	Payload json.RawMessage // command payload, nil when the command takes none
	Element string          // the processNextElement label, "" for none
	// OperationID is the step's operationId: the key, or "ExecuteServiceTask: 0" for a service task item.
	OperationID string
	// MaxExecutionTime is the step's command.maxExecutionTime, 0 for none (the engine's default).
	MaxExecutionTime time.Duration
}

// Labels returns the step labels: processNextElement when the step runs for an element, else nil.
func (s Step) Labels() map[string]string {
	if s.Element == "" {
		return nil
	}
	return map[string]string{LabelElement: s.Element}
}

// PlanOptions are the app settings that change the plan.
type PlanOptions struct {
	// RemoveHiddenData is AppSettings__RemoveHiddenData. It does not change the steps: CommonTaskFinalization is
	// planned either way and reads the setting when it runs.
	RemoveHiddenData bool
	ConfirmOnEnd     bool // applicationmetadata onProcessEnd.confirm
}

// AcquirePayload is the payload of AcquireProcessingStatus.
type AcquirePayload struct {
	Type   string     `json:"$type"` // "acquireProcessingStatus"
	Change Transition `json:"processStateChange"`
}

// CommitPayload is the payload of CommitProcessState.
type CommitPayload struct {
	Type   string     `json:"$type"` // "processStateChange"
	Change Transition `json:"processStateChange"`
}

// InitPayload is the payload of CommonTaskInitialization. Prefill is always null in M3.
type InitPayload struct {
	Type    string            `json:"$type"` // "commonTaskInitialization"
	Prefill map[string]string `json:"prefill"`
}

// ServiceTaskPayload is the payload of ExecuteServiceTask.
type ServiceTaskPayload struct {
	Type            string `json:"$type"` // "executeServiceTask"
	ServiceTaskType string `json:"serviceTaskType"`
	ItemIndex       int    `json:"itemIndex"`
}

// AcquireStep is the one step of the acquire workflow, with the unstamped transition as its payload.
func AcquireStep(t Transition) Step {
	return Step{Key: KeyAcquireProcessingStatus, OperationID: KeyAcquireProcessingStatus,
		Payload: marshal(AcquirePayload{Type: PayloadAcquire, Change: t})}
}

// Plan returns the steps of the primary workflow after AcquireProcessingStatus, in order (design/process.md 1.4,
// 2.8): end or abandon steps, CommitProcessState, start steps, the first service task step or
// ReleaseProcessingStatus, or the process end steps. Release reports whether the last step releases the instance.
// The steps are derived from the events, as .NET's ProcessNextRequestFactory.AssembleSteps does; a service task is
// recognised by t.Target.Kind. No app hooks and no task type stages are planned: the runtime has none.
func Plan(t Transition, o PlanOptions) (steps []Step, release bool) {
	var before, after, postCommit []Step
	serviceTask := false
	for _, e := range t.Events {
		element := ""
		if e.ProcessInfo != nil {
			if e.ProcessInfo.CurrentTask != nil {
				element = e.ProcessInfo.CurrentTask.ElementID
			}
		}
		switch e.EventType {
		case EventEndTask:
			before = append(before, step(KeyCommonTaskFinalization, nil, element))
		case EventAbandonTask:
			// Abandon has only task type stages and the abandon hook; neither exists here.
		case EventStartTask:
			after = append(after,
				step(KeyCleanupGeneratedFromTask, nil, element),
				step(KeyCommonTaskInitialization, marshal(InitPayload{Type: PayloadInit}), element))
			if t.Target.Kind == TargetServiceTask && e.ProcessInfo != nil && e.ProcessInfo.CurrentTask != nil {
				serviceTask = true
				postCommit = append(postCommit, Step{Key: KeyExecuteServiceTask, OperationID: KeyExecuteServiceTask + ": 0",
					MaxExecutionTime: ServiceTaskTimeout,
					Payload: marshal(ServiceTaskPayload{Type: PayloadServiceTask,
						ServiceTaskType: e.ProcessInfo.CurrentTask.AltinnTaskType})})
			}
		case EventEndEvent:
			postCommit = append(postCommit, step(KeyDeleteDataOnProcessEnd, nil, ""))
			if o.ConfirmOnEnd {
				postCommit = append(postCommit, step(KeyConfirmCompleteOnProcessEnd, nil, ""))
			}
		}
	}
	commit := marshal(CommitPayload{Type: PayloadCommit, Change: t})
	if commit == nil {
		return nil, false
	}
	steps = append(steps, before...)
	steps = append(steps, step(KeyCommitProcessState, commit, ""))
	steps = append(steps, after...)
	steps = append(steps, postCommit...)
	if !serviceTask {
		steps = append(steps, step(KeyReleaseProcessingStatus, nil, ""))
	}
	return steps, !serviceTask
}

func step(key string, payload json.RawMessage, element string) Step {
	return Step{Key: key, OperationID: key, Payload: payload, Element: element}
}

// marshal returns nil when v cannot be marshalled, which only an Extra member holding invalid JSON causes; Plan
// then returns no steps, which the engine refuses.
func marshal(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// Labels returns the workflow labels of design/process.md 2.3: the source task and its flow when the transition
// leaves a task, the target task when it enters one, and the instance guid in N format.
func Labels(t Transition, instanceGUID string) map[string]string {
	labels := map[string]string{}
	if ct := t.Old.CurrentTask; ct != nil && ct.ElementID != "" {
		labels[LabelSourceTask] = ct.ElementID
		flow := 0
		if ct.Flow != nil {
			flow = *ct.Flow
		}
		labels[LabelSourceFlow] = strconv.Itoa(flow)
	}
	if ct := t.New.CurrentTask; ct != nil && ct.ElementID != "" {
		labels[LabelTargetTask] = ct.ElementID
	}
	labels[LabelInstanceGUID] = guidN(instanceGUID)
	return labels
}

// OperationID returns "Process next: {from} -> {to}" for the primary workflow of the transition.
func OperationID(t Transition) string {
	from, to := "Start event", "End event"
	switch {
	case t.Old.CurrentTask != nil && t.Old.CurrentTask.ElementID != "":
		from = t.Old.CurrentTask.ElementID
	case t.New.StartEvent != "":
		from = t.New.StartEvent
	}
	switch {
	case t.New.CurrentTask != nil && t.New.CurrentTask.ElementID != "":
		to = t.New.CurrentTask.ElementID
	case t.New.EndEvent != "":
		to = t.New.EndEvent
	}
	return "Process next: " + from + " -> " + to
}

// AcquireIdempotencyKey is the Idempotency-Key of the acquire workflow: process-next-operation-{guid:N}-{version}.
func AcquireIdempotencyKey(instanceGUID string, instanceVersion int64) string {
	return "process-next-operation-" + guidN(instanceGUID) + "-" + strconv.FormatInt(instanceVersion, 10)
}

// DependentIdempotencyKey is the Idempotency-Key of a workflow enqueued from a callback of the workflow with the id:
// process-next-dependent-{workflowId:N}.
func DependentIdempotencyKey(workflowID string) string {
	return "process-next-dependent-" + guidN(workflowID)
}

// guidN writes a guid in .NET's N format: 32 lowercase hex digits without hyphens.
func guidN(guid string) string { return strings.ToLower(strings.ReplaceAll(guid, "-", "")) }
