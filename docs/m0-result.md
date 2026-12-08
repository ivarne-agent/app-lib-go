# M0 result

Run 2026-12-08, `m0-spike` worktree, localtest stack in minimal mode already up (`/health` -> 200). Only what was run is claimed.

## Commands

```sh
go build ./... && scripts/run-example.sh     # builds scripts/.run/form-app, starts it in examples/form-app/App, registers it
curl -s http://local.altinn.cloud:8000/localtest/api/apps
scripts/smoke-m0.sh                           # 49 checks, last line "SMOKE M0: PASS"
playwright-cli open --browser=chromium http://local.altinn.cloud:8000/ttd/go-form-app/   # anonymous -> picker -> "Log in" -> app
playwright-cli requests --static ; playwright-cli console ; playwright-cli screenshot
scripts/stop-example.sh                       # DELETE registration (204), process stopped; /localtest/api/apps -> []
gofmt -l . ; go vet ./... ; go test ./... ; shellcheck scripts/*.sh   # all clean
```

`examples/form-app/main.go` is `app.New(app.WithFiles(os.DirFS("."), "."))` + `a.Run(ctx)`, working directory `App/`.
The runtime reads the .NET env names and `APP_FRONTEND_DIST`; `run-example.sh` already exported those, only the unused
`APP_DIR/APP_ORG/APP_NAME` exports were removed.

## Registration and what the front door fetched

`PUT .../localtest/api/apps/ttd/go-form-app` -> 200, `provisioning.state "succeeded"`, `textCount 2, hasPolicy true,
hasTestData true`. `GET /localtest/api/apps` lists it as `succeeded`. App log (in order, all 200):
`api/v1/applicationmetadata`, `api/v1/meta/authorizationpolicy`, `testData.json`, `api/v1/applicationlanguages`,
`api/v1/texts/en`, `api/v1/texts/nb` (same order as the runbook's section 2.2).

## What works

| URL (under `/ttd/go-form-app`) | Status | Notes |
|---|---|---|
| `/` (anonymous) | 302 | `Location: .../authentication/api/v1/authentication?goto=...`, sets XSRF cookies |
| `/` (cookie or bearer) | 200 text/html | v9 page, `altinnAppGlobalData`, bundle links |
| `/instance-selection` | 200 text/html | |
| `/altinn-app-frontend/altinn-app-frontend.js` / `.css` | 200 text/javascript / text/css | from `APP_FRONTEND_DIST` |
| `/api/v1/applicationmetadata`, `texts/nb`, `applicationlanguages`, `applicationsettings`, `footer` | 200 application/json | |
| `/api/v1/meta/authorizationpolicy`, `meta/process` | 200 text/xml | |
| `/api/layouts/Task_1`, `layoutsettings/Task_1` | 200 application/json | |
| `/api/jsonschema/skjema` | 200 application/json | after renaming the model file (bug 1) |
| `/api/jsonschema/nope` | 404 problem+json | |
| `/api/validationconfig/skjema` | 204 | |
| `/api/layoutsets` | 400 | v9 behaviour |
| `/testData.json` | 200 | wwwroot |
| `/api/authentication/keepAlive` | 200 | cookie, calls platform `refresh` |
| `/api/v1/parties`, `/instances/530001/active`, `POST /instances` | 501 problem+json, `"milestone":"M1"` | deliberate |
| any 501 route anonymous / garbage bearer | 401 | bug 2 |

Each row was checked both with the token as cookie `AltinnStudioRuntime` and as bearer, except keepAlive (cookie only).
A real browser login through the picker produced the same 200 index page.

## Browser result (first failing request)

The browser run got as far as intended: login picker -> redirect back -> index HTML (200) -> bundle css and js (200) ->
frontend booted with no JS exception and rendered the Altinn skeleton page. The first non-2xx is request 12:
`POST /ttd/go-form-app/instances?instanceOwnerPartyId=530001&language=nb` -> **501** (instantiation, `onEntry: new-instance`).
Then `GET /api/v1/parties?allowedtoinstantiatefilter=true` -> 501, repeated in a tight loop (about 150 requests per second,
1128 requests in the first ~40 s, never stopping while the tab was open). Screenshot `docs/m0-evidence/frontend-stuck-at-501.png`, requests in
`docs/m0-evidence/network.md`. The page never leaves the loading skeleton. The loop is the frontend's reaction to a failed
parties query (query client has `retry: false`, something re-mounts and refetches); I did not investigate further. With a real
parties implementation it should not occur, but M1 should check that a genuine 4xx/5xx does not trigger the same storm.

Note: the frontend fetched **no** app-file endpoint on its own (layouts, layoutsettings, jsonschema, texts, options): with
v9 it takes the data from `altinnAppGlobalData` and loads form resources only after an instance exists
(`bootstrap-form`, M1). So "fetches its app-file resources" is covered by curl only, not by the browser.

## Bugs fixed

| # | Symptom | Cause | Fix |
|---|---|---|---|
| 1 | `GET api/jsonschema/skjema` -> 404 | example model file was `models/model.schema.json`; the lookup is `models/<dataTypeId>.schema.json` and the data type id is `skjema` | renamed to `examples/form-app/App/models/skjema.schema.json` (example bug, not runtime) |
| 2 | Anonymous call (or garbage token) to a 501 route answered 501 | stub handlers did not check authentication; the .NET controllers are `[Authorize]` and answer 401 | `internal/api/stubs.go` returns 401 problem when anonymous; test `TestStubsRequireAuthentication` in `internal/api/session_test.go` |
| 3 | scripts exported `APP_DIR`, `APP_ORG`, `APP_NAME` that nothing reads | | removed from `scripts/run-example.sh` |

No runtime bug was found between the Go output and the frontend before the first 501: `altinnAppGlobalData` shape, XSRF cookies,
content types and front-door routing/Host all worked on the first run.

## Measured

- Startup to first `/health` 200: 7-11 ms (three runs, includes spawning curl); from start to registration in `run-example.sh`: whole script 0.48 s with a cached build.
- RSS: 17 MB idle, 21 MB (peak `VmHWM`) after 200 requests; binary 14 MB. With the browser looping, RSS was 17 MB (`ps`, 47 s after start).

## Frontend bundle compatibility (step 5)

The dist in `scripts/.run/frontend-dist` is copied from a worktree whose HEAD is 2026-11-20 (`5448f68c8c`); `main` at `c2519eb667`
changed `src/App/frontend` last on 2026-12-04. Evidence that it is compatible enough: it reads `window.altinnAppGlobalData`
(6 matches in the bundle), uses the same endpoints (`/api/v1/parties?allowedtoinstantiatefilter=true`, `/instances`,
bootstrap-form, `/api/v1/texts/{lang}`), and booted with no console error but the deliberate 501s. Nothing showed an incompatibility, so
I did not build today's frontend (not attempted; no yarn install in this session). Differences in the two weeks between bundle and
source were not diffed.

## Remaining known gaps in M0

- `userProfile` and `selectedParty` in the global data are placeholders from token claims (`name` is `GunnarSkjema`, user name, not the party name).
- No `orgName`/`orgLogoUrl`, no party-selection redirects, no profile language.
- Everything in the 501 list (instances, data, process, parties); options with library refs (M3).
- Frontend hammering of parties after a failure (see above).

## Docs that turned out wrong or incomplete

- Runbook sections 6 and 10: the example model must be named `skjema.schema.json` (data type id), not `model.schema.json`; the runbook still lists `models/model.schema.json`.
- Runbook section 2.3 unverified Host header: the app's redirects and `goto` use the configured `local.altinn.cloud:8000`, which worked; I did not log the Host of proxied requests.
- Runbook 3 says `run-example.sh` exports `APP_DIR`, `APP_ORG`, `APP_NAME` "to adapt to main.go": none are read by the runtime.
- Runtime notes: "nothing was run against the localtest stack" is now outdated; and the 501 stubs did not require auth.

## Not verified

- Any browser rendering past the first 501 (instance, form, layout, options, validation); frontend use of the app-file endpoints in a browser.
- A build of today's frontend; a frontend/backend diff for the two weeks between dist and `c2519eb667`.
- Real values of Host/X-Forwarded headers on proxied requests; the token-skew question (10 s vs 0).
- Behaviour under a second replica; `Cache-Control` equality with .NET; Storage calls with the platform access token.
- shellcheck and go checks cover only the files in this worktree; stale `scripts/.run/` contents (log, frontend-dist copy) are gitignored.
