package api

import "altinn.studio/app-lib-go/instance"

// taskPermissions is what the frontend is told the user may do in the current task: the flags process.currentTask.read
// and .write, and the user actions with their authorization.
type taskPermissions struct {
	Read, Write bool
	Actions     []wireUserAction
}

// taskPermissions is the ONE place that decides the authorization flags of the current task. Every handler that
// emits read, write, actions or userActions calls it.
//
// M1 ASSUMPTION (design/authorization.md, "State of the code"): the runtime never calls the PDP, and Storage cannot yet
// authorize a set of actions on the instance read. So the flags are assumed from the successful Storage read that
// every instance endpoint starts with: read and write are true, and the actions are read, write and the actions the
// task declares in process.bpmn, all authorized. That is wrong for a user who may read but not write.
//
// To be replaced by the actions returned from Storage's instance read (planned shape: an option on GetInstance such as
// storage.AuthorizeActions("read", "write", "confirm") that returns the permitted actions with the instance). Then the
// signature gains the error of that call. Until then nothing here can fail: an unreadable app model only means the
// task declares no extra actions.
func (s *Server) taskPermissions(in *instance.Instance) taskPermissions {
	p := taskPermissions{Read: true, Write: true,
		Actions: []wireUserAction{{ID: "read", Authorized: true, Type: "ProcessAction"}, {ID: "write", Authorized: true, Type: "ProcessAction"}}}
	m, err := s.model()
	if err != nil || m.process == nil {
		return p
	}
	if t := m.process.task(currentTaskID(in)); t != nil {
		for _, a := range t.Actions {
			if a.ID == "" || a.ID == "read" || a.ID == "write" {
				continue
			}
			p.Actions = append(p.Actions, wireUserAction{ID: a.ID, Authorized: true, Type: a.Type})
		}
	}
	return p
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
