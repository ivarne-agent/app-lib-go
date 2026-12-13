# M0 localtest runbook: running a Go app against the local Altinn platform

Written 2026-12-08. Every claim is marked **[code]** (read in the source named), **[run]** (a command I ran on this machine) or **[unverified]**.
Platform repo (read-only for us): `/home/agent/code/localtest-research/localtest` (below `$LT`).

## 1. Bring the stack up

```sh
scripts/localtest-up.sh          # idempotent; no-op when http://local.altinn.cloud:8000/health answers
scripts/run-example.sh           # needs examples/form-app/main.go
scripts/stop-example.sh          # deregister + stop the Go process, stack stays up
```

What `localtest-up.sh` does **[run]**:

1. `make -C $LT/studioctl/src/cli dev-install` (37 s) builds the vendored studioctl, the only one with the `localtest-v2` runtime.
   `/home/agent/.local/bin/studioctl` (v0.1.0-preview.29) does **not** have it (`env up -r localtest-v2` is the vendored build's).
2. `ln -s $LT/studioctl/src/cli/build/dev-home ~/m0-home`. `STUDIOCTL_HOME` must be short (Unix socket path limit 107 chars) **[code]** `$LT/studioctl/README.md`.
3. `STUDIOCTL_HOME=~/m0-home ~/m0-home/bin/studioctl env up -r localtest-v2 --minimal` took **24 s** (images were already pulled; only the pull progress and starts).

Mode: **minimal** (`--minimal`): real Storage and workflow-engine on an ephemeral Postgres; Register, Profile, Authentication,
a permit-all PDP, Access Management, Events, Notifications and the PDF service are emulated inside the front door container (`$LT/localtest/Emulation/README.md`).
Everything is tmpfs: **each start is a clean slate, and an `env down`/`up` loses the registration** (the app must be registered again).
Do not use minimal mode for authorization questions: every decision is Permit.

Containers and memory **[run]** (`docker stats --no-stream`, 5 containers): postgres 220-260 MB, storage 180-205 MB, workflow-engine 135-175 MB,
otel-files 48-64 MB, localtest (front door) 35-38 MB: **about 680 MB in total**. `free -m` before/after: used 4967 to 5660 MB of 7949 MB (swap used 2.5 GB).
The memory is mostly taken by about 8 other `claude` processes (350-570 MB RSS each), which I did not touch. The default (full) group has 13 containers
and would be much larger; I did not try it.

Check **[run]**: `curl http://local.altinn.cloud:8000/health` -> `200 ok`; `curl .../localtest/api/apps` -> `[]`; `curl .../localtest/api/routes` lists the emulated services.
`local.altinn.cloud` and its subdomains (`pdf.`, `workflow-engine.`, `app-frontend.`, `af.`, `am.ui.`) already resolve to 127.0.0.1 here.

### 1.1 Full mode (added 2026-12-13, M4 S2) **[run]**

```sh
scripts/stack-mode.sh                       # minimal | full | down (from docker ps)
scripts/localtest-up.sh --full --switch     # minimal -> full: env down, then env up -r localtest-v2 (83 s, images pulled)
scripts/localtest-up.sh --switch            # full -> minimal
scripts/run-example.sh                      # always re-register after a switch: nothing survives it
```

- 13 containers: localtest (front door), postgres, storage, workflow-engine, pdf3, register, profile, authentication,
  authorization (the real PDP), access-management, resource-registry, events, notifications. `STUDIO_CA_BUNDLE` must be set
  (`/etc/ssl/certs/ca-certificates.crt` here), or pdf3's Chromium cannot reach the front door.
- Memory (`docker stats`, idle after the smoke runs): about **2.1 GB** for the 13 containers against **1.1 GB** for the
  five minimal ones (same session); `free -m` available went from 5182 to about 4300 MB. Evidence:
  `docs/m4-evidence/stack/before-minimal.txt`, `after-full.txt`. The switch needed no image pull this time
  (the eight `sha-ed6d018` images were present).
- What differs for a Go app (`docs/m4-full-stack-result.md`):
  - the real Authentication's JWKS is in standard base64 (dotnet-oddities A39); the Go validator accepts it since the
    full-stack run, before that every token was rejected silently;
  - the real PDP evaluates `policy.xml` with the level-3 obligation; level-2 tokens are refused (instantiate answers
    `{"RequiredAuthenticationLevel":"3"}`), and the service owner has no `delete`, so clean up as the instance owner;
  - roles come from the real Access Management, fed from the app's `wwwroot/testData.json` at registration
    (`GET register/api/localtest/apps` shows conflicts and warnings); every person also has `priv` on their own party (A41);
  - the real Register refuses `GET parties/{id}` for someone else's party (A42);
  - the real pdf3 renders the instance page as the service owner (`scripts/smoke-m4-pdf.sh`; about 0.5 s per PDF here);
  - Authentication's `exchange/maskinporten` works with localtest's fake Maskinporten (`scripts/smoke-m4-token.sh`;
    the fake does not check signatures).
- `scripts/smoke-m4-authz.sh` and `smoke-m4-token.sh` SKIP outside full mode; `smoke-m4-pdf.sh` checks the 602-byte stub
  in minimal mode and the rendered PDF in full mode. Every other script runs unchanged in both.
- Logs: `docker logs localtest-v2-pdf3`, `-authorization`, `-access-management`, `-register`; Access Management's
  tables are in the `authorizationdb` database (`docker exec localtest-v2-postgres psql -U postgres -d authorizationdb`,
  schema `dbo`, tables `assignment`, `entity`, `role`).
- `run-example.sh` knobs for full-mode tests: `APP_PDP_URL` (a dead PDP), `APP_HOSTNAME` (another host name, so the
  Maskinporten token source is chosen).

Stop the stack: `STUDIOCTL_HOME=~/m0-home ~/m0-home/bin/studioctl env down -r localtest-v2` (`env reset -r localtest-v2 --yes` also removes volumes).
Status/logs: `... env status -r localtest-v2`, `... env logs -r localtest-v2 -c localtest`.

## 2. Registration contract

### 2.1 The call

```sh
curl -X PUT http://local.altinn.cloud:8000/localtest/api/apps/ttd/go-form-app \
  -H 'Content-Type: application/json' -d '{"url":"http://host.docker.internal:5005"}'
```

- **Address form**: an `http(s)` origin without path or query; from inside the front door container the host is `host.docker.internal` (resolves to the host gateway, `10.89.1.1` here **[run]**).
  `http://127.0.0.1:5005` would be the front door container itself. The app must listen on `0.0.0.0`, not only on loopback.
  `org`/`app`: lower-case letters, digits, hyphens. Validation errors: `400` **[code]** `$LT/localtest/README.md` (section "Registering an app"), `$LT/localtest/Proxy/RoutesApi.cs:26`.
- **Success** **[run]**: `200` with `{org, app, url, registered, provisioning:{state:"succeeded", at, result:{textCount:2, hasPolicy:true, hasTestData:true, dialogporten:"Skipped"}, error:null}}`.
  It is synchronous: the response comes after the front door has fetched everything from the app and pushed it to the platform (0.3 s for the stub).
- **Failure**: the route is kept and the answer is `502` problem details naming the failing request; register again to retry **[code]**.
- **Idempotent**: a repeat provisions again, keeps `registered` **[run]**.
- `GET localtest/api/apps` lists routes with `provisioning.state` (`succeeded`/`failed`); `DELETE localtest/api/apps/ttd/go-form-app` -> `204` (also when absent); afterwards `GET /ttd/go-form-app/` is `404` **[run]**.
- Nothing else registers an app. studioctl-server auto-discovers only processes whose process name or command line contains `Altinn.App` or `Altinn.Application`
  (**[code]** `$LT/studioctl/src/cli/studioctl-server/Discovery/Process/ProcessDiscovery.cs`), probing `GET /org/app/api/v1/applicationmetadata?checkOrgApp=false`
  (`AppMetadataProbe.cs`) and deregistering when the process is gone. **Do not name the Go binary or its path with `Altinn.App`**, or studioctl-server will also register it (and
  expects the wildcard probe path above to answer with the app's metadata, `checkOrgApp=false` meaning "ignore the org/app in the route"). The scripts name the binary `form-app`.

### 2.2 What the front door fetches from the app during provisioning

Source: **[code]** `$LT/localtest/Provisioning/RunningAppSource.cs` (reads), `PlatformHttp.cs` (404 handling), `LocaltestProvisioner.cs` (pushes), `AppProvisioning.cs`
(HTTP client: 5 s connect timeout, 30 s timeout, no proxy). The order below is the order observed in the stub's log **[run]**.
Base `appRoot` = `{url}/{org}/{app}/`. All requests are `GET` without cookies or auth headers and **without User-Agent**.
Any response other than 2xx/404 fails the provisioning (404 = "the app has none").

| # | Path (under `/ttd/go-form-app/`) | Required | Content on success | What the front door does with it |
|---|---|---|---|---|
| 1 | `api/v1/applicationmetadata?checkOrgApp=false` | yes (404 -> 502 "returned no application metadata") | `200`, JSON, raw bytes of `config/applicationmetadata.json` (content type not checked) | POST (or PUT if it exists) to Storage `applications` as `application/json` with the Studio token. **Storage parses it**, so it must be valid application metadata. The `?checkOrgApp=false` flag must not make the Go handler 404. |
| 2 | `api/v1/meta/authorizationpolicy` | no (404 -> no policy pushed) | `200`, XML text, raw `config/authorization/policy.xml` | `[ORG]/[org]/[APP]/[app]` placeholders replaced (`PolicyPlaceholders.cs`), pushed to the PDP (emulated in minimal mode) |
| 3 | `testData.json` | no (404 -> no test users) | `200`, JSON, raw `wwwroot/testData.json` | Posted to the Register as test users (`PUT register/api/localtest/apps/{org}/{app}`); this is why the test user can log in. Format: `$LT/testdata/README.md` |
| 4 | `api/v1/applicationlanguages` | no (404 -> no texts) | `200`, JSON array of objects `[{"language":"nb"},{"language":"en"}]` (property `language`, case-insensitive) | one request per language below |
| 5 | `api/v1/texts/{lang}` for each language | no (404 -> skipped, not counted) | `200`, JSON, raw `config/texts/resource.{lang}.json` | POST/PUT to Storage `applications/ttd/go-form-app/texts[/{lang}]` |

`testData.json` is at `/ttd/go-form-app/testData.json`, i.e. the app serves `wwwroot` under `/{org}/{app}/` (the .NET app does through static files).
Not fetched during provisioning: the process file, layouts, the model schema, `/health`. The front door never polls the app afterwards **[code]** `$LT/README.md` ("No component fetches from the running app").

### 2.3 Routing

Everything under `http://local.altinn.cloud:8000/ttd/go-form-app/` is forwarded to the registered address, the path unchanged **[run]**
(stub index page returned through the front door; `/ttd/go-form-app/health` -> 200). Routes persist in `/data/app-routes.json` in the container only when the env var is set; in minimal mode `Proxy__AppRoutesFile=` is empty, so routes are in memory **[run]** (docker inspect).
The browser (Chromium) and the app host share the host header `local.altinn.cloud:8000`; the front door preserves it? **[unverified]** (the stub saw `Host: host.docker.internal:5005` for the provisioning fetches, which is the front door's own call, not a proxied one; I did not capture the Host on a proxied request).

### 2.4 What the .NET app serves besides this (health)

The .NET app has `/health` at the **root** (`app.UseHealthChecks("/health")`, **[code]** `Altinn.App.Api/Extensions/WebApplicationBuilderExtensions.cs:37`), not under `/{org}/{app}/`.
Nothing in the stack probes the app's health. `run-example.sh` accepts either `/{org}/{app}/health` or `/health` as ready; serve at least one of them.

## 3. Environment variables

Source: **[code]** `$LT/CONVENTIONS.md` section "What the app runner pushes", `studioctl/src/cli/internal/cmd/app/env.go`, `$LT/run-app.sh`; the values are what
`studioctl app env -p <app>` printed on this machine **[run]** (default origin `http://local.altinn.cloud:8000`). A Go app is not obliged to read the .NET names, but these are the names the stack uses.
`scripts/run-example.sh` exports the first block exactly; the app-specific ones in the second block are only conventions of the scripts.

| Variable | Value | Meaning |
|---|---|---|
| `ASPNETCORE_ENVIRONMENT` | `Development` | .NET only. In the .NET app Development also enables `AppSettings__AppFrontendAssetBaseUrl` and non-https OIDC metadata |
| `STUDIOCTL_APP_RUN` | `1` | marks a run started by studioctl |
| `Kestrel__EndPoints__Http__Url` | `http://0.0.0.0:5005` | listen address; the front door needs the app reachable from a container, so not loopback only |
| `AppSettings__OpenIdWellKnownEndpoint` | `http://local.altinn.cloud:8000/authentication/api/v1/openid/` | base of the OIDC discovery document (section 4); the .NET app appends `.well-known/openid-configuration` |
| `GeneralSettings__ExternalAppBaseUrl` | `http://local.altinn.cloud:8000/{org}/{app}/` (studioctl writes the literal placeholders; run-app.sh and the script fill them: `.../ttd/go-form-app/`) | the app's public URL |
| `GeneralSettings__HostName` | `local.altinn.cloud` | public host name (cookie domain) |
| `PlatformSettings__ApiStorageEndpoint` | `http://local.altinn.cloud:8000/storage/api/v1/` | Storage API (instances, data); the real Storage image |
| `PlatformSettings__ApiRegisterEndpoint` | `.../register/api/v1/` | Register (emulated in minimal mode) |
| `PlatformSettings__ApiProfileEndpoint` | `.../profile/api/v1/` | Profile (emulated) |
| `PlatformSettings__ApiAuthenticationEndpoint` | `.../authentication/api/v1/` | Authentication: login redirect `authentication?goto=...`, `refresh`, `logout`, `exchange/*` (emulated) |
| `PlatformSettings__ApiAuthorizationEndpoint` | `.../authorization/api/v1/` | PDP `decision` (emulated: always Permit) |
| `PlatformSettings__ApiEventsEndpoint` | `.../events/api/v1/` | Events (emulated) |
| `PlatformSettings__ApiNotificationEndpoint` | `.../notifications/api/v1/` | Notifications (emulated) |
| `PlatformSettings__ApiCorrespondenceEndpoint` | `.../correspondence/api/v1/` | not running in minimal mode |
| `PlatformSettings__ApiAccessManagementEndpoint` | `.../accessmanagement/api/v1/` | Access Management (emulated) |
| `PlatformSettings__ApiPdf2Endpoint` | `http://pdf.local.altinn.cloud:8000/pdf` | PDF service on its own host (emulated: always the same one-page PDF) |
| `PlatformSettings__ApiWorkflowEngineEndpoint` | `http://workflow-engine.local.altinn.cloud:8000/api/v1/` | real workflow engine (own host) |
| `PlatformFrontendSettings__ArbeidsflateInboxUrl` | `http://local.altinn.cloud:8000/` | inbox link target; without the arbeidsflate group the front door's start page |
| `PlatformFrontendSettings__LogoutUrl` | `http://local.altinn.cloud:8000/authentication/api/v1/logout` | the frontend's "log out" target |
| `AccessTokenSettings__AccessTokenSigningCertificateFullPath` | `/home/agent/m0-home/data/infra/localtest-v2/certs/localtest-accesstoken.pfx` | key the app signs **platform access tokens** with (password-less PFX; PEM copy: `$LT/certs/localtest-accesstoken.key.pem`). `run-example.sh` does **not** export the three `AccessTokenSettings__*` variables, add them when the Go app calls Storage (see below) |
| `AppSettings__RuntimeSecretsDirectory`, `RUNTIME_APP_SECRETS_DIR`, `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME`, `RUNTIME_APP_SECRETS_APPCODES_FILENAME` | `/home/agent/m0-home/apps/ttd/<app>/secrets`, `maskinporten-settings.json`, `app-codes.json` | secrets contract; a fake local Maskinporten client file; not needed for M0 |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://otel.local.altinn.cloud:4317` | telemetry; not needed |
| `AppSettings__AppFrontendAssetBaseUrl` | unset by default; with `studioctl run --dev-frontend` `http://app-frontend.local.altinn.cloud:8000` | where the .NET index page loads the frontend bundle from (Development only), see section 5 |

Platform access token: Storage's app endpoints require the header `PlatformAccessToken` (**[code]** `General.cs:41` in the app lib; `components/storage/.../PlatformAccessTokenAppHandler.cs`)
carrying a JWT signed with the test certificate (RS256, header `kid`/`x5t` = base64url SHA-1 of the DER certificate, claims `iss` = org, `urn:altinn:app` = app name).
`$LT/certs/mint-platform-access-token.sh ttd go-form-app` mints one with openssl (so the Go app can do the same with the PEM key). **[unverified]** against Storage: I did not call a Storage app endpoint with it.

The one variable that is not from the stack is `APP_FRONTEND_DIST`, the directory with the frontend bundle. The runtime takes org and app from the `id` in the application metadata, and `main.go` picks the app files (the process starts in `examples/form-app/App`).
The working directory of the process is the `App/` folder, like a .NET app. Also `PORT` (default 5005) and `PLATFORM` select the listen port and the front door origin for the scripts only.

## 4. Login and token validation

**[run]** unless marked.

- Test users: the front door's start page `http://local.altinn.cloud:8000/` is the test-user picker (`POST /Home/LogInTestUser`, form fields `UserSelect={userId}.{partyId}`, `AuthenticationLevel`).
  `POST /Home/LogInTestUser` with `UserSelect=30001.530001&AuthenticationLevel=3` answers `302 /` and sets cookies. The example's `testData.json` adds
  **Gunnar Skjema** (userId 30001, party 530001, role `priv`) and **Gro Tester** (30002, party 530002), visible in the picker after registration.
- For scripts: `GET /Home/GetTestUserToken/30001` (or `?userId=30001`) returns a raw user JWT (30-minute lifetime, level 2 by default, `authenticationLevel=3` query parameter possible) **[code]** `$LT/localtest/Home/HomeApi.cs:35`.
- An unauthenticated app request is redirected by the app to `{ApiAuthenticationEndpoint}authentication?goto={url-encoded app URL}`;
  that answers `302` to the fake ID-porten picker `/localtest/api/idporten/authorize?...` and, after the pick, back to `goto` with the cookies set.
- **Cookie the app reads**: `AltinnStudioRuntime` (HttpOnly, domain `local.altinn.cloud`, path `/`, value = the user JWT). Also set: `AltinnPartyId=<partyId>`, `AltinnPartyUuid`, `altinnsession`.
  The app also accepts `Authorization: Bearer <jwt>` **[code]** `Emulation/Authentication/Jwt.cs:102` (front door side) / `ServiceCollectionExtensions.cs:575` (app lib: `JwtCookieName = "AltinnStudioRuntime"`).
- **Issuer** (`iss` claim): `http://local.altinn.cloud:8000/authentication/api/v1/openid/` (trailing slash included).
- **OIDC discovery URL**: `http://local.altinn.cloud:8000/authentication/api/v1/openid/.well-known/openid-configuration` -> `jwks_uri`
  **`http://local.altinn.cloud:8000/authentication/api/v1/openid/.well-known/openid-configuration/jwks`** (RSA RS256, one key, `kid` `3062E8B4007A1022A1990592FC3E5F4FC0DEBE53`, the key of the shared test certificate).
  Both are reachable from the host through the front door; the key is stable across stack restarts (it is the shared certificate).
- The .NET app validates: signature against that JWKS, `RequireExpirationTime`, `ValidateLifetime` with **zero clock skew**, **no** issuer or audience validation **[code]** `ServiceCollectionExtensions.cs:562-577`. A Go runtime can do the same.
- Claims of the user token **[run]** (decoded): `sub`/`urn:altinn:party:uuid` (`urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001`), `urn:altinn:partyid` (number 530001), `urn:altinn:userid` (string "30001"), `urn:altinn:username`, `urn:altinn:authlevel` (number), `acr`, `amr:["TestID"]`, `scope`, `iss`, `jti`, `sid`, `auth_time`, `nbf`, `iat`, `exp`.
- The token reaches the front door under host `local.altinn.cloud`, so the cookie is sent to the app through the front door; calling the app on `127.0.0.1:5005` directly needs `Authorization: Bearer`.
- Frontend XSRF: the .NET `HomeController` sets the cookie `XSRF-TOKEN` (readable by JS), the frontend sends it back as header `X-XSRF-TOKEN`; antiforgery cookie name `AS-XSRF-TOKEN` **[code]** `ServiceCollectionExtensions.cs:AddAntiforgery`; **[unverified]** against this stack.

## 5. The frontend bundle

**[code]** `src/App/backend/src/Altinn.App.Core/Internal/App/IndexPageGenerator.cs`, `Altinn.App.Api/Controllers/HomeController.cs:122-139`, `Altinn.App.Api/Altinn.App.Api.csproj`, `packaging/Altinn.App.Api.targets`.

- The v9 index page (`<link rel="stylesheet" href="{base}/altinn-app-frontend.css">`, `<script src="{base}/altinn-app-frontend.js" crossorigin></script>`; before it `window.org`, `window.app`, `window.featureToggles`, `window.altinnAppGlobalData`) has
  `{base}` = **`/{org}/{app}/altinn-app-frontend`** by default, i.e. `/ttd/go-form-app/altinn-app-frontend/altinn-app-frontend.js` and `.css`, **same origin, served by the app itself**.
  The .NET app ships the bundle inside the `Altinn.App.Api` NuGet (`build/Altinn.App.Api/altinn-app-frontend/**`, exposed as static web assets under `/altinn-app-frontend/`) built from `src/App/frontend/dist` (`yarn build`).
  Only in `Development` and when `AppSettings__AppFrontendAssetBaseUrl` is set does `{base}` become that value (trailing slash trimmed); and `?frontendVersion=<v>` can point to `https://altinn.studio/designer/app-dist/<v>` in Development/Staging.
- **Under this stack**: the front door's `http://local.altinn.cloud:8000/app-frontend/` path serves a `/frontend` folder in the front door container, which is **empty** in the image I ran (`GET /app-frontend/index.js` -> 404 **[run]**;
  `$LT/frontend-dist/` is empty too). So the choice is: (a) the Go app serves the dist under `/{org}/{app}/altinn-app-frontend/` (recommended, nothing else needed), or (b) a dev server:
  serve the dist on host port 8080 with `Access-Control-Allow-Origin: *`, `PUT /localtest/api/routes/frontend-dev-server {"url":"http://host.docker.internal:8080"}`, and set the asset base to `http://app-frontend.local.altinn.cloud:8000` (**[code]** `$LT/README.md` "The frontend dev server"; **[unverified]**, not run).
- **No built dist exists in the main checkout** (`/home/agent/code/altinn-studio/src/App/frontend/dist` is missing, no `node_modules`). A built one from 2026-11-20 (older than main, 4.4 MB JS + 0.35 MB CSS + `schemas/`) exists in
  `/home/agent/code/.worktrees/mutator-instance-snapshot-diff/src/App/frontend/dist`; `run-example.sh` copies the newest such dist to `scripts/.run/frontend-dist` (gitignored) and passes it as `APP_FRONTEND_DIST`.
  A current build needs `cd src/App/frontend && yarn && yarn build` **[unverified]**. The bundle may be newer or older than the backend contract the Go runtime implements.
- `dist` contains `altinn-app-frontend.js`, `altinn-app-frontend.css` and `schemas/json/**` (the JSON schemas for layouts and metadata; the example's layout and metadata validate against them, see below).

## 6. The example app `examples/form-app/App`

v9 format, taken from `src/App/template/v9/src/App` **[code]**, which differs from the v8 sample (`$LT/aspire/samples/app/App`) like this:

- **No `ui/layout-sets.json` and no `ui/form/`.** v9 names the UI folder after the task id: `ui/Task_1/{Settings.json,layouts/*.json}`; the default data type is `defaultDataType` in `Settings.json`.
  The v9 API `GET api/layoutsets` answers 400 "Layout-sets no longer exist" (`ResourceController.cs:91-100`). The task asked for `layout-sets.json`; I left it out on purpose.
- Data type uses `taskIds: ["Task_1"]` (v8: `taskId`); `enablePdfCreation` is gone; `$schema` URLs point to `altinn.studio/designer/app-dist/9.0.0-preview.10/...`.
- The v9 template's `process.bpmn` has an extra PDF service task (`PdfTask_Task_1`) and a `ref-data-as-pdf` data type; I used the plain v8 process (Task_1 -> EndEvent_1) and no PDF data type to keep the spike small.
  Copy them from the template to test PDF.
- `policy.xml` is the v9 template's (role `priv`/`DAGL`, resource `app_[ORG]_[APP]`), the placeholders `[ORG]`/`[APP]` are replaced by the front door.

Files: `config/applicationmetadata.json` (data type `skjema`, `application/json`, `classRef` `Altinn.App.Models.skjema.skjema`, `autoCreate`, `maxCount`/`minCount` 1),
`config/process/process.bpmn`, `config/authorization/policy.xml`, `config/texts/resource.{nb,en}.json`, `ui/Task_1/Settings.json`, `ui/Task_1/layouts/Side1.json`, `ui/footer.json`, `models/skjema.schema.json`, `wwwroot/testData.json`.
Form: `navn` (required), `etternavn`, `alder` (integer), `harKommentar` (radio `ja`/`nei`), `kommentar` (TextArea, `hidden: ["notEquals", ["dataModel","harKommentar"], "ja"]`), repeating group `varer` (max 5; `navn` required, `antall` integer), a submit `Button`.
Model schema is JSON Schema with `info.rootNode: ""` (properties at the top level, like the repo's `multiple-datamodels-test` app); the frontend uses `rootNode` first and only otherwise `classRef` minus `Altinn.App.Models.` as a `$defs` key
(`src/App/frontend/src/utils/schemaUtils.ts:7-26`), so with `rootNode: ""` the `classRef` string is not used for lookup but is kept in the metadata as asked.

Validated **[run]**: every `*.json` parses; the two XML files parse; `Side1.json`, `Settings.json`, `footer.json` and `applicationmetadata.json` validate against the v9 JSON schemas in the 2026-11-20 dist
(`schemas/json/layout/*.schema.v1.json`, `.../application/application-metadata.schema.v1.json`; jsonschema Draft 7). Not validated: the expression, the model schema, texts.

## 7. Proven with a throwaway stub **[run]**

A 40-line Python HTTP server (deleted afterwards) served the five paths from section 2.2 on `0.0.0.0:5005`, plus `/health`, `/ttd/go-form-app/health` and a stub index page. Result:

- `PUT .../localtest/api/apps/ttd/go-form-app` -> `200`, state `succeeded`, `textCount 2`, `hasPolicy true`, `hasTestData true`. The stub log shows the exact request order of section 2.2 and `Host: host.docker.internal:5005`, no User-Agent.
- `GET /localtest/api/apps` listed the app as `succeeded`; `GET http://local.altinn.cloud:8000/ttd/go-form-app/` returned the stub index page (routed); `/ttd/go-form-app/health` through the front door `200`.
- `GET /storage/api/v1/applications/ttd/go-form-app` returned the pushed metadata (Storage parsed our `applicationmetadata.json`, `validFrom` added); `GET /Home/GetTestUserToken/30001` returned a token for the pushed user, the picker listed "Gunnar Skjema".
- `DELETE` -> `204`, `/localtest/api/apps` -> `[]`, `/ttd/go-form-app/` -> `404`.
- `scripts/run-example.sh` was run with `APP_CMD` set to the stub (build step skipped): start, ready wait, registration, a second run (stops the first process, registers again), then `stop-example.sh` twice. All succeeded.
  Without `APP_CMD` it stops at "main.go does not exist yet" (exit 1).

## 8. Problems hit

- The installed studioctl has no `localtest-v2` runtime: built the vendored one (`make dev-install`, 37 s). Its default home path is too long for the Unix socket: used the symlink `~/m0-home`.
- `scripts/run-example.sh`: `( cd d && nohup cmd & echo $! )` records the pid of the subshell, not the app, so the second run could not stop the first. Fixed with `( cd d && exec nohup cmd ) &`, `pid=$!`.
- A script piped into `tail` hangs when a background child keeps the pipe open; the final version redirects the child's stdin/stdout/stderr before the fork.
- Free memory is about 2 GB (`MemAvailable` 2.4 GB incl. cache); the five minimal containers fit with about 680 MB. Other agents' `claude` processes hold most of the RAM.

## 9. Changes in the localtest repository that a Go app might need

None found necessary. Notes:

- Minimal mode is not persistent: a stack restart empties Storage and the registrations; re-run `scripts/run-example.sh` (idempotent).
- The `/app-frontend/` built-bundle route has no content in this image (the `/frontend` folder is empty); upstream could mount a `frontend-dist` there, but option (a) in section 5 avoids it.
- If the Go binary's name or command line ever contains `Altinn.App`, studioctl-server will register/deregister it on its own (5 s poll); name it otherwise.

## 10. Not verified

- A real Go app: nothing from `main.go`; the scripts' build step (`go build -o scripts/.run/form-app ./examples/form-app`) is untested.
- A browser login and rendering the v9 frontend against the stack; the cookie/XSRF flow with the real frontend; that the Nov 20 bundle matches today's `main` backend contract.
- Calling Storage (instances, data) with a platform access token minted from the PEM key; the PDP/Authorization decision call; the workflow engine.
- Dev-server route (`frontend-dev-server`), `--with` groups, Dialogporten. (Full mode: run since 2026-12-13, section 1.1.)
- Host header the front door sends to the app on proxied requests (only the provisioning calls were observed).
- Memory numbers are a single sample after startup, not under load.
- `PUT /ttd/go-form-app` for a second app, or another org (`ttd` is a Studio org with a seeded service-owner entry; not checked for others).
