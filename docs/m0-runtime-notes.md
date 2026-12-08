# M0 runtime notes

Milestone M0 of the Go app runtime: a binary that serves the app frontend and every endpoint that can be answered from
the app files, and answers `501` (RFC 7807, `milestone: "M1"`) for the routes that need instances. Verified against
`Altinn/altinn-studio` at `c2519eb667`. Paths below are relative to `src/App/backend/src/` unless they start with `FE/`
(`src/App/frontend/src/`). This file was written from `httptest` unit tests only. The run against the localtest stack came afterwards and is in
[`m0-result.md`](m0-result.md), which also records that the `501` routes now answer `401` without a valid token.
No .NET app was run, so the "shape" claims come from reading the code.

## Implemented

| Route (under `/{org}/{app}`) | Status | .NET source of truth |
|---|---|---|
| `GET /health` (root, not under org/app) | 200 `Healthy` | `Altinn.App.Api/Extensions/WebApplicationBuilderExtensions.cs` |
| `GET /`, `/instance-selection`, `/party-selection[/{code}]`, `/{int}`, `/instance/{p}/{g}[/{*rest}]` | index HTML; 302 to login when anonymous; sets `XSRF-TOKEN` + `AS-XSRF-TOKEN` | `Altinn.App.Api/Controllers/HomeController.cs`, `Altinn.App.Core/Internal/App/IndexPageGenerator.cs` |
| `GET /altinn-app-frontend/*` | static, from `app.WithFrontend` or `APP_FRONTEND_DIST` | `Altinn.App.Api/packaging/Altinn.App.Api.targets` |
| `GET /{any wwwroot file}` (incl. `testData.json`, `custom-css/`, `custom-js/`) | static | `UseStaticFiles` |
| `GET api/v1/applicationmetadata?checkOrgApp=` | 200 / 409 text | `Controllers/ApplicationMetadataController.cs`, `Core/Internal/App/AppMetadata.cs` |
| `GET api/v1/meta/authorizationpolicy`, `api/v1/meta/process` | 200 `text/xml`, 409, 404 | same controller |
| `GET api/v1/applicationlanguages` | 200 | `Core/Internal/Language/ApplicationLanguage.cs` |
| `GET api/v1/texts/{lang}` | 200, nb fallback, 400, 404 | `Controllers/TextsController.cs` |
| `GET api/v1/applicationsettings` | 200 (keys camel-cased) | `Controllers/ApplicationSettingsController.cs` |
| `GET api/v1/footer` | 200 / 204 | `Controllers/ResourceController.cs` |
| `GET api/jsonschema/{id}`, `api/xsdschema/{id}`, `api/validationconfig/{id}` | 200 / 404 / 204 | `ResourceController.cs`, `Core/Implementation/AppResourcesSI.cs` |
| `GET api/layouts/{folder}`, `api/layoutsettings/{folder}`, `api/layoutsets` | 200 / 204 / fixed 400 | same |
| `GET api/options/{id}` (static `options/<id>.json`) | 200 + empty `Altinn-DownstreamParameters`, 404 | `Controllers/OptionsController.cs`, `Core/Features/Options/AppOptionsFileHandler.cs`, `Core/Models/AppOption.cs` |
| `GET api/authentication/keepAlive` | calls platform `refresh`, re-issues cookie | `Controllers/AuthenticationController.cs`, `Core/Infrastructure/Clients/Authentication/AuthenticationClient.cs` |
| `PUT api/authentication/invalidatecookie` | expires cookie | same |

Cross-cutting: security headers on every response (`Api/Infrastructure/Middleware/SecurityHeadersMiddleware.cs`),
cookie/bearer JWT authentication, CSRF check for cookie-authenticated unsafe methods
(`Api/Infrastructure/Filters/ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter.cs`).

## Answers 501 (planned for M1)

`GET instances/{p}/{g}/enriched`, `POST instances`, `POST instances/create`, `GET instances/{p}/active`,
`GET instances/{p}/{g}/bootstrap-form/{folder}`, `GET .../data/{dataGuid}`, `PATCH .../data`, `GET .../validate`,
`PUT .../process/next`, `POST .../process/resume`, `GET api/v1/parties`, `PUT api/v1/parties/{id}`.
They need Storage, Register, Authorization or the workflow engine. Library code lists (`lib**...` options ids) answer
501 with milestone M3. With a selected party in the global data the frontend gets as far as `POST /instances` (501).

## Index page: what is real and what is a placeholder

The page is `IndexPageGenerator`'s output: bundle link/script from `{assetBase}`, `config/assets.json` tags,
`wwwroot/custom-css|js` tags, and an inline script setting `window.org`, `window.app`, `window.featureToggles` and
`window.altinnAppGlobalData` (all 12 properties; `returnUrl`, `orgName`, `orgLogoUrl` only when known).

| Property | M0 |
|---|---|
| `applicationMetadata`, `ui`, `footer`, `frontendSettings`, `platformFrontendSettings`, `availableLanguages`, `textResources`, `returnUrl` | real, from files/config |
| `userProfile` | placeholder from token claims (`userId`, `userName`, `partyId`, `userType: 1`, empty preferences). .NET: Profile `GET users/{id}` |
| `selectedParty` | placeholder: `AltinnPartyId` cookie or the token's own party, `partyTypeName: 1`, `ssn: null`, no validation that the user may represent it. .NET: `Authenticated.User.LoadDetails` (Register + Authorization) |
| `orgName`, `orgLogoUrl` | omitted. .NET reads `https://altinncdn.no/orgs/altinn-orgs.json` (`Core/Internal/AltinnCdn/AltinnCdnClient.cs`) |
| party-selection redirects (`/party-selection/403`, `/explained`) | not done (`HomeController.GetPartySelectionRedirect`); needs parties and profile |
| user language from profile when choosing texts | skipped, falls to `nb` |

`</script>` inside text resources is safe: the JSON is `json.Marshal`ed (escapes `<`, `>`, `&`, U+2028) and passed to
`html/template` as `template.JS`; there is a test.

## Frontend bundle

.NET v9 ships the bundle inside the `Altinn.App.Api` NuGet package (`Altinn.App.Api.csproj:8,63`: `src/App/frontend/dist`
packed as static web assets at `/{org}/{app}/altinn-app-frontend/`), so backend and bundle are version-locked. The page
links `{base}/altinn-app-frontend.{css,js}` where `{base}` is, in order:
1. `?frontendVersion=<v>` -> `https://altinn.studio/designer/app-dist/<v>` (Development and Staging only);
2. `AppSettings__AppFrontendAssetBaseUrl` (.NET: Development only; here any environment, because it is explicit);
3. the app's own `/{org}/{app}/altinn-app-frontend`, served from `app.WithFrontend(fsys, root)` or the directory in
   `APP_FRONTEND_DIST`. Without either, that path answers 404 naming these options.

A built bundle is at `~/.nuget/packages/altinn.app.api/9.0.0-preview.15/build/Altinn.App.Api/altinn-app-frontend/`
(also `src/App/frontend/dist` after `yarn build`). The CDN `altinncdn.no/toolkits/altinn-app-frontend/4/` is v4 and does
not understand `altinnAppGlobalData`.

## XSRF

.NET: ASP.NET antiforgery cookie `AS-XSRF-TOKEN` plus request token in script-readable cookie `XSRF-TOKEN`, echoed by the
frontend as `X-XSRF-TOKEN` (`ServiceCollectionExtensions.cs:589-602`, `FE: src/common/ts/http-client/src/xsrfToken.ts`). The index
page issues both, also when it redirects. Go: same names; cookie token is 32 random bytes, request token is
`HMAC-SHA256(processKey, cookieToken || user)`. Checked on unsafe methods when the runtime cookie is present, unless
`AppSettings__DisableCsrfCheck`; bearer clients and `invalidatecookie`, `PUT parties/{id}`, `validateInstantiation` are
exempt. Limitation: the HMAC key is per process; M1 must read it from shared secrets for more than one replica.

## Corrections to the research reports

1. **No `ui/layout-sets.json` in v9.** `AppFilesLoader.cs` scans `ui/Settings.json`, `ui/footer.json` and
   `ui/<folder>/Settings.json` + `layouts/*.json`; folder names equal task ids and `defaultDataType` is in the folder's
   `Settings.json`. `GetLayoutSets` throws "obsolete"; `/api/layoutsets` always 400. The localtest sample app still
   has the file; it is ignored (so is its `views/Home/Index.cshtml`; see open questions).
2. Report 01 (section 1.8): `GET api/v1/meta/authorizationpolicy` and `meta/process` are not unconditional: they return
   409 when the URL's org/app differ from the metadata id, and 404 when the file is missing
   (`ApplicationMetadataController.cs:60-110`).
3. Report 01 (section 4/1.1): the index route is `{pageName:int}`, not any `{pageKey}`; unknown one-segment paths are
   static-file lookups. `applicationsettings` keys are camel-cased, but `frontendSettings` in the global data is not.
4. Report 01 section 3.9: the app metadata endpoint's `Cache-Control` could not be checked without running .NET. Go sends
   `public,max-age=60` (assumes `[ResponseCache]` replaces the middleware's value).
5. The front door provisions from `api/v1/applicationmetadata?checkOrgApp=false`, `api/v1/meta/authorizationpolicy`,
   `api/v1/applicationlanguages`, `api/v1/texts/{lang}` and `testData.json` (from `wwwroot`), per
   `localtest/Provisioning/RunningAppSource.cs`; none of the research reports lists `testData.json` or
   `applicationlanguages` as required.
6. `applicationlanguages` returns the `language` value found inside each `resource.xx.json`, not the file name
   (`ApplicationLanguage.cs`); only files named `resource.<two lower case letters>.json` count.
7. Report 04 says token skew is 10 s (JwtCookieHandler overrides the app's zero skew). Kept at 10 s; the runbook says zero.
   Not verified against the handler source, which is in `altinn-auth`.
8. The `.NET` index page uses the Razor view `views/Home/Index.cshtml` when the app has one (pre-v9 apps, like the
   localtest sample). The Go runtime never does; it always renders the v9 page.

## Known deviations from the .NET JSON

- Key order differs (Go sorts map keys); numbers and dates in app metadata are passed through as written, so dates are
  not re-formatted; nested objects such as `dataTypes[]` are passed through, so their defaults (`null` properties) are not
  added. The metadata endpoint writes unset top-level `Application` properties as `null`, the global data omits them.
- `ui` folders keep only the known `LayoutSettings`/`Pages` properties; global settings have the `GlobalPageSettings` defaults.
- `/api/layouts`, `/api/layoutsettings`, `/api/jsonschema`, `/api/v1/footer`, `/api/validationconfig` return a string from
  `Ok(string)` in .NET; its content type depends on MVC negotiation (`text/plain` or a JSON-quoted string). Go returns the
  JSON itself as `application/json`, which is what a client wants. Comments and trailing commas are removed.
- `api/jsonschema/{unknown}` is a 404 problem; .NET throws `FileNotFoundException` (500).
- JSON is UTF-8, .NET escapes non-ASCII as `\uXXXX`. Redirect `goto` uses uppercase percent-encoding.

## Configuration reference

Read from the environment, .NET names, case-insensitive:

| Variable | Default | Use |
|---|---|---|
| `Kestrel__EndPoints__Http__Url`, else first of `ASPNETCORE_URLS` | `:5005` | listen address (`0.0.0.0`, `*`, `+` mean all interfaces) |
| `ASPNETCORE_ENVIRONMENT` | `Production` | `Development`: text logs, http login redirect, `frontendVersion` (also `Staging`) |
| `AppSettings__OpenIdWellKnownEndpoint` | localtest authentication `.../openid/` | issuer whose JWKS validates tokens |
| `AppSettings__RuntimeCookieName` | `AltinnStudioRuntime` | JWT cookie (`.ALTINNTOKEN` is also read) |
| `AppSettings__AppOidcProvider`, `AppSettings__DisableCsrfCheck`, `AppSettings__AppFrontendAssetBaseUrl` | empty / false / empty | see above |
| `GeneralSettings__HostName` | `local.altinn.cloud` | cookie domain, returnUrl check |
| `GeneralSettings__AltinnPartyCookieName` | `AltinnPartyId` | selected party cookie |
| `GeneralSettings__ExternalAppBaseUrl` | - | not read (nothing uses it) |
| `PlatformSettings__Api{Storage,Register,Profile,Authentication}Endpoint` (`...Authorization...` is no longer read: the runtime never calls the PDP) | `http://local.altinn.cloud:8000/<svc>/api/v1/` | only Authentication is called in M0 |
| `PlatformFrontendSettings__*` (14 keys) | CDN defaults for the three URLs | `platformFrontendSettings` in global data |
| `FrontEndSettings__*`, `FeatureManagement__*` | empty | `frontendSettings`, `featureToggles` |
| `APP_FRONTEND_DIST` | unset | directory with the frontend bundle (Go runtime specific) |

Not read (deferred): `ALTINN_RUNTIME_DIRECTORY` JSON files (runtime-config, app-secrets, provisioned-secrets),
`OTEL_*` (no OpenTelemetry in this spike), subscription key, access-token settings, workflow engine endpoint.
Org and app come from the metadata `id`, not from environment variables.

## Open questions

- Is `Cache-Control` on application metadata `public,max-age=60` in a real .NET response? Capture one.
- The exact content type and quoting of the `Ok(string)` endpoints above.
- Token skew: 10 s or zero (see correction 7)?
- Should apps with a legacy `views/Home/Index.cshtml` get a warning at startup? Not done.
- `selectedParty`/`userProfile` placeholders: is it better to call Profile and Register in M0 so the frontend shows
  real names? Two small GETs, but party validation needs Authorization.
- `Run` serves plain HTTP; TLS is the front door's job. `HEAD` works through `GET` routes.
- The auth validator holds a mutex while it refetches keys (rate limited to once per 10 s).
