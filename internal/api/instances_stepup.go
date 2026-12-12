package api

import (
	"net/http"

	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/authorization"
)

// instantiateStepUp asks the PDP for "instantiate" on the party before Storage is called, only to learn whether the
// caller's authentication level is too low (design/m4.md O13, design/authorization.md "Exceptions"). Storage's 403
// on POST instances has no level (ST/Authorization/AuthorizationProblems.cs Forbidden), so without this the frontend
// cannot start the step-up login (FE/utils/maybeAuthenticationRedirect.ts). It returns .NET's body
// {"RequiredAuthenticationLevel":"3"} (InstancesController.Forbidden) and true when the level obligation failed.
//
// Every other answer is left to Storage, which stays the authority: a plain deny and a PDP error both return false
// and the request goes on to POST instances, whose own PDP call decides. That differs from .NET, which answers the
// plain deny itself with an empty 403 and a PDP error with 403; the client sees a 403 in both cases either way.
func (s *Server) instantiateStepUp(r *http.Request, p *auth.Principal, partyID int) ([]byte, bool) {
	if s.authz == nil {
		return nil, false
	}
	d, err := s.authz.Authorize(r.Context(), p, authorization.Request{
		Org: s.files.Org(), App: s.files.App(), Action: "instantiate", PartyID: partyID,
	})
	if err != nil {
		if r.Context().Err() == nil {
			s.log.WarnContext(r.Context(), "PDP check of instantiate failed; leaving the decision to Storage", "party", partyID, "error", err)
		}
		return nil, false
	}
	return d.ForbiddenBody()
}
