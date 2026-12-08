package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// globalState is window.altinnAppGlobalData: BootstrapGlobalResponse, with its members in the order .NET writes them
// and nulls left out.
type globalState struct {
	ApplicationMetadata      *appfiles.Metadata      `json:"applicationMetadata"`
	Footer                   json.RawMessage         `json:"footer,omitempty"`
	UI                       any                     `json:"ui"`
	FrontendSettings         map[string]string       `json:"frontendSettings"`
	AvailableLanguages       []appfiles.Language     `json:"availableLanguages"`
	ReturnURL                string                  `json:"returnUrl,omitempty"`
	UserProfile              json.RawMessage         `json:"userProfile,omitempty"`
	SelectedParty            json.RawMessage         `json:"selectedParty,omitempty"`
	TextResources            any                     `json:"textResources,omitempty"`
	OrgName                  *OrgName                `json:"orgName,omitempty"`
	OrgLogoURL               string                  `json:"orgLogoUrl,omitempty"`
	PlatformFrontendSettings config.PlatformFrontend `json:"platformFrontendSettings"`
}

// errNoPlatform is returned when a route that needs a platform client runs without one (api.Deps leaves it nil).
var errNoPlatform = errors.New("platform clients are not configured")

// globalData builds window.altinnAppGlobalData (BootstrapGlobalService.GetGlobalState in .NET). For a user the
// profile and the selected party come from loadDetails; every failure of a platform call fails the page, as it does
// in .NET (the exception is not caught in HomeController.Index).
func (s *Server) globalData(r *http.Request, p *auth.Principal, details *lazyDetails) (*globalState, error) {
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

	g := &globalState{
		ApplicationMetadata:      s.files.ApplicationMetadata(s.cfg.FeatureToggles, false),
		UI:                       ui,
		FrontendSettings:         nonNilStrings(s.cfg.FrontEndSettings),
		AvailableLanguages:       languages,
		PlatformFrontendSettings: s.cfg.PlatformFrontend,
	}
	if footer := s.files.Footer(); footer != nil {
		g.Footer = footer
	}
	if u, ok := s.validateReturnURL(r.URL.Query().Get("returnUrl")); ok {
		g.ReturnURL = u
	}

	userLanguage := ""
	switch {
	case p == nil:
	case p.Kind == auth.KindUser:
		d, err := details.get()
		if err != nil {
			return nil, fmt.Errorf("loading user details: %w", err)
		}
		if d.CanRepresent == nil {
			return nil, errors.New("couldn't validate selected party")
		}
		if g.UserProfile, err = profileJSON(d.Profile); err != nil {
			return nil, err
		}
		if g.SelectedParty, err = partyJSON(d.SelectedParty); err != nil {
			return nil, err
		}
		userLanguage = d.Profile.Language()
	case p.Kind == auth.KindOrganisation || p.Kind == auth.KindServiceOwner:
		party, err := s.lookupOrgParty(r.Context(), p)
		if err != nil {
			return nil, err
		}
		if g.SelectedParty, err = partyJSON(*party); err != nil {
			return nil, err
		}
	}

	if g.TextResources, err = s.pickText(r, p, available, userLanguage); err != nil {
		return nil, err
	}

	if s.orgs != nil {
		org, err := s.orgs.OrgDetails(r.Context())
		if err != nil {
			return nil, fmt.Errorf("org details: %w", err)
		}
		if org != nil {
			g.OrgName, g.OrgLogoURL = &org.Name, org.Logo
		}
	}
	return g, nil
}

// lookupOrgParty is Authenticated.Org/ServiceOwner.LoadDetails: the Register party of the organisation number in the
// token.
func (s *Server) lookupOrgParty(ctx context.Context, p *auth.Principal) (*register.Party, error) {
	if s.register == nil {
		return nil, errNoPlatform
	}
	party, err := s.register.LookupParty(ctx, p.Token, register.Lookup{OrgNo: p.OrgNumber})
	if err != nil {
		return nil, fmt.Errorf("looking up party of organisation %s: %w", p.OrgNumber, err)
	}
	return party, nil
}

// lazyDetails loads the details of the logged-in user once per request, as the authentication context of .NET does:
// the redirect decision and the global data share them.
type lazyDetails struct {
	load func() (*accessmanagement.Details, error)
	done bool
	d    *accessmanagement.Details
	err  error
}

func (l *lazyDetails) get() (*accessmanagement.Details, error) {
	if !l.done {
		l.d, l.err = l.load()
		l.done = true
	}
	return l.d, l.err
}

// userDetails returns the loader of Authenticated.User.LoadDetails(validateSelectedParty: true) for this request.
func (s *Server) userDetails(r *http.Request, p *auth.Principal) *lazyDetails {
	return &lazyDetails{load: func() (*accessmanagement.Details, error) { return s.loadDetails(r, p, true) }}
}

// loadDetails is Authenticated.User.LoadDetails for the caller of the request: the profile, the parties the caller may
// represent and the selected party (the party cookie, else the token's party). It returns errNoPlatform when a client
// is not configured.
func (s *Server) loadDetails(r *http.Request, p *auth.Principal, validateSelectedParty bool) (*accessmanagement.Details, error) {
	if s.profile == nil || s.register == nil || s.parties == nil {
		return nil, errNoPlatform
	}
	var cookies []string
	for _, c := range r.Cookies() {
		if c.Name == s.cfg.PartyCookieName {
			cookies = append(cookies, c.Value)
		}
	}
	selected, unusable := accessmanagement.ResolveSelectedPartyID(cookies, p.PartyID)
	return accessmanagement.LoadUserDetails(r.Context(),
		accessmanagement.Deps{Profile: s.profile, Register: s.register, Parties: s.parties},
		accessmanagement.UserInput{
			Token: p.Token, UserID: p.UserID, TokenPartyID: p.PartyID,
			SelectedPartyID: selected, SelectionUnusable: unusable, PartyTypesAllowed: s.partyTypesAllowed(),
		}, validateSelectedParty)
}

// partyTypesAllowed reads partyTypesAllowed of the application metadata (nil when the app has none).
func (s *Server) partyTypesAllowed() *accessmanagement.PartyTypesAllowed {
	raw, ok := s.files.ApplicationMetadata(nil, false).Get("partyTypesAllowed")
	if !ok {
		return nil
	}
	var a accessmanagement.PartyTypesAllowed
	if json.Unmarshal(raw, &a) != nil {
		return nil
	}
	return &a
}

// userProfileView is UserProfile as BootstrapGlobalService serialises it: the members of IProfile in declaration
// order, and only the three profile settings the frontend knows.
type userProfileView struct {
	UserID                   int                `json:"userId"`
	UserUUID                 *string            `json:"userUuid"`
	UserName                 *string            `json:"userName"`
	ExternalIdentity         *string            `json:"externalIdentity"`
	IsReserved               bool               `json:"isReserved"`
	PhoneNumber              *string            `json:"phoneNumber"`
	Email                    *string            `json:"email"`
	PartyID                  int                `json:"partyId"`
	Party                    *register.Party    `json:"party"`
	UserType                 profile.UserType   `json:"userType"`
	ProfileSettingPreference *settingPreference `json:"profileSettingPreference"`
}

type settingPreference struct {
	Language            *string `json:"language"`
	PreSelectedPartyID  int     `json:"preSelectedPartyId"`
	DoNotPromptForParty bool    `json:"doNotPromptForParty"`
}

// profileJSON is the user profile for the global data: unmasked (BootstrapGlobalService does not mask it), nulls
// left out.
func profileJSON(p *profile.UserProfile) (json.RawMessage, error) {
	v := userProfileView{
		UserID: p.UserID, UserUUID: p.UserUUID, UserName: p.UserName, ExternalIdentity: p.ExternalIdentity,
		IsReserved: p.IsReserved, PhoneNumber: p.PhoneNumber, Email: p.Email, PartyID: p.PartyID, Party: p.Party,
		UserType: p.UserType,
	}
	if pref := p.ProfileSettingPreference; pref != nil {
		v.ProfileSettingPreference = &settingPreference{pref.Language, pref.PreSelectedPartyID, pref.DoNotPromptForParty}
	}
	return withoutNulls(v)
}

// partyJSON is a Register party for the global data: unmasked, nulls left out.
func partyJSON(p register.Party) (json.RawMessage, error) { return withoutNulls(p) }

// withoutNulls marshals v and removes every object member whose value is null (the global data is written with
// JsonIgnoreCondition.WhenWritingNull), keeping the order of the members.
func withoutNulls(v any) (json.RawMessage, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out bytes.Buffer
	if _, err := copyValue(dec, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// copyValue copies the next JSON value from dec to out, leaving out null object members. It reports whether the
// value itself was null.
func copyValue(dec *json.Decoder, out *bytes.Buffer) (isNull bool, err error) {
	tok, err := dec.Token()
	if err != nil {
		return false, err
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			out.WriteByte('{')
			first := true
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return false, err
				}
				key, _ := json.Marshal(keyTok.(string))
				var val bytes.Buffer
				null, err := copyValue(dec, &val)
				if err != nil {
					return false, err
				}
				if null {
					continue
				}
				if !first {
					out.WriteByte(',')
				}
				first = false
				out.Write(key)
				out.WriteByte(':')
				out.Write(val.Bytes())
			}
			_, err = dec.Token() // }
			out.WriteByte('}')
			return false, err
		}
		out.WriteByte('[')
		first := true
		for dec.More() {
			if !first {
				out.WriteByte(',')
			}
			first = false
			if _, err := copyValue(dec, out); err != nil {
				return false, err
			}
		}
		_, err = dec.Token() // ]
		out.WriteByte(']')
		return false, err
	case nil:
		out.WriteString("null")
		return true, nil
	default:
		b, err := json.Marshal(t)
		out.Write(b)
		return false, err
	}
}

func nonNilStrings(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// pickText chooses the embedded text resource: lang query, the frontend's lang_<partyId> cookie, the user's
// profile language, nb, then any language (BootstrapGlobalService.GetTextResources).
func (s *Server) pickText(r *http.Request, p *auth.Principal, available []string, userLanguage string) (any, error) {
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
	try := func(l string) (any, error) {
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
	candidates = append(candidates, userLanguage, "nb")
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
// (ReturnUrlService.Validate) and it is an absolute http or https URL. .NET checks only the host, so it also lets
// javascript:, data: and scheme-relative values through, which the frontend renders as a link. A backslash is refused
// because browsers read it as a slash in http(s) URLs, so parsers can disagree about the host.
func (s *Server) validateReturnURL(b64 string) (string, bool) {
	if b64 == "" {
		return "", false
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", false
	}
	u, err := url.Parse(string(raw))
	if err != nil || u.Hostname() == "" || strings.Contains(string(raw), `\`) {
		return "", false
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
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
