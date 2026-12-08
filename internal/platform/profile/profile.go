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
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// maxBodySize is the largest Profile response the client reads; a larger one is an error.
const maxBodySize = 8 << 20

// DefaultCacheMaxEntries is the number of profiles a Cached keeps before it evicts the entry closest to expiry.
const DefaultCacheMaxEntries = 10000

// DefaultCacheTTL is CacheSettings.ProfileCacheLifetimeSeconds, 540 s.
const DefaultCacheTTL = 540 * time.Second

// ErrNotFound means Profile answered 404 for the user.
var ErrNotFound = errors.New("profile: user not found")

// StatusError is any other non-200 answer. .NET logs these and returns null, the same as for 404. It unwraps to the
// *httpx.Error of the answer, when there is one.
type StatusError struct {
	Status int
	Body   string
	cause  *httpx.Error
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("profile: unexpected status %d: %s", e.Status, e.Body)
}

// Unwrap returns the *httpx.Error the answer came as, or nil.
func (e *StatusError) Unwrap() error {
	if e.cause == nil {
		return nil
	}
	return e.cause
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
type HTTPClient struct {
	http   *httpx.Client
	subKey string
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("profile: BaseURL is required")
	}
	opts := []httpx.Option{httpx.WithMaxBodySize(maxBodySize)}
	if cfg.HTTPClient != nil {
		opts = append(opts, httpx.WithHTTPClient(cfg.HTTPClient))
	}
	if cfg.PlatformAccessToken != nil {
		opts = append(opts, httpx.WithRequestHook(func(ctx context.Context, req *http.Request) error {
			pat, err := cfg.PlatformAccessToken(ctx)
			if err != nil {
				return fmt.Errorf("platform access token: %w", err)
			}
			if pat != "" {
				req.Header.Set("PlatformAccessToken", pat)
			}
			return nil
		}))
	}
	c, err := httpx.New(cfg.BaseURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	return &HTTPClient{http: c, subKey: cfg.SubscriptionKey}, nil
}

// GetUserProfile implements Client.
func (c *HTTPClient) GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error) {
	if userID == 0 {
		return nil, errors.New("profile: user id 0")
	}
	h := http.Header{}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	if c.subKey != "" {
		h.Set("Ocp-Apim-Subscription-Key", c.subKey)
	}
	var p UserProfile
	_, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodGet, Path: "users/" + strconv.Itoa(userID), Header: h}, nil, &p)
	if err != nil {
		var he *httpx.Error
		switch {
		case !errors.As(err, &he):
			return nil, fmt.Errorf("profile: %w", err)
		case he.Status == http.StatusNotFound:
			return nil, fmt.Errorf("%w: %d", ErrNotFound, userID)
		}
		return nil, &StatusError{Status: he.Status, Body: he.BodyExcerpt, cause: he}
	}
	return &p, nil
}

// Cached wraps a Client with the in-memory cache of ProfileClientCachingDecorator: profiles by user id for ttl
// (DefaultCacheTTL when 0), only successful answers. Safe for concurrent use.
//
// The cache key is the user id alone. Today a profile fetched with one caller's token is served to every later
// caller who asks for the same user id, whatever their token, exactly as the .NET decorator does. Whether that is
// acceptable is an open owner decision; this type does not change it.
//
// Entries expire after ttl and at most DefaultCacheMaxEntries are kept. Concurrent misses for one user id share a
// single upstream call. Every caller gets its own deep copy, so changing a returned profile cannot change the cache.
type Cached struct {
	inner      Client
	ttl        time.Duration
	now        func() time.Time
	maxEntries int

	mu       sync.Mutex
	entries  map[int]cacheEntry
	inflight map[int]*call
}

type cacheEntry struct {
	profile *UserProfile
	expires time.Time
}

// call is one upstream request that concurrent callers wait for.
type call struct {
	done    chan struct{}
	profile *UserProfile
	err     error
}

var _ Client = (*Cached)(nil)

// NewCached returns a caching Client around inner.
func NewCached(inner Client, ttl time.Duration) *Cached {
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	return &Cached{inner: inner, ttl: ttl, now: time.Now, maxEntries: DefaultCacheMaxEntries,
		entries: map[int]cacheEntry{}, inflight: map[int]*call{}}
}

// GetUserProfile implements Client.
func (c *Cached) GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error) {
	for {
		c.mu.Lock()
		if e, ok := c.entries[userID]; ok && c.now().Before(e.expires) {
			c.mu.Unlock()
			return cloneProfile(e.profile), nil
		}
		if f, ok := c.inflight[userID]; ok {
			c.mu.Unlock()
			select {
			case <-f.done:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			if f.err == nil {
				return cloneProfile(f.profile), nil
			}
			if ctx.Err() == nil && (errors.Is(f.err, context.Canceled) || errors.Is(f.err, context.DeadlineExceeded)) {
				continue // the call we waited for was cut short by its own caller; try for ourselves
			}
			return nil, f.err
		}
		f := &call{done: make(chan struct{})}
		c.inflight[userID] = f
		c.mu.Unlock()

		f.profile, f.err = c.inner.GetUserProfile(ctx, token, userID)

		c.mu.Lock()
		delete(c.inflight, userID)
		if f.err == nil {
			f.profile = cloneProfile(f.profile) // the stored value is ours alone
			c.store(userID, f.profile)
		}
		c.mu.Unlock()
		close(f.done)
		if f.err != nil {
			return nil, f.err
		}
		return cloneProfile(f.profile), nil
	}
}

// store adds an entry, making room first. The caller holds c.mu.
func (c *Cached) store(userID int, p *UserProfile) {
	now := c.now()
	if _, replace := c.entries[userID]; !replace && len(c.entries) >= c.maxEntries {
		for id, e := range c.entries {
			if !now.Before(e.expires) {
				delete(c.entries, id)
			}
		}
	}
	if _, replace := c.entries[userID]; !replace && len(c.entries) >= c.maxEntries {
		oldest, first := 0, true
		var oldestExpiry time.Time
		for id, e := range c.entries {
			if first || e.expires.Before(oldestExpiry) {
				oldest, oldestExpiry, first = id, e.expires, false
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[userID] = cacheEntry{p, now.Add(c.ttl)}
}

// cloneProfile returns a deep copy of p (nil for nil).
func cloneProfile(p *UserProfile) *UserProfile {
	if p == nil {
		return nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		panic(err) // a UserProfile always marshals
	}
	var c UserProfile
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	return &c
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
		return cloneProfile(p), nil
	}
	return nil, fmt.Errorf("%w: %d", ErrNotFound, userID)
}
