// Package config reads the runtime configuration from environment variables.
//
// The names follow the .NET configuration binding ("Section__Key") because that is what the app runners
// (studioctl, Aspire) and the deployment already set; see CONVENTIONS.md in localtest and
// src/common/app-contract. Only values the M0 endpoints use are read.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config is the immutable configuration of one app process.
type Config struct {
	// Environment is ASPNETCORE_ENVIRONMENT. "Development" enables the frontend asset base URL override.
	Environment string

	// ListenAddr is the host:port the server binds to.
	ListenAddr string

	HostName           string
	ExternalAppBaseURL string

	// OpenIDWellKnownEndpoint ends with "/" ("…/authentication/api/v1/openid/").
	OpenIDWellKnownEndpoint string
	AppOIDCProvider         string
	RuntimeCookieName       string
	PartyCookieName         string
	DisableCSRFCheck        bool

	// AppFrontendAssetBaseURL, when set, replaces /{org}/{app}/altinn-app-frontend as the base of the bundle URLs.
	AppFrontendAssetBaseURL string

	Platform         Platform
	PlatformFrontend PlatformFrontend

	// FrontEndSettings is the FrontEndSettings section: free-form string settings passed to the frontend.
	FrontEndSettings map[string]string
	// FeatureToggles is the FeatureManagement section, keys camel-cased.
	FeatureToggles map[string]bool
}

// Platform holds the platform API base URLs, each ending with "/".
type Platform struct {
	Storage        string
	Register       string
	Profile        string
	Authentication string
	Authorization  string
}

// PlatformFrontend is the PlatformFrontendSettings section, serialised as platformFrontendSettings in the global data.
// Empty strings are omitted from the JSON, as null is in .NET.
type PlatformFrontend struct {
	AltinnLogoURL                  string `json:"altinnLogoUrl"`
	HelpCircleIllustrationURL      string `json:"helpCircleIllustrationUrl"`
	PostalCodesURL                 string `json:"postalCodesUrl"`
	LogoutURL                      string `json:"logoutUrl,omitempty"`
	LoginURL                       string `json:"loginUrl,omitempty"`
	UpgradeAuthenticationLevelURL  string `json:"upgradeAuthenticationLevelUrl,omitempty"`
	AllFormsURL                    string `json:"allFormsUrl,omitempty"`
	ArbeidsflateInboxURL           string `json:"arbeidsflateInboxUrl,omitempty"`
	ArbeidsflateDialogURL          string `json:"arbeidsflateDialogUrl,omitempty"`
	ArbeidsflateProfileURL         string `json:"arbeidsflateProfileUrl,omitempty"`
	AccessManagementChangeAndRedir string `json:"accessManagementChangeAndRedirectUrl,omitempty"`
	AccessManagementURL            string `json:"accessManagementUrl,omitempty"`
	RolesAndRightsHelpURL          string `json:"rolesAndRightsHelpUrl,omitempty"`
	ArbeidsflatePartiesURL         string `json:"arbeidsflatePartiesUrl,omitempty"`
	Development                    *bool  `json:"development,omitempty"`
	BrokerAPIBaseURL               string `json:"brokerApiBaseUrl,omitempty"`
}

// FromEnv builds a Config from the process environment. Pass os.Environ().
func FromEnv(environ []string) (Config, error) {
	env := parseEnviron(environ)
	get := func(key, def string) string {
		if e, ok := env[strings.ToLower(key)]; ok && e.value != "" {
			return e.value
		}
		return def
	}

	cfg := Config{
		Environment:             get("ASPNETCORE_ENVIRONMENT", "Production"),
		HostName:                get("GeneralSettings__HostName", "local.altinn.cloud"),
		ExternalAppBaseURL:      get("GeneralSettings__ExternalAppBaseUrl", ""),
		OpenIDWellKnownEndpoint: get("AppSettings__OpenIdWellKnownEndpoint", "http://local.altinn.cloud:8000/authentication/api/v1/openid/"),
		AppOIDCProvider:         get("AppSettings__AppOidcProvider", ""),
		RuntimeCookieName:       get("AppSettings__RuntimeCookieName", "AltinnStudioRuntime"),
		PartyCookieName:         get("GeneralSettings__AltinnPartyCookieName", "AltinnPartyId"),
		AppFrontendAssetBaseURL: strings.TrimRight(strings.TrimSpace(get("AppSettings__AppFrontendAssetBaseUrl", "")), "/"),
		FrontEndSettings:        section(env, "frontendsettings__"),
		FeatureToggles:          map[string]bool{},
	}

	var err error
	if cfg.DisableCSRFCheck, err = boolValue(get("AppSettings__DisableCsrfCheck", "false")); err != nil {
		return Config{}, fmt.Errorf("AppSettings__DisableCsrfCheck: %w", err)
	}

	cfg.OpenIDWellKnownEndpoint = withTrailingSlash(cfg.OpenIDWellKnownEndpoint)

	// Defaults match PlatformSettings.cs so a run without the runner's variables still points at a local stack.
	base := "http://local.altinn.cloud:8000"
	cfg.Platform = Platform{
		Storage:        withTrailingSlash(get("PlatformSettings__ApiStorageEndpoint", base+"/storage/api/v1/")),
		Register:       withTrailingSlash(get("PlatformSettings__ApiRegisterEndpoint", base+"/register/api/v1/")),
		Profile:        withTrailingSlash(get("PlatformSettings__ApiProfileEndpoint", base+"/profile/api/v1/")),
		Authentication: withTrailingSlash(get("PlatformSettings__ApiAuthenticationEndpoint", base+"/authentication/api/v1/")),
		Authorization:  withTrailingSlash(get("PlatformSettings__ApiAuthorizationEndpoint", base+"/authorization/api/v1/")),
	}

	for k, v := range section(env, "featuremanagement__") {
		b, err := boolValue(v)
		if err != nil {
			return Config{}, fmt.Errorf("FeatureManagement__%s: %w", k, err)
		}
		cfg.FeatureToggles[camelCase(k)] = b
	}

	pf := PlatformFrontend{
		AltinnLogoURL:                  get("PlatformFrontendSettings__AltinnLogoUrl", "https://altinncdn.no/img/Altinn-logo-blue.svg"),
		HelpCircleIllustrationURL:      get("PlatformFrontendSettings__HelpCircleIllustrationUrl", "https://altinncdn.no/img/illustration-help-circle.svg"),
		PostalCodesURL:                 get("PlatformFrontendSettings__PostalCodesUrl", "https://altinncdn.no/postcodes/registry.json"),
		LogoutURL:                      get("PlatformFrontendSettings__LogoutUrl", ""),
		LoginURL:                       get("PlatformFrontendSettings__LoginUrl", ""),
		UpgradeAuthenticationLevelURL:  get("PlatformFrontendSettings__UpgradeAuthenticationLevelUrl", ""),
		AllFormsURL:                    get("PlatformFrontendSettings__AllFormsUrl", ""),
		ArbeidsflateInboxURL:           get("PlatformFrontendSettings__ArbeidsflateInboxUrl", ""),
		ArbeidsflateDialogURL:          get("PlatformFrontendSettings__ArbeidsflateDialogUrl", ""),
		ArbeidsflateProfileURL:         get("PlatformFrontendSettings__ArbeidsflateProfileUrl", ""),
		AccessManagementChangeAndRedir: get("PlatformFrontendSettings__AccessManagementChangeAndRedirectUrl", ""),
		AccessManagementURL:            get("PlatformFrontendSettings__AccessManagementUrl", ""),
		RolesAndRightsHelpURL:          get("PlatformFrontendSettings__RolesAndRightsHelpUrl", ""),
		ArbeidsflatePartiesURL:         get("PlatformFrontendSettings__ArbeidsflatePartiesUrl", ""),
		BrokerAPIBaseURL:               get("PlatformFrontendSettings__BrokerApiBaseUrl", ""),
	}
	if v := get("PlatformFrontendSettings__Development", ""); v != "" {
		b, err := boolValue(v)
		if err != nil {
			return Config{}, fmt.Errorf("PlatformFrontendSettings__Development: %w", err)
		}
		pf.Development = &b
	}
	cfg.PlatformFrontend = pf

	cfg.ListenAddr, err = listenAddr(get("Kestrel__EndPoints__Http__Url", ""), get("ASPNETCORE_URLS", ""))
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// IsDevelopment reports whether the runner marked this as a local development run.
func (c Config) IsDevelopment() bool { return strings.EqualFold(c.Environment, "Development") }

// AllowsFrontendVersionOverride reports whether ?frontendVersion= may point the page at another bundle. .NET allows it
// in Development and Staging only (FrontendVersionOverride.GetAssetBaseUrl).
func (c Config) AllowsFrontendVersionOverride() bool {
	return c.IsDevelopment() || strings.EqualFold(c.Environment, "Staging")
}

// listenAddr picks the bind address. The app contract fixes port 5005, so that is the default.
func listenAddr(kestrelURL, aspnetcoreURLs string) (string, error) {
	raw := kestrelURL
	if raw == "" {
		raw, _, _ = strings.Cut(aspnetcoreURLs, ";")
	}
	if raw == "" {
		return ":5005", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Port() == "" {
		return "", fmt.Errorf("listen url %q: need scheme://host:port", raw)
	}
	host := u.Hostname()
	// Kestrel's wildcard forms.
	if host == "*" || host == "+" || host == "0.0.0.0" {
		host = ""
	}
	return host + ":" + u.Port(), nil
}

type entry struct{ key, value string }

func parseEnviron(environ []string) map[string]entry {
	m := make(map[string]entry, len(environ))
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			// .NET configuration keys are case-insensitive, but the original case is what ends up in the
			// FrontEndSettings dictionary.
			m[strings.ToLower(k)] = entry{key: k, value: v}
		}
	}
	return m
}

// section returns the variables under prefix (lower case, ends with "__") keyed by the rest of the original name.
func section(env map[string]entry, prefix string) map[string]string {
	out := map[string]string{}
	for lower, e := range env {
		if strings.HasPrefix(lower, prefix) && len(e.key) > len(prefix) {
			out[e.key[len(prefix):]] = e.value
		}
	}
	return out
}
func boolValue(s string) (bool, error) {
	b, err := strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return false, fmt.Errorf("must be true or false, got %q", s)
	}
	return b, nil
}

func withTrailingSlash(s string) string {
	if s == "" || strings.HasSuffix(s, "/") {
		return s
	}
	return s + "/"
}

func camelCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// FromProcessEnv is FromEnv over os.Environ.
func FromProcessEnv() (Config, error) { return FromEnv(os.Environ()) }
