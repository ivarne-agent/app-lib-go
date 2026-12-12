package api

import (
	"context"
	"slices"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/authorization"
)

// taskPermissions is what the frontend is told the user may do in the current task: the flags process.currentTask.read
// and .write, and the user actions with their authorization.
type taskPermissions struct {
	Read, Write bool
	Actions     []wireUserAction
}

// taskPermissions is the ONE place that decides the authorization flags of the current task. Every handler that
// emits read, write, actions or userActions calls it. The actions are read, write and the actions the task declares
// in process.bpmn (ProcessStateEnricher.Enrich).
//
// With an Authorizer they are asked of the PDP in one multi decision request (AuthorizationClient.AuthorizeActions,
// design/process.md D4). Without one, the flags are assumed from the successful Storage read that every instance
// endpoint starts with: all actions authorized, which is wrong for a user who may read but not write.
func (s *Server) taskPermissions(ctx context.Context, p *auth.Principal, in *instance.Instance) (taskPermissions, error) {
	actions := []wireUserAction{{ID: "read", Type: "ProcessAction"}, {ID: "write", Type: "ProcessAction"}}
	if t := s.taskOf(currentTaskID(in)); t != nil {
		for _, a := range t.Actions {
			if a.ID == "" || slices.ContainsFunc(actions, func(x wireUserAction) bool { return x.ID == a.ID }) {
				continue
			}
			actions = append(actions, wireUserAction{ID: a.ID, Type: a.Type})
		}
	}
	decided := map[string]bool{}
	if s.authz != nil && p != nil {
		ids := make([]string, len(actions))
		for i, a := range actions {
			ids[i] = a.ID
		}
		var endEvent string
		if in.Process != nil {
			endEvent = in.Process.EndEvent
		}
		var err error
		decided, err = s.authz.AuthorizeActions(ctx, p, authorization.InstanceRef{ID: in.ID, AppID: in.AppID,
			OwnerPartyID: in.InstanceOwner.PartyID, Task: currentTaskID(in), EndEvent: endEvent}, ids)
		if err != nil {
			return taskPermissions{}, err
		}
	}
	out := taskPermissions{}
	for _, a := range actions {
		a.Authorized = s.authz == nil || p == nil || decided[a.ID]
		out.Actions = append(out.Actions, a)
		switch a.ID {
		case "read":
			out.Read = a.Authorized
		case "write":
			out.Write = a.Authorized
		}
	}
	return out, nil
}

// actionsMap is process.currentTask.actions: the process actions by id.
func (p taskPermissions) actionsMap() map[string]bool {
	m := map[string]bool{}
	for _, a := range p.Actions {
		if a.Type == "ProcessAction" {
			m[a.ID] = a.Authorized
		}
	}
	return m
}
