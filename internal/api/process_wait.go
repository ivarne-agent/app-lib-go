package api

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
)

// Polling of GET collections/{guid} while a chain runs (design/process.md 2.4: 25 ms doubling to 250 ms).
const (
	pollFirst = 25 * time.Millisecond
	pollMax   = 250 * time.Millisecond
)

// Kinds of a workflow failure (WorkflowFailureKind, camel case on the wire).
const (
	failureStepFailed       = "stepFailed"
	failureDependencyFailed = "dependencyFailed"
	failureEngineFault      = "engineFault"
	failureTimeout          = "timeout"
)

// workflowFailure is WorkflowFailure as ProcessController sends it to the client: without the error text, which
// goes to the log (SanitizeWorkflowFailureForClient).
type workflowFailure struct {
	Kind                  string `json:"kind"`
	WorkflowID            string `json:"workflowId,omitempty"`
	WorkflowOperationID   string `json:"workflowOperationId,omitempty"`
	StepOperationID       string `json:"stepOperationId,omitempty"`
	CommandType           string `json:"commandType,omitempty"`
	RetryCount            *int   `json:"retryCount,omitempty"`
	RetryAction           string `json:"retryAction,omitempty"`
	RetryTargetWorkflowID string `json:"retryTargetWorkflowId,omitempty"`

	lastError  string
	occurredAt *time.Time
}

// chainOutcome is how the wait for a chain ended.
type chainOutcome struct {
	Parked    bool             // every active workflow waits on the outside world: 202
	Failure   *workflowFailure // nil on success
	Committed bool             // the transition's process state was committed before the failure
}

// waitAndRefetch waits for the chain anchored at the workflow, then reads the instance again with the user's
// token. On an error it has answered.
func (s *Server) waitAndRefetch(w http.ResponseWriter, r *http.Request, in *instance.Instance, anchor, title string) (chainOutcome, *instance.Instance, bool) {
	ctx := r.Context()
	out, err := s.waitForChain(ctx, in, anchor)
	if err != nil {
		s.processFailed(w, r, err, title)
		return chainOutcome{}, nil, false
	}
	fresh, err := s.storage.GetInstance(ctx, in.ID)
	if err != nil {
		s.processFailed(w, r, err, title)
		return chainOutcome{}, nil, false
	}
	return out, fresh, true
}

// waitForChain is WaitForWorkflowCollectionAndRefetchInstance without the refetch: it polls the instance's
// collection and decides each snapshot by the table of design/process.md 2.4, until the chain anchored at the
// workflow settles, parks, fails or the wait times out.
func (s *Server) waitForChain(ctx context.Context, in *instance.Instance, anchor string) (chainOutcome, error) {
	org, app, key := s.files.Org(), s.files.App(), strings.ToLower(in.GUID())
	wctx, cancel := context.WithTimeout(ctx, s.waitTimeout)
	defer cancel()
	delay := pollFirst
	for {
		c, err := s.engine.Collection(wctx, org, app, key)
		switch {
		case err == nil && c != nil:
			out, done, err := s.decideChain(ctx, c, key, anchor)
			if err != nil {
				return chainOutcome{}, err
			}
			if done {
				return out, nil
			}
		case err != nil && ctx.Err() != nil:
			return chainOutcome{}, ctx.Err()
		case err != nil && wctx.Err() == nil:
			s.log.InfoContext(ctx, "reading the workflow collection failed, polling again", "instance", in.ID, "error", err)
		}
		select {
		case <-wctx.Done():
			if ctx.Err() != nil {
				return chainOutcome{}, ctx.Err()
			}
			chain, err := s.currentChain(ctx, key, anchor)
			if err != nil {
				return chainOutcome{}, err
			}
			return chainOutcome{Failure: &workflowFailure{Kind: failureTimeout}, Committed: committed(chain)}, nil
		case <-time.After(delay):
		}
		delay = min(delay*2, pollMax)
	}
}

// decideChain decides one snapshot (WorkflowEngineService.TryCompleteWait); done false means keep waiting.
func (s *Server) decideChain(ctx context.Context, c *workflowengine.Collection, key, anchor string) (chainOutcome, bool, error) {
	if len(c.Heads) == 0 {
		return chainOutcome{}, false, nil
	}
	var active []workflowengine.Head
	for _, h := range c.Heads {
		if workflowengine.Active(h.Status) {
			active = append(active, h)
		}
	}
	if len(active) == 0 {
		if !slices.ContainsFunc(c.Heads, func(h workflowengine.Head) bool { return h.Status != workflowengine.StatusCompleted }) {
			return chainOutcome{}, true, nil
		}
		chain, err := s.currentChain(ctx, key, anchor)
		if err != nil {
			return chainOutcome{}, false, err
		}
		if slices.ContainsFunc(chain, func(w workflowengine.WorkflowStatus) bool { return workflowengine.Active(w.OverallStatus) }) {
			return chainOutcome{}, false, nil
		}
		return chainOutcome{Failure: buildWorkflowFailure(chain), Committed: committed(chain)}, true, nil
	}
	if slices.ContainsFunc(active, func(h workflowengine.Head) bool { return !parked(h.Status) }) {
		return chainOutcome{}, false, nil
	}
	chain, err := s.currentChain(ctx, key, anchor)
	if err != nil {
		return chainOutcome{}, false, err
	}
	var running []workflowengine.WorkflowStatus
	for _, w := range chain {
		if workflowengine.Active(w.OverallStatus) {
			running = append(running, w)
		}
	}
	if len(running) > 0 && !slices.ContainsFunc(running, func(w workflowengine.WorkflowStatus) bool { return !parked(w.OverallStatus) }) &&
		committed(chain) {
		return chainOutcome{Parked: true}, true, nil
	}
	return chainOutcome{}, false, nil
}

func parked(status string) bool {
	return status == workflowengine.StatusWaiting || status == workflowengine.StatusHeld
}

// currentChain lists the collection's primary workflows from the anchor on (ScopeToCurrentChain): the anchor and
// every workflow created after it. Without the anchor in the list, every primary workflow.
func (s *Server) currentChain(ctx context.Context, key, anchor string) ([]workflowengine.WorkflowStatus, error) {
	all, err := s.engine.ListWorkflows(ctx, s.files.Org(), s.files.App(), workflowengine.ListQuery{CollectionKey: key})
	if err != nil {
		return nil, err
	}
	var primary []workflowengine.WorkflowStatus
	var from *workflowengine.WorkflowStatus
	for i := range all {
		if strings.EqualFold(all[i].Role, "Auxiliary") {
			continue
		}
		primary = append(primary, all[i])
		if anchor != "" && strings.EqualFold(all[i].DatabaseID, anchor) {
			from = &all[i]
		}
	}
	if from == nil || from.CreatedAt == nil {
		return primary, nil
	}
	var out []workflowengine.WorkflowStatus
	for _, w := range primary {
		if strings.EqualFold(w.DatabaseID, from.DatabaseID) || (w.CreatedAt != nil && w.CreatedAt.After(*from.CreatedAt)) {
			out = append(out, w)
		}
	}
	return out, nil
}

// committed is HasCommittedProcessState: a completed CommitProcessState step, or a workflow that only runs a
// service task step (its transition committed in an older workflow).
func committed(chain []workflowengine.WorkflowStatus) bool {
	for _, w := range chain {
		commit, serviceTask := false, false
		for _, st := range w.Steps {
			if st.OperationID == process.KeyCommitProcessState {
				commit = true
				if st.Status == workflowengine.StatusCompleted {
					return true
				}
			}
			if strings.HasPrefix(st.OperationID, process.KeyExecuteServiceTask+":") {
				serviceTask = true
			}
		}
		if serviceTask && !commit {
			return true
		}
	}
	return false
}

// buildWorkflowFailure is WorkflowEngineService.BuildWorkflowFailure: what went wrong in a settled chain, nil when
// nothing did.
func buildWorkflowFailure(chain []workflowengine.WorkflowStatus) *workflowFailure {
	if len(chain) == 0 {
		return nil
	}
	newest := slices.MaxFunc(chain, func(a, b workflowengine.WorkflowStatus) int { return cmpTime(a.CreatedAt, b.CreatedAt) })
	if newest.OverallStatus == workflowengine.StatusAbandoned {
		at := newest.UpdatedAt
		if at == nil {
			at = newest.CreatedAt
		}
		return &workflowFailure{Kind: failureEngineFault, WorkflowID: newest.DatabaseID, WorkflowOperationID: newest.OperationID,
			lastError: "The workflow was abandoned before the process action completed. Try the action again.", occurredAt: at}
	}
	failedStep := func(w workflowengine.WorkflowStatus) *workflowengine.StepStatus {
		for i := range w.Steps {
			if w.Steps[i].Status == workflowengine.StatusFailed {
				return &w.Steps[i]
			}
		}
		return nil
	}
	describe := func(f *workflowFailure, st *workflowengine.StepStatus) *workflowFailure {
		if st == nil {
			return f
		}
		f.StepOperationID, f.CommandType = st.OperationID, st.Command.Type
		rc := st.RetryCount
		f.RetryCount = &rc
		if n := len(st.ErrorHistory); n > 0 {
			f.lastError, f.occurredAt = st.ErrorHistory[n-1].Message, st.ErrorHistory[n-1].Timestamp
		}
		return f
	}
	for _, w := range chain {
		if st := failedStep(w); w.OverallStatus == workflowengine.StatusFailed && st != nil {
			return describe(&workflowFailure{Kind: failureStepFailed, WorkflowID: w.DatabaseID, WorkflowOperationID: w.OperationID,
				RetryAction: "resumeWorkflow", RetryTargetWorkflowID: w.DatabaseID}, st)
		}
	}
	for _, w := range chain {
		if w.OverallStatus == workflowengine.StatusFailed || w.OverallStatus == workflowengine.StatusCanceled {
			return describe(&workflowFailure{Kind: failureEngineFault, WorkflowID: w.DatabaseID, WorkflowOperationID: w.OperationID}, failedStep(w))
		}
	}
	for _, w := range chain {
		if w.OverallStatus == workflowengine.StatusDependencyFailed {
			return &workflowFailure{Kind: failureDependencyFailed, WorkflowID: w.DatabaseID, WorkflowOperationID: w.OperationID}
		}
	}
	return nil
}

func cmpTime(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Compare(a.UnixNano(), b.UnixNano())
}

// failureDetail is CreateClientWorkflowFailureDetail: a fixed text per kind.
func failureDetail(kind string) string {
	switch kind {
	case failureTimeout:
		return "Timeout while waiting for workflows to complete."
	case failureDependencyFailed:
		return "A workflow failed because a workflow it depends on failed."
	case failureEngineFault:
		return "The workflow engine failed while performing the process action."
	}
	return "A workflow step failed while performing the process action."
}

// writeWorkflowFailure answers a chain that failed or timed out (ProcessController.GetResultForError): 504 for a
// timeout, else 500, with the sanitized failure and, when the transition was committed, the process state.
func (s *Server) writeWorkflowFailure(w http.ResponseWriter, r *http.Request, title string, out chainOutcome, fresh *instance.Instance) {
	f := out.Failure
	s.log.ErrorContext(r.Context(), "process action failed with a workflow failure", "instance", fresh.ID, "kind", f.Kind,
		"workflow", f.WorkflowID, "step", f.StepOperationID, "error", f.lastError)
	status := http.StatusInternalServerError
	if f.Kind == failureTimeout {
		status = http.StatusGatewayTimeout
	}
	ext := []member{{"workflowFailure", f}}
	if out.Committed {
		ext = append(ext, member{"processStateChanged", true}, member{"processState", plainProcess(fresh.Process)})
	}
	writeProcessProblem(w, status, title, failureDetail(f.Kind), ext...)
}
