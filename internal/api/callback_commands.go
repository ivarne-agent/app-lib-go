package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/calculate"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/process"
)

// commands are the command keys this runtime implements besides AcquireProcessingStatus (design/process.md 2.8).
// The others (task type stages, app hooks, Altinn events, mailboxes) are never planned, and a callback for one
// answers 404 with the marker.
var commands = map[string]command{
	process.KeyCommonTaskFinalization:      (*Server).cmdTaskFinalization,
	process.KeyCommitProcessState:          (*Server).cmdCommitProcessState,
	process.KeyCleanupGeneratedFromTask:    (*Server).cmdCleanupGeneratedFromTask,
	process.KeyCommonTaskInitialization:    (*Server).cmdTaskInitialization,
	process.KeyExecuteServiceTask:          (*Server).cmdExecuteServiceTask,
	process.KeyDeleteDataOnProcessEnd:      (*Server).cmdDeleteDataOnProcessEnd,
	process.KeyConfirmCompleteOnProcessEnd: (*Server).cmdConfirmCompleteOnProcessEnd,
	process.KeyReleaseProcessingStatus:     (*Server).cmdReleaseProcessingStatus,
}

func failf(format string, args ...any) commandResult {
	return commandResult{Permanent: fmt.Errorf(format, args...)}
}

// readFailed is a failure to read form data: a Storage error is retried, data that cannot be parsed is not.
func readFailed(err error) commandResult {
	if httpx.StatusOf(err) != 0 || errors.Is(err, context.DeadlineExceeded) {
		return commandResult{Retryable: err}
	}
	var te *httpx.TransportError
	if errors.As(err, &te) {
		return commandResult{Retryable: err}
	}
	return commandResult{Permanent: err}
}

// cmdTaskFinalization is CommonTaskFinalization (design/process.md 6.2): for every form data element of the task
// being left, remove the row ids and, unless AppSettings__RemoveHiddenData is false and when the task has layouts,
// the hidden data (rows of hidden repeating groups deleted, removeWhenHidden honoured, no language: P15).
func (s *Server) cmdTaskFinalization(ctx context.Context, c *commandContext) commandResult {
	in := c.Work.in
	taskID := currentTaskID(in)
	if taskID == "" {
		return failf("task finalization requires a current task")
	}
	for _, el := range in.Data {
		dt := s.files.DataType(el.DataType)
		if dt == nil || !dt.IsFormData() || !dt.BoundTo(taskID) {
			continue
		}
		doc, err := c.Work.FormData(ctx, el.ID)
		if err != nil {
			return readFailed(err)
		}
		doc.RemoveRowIDs()
	}
	model := s.logic.models[taskID]
	if s.cfg.RemoveHiddenData && model != nil {
		data := &evalData{ctx: ctx, s: s, in: in, docs: c.Work.FormData}
		if err := layout.NewState(model, data).RemoveHiddenData(formdata.DeleteRow, true); err != nil {
			return readFailed(fmt.Errorf("removing hidden data of task %s: %w", taskID, err))
		}
	}
	// Shadow fields last, as CommonTaskFinalization.cs:126-163 (saveToDataType is refused at startup).
	for _, el := range in.Data {
		dt := s.files.DataType(el.DataType)
		if dt == nil || !dt.IsFormData() || !dt.BoundTo(taskID) || dt.AppLogic.ShadowFields == nil || dt.AppLogic.ShadowFields.Prefix == "" {
			continue
		}
		doc, err := c.Work.FormData(ctx, el.ID)
		if err != nil {
			return readFailed(err)
		}
		doc.RemovePrefixed(dt.AppLogic.ShadowFields.Prefix)
	}
	return commandResult{}
}

// cmdCommitProcessState is CommitProcessState: the transition's new process state and its events, keeping the
// processing status. The state must be active (a current task, not ended) or ended (no current task, ended and an
// end event).
func (s *Server) cmdCommitProcessState(_ context.Context, c *commandContext) commandResult {
	if c.Payload == nil {
		return failf("CommitProcessState has no payload")
	}
	var p process.CommitPayload
	if err := json.Unmarshal([]byte(*c.Payload), &p); err != nil || p.Type != process.PayloadCommit {
		return failf("CommitProcessState payload is invalid")
	}
	ns := p.Change.New
	active := ns.Ended == nil && ns.CurrentTask != nil
	ended := ns.Ended != nil && ns.CurrentTask == nil && strings.TrimSpace(ns.EndEvent) != ""
	if !active && !ended {
		return failf("A process state must be active, with a current task, or ended, with no current task and a nonblank end event.")
	}
	for _, e := range p.Change.Events {
		if e.User == nil || e.Created == nil {
			return failf("the events of the transition are not stamped")
		}
	}
	in := c.Work.in
	if in.Process == nil {
		return failf("CommitProcessState requires a process state")
	}
	ns.Status = in.Process.Status
	in.Process = &ns
	c.Work.SetProcess(instance.ProcessStateUpdate{State: &ns, Events: p.Change.Events})
	return commandResult{}
}

// cmdCleanupGeneratedFromTask is CleanupGeneratedFromTask: delete what an earlier visit of the entered task
// generated (a reference GeneratedFrom/Task to it, set by Storage from generatedFromTask).
func (s *Server) cmdCleanupGeneratedFromTask(_ context.Context, c *commandContext) commandResult {
	taskID := currentTaskID(c.Work.in)
	if taskID == "" {
		return failf("cleanup requires a current task")
	}
	var ids []string
	for _, el := range c.Work.in.Data {
		if generatedFromTask(el) == taskID {
			ids = append(ids, el.ID)
		}
	}
	for _, id := range ids {
		c.Work.Remove(id)
	}
	return commandResult{}
}

// cmdTaskInitialization is CommonTaskInitialization (design/process.md 6.4): auto-create the form data of the
// entered task, then run the calculations on the created documents. Prefill is not supported.
func (s *Server) cmdTaskInitialization(ctx context.Context, c *commandContext) commandResult {
	if c.Payload != nil {
		var p process.InitPayload
		if err := json.Unmarshal([]byte(*c.Payload), &p); err != nil || p.Type != process.PayloadInit {
			return failf("CommonTaskInitialization payload is invalid")
		}
		if len(p.Prefill) > 0 {
			return failf("prefill at task start is not supported")
		}
	}
	in := c.Work.in
	taskID := currentTaskID(in)
	if taskID == "" {
		return failf("task initialization requires a current task")
	}
	planned := s.autoCreatePlan(in, taskID)
	if len(planned) == 0 {
		return commandResult{}
	}
	if err := s.calculateCreated(ctx, c.Work, taskID, planned); err != nil {
		return readFailed(err)
	}
	for _, p := range planned {
		c.Work.AddFormData(p.el.DataType, p.doc)
	}
	return commandResult{}
}

// calculateCreated runs the calculations of the created documents, which are not on the instance yet: they are
// evaluated as elements with temporary ids.
func (s *Server) calculateCreated(ctx context.Context, u *unitOfWork, taskID string, created []autoCreated) error {
	in := cloneJSON(u.in)
	pending := map[string]*formdata.Document{}
	for i, c := range created {
		if s.logic.calcs[c.el.DataType] == nil {
			continue
		}
		id := fmt.Sprintf("pending-%d", i)
		pending[id] = c.doc
		in.Data = append(in.Data, instance.DataElement{ID: id, DataType: c.el.DataType})
	}
	if len(pending) == 0 {
		return nil
	}
	docs := func(ctx context.Context, id string) (*formdata.Document, error) {
		if d, ok := pending[id]; ok {
			return d, nil
		}
		return u.FormData(ctx, id)
	}
	state := layout.NewState(s.logic.models[taskID], &evalData{ctx: ctx, s: s, in: in, docs: docs})
	for _, el := range in.Data {
		if pending[el.ID] == nil {
			continue
		}
		if err := s.logic.calcs[el.DataType].Run(state, el.ID, func(e calculate.Event) { s.logCalculation(ctx, in, el, e) }); err != nil {
			return fmt.Errorf("calculations of the created %s: %w", el.DataType, err)
		}
	}
	return nil
}

// cmdDeleteDataOnProcessEnd is DeleteDataOnProcessEnd: delete the elements of data types with
// appLogic.autoDeleteOnProcessEnd. The process must have ended.
func (s *Server) cmdDeleteDataOnProcessEnd(_ context.Context, c *commandContext) commandResult {
	in := c.Work.in
	if in.Process == nil || in.Process.Ended == nil {
		return failf("Deleting data on process end requires an ended process state.")
	}
	var ids []string
	for _, el := range in.Data {
		if dt := s.files.DataType(el.DataType); dt != nil && dt.AppLogic != nil && dt.AppLogic.AutoDeleteOnProcessEnd {
			ids = append(ids, el.ID)
		}
	}
	for _, id := range ids {
		c.Work.Remove(id)
	}
	return commandResult{}
}

// cmdConfirmCompleteOnProcessEnd is ConfirmCompleteOnProcessEnd (onProcessEnd.confirm): the service owner confirms
// the instance complete, unless it has already.
func (s *Server) cmdConfirmCompleteOnProcessEnd(_ context.Context, c *commandContext) commandResult {
	in := c.Work.in
	if in.Process == nil || in.Process.Ended == nil {
		return failf("Confirming completion on process end requires an ended process state.")
	}
	for _, cc := range in.CompleteConfirmations {
		if cc.StakeholderID == s.files.Org() {
			return commandResult{}
		}
	}
	c.Work.Confirm()
	return commandResult{}
}

// cmdReleaseProcessingStatus is ReleaseProcessingStatus: the process status back to idle, and at the end of a
// process of an app with autoDeleteOnProcessEnd the hard deletion of the instance in the same save.
func (s *Server) cmdReleaseProcessingStatus(_ context.Context, c *commandContext) commandResult {
	in := c.Work.in
	if in.Process == nil {
		return failf("Workflow process status release requires an initialized process state.")
	}
	ps := cloneJSON(in.Process)
	ps.Status = instance.ProcessStatusIdle
	if ps.Ended != nil && s.files.AutoDeleteOnProcessEnd() {
		c.Work.HardDelete()
	}
	in.Process = ps
	c.Work.SetProcess(instance.ProcessStateUpdate{State: ps})
	return commandResult{}
}
