package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/auth"
)

// globalData builds window.altinnAppGlobalData (BootstrapGlobalService.GetGlobalState in .NET).
//
// Parts that .NET fills from platform calls are not available in M0 and are reduced to what the claims in the token
// give: userProfile and selectedParty are placeholders, orgName and orgLogoUrl are left out. See docs/m0-runtime-notes.md.
func (s *Server) globalData(r *http.Request, p *auth.Principal) (map[string]any, error) {
	ui, err := s.files.UIConfiguration()
	if err != nil {
		return nil, fmt.Errorf("ui configuration: %w", err)
	}

	languages := s.files.Languages()
	available := make([]string, 0, len(languages))
	for _, l := range languages {
		if l.Language != nil {
			available = append(available, *l.Language)
		}
	}
	text, err := s.pickText(r, p, available)
	if err != nil {
		return nil, err
	}

	data := map[string]any{
		"applicationMetadata":      s.files.ApplicationMetadata(s.cfg.FeatureToggles, false),
		"ui":                       ui,
		"frontendSettings":         nonNilStrings(s.cfg.FrontEndSettings),
		"platformFrontendSettings": s.cfg.PlatformFrontend,
		"availableLanguages":       languages,
	}
	if footer := s.files.Footer(); footer != nil {
		data["footer"] = json.RawMessage(footer)
	}
	if text != nil {
		data["textResources"] = text
	}
	if u, ok := s.validateReturnURL(r.URL.Query().Get("returnUrl")); ok {
		data["returnUrl"] = u
	}
	if p != nil && p.Kind == auth.KindUser {
		data["userProfile"] = placeholderProfile(p)
		data["selectedParty"] = placeholderParty(r, p, s.cfg.PartyCookieName)
	}
	return data, nil
}

func nonNilStrings(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// pickText chooses the embedded text resource: lang query, the frontend's lang_<partyId> cookie, the user's
// profile language (not available in M0), nb, then any language (BootstrapGlobalService.GetTextResources).
func (s *Server) pickText(r *http.Request, p *auth.Principal, available []string) (map[string]any, error) {
	if len(available) == 0 {
		return nil, nil
	}
	has := func(l string) bool {
		for _, a := range available {
			if a == l {
				return true
			}
		}
		return false
	}
	try := func(l string) (map[string]any, error) {
		if !has(l) {
			return nil, nil
		}
		return s.files.Text(s.files.Org(), s.files.App(), l, false)
	}

	candidates := []string{r.URL.Query().Get("lang")}
	if p != nil && p.Kind == auth.KindUser {
		if c, err := r.Cookie("lang_" + strconv.Itoa(p.PartyID)); err == nil {
			var l string
			if json.Unmarshal([]byte(unescapeCookie(c.Value)), &l) == nil {
				candidates = append(candidates, l)
			}
		}
	}
	candidates = append(candidates, "nb")
	for _, l := range candidates {
		if l == "" {
			continue
		}
		if t, err := try(l); err != nil || t != nil {
			return t, err
		}
	}
	for _, l := range available {
		if t, err := s.files.Text(s.files.Org(), s.files.App(), l, false); err != nil || t != nil {
			return t, err
		}
	}
	return nil, nil
}

// unescapeCookie decodes the %22 the browser's cookie writer leaves around the JSON string.
func unescapeCookie(v string) string {
	if u, err := url.QueryUnescape(v); err == nil {
		return u
	}
	return v
}

// validateReturnURL decodes the base64 returnUrl and accepts it when its host ends with the configured host name
// (ReturnUrlService.Validate).
func (s *Server) validateReturnURL(b64 string) (string, bool) {
	if b64 == "" {
		return "", false
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", false
	}
	u, err := url.Parse(string(raw))
	if err != nil || u.Hostname() == "" {
		return "", false
	}
	want := strings.Split(s.cfg.HostName, ".")
	got := strings.Split(u.Hostname(), ".")
	if len(got) < len(want) {
		return "", false
	}
	if !strings.EqualFold(strings.Join(got[len(got)-len(want):], "."), s.cfg.HostName) {
		return "", false
	}
	return string(raw), true
}

// placeholderProfile is not the Profile component's answer: it only carries what the token says.
func placeholderProfile(p *auth.Principal) map[string]any {
	return map[string]any{
		"userId":   p.UserID,
		"userName": p.Username,
		"partyId":  p.PartyID,
		"userType": 1,
		"profileSettingPreference": map[string]any{
			"language":            nil,
			"preSelectedPartyId":  0,
			"doNotPromptForParty": false,
		},
	}
}

// placeholderParty stands in for the Register party. The selected party is the AltinnPartyId cookie when set,
// otherwise the user's own party. Nothing validates that the user may represent it; that is M1 (Authorization).
func placeholderParty(r *http.Request, p *auth.Principal, cookieName string) map[string]any {
	id := p.PartyID
	if c, err := r.Cookie(cookieName); err == nil {
		if n, err := strconv.Atoi(c.Value); err == nil && n > 0 {
			id = n
		}
	}
	name := p.Username
	return map[string]any{
		"partyId":                          id,
		"partyTypeName":                    1, // Person
		"ssn":                              nil,
		"name":                             name,
		"isDeleted":                        false,
		"onlyHierarchyElementWithNoAccess": false,
	}
}
