# Review C, verified

Verified 2026-12-08 against HEAD `a1ae51d` (reviewer read `8825386`). A diff of the two trees shows that `internal/httpx`,
`internal/platform/**`, `internal/authorization`, `internal/auth`, `internal/appfiles`, `internal/config`, `instance`,
`formdata` and `validation` are unchanged; `app/`, `internal/api/*`, the example and some docs changed. Line numbers of
platform files in the report are still right; `internal/api` and `app` lines have moved (current ones are given here).

Method: a copy of the module outside the worktree, throwaway tests (sources kept in
`/tmp/claude-1000/-home-agent-code/1452c7fc-41c9-40a1-a0d4-62990c69f2a6/scratchpad/verify-c/tests/`), no `-tags integration`, no
servers other than `httptest`. Baseline `go test -race` of `internal/httpx`, `internal/platform/**` and
`internal/authorization` is green. .NET claims were read at `c2519eb667` and are marked "read", not run.

## Summary of findings

| Id | Reviewer | Verdict | Reason | Fix size |
|---|---|---|---|---|
| C1 | security | **confirmed** | `POST /instances` answers 404 with `err.Error()`: upstream body (<=300 B) and internal URL. .NET leaks the message too, so statuses must stay as in .NET | small |
| C2 | security | **confirmed** | after a cross-host 302, `PlatformAccessToken` and the subscription key arrive at the second host (register, profile, storage; subscription key also for access management and PDP). `Authorization` is dropped by Go | small |
| C3 | bug | **confirmed** (id-shape part: partly) | whole `internal/api` suite stays green when a handler calls Storage with `context.Background()`; the real client refuses | small-medium |
| C4 | design | **confirmed** (latent) | `..` and `%2F` are resolved by `JoinPath`; no caller passes request input to `Path` today | small |
| C5 | bug | **confirmed** | `WithTimeout` before `WithHTTPClient` is lost (300 ms instead of 50 ms); nil client panics. No caller combines them today | small |
| C6 | bug | **confirmed** | 5001 pages fetched; no cap and no repeat check; the fake never paginates | small |
| C7 | design | **partly** | no eviction, 20 upstream calls for 20 concurrent misses, shared pointer: confirmed. Cross-user serving: confirmed but harmless in practice and identical to .NET: owner decision | medium |
| C8 | design | **partly** | no request deadline and 3 x 30 s per Storage call: confirmed. The proposed 10 s per attempt would break slow attachment uploads/downloads | small |
| C9 | security (latent) | **confirmed** | level obligation `"abc"`, `""`, `"3.0"` permits a level-0 user. Package is not wired, so low priority | small |
| C10 | design | **needs owner decision** | four conventions exist as described; context vs explicit argument is a design choice | medium-large |
| C11 | design | **confirmed** | limits 64 MiB / 8 / 8 / 32 / 8 / 16 MiB / 1 MiB / 64 KiB; silent truncation; 300 B excerpt cuts UTF-8 in two clients | medium |
| C12 | design | **confirmed** | four `StatusError`-like types; one consumer outside the clients (`internal/api/instances.go:114`) | small (inside C11) |
| C13 | design | **confirmed** | startup counts `userTask`, handlers read `<task>` only; `hasLogic` has three meanings; `partyTypesAllowed` rebuilt per request | medium |
| C14 | smell | **confirmed** (low value) | fakes are in production files; register and profile fakes alias (second read returns the mutated name). No runtime cost | small (aliasing) / medium (move) |
| C15 | smell | **partly** | all items true except "handlers call 7 of 13": it is 8 of 13 now (`DeleteData` is used since the integration) | small |
| C16 | smell | **confirmed** | `stubs.go:5`, `principal.go:5`, milestone extension in four 501 bodies; `validate` and `process/next` are labelled `M1` but are M2/M3 (README) | small |
| C17 | smell | **partly** | 6 of 7 doc items still true; the `withHooks` item is **already fixed** (`m1-foundation-notes.md:112`, `m1-hooks-notes.md:108`) | small |
| C18 | smell | **confirmed** (as risk) | `register.Owner` copies `instance.InstanceOwner`; wire types repeat the model. No drift today (a reflection test shows no missing field) | small |

Counts: confirmed 13 (C1, C2, C3, C4, C5, C6, C9, C11, C12, C13, C14, C16, C18), partly 4 (C7, C8, C15, C17), needs owner
decision 1 (C10), refuted 0, already fixed 0 (one sub-item of C17 is fixed).

## Evidence per finding

### C1 `POST /instances` leaks upstream text
Test `TestVerifyC1` (`internal/api`): real `register.HTTPClient` against an `httptest` server, the resulting error put in
`register.Fake.Err`, request through the handler.
```
5xx        -> 404 "Cannot lookup party: register: unexpected status 500: {\"internal\":\"stack trace host reg-db-01.internal\"}"
lookup 401 -> 403 (problem json, no detail)
outage     -> 404 "Cannot lookup party: register: GET parties/530001: Get \"http://127.0.0.1:1/register/api/v1/parties/530001\": dial tcp 127.0.0.1:1: connect: connection refused"
```
.NET (`InstancesController.cs`, `LookupParty` l.1915-2018 and the catch at l.434-444, read): every failure of the lookup
is turned into `ServiceException(BadRequest, "...The exception was: {e.Message}")`, and the controller answers
`NotFound($"Cannot lookup party: {message}")` for everything except a `ServiceException` with 401. A
`PlatformHttpException` (message `"{status} - {reason} - {body}"`, from `PlatformHttpResponse.BuildMessage`) derives from
`AltinnException`, not from `ServiceException`, and the lookup wraps it in a 400 `ServiceException`, so the 401 branch is
never reached: .NET answers **404 for a Register 401, 5xx and outage alike**, with the message in the body (it also
echoes the SSN/org number on the person/org path).
- Parity-preserving fix: keep the statuses, write a fixed body (`Cannot lookup party`), log `err` (Warn). Existing
  test `instances_test.go:85` only checks the substring `Cannot lookup party`.
- The reviewer's 502 for 5xx/outage is a deliberate deviation from .NET; the Go 403 for a lookup 401 is already a
  deviation (the .NET branch is dead). Both are small owner choices: list in "Decisions".
- Rule to adopt: `Error()` of a platform error (incl. `*httpx.Error`, which carries URL and 512 B of body) never goes
  into a response body.

### C2 redirect
`TestC2Redirect`: upstream answers 302 to `http://localhost:<port>` (other host name), target records headers.
```
register        Authorization="" PlatformAccessToken="PAT" Subscription="SUBKEY"
profile         Authorization="" PlatformAccessToken="PAT" Subscription="SUBKEY"
accessmgmt      Authorization="" PlatformAccessToken=""    Subscription="SUBKEY"
pdp             Authorization="" PlatformAccessToken=""    Subscription="SUBKEY"
storage(httpx)  Authorization="" PlatformAccessToken="PAT" Subscription="SUBKEY"
httpx + CheckRedirect=ErrUseLastResponse: err "302 Found", target saw nothing
```
Eight default `http.Client` constructors exist (`httpx.go:94`, `register/client.go:76`, `profile.go:166`,
`accessmanagement/client.go:71`, `authorization/client.go:58`, `auth/validator.go:57`, `api/session.go:24`,
`api/orgdata.go:60`); session, org list and JWKS send no custom header, so they leak nothing. Note: the app passes no
PlatformAccessToken to Storage (`app/app.go:238`), so that client leaks only the subscription key in practice.
Judgement of the fix: `ErrUseLastResponse` is the smallest, but turns a same-host redirect (http to https, slash
normalisation) into an error; a `CheckRedirect` that refuses only a redirect to another host is as small and safer.
Whether localtest or APIM redirect same-host was not tested (needs the stack; run `scripts/smoke-m1.sh` after the change).
Best home: one `httpx` constructor for the default client, used by all clients after C11.

### C3 Storage fake ignores the token
Mutation in the scratch copy: `internal/api/instances_common.go:99` `s.storage.GetInstance(r.Context(), ...)` changed to
`context.Background()` (the detached context): `go test ./internal/api` -> `ok` (6.6 s). The real client:
```
no token: fake err=<nil> ; real err=storage: no user token in the request context
```
What the fake should check: the same rule as `app/app.go:238` (principal in the context via `auth.FromContext`, non-empty
token), return `storage.ErrNoToken` otherwise, and record `{Op, Token, InstanceID}`; `m1Env` should then assert that every
recorded token equals `e.token()`. Today no api test asserts tokens for Register/Profile/Access Management either (the
fakes record `Tokens`; only one test in `accessmanagement_test.go:330` reads it).
Id-shape part: fake `GetInstance("1/not-a-guid")` is 404, real client is a plain error (status 0 gives 502 in
`storageError`). Handlers cannot reach it, because `loadInstance` (`instances_common.go:94`) rejects a bad guid with 404
first. So that part is a fake/client contract difference without handler impact. Hard delete: the fake removes the
instance, afterwards 404; real Storage keeps the row (storage-notes 4.1); what an end user gets on a later GET was not
measured. Fix size: small for the token rule and calls; keep it behind an option off by default (the `storagetest`
contract tests and ~120 direct fake calls in tests use `context.Background()`), switched on in `m1Env`. Depends on C10.
Do **not** add `instance.ParseID`/`ID` (public API growth, see D9).

### C4 path resolution
```
httpx.New("http://h/storage/api/v1/"), Path "instances/1/../../../../register/api/v1/parties/5"
  -> server saw /storage/register/api/v1/parties/5 ; "a%2Fb" -> /storage/api/v1/a%2Fb (kept) ; "x/./y" -> x/y
```
(Note: `a%2Fb` is kept escaped by `JoinPath`, the reviewer's "decodes %2F" is not what happens at the wire; the `..`/`.`
and empty-segment resolution is.) All `Path:` call sites in `storage.go` (L199-386) build from `instancePath`/`dataPath`,
which validate party int and GUIDs; Register/Profile build from ints. Latent only. Smallest fix: reject `.`/`..`/empty
segments and `%`/`\` in `Request.Path` inside `Do` (one function, no call site changes). `Segments []string` touches ~12
Storage call sites for the same protection; not needed now.

### C5 option order
```
WithTimeout,WithHTTPClient: err=false after 300ms        WithHTTPClient,WithTimeout: err=true after 50ms
WithHTTPClient(nil), WithTimeout: recovered=runtime error: invalid memory address or nil pointer dereference
```
Fix as proposed (store the timeout, apply after all options). Nobody passes both options today (`app.go` passes no `HTTP`
options), so no production effect. small.

### C6 pagination
Server returns a `next` link for the first 5000 requests: `pages=5001 instances collected=5000 err=<nil>`. The request
context ends the loop only when the browser disconnects. `storagetest.Fake` has no page notion (`QueryInstances`, fake.go
L149-167). Fix: cap pages (the cap is a tunable; 100 pages x Storage's page size is plenty), stop with an error if the
next query equals the previous, paginating fake via a `PageSize` field. Breaks nothing; one risk: a legitimate party with
more than cap*pagesize active instances now errors instead of loading everything (state the limit in the error).

### C7 profile cache
`TestC7Cache`: 20 concurrent misses for one user id with token A, then token B and a caller-side mutation.
```
20 concurrent misses -> 20 upstream calls; B (token B) served "name of A", same pointer as A: true
after caller mutation, later caller sees "MUTATED"
```
`profile.go` has no `delete(` at all (grep). Who reaches the cross-user case: `displayName` (`instances.go:405-408`) looks up
`lastChangedBy` of instances the caller can already read, using the caller's token, so a name is cached by A and shown to
B only for an instance both can read; .NET's `ProfileClientCachingDecorator` is keyed by user id too. No caller mutates the
returned profile or party (grep of assignments in `internal/api` and `accessmanagement`); `LoadUserDetails` does hand out
`prof.Party` itself (`details.go`, `selected = prof.Party`) and a shallow copy for the party list, so a future mutator
would corrupt the cache. Verdict: hygiene items (copy or document read-only, expire on write plus a size bound,
singleflight per id) confirmed, medium; the "key ignores the token" item needs an owner decision (see Decisions). It is not
what `design/authorization.md` risk 2 describes (instance data), and nothing but `Party.Name` leaves the cache.

### C8 no deadline
`TestVerifyC8Deadline`: instantiate through the handler, hook records `ctx.Deadline()`: `request context has a deadline: false`.
`TestC8Retry`: Storage answering 503: `3 attempts in 300ms`; with the 30 s per-attempt default a hanging Storage holds
the handler about 90 s plus backoff. `displayName` is serial per distinct `lastChangedBy`
(`instances.go:380-388`); Register/Profile/Access Management clients have 30 s each, no retry. The only server timeout is
`ReadHeaderTimeout` (`app/app.go:191`). Problem with the proposal: `http.Client.Timeout` includes sending and reading the
body, and `data.go` handles attachments (L264-278), so 10 s per attempt breaks slow uploads or large downloads. Better: a
total budget per request on the JSON routes (not on binary data routes) plus per-attempt timeouts that stay generous on
`data` routes; the numbers are an owner choice. Also note: moving Register/Profile onto `httpx` (C11) adds retries (GET only,
502/503/504 and transport errors) and so raises the worst case unless a request deadline exists. Do C8 before or with C11.

### C9 fail-open level check
`TestC9Level` (level-0 user, `Permit` result with a `minimum-authenticationlevel` obligation):
```
obligation "3"   -> authorized=false required="3"
obligation "abc" -> authorized=true  required=""
obligation ""    -> authorized=true  required=""
obligation "3.0" -> authorized=true  required=""
EvaluateMulti requested {write}: map[read:true write:false]
```
`Convert.ToInt32` throws for these in .NET (`DecisionHelper.cs` l.685-714, read). The multi-decision quirk (stray echoed
actions become true) is as in .NET, harmless if callers read requested keys only. Fix: unparsable obligation denies with
the raw value as required level; `toInt` for the claim may stay lenient (0 is the restrictive side). Golden tests contain
numeric obligations only (not checked line by line). The package is unwired by decision; do it only because it is kept
"safe when wired". small, low priority.

### C10 token convention
Variants exist as described: Storage context (two sources; `WithUserToken` has 0 non-test uses, `TokenFromContext` is set
once, `app/app.go:238`), `token string` in Register/Profile/Access Management (`GetParty`+`LookupParty` 8 non-test call
sites, `GetUserProfile` 8, `GetAuthorizedParties` 4), `*auth.Principal` in the PDP (unwired), explicit argument in the
refresher (1). Storage: 15 production call sites in `internal/api` and `app`, plus about 120 test lines calling the Storage
fake or client; hook paths (`newLoader`, `saveWork`) would need the token threaded through. See Decisions.

### C11 / C12 limits, truncation, error types
```
register, 9 MiB valid JSON: register: decode party: unexpected end of JSON input
httpx WithMaxBodySize(8MiB): GET http://.../x: response body larger than 8388608 bytes
500 body "x" + 400*"é": register excerpt valid UTF-8: false ; profile: false ; storage(httpx): true
```
Limits as listed (`register` 8 MiB, `profile` 8, `accessmanagement` 32, PDP 8, org list 16, JWKS 1 MiB `validator.go:25`,
session 64 KiB `session.go:34`, `httpx` 64). Error types: `httpx.Error`, `register.StatusError`, `profile.StatusError`,
`accessmanagement.StatusError`, and the PDP's wrapped `ErrPDPUnavailable` (`authorization/client.go:106`). The only
consumer outside the client packages is `internal/api/instances.go:114` (plus `register/fake.go:62`). `httpx.Error.Error()`
carries URL and a 512 B excerpt, so after the port the "never in a response" rule of C1 matters more, not less.
Judgement: smallest correct fix is the port of `register`, `profile`, `accessmanagement` (three files, ~100 lines each, the
exported `Config`/`New`/method signatures kept, `ErrPartyNotFound` and `ErrNotFound` rebuilt from `httpx.StatusOf`). The PDP
client is unwired: leave it, or port it last. `session.go`/`orgdata.go` ports are optional (small value; the org list
URL is absolute, `url.JoinPath("")` on it returns it unchanged, so `httpx.New(orgsURL)` works with an empty `Path`).
Behaviour changes to expect: GET retries (502/503/504, transport) and a body limit that is an error.

### C13 metadata and BPMN
Tests `TestVerifyTaskIDs` (`app`) and `TestVerifyParseProcess` (`internal/api`), BPMN with `userTask`, `task`, `serviceTask`:
```
app.taskIDs -> [U1 T1 Sv]
api.parseProcess (first flow target is a userTask) -> error: process.bpmn has no task after the start event
appLogic null            api.isForm=false index.hasLogic=false startup.HasAppLogic=false
appLogic {}              api.isForm=false index.hasLogic=false startup.HasAppLogic=true
appLogic {"classRef":""} api.isForm=false index.hasLogic=true  startup.HasAppLogic=true
appLogic {"classRef":"X"} true / true / true
```
Real Altinn apps use `<bpmn:task>`, so the task-set divergence is mostly theoretical; the `hasLogic` one is real for odd
metadata. Also confirmed: `partyTypesAllowed()` (`globaldata.go:171`) re-encodes the metadata per request while
`appModel.partyTypes` already holds it; `index.go:274` (`statelessDataType`) and `onEntryShow` do the same per request.
`app.DataTypeInfo` (`app/hooks.go:289`) is an exported type in the public `app` package used only by the unexported
startup check (overlaps report A).

### C14 fakes
`TestC14`: `register.Fake second read "mutated"; profile.Fake second read "mutated"`. `accessmanagement.Fake` clones.
The fakes are in non-test files of `internal` packages (no public leak, linker drops them). Cheapest fix: return clones in
the two fakes (small). Moving them to `<pkg>test` is mechanical (7 + 10 + 8 test lines) but of low value on its own.

### C15 unused exports
Re-grepped on the current tree: `WithBackoff/WithRetries/WithMaxBodySize/WithHTTPClient/IsStatus` only in tests (`IsStatus` also
in `storagetest/contract.go`), `WithLogger` never passed (`app/app.go:236-246` passes no `HTTP`), `WithUserToken` 0 non-test uses,
`MaskUserProfile`, `FindParty`, `accesstoken.Header`/`Apply` unused, `UserInput.TokenPartyID` set twice and never read,
`Details.RepresentsSelf` written (`details.go:162`) and never read, `NotAfter`/`NotBefore`/`KeyID` unused and no expiry
check at startup (`app.go:264-288`). Stale: Storage methods the handlers call are 8 of 13 (`DeleteData` is used now);
unused: `QueryInstances` (direct), `UpdateProcess`, `UpdateProcessAndEvents`, `UpdateDataValues`, `UpdatePresentationTexts`
(M3 will need the process ones: keep). Do not delete exports in the same change as anything else.

### C16 history comments and milestones in responses
`stubs.go:5` ("M0 cannot answer: it needs Storage, the PDP..."), `principal.go:5` ("reduced to what M0 needs"); 501 bodies
carry `"milestone"`: `stubs.go:22-23`, `instances_common.go:54`, `index.go:117`, `resources.go:175`. `validate` and
`process/next` carry `M1` while README lists them as M2 and M3. Overlaps report B (api). small.

### C17 docs
Still true (checked in the current docs): `m1-storage-notes.md:219-226` ("missing", `gen.Apply` for Register/Access
Management); `m1-authorization-notes.md` has no banner (1.1, 3.5) and says `internal/config` has only 5 platform fields (L319)
and asks to replace `placeholderProfile` (L435); `m1-handlers-notes.md:125` "design/authorization.md question 1";
`README.md:126-133,145-149`. Already fixed: `withHooks` (docs now say it is gone). small.

### C18 model copies
`register.Owner` (`owner.go:10-16`) equals `instance.InstanceOwner` minus `Extra`; copied at `instances.go:137-141`. Field
coverage test (`TestVerifyCoverage`, reflection over JSON tags, source model vs wire type):
```
Instance       missing in wire: [] ; extra in wire: []
DataElement    missing: [] ; extra: []        Status  missing: [] ; extra: []        Process  missing: [] ; extra: []
Owner          missing: [] ; extra: [party]   ProcessElement missing: [] ; extra: [write elementType userActions actions read]
```
So there is no drift today, and the extras are exactly the legitimate enrichment. A test like this (30 lines, in `api`)
is the whole fix for the wire types.

## Duplication clusters

Current locations are given as `path:line`. "Home" is the verified single home, or "keep".

| Id | Classification | Current locations | Differences | Verified home and edges |
|---|---|---|---|---|
| D1 | **diverged duplicate** | `httpx/httpx.go:84-225`; `register/client.go:100-170`; `profile/profile.go:171-224`; `accessmanagement/client.go:65-115`; `authorization/client.go:66-124`; `api/session.go:27-48`; `api/orgdata.go:80-115`; `auth/validator.go:162-177` | limits 64M/8M/8M/32M/8M/64K/16M/1M; retry only in `httpx`; excerpt 512 B UTF-8-safe vs 300 B raw (register, PDP add `...`, profile and access management do not); empty token: register/profile/access management omit `Authorization`, storage returns `ErrNoToken`, session sends `Bearer `; `Accept` differs (storage `json, xml`). Right copy: `httpx` | `httpx` for register, profile, access management (and optionally session, org list). Edges: `register|profile|accessmanagement -> internal/httpx` (httpx imports nothing): no cycle. JWKS stays (own trust boundary, own limit). PDP: leave (unwired). Per-client empty-token rule must be kept |
| D2 | **diverged duplicate** (resolves itself) | `config/config.go:287`; `storage.go:140`; `register/client.go:78`; `profile.go:168`; `accessmanagement/client.go:73`; `authorization/client.go:60`; `auth/validator.go:56`; `api/session.go:27` | `TrimRight(...,"/")+"/"` collapses several slashes, storage adds one only if missing, session assumes the config slash. `url.JoinPath`/`base.JoinPath` in `httpx` handles a base with or without the slash, so no convention is needed | no new home: disappears with D1. "Clients do not normalise" convention: not needed |
| D3 | **true duplicate** (literals), diverged (semantics) | subscription key: `storage.go:173`, `register:142`, `profile:189`, `accessmanagement:91`, `authorization:22,84`; `PlatformAccessToken`: `storage.go:136`, `register:150`, `profile:197`, `accesstoken/generator.go:19`; `"Bearer "`: `storage:170`, `register:139`, `profile:186`, `accessmanagement:88`, `session.go:32` | empty values: PAT omitted when empty (register, profile), set unconditionally (storage); token omitted when empty (3 clients) vs error vs `Bearer ` | after D1 the three ported clients share one place in `httpx`-based code; a constant for the header names inside `httpx` is enough. No exported helper in public packages |
| D4 | **diverged duplicate** (shape only, low value) | `storage.go:103` `func()`; `register/client.go:53`, `profile.go:143` `func(ctx)`; `accesstoken/generator.go:89,107`; adapter `app/app.go:288` | same value, three shapes; the app passes no PAT to Storage | skip. If D1 is done, `httpx.RequestHook` is the right shape; `Apply` already has it |
| D5 | **diverged duplicate** | `httpx/errors.go:24-96`; `register/client.go:28-35,165-170`; `profile.go:32-39,219-221`; `accessmanagement/client.go:24-32,103-106`; `authorization/client.go:106,119-124` | `truncate` in register and PDP are the same function (true duplicates of each other); profile and access management cut without `...`; `httpx.Error` carries headers and problem document. Right: `httpx.Error` | `*httpx.Error` with package sentinels wrapping it; only consumer outside the clients: `api/instances.go:114`, `register/fake.go:62` |
| D6 | **diverged duplicate** | `api/instances_model.go:23-33` (`dataType`, `ClassRef string`); `api/index.go:294-303` (`dataTypeLogic`, `*string`, plus `allowAnonymousOnStateless`); `app/hooks_startup.go:15-31` + `app/hooks.go:289` (`DataTypeInfo`, `HasAppLogic`); `appfiles/metadata.go:104,201` (marshalling only) | `hasLogic`: non-empty classRef / non-nil classRef / appLogic present and not null. Inputs `{}` and `{"classRef":""}` differ (table in C13). Right: non-empty `classRef` is what the handlers act on (`isForm`); startup check should use it too | `appfiles.Files.DataTypes()` (leaf, imported already by `api` and `app`). Edges: `api -> appfiles`, `app -> appfiles`: exist, no cycle. Removes exported `app.DataTypeInfo` (public API shrinks). Overlap: **A** (`app` hooks), **B** (`api`, `appfiles`) |
| D7 | **diverged duplicate** | `partyTypesAllowed`: `api/globaldata.go:171-181` (per request), `api/instances_model.go:102-114` (once); BPMN: `app/hooks_startup.go:35-55` (token scan: `task` and `*Task`), `api/instances_model.go:197-247` (typed, `<task>` only) | different task sets (C13); per-request decode in globaldata. Right: the typed parse in `instances_model.go` | smallest: `globaldata.go` reads `appModel.partyTypes`. BPMN: `appfiles.Files.ProcessDefinition()`; the type `accessmanagement.PartyTypesAllowed` can stay where it is (moving it to `appfiles` adds an edge `accessmanagement -> appfiles` for no gain). Overlap **A**, **B** |
| D8 | **true duplicate** (`register.Owner`); the rest **looks alike, different purpose** | `register/owner.go:10-16`, copy at `api/instances.go:137-141` vs `instance/instance.go:102-109`; `api/instances_wire.go:15-34` (`wireOwner`, `wireParty`) vs `register/party.go`; `api/globaldata.go` (`userProfileView`) vs `profile.UserProfile` | `Owner` has the same five fields as `InstanceOwner` (no `Extra`). Wire types are subsets/orderings for .NET parity | `register.OwnerOf` returns `instance.InstanceOwner`: new edge `register -> instance`; `instance` imports nothing of the module, so no cycle (alternative: move `OwnerOf` into `api`). Wire types stay; add the field-coverage test (C18). Overlap **B** |
| D9 | **true duplicate** (`isGUID` = `guidRe`, `newGUID` = `newUUID`); `SplitID` and `authorization.InstanceRef.ID` **diverged / different purpose** | `storage/storage.go:418` `isGUID`; `api/instances_common.go:16` `guidRe` (used at L94, `data.go:315,453`); `storagetest/fake.go:71-77` `newGUID`; `formdata/rowid.go:9-15` `newUUID`; `instance/instance.go:59-69` `SplitID`; `authorization/request.go:111-116` | `isGUID` and `guidRe` accept the same set (8-4-4-4-12 hex, either case). `newGUID` = `newUUID` byte for byte. `SplitID` does not check the GUID by design (storage checks after); the PDP builder is lenient on purpose (mirrors .NET) | `internal/guid` with `Valid` for storage and api, `New` for `storagetest`. **`formdata` must not import it**: `formdata/doc.go:18` states no dependency beyond the standard library, so its 7-line `newUUID` stays. **Do not add `instance.ID`/`ParseID`** to the public package for sharing. Leave `authorization` alone |
| D10 | **looks alike, different purpose** | `instance/*.go` vs `api/instances_wire.go:15-175` | null handling, numeric enums (legitimate) | keep both; add the reflection coverage test (shown passing today). Moving the wire shape into `instance` would add exported API: no |
| D11 | `marshalMembers` vs `problem.MarshalJSON`: **true duplicate**; `authorization/encode.go` and `instance/extra.go`: **different purpose** | `appfiles/metadata.go:46-69` (`marshalMembers` L48); `api/problem.go:24-71`; `authorization/encode.go:15-85`; `instance/extra.go:19-80` | the first two write ordered members with `json.Marshal` values; `encode.go` rewrites string escapes (.NET `JavaScriptEncoder`, escapes `+` etc.); `extra.go` merges unknown members. Wiring the `+` escape into global data is a parity feature, not a refactor | skip. At most an ordered-object writer shared by `api` and `appfiles` (new leaf `internal/dotnetjson`); not worth a step |
| D12 | **true duplicate** | `register/party.go:31-55`; `profile/profile.go:56-81` | same algorithm (number, numeric string, or name; `ToLower` map vs `EqualFold` slice); register also accepts `organization` | optional generic helper; two leaf packages would import a third: no cycle. Not worth its own step |
| D13 | **looks alike, different purpose** (claim name constants: true duplicate of 4 strings) | `auth/principal.go:57-125` vs `authorization/subject.go:32-85`, `xacml.go:101-119` | verified claims into a typed principal vs. ordered claims from the payload for XACML | do not touch: `authorization` is unwired by decision |
| D14 | `&s` helpers **true duplicates**; `""` to nil **true duplicates of each other** | `&s`: `accessmanagement_test.go:17`, `register/client_test.go:182`, `api/instances_helpers_test.go:81`, `api/helpers_test.go:52` (`strPtr`), `accessmanagement/details.go:169` (`boolPtr`), `authorization/xacml.go:132` (`str`); `deref`: `register/owner.go:53`, `accessmanagement/parties.go:94` (identical); `""`-to-nil: `validation/validation.go:174`, `register/party.go:123` (closure), `api/instances_wire.go:162` (`optString`, missing from the report) | `new(expr)` compiles on go 1.27 (verified: `new("x")`, `new(3 > 2)`). The `""`-to-nil trio must stay (different semantics from `&s`) | replace `&s` helpers with `new(expr)` (compiler checked, trivial); leave the rest |
| D15 | **true duplicate** (api x2, app) and **superset** (auth) | `auth/authtest_test.go:23-90` (rotating keys, richer); `api/helpers_test.go:81-100`; `api/instances_helpers_test.go:79-95,141-155`; `app/app_test.go` (`rsa.GenerateKey` in 5 files in total) | the three copies serve the same discovery and JWKS document with `k1` and sign RS256 | `internal/auth/authtest` (non-test package, imports go-jose and `httptest`, must not import `auth`): no cycle. Starts from the `auth` version. Overlap **B** (api tests), **A** (app tests) |
| D16 | **true duplicate** x4, **diverged** x1 | `register|profile|accessmanagement/integration_test.go:16-35`, `authorization/integration_test.go:20-40` (skip when unreachable, `authenticationLevel=3`); `storage/integration_test.go:47-90` (Fatal, no level, trims, `TEST_USER_ID`) | skip vs fatal; all are `//go:build integration` | `internal/localtest` with the same tag works (all importers are tagged). Cannot be run here. Low value |
| D17 | **diverged duplicate** (low value) | `instance/instance_test.go:72,190`; `register/client_test.go:176`; `storage/storage_test.go:303,313`; `api/instances_helpers_test.go:248,294,345`; fixture readers in 5 packages | different signatures (`mustMap(t,string)` vs `mustMap([]byte)`), `sameBody` falls back to string equality, `api.normalize` masks guids and times; `decode` in `accesstoken_test.go:103` is a JWT decoder (unrelated name clash) | skip |
| D18 | **diverged duplicate** (tests only) | `httptest.NewServer` in `register/client_test.go` (1), `profile_test.go` (3), `accessmanagement_test.go` (3), `storage_test.go` (5), `authorization/client_test.go` (5), `httpx_test.go` (12) | each records what it needs | skip; revisit after D1 |

Public-package check: no step in the plan adds an exported helper to `formdata`, `validation`, `app`, `instance` (the report's
`instance.ParseID`/`ID`, `instance.AppResponse` and `internal/guid` use by `formdata` are rejected above). `internal/platform/*`
imports today: `register` and `httpx` import nothing; `profile -> register`; `accessmanagement -> profile, register`;
`storage -> instance, httpx`; `storagetest -> instance, httpx, storage`; none imports `internal/api`, and no step adds
that edge. `internal/api -> formdata, instance, appfiles, auth, config, httpx, accessmanagement, profile, register, storage`;
`app -> internal/api` and the others. New edges in the plan: `register|profile|accessmanagement -> httpx`,
`register -> instance` (D8), `storage|api -> internal/guid` (leaf), `api|app -> appfiles` (existing). No cycle.

## Conventions check

| Topic | Variants exist as described? | Sites that would change |
|---|---|---|
| Constructor | yes; storage takes `Options` (not `Config`), `accesstoken.NewGenerator(Config)`, `auth.NewValidator(url, ...Option)` (no error), `api.NewCDNOrgs`; `authorization.NewClient` has 0 callers | rename `storage.Options` to `Config`: 1 non-test, 9 test sites; `Config.HTTP` field: new, 0 existing; others 0. Cosmetic: skip |
| Interface placement | yes | consumer-side `deps.go` would move 5 interfaces; no behaviour gain: skip |
| Fakes | yes (Fail vs Err; call recording differs: `GetCalls`, `Calls`, `Tokens`, `Requests`, `Multi`) | `register.NewFake|Fake` 7 test lines, `profile` 10, `accessmanagement` 8, `storagetest.New` 7, `authorization` fakes 0 |
| Caller token | yes, as described | see C10 (15 production + ~120 test lines for explicit argument) |
| PlatformAccessToken | yes, three shapes (D4) | 3 provider types, 1 adapter (`app.go:288`); only 2 clients use it |
| Errors | yes | 1 handler site (`api/instances.go:114`), 2 `httpx.StatusOf` in handlers, 3 tests |
| Logging | `httpx` logs at debug, the logger is never passed; handlers use keys `instance`, `element`, `party`, `user`, `what`, `status`, `error` as stated | wiring `WithLogger`: 1 site (`app/app.go:236`) plus 3 more clients after D1; renaming log keys is a separate cosmetic change |
| Ids | yes | with the rejected `instance.ID` none; party id `int` vs `string` in `register.Owner`, `authorization.InstanceRef`: disappears with D8 |
| Limits | yes (8 values) | the 3 ported clients |
| Base URLs | yes | disappears with D1 (D2) |
| Integration tests | yes: 5 files tagged; Skip vs Fatal differs only in storage | 1 file |
| Package docs | not re-checked (cosmetic) | - |
| Pointer literals | six `&s` helpers plus three `""`-to-nil helpers; the latter are not covered by `new(expr)` | about 30 test lines |

## Decisions the owner must take

1. **C10, how the caller's token is passed** (also decides C3's fake).
   - Context only: one source (the request principal), the fake reads it as the client does; delete `WithUserToken` and the
     second source; no signature change (smallest). A second identity (M3 service owner) gets a separate, differently named
     client or method so it cannot be confused with the user path.
   - Explicit `token string` after `ctx`: every call site shows its identity, a detached context cannot lose it silently, fakes
     assert it; but 15 production and ~120 test lines change, the hooks' loader must carry the token, and a wrong variable
     (a service-owner token) compiles.
   - Audit under "the user's token, unchanged, on every Storage call": easier with **context only and the override removed**,
     because the proof is two greps (nothing but the principal is ever read; no other token source exists) and one fake rule.
     Explicit arguments need a review of every call site, and the audit repeats with every new call. If M3 needs a service-owner
     token, make it a separate method so "user calls" stay provable.
2. **C1 statuses**: keep .NET parity (404 for any failure, fixed body) or answer 502 for 5xx/outage; keep the Go 403 for a
   lookup 401 (the .NET branch is dead).
3. **C7 cross-user cache**: accept (documented, as .NET) or bypass the cache for lookups of users other than the caller.
4. **C8 numbers**: request budget and per-attempt timeouts, and whether attachment routes are exempt.
5. **C6 cap**: page cap and what to do beyond it (error).

## Work plan (confirmed items only)

Scope rules for every lane: keep exported signatures of the package unless the lane says otherwise; `go vet`, `gofmt`,
`go test -race ./...` green per lane; one commit per lane; lanes are listed with the files they own. Overlaps with reports A
and B are named; the merged plan must serialise the lane that shares a file.

**Step 0, owner decisions** (above), nothing to code.

**Step 1, independent, all parallel (disjoint directories)**

| Lane | Owns | Resolves | Must not |
|---|---|---|---|
| 1a `httpx` | `internal/httpx/*` | C5 (timeout after options), C2 (same-host-only `CheckRedirect` on the default client; expose one constructor of the default client), C4 (reject `.`, `..`, empty segment, `%`, `\` in `Path`) | rename `Path` to `Segments`; add logging; touch any client |
| 1b `storage` | `internal/platform/storage/storage.go`, `storage_test.go`, `storagetest/*` | C6 (page cap, repeat detection, `PageSize` on the fake), C3 (fake: token rule behind an option off by default, `Calls` with token) | change the `API` interface; add `instance.ParseID`; touch `internal/api`; implement the token rule before decision 1 (write it to the chosen convention) |
| 1c `profile` | `internal/platform/profile/*` | C7 hygiene (copy or document read-only, expire on write, size bound, singleflight), C14 (fake returns clones); with C11/C12 after 1a lands (port to `httpx`, `StatusError` kept as a type that unwraps to `*httpx.Error`) | change the cache key (decision 3); change signatures |
| 1d `register` | `internal/platform/register/*` | C11/C12 (port), C14 (fake clones) | remove `StatusError` yet (one handler uses it, lane 3b does) |
| 1e `accessmanagement` | `internal/platform/accessmanagement/*` | C11 (port), C15 (`atoi` wrapper; `TokenPartyID`, `RepresentsSelf` after a grep) | add a PlatformAccessToken (.NET sends none) |
| 1f `authorization` | `internal/authorization/decision.go` (+ test) | C9 | port to `httpx`; touch `client.go`, `encode.go` |
| 1g docs | `docs/m1-*.md`, `README.md` (not `docs/review/*`) | C17 (not the `withHooks` item) | rewrite design docs; overlaps B if B edits `m1-handlers-notes.md` |

Lanes 1c-1e depend on 1a only for the default redirect policy and for compile-time use of existing `httpx` API (no new
`httpx` API is needed), so they can start with 1a and merge after it. Each keeps the tree compiling because exported
signatures stay. 1c, 1d, 1e touch separate directories; the three cross-package test users (`register.NewFake` in
`accessmanagement` tests, `profile` fake in `internal/api` tests) keep working because the fakes keep their API (clones are
behaviour-compatible: no test asserts pointer identity; run the full suite).

**Step 2, after decisions, parallel with each other but serial with report B's `internal/api` lanes**

| Lane | Owns | Resolves | Must not |
|---|---|---|---|
| 2a api errors | `internal/api/instances.go`, `instances_test.go` (the lookup and its test) | C1 (fixed body, `err` to the log, statuses per decision 2); switch the one `register.StatusError` use to `httpx.StatusOf`/sentinel, then delete the three `StatusError` types (C12) | rewrite other handlers; **overlap B**: `instances.go` is also B's file |
| 2b token convention | per decision 1: context-only touches `internal/platform/storage/storage.go`, `app/app.go:236-246`, `storagetest/fake.go`, `internal/api/instances_helpers_test.go` (`m1Env`: strict fake + assert every recorded token equals `e.token()`); explicit-argument is a single serial lane over storage, fake, `internal/api/*`, `app/*` and ~120 test lines | C10, C3 (enabled in tests) | split it across agents if explicit arguments are chosen; **overlap B, A** (api tests, `app`) |
| 2c deadlines and logging | `internal/api/api.go` (middleware), `app/app.go` (server, `WithLogger` on the clients) | C8 (budget per decision 4), C15 (`WithLogger` wiring; log the signing certificate expiry in `platformAccessToken`) | set a global 10 s per attempt; touch attachment routes' timeouts; **overlap B** (`api.go`), **A** (`app.go`) |

**Step 3, knowledge to its owner (serial inside, one lane at a time)**

| Lane | Owns | Resolves | Must not |
|---|---|---|---|
| 3a appfiles accessors | `internal/appfiles/*` (add `DataTypes()`, `ProcessDefinition()`; `hasLogic` = non-empty `classRef`) | C13 (D6, D7) | change the JSON the pass-through writes; **overlap B** (`appfiles`) |
| 3b consumers | `internal/api/instances_model.go`, `index.go`, `globaldata.go`; `app/hooks_startup.go`, `app/hooks.go` (drop `DataTypeInfo`) and their tests | C13: delete the ad hoc structs, `globaldata.partyTypesAllowed` reads the model | start before 3a; **overlap A** (`app`), **B** (`api`) |

**Step 4, small cleanups (parallel, only after the files are free of A/B lanes)**

- 4a `internal/api/stubs.go`, `instances_common.go:54`, `index.go:117`, `resources.go:175`, `internal/auth/principal.go`: C16 (overlap B).
- 4b `register/owner.go` + `api/instances.go:137`: C18/D8 (`OwnerOf` returns `instance.InstanceOwner`) and `api/instances_wire_test.go` (new): the reflection coverage test (overlap B).
- 4c test helpers: `internal/auth/authtest` (D15) adopted by `auth`, `api`, `app` tests; `&s` helpers to `new(expr)` (D14, test files and `details.go`, `xacml.go`). Overlap A, B (test files).
- 4d `internal/guid` (`Valid`, `New`) used by `storage`, `storagetest`, `api` (D9): optional, only if 2b touches those lines anyway.

Not planned (not confirmed, or not worth it): `Segments`, `instance.ParseID`/`ID`, `internal/dotnetjson`, `internal/localtest`
and `jsontest`, `httpxtest`, `<pkg>test` fake packages, a `deps.go`, renaming `storage.Options`, porting the PDP client,
`session.go`, `orgdata.go`, replacing `WithUserToken` before decision 1, any change to `internal/authorization` other than C9.

Ordering notes for the merged plan: lane 1a must merge before the ported clients are released (C2 is only covered once they
use the `httpx` default client); 2c should merge no later than the `httpx` port (retries raise the worst-case latency
without a request deadline); 2a must follow 1d (it deletes `register.StatusError`); 3b follows 3a; 2b is the only lane
that cannot be split.

### Where this plan overlaps A and B (for merging)

- Metadata and data type models, `hasLogic`, `DataTypeInfo` (D6), `partyTypesAllowed` (D7): A (`app/hooks*.go`), B (`api/instances_model.go`, `index.go`, `globaldata.go`, `appfiles`).
- BPMN reading (D7, C13): A (`app/hooks_startup.go`), B (`api/instances_model.go`).
- UUID/GUID (D9): A (`formdata/rowid.go` stays), B (`api` `guidRe`, three uses).
- "Is form data" rule (`isForm`, `HasAppLogic`, `hasLogic`): A, B.
- Problem-details writers (D11): B (`api/problem.go`); only the ordered-object duplication, skipped here.
- Test helpers (D14-D17): all three; B owns `internal/api` test files, A owns `app` and public package tests.
- `internal/api/instances.go`, `api.go`, `instances_common.go`, `stubs.go`, `index.go`, `resources.go`: lanes 2a, 2b, 2c, 4a, 4b share files with B; `app/app.go` (2b, 2c) with A.
