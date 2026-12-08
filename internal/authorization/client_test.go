package authorization

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth"
)

// testToken is an unsigned JWT with the given payload; only the payload is read.
func testToken(payload string) string {
	enc := func(s string) string {
		return strings.TrimRight(strings.NewReplacer("+", "-", "/", "_").Replace(b64(s)), "=")
	}
	return enc(`{"alg":"none"}`) + "." + enc(payload) + ".sig"
}

const userPayload = `{"iss":"i","urn:altinn:userid":"30001","urn:altinn:partyid":530001,"urn:altinn:authlevel":2}`

func userPrincipal() *auth.Principal {
	return &auth.Principal{Kind: auth.KindUser, UserID: 30001, PartyID: 530001, AuthLevel: 2, Token: testToken(userPayload)}
}

func TestClientDecidePostsRequest(t *testing.T) {
	var gotReq *http.Request
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		_, _ = io.WriteString(w, `{"response":[{"decision":"Permit"}]}`)
	}))
	defer srv.Close()

	c, err := NewClient(Config{BaseURL: srv.URL + "/authorization/api/v1/", SubscriptionKey: "key-1"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithForwardedFor(context.Background(), "10.0.0.7")
	root, _ := BuildRequest(nil, Request{Org: "ttd", App: "a", Action: "read", PartyID: 1})
	results, err := c.Decide(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Decision != "Permit" {
		t.Errorf("results = %+v", results)
	}

	if gotReq.Method != http.MethodPost || gotReq.URL.Path != "/authorization/api/v1/decision" || gotReq.URL.RawQuery != "" {
		t.Errorf("request = %s %s", gotReq.Method, gotReq.URL)
	}
	for k, want := range map[string]string{
		"Content-Type":              "application/json; charset=utf-8",
		"Accept":                    "application/json",
		"Ocp-Apim-Subscription-Key": "key-1",
		"X-Forwarded-For":           "10.0.0.7",
	} {
		if got := gotReq.Header.Get(k); got != want {
			t.Errorf("header %s = %q, want %q", k, got, want)
		}
	}
	for _, k := range []string{"Authorization", "PlatformAccessToken"} {
		if v := gotReq.Header.Get(k); v != "" {
			t.Errorf("header %s = %q, the PDP call carries none", k, v)
		}
	}
	want, _ := Marshal(root)
	if string(gotBody) != string(want) {
		t.Errorf("body = %s", gotBody)
	}
	if !json.Valid(gotBody) {
		t.Error("body is not JSON")
	}
}

func TestClientOmitsOptionalHeaders(t *testing.T) {
	var h http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h = r.Header
		_, _ = io.WriteString(w, `{"response":[]}`)
	}))
	defer srv.Close()
	c, _ := NewClient(Config{BaseURL: srv.URL})
	if _, err := c.Decide(context.Background(), RequestRoot{}); err != nil {
		t.Fatal(err)
	}
	if h.Get("Ocp-Apim-Subscription-Key") != "" || h.Get("X-Forwarded-For") != "" {
		t.Errorf("headers = %v", h)
	}
}

func TestClientFailures(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"status 500", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) }},
		{"status 401", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 401) }},
		{"not json", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "<html>") }},
		{"no response property", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{}`) }},
		{"null response", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"response":null}`) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			c, _ := NewClient(Config{BaseURL: srv.URL})
			_, err := c.Decide(context.Background(), RequestRoot{})
			if !errors.Is(err, ErrPDPUnavailable) {
				t.Errorf("err = %v, want ErrPDPUnavailable", err)
			}
		})
	}
}

func TestClientConnectionRefusedAndCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	c, _ := NewClient(Config{BaseURL: url})
	if _, err := c.Decide(context.Background(), RequestRoot{}); !errors.Is(err, ErrPDPUnavailable) {
		t.Errorf("refused: err = %v", err)
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(500 * time.Millisecond):
		}
	}))
	defer slow.Close()
	c, _ = NewClient(Config{BaseURL: slow.URL})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := c.Decide(ctx, RequestRoot{})
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrPDPUnavailable) {
		t.Errorf("deadline: err = %v, want the context error unwrapped from ErrPDPUnavailable", err)
	}
}

func TestNewClientRequiresBaseURL(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Error("want error")
	}
}

type stubDecider struct {
	got     []RequestRoot
	results []Result
	err     error
}

func (s *stubDecider) Decide(_ context.Context, r RequestRoot) ([]Result, error) {
	s.got = append(s.got, r)
	return s.results, s.err
}

func TestServiceAuthorize(t *testing.T) {
	obl := []Obligation{{AttributeAssignment: []AttributeAssignment{{Category: obligationMinLevel, Value: "3"}}}}
	tests := []struct {
		name    string
		results []Result
		err     error
		want    Decision
		wantErr error
	}{
		{"permit", []Result{{Decision: "Permit"}}, nil, Decision{Authorized: true}, nil},
		{"deny", []Result{{Decision: "Deny"}}, nil, Decision{}, nil},
		{"not applicable", []Result{{Decision: "NotApplicable"}}, nil, Decision{}, nil},
		{"indeterminate", []Result{{Decision: "Indeterminate"}}, nil, Decision{}, nil},
		{"level too low", []Result{{Decision: "Permit", Obligations: obl}}, nil, Decision{RequiredAuthenticationLevel: "3"}, nil},
		{"two results", []Result{{Decision: "Permit"}, {Decision: "Permit"}}, nil, Decision{}, nil},
		{"pdp down", nil, ErrPDPUnavailable, Decision{}, ErrPDPUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &stubDecider{results: tc.results, err: tc.err}
			got, err := NewService(d).Authorize(context.Background(), userPrincipal(),
				Request{Org: "ttd", App: "a", Action: "instantiate", PartyID: 530001})
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("decision = %+v, want %+v", got, tc.want)
			}
			if len(d.got) != 1 {
				t.Fatalf("PDP called %d times", len(d.got))
			}
		})
	}
}

func TestServiceAuthorizeBuildsSubjectFromToken(t *testing.T) {
	d := &stubDecider{results: []Result{{Decision: "Permit"}}}
	_, err := NewService(d).Authorize(context.Background(), userPrincipal(), Request{Org: "ttd", App: "a", Action: "read", PartyID: 1})
	if err != nil {
		t.Fatal(err)
	}
	subj := d.got[0].Request.AccessSubject[0].Attribute
	if len(subj) != 2 || subj[0].AttributeID != attrAuthLevelURN || subj[1].AttributeID != attrUserID || *subj[1].Value != "30001" {
		t.Errorf("subject = %+v", subj)
	}
}

const attrAuthLevelURN = "urn:altinn:authlevel"

func TestServiceRejectsMissingPrincipalAndAction(t *testing.T) {
	d := &stubDecider{}
	s := NewService(d)
	if _, err := s.Authorize(context.Background(), nil, Request{Action: "read"}); err == nil {
		t.Error("nil principal: want error")
	}
	if _, err := s.Authorize(context.Background(), &auth.Principal{}, Request{Action: "read"}); err == nil {
		t.Error("principal without token: want error")
	}
	if _, err := s.Authorize(context.Background(), userPrincipal(), Request{Action: " "}); err == nil {
		t.Error("blank action: want error")
	}
	if _, err := s.Authorize(context.Background(), &auth.Principal{Token: "garbage"}, Request{Action: "read"}); err == nil {
		t.Error("bad token: want error")
	}
	if len(d.got) != 0 {
		t.Error("PDP must not be called")
	}
}

func TestServiceAuthorizeActions(t *testing.T) {
	echo := func(action string) Category {
		return Category{Attribute: []Attribute{{AttributeID: attrActionID, Value: str(action)}}}
	}
	d := &stubDecider{results: []Result{
		{Decision: "Permit", Category: []Category{echo("read")}},
		{Decision: "Deny", Category: []Category{echo("write")}},
	}}
	inst := InstanceRef{ID: "530001/abc", AppID: "ttd/a", OwnerPartyID: "530001", Task: "Task_1"}
	got, err := NewService(d).AuthorizeActions(context.Background(), userPrincipal(), inst, []string{"read", "write", "sign"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"read": true, "write": false, "sign": false}
	if len(got) != 3 || got["read"] != want["read"] || got["write"] || got["sign"] {
		t.Errorf("got %v, want %v", got, want)
	}
	if n := len(d.got[0].Request.Action); n != 3 {
		t.Errorf("action categories = %d", n)
	}

	d.err = ErrPDPUnavailable
	got, err = NewService(d).AuthorizeActions(context.Background(), userPrincipal(), inst, []string{"read"})
	if !errors.Is(err, ErrPDPUnavailable) || len(got) != 1 || got["read"] {
		t.Errorf("pdp down: got %v, %v", got, err)
	}

	if _, err := NewService(d).AuthorizeActions(context.Background(), userPrincipal(), InstanceRef{AppID: "bad"}, []string{"read"}); err == nil {
		t.Error("bad app id: want error")
	}
}

func TestDecisionForbiddenBody(t *testing.T) {
	body, ok := Decision{RequiredAuthenticationLevel: "3"}.ForbiddenBody()
	if !ok || string(body) != `{"RequiredAuthenticationLevel":"3"}` {
		t.Errorf("body = %s, %v", body, ok)
	}
	if body, ok := (Decision{}).ForbiddenBody(); ok || body != nil {
		t.Errorf("plain denial must have no body, got %s", body)
	}
	if (Decision{}).FailedObligations() != nil {
		t.Error("FailedObligations must be nil without a level obligation")
	}
}

func TestFake(t *testing.T) {
	f := NewFake("sign")
	f.RequiredLevel["instantiate"] = 3
	ctx := context.Background()

	d, _ := f.Authorize(ctx, userPrincipal(), Request{Action: "read"})
	if !d.Authorized {
		t.Error("read must be permitted")
	}
	d, _ = f.Authorize(ctx, userPrincipal(), Request{Action: "sign"})
	if d.Authorized || d.RequiredAuthenticationLevel != "" {
		t.Errorf("sign: %+v", d)
	}
	d, _ = f.Authorize(ctx, userPrincipal(), Request{Action: "instantiate"}) // level 2 < 3
	if d.Authorized || d.RequiredAuthenticationLevel != "3" {
		t.Errorf("instantiate: %+v", d)
	}
	p := userPrincipal()
	p.AuthLevel = 3
	if d, _ = f.Authorize(ctx, p, Request{Action: "instantiate"}); !d.Authorized {
		t.Error("level 3 must pass")
	}
	m, _ := f.AuthorizeActions(ctx, p, InstanceRef{ID: "x"}, []string{"read", "sign"})
	if !m["read"] || m["sign"] {
		t.Errorf("multi: %v", m)
	}
	if len(f.Requests) != 4 || len(f.Multi) != 1 {
		t.Errorf("recorded %d, %d", len(f.Requests), len(f.Multi))
	}
	f.Err = ErrPDPUnavailable
	if _, err := f.Authorize(ctx, p, Request{Action: "read"}); !errors.Is(err, ErrPDPUnavailable) {
		t.Error("Err must be returned")
	}
}
