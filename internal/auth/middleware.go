package auth

import (
	"log/slog"
	"net/http"
	"strings"
)

// altinnTokenCookie is the legacy cookie JwtCookieDefaults.AltinnTokenCookie; it comes before the runtime cookie.
const altinnTokenCookie = ".ALTINNTOKEN"

// TokenFromRequest finds the JWT in the order the .NET handler does: bearer header, .ALTINNTOKEN, then the
// runtime cookie. fromCookie tells whether CSRF protection applies.
func TokenFromRequest(r *http.Request, runtimeCookieName string) (token string, fromCookie bool) {
	if h := r.Header.Get("Authorization"); len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:]), false
	}
	for _, name := range []string{altinnTokenCookie, runtimeCookieName} {
		if c, err := r.Cookie(name); err == nil && c.Value != "" {
			return c.Value, true
		}
	}
	return "", false
}

// Middleware authenticates the request when it carries a token. A missing or invalid token leaves the request
// anonymous; each handler decides what that means (401 for the API, a redirect for the index page).
func Middleware(v *Validator, runtimeCookieName string, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, fromCookie := TokenFromRequest(r, runtimeCookieName)
			if token != "" {
				p, err := v.Validate(r.Context(), token)
				if err != nil {
					log.DebugContext(r.Context(), "token rejected", "error", err)
				} else {
					p.FromCookie = fromCookie
					r = r.WithContext(NewContext(r.Context(), p))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
