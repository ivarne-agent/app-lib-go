// Package ssb serves code lists from the classifications of Statistics Norway (SSB KLASS,
// https://data.ssb.no/api/klass/v1), the counterpart of the SSB part of Altinn.Codelists.
//
// [AddClassifications] registers the eight options ids that .NET's services.AddAltinnCodelists() registers for SSB
// (kjønn, næringsgruppering, yrker, sivilstand, grunnbeløpfolketrygden, fylker, kommuner, land). [Client.Provider]
// makes an options provider for any other classification, for [app.App.OptionsProvider]:
//
//	codes := ssb.NewClient()
//	ssb.AddClassifications(a, codes)
//	a.OptionsProvider("næringer", codes.Provider(ssb.IndustryGrouping, ssb.WithDefaults(map[string]string{"level": "1"})))
//
// A component narrows a list with queryParameters: level, variant, selectCodes, parentCode, date (yyyy-MM-dd),
// orderBy or orderByDesc (name, code, description, helpText; orderBy also selectCodes).
package ssb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the KLASS classifications endpoint, ClassificationSettings.BaseApiUrl in .NET.
const DefaultBaseURL = "https://data.ssb.no/api/klass/v1/classifications/"

const (
	defaultTimeout = 10 * time.Second
	maxBody        = 32 << 20
	maxEntries     = 1000
	// staleRetry is how long a stale list is served without asking SSB again after a failed fetch.
	staleRetry = time.Minute
)

// Code is one classification code, ClassificationCode in .NET (without the validity dates).
type Code struct {
	Code string `json:"code"`
	// ParentCode is the code of the parent in a hierarchical classification, "" at the top level.
	ParentCode string `json:"parentCode"`
	// Level is the hierarchy level, "1" for a flat classification.
	Level            string `json:"level"`
	Name             string `json:"name"`
	ShortName        string `json:"shortName"`
	PresentationName string `json:"presentationName"`
	Notes            string `json:"notes"`
}

// Query selects the codes of a classification.
type Query struct {
	// Language is nb, nn or en; "" is nb. When SSB does not have the classification in the language (404) or does
	// not know the language (400), the codes are fetched in nb.
	Language string
	// Date is the day the codes are valid; zero is today (local time).
	Date time.Time
	// Level is the hierarchy level (selectLevel); "" is every level.
	Level string
	// Variant is the name of a variant of the classification (variantName), "" for the classification itself.
	Variant string
	// SelectCodes limits the codes (selectCodes), for example "0301,11*" or "03-05".
	SelectCodes string
}

// Client fetches classification codes from SSB and caches them in memory until midnight (local time), like
// ClassificationsHttpClientCached. It is safe for concurrent use.
type Client struct {
	baseURL string
	http    *http.Client
	log     *slog.Logger
	now     func() time.Time

	mu       sync.Mutex
	cache    map[string]entry
	lastGood map[string][]Code // by query without the date, for queries without a date
}

type entry struct {
	codes   []Code
	expires time.Time
}

// ClientOption configures NewClient.
type ClientOption func(*Client)

// WithBaseURL replaces [DefaultBaseURL], for a test double or a proxy.
func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		if !strings.HasSuffix(u, "/") {
			u += "/"
		}
		c.baseURL = u
	}
}

// WithHTTPClient replaces the HTTP client, whose default has a timeout of 10 seconds per request.
func WithHTTPClient(h *http.Client) ClientOption { return func(c *Client) { c.http = h } }

// WithLogger replaces slog.Default() for the warnings about failed or refused requests.
func WithLogger(l *slog.Logger) ClientOption { return func(c *Client) { c.log = l } }

// NewClient returns a client of the SSB KLASS API.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{baseURL: DefaultBaseURL, http: &http.Client{Timeout: defaultTimeout}, log: slog.Default(), now: time.Now,
		cache: map[string]entry{}, lastGood: map[string][]Code{}}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Codes returns the codes of classification id, the counterpart of IClassificationsClient.GetClassificationCodes.
//
// A successful answer is cached until midnight, as in .NET. So is an empty list for a request SSB refuses (an
// unknown classification, variant or date: 4xx), which .NET also answers with an empty list. A failure (network,
// timeout, 5xx, 408, 429) returns an error and is not cached; .NET answers a 5xx with an empty list cached until
// midnight. When a query without a date fails and the same query succeeded before, the last list is returned
// instead, and served for a minute before SSB is asked again.
func (c *Client) Codes(ctx context.Context, id Classification, q Query) ([]Code, error) {
	if q.Language == "" {
		q.Language = "nb"
	}
	now := c.now()
	date := q.Date
	if date.IsZero() {
		date = now
	}
	day := date.Format(time.DateOnly)
	staleKey := fmt.Sprintf("%d_%s_%s_%s_%s", id, q.Language, q.Level, q.Variant, q.SelectCodes)
	key := day + "_" + staleKey

	c.mu.Lock()
	e, ok := c.cache[key]
	c.mu.Unlock()
	if ok && now.Before(e.expires) {
		return slices.Clone(e.codes), nil
	}

	codes, err := c.fetch(ctx, id, q, day)
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		stale, have := c.lastGood[staleKey]
		if !q.Date.IsZero() || !have {
			return nil, err
		}
		c.log.WarnContext(ctx, "SSB classification unavailable, serving the last list", "classification", int(id), "error", err)
		c.put(c.cache, key, entry{stale, now.Add(staleRetry)})
		return slices.Clone(stale), nil
	}
	c.put(c.cache, key, entry{codes, midnight})
	if q.Date.IsZero() {
		if len(c.lastGood) >= maxEntries {
			for k := range c.lastGood {
				delete(c.lastGood, k)
				break
			}
		}
		c.lastGood[staleKey] = codes
	}
	return slices.Clone(codes), nil
}

// put stores e under key, first making room when the cache is full: the expired entries go, and if that is not
// enough, an arbitrary one. The query parameters come from users, so the cache must not grow without bound. The
// caller holds c.mu.
func (c *Client) put(m map[string]entry, key string, e entry) {
	if _, ok := m[key]; !ok && len(m) >= maxEntries {
		now := c.now()
		for k, v := range m {
			if !now.Before(v.expires) {
				delete(m, k)
			}
		}
		for k := range m {
			if len(m) < maxEntries {
				break
			}
			delete(m, k)
		}
	}
	m[key] = e
}

// errRefused is SSB refusing a request (4xx): the answer is an empty list.
var errRefused = errors.New("refused")

// fetch is ClassificationsHttpClient.GetClassificationCodes without the cache, with the fallback to nb.
func (c *Client) fetch(ctx context.Context, id Classification, q Query, day string) ([]Code, error) {
	codes, err := c.get(ctx, id, q, day)
	if errors.Is(err, errRefused) && q.Language != "nb" {
		q.Language = "nb"
		codes, err = c.get(ctx, id, q, day)
	}
	if errors.Is(err, errRefused) {
		c.log.WarnContext(ctx, "SSB refused the classification request, serving an empty list", "classification", int(id), "error", err)
		return []Code{}, nil
	}
	return codes, err
}

func (c *Client) get(ctx context.Context, id Classification, q Query, day string) ([]Code, error) {
	v := url.Values{"language": {q.Language}, "date": {day}}
	if q.Level != "" {
		v.Set("selectLevel", q.Level)
	}
	if q.SelectCodes != "" {
		v.Set("selectCodes", q.SelectCodes)
	}
	path := strconv.Itoa(int(id)) + "/codesAt"
	if q.Variant != "" {
		path = strconv.Itoa(int(id)) + "/variantAt"
		v.Set("variantName", q.Variant)
	}
	u := c.baseURL + path + "?" + v.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("ssb classification %d: %w", id, err)
	}
	req.Header.Set("Accept", "application/json;charset=utf-8")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ssb classification %d: %w", id, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("ssb classification %d: reading the answer: %w", id, err)
	}
	switch s := res.StatusCode; {
	case s >= 200 && s < 300:
	case s >= 400 && s < 500 && s != http.StatusRequestTimeout && s != http.StatusTooManyRequests:
		return nil, fmt.Errorf("ssb classification %d (%s): %d %s: %w", id, q.Language, s, excerpt(body), errRefused)
	default:
		return nil, fmt.Errorf("ssb classification %d: %d %s", id, s, excerpt(body))
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("ssb classification %d: answer larger than %d bytes", id, maxBody)
	}
	var out struct {
		Codes []Code `json:"codes"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("ssb classification %d: %w", id, err)
	}
	if out.Codes == nil {
		out.Codes = []Code{}
	}
	return out.Codes, nil
}

func excerpt(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "")
	}
	return s
}
