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
	"altinn.studio/app-lib-go/internal/config"
)

// frontendDistEnv names a directory with the frontend bundle, for runs that do not embed it or load it from a CDN.
// It is specific to this runtime; .NET has no counterpart because the bundle ships inside the Altinn.App.Api package.
const frontendDistEnv = "APP_FRONTEND_DIST"

// shutdownTimeout is the .NET app's graceful shutdown timeout (ConfigureGracefulShutdown).
const shutdownTimeout = 20 * time.Second

// App is a configured app runtime.
type App struct {
	handler http.Handler
	addr    string
	log     *slog.Logger
}

type options struct {
	files        fs.FS
	filesRoot    string
	frontend     fs.FS
	frontendRoot string
	log          *slog.Logger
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
	case os.Getenv(frontendDistEnv) != "":
		frontend = os.DirFS(os.Getenv(frontendDistEnv))
	}

	h, err := api.New(api.Deps{
		Config:    cfg,
		Files:     files,
		Validator: auth.NewValidator(cfg.OpenIDWellKnownEndpoint),
		Log:       log,
		Frontend:  frontend,
	})
	if err != nil {
		return nil, err
	}
	log.Info("app loaded", "app", files.Org()+"/"+files.App(), "environment", cfg.Environment)
	return &App{handler: h, addr: cfg.ListenAddr, log: log}, nil
}

// Handler returns the HTTP handler for the whole app, for tests and for embedding in another server.
func (a *App) Handler() http.Handler { return a.handler }

// Run serves HTTP until ctx is cancelled or the process gets SIGTERM or SIGINT, then drains in-flight requests.
func (a *App) Run(ctx context.Context) error {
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
