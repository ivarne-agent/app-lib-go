package api

import "net/http"

// stub is a route of the app contract that this runtime does not implement yet. It answers 501, so the gap shows up
// in the browser's network tab instead of as a 404 that looks like a typo.
type stub struct {
	pattern string // ServeMux pattern relative to /{org}/{app}
	feature string
	// milestone is the README milestone that delivers the route, or "later" when none does yet.
	milestone string
}

var stubs = []stub{
	{"POST /instances/create", "simplified instantiation", "later"},
	{"GET /instances/{partyId}/{instanceGuid}/validate", "validation", "M2"},
	{"PUT /instances/{partyId}/{instanceGuid}/process/next", "process next", "M3"},
	{"POST /instances/{partyId}/{instanceGuid}/process/resume", "process resume", "M3"},
}

// notConfigured is the 501 for a route whose platform client the app was started without.
func (s *Server) notConfigured(w http.ResponseWriter, what string) {
	writeProblem(w, http.StatusNotImplemented, what+" is not configured in this runtime.", map[string]any{"feature": what})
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
