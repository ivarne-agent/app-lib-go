package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// OrgDetails is what the global data takes from the Altinn CDN's org list: orgName and orgLogoUrl
// (AltinnCdnOrgDetails in .NET).
type OrgDetails struct {
	Name OrgName
	Logo string
}

// OrgName is AltinnCdnOrgName: one name per language, all three required.
type OrgName struct {
	Nb string `json:"nb"`
	Nn string `json:"nn"`
	En string `json:"en"`
}

// OrgDirectory looks up the service owner of the app. It returns nil, nil when the owner is not in the list; the
// global data then has no orgName and orgLogoUrl.
type OrgDirectory interface {
	OrgDetails(ctx context.Context) (*OrgDetails, error)
}

const (
	// DefaultOrgsURL is where AltinnCdnClient reads the org list.
	DefaultOrgsURL = "https://altinncdn.no/orgs/altinn-orgs.json"
	orgsCacheTTL   = 24 * time.Hour
)

// cdnOrgs reads the org list from the Altinn CDN, as AltinnCdnClient does: one fetch per 24 hours (HybridCache),
// the last good answer when a refresh fails, and an error when there is none, which fails the page, as it does in
// .NET.
type cdnOrgs struct {
	url, org string
	http     *http.Client
	now      func() time.Time

	mu        sync.Mutex
	fetchedAt time.Time
	details   *OrgDetails
	have      bool // details (possibly nil: the org is not listed) was fetched at fetchedAt
	lastGood  *OrgDetails
}

// NewCDNOrgs returns an OrgDirectory for org that reads url (DefaultOrgsURL when empty).
func NewCDNOrgs(org, url string) OrgDirectory {
	if url == "" {
		url = DefaultOrgsURL
	}
	return &cdnOrgs{url: url, org: org, http: &http.Client{Timeout: 10 * time.Second}, now: time.Now}
}

func (c *cdnOrgs) OrgDetails(ctx context.Context) (*OrgDetails, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.have && c.now().Sub(c.fetchedAt) < orgsCacheTTL {
		return c.details, nil
	}
	d, err := c.fetch(ctx)
	if err != nil {
		// .NET falls back to the last known good value on transient errors only (HTTP, timeout, JSON); all of
		// the errors here are of those kinds.
		if c.lastGood != nil && ctx.Err() == nil {
			return c.lastGood, nil
		}
		return nil, err
	}
	c.details, c.have, c.fetchedAt = d, true, c.now()
	if d != nil {
		c.lastGood = d
	}
	return d, nil
}

type cdnOrg struct {
	Name         *OrgName `json:"name"`
	Logo         string   `json:"logo"`
	Orgnr        string   `json:"orgnr"`
	Environments []string `json:"environments"`
}

func (c *cdnOrgs) fetch(ctx context.Context) (*OrgDetails, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("org list: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("org list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("org list: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("org list: %w", err)
	}
	var list struct {
		Orgs map[string]json.RawMessage `json:"orgs"`
	}
	if err := json.Unmarshal(body, &list); err != nil || list.Orgs == nil {
		return nil, errors.New("org list: missing 'orgs' property")
	}
	// Only the owner of this app is decoded: other orgs with bad data must not matter.
	raw, ok := list.Orgs[c.org]
	if !ok {
		return nil, nil
	}
	var o cdnOrg
	if err := json.Unmarshal(raw, &o); err != nil || o.Name == nil || o.Name.Nb == "" || o.Name.Nn == "" || o.Name.En == "" {
		return nil, fmt.Errorf("org list: org %q has no complete name", c.org)
	}
	return &OrgDetails{Name: *o.Name, Logo: o.Logo}, nil
}
