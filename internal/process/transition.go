package process

import (
	"encoding/json"
	"errors"
	"maps"
	"time"

	"altinn.studio/app-lib-go/instance"
)

// Instance event types of a transition (Storage's InstanceEventType names, misspelling included).
const (
	EventEndTask     = "process_EndTask"
	EventAbandonTask = "process_AbandonTask"
	EventStartTask   = "process_StartTask"
	EventEndEvent    = "process_EndEvent"
	EventSubmitted   = "Submited"
)

// Flow types of a new current task.
const (
	FlowTypeComplete = "CompleteCurrentMoveToNext"
	FlowTypeAbandon  = "AbandonCurrentMoveToNext"
)

// ErrNoCurrentTask is returned by Compute for an instance without a process or a current task.
var ErrNoCurrentTask = errors.New("process: the instance has no current task")

// Transition is ProcessStateChange: the states before and after, and the events, with times and users unset until
// Stamp. It marshals as {"oldProcessState","newProcessState","events"}; Target and Reject are derived again when
// it is unmarshalled.
type Transition struct {
	Old    instance.ProcessState    `json:"oldProcessState"`
	New    instance.ProcessState    `json:"newProcessState"`
	Events []instance.InstanceEvent `json:"events"`
	Target Target                   `json:"-"`
	Reject bool                     `json:"-"`
}

// Compute builds the transition from the current state to target (design/process.md 5.4, ProcessEngine
// ComputeNextTransition). action "reject" abandons the current task; the caller decides whether reject is allowed.
func Compute(in *instance.Instance, target Target, action string) (Transition, error) {
	if in == nil || in.Process == nil || in.Process.CurrentTask == nil || in.Process.CurrentTask.ElementID == "" {
		return Transition{}, ErrNoCurrentTask
	}
	cur := in.Process
	reject := action == ActionReject
	old := instance.ProcessState{Started: cloneTime(cur.Started), StartEvent: cur.StartEvent, CurrentTask: cloneTask(cur.CurrentTask)}
	newState := instance.ProcessState{Started: cloneTime(cur.Started), StartEvent: cur.StartEvent}
	event := func(eventType string, info instance.ProcessState) instance.InstanceEvent {
		return instance.InstanceEvent{InstanceID: in.ID, InstanceOwnerPartyID: in.InstanceOwner.PartyID, EventType: eventType,
			ProcessInfo: cloneState(info)}
	}
	leave := EventEndTask
	if reject {
		leave = EventAbandonTask
	}
	events := []instance.InstanceEvent{event(leave, old)}
	switch target.Kind {
	case TargetEndEvent:
		newState.EndEvent = target.ID
		events = append(events, event(EventEndEvent, newState), event(EventSubmitted, newState))
	case TargetTask, TargetServiceTask:
		flow := 1
		if cur.CurrentTask.Flow != nil {
			flow = *cur.CurrentTask.Flow + 1
		}
		flowType := FlowTypeComplete
		if reject {
			flowType = FlowTypeAbandon
		}
		newState.CurrentTask = &instance.ProcessElementInfo{Flow: &flow, ElementID: target.ID, Name: target.Name,
			AltinnTaskType: target.TaskType, FlowType: flowType}
		events = append(events, event(EventStartTask, newState))
	default:
		return Transition{}, errors.New("process: the target is neither a task nor an end event")
	}
	return Transition{Old: old, New: newState, Events: events, Target: target, Reject: reject}, nil
}

// Stamp sets started/ended and every event's created and user (ProcessEngine.ApplyExecutionContext). at is the
// executionReferenceTime of the step that enqueues the transition. It first copies New and the events, so a
// copy of t made before (cp := t; cp.Stamp(...)) and the user are not changed, and no two events share a user.
func (t *Transition) Stamp(at time.Time, user instance.PlatformUser) {
	at = at.UTC()
	t.New = *cloneState(t.New)
	events := make([]instance.InstanceEvent, len(t.Events))
	for i, e := range t.Events {
		e.Extra = maps.Clone(e.Extra)
		e.RelatedUser = cloneUser(e.RelatedUser)
		if e.ProcessInfo != nil {
			e.ProcessInfo = cloneState(*e.ProcessInfo)
		}
		events[i] = e
	}
	t.Events = events
	if t.New.CurrentTask != nil {
		t.New.CurrentTask.Started = cloneTime(&at)
	} else if t.New.EndEvent != "" {
		t.New.Ended = cloneTime(&at)
	}
	for i := range t.Events {
		e := &t.Events[i]
		e.Created = cloneTime(&at)
		e.User = cloneUser(&user)
		if e.ProcessInfo == nil {
			continue
		}
		switch e.EventType {
		case EventStartTask:
			if e.ProcessInfo.CurrentTask != nil {
				e.ProcessInfo.CurrentTask.Started = cloneTime(&at)
			}
		case EventEndEvent, EventSubmitted:
			e.ProcessInfo.Ended = cloneTime(&at)
		}
	}
}

// UnmarshalJSON reads a ProcessStateChange and derives Target and Reject from it: the target from the new state
// (a service task when its type is a built-in service task type), Reject from a process_AbandonTask event.
func (t *Transition) UnmarshalJSON(data []byte) error {
	var raw struct {
		Old    *instance.ProcessState   `json:"oldProcessState"`
		New    *instance.ProcessState   `json:"newProcessState"`
		Events []instance.InstanceEvent `json:"events"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*t = Transition{Events: raw.Events}
	if raw.Old != nil {
		t.Old = *raw.Old
	}
	if raw.New != nil {
		t.New = *raw.New
	}
	switch {
	case t.New.CurrentTask != nil:
		ct := t.New.CurrentTask
		t.Target = Target{ID: ct.ElementID, Name: ct.Name, TaskType: ct.AltinnTaskType, Kind: TargetTask}
		if isBuiltInServiceTaskType(ct.AltinnTaskType) {
			t.Target.Kind = TargetServiceTask
		}
	case t.New.EndEvent != "":
		t.Target = Target{ID: t.New.EndEvent, Kind: TargetEndEvent}
	}
	for _, e := range t.Events {
		if e.EventType == EventAbandonTask {
			t.Reject = true
		}
	}
	return nil
}

func cloneUser(u *instance.PlatformUser) *instance.PlatformUser {
	if u == nil {
		return nil
	}
	c := *u
	c.Extra = maps.Clone(u.Extra)
	c.UserID, c.EndUserSystemID = cloneInt(u.UserID), cloneInt(u.EndUserSystemID)
	return &c
}

func cloneInt(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func cloneTask(t *instance.ProcessElementInfo) *instance.ProcessElementInfo {
	if t == nil {
		return nil
	}
	c := *t
	c.Extra = maps.Clone(t.Extra)
	if t.Flow != nil {
		f := *t.Flow
		c.Flow = &f
	}
	c.Started, c.Ended = cloneTime(t.Started), cloneTime(t.Ended)
	if t.Validated != nil {
		v := *t.Validated
		v.Extra = maps.Clone(t.Validated.Extra)
		v.Timestamp = cloneTime(t.Validated.Timestamp)
		c.Validated = &v
	}
	return &c
}

func cloneState(s instance.ProcessState) *instance.ProcessState {
	c := s
	c.Extra = maps.Clone(s.Extra)
	c.Started, c.Ended = cloneTime(s.Started), cloneTime(s.Ended)
	c.CurrentTask = cloneTask(s.CurrentTask)
	return &c
}
