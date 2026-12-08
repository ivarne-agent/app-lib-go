package api

import "net/http"

// stub is a route the required contract has but M0 cannot answer: it needs Storage, the PDP, Register or Profile.
// It answers 501 so the gap shows up in the browser's network tab instead of as a 404 that looks like a typo.
type stub struct {
	pattern string // ServeMux pattern relative to /{org}/{app}
	feature string
	// milestone is the one that delivers the route.
	milestone string
}

var stubs = []stub{
	{"POST /instances/create", "simplified instantiation", "M1"},
	{"GET /instances/{partyId}/{instanceGuid}/validate", "validation", "M1"},
	{"PUT /instances/{partyId}/{instanceGuid}/process/next", "process next", "M1"},
	{"POST /instances/{partyId}/{instanceGuid}/process/resume", "process resume", "M1"},
}

func (s *Server) notImplemented(w http.ResponseWriter, feature, milestone string) {
	writeProblem(w, http.StatusNotImplemented, feature+" is not implemented in this runtime yet; it is planned for milestone "+milestone+".",
		map[string]any{"milestone": milestone, "feature": feature})
}

func (s *Server) handleStub(st stub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The .NET controllers behind these routes are [Authorize]d: anonymous callers get 401, not the stub's 501.
		if _, ok := authFrom(r); !ok {
			writeProblem(w, http.StatusUnauthorized, "", nil)
			return
		}
		s.notImplemented(w, st.feature, st.milestone)
	}
}
