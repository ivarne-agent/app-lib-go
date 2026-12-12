package api

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
)

// statusBudget bounds the engine read of enriched and GET process (ProcessStateEnricher.WorkflowStatusResolutionBudget).
const statusBudget = 5 * time.Second

// Values of workflowStatus.Status (WorkflowActivityStatus).
const (
	workflowIdle       = "idle"
	workflowProcessing = "processing"
	workflowFailed     = "failed"
)

// workflowStatus is AppProcessWorkflowStatus, process.workflow of enriched and GET process: what the engine is doing
// with the instance.
type workflowStatus struct {
	Status         string              `json:"status"`
	TargetTask     string              `json:"targetTask,omitempty"`
	Retrying       bool                `json:"retrying,omitempty"`
	FailedAttempts int                 `json:"failedAttempts,omitempty"`
	FirstFailedAt  *time.Time          `json:"firstFailedAt,omitempty"`
	WaitingReason  string              `json:"waitingReason,omitempty"`
	Progress       *workflowProgress   `json:"progress,omitempty"`
	StartedAt      *time.Time          `json:"startedAt,omitempty"`
	ResumedAt      *time.Time          `json:"resumedAt,omitempty"`
	CurrentTime    *time.Time          `json:"currentTime,omitempty"`
	Failure        *appWorkflowFailure `json:"failure,omitempty"`
	failure        *workflowFailure    // the whole failure, for process/resume
}

type workflowProgress struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

// appWorkflowFailure is AppProcessWorkflowFailure: the kind, the workflow and when.
type appWorkflowFailure struct {
	Kind       string     `json:"kind"`
	WorkflowID string     `json:"workflowId,omitempty"`
	OccurredAt *time.Time `json:"occurredAt,omitempty"`
}

// resolveWorkflowStatus is WorkflowEngineService.ResolveWorkflowTaskStatus: idle without asking the engine when the
// process has no current task (not started or ended) or no engine is configured; otherwise from the heads of the
// instance's collection, an active head being processing and a failed, canceled or dependency-failed head failed.
func (s *Server) resolveWorkflowStatus(ctx context.Context, in *instance.Instance) (workflowStatus, error) {
	idle := workflowStatus{Status: workflowIdle}
	if in.Process == nil || in.Process.CurrentTask == nil || in.Process.CurrentTask.ElementID == "" || s.engine == nil {
		return idle, nil
	}
	ctx, cancel := context.WithTimeout(ctx, statusBudget)
	defer cancel()
	key := strings.ToLower(in.GUID())
	c, err := s.engine.Collection(ctx, s.files.Org(), s.files.App(), key)
	if err != nil {
		return workflowStatus{}, fmt.Errorf("live workflow status of instance %s: %w", in.ID, err)
	}
	if c == nil || len(c.Heads) == 0 {
		return idle, nil
	}
	for _, h := range c.Heads {
		if !workflowengine.Active(h.Status) {
			continue
		}
		ws := workflowStatus{Status: workflowProcessing, TargetTask: h.Labels[process.LabelTargetTask],
			Retrying: h.Status == workflowengine.StatusRequeued, FirstFailedAt: h.FirstFailedAt, StartedAt: h.CreatedAt,
			ResumedAt: h.ResumedAt, CurrentTime: c.CurrentTime}
		if h.StepsCompleted != nil && h.StepsTotal != nil && *h.StepsTotal > 0 {
			ws.Progress = &workflowProgress{Completed: *h.StepsCompleted, Total: *h.StepsTotal}
		}
		if h.WaitingReason != nil {
			ws.WaitingReason = *h.WaitingReason
		}
		if h.FailedAttempts != nil {
			ws.FailedAttempts = *h.FailedAttempts
		}
		return ws, nil
	}
	i := slices.IndexFunc(c.Heads, func(h workflowengine.Head) bool {
		return h.Status == workflowengine.StatusFailed || h.Status == workflowengine.StatusCanceled ||
			h.Status == workflowengine.StatusDependencyFailed
	})
	if i < 0 {
		return idle, nil
	}
	head := c.Heads[i]
	chain, err := s.currentChain(ctx, key, "")
	if err != nil {
		return workflowStatus{}, fmt.Errorf("live workflow status of instance %s: %w", in.ID, err)
	}
	ws := workflowStatus{Status: workflowFailed, TargetTask: head.Labels[process.LabelTargetTask]}
	if ws.TargetTask == "" {
		for _, w := range chain {
			if strings.EqualFold(w.DatabaseID, head.DatabaseID) {
				ws.TargetTask = w.Labels[process.LabelTargetTask]
			}
		}
	}
	if f := buildWorkflowFailure(chain); f != nil {
		ws.failure = f
		ws.Failure = &appWorkflowFailure{Kind: f.Kind, WorkflowID: f.WorkflowID, OccurredAt: f.occurredAt}
	}
	return ws, nil
}

// elementType is ProcessElement.ElementType(): "ServiceTask" for a bpmn:serviceTask, else "Task".
func elementType(t *appfiles.Task) string {
	if t.Kind == appfiles.KindServiceTask {
		return "ServiceTask"
	}
	return "Task"
}

// processTasks are the tasks of process.bpmn as processTasks lists them.
func (s *Server) processTasks() []*appfiles.Task {
	if s.process != nil {
		return s.process.Tasks()
	}
	var out []*appfiles.Task
	if p := s.files.Process(); p != nil {
		for i := range p.Tasks {
			out = append(out, &p.Tasks[i])
		}
	}
	return out
}

// enrichedProcess is ProcessStateEnricher.Enrich: the process state with the current task's actions and flags,
// the process's tasks and, when asked for, the workflow status.
func (s *Server) enrichedProcess(ctx context.Context, p *auth.Principal, in *instance.Instance, includeWorkflow bool) (wireEnrichedProcess, error) {
	ep := wireEnrichedProcess{ProcessTasks: []wireProcessTask{}}
	if in.Process != nil {
		ep.Status, ep.Started, ep.StartEvent, ep.Ended, ep.EndEvent = string(in.Process.Status), in.Process.Started, in.Process.StartEvent, in.Process.Ended, optString(in.Process.EndEvent)
		ep.CurrentTask = taskInfo(in.Process.CurrentTask)
	}
	var current *appfiles.Task
	for _, t := range s.processTasks() {
		ep.ProcessTasks = append(ep.ProcessTasks, wireProcessTask{AltinnTaskType: t.Type, ElementID: t.ID, ElementType: elementType(t)})
		if t.ID == currentTaskID(in) {
			current = t
		}
	}
	if current != nil && ep.CurrentTask != nil {
		perms, err := s.taskPermissions(ctx, p, in)
		if err != nil {
			return wireEnrichedProcess{}, err
		}
		ep.CurrentTask.Actions, ep.CurrentTask.UserActions = perms.actionsMap(), perms.Actions
		ep.CurrentTask.Read, ep.CurrentTask.Write = &perms.Read, &perms.Write
		ep.CurrentTask.ElementType = elementType(current)
	}
	if includeWorkflow {
		ws, err := s.resolveWorkflowStatus(ctx, in)
		if err != nil {
			return wireEnrichedProcess{}, err
		}
		ep.Workflow = &ws
	}
	return ep, nil
}

// taskOf is the task of process.bpmn with the id, nil when there is none.
func (s *Server) taskOf(id string) *appfiles.Task {
	if id == "" {
		return nil
	}
	if s.process != nil {
		t, _ := s.process.Task(id)
		return t
	}
	if p := s.files.Process(); p != nil {
		return p.Task(id)
	}
	return nil
}
