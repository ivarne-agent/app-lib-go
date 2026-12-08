// Package profile is the client of the Altinn Profile: the user profile by user id, which the app puts in the
// frontend's global data (userProfile) and uses for the user's language, party selection preferences and the
// self-identified external identity.
//
// Sources: Altinn.App.Core Infrastructure/Clients/Profile/ProfileClient.cs and ProfileClientCachingDecorator.cs.
package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/platform/register"
)

// DefaultCacheTTL is CacheSettings.ProfileCacheLifetimeSeconds, 540 s.
const DefaultCacheTTL = 540 * time.Second

// ErrNotFound means Profile answered 404 for the user.
var ErrNotFound = errors.New("profile: user not found")

// StatusError is any other non-200 answer. .NET logs these and returns null, the same as for 404.
type StatusError struct {
	Status int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("profile: unexpected status %d: %s", e.Status, e.Body)
}

// UserType is Altinn.Profile.Models.Enums.UserType, sent as a number.
type UserType int

// User types.
const (
	UserTypeNone UserType = iota
	UserTypeSSNIdentified
	UserTypeSelfIdentified
	UserTypeEnterpriseIdentified
	UserTypeAgencyUser
	UserTypePSAN
	UserTypePSA
)

// UnmarshalJSON accepts the number or the enum name.
func (t *UserType) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if n, err := strconv.Atoi(s); err == nil {
			*t = UserType(n)
			return nil
		}
		for i, name := range []string{"none", "ssnidentified", "selfidentified", "enterpriseidentified", "agencyuser", "psan", "psa"} {
			if strings.EqualFold(s, name) {
				*t = UserType(i)
				return nil
			}
		}
		return fmt.Errorf("unknown user type %q", s)
	}
	var n int
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*t = UserType(n)
	return nil
}

// UserProfile is Altinn.Platform.Profile.Models.UserProfile as the frontend's IProfile reads it (plus the fields
// the app itself uses). The global data carries it unmasked, like .NET (BootstrapGlobalService).
type UserProfile struct {
	UserID                   int                       `json:"userId"`
	UserUUID                 *string                   `json:"userUuid"`
	UserName                 *string                   `json:"userName"`
	ExternalIdentity         *string                   `json:"externalIdentity"`
	IsReserved               bool                      `json:"isReserved"`
	PhoneNumber              *string                   `json:"phoneNumber"`
	Email                    *string                   `json:"email"`
	PartyID                  int                       `json:"partyId"`
	Party                    *register.Party           `json:"party"`
	UserType                 UserType                  `json:"userType"`
	ProfileSettingPreference *ProfileSettingPreference `json:"profileSettingPreference"`
}

// ProfileSettingPreference is Altinn.Platform.Profile.Models.ProfileSettingPreference. Language is the user's
// language code ("nb", "nn", "en") or null.
type ProfileSettingPreference struct {
	Language                  *string `json:"language"`
	PreSelectedPartyID        int     `json:"preSelectedPartyId"`
	DoNotPromptForParty       bool    `json:"doNotPromptForParty"`
	PreselectedPartyUUID      *string `json:"preselectedPartyUuid"`
	ShowClientUnits           bool    `json:"showClientUnits"`
	ShouldShowSubEntities     bool    `json:"shouldShowSubEntities"`
	ShouldShowDeletedEntities bool    `json:"shouldShowDeletedEntities"`
}

// Language returns the preferred language, or "" when the profile has none.
func (p *UserProfile) Language() string {
	if p == nil || p.ProfileSettingPreference == nil || p.ProfileSettingPreference.Language == nil {
		return ""
	}
	return *p.ProfileSettingPreference.Language
}

// MaskUserProfile is PartySsnMasking.MaskUserProfile: a copy whose party carries masked SSNs (used by the profile
// endpoint of the app, not by the global data).
func MaskUserProfile(p UserProfile) UserProfile {
	if p.Party != nil {
		m := register.MaskParty(*p.Party)
		p.Party = &m
	}
	return p
}

// Client is what handlers code against.
type Client interface {
	// GetUserProfile reads GET users/{userID} with the caller's token. ErrNotFound for 404.
	// A zero userID is an error without a request (.NET logs and returns null).
	GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error)
}

// Config configures the HTTP client.
type Config struct {
	// BaseURL is PlatformSettings:ApiProfileEndpoint, for example "http://local.altinn.cloud:8000/profile/api/v1/".
	BaseURL string
	// SubscriptionKey is PlatformSettings:SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// PlatformAccessToken returns the PlatformAccessToken header value; nil or empty omits the header.
	PlatformAccessToken func(ctx context.Context) (string, error)
	// HTTPClient defaults to a client with a 30 s timeout.
	HTTPClient *http.Client
}

// HTTPClient implements Client against the Profile API. Safe for concurrent use.
//
// Not shared with internal/httpx on purpose: this package was written while that helper was being built.
type HTTPClient struct {
	base string
	cfg  Config
	http *http.Client
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("profile: BaseURL is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &HTTPClient{base: strings.TrimRight(cfg.BaseURL, "/") + "/", cfg: cfg, http: hc}, nil
}

// GetUserProfile implements Client.
func (c *HTTPClient) GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error) {
	if userID == 0 {
		return nil, errors.New("profile: user id 0")
	}
	u, err := url.JoinPath(c.base, "users", strconv.Itoa(userID))
	if err != nil {
		return nil, fmt.Errorf("profile: build url: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("profile: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if c.cfg.SubscriptionKey != "" {
		req.Header.Set("Ocp-Apim-Subscription-Key", c.cfg.SubscriptionKey)
	}
	if c.cfg.PlatformAccessToken != nil {
		pat, err := c.cfg.PlatformAccessToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("profile: platform access token: %w", err)
		}
		if pat != "" {
			req.Header.Set("PlatformAccessToken", pat)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("profile: GET users/%d: %w", userID, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("profile: read users/%d: %w", userID, err)
	}
	switch resp.StatusCode {
	case http.StatusOK:
		var p UserProfile
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, fmt.Errorf("profile: decode user profile: %w", err)
		}
		return &p, nil
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: %d", ErrNotFound, userID)
	default:
		if len(body) > 300 {
			body = body[:300]
		}
		return nil, &StatusError{Status: resp.StatusCode, Body: string(body)}
	}
}

// Cached wraps a Client with the in-memory cache of ProfileClientCachingDecorator: profiles by user id for ttl
// (DefaultCacheTTL when 0), only successful answers, shared by all callers, independent of the token. Safe for
// concurrent use.
type Cached struct {
	inner Client
	ttl   time.Duration
	now   func() time.Time

	mu      sync.Mutex
	entries map[int]cacheEntry
}

type cacheEntry struct {
	profile *UserProfile
	expires time.Time
}

var _ Client = (*Cached)(nil)

// NewCached returns a caching Client around inner.
func NewCached(inner Client, ttl time.Duration) *Cached {
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	return &Cached{inner: inner, ttl: ttl, now: time.Now, entries: map[int]cacheEntry{}}
}

// GetUserProfile implements Client.
func (c *Cached) GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error) {
	c.mu.Lock()
	e, ok := c.entries[userID]
	c.mu.Unlock()
	if ok && c.now().Before(e.expires) {
		return e.profile, nil
	}
	p, err := c.inner.GetUserProfile(ctx, token, userID)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.entries[userID] = cacheEntry{p, c.now().Add(c.ttl)}
	c.mu.Unlock()
	return p, nil
}

// Fake is an in-memory Client for handler tests.
type Fake struct {
	mu       sync.Mutex
	Profiles map[int]*UserProfile
	// Err, when set, is returned by every call.
	Err error
	// Calls records the user id of every call.
	Calls []int
}

var _ Client = (*Fake)(nil)

// NewFake returns a Fake serving the given profiles by user id.
func NewFake(profiles ...*UserProfile) *Fake {
	f := &Fake{Profiles: map[int]*UserProfile{}}
	for _, p := range profiles {
		f.Profiles[p.UserID] = p
	}
	return f
}

// GetUserProfile implements Client. Unknown users give ErrNotFound.
func (f *Fake) GetUserProfile(_ context.Context, _ string, userID int) (*UserProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, userID)
	if f.Err != nil {
		return nil, f.Err
	}
	if p, ok := f.Profiles[userID]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("%w: %d", ErrNotFound, userID)
}
