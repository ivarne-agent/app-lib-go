# Verification of review B (`internal/api`, `internal/appfiles`, `internal/config`, `internal/auth`)

Checked against the CURRENT tree (HEAD `a1ae51d`), not the reviewed commit `8825386`. Stance: refute first, accept on
own evidence. Repro tests were throwaway files in a scratch copy of the module (deleted afterwards); live checks ran
against the local stack with `ttd/go-form-app` (stopped afterwards). Line numbers below are current ones.

.NET source: `altinn-studio` `c2519eb667` (`src/App/backend`), `altinn-storage` `614192ce`, `altinn-auth`
(`JwtCookieHandler.cs`). Where the Go code mirrors a .NET weakness that is said so: a fix then deliberately deviates
from .NET.

## Summary

| id | reviewer | verdict | reason | fix size |
|---|---|---|---|---|
| B1 | security | confirmed | `.ALTINNTOKEN` request is cookie-authenticated and never CSRF-checked (handler test + curl); .NET has the same gap | small |
| B2 | security | confirmed | path party not compared; instance 530001 returned under path 530002 with Gro Tester as owner party (curl); Storage itself ignores the path party | small |
| B3 | security | confirmed | `javascript:`, `data:`, `ftp:` return URLs pass; .NET has the same gap; React 19 frontend blocks `javascript:` hrefs | small |
| B4 | security | confirmed | 50 bogus-kid tokens, IdP failing: 50 fetches, serialized by the lock (1.04 s); also known-kid path when the key set is stale | small |
| B5 | security | partly | case-sensitive `Production` confirmed (403 vs 201); the `Org` vs `Kind` remark is cosmetic (`Kind==ServiceOwner` iff `Org!=""`) | small |
| B6 | security | needs owner decision | confirmed (`text/html` without filename served inline), but identical to .NET and the fix changes inline PDF/image viewing | small |
| B7 | security (low) | needs owner decision | cache keyed by user id only, as in .NET; accurate but low; policy choice | small |
| B8 | bug | confirmed | 20 calls after TTL with CDN down: 20 fetches; 10 concurrent: serial under the lock (.NET also retries each call) | small |
| B9 | bug | already fixed | seam returns `DataOutcome`, one `saveWork` for instantiation and PATCH, `ErrOutcomeNotSupported` gone; two residuals (below) | none |
| B10 | bug | refuted | .NET `GetUpdateProblem` also ignores `Locked` and checks the task binding first; Storage enforces the lock with 409 (source read) | none |
| B11 | bug | confirmed | `userTask` first task: error; gateway after start: first flow wins; `app.taskIDs` accepts both (tests) | small interim, medium full |
| B12 | design | partly | binding and model field already removed; pass-through `taskId` is real .NET output (keep); two residuals: `design/hooks.md:67`, M0 fixture | small |
| B13 | design | confirmed | global `sync.Map`, lazy build, 7 call sites with own 500 branch | medium |
| B14 | design | confirmed | five models, `ApplicationMetadata(nil,false)` re-built and re-marshalled per request in 5 places | medium |
| B15 | design | confirmed | bad option file: `Load` OK, `GET api/options/bad` 500; package doc says validated at startup (.NET also parses per request) | medium (or doc fix) |
| B16 | design | partly | `fillNulls` in 5 places with dropped schema errors: confirmed; "no-op patch writes" is parity with .NET and self-healing | medium |
| B17 | design | partly | three problem writers and `hookError` naming confirmed; missing `traceId` on titled problems not shown to differ from .NET; error echo is parity | small–medium |
| B18 | smell | confirmed | two loaders differ only in flag and `partyTypesAllowed` source | small |
| B19 | smell | confirmed | 3 config fields read and unused, 2 `os.Getenv` in `app`, `camel` duplicate | small |
| B20 | smell | confirmed | `%2F`-encoded segment exempts a PUT from CSRF (501 vs 400, test); harmless today because handlers validate the segment | small |
| B21 | smell | confirmed | text resource id built from URL org/app; same as .NET; optional | small |
| B22 | smell | confirmed | stub milestones wrong in the 501 body, PDP mention, "planned for M1" | small |
| B23 | smell | confirmed | all five items present | small |
| B24 | tests | confirmed | all gaps reproduced; fixture duplicate has already drifted (4 files differ) | medium |

Counts (24): confirmed 16 (B1, B2, B3, B4, B8, B11, B13, B14, B15, B18, B19, B20, B21, B22, B23, B24), partly 4 (B5, B12, B16, B17),
already fixed 1 (B9), refuted 1 (B10), needs owner decision 2 (B6, B7).

## B1 CSRF skipped for `.ALTINNTOKEN`: confirmed

- Current: `internal/api/api.go:175-195` (`csrfCheck` looks only at `s.cfg.RuntimeCookieName`), `internal/auth/middleware.go:14-24`
  (token order bearer, `.ALTINNTOKEN`, runtime cookie), `internal/auth/principal.go:51-52` (`FromCookie`, set, read only by a test).
- Handler test (reviewer's, run unchanged): `PATCH .../data` with `.ALTINNTOKEN` only, no header: 200, stored value
  `"navn":"pwned"`; same with the runtime cookie: 400; `POST /instances` with `.ALTINNTOKEN`: 201.
- curl against the running example: `POST /instances` runtime cookie, no XSRF: 400; with `Cookie: .ALTINNTOKEN=<jwt>`: 201;
  `PATCH .../data` with `.ALTINNTOKEN`, no XSRF: 200 (value stored); bearer: 200 (correct, bearer is not CSRF-able).
- .NET: `JwtCookieHandler.HandleAuthenticateAsync` (altinn-auth `JwtCookie/JwtCookieHandler.cs:93-100`) reads bearer, then
  `.ALTINNTOKEN`, then `JwtCookieName` (`AltinnStudioRuntime`). `ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter.ShouldValidate`
  looks only at `Request.Cookies["AltinnStudioRuntime"]` (`General.RuntimeCookieName`). So .NET has the same gap: Go
  mirrors it exactly. The fix is therefore a deliberate hardening, not a parity fix.
- Impact: needs a browser that holds `.ALTINNTOKEN` for the app host. I found nothing in altinn-auth that sets that cookie
  (it is the legacy name; the Altinn 3 flow sets `AltinnStudioRuntime`), so exploitability in the real platform is not
  established. If such a cookie exists, any cross-site form POST to `/instances` or the PATCH body works (JSON patch needs a
  fetch with credentials and CORS preflight handling; the app sends no CORS headers, so POST `/instances` with no body is the
  realistic one). Low to medium; the fix is cheap.
- Reviewer's change (`p.FromCookie`) is correct and small. Slightly better: keep today's trigger and add the second cookie
  (`either cookie present`), because then bearer + cookie requests from a browser stay checked as in .NET; export the cookie
  name constant from `auth`. Either breaks nothing: the frontend always sends the XSRF pair after the index page.
  Size small. Add the `.ALTINNTOKEN` case to `TestCSRF` (`internal/api/session_test.go:135`).

## B2 path party not compared with the instance: confirmed

- Current: `internal/api/instances_common.go:91-110` (`loadInstance` checks only `AppID`), `internal/api/instances.go:302`
  (`GetParty(ref.PartyID)`), `internal/api/data.go:339` (`GetData(ref.id()...)` uses the URL id while `readFormData` uses `in.ID`).
- Storage source: `altinn-storage` `InstancesController.Get(int instanceOwnerPartyId, Guid instanceGuid)` calls
  `_instanceRepository.GetOne(instanceGuid, ...)` (GUID only; the party parameter is unused, the doc comment calls it
  "unnecessary") and authorizes `AuthorizeEnrichedInstanceAction(instance, "read")` against the stored instance owner.
  So the claim "Storage looks up by GUID only" holds.
- Empirical (instance created by user 30001, party 530001, through the app; token of 30001 unless stated):

  | request | status | what came back |
  |---|---|---|
  | app `GET .../instances/530001/{guid}/enriched` | 200 | `id 530001/{guid}`, owner party 530001 Gunnar Skjema |
  | app, path `530002` | 200 | `id 530001/{guid}`, `instanceOwner.partyId` 530001 but `instanceOwner.party` = 530002 Gro Tester |
  | app, path `530003`, `1`, `999999` | 502 | Register has no such party (instance read had succeeded) |
  | Storage direct, path 530001, 530002, 530003, 1, 999999 | 200 each | the same instance 530001/{guid} every time |
  | app `GET .../instances/530002/{guid}/data/{el}` and `/530003/` | 200 | the form data of the 530001 instance |
  | Storage direct `GET .../data/{el}` path 530002 | 200 | same |
  | app, token of 30002, path 530001 and 530002 | 200 | instance of 530001, party shown 530001 / 530002 |

- What this proves: the runtime accepts any path party and attaches a Register lookup of that party to the response;
  Storage ignores the path party. What it does not prove: the stack's PDP permits everything, so the 30002 read of 30001's
  instance succeeding says nothing about a real environment, where Storage's PDP call (real owner party) denies it.
  Whether Register refuses `GetParty` of a party the caller does not represent is also not shown (the stack's Register
  is permissive). Realistic impact: no unauthorized instance read (Storage authorizes on the real owner); the leak is
  limited to what Register returns for the caller's token for an arbitrary party id, plus wrong/mixed ids in one response.
  Low, integrity-flavoured.
- .NET: `InstancesController.Get`/`GetEnriched` also never compare the path party with the instance; they call the PDP
  with the path party (`AuthorizeAction(org, app, instanceOwnerPartyId, guid, "read")`) and
  `GetPartyUnchecked(instanceOwnerPartyId)`. In .NET the PDP check on the path party covers part of this; Go has no PDP
  (owner decision), so the comparison is the only app-side guard.
- Reviewer's change is right and small: 404 "Instance Not Found" unless `strings.EqualFold(in.ID, ref.id())`; use
  `in.InstanceOwner.PartyID` for the Register lookup; make the fake look up by GUID. Does not break the frontend (it only
  uses ids it got from the API). Do the comparison before the app-id check so no information differs.

## B3 `javascript:` return URL: confirmed

- Current: `internal/api/globaldata.go:364-385`. Repro (`TestVerifyB3`): `javascript://local.altinn.cloud/%0aalert(document.domain)`,
  `data://local.altinn.cloud/x`, `ftp://local.altinn.cloud/x` all come out as `returnUrl` in the global data;
  `https://evil-local.altinn.cloud/` and `https://local.altinn.cloud.evil.example/` are rejected (the host check itself is right).
- .NET `ReturnUrlService.Validate` only does `new Uri(decoded)` and compares the last N host labels with
  `GeneralSettings.HostName` (OrdinalIgnoreCase); no scheme check. Go matches it, including the label rule. Same gap in .NET.
- Frontend: `src/App/frontend/src/components/presentation/BackNavigationButton.tsx:69` renders `<a href={returnUrl}>`;
  the frontend is on React 19.2.8, which replaces `javascript:` hrefs with a throwing stub. Impact is therefore low for the
  current frontend; older or custom frontends would be exposed.
- Reviewer's fix (https, http only in Development) would work but couples to the environment and breaks a local app run with
  `ASPNETCORE_ENVIRONMENT=Production`. Smaller and safer: accept scheme `http` or `https` only. Add rows to
  `TestIndexReturnUrl` (`internal/api/index_test.go:228`). Size small.

## B4 JWKS refetch flood: confirmed

- Current: `internal/auth/validator.go:104-123` (`key`) and `140-160` (`refresh`); the report's `:277-333` does not exist (file is 177 lines).
  `fetchedAt` is set only on success; `v.mu` is held across `refresh(ctx)` with the request context.
- Repro (`TestVerifyB4`, IdP answering 503 after 20 ms): 50 concurrent tokens with an unknown `kid`: 50 outbound requests,
  1.04 s (serialized by the lock). `TestVerifyB4Stale`: IdP down, key set 2 h old, 20 valid tokens with a KNOWN kid: 20
  outbound requests, all accepted (cached key used). So the flood also exists on the stale-known-kid path, not only on bogus kids.
- Impact: only while the IdP fails or is slow (or before the first successful fetch); then anyone sending garbage tokens
  (a parseable JWT is enough, the signature is not checked before the key lookup) multiplies outbound calls and stalls all
  authentication behind a 10 s timeout. Not an attack on a healthy system. Low to medium.
- Reviewer's change is right: record `lastAttempt` before fetching, detached context with timeout, do not hold `mu` during
  the fetch (single in-flight fetch, others use the old set or fail fast). Do not need `singleflight`: a `lastAttempt`
  check under the lock plus unlocking around the fetch is enough. Size small. Do not couple with B8's "shared type": the two
  rules differ (key set vs list of orgs) and a shared `refresh` type is more code than the two fixes.

## B5 `Production` check: partly

- Current: `internal/api/instances.go:71`. Repro with `disallowUserInstantiation: true` in the metadata (the fixture does not
  set it, so the reviewer's test needed a changed fixture): `Production` user POST: 403; `production`: 201.
- .NET: `InstancesController.VerifyInstantiationPermissions` uses `_env.IsProduction()`, which compares with `Production`
  case-insensitively, and `User.GetOrg()` non-blank. The case part is confirmed. The `Org` vs `Kind` part is refuted as a
  defect: `Kind == KindServiceOwner` exactly when `Org != ""` (`internal/auth/principal.go:82`), and `Org` is what .NET reads.
- Impact: only if a deployment sets the environment name in another case; Altinn app manifests use `Production`.
  Low (reviewer rated it security).
- Change: `func (c Config) IsProduction() bool { return strings.EqualFold(c.Environment, "Production") }` next to
  `IsDevelopment` (`internal/config/config.go:217`) and use it. Add a test for `production`. Size small. Reviewer's
  question whether the rule should depend on the environment: yes in .NET; keep.

## B6 binary data served inline: needs owner decision

- Current: `internal/api/data.go:338-352`. Repro (`TestVerifyB6`, data type `attachment`, element `text/html` without filename):
  200, `Content-Type: text/html`, no `Content-Disposition`, `X-Content-Type-Options: nosniff`, no CSP, body
  `<script>alert(document.domain)</script>`. Confirmed.
- .NET `DataController.GetBinary` returns `File(stream, contentType, filename)` (`DataController.cs:907`): attachment only
  when a filename exists. Same behaviour.
- Realistic impact: stored XSS on the app origin if a user or service owner can create such an element. Whether the
  platform lets them is the point to check: Storage accepts the content type the caller sends for a data type whose
  `allowedContentTypes` it matches (the app/Storage check on upload decides); apps that allow `text/html` or SVG are the
  exposed ones. X-Frame-Options is `deny`. Medium for such apps, none otherwise.
- Decision needed: (a) force `attachment` + `Content-Security-Policy: sandbox` only for active types (`text/html`,
  `application/xhtml+xml`, `image/svg+xml`, `text/xml`, `application/xml`, `text/javascript`): no change for PDF and raster
  images; deviates from .NET only where .NET is unsafe. (b) always `attachment` (the reviewer's proposal): simple, but
  PDFs/images that the frontend or users open in a tab then download instead; `CSP: sandbox` alone breaks Chrome's PDF viewer.
  Recommend (a). Size small either way.

## B7 profile cache across callers: needs owner decision

- Code as described: `internal/api/instances.go:403-418` (`displayName`) and `internal/platform/profile/profile.go:250-266`
  (key: user id), wired in `app/app.go:261`. .NET `ProfileClientCachingDecorator` uses key `"User_UserId_" + userId` too, with the
  user's token. Parity; only `Party.Name` leaves the app. Whether Profile lets one user read another user's profile at all
  decides the realistic impact (not tested; the stack is permissive). Low.
- Options: (1) accept and document (names of users who changed an instance the caller could read anyway); (2) key by
  (user id, caller user id), costing hit rate. Recommend (1) plus a comment, unless the platform reviewer wants (2).

## B8 org list refetch: confirmed

- Current: `internal/api/orgdata.go:63-83`. Repro (reviewer's test): 20 calls after the 24 h TTL with the CDN returning 503:
  21 fetches (1 initial). Mine (`TestVerifyB8`, failing CDN taking 200 ms): 10 concurrent page loads: 10 fetches, 2.01 s total, serial.
- .NET `AltinnCdnClient.GetOrgDetails` also retries on every call after a failed refresh (HybridCache caches nothing on
  failure; "Cache miss means next call will retry") but with stampede protection and no 10 s timeout. So the repeated
  attempts are parity; the serialization with a 10 s timeout under a lock is Go-specific. Impact: CDN outage turns every
  index page into a wait of up to 10 s, one at a time. Medium for availability, no confidentiality impact.
- Reviewer's change is right: on failure set a retry-after time (e.g. 1 min) and return `lastGood`; fetch with a detached
  timeout; do not hold `mu` during the fetch. Size small. Skip the shared `refresh.Value[T]` type (see B4).

## B9 hook seam: already fixed

- Current: `internal/api/hooks.go:12-35` (`Instantiated`/`DataWritten` return `DataOutcome`), `internal/api/data.go:223-300`
  (`saveWork`: changed documents, added, updated, removed), `internal/api/instances.go:205-235` (`createInitialData` calls
  `saveWork`; no copy of `saveChanges`). `grep ErrOutcomeNotSupported`: no hit. `go test ./internal/api ./app -run
  'Outcome|Hook|Instantiat'` passes (`TestPatchOutcome`, `TestInstantiateOutcome`).
- Residuals, not worth a fix assignment now: `app` still imports `internal/api` (`app/app.go:32`, `app/data.go:10`,
  `app/hooks_run.go:8`); `dataLoader.docs` (`internal/api/data.go:97`) is an unsynchronized map (hooks run sequentially;
  document "not safe for concurrent use" on `DataLoader` instead of locking). The `Instantiated` comment is now accurate.

## B10 `Locked` and ended instance: refuted

- .NET `DataElementAccessChecker.GetUpdateProblem` -> `GetMutationProblem` checks, in this order: PDF type, task-binding
  conflict, action authorization, instance active, contributor, process status. It never looks at `Locked`.
  `IsWritableInCurrentTask` (`DataTypeExtensions.cs:29`) is used only to report `writable` (bootstrap) and form-data reading.
  Go `mutationProblem` (`internal/api/data.go:601-618`) has the same order minus authorization. So both parts of the finding
  are parity.
- The reviewer's "only Storage can stop it (not verified)": verified in `altinn-storage` `DataController.cs:879`:
  `if (dataElement.Locked && !taskBound) return Conflict("Data element ... is locked and cannot be updated")`. The patched
  document is the first write (`saveWork` saves changed documents first), so a locked element is refused before any other
  write. The only difference: the Go answer is the generic `storageError` 409 instead of a message. No change needed.

## B11 two BPMN readers: confirmed

- Current: `internal/api/instances_model.go:160-224` (`parseProcess`: `<task>` only; follows the first outgoing flow through
  anything) and `app/hooks_startup.go:34-56` (`taskIDs`: `task` and every `*Task`).
- Tests: BPMN with `<bpmn:userTask id="T1">` after the start event: `parseProcess` -> `process.bpmn has no task after the start
  event`; `app.taskIDs` on `userTask`, `serviceTask`, `task` -> `[T1 P T2]`. BPMN with a gateway after the start and two
  outgoing flows to `A` and `B`: first task = `A` (file order). Confirmed.
- Impact today: Altinn v8/v9 apps use `<bpmn:task>` for data/confirm/feedback/signing, so normal apps work; `serviceTask`
  (PDF, eFormidling) and gateways after the start event are the exposed shapes. Gateways are normally later in the flow.
- Change: interim (small): in `parseProcess` fail when the path from the start event passes a gateway, and make both readers
  use the same element set; full (medium): the `internal/bpmn` package of cluster 2, needed anyway for M3. Do the interim now.

## B12 `taskId`: partly (see the list at the end)

Binding and model field are gone (`dataType` at `internal/api/instances_model.go:23-33` has `TaskIDs` only; `autoCreatedIn`,
`boundTo`, `conflictsWith`, `writable` use `taskIds` only; `TestLegacyTaskIDIsNotRead` in `instances_autocreate_test.go:88`).
Remaining items need action only in two places.

## B13 preamble and lazy global model: confirmed

- `appModels sync.Map` (`internal/api/instances_model.go:84`), built on first request (`model()` at 87), `buildAppModel`
  marshals the metadata and unmarshals it again (`:100-118`); `s.model()` is called in 7 places
  (`bootstrap.go:34`, `instances.go:59,295`, `instances_permissions.go:30`, `parties.go:20`, `data.go:323,475`), each with its own
  500 branch. A broken `process.bpmn` shows up per request (`m.procErr`).
- Change: build once in `api.New` (small, and removes the global); the `instanceRequest` helper is optional polish (medium).
  Do the first, skip the second unless the five handlers are touched anyway (B16/B17 wave).

## B14 five metadata models: confirmed

- Locations current: `internal/appfiles/metadata.go:93-119` (`appProps`, `dataTypeProps`), `internal/appfiles/documents.go:37-44`
  (`applicationProperties`), `internal/api/instances_model.go:23-33`, `internal/api/index.go:294-303` (`dataTypeLogic`),
  `app/hooks_startup.go:15-26`. `partyTypesAllowed` decoded at `globaldata.go:172` and in `instances_model.go:107`.
- Per request: `ApplicationMetadata(nil,false)` + `.Get` at `globaldata.go:172`, `index.go:157,255,277` (plus `app/app.go:164` at startup,
  `instances_model.go:101` once). Confirmed. Real cost is small; the value is one decode and one source of truth.
- Reviewer's design is sound; do it with B13, size medium. Not before B11/B1-B8 land (touches the same `api` files).

## B15 appfiles validates lazily: confirmed

- Repro (`TestVerifyB15`, `options/bad.json` = `[{"value":1}]`): `appfiles.Load` returns nil; `Options("bad")` returns
  `missing required property 'label'`; `GET api/options/bad` -> 500. Package doc (`internal/appfiles/files.go:3-5`) says
  everything is validated once at startup. `.NET` `AppFilesLoader` also only loads bytes and parses options per request,
  so the lazy behaviour is parity; the doc claim is wrong, or the behaviour should be better than .NET.
- Choice for the fixer (no owner decision needed): the doc fix is one line; parsing in `Load` (reviewer's change) is medium
  and gives fail-fast. Recommend parsing in `Load` for options, texts, `Settings.json`, because the spike's goal is "a broken app
  fails to start".

## B16 `fillNulls` placement: partly

- Confirmed: `fillNulls` called at `internal/api/data.go:172,236,256,542` and `internal/api/instances.go:267`, with `sc, _ :=` dropping
  the error at `data.go:235,541`.
- No-op patch writing: `TestVerifyB16` (rows without stored ids, PATCH with only a `test` op): 1 `ReplaceData`, ids now stored; second
  identical request: 0. .NET does the same: `InstanceDataUnitOfWork.GetDataElementChanges(initializeAltinnRowId: true)` compares the
  id-initialized current binary with the previous binary. Parity and self-healing: not a finding.
- Change: only the single-place refactor (medium); do it with B13/B14.

## B17 error mapping: partly

- Confirmed in code: `writeTitled` (`instances_common.go:25-37`) builds the body itself while `writeProblem` goes through
  `writeProblemBody` and adds `traceId` (`problem.go:121-122`); `badRequest` (`data.go:414`) duplicates `writeValidationProblem`;
  `extraProblemTypes` is a second type table; `hookError` wraps schema and `fillNulls` failures (`data.go:237-257`, `instances.go:264-268`).
  Register lookup failure: instantiation `404` with `err.Error()` (includes the Register response body, `register/client.go:33`),
  `enriched` 502 (`instances.go:302-306`).
- Not established: that .NET puts `traceId` on these titled problems. They come from `Problem(ProblemDetails)` /
  `ObjectResult`; the captured exchanges contain none. Do not add `traceId` on the reviewer's word without a capture.
  The 404 text is parity (`InstancesController.cs:444: NotFound($"Cannot lookup party: {ex.Message}")`), though the Go message
  carries the upstream body; trimming it to the status is a cheap improvement.
- Change: small: rename `hookError` to `internalError`, fold `badRequest` into `writeValidationProblem`, one type table.
  The writer unification is medium and waits for the `traceId` evidence.

## B18 two user-details loaders: confirmed

- `partyDetails` (`internal/api/parties.go:15-51`) and `userDetails` (`internal/api/globaldata.go:148-168`) both collect the party
  cookies, call `ResolveSelectedPartyID` and `LoadUserDetails`; differences: `validateSelectedParty` false/true, `partyTypesAllowed`
  from `s.model()` vs `s.partyTypesAllowed()`, error handling. Change as proposed. Small.

## B19 unused config: confirmed

- `ExternalAppBaseURL` (`config.go:27,129`), `Platform.Authorization` (`:56,153`), `Platform.WorkflowEngine` (`:60,156`): no reader outside
  `config` and tests. `app/app.go:125-126,148` reads `APP_FRONTEND_DIST` and `APP_ORG_LIST_URL` with `os.Getenv`. `config.camelCase`
  (`config.go:294`) = `api.camel` (`resources.go:102`). Change as proposed; keep `WorkflowEngine` if M3 is next (reviewer's own
  alternative). Small. `Platform.Authorization` goes with the no-PDP decision.

## B20 CSRF exemption by substring: confirmed (latent)

- `internal/api/csrf.go:79-88`: `strings.Contains(p, "/api/v1/parties/")` for PUT, `HasSuffix` for POST, on the decoded path;
  `csrfCheck` and `emptyUnmatched` both call `mux.Handler(r)` (`api.go:178,233`).
- Repro (`TestVerifyB20`, runtime cookie, no XSRF header): `PUT /instances/530001/{guid}/process/next` -> 400;
  `PUT /instances/530001/x%2Fapi%2Fv1%2Fparties%2Fy/process/next` -> 501 (exempt, reaches the stub). Today the stub has no effect and the
  real handlers (`loadInstance`, party id parsing) reject a non-GUID/non-int segment, so no exploit; it becomes one if a future route
  with a free-form wildcard is added. Fix by pattern as proposed (`mux.Handler` already returns it). Small.

## B21 `{org}/{app}` not checked: confirmed, optional

- `handleTexts` (`resources.go:75-77`) passes the URL's org/app to `Files.Text`, which writes them into the resource id
  (`documents.go:183`). .NET's `TextsController` passes the route's org/app too (`GetTexts(org, app, language)`), so this is parity.
  Using `s.files.Org()/App()` is harmless but a deviation; the 404-for-foreign-app middleware is a compatibility decision as the
  reviewer says. Low priority; skip unless the owner wants it.

## B22 milestone comments: confirmed

- `internal/api/stubs.go:5-6` (PDP mention), `:15-18` (validate says M1, README milestones: validation M2, process M3; the client reads
  `milestone` in the 501 body), `instances_common.go:52-55` ("planned for M1" for an unconfigured client), `internal/auth/principal.go:5`,
  `internal/api/csrf.go:24`, `internal/appfiles/documents.go:132`. All present. Small.

## B23 dead code: confirmed

- `instances_wire.go:198-207` (`appInstanceLink`: the `HasSuffix` branch is unreachable after `link += "/" + in.ID`; comment names `appBaseLink`);
  `instances_common.go:113` (`httpStatus` alias, used `data.go:395,561`); `FromCookie` read only in `middleware_test.go` (use it for B1);
  `instances_permissions.go:27` (`taskPermissions` always returns a nil error, also swallows a model error); `appfiles.HasText` only in
  `appfiles_test.go:193`. Small.

## B24 tests: confirmed

- `TestCSRF` (`internal/api/session_test.go:135`) uses the runtime cookie and `/instances/create` only (no `.ALTINNTOKEN`, no table over
  routes); no test for returnUrl scheme, JWKS failure path, `disallowUserInstantiation`, locked PATCH; my repros show each gap is real.
- Duplicates present: `newEnv`/`env.token` (`helpers_test.go:79,147`) and `newM1Env`/`m1Env.token` (`instances_helpers_test.go:83,149`),
  `strPtr`/`sp`, `jsonUnmarshal`/`decode`, a third IDP in `internal/auth/authtest_test.go`.
- Fixture `internal/api/testdata/m1/App` vs `examples/form-app/App`: no longer identical. `diff -rq`: texts (en, nb), `skjema.schema.json`,
  `ui/Task_1/layouts/Side1.json` differ (integration step changed the example), plus `wwwroot` only in the example. So the duplicate has
  drifted: either point the tests at the example or accept two fixtures; copying again is the worst option.
- `TestAutoCreateForTask` still builds `&Server{}` and an anonymous-struct `dataType` (`instances_autocreate_test.go:15-30`): confirmed.
- Medium; do last, and add each regression test with its fix (B1, B3, B4, B5, B8, B20 above name the cases).

## `taskId` search on the current tree

Command: `grep -rnw "taskId" . ` excluding `research/`, `docs/review/`, `scripts/.run`, `.git`, then the `"taskId"` JSON key. Request-scoped
`TaskID`/`taskID` variables are not listed. Result:

| Place | What | Class |
|---|---|---|
| `internal/appfiles/metadata.go:106` | `p("taskId")` in `dataTypeProps` | output parity: keep. .NET `Altinn.Platform.Storage.Interface.Models.DataType.TaskId` (`DataType.cs:85`, `[JsonProperty("taskId")]`, obsolete, not ignored when null) and the capture `internal/appfiles/testdata/dotnet-reference/applicationmetadata.rest.json` has `"taskId":null,"taskIds":["Task_1"]`. The global-data capture (`docs/m1-reference/index-global-data.json`) has no `taskId` (nulls dropped), which the Go output also matches |
| `internal/appfiles/testdata/dotnet-reference/applicationmetadata.rest.json` | captured .NET output | test fixture, keep |
| `internal/api/instances_model.go:29` | comment on `TaskIDs` | documentation, correct |
| `internal/api/instances.go:252-253` | doc comment of `autoCreateForTask` | documentation, correct ("taskIds only; the v8 taskId binds nothing") |
| `internal/api/instances_autocreate_test.go:88,91,96` | `TestLegacyTaskIDIsNotRead` | test that `taskId` binds nothing: keep |
| `internal/testdata/App/config/applicationmetadata.json:6-7` | M0 fixture binds both data types with `taskId` only | test fixture, v8-shaped: binds nothing under v9; migrate to `taskIds` with B24 (low) |
| `design/hooks.md:67` | "A data type belongs to a task through `taskId`" | documentation, WRONG, contradicts `hooks.md:84`: change to `taskIds` (the only item that must change) |
| `docs/m1-handlers-notes.md:67,72,74`, `docs/m1-result.md:54,74-78` | describe the removal | documentation, current |
| `docs/m0-localtest-runbook.md:170`, `docs/m1-reference/compare-go.md:59` | v8 history, comparison text | documentation, history, fine |
| `docs/m1-hooks-notes.md:155` | `task-<taskId>-<n>` validator source name | unrelated (current-task variable), fine |
| `internal/authorization/request.go:10` | .NET parameter name in a comment | unrelated |

No Go model field and no read of `taskId` remain. The binding, the fallback and the field the reviewer listed are all gone. Nothing
else in the tree must go; the pass-through is real .NET output.

## Fix list (confirmed items; groups touch disjoint files)

Wave 1, parallel:

- **G1 CSRF**: B1, B20, FromCookie use. Files: `internal/api/api.go` (`csrfCheck`), `internal/api/csrf.go` (`csrfExempt`),
  `internal/auth/middleware.go` (export the cookie name), `internal/api/session_test.go` (table over mutating routes, `.ALTINNTOKEN`, `%2F` case).
- **G2 JWKS**: B4. Files: `internal/auth/validator.go`, `internal/auth/validator_test.go` (failing IdP, concurrent bogus kids, stale known kid).
- **G3 org list**: B8. Files: `internal/api/orgdata.go`, `internal/api/orgdata_internal_test.go`.
- **G4 instance handlers**: B2, B5, B23 (httpStatus, appInstanceLink, taskPermissions note). Files: `internal/api/instances_common.go`
  (`loadInstance`, `instanceRef`), `internal/api/instances.go` (line 71, `handleEnriched`), `internal/api/data.go` (use `in.ID`; `httpStatus`
  call sites), `internal/api/instances_wire.go`, `internal/api/instances_permissions.go`, `internal/config/config.go` (add only `IsProduction`),
  `internal/platform/storage/storagetest/fake.go` (look up by GUID), tests `instances_test.go`. Decide B6 (owner) before touching
  `data.go` lines 338-352; if (a) is chosen add it here.
- **G5 index and parties**: B3, B18. Files: `internal/api/globaldata.go`, `internal/api/parties.go`, `internal/api/index_test.go`,
  `internal/api/parties_test.go`. B21 only if the owner asks (touches `resources.go`, wave 2).

Wave 2, after wave 1 (shared files with wave 1):

- **G6 process reader**: B11 interim. Files: `internal/api/instances_model.go` (`parseProcess`), `app/hooks_startup.go`, their tests.
- **G7 appfiles**: B15, B23 (`HasText`), B12 residual fixture. Files: `internal/appfiles/files.go`, `internal/appfiles/documents.go`,
  `internal/appfiles/appfiles_test.go`, `internal/testdata/App/config/applicationmetadata.json` (migrate to `taskIds`) and `design/hooks.md:67`.
- **G8 config**: B19. Files: `internal/config/config.go` (after G4's `IsProduction`), `app/app.go`, `internal/api/resources.go` (`camel`).

Wave 3, sequential in `internal/api` (large, after waves 1-2): B13 (model built in `New`) then B14 (typed decode in `appfiles`) then B16
(`fillNulls` once) then B17 (rename, one type table; writer unification only with a `traceId` capture); then B22 (comments, touches
`stubs.go`, `instances_common.go`, `csrf.go`, `principal.go`, `documents.go`: do last to avoid conflicts) and B24 (harness merge,
fixtures; do not start before the refactors settle).

Not for assignment: B9, B10 (refuted), B12 (only the two residuals in G7), B7 and B6 (owner decision; see sections), B21 (optional).
Order by importance: B1, B2, B4+B8, B3, B6 (after decision), B5, B11, B15, B20, then design and smells.
