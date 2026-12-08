package app_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"altinn.studio/app-lib-go/app"
)

func quiet() app.Option { return app.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))) }

func TestNewRequiresFiles(t *testing.T) {
	if _, err := app.New(quiet()); err == nil {
		t.Fatal("expected an error without WithFiles")
	}
}

func TestNewFailsOnBrokenApp(t *testing.T) {
	_, err := app.New(quiet(), app.WithFiles(fstest.MapFS{}, "."))
	if err == nil {
		t.Fatal("expected an error for an empty app directory")
	}
}

func TestNewFailsOnBadConfig(t *testing.T) {
	t.Setenv("AppSettings__DisableCsrfCheck", "perhaps")
	if _, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App")); err == nil {
		t.Fatal("expected a configuration error")
	}
}

func TestHandler(t *testing.T) {
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"),
		app.WithFrontend(fstest.MapFS{"dist/altinn-app-frontend.js": {Data: []byte("//js")}}, "dist"))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{
		"/health": 200,
		"/ttd/testapp/api/v1/applicationmetadata":                 200,
		"/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js": 200,
		"/ttd/testapp": 302, // anonymous
	} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: status = %d, want %d", path, w.Code, want)
		}
	}
}

func TestFrontendFromEnvDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/altinn-app-frontend.js", []byte("//js"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_FRONTEND_DIST", dir)
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js", nil))
	if w.Code != 200 {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestRunServesAndShutsDownOnCancel(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	t.Setenv("Kestrel__EndPoints__Http__Url", "http://"+addr)

	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()

	var resp *http.Response
	for range 50 {
		resp, err = http.Get("http://" + addr + "/health")
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server did not come up: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("health status = %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	if _, err := http.Get("http://" + addr + "/health"); err == nil {
		t.Fatal("server still accepting after shutdown")
	}
}

func TestRunFailsWhenPortTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	t.Setenv("Kestrel__EndPoints__Http__Url", "http://"+ln.Addr().String())
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Run(context.Background()); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want a listen error", err)
	}
}
