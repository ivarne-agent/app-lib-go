package config

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	c, err := FromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != ":5005" || c.RuntimeCookieName != "AltinnStudioRuntime" || c.PartyCookieName != "AltinnPartyId" ||
		c.HostName != "local.altinn.cloud" || c.IsDevelopment() {
		t.Fatalf("defaults = %+v", c)
	}
	if c.Platform.Authentication != "http://local.altinn.cloud:8000/authentication/api/v1/" ||
		c.OpenIDWellKnownEndpoint != "http://local.altinn.cloud:8000/authentication/api/v1/openid/" {
		t.Fatalf("platform defaults = %+v / %s", c.Platform, c.OpenIDWellKnownEndpoint)
	}
	if c.PlatformFrontend.AltinnLogoURL == "" || c.PlatformFrontend.PostalCodesURL == "" || c.PlatformFrontend.LogoutURL != "" {
		t.Fatalf("platform frontend defaults = %+v", c.PlatformFrontend)
	}
}

func TestFromEnv(t *testing.T) {
	c, err := FromEnv([]string{
		"ASPNETCORE_ENVIRONMENT=Development",
		"Kestrel__EndPoints__Http__Url=http://0.0.0.0:5005",
		"PlatformSettings__ApiStorageEndpoint=http://x/storage/api/v1",
		"appsettings__openidwellknownendpoint=http://x/openid",
		"AppSettings__AppFrontendAssetBaseUrl= http://x/app-frontend/ ",
		"AppSettings__DisableCsrfCheck=true",
		"GeneralSettings__HostName=h.example",
		"FrontEndSettings__MySetting=v",
		"FeatureManagement__SomeFlag=false",
		"PlatformFrontendSettings__Development=true",
		"PlatformFrontendSettings__LoginUrl=http://x/login?goto={goTo}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsDevelopment() || !c.AllowsFrontendVersionOverride() || c.ListenAddr != ":5005" || !c.DisableCSRFCheck ||
		c.HostName != "h.example" || c.AppFrontendAssetBaseURL != "http://x/app-frontend" {
		t.Fatalf("config = %+v", c)
	}
	if c.Platform.Storage != "http://x/storage/api/v1/" || c.OpenIDWellKnownEndpoint != "http://x/openid/" {
		t.Fatalf("trailing slash not added: %+v %s", c.Platform, c.OpenIDWellKnownEndpoint)
	}
	if !reflect.DeepEqual(c.FrontEndSettings, map[string]string{"MySetting": "v"}) ||
		!reflect.DeepEqual(c.FeatureToggles, map[string]bool{"someFlag": false}) {
		t.Fatalf("sections = %v %v", c.FrontEndSettings, c.FeatureToggles)
	}
	if c.PlatformFrontend.Development == nil || !*c.PlatformFrontend.Development || c.PlatformFrontend.LoginURL != "http://x/login?goto={goTo}" {
		t.Fatalf("platform frontend = %+v", c.PlatformFrontend)
	}
}

func TestListenAddr(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    string
		wantErr bool
	}{
		{"default", nil, ":5005", false},
		{"kestrel loopback", []string{"Kestrel__EndPoints__Http__Url=http://127.0.0.1:6000"}, "127.0.0.1:6000", false},
		{"kestrel wildcard", []string{"Kestrel__EndPoints__Http__Url=http://*:6000"}, ":6000", false},
		{"aspnetcore urls, first wins", []string{"ASPNETCORE_URLS=http://localhost:7000;https://localhost:7001"}, "localhost:7000", false},
		{"kestrel wins over urls", []string{"Kestrel__EndPoints__Http__Url=http://+:6000", "ASPNETCORE_URLS=http://localhost:7000"}, ":6000", false},
		{"no port", []string{"Kestrel__EndPoints__Http__Url=http://localhost"}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := FromEnv(tt.environ)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			if err == nil && c.ListenAddr != tt.want {
				t.Fatalf("addr = %q, want %q", c.ListenAddr, tt.want)
			}
		})
	}
}

func TestInvalidValues(t *testing.T) {
	for _, env := range []string{
		"AppSettings__DisableCsrfCheck=maybe", "FeatureManagement__X=1x", "PlatformFrontendSettings__Development=nah",
		"CacheSettings__ProfileCacheLifetimeSeconds=ten", "AccessTokenSettings__TokenLifetimeInSeconds=1.5",
	} {
		if _, err := FromEnv([]string{env}); err == nil {
			t.Errorf("%s: expected an error", env)
		}
	}
}

func TestPlatformClientSettings(t *testing.T) {
	d, err := FromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	wantDefault := Platform{
		Storage:          "http://local.altinn.cloud:8000/storage/api/v1/",
		Register:         "http://local.altinn.cloud:8000/register/api/v1/",
		Profile:          "http://local.altinn.cloud:8000/profile/api/v1/",
		Authentication:   "http://local.altinn.cloud:8000/authentication/api/v1/",
		AccessManagement: "http://local.altinn.cloud:8000/accessmanagement/api/v1/",
	}
	if d.Platform != wantDefault {
		t.Errorf("platform defaults = %+v, want %+v", d.Platform, wantDefault)
	}
	if d.Cache.ProfileCacheLifetime != 540*time.Second {
		t.Errorf("profile cache lifetime = %v, want 540s", d.Cache.ProfileCacheLifetime)
	}
	wantToken := AccessToken{
		SigningKeysFolder: "accesstoken/", SigningCertificateFileName: "accesstokencredentials.pfx",
		Lifetime: 300 * time.Second, ValidFromAdjustment: -5 * time.Second,
	}
	if d.AccessToken != wantToken {
		t.Errorf("access token defaults = %+v, want %+v", d.AccessToken, wantToken)
	}

	c, err := FromEnv([]string{
		"PlatformSettings__ApiAccessManagementEndpoint=http://x/accessmanagement/api/v1",
		"PlatformSettings__ApiWorkflowEngineEndpoint=http://wf/api/v1",
		"PlatformSettings__SubscriptionKey=secret",
		"AccessTokenSettings__AccessTokenSigningCertificateFullPath=/certs/a.pfx",
		"AccessTokenSettings__TokenLifetimeInSeconds=60",
		"AccessTokenSettings__ValidFromAdjustmentSeconds=-10",
		"CacheSettings__ProfileCacheLifetimeSeconds=30",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Platform.AccessManagement != "http://x/accessmanagement/api/v1/" || c.Platform.WorkflowEngine != "http://wf/api/v1/" ||
		c.Platform.SubscriptionKey != "secret" {
		t.Errorf("platform = %+v", c.Platform)
	}
	if c.AccessToken.SigningCertificateFullPath != "/certs/a.pfx" || c.AccessToken.Lifetime != time.Minute ||
		c.AccessToken.ValidFromAdjustment != -10*time.Second || c.Cache.ProfileCacheLifetime != 30*time.Second {
		t.Errorf("access token / cache = %+v / %+v", c.AccessToken, c.Cache)
	}
}

func TestCertificatePath(t *testing.T) {
	def := AccessToken{SigningKeysFolder: "accesstoken/", SigningCertificateFileName: "accesstokencredentials.pfx"}
	if p, configured := def.CertificatePath("/srv/app/run"); p != filepath.FromSlash("/srv/app/accesstoken/accesstokencredentials.pfx") || configured {
		t.Errorf("default = %q, %v", p, configured)
	}
	set := def
	set.SigningCertificateFullPath = "/certs/a.pfx"
	if p, configured := set.CertificatePath("/srv/app/run"); p != "/certs/a.pfx" || !configured {
		t.Errorf("full path = %q, %v", p, configured)
	}
}

func TestIsProductionIgnoresCase(t *testing.T) {
	for env, want := range map[string]bool{"Production": true, "production": true, "PRODUCTION": true, "Staging": false, "": false} {
		if got := (Config{Environment: env}).IsProduction(); got != want {
			t.Errorf("IsProduction(%q) = %v, want %v", env, got, want)
		}
	}
}

func TestRuntimeSpecificSettingsAndCamelCasedFrontEndSettings(t *testing.T) {
	c, err := FromEnv([]string{
		"APP_FRONTEND_DIST=/srv/frontend", "APP_ORG_LIST_URL=http://mirror/orgs.json",
		"FrontEndSettings__PascalKey=v", "FrontEndSettings__x=y",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.FrontendDist != "/srv/frontend" || c.OrgListURL != "http://mirror/orgs.json" {
		t.Errorf("frontend dist %q, org list %q", c.FrontendDist, c.OrgListURL)
	}
	if got := c.FrontEndSettingsCamelCase(); got["pascalKey"] != "v" || got["x"] != "y" || len(got) != 2 {
		t.Errorf("camel-cased settings = %v", got)
	}
	if c.FrontEndSettings["PascalKey"] != "v" {
		t.Error("the global data keeps the keys as written")
	}
	if d, _ := FromEnv(nil); d.FrontendDist != "" || d.OrgListURL != "" || d.StrictFormData {
		t.Errorf("defaults: %q, %q, strict %v", d.FrontendDist, d.OrgListURL, d.StrictFormData)
	}
}

func TestStrictFormData(t *testing.T) {
	c, err := FromEnv([]string{"APP_STRICT_FORMDATA=true"})
	if err != nil || !c.StrictFormData {
		t.Errorf("true: %v %v", c.StrictFormData, err)
	}
	if _, err := FromEnv([]string{"APP_STRICT_FORMDATA=maybe"}); err == nil {
		t.Error("invalid value accepted")
	}
}

func TestProcessWaitTimeout(t *testing.T) {
	if c, err := FromEnv(nil); err != nil || c.ProcessWaitTimeout != 0 {
		t.Errorf("default: %v %v", c.ProcessWaitTimeout, err)
	}
	if c, err := FromEnv([]string{"APP_PROCESS_WAIT_TIMEOUT=15s"}); err != nil || c.ProcessWaitTimeout != 15*time.Second {
		t.Errorf("15s: %v %v", c.ProcessWaitTimeout, err)
	}
	for _, bad := range []string{"15", "-1s", "0s", "soon"} {
		if _, err := FromEnv([]string{"APP_PROCESS_WAIT_TIMEOUT=" + bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestProcessSettings(t *testing.T) {
	c, err := FromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !c.RemoveHiddenData || c.AppSecretsDir != "" || c.AppCodesFile != "" || c.Platform.PDF != "" || c.Platform.Authorization != "" {
		t.Fatalf("process defaults = %+v", c)
	}
	if got := c.FormattedExternalAppBaseURL("ttd", "go-form-app"); got != "http://local.altinn.cloud/ttd/go-form-app/" {
		t.Errorf("default external app base url = %q", got)
	}
	c, err = FromEnv([]string{
		"AppSettings__RemoveHiddenData=false",
		"RUNTIME_APP_SECRETS_DIR=/run/secrets", "RUNTIME_APP_SECRETS_APPCODES_FILENAME=app-codes.json",
		"PlatformSettings__ApiPdf2Endpoint=http://pdf.local.altinn.cloud:8000/pdf",
		"PlatformSettings__ApiAuthorizationEndpoint=http://local.altinn.cloud:8000/authorization/api/v1",
		"GeneralSettings__ExternalAppBaseUrl=http://Local.Altinn.Cloud:8000/{Org}/{App}/",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.RemoveHiddenData || c.AppSecretsDir != "/run/secrets" || c.AppCodesFile != "app-codes.json" ||
		c.Platform.PDF != "http://pdf.local.altinn.cloud:8000/pdf" || c.Platform.Authorization != "http://local.altinn.cloud:8000/authorization/api/v1/" {
		t.Fatalf("process settings = %+v", c)
	}
	if got := c.FormattedExternalAppBaseURL("ttd", "go-form-app"); got != "http://local.altinn.cloud:8000/ttd/go-form-app/" {
		t.Errorf("external app base url = %q", got)
	}
	if _, err := FromEnv([]string{"AppSettings__RemoveHiddenData=maybe"}); err == nil {
		t.Error("an invalid RemoveHiddenData was accepted")
	}
}
