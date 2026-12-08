package api

import "net/http"

// instanceRoutes registers the routes that need Storage and the party clients. A route registered here must be
// removed from stubs.
func (s *Server) instanceRoutes(mux *http.ServeMux, p string) {
	_ = mux
	_ = p
}
