# Review B: `internal/api`, `internal/appfiles`, `internal/config`, `internal/auth`

Reviewed: frozen checkout `app-lib-go-review` at commit 8825386. Paths are relative to the module root. `go vet` and
`go test` pass for the four packages. "Confirmed" means a throwaway test under the review scratch directory showed the
behaviour; nothing in the checkout was changed.

## Summary

1. Mostly careful code: the core design holds (Storage read with the user's token first, app id checked, html/template + `json.Marshal` for the index page, static files from in-memory maps or `fs.FS`), but one confirmed CSRF bypass makes every mutating route forgeable for browsers that carry `.ALTINNTOKEN`.
2. Five more security findings, four confirmed: path party not compared with the fetched instance, `javascript:` return URLs accepted, JWKS refetch amplification while the IdP fails, `disallowUserInstantiation` bypassed by `ASPNETCORE_ENVIRONMENT=production`; plus binary data served inline with the stored content type.
3. Biggest structural debt: the application metadata and data type model exist in five shapes over four files, the BPMN is parsed twice with different rules, and `appfiles` re-parses per request what its package doc promises to validate at startup.
4. The hook seam (`api.DataHooks`) cannot carry what the hooks package produces, so any hook that touches a second element turns into a 500 (and a deleted instance at instantiation); `fillNulls` is applied consistently but in five call sites that each re-fetch the schema.
5. `taskId` is still read in `internal/api/instances_model.go` and emitted by `internal/appfiles/metadata.go`; full list in B12.

Counts: 7 security, 4 bug, 6 design, 6 smell, 1 tests (24 findings).

## Findings

### B1 security: the CSRF check is skipped for a browser authenticated by the `.ALTINNTOKEN` cookie (confirmed)

- `internal/api/api.go:182-185`, `internal/auth/middleware.go:14-24`, `internal/auth/principal.go:51-52`
- `auth.TokenFromRequest` authenticates from the bearer header, then `.ALTINNTOKEN`, then the runtime cookie. `csrfCheck`
  decides whether to check by looking only for the runtime cookie (`s.cfg.RuntimeCookieName`). A request carrying only
  `.ALTINNTOKEN` is authenticated by cookie and never CSRF-checked. `Principal.FromCookie` exists for exactly this
  decision and is never read.
- Confirmed: `PATCH /instances/530001/{guid}/data` with only `.ALTINNTOKEN` and no `X-XSRF-TOKEN` answers 200 and stores
  the patch; `POST /instances` answers 201. The same requests with the runtime cookie answer 400. `.ALTINNTOKEN` is the
  portal's cookie on the parent domain, and apps on `*.apps.altinn.no` are same-site with every other `altinn.no`
  subdomain, so SameSite does not help.
- Change: in `csrfCheck`, replace the cookie lookup with
  `p, ok := authFrom(r); if !ok || !p.FromCookie { next.ServeHTTP(w, r); return }`. An invalid cookie token leaves the
  request anonymous and the handler answers 401, so nothing is lost. Add the `.ALTINNTOKEN` case to `TestCSRF` and run
  it over every mutating route (B24). Small.

### B2 security: the `partyId` of the URL is never compared with the instance Storage returns (from reading)

- `internal/api/instances_common.go:91-110`, `internal/api/instances.go:308`, `internal/api/data.go:250,274`
- Storage's `GET instances/{partyId}/{guid}` looks the instance up by GUID only and authorizes against
  `instance.InstanceOwner.PartyId` (read in `altinn-storage` `InstancesController.Get` and
  `AuthorizationService.cs:185`). `loadInstance` checks the app id but not that `in.ID` equals the `{partyId}/{guid}` of
  the URL. Consequences: `GET /instances/{anyParty}/{guidX}/enriched` returns instance X with the Register party of
  `{anyParty}` as `instanceOwner.party` (name, SSN or org number), looked up with the caller's token. For users Register
  probably refuses parties they cannot represent; for organisation and service owner tokens it probably does not
  (neither verified). `handleGetData` then calls Storage with `ref.id()` (the URL) while `readFormData` uses `in.ID`
  (Storage's), so one request mixes two ids.
- `storagetest.Fake.GetInstance` keys by the full id (`internal/platform/storage/storagetest/fake.go:121-133`), so the
  tests cannot see this.
- Change: in `loadInstance`, answer 404 "Instance Not Found" unless `strings.EqualFold(in.ID, ref.id())`; use
  `in.InstanceOwner.PartyID` for the Register lookup in `handleEnriched`; let `instanceRef.id()` return `Inst.ID` after
  the read. Make the fake look instances up by GUID like Storage and add a mismatch case to `TestInstanceReadErrors`.
  Small.

### B3 security: `returnUrl` accepts any scheme, including `javascript:` (confirmed)

- `internal/api/globaldata.go:364-385`
- `validateReturnURL` checks only that the host ends with `GeneralSettings__HostName`.
  `javascript://local.altinn.cloud/%0aalert(document.domain)` (base64 in `?returnUrl=`) passes and is written into
  `window.altinnAppGlobalData.returnUrl` (confirmed). If the frontend uses it as a link or `location` target (not
  verified in `app-frontend`), that is script execution on the app origin. .NET's `ReturnUrlService` may have the same
  gap (not verified).
- Change: also require `u.Scheme == "https"`, plus `"http"` when `cfg.IsDevelopment()`. Add the case to
  `TestIndexReturnUrl`. Small.

### B4 security: unknown `kid`s refetch the JWKS on every request while the issuer fails, under a global lock (confirmed)

- `internal/auth/validator.go:277-296,313-333`
- The rate limit compares with `fetchedAt`, which only a successful fetch sets. When the issuer is down or slow, every
  token with an unknown `kid` (anyone can send one, to any route, since the middleware validates every token it sees)
  triggers one or two outbound requests. Confirmed: 50 bogus tokens at the same instant with the IdP answering 503
  gave 50 JWKS requests. The fetch runs with the attacker's request context (cancelling the request aborts it and
  leaves the limiter open) while `v.mu` is held, so all token validation in the process queues behind a fetch with a
  10 s timeout. `TestBogusKidsDoNotHammerTheIssuer` covers only the success path.
- Change: keep `lastAttempt` next to `fetchedAt` and set it before fetching; fetch with
  `context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)`; let only one goroutine fetch while the others
  wait for it or use the old set (a `sync.Mutex`-guarded "in flight" channel, or `golang.org/x/sync/singleflight` if a
  dependency is acceptable). B8 has the same pattern. Small.

### B5 security: `disallowUserInstantiation` is bypassed when `ASPNETCORE_ENVIRONMENT` is not spelled `Production` (confirmed)

- `internal/api/instances.go:72`
- `s.cfg.Environment == "Production"` is case-sensitive, while `config.IsDevelopment` and .NET use case-insensitive
  names. Confirmed: with `disallowUserInstantiation: true`, a user's `POST /instances` answers 403 under `Production`
  and 201 under `production`. The same line tests `p.Org == ""` where every other handler uses `p.Kind`.
- Change: add `func (c Config) IsProduction() bool` (EqualFold) to `internal/config/config.go` and use it; test
  `p.Kind != auth.KindServiceOwner`. Also decide whether the rule should depend on the environment at all (the notes
  say .NET does; not re-checked). Small.

### B6 security: binary data elements are served inline with the content type stored in Storage (from reading)

- `internal/api/data.go:249-263`
- `Content-Disposition: attachment` is only set when the element has a filename; otherwise the body goes out with
  `c.ContentType` as stored. A `text/html` or `image/svg+xml` element without a filename, created by one party
  (through another app, Storage directly, or attachment upload once it exists), runs as script on the app origin
  for every user who opens it, including the service owner's case workers. `nosniff` does not help when the type
  itself is active. .NET's `File(...)` has the same behaviour without a filename (from memory).
- Change: always send `Content-Disposition: attachment` (with the filename when there is one) and
  `Content-Security-Policy: sandbox` on binary data responses. Small.

### B7 security (low): profiles fetched with one user's token are cached for everyone (from reading, cross-reference)

- `internal/api/instances.go:403-418` with `profile.NewCached` (`internal/platform/profile/profile.go:250-266`, other
  reviewer's package)
- `displayName` asks Profile for the profile of whoever is in `lastChangedBy`, with the caller's token. The cache is
  keyed by user id only, so a profile read under one caller's authorization is later served to any request without
  Profile being asked. Only `Party.Name` leaves the app here, and .NET's cache is keyed the same way, but it is the
  "user data cached across users" case design/authorization.md warns about.
- Change: none needed in `api` if the platform reviewer keys the cache by (user id, caller); otherwise document why
  names are acceptable. Small.

### B8 bug: the org list is refetched on every index page while the CDN fails after the TTL (confirmed)

- `internal/api/orgdata.go:63-83`
- After the 24 h TTL, a failing fetch returns `lastGood` but leaves `fetchedAt` unchanged, so the next request fetches
  again. Confirmed: CDN down after expiry, 20 page loads made 20 fetches. Each fetch holds `c.mu` with a 10 s client
  timeout and the request context, so all index pages queue behind one another: an outage of altinncdn.no becomes an
  outage of the app.
- Change: on failure set `fetchedAt` so the next attempt waits (for example one minute), fetch with a detached
  context and timeout, and do not hold the lock during the fetch. Extract the refresh rule shared with B4 into one
  small type, for example `internal/refresh.Value[T]` with `Get(ctx) (T, error)`, `TTL`, `RetryAfterFailure`, used by
  `auth.Validator`, `cdnOrgs` and `profile.Cached`. Small for the fix, medium for the shared type.

### B9 bug: the hook seam loses whatever hooks do beyond editing the documents they were given (from reading)

- `internal/api/hooks.go:12-47`, `internal/api/instances.go:205-243`, `internal/api/data.go:91-136`,
  `app/hooks_run.go:13-37`
- `api.DataHooks` returns only `error`. Package `app` computes a `DataOutcome` (added, removed, loaded-and-changed
  elements) and, because the interface cannot carry it, returns `ErrOutcomeNotSupported`. So a task hook that sets a
  field in a second data element, or adds one, makes `PATCH` answer 500, and makes `POST /instances` answer 500 and
  hard-delete the new instance. The documents the api's `dataLoader` caches for hooks are never saved either.
- `createInitialData` duplicates `saveChanges`: it compares against `stored[i]` and skips anything past
  `len(stored)`. The comment on `Instantiated` says it runs "before they are saved", but `autoCreateForTask` has
  already created the elements in Storage.
- `app` imports `internal/api` only for `DataWork`, `ChangedData` and `DataLoader`, so the public package depends on
  the HTTP package.
- `dataLoader.docs` is a plain map; a hook that loads from two goroutines races.
- Change: let the seam return the outcome,
  `DataWritten(ctx, DataWork) (HookResult, error)` with `HookResult{Changed []ChangedData; Added []AddedData; Removed []string}`,
  and make `saveChanges(ctx, in, work, result)` the one writer (create, replace, delete). In `createInitialData`,
  build `ChangedData{Previous: doc.Clone()}` for each created element and call `saveChanges` instead of the loop at
  `instances.go:225-237`. Move the seam types to a small package both sides import (`internal/hookapi`), not
  `internal/api`. Medium.

### B10 bug: `PATCH` ignores `Locked`, and an ended instance gets the wrong conflict (from reading)

- `internal/api/data.go:392-396,519-535`, `internal/api/instances_model.go:66-69`
- `writable()` treats a locked element of a data type without `taskIds` as read-only, and `bootstrap-form` reports
  `writable: false` for it, but `mutationProblem` never looks at `el.Locked`, so the patch is applied and only Storage
  can stop it (not verified that it does). An instance whose process has ended has no current task, so it gets
  "Instance Not In A Task" before the archived/deleted check can answer "Instance Not Active".
- Change: pass the element to `mutationProblem(in, dt, el)` and answer 409 when `!dt.writable(in, el)`; run the
  status checks before the current-task check. Small.

### B11 bug: two BPMN readers with different rules (from reading)

- `internal/api/instances_model.go:161-264`, `app/hooks_startup.go:34-56`
- `parseProcess` reads only `<task>` elements and reaches the first task by following the first outgoing flow through
  anything in between, gateways included. `app.taskIDs` accepts `task` and every `*Task` element. So `a.Task("x")` for a
  `userTask` passes the startup check, but `taskPermissions`, `handleEnriched` (`processTasks`) and instantiation never
  see that task, and a gateway right after the start event silently picks the first flow in file order.
- Change: one reader, see duplication cluster 2. Fail at startup when the path from the start event to the first task
  passes a gateway, until gateways are evaluated. Small to medium.

### B12 design: `taskId` is still read and still a field (confirmed by search)

The owner's decision: only `taskIds` binds a data type to tasks; `taskId` must not be read and must not exist as a
field in the Go data type model. Every place it appears in the module (research reports excluded):

| Place | What | Change |
|---|---|---|
| `internal/api/instances_model.go:30-32` | `dataType.TaskID string \`json:"taskId"\`` with a comment calling it the owner's decision | delete the field and comment |
| `internal/api/instances_model.go:35-45` | `autoCreatedIn` falls back to `TaskID` when `taskIds` is empty | `return d.isForm() && d.autoCreate() && d.boundTo(taskID)` |
| `internal/api/instances.go:251,257-261` | doc comment of `autoCreateForTask` describes the fallback | rewrite: `taskIds` only, as `IsBoundToTask` |
| `internal/api/instances_autocreate_test.go:21-22,36-46` | `form(id, auto, taskIDs, taskID)` helper; cases "taskId is the fallback" (42) and "taskIds win over taskId" (43) | drop the parameter and both cases; add "taskId alone binds nothing" via JSON metadata |
| `internal/appfiles/metadata.go:106` | `p("taskId")` in `dataTypeProps`: the served metadata always has `"taskId": null` (REST) or the file's value | keep only if byte-equality with .NET is still wanted (the .NET model has the property); otherwise remove and update the reference test. This is serialization, not a model field, so it is a decision, not a must |
| `internal/appfiles/testdata/dotnet-reference/applicationmetadata.rest.json:1` | .NET's captured output contains `"taskId":null` | goes with the previous row |
| `internal/testdata/App/config/applicationmetadata.json:6-7` | the M0 fixture binds both data types with `taskId` only, so in v9 they are bound to no task | change to `"taskIds": ["Task_1"]` |
| `internal/api/index_test.go:319` | `TestIndexStatelessAnonymous` fixture uses `"taskId":"Task_1"` | change to `taskIds` |
| `design/hooks.md:67` | "A data type belongs to a task through `taskId`" | `taskIds` |
| `docs/m1-handlers-notes.md:64,66,71` | describe the fallback as the owner's decision | update to the new decision |
| `docs/m0-localtest-runbook.md:170` | mentions v8 `taskId` as history | fine as is |

Not affected: `TaskID` fields that carry the current task of a request (`internal/api/hooks.go:25`, `app/hooks.go:39,60`,
`internal/platform/storage/storagetest/contract.go:20`). Small.

### B13 design: every instance handler repeats the same preamble, and the app model is a lazily built global (from reading)

- `internal/api/data.go:217-243,335-391`, `internal/api/bootstrap.go:17-39`, `internal/api/instances.go:51-70,287-306`,
  `internal/api/instances_model.go:92-130`
- Each handler does `needAuth`, a nil check of its clients, `loadInstance`, then `s.model()` with its own 500 branch
  and log message. `appModels` is a package-level `sync.Map` keyed by `*appfiles.Files`: never freed, shared between
  tests, and built on first request, so a broken `process.bpmn` or schema shows up as a 500 at run time.
  `buildAppModel` marshals the whole metadata to JSON and unmarshals it again to get three fields.
- Change: build the model once in `api.New` and return its error (as `appfiles.Load` does); keep it in
  `Server.model`. Add one helper,
  `func (s *Server) instanceRequest(w http.ResponseWriter, r *http.Request, needs ...client) (*instanceReq, bool)`
  returning `{Principal, Inst}` after auth, client check and `loadInstance`, and use it in the five handlers. Medium.

### B14 design: the application metadata and data type are modelled five times, and re-serialized per request (from reading)

- Models: `internal/appfiles/metadata.go:93-119` (property lists), `internal/appfiles/documents.go:37-44`
  (`applicationProperties`, a second list of the same top-level names), `internal/api/instances_model.go:23-33`
  (`dataType`), `internal/api/index.go:294-303` (`dataTypeLogic`), `app/hooks_startup.go:15-26` (anonymous struct).
  `partyTypesAllowed` is decoded in `internal/api/globaldata.go:171-181` and again in `instances_model.go:114`;
  `onEntry` and `promptForParty` ad hoc in `index.go:157-158,254-259`.
- Per request: `ApplicationMetadata(nil, false)` builds the whole ordered document and `.Get` marshals it again, in
  `partyTypesAllowed`, `onEntryShow` (called up to three times per index page through `isStateless`,
  `statelessDataType`, `anonymousStateless`), `statelessDataType` and `partySelectionRedirect`.
- Change: in `appfiles`, decode once in `Load` into typed fields and expose
  `func (f *Files) DataTypes() []DataType`, `func (f *Files) DataType(id string) (DataType, bool)`,
  `PartyTypesAllowed() *PartyTypesAllowed`, `OnEntryShow() string`, `PromptForParty() string`,
  `DisallowUserInstantiation() bool`, with `type DataType struct{ ID string; TaskIDs []string; AppLogic *AppLogic }`
  and `type AppLogic struct{ ClassRef string; AutoCreate, AllowAnonymousOnStateless bool }`. Put `isForm`,
  `boundTo`, `conflictsWith`, `writable` on `appfiles.DataType`. Derive both property lists in metadata.go and
  documents.go from one table. `accessmanagement` takes `appfiles.PartyTypesAllowed` (or a plain struct it defines
  and `appfiles` returns). Medium.

### B15 design: `appfiles` validates lazily what its package doc says it validates at startup (from reading)

- `internal/appfiles/files.go:3-5` against `internal/appfiles/documents.go:78-120,158-191,204-252,308-320`
- `Options`, `Text`, `UIConfiguration` and `DefaultDataType` parse their file on every call and report errors at
  request time: a bad option file is a 500 on every `api/options/{id}` (`internal/api/resources.go:178-182`), a
  `Settings.json` that is not an object fails every index page.
- Change: parse in `Load` into `options map[string][]AppOption`, `texts map[string]textResource`, a ready
  `uiConfiguration` and `defaultDataType` per folder, adding problems to `loader.errs`. The accessors then return
  values, not errors. Medium.

### B16 design: `fillNulls` is right in substance and wrong in place (from reading)

- `internal/api/data.go:28-89,171,452-457,469-476`, `internal/api/instances.go:227-229,272-275`
- Coverage is consistent: at creation, on every read (`readFormData`), after the patch and after the hooks. But it is
  called in five places, each fetching the schema again with the error dropped (`sc, _ := m.schema(...)`), although
  the document was parsed with `formdata.WithSchema` and already knows it. It is the wire shape of a stored .NET
  model, not HTTP logic.
- A related inconsistency: `saveChanges` adds row ids to `Current` and compares with `Previous`, which has none
  (`data.go:184-187`), so a no-op patch on a document with rows without stored ids still writes.
- Change: one place. Either `formdata` (other reviewer) gets `func (d *Document) FillNulls() error` using its own
  schema, or, smaller, `internal/api` gets a `formStore` with
  `load(ctx, in, el) (*formdata.Document, error)` (parse, fill) and `prepare(doc) []byte` (fill, row ids) used by
  read, patch, hooks, auto create and save. Initialize row ids on `Previous` too before comparing. Medium.

### B17 design: error mapping is inconsistent between handlers (from reading)

- `internal/api/instances_common.go:18-40` against `internal/api/problem.go:290-327`; `internal/api/data.go:325-327,507-515`;
  `internal/api/instances.go:113-122,176-180,268-275,308-313`; `internal/api/instances_common.go:68-69,105`
- `writeTitled` marshals `problem` itself, so every M1 error has no `traceId` while the M0 errors do. `badRequest`
  duplicates `writeValidationProblem`; `problemResult` is a third way to carry a problem; `extraProblemTypes` is a
  second type table. `hookError` ("an error from an app hook") also wraps schema and `fillNulls` failures. A Register
  failure is 404 with `err.Error()` (internal URL and status) in the body at instantiation and 502 in `enriched`. A
  Storage 404 is titled "Not Found" in `storageError` and "Instance Not Found" in `loadInstance`.
- Change: one writer, `func writeProblem(w http.ResponseWriter, p problem)`, with constructors
  `problemOf(status)`, `titled(status, title, detail)` and `validation(errors)`, all adding `traceId`; one
  `problemTypes` map. Rename `hookError` to `internalError`. Map Register errors with the same rule as `storageError`
  (`platformError(w, r, err, what)`), never echoing the error text. Small to medium.

### B18 smell: two loaders of the user's details (from reading)

- `internal/api/parties.go:20-51`, `internal/api/globaldata.go:148-168`
- Both collect the party cookies, resolve the selected party and call `LoadUserDetails`; they differ in the
  `validateSelectedParty` flag and take `partyTypesAllowed` from two different sources.
- Change: keep `userDetails(r, p, validateSelected bool) *lazyDetails` and make `partyDetails` call it and map the
  error. With B14, `partyTypesAllowed` has one source. Small.

### B19 smell: configuration read but unused, and read outside `config` (from reading)

- `internal/config/config.go:5,27,56,60,129,153,156,294`; `app/app.go:45,49,126-127,145`; `internal/api/resources.go:102`
- The package doc says "Only values the runtime uses are read", but `ExternalAppBaseURL`, `Platform.Authorization`
  (the runtime never calls the PDP) and `Platform.WorkflowEngine` are read and used nowhere. `APP_FRONTEND_DIST` and
  `APP_ORG_LIST_URL` are read with `os.Getenv` in `app`, so `config.FromEnv` is not the whole configuration.
  `config.camelCase` and `api.camel` are the same function.
- Change: drop the three unused fields (or mark them "reserved for M3" and fix the package doc); add
  `FrontendDist` and `OrgListURL` to `Config`; keep one `camelCase` in `config`. Small.

### B20 smell: CSRF exemptions match path substrings, and the route is resolved three times per request (from reading)

- `internal/api/csrf.go:344-353`, `internal/api/api.go:178,233,235`
- `csrfExempt` exempts every `PUT` whose path contains `/api/v1/parties/`. It is correct for today's routes, but the
  exemption is not tied to the route. `csrfCheck` and `emptyUnmatched` each call `mux.Handler(r)`, then
  `mux.ServeHTTP` matches again.
- Change: since `csrfCheck` already has the matched pattern, exempt by pattern:
  `var csrfExemptPatterns = map[string]bool{"PUT /{org}/{app}/api/v1/parties/{partyId}": true, ...}`. Small.

### B21 smell: `{org}/{app}` of the URL is not checked outside three endpoints (from reading)

- `internal/api/api.go:101-143`, `internal/api/resources.go:18-25,75-78`
- Every route answers for any `/{x}/{y}/...`. Harmless behind the front door, and `loadInstance` checks the app id,
  but `handleTexts` writes the URL's org and app into the text resource `id`, and `checkOrgApp` exists for only
  three endpoints.
- Change: build the text id from `s.files.Org()/App()`. Whether to answer 404 for a foreign org/app in one
  middleware is a compatibility decision (.NET does not). Small.

### B22 smell: comments that narrate milestones instead of explaining (from reading)

- `internal/api/stubs.go:5-6` ("M0 cannot answer: it needs Storage, the PDP, ..." contradicts the no-PDP decision);
  `stubs.go:15-18` (all four stubs say milestone "M1", which is what the client reads in the 501 body; validate is M2,
  process next and resume M3); `internal/api/instances_common.go:52-55` and `internal/api/index.go:117` (a missing
  client is a configuration error, reported as "planned for M1"); `internal/auth/principal.go:5` ("reduced to what M0
  needs"); `internal/api/csrf.go:24` ("M1 should take the key from the runtime secrets", now past M1);
  `internal/api/instances_model.go:18-20`; `internal/appfiles/documents.go:132` ("as before the files were served
  from memory").
- Change: say what is missing and why, without the milestone ("validation is not implemented: the 501 tells the
  frontend"); correct the stub milestones; report a nil client as "not configured". The "M1 ASSUMPTION" block in
  `instances_permissions.go:19-27` explains why and can stay. Small.

### B23 smell: dead code (from reading)

- `internal/api/instances_wire.go:321-333`: after `link += "/" + in.ID` the `HasSuffix` branch can never be taken; the
  comment names the function `appBaseLink`.
- `internal/api/instances_common.go:112-113`: `httpStatus` only renames `httpx.StatusOf`.
- `internal/auth/principal.go:51-52`: `FromCookie` is set and never read (use it, B1).
- `internal/api/instances_permissions.go:40`: the error result is always nil (unparam), and `handleEnriched` maps it
  through `storageError` (`instances.go:314-318`). Acceptable as the planned seam, but then say so on the function.
- `internal/appfiles/documents.go:149-153`: `HasText` has no caller.
- Change: delete or use. Small.

### B24 tests: the security paths above are untested, and fixtures are duplicated (from reading)

- `internal/api/session_test.go:135-197`: `TestCSRF` exercises one stub route with the runtime cookie only. Missing:
  `.ALTINNTOKEN`, and a table over every mutating route (`POST instances`, `PATCH data`, the stubs) asserting 400
  without the header and success with it.
- The fake Storage looks instances up by full id (B2), so no test can catch a party mismatch; no test for a
  `returnUrl` scheme (B3); the JWKS tests cover the success path only (B4); no test for `disallowUserInstantiation`
  outside `Production` (B5); none for `Locked` in PATCH (B10).
- Duplicated harnesses: `newEnv`/`env.token`/`env.do` (`internal/api/helpers_test.go:79-201`) and
  `newM1Env`/`m1Env.token`/`m1Env.do` (`internal/api/instances_helpers_test.go:77-206`) each build a fake IdP,
  config and handler; a third fake IdP is in `internal/auth/authtest_test.go:19-85`. `strPtr`/`sp` and
  `jsonUnmarshal`/`decode` are pairs.
- Duplicated fixtures: `internal/api/testdata/m1/App` is `examples/form-app/App` without `wwwroot` (checked with
  `diff -r`); `internal/testdata/App` is a v8-shaped app (`taskId`, `application/xml`) used by the M0 tests.
- Implementation details: `TestAutoCreateForTask` (`internal/api/instances_autocreate_test.go:21-28,51-52`) builds
  `&Server{}` and an `appModel` literal with the anonymous `AppLogic` struct type spelled out, so it breaks on any
  change of the model; drive it from metadata JSON instead.
- Change: an `internal/auth/authtest` package (non-test file) exporting `NewIDP(t) *IDP` and
  `(*IDP).Token(claims) string`, used by `auth` and `api` tests; one `newEnv(t, opts)` in `api` with the M1 clients
  as options; point the M1 tests at `os.DirFS("../../examples/form-app")`; migrate `internal/testdata/App` to v9
  (`taskIds`). Medium.

## Duplication clusters

| # | What | Where | Proposed single home |
|---|---|---|---|
| 1 | Application metadata and data type model | `internal/appfiles/metadata.go:93-119`, `internal/appfiles/documents.go:37-44`, `internal/api/instances_model.go:23-130`, `internal/api/index.go:253-303`, `internal/api/globaldata.go:170-181`, `app/hooks_startup.go:15-26` | typed `appfiles.DataType`, `appfiles.AppLogic` and accessors on `*appfiles.Files`, decoded in `Load` (B14) |
| 2 | BPMN reading | `internal/api/instances_model.go:161-264` (`parseProcess`, `<task>` only), `app/hooks_startup.go:34-56` (`taskIDs`, any `*Task`) | `internal/bpmn`: `Parse([]byte) (*Definition, error)` with `StartEvent`, `Tasks []Task{ID, Name, Type, Actions}`, `Flows`, `Task(id)`, `FirstTask()`; `appfiles.Load` calls it and exposes `Files.ProcessDefinition()`; the M3 engine reuses it (B11) |
| 3 | Problem details writers | `internal/api/problem.go:208-327`, `internal/api/instances_common.go:18-40`, `internal/api/data.go:325-327,507-515` | one `problem` value and one writer in `problem.go` (B17) |
| 4 | Ordered JSON objects and null handling | `appfiles.orderedObject`/`marshalMembers`/`typedObject`/`dropNulls` (`metadata.go:43-69,121-146`, `documents.go:267-305`), `api.problem.MarshalJSON` (`problem.go:220-268`), `api.withoutNulls`/`copyValue` (`globaldata.go:222-298`), `instance.marshalExtra` (`instance/extra.go:46`) | `internal/jsonx`: `type Object []Member` with `MarshalJSON`, `WithoutNulls([]byte) ([]byte, error)`; `nonNil`/`nonNilStrings`/`nonNilBools` (`metadata.go:230`, `globaldata.go:300`, `index.go:210`) become one generic `nonNilMap` |
| 5 | Data element lookup | `internal/api/data.go:139-150` (`findElement`), `data.go:285-301` (`elementOr`), `data.go:405-412` (inline, case-insensitive), `internal/api/bootstrap.go:136-143` (`instanceElement`) | `func (i *Instance) DataElement(id string) (DataElement, bool)` in package `instance`, next to `DataElementsOfType` (other reviewer's package) |
| 6 | Instance handler preamble | `internal/api/data.go:217-243,335-391`, `bootstrap.go:17-39`, `instances.go:287-306` | `Server.instanceRequest` (B13) |
| 7 | User details loading | `internal/api/parties.go:20-51`, `internal/api/globaldata.go:148-168` | `Server.userDetails` (B18) |
| 8 | Cached remote value with refresh | `internal/auth/validator.go:277-333`, `internal/api/orgdata.go:43-83`, `internal/platform/profile/profile.go:250-266` | one refresh rule with retry-after-failure and a detached fetch (B4, B8) |
| 9 | Save of changed form data | `internal/api/data.go:177-214` (`saveChanges`), `internal/api/instances.go:224-237` | `saveChanges` only (B9) |
| 10 | GUID handling | `internal/api/instances_common.go:16` (`guidRe`), `internal/api/instances_helpers_test.go:279`, `internal/platform/storage/storagetest/fake.go:71` (`newGUID`); `instance.SplitID` (`instance/instance.go:59`) is not used by `loadInstance` | `instance.ParseID(partyID, guid string) (string, error)` used by `loadInstance`; one test helper |
| 11 | Token plumbing | Storage takes the token from the context (`app/app.go:213-222`), Register, Profile and Access Management take `p.Token` as an argument in every `api` call | pick one; the context is the safer default because no handler can forget it, and it matches "every Storage call carries the user's token" |
| 12 | Test harness and fixtures | `internal/api/helpers_test.go`, `internal/api/instances_helpers_test.go`, `internal/auth/authtest_test.go`, `internal/api/testdata/m1/App` (copy of `examples/form-app/App`) | `internal/auth/authtest`, one `newEnv`, the example app as fixture (B24) |
| 13 | camel-casing of configuration keys | `internal/config/config.go:294`, `internal/api/resources.go:102` | `config` (B19) |

## Good, and should stay

- The Storage-first rule is followed: every instance endpoint starts with `loadInstance` using the user's token, the
  app id is checked against the instance, and `internal/authorization` is not imported on the request path.
- One place decides the task flags (`taskPermissions`), clearly marked as the assumption to replace.
- The index page: `html/template` with the global data as `template.JS` from `json.Marshal` (escapes `<`, `>`, `&`,
  U+2028/2029), URL attributes sanitized by the template, and a test for `</script>`.
- `appfiles` keeps app files in maps keyed by name, so layouts by folder, schemas by id, options and texts cannot
  traverse paths; static files go through `fs.FS` with `path.Clean` and refuse directories; tests for encoded
  traversal exist.
- Token validation: asymmetric algorithms only, `exp` required, one signature only, key-set age bound, and a
  fail-closed Storage client when the context has no token.
- PATCH applies every patch to clones before writing anything, caps the body with `http.MaxBytesReader`, and maps
  `test` failures to 409 with `previousModel` like .NET.
- Byte-level comparison tests against captured .NET output (`internal/appfiles/testdata/dotnet-reference`,
  `internal/api/testdata/m1/captured`) are the right way to hold the wire contract.
- `appfiles.Load` collects every problem and reports them together.
