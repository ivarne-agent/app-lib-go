package authorization

import (
	"context"
	"strconv"
	"sync"

	"altinn.studio/app-lib-go/internal/auth"
)

// Fake is an in-memory Authorizer for handler tests: permit-all unless an action is on the deny list or the
// principal's level is below a configured requirement. It records every call.
type Fake struct {
	mu sync.Mutex
	// Denied lists actions that are denied for everyone.
	Denied map[string]bool
	// RequiredLevel makes Authorize deny with RequiredAuthenticationLevel (the step-up 403) for the named actions
	// when the principal's AuthLevel is lower.
	RequiredLevel map[string]int
	// Err, when set, is returned by every call together with a denied result, like a PDP outage.
	Err error

	Requests []Request // every Authorize call, in order
	Multi    []MultiCall
}

// MultiCall records one AuthorizeActions call.
type MultiCall struct {
	Instance InstanceRef
	Actions  []string
}

var _ Authorizer = (*Fake)(nil)

// NewFake returns a permit-all Fake that denies the given actions.
func NewFake(denied ...string) *Fake {
	f := &Fake{Denied: map[string]bool{}, RequiredLevel: map[string]int{}}
	for _, a := range denied {
		f.Denied[a] = true
	}
	return f
}

// Authorize implements Authorizer.
func (f *Fake) Authorize(_ context.Context, p *auth.Principal, req Request) (Decision, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Requests = append(f.Requests, req)
	if f.Err != nil {
		return Decision{}, f.Err
	}
	if f.Denied[req.Action] {
		return Decision{}, nil
	}
	if need, ok := f.RequiredLevel[req.Action]; ok && (p == nil || p.AuthLevel < need) {
		return Decision{RequiredAuthenticationLevel: strconv.Itoa(need)}, nil
	}
	return Decision{Authorized: true}, nil
}

// AuthorizeActions implements Authorizer.
func (f *Fake) AuthorizeActions(_ context.Context, _ *auth.Principal, inst InstanceRef, actions []string) (map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Multi = append(f.Multi, MultiCall{Instance: inst, Actions: append([]string(nil), actions...)})
	out := make(map[string]bool, len(actions))
	for _, a := range actions {
		out[a] = f.Err == nil && !f.Denied[a]
	}
	return out, f.Err
}
