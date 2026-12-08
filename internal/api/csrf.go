package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"

	"altinn.studio/app-lib-go/internal/auth"
)

// Cookie and header names the frontend knows (src/common/ts/http-client/src/xsrfToken.ts) and the .NET app sets
// (AddAntiforgery in ServiceCollectionExtensions.cs).
const (
	csrfCookieTokenName  = "AS-XSRF-TOKEN" // HttpOnly: the cookie half of the pair
	csrfRequestCookie    = "XSRF-TOKEN"    // readable by JavaScript: the request half, echoed in the header
	csrfHeaderName       = "X-XSRF-TOKEN"
	csrfCookieTokenBytes = 32
)

// csrf implements the antiforgery pair without ASP.NET: a random cookie token and a request token that is an HMAC of
// it, bound to the user. The key is generated per process, so a restart (or a second replica) invalidates issued
// tokens; the index page issues a fresh pair on every load. A key from the runtime secrets would survive restarts and
// be shared by replicas.
type csrf struct{ key []byte }

func newCSRF() (*csrf, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return &csrf{key: key}, nil
}

func (c *csrf) requestToken(cookieToken, subject string) string {
	m := hmac.New(sha256.New, c.key)
	m.Write([]byte(cookieToken))
	m.Write([]byte{0})
	m.Write([]byte(subject))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// issue sets both cookies like .NET: AS-XSRF-TOKEN with SameSite=Strict and HttpOnly, XSRF-TOKEN with neither
// (the framework's defaults; the index action only clears HttpOnly on the second), reusing the cookie token when the browser already has a well-formed one.
func (c *csrf) issue(w http.ResponseWriter, r *http.Request, subject string) error {
	cookieToken := ""
	if ck, err := r.Cookie(csrfCookieTokenName); err == nil && validCookieToken(ck.Value) {
		cookieToken = ck.Value
	} else {
		b := make([]byte, csrfCookieTokenBytes)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		cookieToken = base64.RawURLEncoding.EncodeToString(b)
		http.SetCookie(w, &http.Cookie{Name: csrfCookieTokenName, Value: cookieToken, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	http.SetCookie(w, &http.Cookie{Name: csrfRequestCookie, Value: c.requestToken(cookieToken, subject), Path: "/"})
	return nil
}

// valid checks the header against the cookie token.
func (c *csrf) valid(r *http.Request, subject string) bool {
	ck, err := r.Cookie(csrfCookieTokenName)
	if err != nil || !validCookieToken(ck.Value) {
		return false
	}
	got := r.Header.Get(csrfHeaderName)
	want := c.requestToken(ck.Value, subject)
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func validCookieToken(s string) bool {
	b, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(b) == csrfCookieTokenBytes
}

// csrfExemptPatterns are the mutating routes the .NET controllers leave without the antiforgery filter (research/01
// section 3.2, verified against AuthenticationController and PartiesController), as ServeMux patterns. Matching the
// pattern, not the request path, means no path text (a %2F-encoded segment, say) can make another route exempt.
var csrfExemptPatterns = map[string]bool{
	"PUT /{org}/{app}/api/authentication/invalidatecookie":   true,
	"PUT /{org}/{app}/api/v1/parties/{partyId}":              true,
	"POST /{org}/{app}/api/v1/parties/validateInstantiation": true,
}

// cookieAuthenticated reports whether the request carries either token cookie. .NET looks only at AltinnStudioRuntime
// (ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter), although its authentication handler also accepts
// .ALTINNTOKEN. That leaves a cross-site request with the legacy cookie unchecked, so this runtime deliberately
// checks both, and also a request that has a bearer header next to a cookie, as .NET does.
func cookieAuthenticated(r *http.Request, runtimeCookieName string) bool {
	for _, name := range []string{runtimeCookieName, auth.AltinnTokenCookie} {
		if c, err := r.Cookie(name); err == nil && c.Value != "" {
			return true
		}
	}
	return false
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions || m == http.MethodTrace
}
