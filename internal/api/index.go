package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
)

// The page IndexPageGenerator.Generate writes in .NET (Altinn.App.Core/Internal/App/IndexPageGenerator.cs), as a
// html/template so the interpolated values are escaped for their context. The global data is passed as template.JS
// after json.Marshal, which escapes <, > and &, so a "</script>" inside a text resource cannot end the script.
const indexTemplate = `<!DOCTYPE html>
<html lang="no">
<head>
  <meta charset="utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="viewport" content="width=device-width, initial-scale=1, shrink-to-fit=no">
  <title>{{.Org}} - {{.App}}</title>
  <link rel="icon" href="https://altinncdn.no/favicon.ico">
  <link rel="stylesheet" type="text/css" href="{{.AssetBase}}/altinn-app-frontend.css">
{{range .Stylesheets}}  <link rel="stylesheet" type="text/css" href="{{.URL}}"{{if .Media}} media="{{.Media}}"{{end}}{{if .Integrity}} integrity="{{.Integrity}}"{{end}}{{if .CrossOrigin}} crossorigin="anonymous"{{end}}>
{{end}}{{range .CustomCSS}}<link rel="stylesheet" type="text/css" href="{{.}}">
{{end}}</head>
<body>
  <div id="root"></div>
  <script>
    window.org = '{{.Org}}';
    window.app = '{{.App}}';
    window.featureToggles = {{.FeatureToggles}};
    window.altinnAppGlobalData = {{.GlobalData}};
  </script>
  <script src="{{.AssetBase}}/altinn-app-frontend.js" crossorigin></script>
{{range .Scripts}}  <script src="{{.URL}}"{{if .Module}} type="module"{{end}}{{if .Async}} async{{end}}{{if .Defer}} defer{{end}}{{if .NoModule}} nomodule{{end}}{{if .CrossOrigin}} crossorigin="anonymous"{{end}}{{if .Integrity}} integrity="{{.Integrity}}"{{end}}></script>
{{end}}{{range .CustomJS}}<script src="{{.}}"></script>
{{end}}</body>
</html>
`

type indexData struct {
	Org, App, AssetBase string
	FeatureToggles      template.JS
	GlobalData          template.JS
	Stylesheets         []appfiles.BrowserStylesheet
	Scripts             []indexScript
	CustomCSS, CustomJS []string
}

type indexScript struct {
	appfiles.BrowserScript
	Module bool
}

// frontendVersionPattern is the rule FrontendVersionOverride and Designer's AppDistController share.
var frontendVersionPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]{0,127}$`)

const appDistBaseURL = "https://altinn.studio/designer/app-dist"

// handleIndex serves every SPA route (HomeController.Index).
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())

	// Always issue the antiforgery pair, also when about to redirect, as .NET does. The antiforgery service also
	// writes Pragma: no-cache on this action's responses.
	if err := s.csrf.issue(w, r, subjectOf(p)); err != nil {
		s.fail(w, r, "issuing xsrf token", err)
		return
	}
	w.Header().Set("Pragma", "no-cache")

	if p == nil && !s.anonymousStateless() {
		redirect(w, s.loginURL(r))
		return
	}

	var details *lazyDetails
	if p != nil && p.Kind == auth.KindUser {
		details = s.userDetails(r, p)
		to, err := s.partySelectionRedirect(r, details)
		if err != nil {
			s.failPlatform(w, r, "loading user details", err)
			return
		}
		if to != "" {
			redirect(w, to)
			return
		}
	}

	data, err := s.globalData(r, p, details)
	if err != nil {
		s.failPlatform(w, r, "building global data", err)
		return
	}
	body, err := s.renderIndex(r, data)
	if err != nil {
		s.fail(w, r, "rendering index page", err)
		return
	}
	writeBytes(w, http.StatusOK, "text/html; charset=utf-8", body)
}

// failPlatform is fail, except that a missing platform client is the 501 of an unfinished runtime.
func (s *Server) failPlatform(w http.ResponseWriter, r *http.Request, what string, err error) {
	if errors.Is(err, errNoPlatform) {
		s.notImplemented(w, what+" (platform clients are not configured)", "M1")
		return
	}
	s.fail(w, r, what, err)
}

// redirect answers 302 with no body, as ASP.NET's Redirect does.
func redirect(w http.ResponseWriter, location string) {
	w.Header().Set("Location", location)
	w.WriteHeader(http.StatusFound)
}

// partySelectionRedirect is HomeController.GetPartySelectionRedirect for a logged-in user: where the browser goes
// before the app, or "" for none. Every redirect goes to /{org}/{app}/party-selection/403 (the user cannot act for
// the selected party, or no party may instantiate) or /party-selection/explained (more than one party to choose
// from, and the user or the app wants to be asked).
func (s *Server) partySelectionRedirect(r *http.Request, details *lazyDetails) (string, error) {
	path := strings.ToLower(r.URL.Path)
	if strings.Contains(path, "/party-selection/") || strings.HasSuffix(path, "/party-selection") || strings.Contains(path, "/instance/") {
		return "", nil
	}
	if dt := s.statelessDataType(); s.isStateless() && dt != nil && dt.AllowAnonymousOnStateless {
		return "", nil
	}

	prefix := "/" + s.files.Org() + "/" + s.files.App() + "/party-selection/"
	d, err := details.get()
	switch {
	case errors.Is(err, accessmanagement.ErrNoUserDetails):
		// AuthenticationContextException: the profile, or the selected party, could not be loaded.
		return prefix + "403", nil
	case err != nil:
		return "", err
	case d.CanRepresent == nil || !*d.CanRepresent, len(d.PartiesAllowedToInstantiate) == 0:
		return prefix + "403", nil
	case len(d.PartiesAllowedToInstantiate) == 1:
		return "", nil
	}

	var prompt string
	if raw, ok := s.files.ApplicationMetadata(nil, false).Get("promptForParty"); ok {
		_ = json.Unmarshal(raw, &prompt)
	}
	switch {
	case strings.EqualFold(prompt, "always"):
		return prefix + "explained", nil
	case strings.EqualFold(prompt, "never"):
		return "", nil
	case d.Profile.ProfileSettingPreference != nil && d.Profile.ProfileSettingPreference.DoNotPromptForParty:
		return "", nil
	}
	return prefix + "explained", nil
}

func (s *Server) renderIndex(r *http.Request, global *globalState) ([]byte, error) {
	globalJSON, err := json.Marshal(global)
	if err != nil {
		return nil, fmt.Errorf("encoding global data: %w", err)
	}
	togglesJSON, err := json.Marshal(nonNilBools(s.cfg.FeatureToggles))
	if err != nil {
		return nil, fmt.Errorf("encoding feature toggles: %w", err)
	}

	org, app := s.files.Org(), s.files.App()
	d := indexData{
		Org:            org,
		App:            app,
		AssetBase:      s.assetBase(r),
		FeatureToggles: template.JS(togglesJSON),
		GlobalData:     template.JS(globalJSON),
	}
	if assets := s.files.Assets(); assets != nil {
		d.Stylesheets = assets.Stylesheets
		for _, sc := range assets.Scripts {
			d.Scripts = append(d.Scripts, indexScript{BrowserScript: sc, Module: sc.Type != nil})
		}
	}
	prefix := "/" + url.PathEscape(org) + "/" + url.PathEscape(app)
	for _, f := range s.files.CustomCSS() {
		d.CustomCSS = append(d.CustomCSS, prefix+"/custom-css/"+f)
	}
	for _, f := range s.files.CustomJS() {
		d.CustomJS = append(d.CustomJS, prefix+"/custom-js/"+f)
	}

	var buf bytes.Buffer
	if err := s.index.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func nonNilBools(m map[string]bool) map[string]bool {
	if m == nil {
		return map[string]bool{}
	}
	return m
}

// assetBase is where the frontend bundle is loaded from. In order: ?frontendVersion= (Development and Staging
// only, the Designer's app-dist), the configured AppFrontendAssetBaseUrl, the bundle this app serves itself.
func (s *Server) assetBase(r *http.Request) string {
	if v := r.URL.Query().Get("frontendVersion"); frontendVersionPattern.MatchString(v) && s.cfg.AllowsFrontendVersionOverride() {
		return appDistBaseURL + "/" + v
	}
	if s.cfg.AppFrontendAssetBaseURL != "" {
		return s.cfg.AppFrontendAssetBaseURL
	}
	return "/" + url.PathEscape(s.files.Org()) + "/" + url.PathEscape(s.files.App()) + "/altinn-app-frontend"
}

// loginURL is the platform authentication redirect for an anonymous browser.
func (s *Server) loginURL(r *http.Request) string {
	scheme := "https"
	if s.cfg.IsDevelopment() {
		scheme = "http"
	}
	goTo := fmt.Sprintf("%s://%s/%s/%s", scheme, r.Host, s.files.Org(), s.files.App())
	u := s.cfg.Platform.Authentication + "authentication?goto=" + url.QueryEscape(goTo)
	if s.cfg.AppOIDCProvider != "" {
		u += "&iss=" + s.cfg.AppOIDCProvider
	}
	if b, err := strconv.ParseBool(r.URL.Query().Get("dontChooseReportee")); err == nil && b {
		u += "&DontChooseReportee=true"
	}
	return u
}

func subjectOf(p *auth.Principal) string {
	if p == nil {
		return ""
	}
	return strconv.Itoa(p.UserID) + "/" + p.Org + "/" + p.OrgNumber
}

// onEntryShow is applicationMetadata.onEntry.show.
func (s *Server) onEntryShow() string {
	raw, _ := s.files.ApplicationMetadata(nil, false).Get("onEntry")
	var onEntry struct{ Show string }
	_ = json.Unmarshal(raw, &onEntry)
	return onEntry.Show
}

// isStateless reports whether the app starts without an instance (HomeController.IsStatelessApp).
func (s *Server) isStateless() bool {
	show := s.onEntryShow()
	return show != "new-instance" && show != "select-instance"
}

type statelessType struct {
	ID                        string
	AllowAnonymousOnStateless bool
}

// statelessDataType is HomeController.GetStatelessDataType: the entry folder's default data type, else a logic
// data type bound to the folder's task, else any logic data type. Nil when there is none.
func (s *Server) statelessDataType() *statelessType {
	show := s.onEntryShow()
	var dts []dataTypeLogic
	raw, _ := s.files.ApplicationMetadata(nil, false).Get("dataTypes")
	_ = json.Unmarshal(raw, &dts)

	folderDefault := s.files.DefaultDataType(show)
	pick := slices.IndexFunc(dts, func(d dataTypeLogic) bool { return folderDefault != "" && d.ID == folderDefault })
	if pick < 0 { // DataType.IsBoundToTask: v9 reads taskIds only
		pick = slices.IndexFunc(dts, func(d dataTypeLogic) bool { return slices.Contains(d.TaskIDs, show) && d.hasLogic() })
	}
	if pick < 0 {
		pick = slices.IndexFunc(dts, dataTypeLogic.hasLogic)
	}
	if pick < 0 {
		return nil
	}
	return &statelessType{ID: dts[pick].ID, AllowAnonymousOnStateless: dts[pick].AppLogic != nil && dts[pick].AppLogic.AllowAnonymousOnStateless}
}

type dataTypeLogic struct {
	ID       string   `json:"id"`
	TaskIDs  []string `json:"taskIds"`
	AppLogic *struct {
		ClassRef                  *string `json:"classRef"`
		AllowAnonymousOnStateless bool    `json:"allowAnonymousOnStateless"`
	} `json:"appLogic"`
}

func (d dataTypeLogic) hasLogic() bool { return d.AppLogic != nil && d.AppLogic.ClassRef != nil }

// anonymousStateless reports whether an anonymous browser may see the app: a stateless app whose entry data type
// allows anonymous use (HomeController.ShouldShowAppView).
func (s *Server) anonymousStateless() bool {
	if !s.isStateless() {
		return false
	}
	dt := s.statelessDataType()
	return dt != nil && dt.AllowAnonymousOnStateless
}
