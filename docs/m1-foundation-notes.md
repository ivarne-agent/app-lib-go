# M1 foundation notes: configuration, platform wiring, global data, endpoint parity

Written 2026-12-08. Sources: `docs/m1-reference/` (captured from the running .NET app), the .NET source at
altinn-studio `c2519eb667` (`HomeController`, `BootstrapGlobalService`, `AppMetadata`, `AltinnCdnClient`), and a second
run of the reference app (`ttd/dotnet-form-app`, port 5006) against the Go example (`ttd/go-form-app`, port 5005) for
the same user (30001, party 530001, level 3; also 30002). The .NET app was stopped afterwards; the Go example was left
running because the handler agent uses it.

## 1. What changed per `compare-go.md` item

| # | Item | Result |
|---|---|---|
| 1 | `userProfile`, `selectedParty` | **Fixed, verified.** Come from `accessmanagement.LoadUserDetails` (Profile cached, Register, Access Management), unmasked, nulls left out, members in .NET order. Byte-equal to the capture except for the `+` escape (section 2). Verified for users 30001 and 30002. |
| 2 | `orgName`, `orgLogoUrl` | **Fixed, verified.** `internal/api/orgdata.go` reads `https://altinncdn.no/orgs/altinn-orgs.json` like `AltinnCdnClient` (24 h cache, last good answer on a failed refresh, only the app's org decoded). |
| 3 | `applicationmetadata` serialisation | **Fixed, verified byte for byte** (REST body with nulls, and the global-data copy without). `appfiles.Metadata` writes the `Application` + `ApplicationMetadata` members in declaration order, `dataTypes[]` / `appLogic` / `onEntry` / `partyTypesAllowed` as typed objects with their defaults (`disallowUserCreate`, `disallowUserDelete`, `enabledFileAnalysers: []`, ...), `externalApiIds: []` (set by the runtime, as `AppMetadata.cs` does), `taskIds` and `enablePdfCreation` only when set. Unknown top-level members follow, sorted by name. |
| 4 | Content types | **Fixed, verified.** `footer`, `layouts`, `layoutsettings`, `jsonschema`: `text/plain; charset=utf-8`. |
| 5 | Misses | **Fixed, verified.** Controller-level 404 (`xsdschema`, `options`, texts): `application/problem+json` with `type`, `title`, `status`, `traceId` (no `detail`). A route that does not exist: **empty** 404 (not problem+json: that is what the capture of `GET /api/v1/nope` shows); wrong method: empty 405 with `Allow: GET`. Static-file misses: empty 404. Invalid `checkOrgApp`: the validation problem with `errors`. Member order of every problem body is .NET's. |
| 6 | `Pragma: no-cache` | **Fixed, verified.** Only on the index action (antiforgery writes it), also on its redirects. |
| 7 | `altinnNugetVersion` | **`"9.0.0.0"`.** See open question 1. |
| - | `Request-Context: appId=` | Fixed, verified (every response). |
| - | `X-XSS-Protection` header case | Written as .NET writes it (Go canonicalises to `X-Xss-Protection`). |
| - | XSRF cookies | **Fixed, verified.** `AS-XSRF-TOKEN`: `Path=/; HttpOnly; SameSite=Strict`; `XSRF-TOKEN`: `Path=/`, no SameSite. |
| - | keepAlive cookie | Found while diffing: .NET sets `path=/`; the Go cookie had none. Fixed, verified. |
| - | CSRF vs unknown routes | The antiforgery check is an MVC filter in .NET, so a POST to a method that is not allowed gives 405, not the 400 antiforgery error. Fixed, verified. |
| - | `platformFrontendSettings` member order | `postalCodesUrl, altinnLogoUrl, helpCircleIllustrationUrl, logoutUrl, ...` (declaration order of the .NET class). |
| - | global data member order | `applicationMetadata, footer, ui, frontendSettings, availableLanguages, returnUrl, userProfile, selectedParty, textResources, orgName, orgLogoUrl, platformFrontendSettings`, and the member order inside `ui` and `textResources`. |
| - | `platformFrontendSettings.arbeidsflateInboxUrl` | Not a code bug: the Go example is started without `PlatformFrontendSettings__ArbeidsflateInboxUrl` (`scripts/run-example.sh`, not edited here). |
| - | `selectedParty.name`, `ssn`, `partyUuid`, `person` | Fixed with item 1 (the Register party, not the token name). |

### Party selection and failures (HomeController / BootstrapGlobalService)

`handleIndex` follows `HomeController.Index` and `GetPartySelectionRedirect`. The redirect decisions were compared with
the .NET app for the cookies `AltinnPartyId=999`, `abc`, two different values and another existing party: all
`302 /{org}/{app}/party-selection/403` on both. The other branches are unit tested (`TestIndexPartySelection`).

| Situation | .NET | Go |
|---|---|---|
| anonymous, app not stateless-anonymous | 302 login, empty body | same (`goto` is percent-encoded with upper-case hex, .NET lower-case) |
| user on `/party-selection/..`, `/instance/..` | no redirect | same |
| profile or selected party cannot be loaded (`AuthenticationContextException`), selected party unusable or not representable, no party may instantiate | 302 `.../party-selection/403` | same |
| exactly one party to instantiate for | page | same |
| more than one party | `promptForParty` always -> `/party-selection/explained`; never -> page; else profile `doNotPromptForParty` -> page; else `explained` | same |
| authorized parties unreadable (`CanRepresent == null`) on a route that skips the redirect | exception -> 500 | 500 problem |
| profile load fails on such a route | 500 | 500 |
| org list (CDN) unreachable and nothing cached | exception -> 500 | 500 |
| organisation or service owner token | `selectedParty` = Register party of the org number, no `userProfile` | same (Register `LookupParty`) |
| platform client missing (tests only) | n/a | 501 problem |

System users have no principal kind in `internal/auth` yet, so they are not handled (no `selectedParty`).

## 2. Remaining diff against .NET (same user, same platform)

After the work, `GET` of every app-file endpoint, a 404, a 405, keepAlive and three index routes were diffed (body,
status, content type, headers). Everything is identical except:

```
index (3 routes): bundle URLs, app id/title                        setup (AppFrontendAssetBaseUrl, app name)
                  arbeidsflateInboxUrl                             env of the Go example (see above)
                  "+4799530001"  (.NET)  vs  "+4799530001"    same JS string; .NET's JavaScriptEncoder
                                                                   escapes + ' and non-ASCII, Go escapes < > & only
jsonschema/skjema: "$id": ".../ttd/go-form-app/App/models/..."     the file itself names the app
keepAlive cookie:  domain=..; path=/; secure; samesite=lax; httponly   vs  Path=/; Domain=..; HttpOnly; Secure; SameSite=Lax
                                                                   same attributes, other order and case
index cookie:      path=/; samesite=strict; httponly               vs  Path=/; HttpOnly; SameSite=Strict   (same)
testData.json:     ETag + Last-Modified                            Go: Last-Modified only (http.ServeFileFS)
```

Deliberately different (not fixed):

* `GET api/jsonschema/{unknown}`: .NET throws `FileNotFoundException` -> 500 text. Go answers 404 problem+json.
* Other methods on a path that is not a route (for example `POST /{org}/{app}/foo`): .NET 404; Go 405, because of the catch-all `GET /{org}/{app}/{path...}` that serves `wwwroot`.
* `traceId` in problem bodies is random; the runtime has no tracing yet.
* `ui.folders` order is by folder name (.NET: directory enumeration order); unknown properties inside `dataTypes`, `appLogic`, `onEntry` are dropped, as the typed .NET model does.
* `onEntry` defaults to `{"show":"new-instance"}` as `AppMetadata.cs` does (the frontend reads `onEntry.show` unguarded).

## 3. Config reference (`internal/config`)

| Env var | Field | Default | Used by |
|---|---|---|---|
| `PlatformSettings__ApiStorageEndpoint` | `Platform.Storage` | `http://local.altinn.cloud:8000/storage/api/v1/` | Storage client |
| `PlatformSettings__ApiRegisterEndpoint` | `Platform.Register` | `.../register/api/v1/` | Register client |
| `PlatformSettings__ApiProfileEndpoint` | `Platform.Profile` | `.../profile/api/v1/` | Profile client |
| `PlatformSettings__ApiAuthenticationEndpoint` | `Platform.Authentication` | `.../authentication/api/v1/` | login redirect, keepAlive |
| `PlatformSettings__ApiAuthorizationEndpoint` | `Platform.Authorization` | `.../authorization/api/v1/` | not used (the runtime never calls the PDP) |
| `PlatformSettings__ApiAccessManagementEndpoint` | `Platform.AccessManagement` | `.../accessmanagement/api/v1/` | authorized parties (**new**) |
| `PlatformSettings__ApiWorkflowEngineEndpoint` | `Platform.WorkflowEngine` | empty | M3, not used yet (**new**) |
| `PlatformSettings__SubscriptionKey` | `Platform.SubscriptionKey` | empty (header omitted) | Storage, Register, Profile, Access Management (**new**) |
| `AccessTokenSettings__AccessTokenSigningCertificateFullPath` | `AccessToken.SigningCertificateFullPath` | empty | PlatformAccessToken for Register and Profile (**new**) |
| `AccessTokenSettings__AccessTokenSigningKeysFolder`, `AccessTokenSettings__AccessTokenSigningCertificateFileName` | `AccessToken.SigningKeysFolder`, `SigningCertificateFileName` | `accesstoken/`, `accesstokencredentials.pfx` | used when the full path is empty: `<parent of cwd>/<folder>/<file>` (**new**) |
| `AccessTokenSettings__TokenLifetimeInSeconds` | `AccessToken.Lifetime` | 300 s | generator (**new**) |
| `AccessTokenSettings__ValidFromAdjustmentSeconds` | `AccessToken.ValidFromAdjustment` | -5 s | generator (**new**) |
| `CacheSettings__ProfileCacheLifetimeSeconds` | `Cache.ProfileCacheLifetime` | 540 s | `profile.NewCached` (**new**) |
| `APP_ORG_LIST_URL` (runtime specific, read in `app.New`) | | `https://altinncdn.no/orgs/altinn-orgs.json` | org name and logo; for networks without access to the CDN |
| `APP_FRONTEND_DIST` (M0) | | | frontend bundle directory |

The M0 variables (`AppSettings__*`, `GeneralSettings__*`, `FrontEndSettings__*`, `FeatureManagement__*`,
`PlatformFrontendSettings__*`, `Kestrel__EndPoints__Http__Url`, `ASPNETCORE_*`) are unchanged. Non-integer seconds fail
`config.FromEnv`, so `app.New` returns an error.

Platform access token: the generator is created when a certificate can be loaded (explicit path, or the default folder).
A configured but unusable certificate (encrypted PKCS #12, missing file) is logged as a warning and the header is left
out: under runtime version 9 the platform proxy adds it, and on localtest nothing checks it. Storage never gets the
header (no .NET Storage call sends it); Access Management neither.

## 4. Wiring in `app.New` and how to pass the hook registry

`app.New` builds, from the configuration: Storage (`storage.New`, user token from `auth.FromContext(ctx).Token`),
Register and Profile (`PlatformAccessToken` from the generator when there is one; Profile wrapped in `profile.NewCached`),
Access Management, and `api.NewCDNOrgs(files.Org(), $APP_ORG_LIST_URL)`, and puts them in `api.Deps`
(`Storage`, `Register`, `Profile`, `Parties`, and the new field `Orgs`). `internal/authorization` is not wired.

`Deps.Hooks` is filled from the unexported field `options.hooks` (type `api.DataHooks`) in the single line
`Hooks: o.hooks`. Integration, in package `app`:

```go
// 1. an Option of the hooks files sets the field directly; app.New needs no change
func WithX(...) Option { return func(o *options) { o.hooks = registry /* implements api.DataHooks */ } }
// 2. or call the unexported helper: withHooks(registry)(&o), before the api.New call
```

If the registry can only be built after all options ran, build it in `app.New` just before `api.New(api.Deps{...})` and
assign `o.hooks`.

Handlers that need the user's parties can reuse `(*Server).userDetails(r, p)` (a per-request lazy
`accessmanagement.LoadUserDetails(validateSelectedParty: true)` using the `AltinnPartyId` cookie and the app's
`partyTypesAllowed`); the global data and the party-selection redirect share one instance of it.

## 5. Notes for the integration step

* `internal/api/session_test.go` `TestStubsAnswer501Problem` now lists only the four routes still in `stubs.go`
  (`instances/create`, `validate`, `process/next`, `process/resume`); remove entries as the handlers replace them.
* `scripts/smoke-m0.sh`: `footer`, `layouts`, `layoutsettings`, `jsonschema` expect `text/plain`; the three M0 `501`
  checks (parties, active instances, `POST /instances`) now expect what the handlers answer today (200, 200, 400).
* Test helper `newEnv` (`internal/api/helpers_test.go`) takes `profile`, `register`, `parties`, `orgs`, `bare`; by
  default it serves a fixture user (1337, party 50002, who does not want to be prompted; a second party 777).
* An app without `partyTypesAllowed` now gives `party-selection/403` to logged-in users, because
  `FilterByAllowedPartyTypes(nil)` allows nobody, as in .NET. The helper `mapApp` includes it.
* `appfiles.Files.ApplicationMetadata` returns `*appfiles.Metadata` (marshals in .NET order; `Get(key)` returns a raw
  member). `Files.Text` returns `any`. `Files.DefaultDataType(folder)` is new. `appfiles.RuntimeVersion` is replaced by
  `appfiles.AltinnNugetVersion`.
* `writeProblem` adds `traceId`; tests of other handlers that compare a whole problem body must ignore it.

## 6. Open questions

1. **`altinnNugetVersion`.** .NET writes the version of its `Altinn.App.Core` assembly (`9.0.0.0` for 9.0.0-preview.15).
   Nothing in `src/App/frontend` (the name only appears in `types.ts` and test mocks) or in the 2026-11-20 bundle reads
   it, so there is no check to pass today. The Go runtime reports `9.0.0.0` because it claims v9 compatibility and older
   frontends could branch on it. Decide whether the Go runtime should report its own version.
2. **Org list failure.** Like .NET, a CDN outage with nothing cached fails every index page with 500. For air-gapped
   clusters `APP_ORG_LIST_URL` points at a mirror; should a value such as `none` mean "no org data"?
3. **Byte-exact JSON escaping** (`+` and friends). Only matters for byte comparisons with .NET; the frontend sees the
   same strings.
4. **System user tokens** are not handled by `internal/auth` and so not by the global data.
5. The CSRF key is still per process (M0 note).

## 7. Verification

```
$ gofmt -l internal/config internal/appfiles internal/api app        (no output)
$ go vet ./internal/config/ ./internal/appfiles/ ./internal/api/ ./app/
$ go test -count=1 ./internal/config/ ./internal/appfiles/ ./internal/api/ ./app/
ok  altinn.studio/app-lib-go/internal/config
ok  altinn.studio/app-lib-go/internal/appfiles
ok  altinn.studio/app-lib-go/internal/api
ok  altinn.studio/app-lib-go/app
$ scripts/smoke-m0.sh
SMOKE M0: PASS
```

Expected values in the new tests are copied from the capture: `internal/appfiles/testdata/dotnet-reference/` (metadata
input, REST and global-data output) and `internal/api/testdata/dotnet-reference/` (the platform answers for user 30001,
the `ttd` entry of the CDN list, and the `userProfile`, `selectedParty`, `orgName` that .NET wrote for them).
