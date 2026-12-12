package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/app"
)

func TestWithMiddlewareWrapsTheHandler(t *testing.T) {
	var order []string
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				if r.URL.Path == "/intercepted" {
					w.WriteHeader(http.StatusTeapot)
					return
				}
				next.ServeHTTP(w, r)
			})
		}
	}
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"),
		app.WithMiddleware(mw("outer")), app.WithMiddleware(nil), app.WithMiddleware(mw("inner")))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 || strings.Join(order, ",") != "outer,inner" {
		t.Errorf("health through the middleware: %d, order %v", w.Code, order)
	}
	w = httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/intercepted", nil))
	if w.Code != http.StatusTeapot {
		t.Errorf("the middleware did not answer: %d", w.Code)
	}
}

func TestWithTestStepOverrideOnlyInDevelopment(t *testing.T) {
	override := app.WithTestStepOverride(func(string, string) app.StepOverride { return app.StepOverride{} })
	for env, ok := range map[string]bool{"": false, "Production": false, "Staging": false, "Development": true, "development": true} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("ASPNETCORE_ENVIRONMENT", env)
			_, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"), override)
			if ok && err != nil {
				t.Errorf("refused in %q: %v", env, err)
			}
			if !ok && (err == nil || !strings.Contains(err.Error(), "WithTestStepOverride")) {
				t.Errorf("accepted in %q: %v", env, err)
			}
		})
	}
}

func TestNewRefusesBadWaitTimeout(t *testing.T) {
	t.Setenv("APP_PROCESS_WAIT_TIMEOUT", "100")
	if _, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App")); err == nil ||
		!strings.Contains(err.Error(), "APP_PROCESS_WAIT_TIMEOUT") {
		t.Errorf("a wait timeout without a unit was accepted: %v", err)
	}
}
