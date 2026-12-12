// Package config reads the runtime configuration from environment variables.
//
// The names follow the .NET configuration binding ("Section__Key") because that is what the app runners
// (studioctl, Aspire) and the deployment already set; see CONVENTIONS.md in localtest and
// src/common/app-contract. Only values the runtime uses are read.
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is the immutable configuration of one app process.
type Config struct {
	// Environment is ASPNETCORE_ENVIRONMENT. "Development" enables the frontend asset base URL override.
	Environment string

	// ListenAddr is the host:port the server binds to.
	ListenAddr string

	HostName string

	// OpenIDWellKnownEndpoint ends with "/" ("…/authentication/api/v1/openid/").
	OpenIDWellKnownEndpoint string
	AppOIDCProvider         string
	RuntimeCookieName       string
	PartyCookieName         string
	DisableCSRFCheck        bool

	// FrontendDist is APP_FRONTEND_DIST (Go runtime specific): a directory with the frontend bundle, for runs that
	// neither embed it nor load it from a CDN.
	FrontendDist string
	// OrgListURL is APP_ORG_LIST_URL (Go runtime specific): where the Altinn CDN's org list is read from, for networks
	// that cannot reach the CDN. Empty means the CDN.
	OrgListURL string
	// StrictFormData is APP_STRICT_FORMDATA (Go runtime specific, default false): the documents handed to hooks are
	// strict, so a path the data model does not have, or a typed read that does not fit the schema type, is an
	// error. Off, such a path reads as missing and is logged once per path at warn level.
	StrictFormData bool
	// ProcessWaitTimeout is APP_PROCESS_WAIT_TIMEOUT (Go runtime specific, a Go duration such as "15s"): how long
	// process/next and process/resume wait for their workflow chain before answering 504. Zero, the default, is the
	// runtime's 100 s, as .NET (WorkflowEngineService.cs:23). Meant for tests that provoke the timeout.
	ProcessWaitTimeout time.Duration

	// AppFrontendAssetBaseURL, when set, replaces /{org}/{app}/altinn-app-frontend as the base of the bundle URLs.
	AppFrontendAssetBaseURL string

	// ExternalAppBaseURL is GeneralSettings__ExternalAppBaseUrl, the base of the page the PDF generator opens, with
	// the placeholders {hostName}, {org} and {app} (default "http://{hostName}/{org}/{app}/").
	ExternalAppBaseURL string
	// RemoveHiddenData is AppSettings__RemoveHiddenData (default true): hidden data is removed when a task ends.
	RemoveHiddenData bool
	// AppSecretsDir and AppCodesFile are RUNTIME_APP_SECRETS_DIR and RUNTIME_APP_SECRETS_APPCODES_FILENAME, where the
	// WorkflowEngineCallback codes are. Both empty means the process cannot run through the workflow engine.
	AppSecretsDir string
	AppCodesFile  string
	// AppMaskinportenFile is RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME, the file in AppSecretsDir with the app's
	// Maskinporten client ({"MaskinportenSettings":{authority, clientId, jwk | jwkBase64}}), as .NET reads it
	// (ProvisionedSecretFiles.cs:20-23). Used for the service owner token outside localtest.
	AppMaskinportenFile string

	Platform         Platform
	PlatformFrontend PlatformFrontend
	AccessToken      AccessToken
	Cache            Cache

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
	// AccessManagement is PlatformSettings__ApiAccessManagementEndpoint, the source of the authorized parties.
	AccessManagement string
	// WorkflowEngine is PlatformSettings__ApiWorkflowEngineEndpoint. Empty when unset: the process routes then answer 501.
	WorkflowEngine string
	// Authorization is PlatformSettings__ApiAuthorizationEndpoint, the PDP. Empty when unset: process/next and
	// process/resume then answer 501, and the task flags of enriched assume the user may perform every action.
	Authorization string
	// PDF is PlatformSettings__ApiPdf2Endpoint, the full URL of the PDF generator. Empty when unset.
	PDF string
	// SubscriptionKey is PlatformSettings__SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
}

// AccessToken is the AccessTokenSettings section: where the certificate that signs the PlatformAccessToken is.
type AccessToken struct {
	// SigningCertificateFullPath is AccessTokenSettings__AccessTokenSigningCertificateFullPath. When empty, the
	// certificate is looked for at CertificatePath's default.
	SigningCertificateFullPath string
	// SigningKeysFolder and SigningCertificateFileName are the .NET defaults "accesstoken/" and
	// "accesstokencredentials.pfx".
	SigningKeysFolder          string
	SigningCertificateFileName string
	// Lifetime is TokenLifetimeInSeconds (300 s). ValidFromAdjustment is ValidFromAdjustmentSeconds (-5 s).
	Lifetime            time.Duration
	ValidFromAdjustment time.Duration
}

// CertificatePath is the file the platform access token is signed with: the full path when set, otherwise the
// keys folder under the parent of the working directory (how the .NET library resolves it). configured is true
// when the full path was set explicitly, so that a missing file is an error rather than "no token".
func (a AccessToken) CertificatePath(workingDir string) (path string, configured bool) {
	if a.SigningCertificateFullPath != "" {
		return a.SigningCertificateFullPath, true
	}
	return filepath.Join(filepath.Dir(workingDir), a.SigningKeysFolder, a.SigningCertificateFileName), false
}

// Cache is the CacheSettings section.
type Cache struct {
	// ProfileCacheLifetime is CacheSettings__ProfileCacheLifetimeSeconds (default 540 s).
	ProfileCacheLifetime time.Duration
}

// PlatformFrontend is the PlatformFrontendSettings section, serialised as platformFrontendSettings in the global data.
// Empty strings are omitted from the JSON, as null is in .NET. The fields keep the declaration order of the .NET class.
type PlatformFrontend struct {
	PostalCodesURL                 string `json:"postalCodesUrl"`
	AltinnLogoURL                  string `json:"altinnLogoUrl"`
	HelpCircleIllustrationURL      string `json:"helpCircleIllustrationUrl"`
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
		OpenIDWellKnownEndpoint: get("AppSettings__OpenIdWellKnownEndpoint", "http://local.altinn.cloud:8000/authentication/api/v1/openid/"),
		AppOIDCProvider:         get("AppSettings__AppOidcProvider", ""),
		RuntimeCookieName:       get("AppSettings__RuntimeCookieName", "AltinnStudioRuntime"),
		PartyCookieName:         get("GeneralSettings__AltinnPartyCookieName", "AltinnPartyId"),
		AppFrontendAssetBaseURL: strings.TrimRight(strings.TrimSpace(get("AppSettings__AppFrontendAssetBaseUrl", "")), "/"),
		FrontendDist:            get("APP_FRONTEND_DIST", ""),
		OrgListURL:              get("APP_ORG_LIST_URL", ""),
		ExternalAppBaseURL:      get("GeneralSettings__ExternalAppBaseUrl", "http://{hostName}/{org}/{app}/"),
		AppSecretsDir:           get("RUNTIME_APP_SECRETS_DIR", ""),
		AppCodesFile:            get("RUNTIME_APP_SECRETS_APPCODES_FILENAME", ""),
		AppMaskinportenFile:     get("RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME", ""),
		FrontEndSettings:        section(env, "frontendsettings__"),
		FeatureToggles:          map[string]bool{},
	}

	var err error
	if cfg.StrictFormData, err = boolValue(get("APP_STRICT_FORMDATA", "false")); err != nil {
		return Config{}, fmt.Errorf("APP_STRICT_FORMDATA: %w", err)
	}
	if v := get("APP_PROCESS_WAIT_TIMEOUT", ""); v != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("APP_PROCESS_WAIT_TIMEOUT: must be a positive duration such as 15s, got %q", v)
		}
		cfg.ProcessWaitTimeout = d
	}
	if cfg.DisableCSRFCheck, err = boolValue(get("AppSettings__DisableCsrfCheck", "false")); err != nil {
		return Config{}, fmt.Errorf("AppSettings__DisableCsrfCheck: %w", err)
	}
	if cfg.RemoveHiddenData, err = boolValue(get("AppSettings__RemoveHiddenData", "true")); err != nil {
		return Config{}, fmt.Errorf("AppSettings__RemoveHiddenData: %w", err)
	}

	cfg.OpenIDWellKnownEndpoint = withTrailingSlash(cfg.OpenIDWellKnownEndpoint)

	// Defaults match PlatformSettings.cs so a run without the runner's variables still points at a local stack.
	base := "http://local.altinn.cloud:8000"
	cfg.Platform = Platform{
		Storage:        withTrailingSlash(get("PlatformSettings__ApiStorageEndpoint", base+"/storage/api/v1/")),
		Register:       withTrailingSlash(get("PlatformSettings__ApiRegisterEndpoint", base+"/register/api/v1/")),
		Profile:        withTrailingSlash(get("PlatformSettings__ApiProfileEndpoint", base+"/profile/api/v1/")),
		Authentication: withTrailingSlash(get("PlatformSettings__ApiAuthenticationEndpoint", base+"/authentication/api/v1/")),

		AccessManagement: withTrailingSlash(get("PlatformSettings__ApiAccessManagementEndpoint", base+"/accessmanagement/api/v1/")),
		WorkflowEngine:   withTrailingSlash(get("PlatformSettings__ApiWorkflowEngineEndpoint", "")),
		Authorization:    withTrailingSlash(get("PlatformSettings__ApiAuthorizationEndpoint", "")),
		PDF:              get("PlatformSettings__ApiPdf2Endpoint", ""),
		SubscriptionKey:  get("PlatformSettings__SubscriptionKey", ""),
	}

	cfg.AccessToken = AccessToken{
		SigningCertificateFullPath: get("AccessTokenSettings__AccessTokenSigningCertificateFullPath", ""),
		SigningKeysFolder:          get("AccessTokenSettings__AccessTokenSigningKeysFolder", "accesstoken/"),
		SigningCertificateFileName: get("AccessTokenSettings__AccessTokenSigningCertificateFileName", "accesstokencredentials.pfx"),
	}
	if cfg.AccessToken.Lifetime, err = secondsValue(get("AccessTokenSettings__TokenLifetimeInSeconds", "300")); err != nil {
		return Config{}, fmt.Errorf("AccessTokenSettings__TokenLifetimeInSeconds: %w", err)
	}
	if cfg.AccessToken.ValidFromAdjustment, err = secondsValue(get("AccessTokenSettings__ValidFromAdjustmentSeconds", "-5")); err != nil {
		return Config{}, fmt.Errorf("AccessTokenSettings__ValidFromAdjustmentSeconds: %w", err)
	}
	if cfg.Cache.ProfileCacheLifetime, err = secondsValue(get("CacheSettings__ProfileCacheLifetimeSeconds", "540")); err != nil {
		return Config{}, fmt.Errorf("CacheSettings__ProfileCacheLifetimeSeconds: %w", err)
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

// FrontEndSettingsCamelCase is FrontEndSettings with the first letter of every key in lower case, the form of the
// applicationsettings endpoint (the global data keeps the keys as written).
func (c Config) FrontEndSettingsCamelCase() map[string]string {
	out := make(map[string]string, len(c.FrontEndSettings))
	for k, v := range c.FrontEndSettings {
		out[camelCase(k)] = v
	}
	return out
}

// FormattedExternalAppBaseURL is GeneralSettings.FormattedExternalAppBaseUrl: the base URL lower-cased, then the
// placeholders replaced.
func (c Config) FormattedExternalAppBaseURL(org, app string) string {
	r := strings.NewReplacer("{hostname}", c.HostName, "{org}", org, "{app}", app)
	return r.Replace(strings.ToLower(c.ExternalAppBaseURL))
}

// IsDevelopment reports whether the runner marked this as a local development run.
func (c Config) IsDevelopment() bool { return strings.EqualFold(c.Environment, "Development") }

// IsProduction is IHostEnvironment.IsProduction: the environment is "Production", whatever the case.
func (c Config) IsProduction() bool { return strings.EqualFold(c.Environment, "Production") }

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

func secondsValue(s string) (time.Duration, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("must be a whole number of seconds, got %q", s)
	}
	return time.Duration(n) * time.Second, nil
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
