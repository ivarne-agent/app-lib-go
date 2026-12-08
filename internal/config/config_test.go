package config

import (
	"reflect"
	"testing"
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
	} {
		if _, err := FromEnv([]string{env}); err == nil {
			t.Errorf("%s: expected an error", env)
		}
	}
}
