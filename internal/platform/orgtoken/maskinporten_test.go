package orgtoken

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/maskinporten"
	"altinn.studio/app-lib-go/internal/platform/maskinporten/maskinportentest"
)

type mpSetup struct {
	fake  *maskinportentest.Fake
	clock *atomic.Int64
	src   *maskinportenSource
}

func (s *mpSetup) now() time.Time      { return time.Unix(s.clock.Load(), 0) }
func (s *mpSetup) add(d time.Duration) { s.clock.Add(int64(d / time.Second)) }

func newMP(t *testing.T, org, subscriptionKey string, httpOpts ...httpx.Option) *mpSetup {
	t.Helper()
	key := maskinportentest.NewClientKey(t, "k1")
	f := maskinportentest.New(t, "client-1", key)
	s := &mpSetup{fake: f, clock: &atomic.Int64{}}
	s.clock.Store(time.Now().Unix())
	f.Now = s.now
	f.SubscriptionKey = subscriptionKey
	f.ExpectTest = strings.EqualFold(org, "ttd")
	grant, err := maskinporten.New(maskinporten.Static{Authority: f.Authority, ClientID: "client-1", Key: key},
		maskinporten.WithClock(s.now), maskinporten.WithBackoff(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	src, err := NewMaskinporten(MaskinportenConfig{
		Grant: grant, AuthenticationEndpoint: f.AuthenticationEndpoint, SubscriptionKey: subscriptionKey, Org: org,
		HTTP: append([]httpx.Option{httpx.WithBackoff(time.Millisecond)}, httpOpts...),
	})
	if err != nil {
		t.Fatal(err)
	}
	s.src = src.(*maskinportenSource)
	s.src.now = s.now
	return s
}

func claimsOf(t *testing.T, tok string) map[string]any {
	t.Helper()
	parts := strings.Split(tok, ".")
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// Grant, then exchange with the Maskinporten token as bearer, the subscription key and ?test=true for ttd; the
// result is the Altinn token, cached.
func TestMaskinportenSourceEndToEnd(t *testing.T) {
	s := newMP(t, "ttd", "sub-key")
	tok, err := s.src.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	c := claimsOf(t, tok)
	if c["urn:altinn:org"] != "ttd" || c["scope"] != strings.Join(DefaultScopes, " ") {
		t.Errorf("Altinn token claims %v", c)
	}
	g, ex := s.fake.Grants(), s.fake.Exchanges()
	if len(g) != 1 || len(ex) != 1 || ex[0].Status != 200 {
		t.Fatalf("grants %d, exchanges %+v", len(g), ex)
	}
	if g[0].Claims["scope"] != "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write" {
		t.Errorf("scope %v", g[0].Claims["scope"])
	}
	if ex[0].Query.Encode() != "test=true" || ex[0].Header.Get("Ocp-Apim-Subscription-Key") != "sub-key" ||
		!strings.HasPrefix(ex[0].Header.Get("Authorization"), "Bearer ey") {
		t.Errorf("exchange request %v %v", ex[0].Query, ex[0].Header)
	}
	again, err := s.src.Token(context.Background())
	if err != nil || again != tok || len(s.fake.Grants()) != 1 || len(s.fake.Exchanges()) != 1 {
		t.Errorf("second call not cached: %v", err)
	}
}

// Another org: no ?test=true; no subscription key configured: no header.
// TestMaskinportenSourceLogsNewTokens: one info line per new Altinn token, with the client and the expiry and never
// the token; a cached token logs nothing. It is how a run on the full localtest stack shows which source the
// workflow callbacks used (scripts/smoke-m4-token.sh).
func TestMaskinportenSourceLogsNewTokens(t *testing.T) {
	s := newMP(t, "ttd", "")
	var buf bytes.Buffer
	s.src.log = slog.New(slog.NewTextHandler(&buf, nil))
	s.src.clientID = "client-1"
	tok, err := s.src.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.src.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Count(out, "service owner token from Maskinporten") != 1 || !strings.Contains(out, "client=client-1") ||
		!strings.Contains(out, "expires=") || strings.Contains(out, tok) || strings.Contains(out, "ey") {
		t.Errorf("log %q", out)
	}
}

func TestMaskinportenSourceOtherOrg(t *testing.T) {
	s := newMP(t, "skd", "")
	s.fake.Org = "skd"
	if _, err := s.src.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	ex := s.fake.Exchanges()[0]
	if len(ex.Query) != 0 || len(ex.Header.Values("Ocp-Apim-Subscription-Key")) != 0 {
		t.Errorf("exchange request %v %v", ex.Query, ex.Header)
	}
}

// The exchanged token lives 30 minutes; it is replaced 30 s before its exp, not earlier.
func TestMaskinportenSourceRefreshMargin(t *testing.T) {
	s := newMP(t, "ttd", "")
	start := s.now()
	first, err := s.src.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s.clock.Store(start.Add(30*time.Minute - MaskinportenRefreshBefore - time.Second).Unix())
	if tok, _ := s.src.Token(context.Background()); tok != first || len(s.fake.Exchanges()) != 1 {
		t.Error("refreshed too early")
	}
	s.clock.Store(start.Add(30*time.Minute - MaskinportenRefreshBefore).Unix())
	if tok, err := s.src.Token(context.Background()); err != nil || tok == first || len(s.fake.Grants()) != 2 || len(s.fake.Exchanges()) != 2 {
		t.Errorf("not refreshed at exp-30s: %v, grants %d", err, len(s.fake.Grants()))
	}
}

// N concurrent callers: one grant and one exchange.
func TestMaskinportenSourceSingleFlight(t *testing.T) {
	s := newMP(t, "ttd", "")
	var wg sync.WaitGroup
	toks := make([]string, 30)
	errs := make([]error, 30)
	for i := range toks {
		wg.Go(func() { toks[i], errs[i] = s.src.Token(context.Background()) })
	}
	wg.Wait()
	for i := range toks {
		if errs[i] != nil || toks[i] != toks[0] {
			t.Fatalf("caller %d: %v", i, errs[i])
		}
	}
	if len(s.fake.Grants()) != 1 || len(s.fake.Exchanges()) != 1 {
		t.Errorf("grants %d, exchanges %d", len(s.fake.Grants()), len(s.fake.Exchanges()))
	}
}

func TestMaskinportenSourceErrors(t *testing.T) {
	t.Run("invalid_grant, not cached", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.ClientID = "other"
		_, err := s.src.Token(context.Background())
		var ge *maskinporten.GrantError
		if !errors.As(err, &ge) || ge.Code != "invalid_grant" || len(s.fake.Exchanges()) != 0 {
			t.Fatalf("err = %v", err)
		}
		s.fake.ClientID = "client-1"
		if _, err := s.src.Token(context.Background()); err != nil {
			t.Errorf("after the failure: %v", err)
		}
	})
	t.Run("exchange 401 echoing the bearer, not cached", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.ExchangeFailures = []maskinportentest.Failure{{Status: 401, ContentType: "application/problem+json",
			Body: `{"title":"Unauthorized","detail":"bad token eyJSECRET"}`}}
		_, err := s.src.Token(context.Background())
		if !httpx.IsStatus(err, 401) || strings.Contains(err.Error(), "SECRET") {
			t.Fatalf("err = %v", err)
		}
		if _, err := s.src.Token(context.Background()); err != nil {
			t.Errorf("after the failure: %v", err)
		}
		if n := len(s.fake.Grants()); n != 2 {
			t.Errorf("%d grants", n)
		}
	})
	t.Run("exchange 503 retried", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.ExchangeFailures = []maskinportentest.Failure{{Status: 503}, {Status: 503}}
		if _, err := s.src.Token(context.Background()); err != nil {
			t.Fatal(err)
		}
		if n := len(s.fake.Exchanges()); n != 3 {
			t.Errorf("%d exchanges", n)
		}
	})
	t.Run("exchange 500 not retried", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.ExchangeFailures = []maskinportentest.Failure{{Status: 500, Body: "SECRET"}}
		_, err := s.src.Token(context.Background())
		if !httpx.IsStatus(err, 500) || strings.Contains(err.Error(), "SECRET") || len(s.fake.Exchanges()) != 1 {
			t.Fatalf("err = %v, exchanges %d", err, len(s.fake.Exchanges()))
		}
	})
	t.Run("exchange answers a non-JWT", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.ExchangeFailures = []maskinportentest.Failure{{Status: 200, Body: "SECRET-opaque"}}
		_, err := s.src.Token(context.Background())
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("exchanged token already expired", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.AltinnLifetime = 20 * time.Second // inside the 30 s margin
		_, err := s.src.Token(context.Background())
		if !errors.Is(err, ErrTokenExpired) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("maskinporten token within the margin", func(t *testing.T) {
		s := newMP(t, "ttd", "")
		s.fake.TokenLifetime = 25 * time.Second
		_, err := s.src.Token(context.Background())
		if !errors.Is(err, ErrTokenExpired) || len(s.fake.Exchanges()) != 0 {
			t.Fatalf("err = %v, exchanges %d", err, len(s.fake.Exchanges()))
		}
	})
	t.Run("exchange refuses an expired Maskinporten token", func(t *testing.T) {
		// Authentication's clock runs 5 minutes ahead: it sees an expired bearer and answers 401.
		s := newMP(t, "ttd", "")
		s.fake.ExchangeClockSkew = 5 * time.Minute
		_, err := s.src.Token(context.Background())
		if !httpx.IsStatus(err, 401) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestNewMaskinportenValidates(t *testing.T) {
	grant, _ := maskinporten.New(maskinporten.Static{})
	for _, c := range []MaskinportenConfig{
		{Org: "ttd", AuthenticationEndpoint: "http://x/"},
		{Grant: grant, AuthenticationEndpoint: "http://x/"},
		{Grant: grant, Org: "ttd"},
		{Grant: grant, Org: "ttd", AuthenticationEndpoint: "http://x/", Scopes: []string{" "}},
		{Grant: grant, Org: "ttd", AuthenticationEndpoint: "relative"},
	} {
		if _, err := NewMaskinporten(c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}

// The shared cache refuses a token that expires within the margin, for the localtest source too.
func TestLocaltestTokenWithinMarginIsAnError(t *testing.T) {
	now := time.Unix(2_000_000_000, 0)
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(jwt(now.Add(RefreshBefore).Unix())))
	})
	src := newSource(t, s.URL, &now)
	if _, err := src.Token(context.Background()); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("err = %v", err)
	}
	if src.token != "" {
		t.Error("cached")
	}
}
