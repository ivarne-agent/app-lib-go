// Package app is the public API of the Altinn app runtime for Go.
//
// An app repository is a small main package that embeds its unchanged Altinn "App" directory and calls Run:
//
//	//go:embed all:App
//	var appFiles embed.FS
//
//	func main() {
//		a, err := app.New(app.WithFiles(appFiles, "App"))
//		if err != nil {
//			log.Fatal(err)
//		}
//		if err := a.Run(context.Background()); err != nil {
//			log.Fatal(err)
//		}
//	}
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/authorization"
	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/accesstoken"
	"altinn.studio/app-lib-go/internal/platform/orgtoken"
	"altinn.studio/app-lib-go/internal/platform/pdf"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
	"altinn.studio/app-lib-go/internal/workflow"
)

// shutdownTimeout is the .NET app's graceful shutdown timeout (ConfigureGracefulShutdown).
const shutdownTimeout = 20 * time.Second

// App is a configured app runtime.
//
// Register hooks ([App.OnDataWrite], [App.Validate], [App.OnInstantiate], [App.Task]) and options providers
// ([App.OptionsProvider]) between New and Run. Run checks
// the registrations against the app files and fails with every mistake listed. The registry is sealed when Run
// starts (or, for a handler used without Run, at the first request that runs a hook); a hook registered after that is
// ignored and a warning is logged.
type App struct {
	handler http.Handler
	addr    string
	log     *slog.Logger
	files   *appfiles.Files
	hooks   hooks
}

type options struct {
	files        fs.FS
	filesRoot    string
	frontend     fs.FS
	frontendRoot string
	log          *slog.Logger
	platform     func(*platformClients) // tests: replaces the platform clients
	middleware   []func(http.Handler) http.Handler
	stepOverride func(instanceGUID, commandKey string) StepOverride
}

// Option configures New.
type Option func(*options)

// WithFiles sets the app directory: the folder that holds config/, ui/, models/, options/ and wwwroot/. root is the
// path of that folder inside fsys, "App" for an embedded or os.DirFS(".") tree.
func WithFiles(fsys fs.FS, root string) Option {
	return func(o *options) { o.files, o.filesRoot = fsys, root }
}

// WithFrontend sets where the frontend bundle (altinn-app-frontend.js and .css) is served from, instead of
// loading it from AppSettings__AppFrontendAssetBaseUrl.
func WithFrontend(fsys fs.FS, root string) Option {
	return func(o *options) { o.frontend, o.frontendRoot = fsys, root }
}

// WithLogger replaces the default structured logger.
func WithLogger(l *slog.Logger) Option { return func(o *options) { o.log = l } }

// New reads the configuration from the environment and the app files from the given file system. It fails on
// invalid configuration or a broken app directory, so a bad deploy never starts.
func New(opts ...Option) (*App, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if o.files == nil {
		return nil, errors.New("app.New: no app files, use app.WithFiles")
	}

	cfg, err := config.FromProcessEnv()
	if err != nil {
		return nil, fmt.Errorf("reading configuration: %w", err)
	}
	if o.stepOverride != nil && !cfg.IsDevelopment() {
		return nil, fmt.Errorf("app.WithTestStepOverride is for tests only: ASPNETCORE_ENVIRONMENT is %q, not Development", cfg.Environment)
	}
	log := o.log
	if log == nil {
		log = defaultLogger(cfg)
	}

	files, err := appfiles.Load(o.files, o.filesRoot)
	if err != nil {
		return nil, fmt.Errorf("loading app files: %w", err)
	}

	var frontend fs.FS
	switch {
	case o.frontend != nil:
		if frontend, err = fs.Sub(o.frontend, rootOrDot(o.frontendRoot)); err != nil {
			return nil, fmt.Errorf("frontend files: %w", err)
		}
	case cfg.FrontendDist != "":
		frontend = os.DirFS(cfg.FrontendDist)
	}

	var model *process.Model
	if files.Process() != nil {
		if model, err = api.NewProcessModel(files); err != nil {
			return nil, fmt.Errorf("config/process/process.bpmn: %w", err)
		}
	}

	pc, err := newPlatformClients(cfg, files, log)
	if err != nil {
		return nil, err
	}

	// The registry exists before the handlers so they can hold it; the app registers hooks into it after New returns.
	a := &App{addr: cfg.ListenAddr, log: log, files: files}
	a.hooks.log = log

	if o.platform != nil {
		o.platform(&pc)
	}
	var stepOverride func(string, string) (json.RawMessage, time.Duration)
	if f := o.stepOverride; f != nil {
		stepOverride = func(guid, key string) (json.RawMessage, time.Duration) {
			so := f(guid, key)
			return so.RetryStrategy, so.MaxExecutionTime
		}
	}
	h, err := api.New(api.Deps{
		Config:     cfg,
		Files:      files,
		Validator:  auth.NewValidator(cfg.OpenIDWellKnownEndpoint),
		Log:        log,
		Frontend:   frontend,
		Storage:    pc.storage,
		Register:   pc.register,
		Profile:    pc.profile,
		Parties:    pc.parties,
		Orgs:       api.NewCDNOrgs(files.Org(), cfg.OrgListURL),
		Hooks:      a.registry(),
		Options:    a.registry(),
		Engine:     pc.engine,
		Codes:      pc.codes,
		OrgToken:   pc.orgToken,
		PDF:        pc.pdf,
		Authorizer: pc.authorizer,
		Process:    model,

		WaitTimeout:  cfg.ProcessWaitTimeout,
		StepOverride: stepOverride,
	})
	if err != nil {
		return nil, err
	}
	for i := len(o.middleware) - 1; i >= 0; i-- {
		h = o.middleware[i](h)
	}
	log.Info("app loaded", "app", files.Org()+"/"+files.App(), "environment", cfg.Environment)
	a.handler = h
	return a, nil
}

// CheckRegistrations verifies the hook registrations against the app files: every data type has to exist and have
// appLogic, every task id has to be in process.bpmn, and no registration may have a nil function. It returns every
// mistake at once, each with the file and line of the registration. [App.Run] calls it first; a test that uses
// [App.Handler] without Run calls it itself after registering.
func (a *App) CheckRegistrations() error {
	if a.files == nil {
		return errNotCreated
	}
	return a.registry().check(a.files)
}

// Handler returns the HTTP handler for the whole app, for tests and for embedding in another server.
func (a *App) Handler() http.Handler {
	if a.handler == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, errNotCreated.Error(), http.StatusInternalServerError)
		})
	}
	return a.handler
}

var errNotCreated = errors.New("app: the App was not created with app.New")

// Run checks the hook registrations ([App.CheckRegistrations]) and returns their error before it listens, so a bad
// registration stops the deploy. It then seals the registry and serves HTTP until ctx is cancelled or the process gets
// SIGTERM or SIGINT, then drains in-flight requests.
func (a *App) Run(ctx context.Context) error {
	if err := a.CheckRegistrations(); err != nil {
		return fmt.Errorf("hook registrations: %w", err)
	}
	a.hooks.seal()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	defer stop()

	ln, err := net.Listen("tcp", a.addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", a.addr, err)
	}
	srv := &http.Server{
		Handler:           a.handler,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	a.log.Info("listening", "addr", ln.Addr().String())

	select {
	case err := <-errc:
		return fmt.Errorf("serving: %w", err)
	case <-ctx.Done():
	}

	a.log.Info("shutting down")
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving: %w", err)
	}
	return nil
}

// platformClients are the clients of the Altinn platform that the handlers use. The process clients are nil when
// their configuration is missing; the process routes then answer 501.
type platformClients struct {
	storage    storage.API
	register   register.Client
	profile    profile.Client
	parties    accessmanagement.Client
	engine     workflowengine.API
	codes      workflow.Codes
	orgToken   orgtoken.Source
	pdf        api.PDFGenerator
	authorizer authorization.Authorizer
}

// newPlatformClients builds the clients from the configuration. Storage takes the token of the request from the
// authenticated principal in the context. Register and Profile send the PlatformAccessToken when a signing
// certificate is available; without one (localtest, or runtime version 9 where the platform proxy adds the header)
// they send none. The profile is cached for CacheSettings__ProfileCacheLifetimeSeconds, as in .NET.
func newPlatformClients(cfg config.Config, files interface {
	Org() string
	App() string
}, log *slog.Logger) (platformClients, error) {
	pat := platformAccessToken(cfg, files, log)

	st, err := storage.New(storage.Options{
		BaseURL:          cfg.Platform.Storage,
		SubscriptionKey:  cfg.Platform.SubscriptionKey,
		TokenFromContext: auth.TokenFromContext,
	})
	if err != nil {
		return platformClients{}, fmt.Errorf("storage client: %w", err)
	}
	reg, err := register.New(register.Config{BaseURL: cfg.Platform.Register, SubscriptionKey: cfg.Platform.SubscriptionKey, PlatformAccessToken: pat})
	if err != nil {
		return platformClients{}, fmt.Errorf("register client: %w", err)
	}
	prof, err := profile.New(profile.Config{BaseURL: cfg.Platform.Profile, SubscriptionKey: cfg.Platform.SubscriptionKey, PlatformAccessToken: pat})
	if err != nil {
		return platformClients{}, fmt.Errorf("profile client: %w", err)
	}
	// Authorized parties are read without a PlatformAccessToken, as .NET does.
	am, err := accessmanagement.New(accessmanagement.Config{BaseURL: cfg.Platform.AccessManagement, SubscriptionKey: cfg.Platform.SubscriptionKey})
	if err != nil {
		return platformClients{}, fmt.Errorf("access management client: %w", err)
	}
	pc := platformClients{storage: st, register: reg, profile: profile.NewCached(prof, cfg.Cache.ProfileCacheLifetime), parties: am}
	if err := processClients(&pc, cfg, files.Org(), log); err != nil {
		return platformClients{}, err
	}
	return pc, nil
}

// processClients adds the clients of the process (design/process.md 3): the workflow engine, the callback codes,
// the service owner token, the PDF generator and the PDP. The app codes file is required as soon as its variables
// are set, as in .NET; a file that cannot be used stops the start.
func processClients(pc *platformClients, cfg config.Config, org string, log *slog.Logger) error {
	if cfg.Platform.WorkflowEngine != "" {
		e, err := workflowengine.New(workflowengine.Options{BaseURL: cfg.Platform.WorkflowEngine})
		if err != nil {
			return fmt.Errorf("workflow engine client: %w", err)
		}
		pc.engine = e
	}
	switch {
	case cfg.AppSecretsDir != "" || cfg.AppCodesFile != "":
		codes, err := workflow.LoadCodes(cfg.AppSecretsDir, cfg.AppCodesFile)
		if err != nil {
			return fmt.Errorf("workflow engine callback codes (RUNTIME_APP_SECRETS_DIR, RUNTIME_APP_SECRETS_APPCODES_FILENAME): %w", err)
		}
		pc.codes = codes
	case pc.engine != nil:
		log.Warn("the workflow engine is configured but RUNTIME_APP_SECRETS_DIR is not: process next is disabled")
	}
	// The service owner token: localtest's GetTestOrgToken on a localtest host, else Maskinporten when its file is
	// configured (orgtoken.FromConfig; the Maskinporten source has NEVER RUN AGAINST REAL MASKINPORTEN), else none.
	src, kind, detail, err := orgtoken.FromConfig(cfg, org, log)
	if err != nil {
		return fmt.Errorf("service owner token: %w", err)
	}
	pc.orgToken = src
	log.Info("service owner token source", "source", string(kind), "detail", detail)
	if src == nil && pc.engine != nil {
		log.Warn("no service owner token source: process next and resume are disabled (501)")
	}
	if cfg.Platform.PDF != "" {
		c, err := pdf.New(cfg.Platform.PDF, httpx.WithTimeout(5*time.Minute))
		if err != nil {
			return fmt.Errorf("pdf generator client: %w", err)
		}
		pc.pdf = c
	}
	if cfg.Platform.Authorization != "" {
		c, err := authorization.NewClient(authorization.Config{BaseURL: cfg.Platform.Authorization, SubscriptionKey: cfg.Platform.SubscriptionKey})
		if err != nil {
			return fmt.Errorf("authorization client: %w", err)
		}
		pc.authorizer = authorization.NewService(c)
	} else if pc.engine != nil {
		log.Warn("the workflow engine is configured but PlatformSettings__ApiAuthorizationEndpoint is not: process next and resume are disabled (501)")
	}
	return nil
}

// platformAccessToken returns the PlatformAccessToken source, or nil when no signing certificate can be used. A
// certificate that is configured but unusable (for example an encrypted PKCS #12) is logged, not fatal: under
// runtime version 9 the header is not needed.
func platformAccessToken(cfg config.Config, files interface {
	Org() string
	App() string
}, log *slog.Logger) func(context.Context) (string, error) {
	wd, _ := os.Getwd()
	path, configured := cfg.AccessToken.CertificatePath(wd)
	creds, err := accesstoken.LoadCredentials(path)
	if err != nil {
		if configured || !errors.Is(err, fs.ErrNotExist) {
			log.Warn("platform access token disabled: cannot use signing certificate", "path", path, "error", err)
		}
		return nil
	}
	gen, err := accesstoken.NewGenerator(accesstoken.Config{
		Credentials: creds, Org: files.Org(), App: files.App(),
		Lifetime: cfg.AccessToken.Lifetime, NotBeforeAdjustment: cfg.AccessToken.ValidFromAdjustment,
	})
	if err != nil {
		log.Warn("platform access token disabled", "error", err)
		return nil
	}
	return func(context.Context) (string, error) { return gen.Token() }
}

func rootOrDot(s string) string {
	if s == "" {
		return "."
	}
	return s
}

func defaultLogger(cfg config.Config) *slog.Logger {
	if cfg.IsDevelopment() {
		return slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, nil))
}
