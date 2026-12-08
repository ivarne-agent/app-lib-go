package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// TokenRefresher exchanges a token for a fresh one at platform Authentication.
type TokenRefresher interface {
	Refresh(ctx context.Context, token string) (string, error)
}

// httpRefresher calls GET {ApiAuthenticationEndpoint}refresh (AuthenticationClient.RefreshToken).
type httpRefresher struct {
	endpoint string
	client   *http.Client
}

func newHTTPRefresher(authenticationEndpoint string) *httpRefresher {
	return &httpRefresher{endpoint: authenticationEndpoint, client: &http.Client{Timeout: 10 * time.Second}}
}

func (h *httpRefresher) Refresh(ctx context.Context, token string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.endpoint+"refresh", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := h.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("refresh token: status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}
	// The platform answers a JSON string; .NET strips the quotes the same way.
	return strings.TrimSpace(strings.ReplaceAll(string(b), `"`, " ")), nil
}

// GET api/authentication/keepAlive: the frontend calls it every ten minutes, and any error sends the user to login.
func (s *Server) handleKeepAlive(w http.ResponseWriter, r *http.Request) {
	p, ok := authFrom(r)
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "", nil)
		return
	}
	token, err := s.refresher.Refresh(r.Context(), p.Token)
	if err != nil {
		s.log.WarnContext(r.Context(), "refreshing token failed", "error", err)
		writeProblem(w, http.StatusBadRequest, "", nil)
		return
	}
	if token == "" {
		writeProblem(w, http.StatusBadRequest, "", nil)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.cfg.RuntimeCookieName, Value: token, Domain: s.cfg.HostName, Path: "/",
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusOK)
}

// PUT api/authentication/invalidatecookie
func (s *Server) handleInvalidateCookie(w http.ResponseWriter, r *http.Request) {
	if _, ok := authFrom(r); !ok {
		writeProblem(w, http.StatusUnauthorized, "", nil)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.cfg.RuntimeCookieName, Value: "", Domain: s.cfg.HostName, Path: "/", MaxAge: -1})
	w.WriteHeader(http.StatusOK)
}
