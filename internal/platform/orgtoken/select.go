package orgtoken

import (
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/maskinporten"
)

// Kind names the source FromConfig chose, for the start-up log line.
type Kind string

const (
	KindNone         Kind = "none"
	KindLocaltest    Kind = "localtest"
	KindMaskinporten Kind = "maskinporten"
)

// localtestHosts are .NET's RuntimeEnvironment._expectedHostnames (RuntimeEnvironment.cs:22-26).
var localtestHosts = []string{"local.altinn.cloud", "altinn3local.no"}

// IsLocaltestHost is RuntimeEnvironment.IsLocaltestPlatform: GeneralSettings__HostName, without a port, is a
// localtest host name, case-insensitively.
func IsLocaltestHost(hostName string) bool {
	h, _, _ := strings.Cut(hostName, ":")
	for _, l := range localtestHosts {
		if strings.EqualFold(h, l) {
			return true
		}
	}
	return false
}

// FromConfig picks the service owner token source, in .NET's order (MaskinportenClient.cs:162-165):
//
//  1. localtest, when GeneralSettings__HostName is a localtest host: /Home/GetTestOrgToken on the origin of
//     PlatformSettings__ApiStorageEndpoint. A Maskinporten file is then not read, as in .NET, where the runners
//     write a local client on every localtest run.
//  2. Maskinporten, when RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME is set: the file is read now and must be usable,
//     or the start fails, as .NET's start-up check stops a deployed app (MaskinportenSettingsStartupCheck.cs:150-156).
//     NEVER RUN AGAINST REAL MASKINPORTEN.
//  3. none: the source is nil and the process routes answer 501.
//
// detail is a short description for the log line; it never contains a secret.
func FromConfig(cfg config.Config, org string, log *slog.Logger) (src Source, kind Kind, detail string, err error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if IsLocaltestHost(cfg.HostName) {
		u, perr := url.Parse(cfg.Platform.Storage)
		if perr != nil || u.Host == "" {
			return nil, KindNone, "GeneralSettings__HostName is localtest, but PlatformSettings__ApiStorageEndpoint has no host", nil
		}
		base := u.Scheme + "://" + u.Host + "/"
		s, err := NewLocaltest(base, org, nil)
		if err != nil {
			return nil, KindNone, "", err
		}
		return s, KindLocaltest, base + "Home/GetTestOrgToken", nil
	}
	if cfg.AppMaskinportenFile == "" {
		return nil, KindNone, "not localtest and RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME is not set", nil
	}
	file, err := maskinporten.LoadFile(cfg.AppSecretsDir, cfg.AppMaskinportenFile)
	if err != nil {
		return nil, KindNone, "", err
	}
	settings, _ := file.Settings()
	grant, err := maskinporten.New(file, maskinporten.WithLogger(log))
	if err != nil {
		return nil, KindNone, "", err
	}
	s, err := NewMaskinporten(MaskinportenConfig{
		Grant:                  grant,
		AuthenticationEndpoint: cfg.Platform.Authentication,
		SubscriptionKey:        cfg.Platform.SubscriptionKey,
		Org:                    org,
		HTTP:                   []httpx.Option{httpx.WithLogger(log)},
		Log:                    log,
		ClientID:               settings.ClientID,
	})
	if err != nil {
		return nil, KindNone, "", err
	}
	return s, KindMaskinporten, fmt.Sprintf("client %s at %s, exchange at %sexchange/maskinporten (NEVER RUN AGAINST REAL MASKINPORTEN)",
		settings.ClientID, settings.Authority, withSlash(cfg.Platform.Authentication)), nil
}

func withSlash(s string) string {
	if strings.HasSuffix(s, "/") {
		return s
	}
	return s + "/"
}
