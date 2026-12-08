package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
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

	// Always issue the antiforgery pair, also when about to redirect, as .NET does.
	if err := s.csrf.issue(w, r, subjectOf(p)); err != nil {
		s.fail(w, r, "issuing xsrf token", err)
		return
	}

	if p == nil && !s.anonymousStateless() {
		http.Redirect(w, r, s.loginURL(r), http.StatusFound)
		return
	}

	// The party-selection redirects of HomeController.GetPartySelectionRedirect need Register, Profile and
	// Authorization. Not in M0; the frontend's own index loader redirects to /party-selection when no party is selected.

	// Authenticated is not enough for a stateful app here either, but all of this needs the platform.
	data, err := s.globalData(r, p)
	if err != nil {
		s.fail(w, r, "building global data", err)
		return
	}
	body, err := s.renderIndex(r, data)
	if err != nil {
		s.fail(w, r, "rendering index page", err)
		return
	}
	writeBytes(w, http.StatusOK, "text/html; charset=utf-8", body)
}

func (s *Server) renderIndex(r *http.Request, global map[string]any) ([]byte, error) {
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

// anonymousStateless reports whether an anonymous browser may see the app: a stateless app whose entry data type
// allows anonymous use (HomeController.ShouldShowAppView).
func (s *Server) anonymousStateless() bool {
	meta := s.files.ApplicationMetadata(nil, false)
	var onEntry struct{ Show string }
	raw, _ := json.Marshal(meta["onEntry"])
	_ = json.Unmarshal(raw, &onEntry)
	if onEntry.Show == "new-instance" || onEntry.Show == "select-instance" {
		return false
	}

	var dts []struct {
		ID       string `json:"id"`
		TaskID   string `json:"taskId"`
		AppLogic *struct {
			ClassRef                  *string `json:"classRef"`
			AllowAnonymousOnStateless bool    `json:"allowAnonymousOnStateless"`
		} `json:"appLogic"`
	}
	raw, _ = json.Marshal(meta["dataTypes"])
	_ = json.Unmarshal(raw, &dts)

	// GetStatelessDataType: the folder's default data type, else a logic data type bound to the folder's task,
	// else any logic data type.
	var folderDefault string
	if ui, err := s.files.UIConfiguration(); err == nil {
		if folders, ok := ui["folders"].(map[string]any); ok {
			if f, ok := folders[onEntry.Show].(map[string]any); ok {
				if m, ok := f["defaultDataType"].(json.RawMessage); ok {
					_ = json.Unmarshal(m, &folderDefault)
				}
			}
		}
	}
	hasLogic := func(i int) bool { return dts[i].AppLogic != nil && dts[i].AppLogic.ClassRef != nil }
	pick := -1
	for i := range dts {
		if folderDefault != "" && dts[i].ID == folderDefault {
			pick = i
			break
		}
	}
	for i := range dts {
		if pick < 0 && dts[i].TaskID == onEntry.Show && hasLogic(i) {
			pick = i
		}
	}
	for i := range dts {
		if pick < 0 && hasLogic(i) {
			pick = i
		}
	}
	return pick >= 0 && dts[pick].AppLogic != nil && dts[pick].AppLogic.AllowAnonymousOnStateless
}
