package profile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/platform/register"
)

func fixture(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/user-30001.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGetUserProfile(t *testing.T) {
	var gotReq *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		_, _ = io.WriteString(w, fixture(t))
	}))
	defer srv.Close()
	c, err := New(Config{BaseURL: srv.URL + "/profile/api/v1/", SubscriptionKey: "sub",
		PlatformAccessToken: func(context.Context) (string, error) { return "pat", nil }})
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.GetUserProfile(context.Background(), "jwt", 30001)
	if err != nil {
		t.Fatal(err)
	}
	if gotReq.Method != "GET" || gotReq.URL.Path != "/profile/api/v1/users/30001" || gotReq.URL.RawQuery != "" {
		t.Errorf("request = %s %s", gotReq.Method, gotReq.URL)
	}
	for k, want := range map[string]string{"Authorization": "Bearer jwt", "Accept": "application/json",
		"Ocp-Apim-Subscription-Key": "sub", "PlatformAccessToken": "pat"} {
		if got := gotReq.Header.Get(k); got != want {
			t.Errorf("header %s = %q, want %q", k, got, want)
		}
	}
	if p.UserID != 30001 || *p.UserName != "GunnarSkjema" || p.PartyID != 530001 || p.UserType != UserTypeSSNIdentified ||
		p.Party == nil || p.Party.PartyTypeName != register.PartyTypePerson || p.Language() != "nb" ||
		p.ProfileSettingPreference.DoNotPromptForParty || *p.ExternalIdentity != "" {
		t.Errorf("profile = %+v", p)
	}
}

func TestGetUserProfileFailures(t *testing.T) {
	c, _ := New(Config{BaseURL: "http://unused"})
	if _, err := c.GetUserProfile(context.Background(), "t", 0); err == nil {
		t.Error("user id 0: want error")
	}
	for _, tc := range []struct {
		status   int
		notFound bool
	}{{404, true}, {401, false}, {500, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", tc.status) }))
		c, _ := New(Config{BaseURL: srv.URL})
		_, err := c.GetUserProfile(context.Background(), "t", 1)
		var se *StatusError
		if tc.notFound != errors.Is(err, ErrNotFound) || (!tc.notFound && (!errors.As(err, &se) || se.Status != tc.status)) {
			t.Errorf("%d: err = %v", tc.status, err)
		}
		srv.Close()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "[") }))
	defer srv.Close()
	c, _ = New(Config{BaseURL: srv.URL})
	if _, err := c.GetUserProfile(context.Background(), "t", 1); err == nil {
		t.Error("bad JSON: want error")
	}
	if _, err := New(Config{}); err == nil {
		t.Error("missing BaseURL: want error")
	}
}

func TestUserTypeJSON(t *testing.T) {
	var v struct{ T UserType }
	for in, want := range map[string]UserType{`{"T":2}`: UserTypeSelfIdentified, `{"T":"SSNIdentified"}`: UserTypeSSNIdentified,
		`{"T":"selfidentified"}`: UserTypeSelfIdentified, `{"T":"3"}`: UserTypeEnterpriseIdentified} {
		if err := json.Unmarshal([]byte(in), &v); err != nil || v.T != want {
			t.Errorf("%s: %v %v", in, v.T, err)
		}
	}
	if err := json.Unmarshal([]byte(`{"T":"x"}`), &v); err == nil {
		t.Error("unknown: want error")
	}
}

func TestLanguageAndMask(t *testing.T) {
	var nilProfile *UserProfile
	if nilProfile.Language() != "" || (&UserProfile{}).Language() != "" {
		t.Error("missing language must be empty")
	}
	ssn := "01019050188"
	p := UserProfile{Party: &register.Party{SSN: &ssn}}
	m := MaskUserProfile(p)
	if *m.Party.SSN != "010190*****" || *p.Party.SSN != ssn {
		t.Errorf("mask: %v / orig %v", *m.Party.SSN, *p.Party.SSN)
	}
	if got := MaskUserProfile(UserProfile{}); got.Party != nil {
		t.Error("no party stays no party")
	}
}

func TestCached(t *testing.T) {
	f := NewFake(&UserProfile{UserID: 1})
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	c := NewCached(f, 10*time.Second)
	c.now = func() time.Time { return now }
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := c.GetUserProfile(ctx, "tok"+string(rune('a'+i)), 1); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.Calls) != 1 {
		t.Errorf("calls = %d, want 1 (cache hit regardless of token)", len(f.Calls))
	}
	now = now.Add(11 * time.Second)
	if _, err := c.GetUserProfile(ctx, "t", 1); err != nil || len(f.Calls) != 2 {
		t.Errorf("after expiry: calls = %d, err = %v", len(f.Calls), err)
	}
	for i := 0; i < 2; i++ { // failures are not cached
		if _, err := c.GetUserProfile(ctx, "t", 2); !errors.Is(err, ErrNotFound) {
			t.Errorf("err = %v", err)
		}
	}
	if len(f.Calls) != 4 {
		t.Errorf("calls = %d, want 4", len(f.Calls))
	}
	if NewCached(f, 0).ttl != DefaultCacheTTL {
		t.Error("default TTL")
	}
}

func TestFake(t *testing.T) {
	f := NewFake(&UserProfile{UserID: 7})
	if _, err := f.GetUserProfile(context.Background(), "", 7); err != nil {
		t.Fatal(err)
	}
	f.Err = errors.New("down")
	if _, err := f.GetUserProfile(context.Background(), "", 7); err == nil {
		t.Error("Err must be returned")
	}
}
