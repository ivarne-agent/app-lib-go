package auth_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/auth/authtest"
)

func TestMiddleware(t *testing.T) {
	p := authtest.New(t, "k1")
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock))
	good := p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(time.Hour)))
	expired := p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(-time.Hour)))

	tests := []struct {
		name       string
		set        func(r *http.Request)
		wantAuth   bool
		wantCookie bool
	}{
		{"no token", func(r *http.Request) {}, false, false},
		{"runtime cookie", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: good}) }, true, true},
		{"legacy cookie", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: ".ALTINNTOKEN", Value: good}) }, true, true},
		{"bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+good) }, true, false},
		{"bearer wins over cookie", func(r *http.Request) {
			r.Header.Set("Authorization", "bearer "+good)
			r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: expired})
		}, true, false},
		{"expired cookie is anonymous", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: expired}) }, false, false},
		{"custom cookie name", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "Custom", Value: good}) }, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *auth.Principal
			h := auth.Middleware(v, "AltinnStudioRuntime", slog.New(slog.NewTextHandler(io.Discard, nil)))(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got, _ = auth.FromContext(r.Context()) }))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			tt.set(r)
			h.ServeHTTP(httptest.NewRecorder(), r)
			if (got != nil) != tt.wantAuth {
				t.Fatalf("authenticated = %v, want %v", got != nil, tt.wantAuth)
			}
			if got != nil && got.FromCookie != tt.wantCookie {
				t.Fatalf("FromCookie = %v, want %v", got.FromCookie, tt.wantCookie)
			}
		})
	}
}
