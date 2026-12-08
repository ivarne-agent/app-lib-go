package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// serveFS serves one file from fsys for the URL remainder rel. Directories and anything outside the tree are 404,
// so no listing is ever produced.
func serveFS(w http.ResponseWriter, r *http.Request, fsys fs.FS, rel string) {
	if fsys == nil {
		writeEmptyStatus(w, http.StatusNotFound)
		return
	}
	rel = path.Clean("/" + rel)[1:] // collapses "..", fs.FS would refuse them anyway
	if rel == "" {
		writeEmptyStatus(w, http.StatusNotFound)
		return
	}
	st, err := fs.Stat(fsys, rel)
	if err != nil || st.IsDir() {
		writeEmptyStatus(w, http.StatusNotFound)
		return
	}
	http.ServeFileFS(w, r, fsys, rel)
}

// handleWwwroot serves the app's own static files, which .NET's UseStaticFiles("/{org}/{app}") serves before routing.
func (s *Server) handleWwwroot(w http.ResponseWriter, r *http.Request) {
	serveFS(w, r, s.files.Wwwroot(), r.PathValue("path"))
}

// handleFrontend serves the frontend bundle at /{org}/{app}/altinn-app-frontend/.
func (s *Server) handleFrontend(w http.ResponseWriter, r *http.Request) {
	if s.frontend == nil {
		writeProblem(w, http.StatusNotFound,
			"This runtime has no frontend bundle. Set AppSettings__AppFrontendAssetBaseUrl to where the bundle is served, or give the app a bundle with app.WithFrontend or APP_FRONTEND_DIST.", nil)
		return
	}
	serveFS(w, r, s.frontend, r.PathValue("path"))
}

// handlePage serves {pageName:int} as the index page and anything else under /{org}/{app}/ as a wwwroot file.
func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("pageName")
	if name != "" && strings.Trim(name, "0123456789") == "" {
		s.handleIndex(w, r)
		return
	}
	serveFS(w, r, s.files.Wwwroot(), name)
}
