// Package api is the HTTP surface of an app, mounted under /{org}/{app}/ like Altinn.App.Api's controllers.
package api

import (
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// Deps is everything the handlers need. Frontend and Refresher are optional.
type Deps struct {
	Config    config.Config
	Files     *appfiles.Files
	Validator *auth.Validator
	Log       *slog.Logger
	// Frontend is the frontend bundle (altinn-app-frontend.js and friends) at its root. Nil when the page loads the
	// bundle from AppFrontendAssetBaseUrl.
	Frontend fs.FS
	// Refresher exchanges tokens for keepAlive; defaults to platform Authentication.
	Refresher TokenRefresher

	// Platform clients. Every call acts with the token of the current request; the runtime never calls the PDP
	// (design/authorization.md). Nil clients make the routes that need them answer 501.
	Storage  storage.API
	Register register.Client
	Profile  profile.Client
	Parties  accessmanagement.Client
	// Hooks runs the app's registered data processors and validators. Nil means the app registered none.
	Hooks DataHooks
	// Orgs supplies orgName and orgLogoUrl of the global data. Nil leaves both out.
	Orgs OrgDirectory
}

// Server holds the dependencies; it has no state of its own besides the CSRF key.
type Server struct {
	cfg       config.Config
	files     *appfiles.Files
	log       *slog.Logger
	frontend  fs.FS
	refresher TokenRefresher
	csrf      *csrf
	index     *template.Template

	storage  storage.API
	register register.Client
	profile  profile.Client
	parties  accessmanagement.Client
	hooks    DataHooks
	orgs     OrgDirectory
	mux      *http.ServeMux

	validators *validators

	reported sync.Map // form data reports already logged, by data type and message
}

// New returns the handler for the whole app, including /health.
func New(d Deps) (http.Handler, error) {
	c, err := newCSRF()
	if err != nil {
		return nil, fmt.Errorf("creating csrf key: %w", err)
	}
	idx, err := template.New("index").Parse(indexTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing index template: %w", err)
	}
	s := &Server{cfg: d.Config, files: d.Files, log: d.Log, frontend: d.Frontend, refresher: d.Refresher, csrf: c, index: idx,
		storage: d.Storage, register: d.Register, profile: d.Profile, parties: d.Parties, hooks: d.Hooks, orgs: d.Orgs}
	if s.validators, err = newValidators(d.Files, d.Log); err != nil {
		return nil, fmt.Errorf("app files: %w", err)
	}
	if s.hooks == nil {
		s.hooks = noHooks{}
	}
	if s.refresher == nil {
		s.refresher = newHTTPRefresher(d.Config.Platform.Authentication)
	}

	mux := http.NewServeMux()
	s.mux = mux
	s.routes(mux)

	h := emptyUnmatched(mux)
	h = s.csrfCheck(h)
	h = auth.Middleware(d.Validator, d.Config.RuntimeCookieName, d.Log)(h)
	h = securityHeaders(h)
	h = s.accessLog(h)
	h = s.recoverPanic(h)
	return h, nil
}

// router is what the route tables register on; *http.ServeMux is one, and tests use another to list the patterns.
type router interface {
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

func (s *Server) routes(mux router) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeText(w, http.StatusOK, "Healthy") })

	const p = "/{org}/{app}"

	// The SPA entry points (HomeController.Index, seven route templates).
	for _, route := range []string{
		p, p + "/{$}", p + "/instance-selection", p + "/party-selection", p + "/party-selection/{errorCode}",
		p + "/instance/{partyId}/{instanceGuid}", p + "/instance/{partyId}/{instanceGuid}/{rest...}",
	} {
		mux.HandleFunc("GET "+route, s.handleIndex)
	}
	mux.HandleFunc("GET "+p+"/{pageName}", s.handlePage)

	// Static files.
	mux.HandleFunc("GET "+p+"/altinn-app-frontend/{path...}", s.handleFrontend)
	mux.HandleFunc("GET "+p+"/{path...}", s.handleWwwroot)

	// App files.
	mux.HandleFunc("GET "+p+"/api/v1/applicationmetadata", s.handleApplicationMetadata)
	mux.HandleFunc("GET "+p+"/api/v1/meta/authorizationpolicy", s.xmlFile(s.files.Policy))
	mux.HandleFunc("GET "+p+"/api/v1/meta/process", s.xmlFile(s.files.ProcessXML))
	mux.HandleFunc("GET "+p+"/api/v1/applicationlanguages", s.handleApplicationLanguages)
	mux.HandleFunc("GET "+p+"/api/v1/texts/{language}", s.handleTexts)
	mux.HandleFunc("GET "+p+"/api/v1/applicationsettings", s.handleApplicationSettings)
	mux.HandleFunc("GET "+p+"/api/v1/footer", s.handleFooter)
	mux.HandleFunc("GET "+p+"/api/jsonschema/{id}", s.handleJSONSchema)
	mux.HandleFunc("GET "+p+"/api/xsdschema/{id}", s.handleXSDSchema)
	mux.HandleFunc("GET "+p+"/api/validationconfig/{dataTypeId}", s.handleValidationConfig)
	mux.HandleFunc("GET "+p+"/api/layouts/{id}", s.handleLayouts)
	mux.HandleFunc("GET "+p+"/api/layoutsettings/{id}", s.handleLayoutSettings)
	mux.HandleFunc("GET "+p+"/api/layoutsets", s.handleLayoutSets)
	mux.HandleFunc("GET "+p+"/api/options/{optionsIdOrLibraryRef}", s.handleOptions)

	// Session. The .NET route template is api/[controller]/keepAlive and routing ignores case; ServeMux does not,
	// so the casing the frontend uses is registered.
	mux.HandleFunc("GET "+p+"/api/authentication/keepAlive", s.handleKeepAlive)
	mux.HandleFunc("PUT "+p+"/api/authentication/invalidatecookie", s.handleInvalidateCookie)

	// Instances, data and parties.
	s.instanceRoutes(mux, p)

	for _, st := range stubs {
		method, path, _ := cutSpace(st.pattern)
		mux.HandleFunc(method+" "+p+path, s.handleStub(st))
	}
}

func cutSpace(s string) (before, after string, ok bool) {
	for i := range s {
		if s[i] == ' ' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

func authFrom(r *http.Request) (*auth.Principal, bool) { return auth.FromContext(r.Context()) }

// securityHeaders is SecurityHeadersMiddleware: the same five headers on every response, plus the Request-Context
// header that the telemetry middleware adds. Handlers that set their own
// Cache-Control (application metadata) overwrite the default.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Frame-Options", "deny")
		h.Set("X-Content-Type-Options", "nosniff")
		h["X-XSS-Protection"] = []string{"0"} // not Set: the canonical form of the key is X-Xss-Protection
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store,no-cache")
		h.Set("Request-Context", "appId=") // Application Insights' header; the app id is empty without a key
		next.ServeHTTP(w, r)
	})
}

// csrfCheck rejects unsafe requests that authenticate by cookie and lack a valid X-XSRF-TOKEN
// (ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter).
func (s *Server) csrfCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The antiforgery check is an MVC filter, so it only runs for a request that found a route.
		_, pattern := s.mux.Handler(r)
		if pattern == "" || s.cfg.DisableCSRFCheck || safeMethod(r.Method) || csrfExemptPatterns[pattern] || !cookieAuthenticated(r, s.cfg.RuntimeCookieName) {
			next.ServeHTTP(w, r)
			return
		}
		p, _ := authFrom(r)
		if !s.csrf.valid(r, subjectOf(p)) {
			writeProblem(w, http.StatusBadRequest, "The antiforgery token could not be validated.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/health" {
			return
		}
		s.log.InfoContext(r.Context(), "request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.ErrorContext(r.Context(), "panic in handler", "panic", v, "stack", string(debug.Stack()))
				writeProblem(w, http.StatusInternalServerError, "An unexpected error occurred.", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// emptyUnmatched makes the answers for a route that does not exist and a route that does not allow the method what
// ASP.NET gives: 404 and 405 (with Allow) with an empty body, instead of ServeMux's text.
func emptyUnmatched(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // Handler does not set the path values; ServeHTTP does
			return
		}
		probe := &statusProbe{header: http.Header{}}
		h.ServeHTTP(probe, r)
		switch probe.status {
		case http.StatusNotFound, http.StatusMethodNotAllowed:
			if allow := probe.header.Get("Allow"); allow != "" {
				// ServeMux adds HEAD to GET; the .NET controllers answer 405 for HEAD.
				w.Header().Set("Allow", strings.ReplaceAll(allow, "GET, HEAD", "GET"))
			}
			w.WriteHeader(probe.status)
		default: // a redirect to the cleaned path
			mux.ServeHTTP(w, r)
		}
	})
}

// statusProbe records what a handler would answer, without answering.
type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header         { return p.header }
func (p *statusProbe) Write(b []byte) (int, error) { return len(b), nil }
func (p *statusProbe) WriteHeader(code int) {
	if p.status == 0 {
		p.status = code
	}
}
