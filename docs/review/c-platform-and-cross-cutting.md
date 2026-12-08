# Review C: platform clients, authorization, and duplication across the module

Reviewed at commit `8825386` (frozen checkout `.worktrees/app-lib-go-review`), on 2026-12-08. Scope: `internal/httpx`,
`internal/platform/**`, `internal/authorization`, plus the whole module for duplication and conventions. `go vet` is
clean, and `go test -race ./...` passes. Paths are relative to the module root. Where a finding says "confirmed", a
throwaway test in a scratch copy of the module showed it.

## Summary

1. The layering is sound: `instance` holds the Storage models, `internal/platform/*` holds one package per upstream, and `internal/api` holds the handlers. Each platform package is small and readable, and each comment points to its .NET source.
2. The main structural debt is the HTTP layer, which exists eight times. `httpx` is the only hardened copy, and only Storage uses it. Register, Profile, Access Management, the PDP client, the token refresher, the CDN org list and the JWKS fetch each have their own copy, and the copies differ in limits, error types and excerpts.
3. The token conventions are not unified. Storage reads the token from the context, and from two different sources. The other clients take it as a parameter, and the PDP client takes a `*auth.Principal`. The Storage fake checks no token at all, so no handler test can catch the property that `design/authorization.md` depends on.
4. Some app knowledge (data types, `partyTypesAllowed`, BPMN tasks) is decoded ad hoc in 4–5 places, mostly inside `internal/api`, and the copies disagree on what counts as a task. The handler wire DTOs repeat the `instance`, `register` and `profile` models field by field.
5. I found no data race, no logged token and no token sent on the wrong request. The real problems are two leaks (upstream error text to clients, platform headers on redirects) and some unbounded behaviour (pagination, the profile cache, per-request latency). All of them can be fixed in small steps, and the refactor below can be split across parallel agents.

## Findings

Severity counts: security 3 (one latent), bug 3, design 7, smell 5.

### C1 · security · confirmed: upstream error text and internal addresses are sent to the client on `POST /instances`

`internal/api/instances.go:113-120` writes `"Cannot lookup party: "+err.Error()` for any failure of `lookupOwner`. The
Register errors embed the upstream body: `register.StatusError.Error()` (`internal/platform/register/client.go:33-35`)
holds up to 300 bytes of the response. A transport error carries the internal URL. A scratch test gave:

```
404 "Cannot lookup party: register: unexpected status 500: {\"internal\":\"stack trace at ... host reg-db-01.internal\"}"
404 "Cannot lookup party: register: GET parties/530001: Get \"http://10.255.255.1:1/register/api/v1/parties/530001\": context deadline exceeded"
```

A Register 5xx or an outage is also answered as **404**, so the client blames the party, not the platform. .NET writes
`PlatformHttpException.Message` the same way, so the leak copies .NET behaviour. It is still a leak.

**Proposed change.** `ErrPartyNotFound` and `StatusError{404}` give 404 with a fixed text. 401 gives 403, as today.
Anything else gives 502 problem+json, and `err` goes only to the log. Make it a rule (conventions table, *errors*) that
the `Error()` text of a platform error never reaches a response body. Size: small.

### C2 · security · confirmed: `PlatformAccessToken` and the subscription key follow a cross-host redirect

Every platform client uses `net/http`'s default redirect policy:

- `internal/httpx/httpx.go:94`
- `internal/platform/register/client.go:76`
- `internal/platform/profile/profile.go:166`
- `internal/platform/accessmanagement/client.go:71`
- `internal/authorization/client.go:58`

Go removes `Authorization` on a redirect to another host, but copies custom headers. A scratch test with a 302 from
"Register" and "Storage" to another host name: the target received `PlatformAccessToken: PAT` and
`Ocp-Apim-Subscription-Key: SUBKEY`, and did not receive the user token. The upstreams are trusted, so this is a
defence-in-depth gap. A misconfigured gateway or a compromised upstream would get the app's platform identity.

**Proposed change.** Set `CheckRedirect: func(...) error { return http.ErrUseLastResponse }` on the one shared client
(after C11 this is `httpx` only). A 3xx then becomes an `*httpx.Error`. Size: small.

### C3 · bug · confirmed: the Storage fake ignores the token and the id shape, so handler tests cannot catch the security property

`design/authorization.md` depends on one invariant: every Storage call carries the user's token, unchanged.
`storagetest.Fake` (`internal/platform/storage/storagetest/fake.go:48-56`, every method) never looks at the context.
The real client returns `storage.ErrNoToken` (`internal/platform/storage/storage.go:151-161`), and the handler then
answers 502 (`internal/api/instances_common.go:63-75`, status 0). The fake succeeds. So a handler that calls Storage
with a detached or wrong context passes every test. The id shape differs too: the fake gives 404 for `"1/not-a-guid"`,
and the real client gives a plain error, which becomes 502 (confirmed). Hard delete also differs: the fake removes the
instance (`fake.go:215`), while Storage keeps it marked (`docs/m1-storage-notes.md` §4.1).

**Proposed change.** Give the fake the same token rule as the client. With the C10 convention that is a `token`
argument; until then, a `TokenFromContext` option, which `m1Env` sets to read `auth.FromContext`. Make the fake return
`ErrNoToken` and record `Calls []Call{Op, Token, InstanceID}`, so a test can assert "every Storage call carried the
caller's token". Export the id parsing as `instance.ParseID` (see the GUID cluster) and use it in both the client and
the fake. Size: small–medium.

### C4 · design · confirmed: `httpx.Request.Path` is joined with `url.JoinPath`, which resolves `..` and decodes `%2F`

`internal/httpx/httpx.go:115-117` documents "segments are not escaped: pass them already safe". `httpx.go:137` uses
`base.JoinPath`. With the base `http://h/storage/api/v1/`, the path `instances/1/../../../../register/api/v1/parties/5`
becomes `http://h/storage/register/api/v1/parties/5`, and `a%2Fb` becomes `a/b`. The other clients have the same
property: `url.JoinPath` in `register/client.go:122` and `profile/profile.go:176`. No route can use it today: Storage
validates party ints and GUIDs (`storage.go:396-433`), and Register and Profile take ints. But the API invites the next
caller (data type names, a resource id, an org) to pass request input.

**Proposed change.** Replace `Path string` with `Segments []string`. Reject an empty segment, `.`, `..` and any segment
containing `/`, and escape each segment with `url.PathEscape`, setting `RawPath`. Size: small.

### C5 · bug · confirmed: `httpx.WithTimeout` is lost when `WithHTTPClient` comes after it

`httpx.go:54-62` copies `c.hc` and sets the timeout. `WithHTTPClient` (`httpx.go:52`) then replaces `c.hc`. The doc
comment says WithTimeout "overrides the timeout of a client given with WithHTTPClient", but in that order the 50 ms
timeout was ignored and the call took 300 ms. `WithHTTPClient(nil)` followed by `WithTimeout` panics.

**Proposed change.** Store `timeout *time.Duration` in `Client`, and apply it in `New` after all options have run.
Size: small.

### C6 · bug · confirmed: `QueryInstances` follows `next` links without a bound

`storage.go:221-235` loops for as long as Storage returns a non-null `next`. A test server that always returned a `next`
link was fetched 51 times before it stopped by itself. A Storage bug, or a `next` link that repeats its own query, makes
a handler loop until the request context ends. There is no such context today (C8), so the loop never ends. The fake
never paginates (`fake.go:149-167`), so no test covers it.

**Proposed change.** Cap the pages (for example 100, or `count`-based). Stop with an error when the continuation query
repeats. Let `storagetest.Fake` paginate with a page size option, so that the contract test exercises the loop. Size:
small.

### C7 · design · confirmed: `profile.Cached` never evicts, shares pointers and stampedes, and its key ignores the caller

`internal/platform/profile/profile.go:229-269` has four problems:

- **No eviction.** The map grows with every user id ever looked up, and expired entries are only overwritten.
  `displayName` (`internal/api/instances.go:405-418`) adds ids of *other* users, every `lastChangedBy` on the active
  list.
- **No singleflight.** 20 concurrent misses for one user made 20 upstream calls.
- **Shared pointer.** One `*UserProfile` is handed to every caller. No caller mutates it today.
- **The key ignores the token.** It does in .NET too, but here `displayName` calls `GetUserProfile(callerToken,
  otherUserID)`. A profile that user A's request put in the cache is served to user B's request, even if Profile would
  refuse B. Only `Party.Name` is used, but `design/authorization.md` risk 2 says cached data must never be served across
  users.

**Proposed change.**

1. Return a copy.
2. Evict expired entries on write, and add a size bound.
3. Add singleflight per user id.
4. Either restrict the cache to lookups where `userID == token's urn:altinn:userid`, with `displayName` bypassing it, or
   record the exception in `design/authorization.md`.

Size: medium.

### C8 · design · from reading: no latency budget for the platform calls of one request

`httpx` allows 30 s per attempt and 3 attempts, plus backoff: about 90 s for one Storage call
(`httpx.go:25-26,141-159`). Register, Profile and Access Management allow 30 s each. `displayName` makes one serial
Register or Profile call per distinct `lastChangedBy`. `http.Server` has only `ReadHeaderTimeout`
(`app/app.go:167-171`), and nothing derives a deadline from the request. One slow upstream holds a handler for minutes.

**Proposed change.** Add a per-request deadline in the API middleware (for example 30 s, configurable). Set the
per-attempt timeout to about 10 s and retries to 1. Size: small.

### C9 · security (latent) · from reading: the authentication-level check fails open on an unparsable obligation

`internal/authorization/decision.go:74-117`: `toInt` turns unparsable text into 0, so an obligation value like `"abc"` or
`""` means "minimum level 0", and the request is permitted. `Convert.ToInt32` in .NET throws, which denies with a 500.
`EvaluateMulti` (`decision.go:134-148`) also sets echoed actions that were never requested to true, as .NET does. That is
harmless only if callers look up requested keys alone. The package is not wired in, but it should be safe when it is.

**Proposed change.** An unparsable level denies, with the obligation's raw value as the required level. Have
`EvaluateMulti` ignore keys that are not in `actions`, or document the .NET quirk at the call site. Size: small.

### C10 · design · from reading: four conventions for passing the caller's token

- **Storage.** Two context sources. `storage.WithUserToken` (`storage.go:94`) wins over `Options.TokenFromContext`
  (`storage.go:151-161`). `WithUserToken` is used only by tests, and a context carrying it silently overrides the
  principal for the rest of the call tree.
- **Register, Profile, Access Management.** `token string` argument (`register/client.go:40-42`,
  `profile/profile.go:133`, `accessmanagement/client.go:38`).
- **PDP.** `*auth.Principal` (`authorization/authorizer.go:16-22`).
- **Token refresh.** Explicit argument (`internal/api/session.go:27`).

M3 workflow callbacks will need a service-owner token on some Storage calls, so the choice matters.

**Proposed change.** One convention: an explicit `token string` right after `ctx` on every platform client method,
Storage included. This is what .NET does with `StorageAuthenticationMethod` per call. Every call site then shows which
identity it uses, fakes can record and assert it (C3), and `WithUserToken` and `TokenFromContext` go away. Size:
medium (13 Storage methods, about 10 handler call sites, the fake, tests).

### C11 · design · from reading: eight hand-written HTTP clients

See cluster D1. The copies differ in ways that matter:

- **Body limits** (64, 8, 8, 32, 8, 16 MiB, 1 MiB, 64 KiB). All but `httpx` truncate silently, so an oversized answer
  becomes "unexpected end of JSON input".
- **Error excerpts.** 512 bytes, UTF-8-safe, in `httpx/errors.go:49-57`. 300 bytes, not UTF-8-safe, elsewhere.
- **Retry and logging.** Only `httpx` has retry and logging.
- **Header names.** Repeated as literals.

Each package says "not shared with internal/httpx on purpose: this package was written while that helper was being
built" (`register/client.go:60`, `profile/profile.go:150`, `accessmanagement/client.go:55`,
`authorization/client.go:44`).

**Proposed change.** Build all of them on `httpx` (steps 2–3 below). Size: medium.

### C12 · design · from reading: five error types for a non-2xx answer

The types are `httpx.Error` (`httpx/errors.go:24`), `register.StatusError` (`register/client.go:28`),
`profile.StatusError` (`profile/profile.go:32`), `accessmanagement.StatusError` (`accessmanagement/client.go:24`), and
the PDP's string-wrapped `ErrPDPUnavailable` (`authorization/client.go:106`). Handlers use `httpx.StatusOf` for Storage
and `errors.As(*register.StatusError)` for Register (`internal/api/instances.go:115`). See the conventions table for the
proposal. Size: small once C11 is done.

### C13 · design · from reading: app metadata and BPMN are decoded in 4–5 places, which disagree on what a task is

See clusters D6 and D7.

- `app/hooks_startup.go:35-55` counts `task` and every `*Task` element (`userTask`, `serviceTask`) as a task.
- `internal/api/instances_model.go:197-247` reads only `<task>`.

A hook registered on a `userTask` passes the startup check, but the handlers never see that task. `partyTypesAllowed`
is decoded per request by rebuilding and re-marshalling the whole metadata (`internal/api/globaldata.go:171-181`),
although `appModel` already holds it (`instances_model.go:114`).

**Proposed change.** Give `appfiles` typed accessors (`DataTypes()`, `PartyTypesAllowed()`, `Process()` returning a
parsed definition), and delete the ad hoc structs. The comment at `instances_model.go:18-20` already asks for this.
Size: medium.

### C14 · smell · confirmed: fakes ship in the production packages and behave inconsistently

- `register/fake.go`, `profile/profile.go:272-304`, `accessmanagement/client.go:118-160` and `authorization/fake.go` are
  exported production code. Only Storage has its fake in a separate `storagetest` package.
- `register.Fake` and `profile.Fake` return their stored pointer. A caller's change leaks into later calls (confirmed:
  the second `GetParty` returned the mutated name). `accessmanagement.Fake` clones its parties.
- Failure injection is `Err error` in four fakes and `Fail func(op) error` in Storage's.
- Call recording uses five shapes: `GetCalls []int`, `Calls []int`, `Calls []string`, `Tokens []string`,
  `Requests` and `Multi`.

**Proposed change.** See the conventions table. Size: medium.

### C15 · smell · from reading: exported API that nothing outside its package uses, and options that are never wired

**`httpx`.** These are used only in tests: `WithBackoff`, `WithRetries`, `WithMaxBodySize`, `WithHTTPClient`,
`IsStatus`. `WithLogger` is never passed (`app/app.go:213`), so platform calls are not logged at all. That is an
operational gap more than a smell.

**`storage`.** `WithUserToken` and `ErrNoToken` are used only in tests. Handlers call 7 of the 13 `API` methods.
`UpdateProcess`, `UpdateProcessAndEvents`, `UpdateDataValues`, `UpdatePresentationTexts`, `DeleteData` and
`QueryInstances` (other than through `ActiveInstances`) are exercised only by the contract test. Keep them if M3 is
near; otherwise drop them until needed.

**`accesstoken`.** `Header` and `Generator.Apply` are unused, and three clients write the literal
`"PlatformAccessToken"`. `Credentials.NotAfter`, `NotBefore` and `KeyID` are unused, and the generator signs with an
expired certificate without a word: log the expiry at startup in `app.platformAccessToken`.

**`register`, `profile`, `accessmanagement`.** `profile.MaskUserProfile` and `accessmanagement.FindParty` are unused.
`ToParties`, `ContainsPartyWithAccess` and `register.MaskSSN` are exported but used only inside their own package.
`accessmanagement.UserInput.TokenPartyID` (`details.go:80`) is set by two callers and never read.
`Details.RepresentsSelf` is never read.

**Trivial wrappers.** `accessmanagement/details.go:14` (`atoi`), `storagetest/contract.go:134` (a hand-written `atoi`),
`storage/helpers_test.go:5` and `internal/api/helpers_test.go:239` (`jsonUnmarshal`). Size: small.

### C16 · smell · from reading: comments and responses that tell history or the roadmap

- **"Written while" comments.** The four comments listed in C11.
- **History comments.** `internal/api/stubs.go:5` ("M0 cannot answer: it needs Storage, the PDP…", although the PDP is
  no longer used) and `internal/auth/principal.go:5` ("reduced to what M0 needs").
- **Roadmap labels in responses.** Milestone labels are sent to clients in 501 problem bodies:
  `stubs.go:22-23` (`"milestone":"M1"` for `validate` and `process/next`, which are M2 and M3 work),
  `instances_common.go:54`, `index.go:117` and `resources.go:175`. A response should not carry an internal plan.

**Proposed change.** Explain *why* in comments, and give 501 a fixed text without milestone extensions. Size: small.

### C17 · smell · from reading: docs that contradict the code

**`docs/m1-storage-notes.md`**

- §6 marks the subscription key and the certificate path "**missing**" from config. Both are now in `internal/config`.
- §3 and §6 say to use `gen.Apply` as an `httpx` hook "for Register/Access Management". Register does not use `httpx`,
  Access Management sends no PlatformAccessToken, and `app/app.go:266` passes `gen.Token` through an adapter.

**`docs/m1-authorization-notes.md`**

- §1.1 ("What handlers code against") and the §3.5 handler snippet contradict `design/authorization.md`, which says
  `internal/authorization` is not wired in. The doc needs a banner.
- §5 says `internal/config` has only `Platform{Storage, Register, Profile, Authentication, Authorization}`. That is out of
  date.
- The last paragraph asks to replace `placeholderProfile` and `placeholderParty`. That is done: neither exists any more.

**`docs/m1-foundation-notes.md` §4** recommends `withHooks`, which `golangci-lint` reports as unused
(`app/app.go:75`). Either the wiring changed or the doc did not follow it. I did not check which.

**`docs/m1-handlers-notes.md:123`** cites "design/authorization.md question 1". That file has risks, not numbered
questions.

**`README.md`**

- The M0 section ("about 4,400 lines", "It stops at `POST /instances`, which answers 501") describes the state before
  M1.
- "Suggested next step: M1 … against Storage, Register, Profile and the PDP" contradicts the 2026-12-08 decision in the
  same file.

Size: small.

### C18 · smell · from reading: the model fields of upstream types are repeated in hand-written copies

See clusters D8–D10. `register.Owner` (`register/owner.go:10-16`) is `instance.InstanceOwner` without `Extra`, and is
copied field by field at `internal/api/instances.go:138-141`. `authorization.InstanceRef` (`request.go:58-69`) holds five
fields of `instance.Instance`. The api wire types (`internal/api/instances_wire.go`, 23 fields in `wireData` alone)
repeat `instance.DataElement` and friends, with different null handling. Nothing checks that a field added to
`instance` reaches the response. Size: medium (see D10).

## Duplication clusters

| # | What | Locations | Differences (most correct copy in **bold**) | Proposed single home and API |
|---|---|---|---|---|
| D1 | HTTP client plumbing: build URL, set headers, send, bounded read, status check, excerpt | **`internal/httpx/httpx.go:84-225`**; `internal/platform/register/client.go:121-170`; `internal/platform/profile/profile.go:172-224`; `internal/platform/accessmanagement/client.go:65-115`; `internal/authorization/client.go:52-124`; `internal/api/session.go:17-48`; `internal/api/orgdata.go:43-110`; `internal/auth/validator.go:162-177` | `httpx`: retry, per-attempt timeout, `max+1` overflow check, typed errors, UTF-8-safe 512 B excerpt, redacted URL, debug log. Others: no retry; 30 s (10 s for session, orgs, JWKS); silent truncation at 8/8/32/8/16 MiB, 64 KiB, 1 MiB; 300 B excerpt with or without "..." and not UTF-8-safe; session needs a trailing slash (`endpoint+"refresh"`) | `httpx` for all platform calls; the JWKS fetch may stay (different trust boundary). Move `session.go`'s refresher to `internal/platform/authentication` and `orgdata.go`'s CDN client to `internal/platform/orgs`, both on `httpx` |
| D2 | Base URL normalisation | `internal/config/config.go:288-291` (already adds the trailing `/`); `storage/storage.go:140-143`; `register/client.go:78`; `profile/profile.go:168`; `accessmanagement/client.go:73`; `authorization/client.go:60`; `auth/validator.go:56`; `api/session.go:28` | Each re-normalises differently; session relies on the trailing slash | **`httpx.New`** (`url.Parse` + `JoinPath`); clients pass the config value through |
| D3 | Platform header names and token header | `"Ocp-Apim-Subscription-Key"`: `storage.go:173`, `register/client.go:142`, `profile/profile.go:189`, `accessmanagement/client.go:91`, `authorization/client.go:22`. `"PlatformAccessToken"`: `storage.go:136`, `register/client.go:150`, `profile/profile.go:197`, `accesstoken/generator.go:19`. `"Bearer "+tok`: `storage.go:170`, `register/client.go:139`, `profile/profile.go:186`, `accessmanagement/client.go:88`, `api/session.go:32` | Accept is `application/json, application/xml` for Storage (.NET parity) and `application/json` elsewhere | `httpx.WithSubscriptionKey(key)`, `httpx.WithRequestHook(gen.Apply)` (uses `accesstoken.Header`), bearer per the C10 convention via `httpx.Request.Token` |
| D4 | PlatformAccessToken provider shape | `storage.Options.PlatformAccessToken func() (string, error)` (`storage.go:103`); `register.Config`/`profile.Config` `func(ctx) (string, error)` (`register/client.go:53`, `profile/profile.go:143`); `accesstoken.Generator.Token()`/`Apply` (`generator.go:89,107`); adapter `app/app.go:266` | Three signatures for one value; `Apply` (the one with the right shape for a hook) is unused | **`httpx.RequestHook`**, filled by `gen.Apply` |
| D5 | Error type for a non-2xx answer, and excerpt/truncate | **`httpx/errors.go:24-96`**; `register/client.go:28-35,165-170` (`StatusError`, `truncate`); `profile/profile.go:32-39,219-221`; `accessmanagement/client.go:24-32,103-106`; `authorization/client.go:106,119-124` (`truncate`) | `httpx.Error` carries headers, problem details and method/URL; the others carry status + body only; the PDP's is a string | `*httpx.Error` for every non-2xx; package sentinels (`register.ErrPartyNotFound`, `profile.ErrNotFound`, `authorization.ErrPDPUnavailable`) wrap it with `%w` so `httpx.StatusOf` works everywhere |
| D6 | Data type model decoded from `applicationmetadata.json` | `internal/api/instances_model.go:23-33` (`dataType`); `internal/api/index.go:267-303` (`statelessType`, `dataTypeLogic`); `app/hooks_startup.go:15-26` + `app/hooks.go:261` (`DataTypeInfo`); `internal/appfiles/metadata.go:189-206` (typed only for marshalling) | `classRef` as `string` vs `*string`; `hasLogic` defined three ways (non-empty classRef / non-nil classRef / non-null appLogic) | **`appfiles.Files.DataTypes() []appfiles.DataType`** with `AppLogic *AppLogic{ClassRef, AutoCreate, AllowAnonymousOnStateless}`, `TaskIDs`, `TaskID`; methods `HasAppLogic`, `BoundTo` |
| D7 | `partyTypesAllowed` and BPMN tasks | `partyTypesAllowed`: `internal/api/globaldata.go:171-181` (per request, re-marshals the metadata), `internal/api/instances_model.go:114`; type `accessmanagement.PartyTypesAllowed` (`parties.go:137`). BPMN: `app/hooks_startup.go:35-55` (token scan, `task` and `*Task`), **`internal/api/instances_model.go:181-247`** (typed, `<task>` only, start event, first task, actions) | Different task sets; per-request decode | `appfiles.Files.PartyTypesAllowed()` (type moves to `appfiles`, `accessmanagement` takes it as input) and `appfiles.Files.ProcessDefinition()` (the api parser, extended to `userTask`/`serviceTask` if wanted); `app` uses its task ids |
| D8 | Party / instance owner / user profile models | **`register.Party`** (`register/party.go:59-72`); `api.wireParty` (`instances_wire.go:27-36`, subset); `register.Owner` (`owner.go:10-16`) vs **`instance.InstanceOwner`** (`instance/instance.go:102-109`) vs `api.wireOwner` (`instances_wire.go:17-24`); **`profile.UserProfile`** (`profile.go:85-97`) vs `api.userProfileView`/`settingPreference` (`globaldata.go:185-210`) | Views exist for .NET member order / subset (legitimate); `register.Owner` has no reason to exist | `register.OwnerOf` returns `instance.InstanceOwner`; the views stay in `api` but live next to a test that fails when the source model gains a field (reflection over JSON tags) |
| D9 | Instance id and GUID | `instance.SplitID` (`instance/instance.go:59-69`, no GUID check); `storage.instancePath`/`isGUID` (**`storage.go:396-433`**); `api.guidRe` + `instanceRef.id()` (`instances_common.go:16,86`); `authorization.InstanceRef.ID` "party/guid or only guid" (`request.go:58-69,111-116`, `strings.Split` without check); GUID generation `storagetest/fake.go:71-77` and `formdata/rowid.go:9-15` (identical), `formdata/rowid.go:17` (`emptyGUID`) | Only the Storage copy validates both halves | `instance.ID{PartyID int; GUID string}` with `ParseID(string) (ID, error)` (validates the GUID), `String()`; `internal/guid` with `New()` and `Valid()` used by `formdata`, `storagetest`, `instance`, `api` |
| D10 | Instance/data element response shape vs Storage model | `instance/*.go` (omitempty, `Extra`) vs `internal/api/instances_wire.go:17-160` (nulls written, numbers for enums) | Legitimate difference in null handling; risk is drift | Keep both shapes, but move the wire shape to `instance` (unexported writer, e.g. `instance.AppResponse(in)`) or add a field-coverage test in `api` |
| D11 | .NET-compatible JSON writing | `internal/authorization/encode.go:15-85` (`JavaScriptEncoder` escaping); `internal/appfiles/metadata.go:46-69` (`marshalMembers`, ordered object); `internal/api/problem.go:24-71` (hand-ordered problem); `instance/extra.go:19-80` | `m1-foundation-notes.md` open question 3 (the `+` escape in global data) is already solved by `authorization.Marshal` | `internal/dotnetjson`: `Marshal(v)` (escaping), `Object` (ordered members); `api` uses it for global data and problems, `appfiles` for metadata |
| D12 | Enum read as number or name | `register/party.go:31-55` (`PartyType`), `profile/profile.go:56-81` (`UserType`) | Same algorithm, map vs slice of names | Small generic helper `internal/dotnetjson.UnmarshalEnum[T ~int](b, names map[string]T)` |
| D13 | JWT claims read twice | `internal/auth/principal.go:57-62,65-118` (verified token, `map[string]any`); `internal/authorization/subject.go:32-82` (re-decodes the payload unverified, ordered) and claim constants `xacml.go:101-119` | Different needs (ordered claims for XACML); constants duplicated | `auth` exports the claim names (`auth.ClaimUserID`, …) and keeps the raw payload on `Principal`; `authorization.ClaimsFromPayload(p.Payload)` |
| D14 | `deref` / pointer helpers | `register/owner.go:53`, `accessmanagement/parties.go:94` (`deref`); `accessmanagement/details.go:169` (`boolPtr`); `authorization/xacml.go:132` (`str`); tests `sp` (`accessmanagement_test.go:17`, `register/client_test.go:182`, `api/instances_helpers_test.go:75`), `strPtr` (`api/helpers_test.go:52`); `validation/validation.go:174` and `register/party.go:123` (`""` → nil, different semantics) | — | Go 1.26+ `new(expr)` replaces every `&s` helper (verified on the module's Go 1.27); keep one `deref` only if still needed after D8 |
| D15 | Test identity provider (RSA key, OIDC, JWKS, signer) | `internal/auth/authtest_test.go:23-90`; `internal/api/helpers_test.go:81-100`; `internal/api/instances_helpers_test.go:79-95,141-155`; `app/app_test.go:152-205` | Four copies, each generating a 2048-bit key per environment | `internal/auth/authtest` (non-test package): `NewIssuer(t) *Issuer` with `URL()`, `Token(claims)`, `UserToken(userID, partyID, level)` |
| D16 | Localtest integration helpers | `register/integration_test.go:16-34`, `profile/integration_test.go:16-30`, `accessmanagement/integration_test.go:19-35`, `authorization/integration_test.go:20-40`, `storage/integration_test.go:47-90` | Skip vs Fatal when the stack is down; `authenticationLevel=3` vs none; only Storage trims whitespace and reads `TEST_USER_ID` | `internal/localtest` (build tag `integration`): `URL()`, `UserToken(t, user, level)`, `OrgToken(t, org)`; always `t.Skip` when unreachable |
| D17 | JSON comparison and fixtures in tests | `instance/instance_test.go:72,190` (`jsonEqual`, `mustMap`); `register/client_test.go:176` (`mustMap`); `storage/storage_test.go:303` (`sameBody`); `api/instances_helpers_test.go:242,288,339` (`decode`, `normalize`, `sameJSON`); fixture readers `accessmanagement_test.go:19`, `profile_test.go:17`, `register/client_test.go:35`, `accesstoken_test.go:86`, `authorization/golden_test.go:13`, `api/globaldata_test.go:22` | `api.normalize` ignores volatile members, the rest compare exactly | `internal/testutil/jsontest`: `Equal(t, got, want []byte, ignore ...string)`; fixture readers stay local (5 lines each, not worth a package) |
| D18 | Fake platform HTTP servers in client tests | `register/client_test.go`, `profile/profile_test.go`, `accessmanagement/accessmanagement_test.go`, `storage/storage_test.go`, `authorization/client_test.go`, `httpx/httpx_test.go` | Each records headers and paths its own way | After D1, `internal/httpx/httpxtest.Server` that records requests and serves canned answers |

## Conventions

| Topic | Variants found | Proposed convention |
|---|---|---|
| Constructor | `httpx.New(url, ...Option)`; `storage.New(Options)`; `register/profile/accessmanagement.New(Config) (*HTTPClient, error)`; `authorization.NewClient(Config)` + `NewService(Decider)`; `accesstoken.NewGenerator(Config)`; `auth.NewValidator(url, ...Option)` (no error); `api.NewCDNOrgs(org, url) OrgDirectory`; `storagetest.New()` vs `register.NewFake(...)` | Platform clients: `New(cfg Config) (*Client, error)`, where `Config` is a struct named `Config` and holds `HTTP []httpx.Option` for transport tuning. Functional options only in `httpx`. Return concrete types |
| Interface placement and names | Provider-side `storage.API`; provider-side `register.Client`/`profile.Client`/`accessmanagement.Client` interfaces with an `HTTPClient` struct; `authorization.Client` is a *struct* next to `Authorizer`/`Decider` interfaces; consumer-side `api.TokenRefresher`, `api.OrgDirectory`, `api.DataHooks` | Providers export the concrete `*Client`. `internal/api` declares the narrow interfaces it uses in one file (`api/deps.go`: `Storage`, `Register`, `Profile`, `Parties`, `Orgs`, `Refresher`). Fakes satisfy them structurally |
| Fakes | `storagetest.Fake` (separate package, `Fail func(op)`, `Calls []string`); in-package exported `register.Fake`, `profile.Fake`, `accessmanagement.Fake`, `authorization.Fake` with `Err`, assorted call slices; aliasing vs cloning | One `<pkg>test` package per client (`registertest`, `profiletest`, …): `New(seed...)`, `Err error` or `Fail func(op string) error` (pick `Fail`), `Calls []Call{Op, Token, Args}`, always return copies, enforce the same input validation and token rule as the client |
| Caller token | Context with two sources (Storage); `token string` argument (Register, Profile, Access Management); `*auth.Principal` (PDP); explicit argument (refresher) | Explicit `token string` after `ctx` on every platform method (C10). No token in context values outside `internal/auth` |
| PlatformAccessToken | `func()`, `func(ctx)`, `Apply` hook | `httpx.RequestHook` (`gen.Apply`) |
| Errors | `*httpx.Error`; three `StatusError` types; string-wrapped sentinel; prefixes `storage <op>:`, `register:`, `profile:`, `accessmanagement:`, `authorization:` | Non-2xx is `*httpx.Error`. Package sentinels wrap it. Wrap as `fmt.Errorf("<pkg> <operation>: %w", err)`. Handlers decide status with `errors.Is` / `httpx.StatusOf` and never write `err.Error()` to a response |
| Logging | `httpx` only (debug, discarded since no logger is wired); handlers use keys `instance`, `element`, `party`, `user`, `what`, `status`, `error` | One `*slog.Logger` passed to every client through `httpx.WithLogger`. Keys: `instance_id`, `data_element_id`, `party_id`, `user_id`, `status`, `duration`, `error`. Upstream 4xx at Info, 5xx and transport errors at Warn in the client and Error in the handler that gives up |
| Ids | Instance id string `party/guid` everywhere, plus `api.instanceRef{PartyID int, GUID}` and `authorization.InstanceRef.ID` "or only guid"; party id `int` (register, auth, api) vs `string` (instance, `register.Owner`, `authorization.InstanceRef.OwnerPartyID`) | `instance.ID` value type (D9). Party ids are `int` in Go APIs and `string` only in wire structs. Go naming `ID` is already consistent (no `Id` found) |
| Limits and timeouts | See D1 | `httpx` defaults; the body limit is an error, never a silent truncation |
| Base URLs | See D2 | Config guarantees the trailing slash; clients do not normalise |
| Integration tests | All `//go:build integration` and `TestIntegration*` (consistent); Skip vs Fatal differs | Keep the tag and names; `t.Skip` through `internal/localtest` (D16) |
| Package docs | Present on every package (`accessmanagement`'s is in `parties.go`, `accesstoken`'s in `credentials.go`) | Fine; put them in the file named after the package when files are moved |
| Pointer literals | Six helpers (D14) | `new(expr)` |

## Refactoring order

Each step leaves `go test -race ./...` green. Within a step, the lanes touch disjoint files and can go to parallel
agents.

**Step 1: additive groundwork and urgent fixes (4 lanes)**

- **Lane 1a: `internal/httpx/*`.** Fix C5 (timeout order) and C2 (`CheckRedirect`). Add `Segments` with validation
  (C4, keeping `Path` for now), `WithSubscriptionKey`, a `Token` field that sets the bearer, `ErrBodyTooLarge`, and
  `httpxtest`.
- **Lane 1b: new packages only.** Create `internal/guid`, `internal/dotnetjson` (copy of `authorization/encode.go` plus
  `appfiles.marshalMembers`), `internal/auth/authtest`, `internal/localtest` and `internal/testutil/jsontest`, each with
  its own tests.
- **Lane 1c: `internal/api/instances.go` only.** Fix C1. Coordinate with reviewer B's lane if that file is also in
  their plan.
- **Lane 1d: `docs/*.md`, `README.md`.** Fix C17.

**Step 2: port the clients to `httpx` (5 lanes, one package directory each)**

Keep `Config`, `New` and the exported method signatures, so `app/app.go` and `internal/api` do not change.

- **Lane 2a: `register/`.** Internals on `httpx`. `StatusError` stays as a thin wrapper of `*httpx.Error` for now.
- **Lane 2b: `profile/`.** The same, plus the C7 cache fixes.
- **Lane 2c: `accessmanagement/`.** The same, plus removal of `atoi` and the unused fields after a grep.
- **Lane 2d: `authorization/`.** The same, plus C9, and use of `dotnetjson` (delete `encode.go`).
- **Lane 2e: `storage/` and `storagetest/`.** Fix C6, use `instance.ParseID` and `guid` (add `ParseID` to `instance` in
  this lane), and give the fake the token rule behind an option that is off by default (C3), with a paginating fake.

**Step 3: unify the cross-package contracts (1 lane, serial)**

This lane touches `app/app.go`, `internal/api/*` and every client's signature, so it cannot be split.

1. C10: the explicit token. Remove `WithUserToken` and `TokenFromContext`, and switch the fake to the strict token check.
2. C12: replace the `StatusError` types with sentinels around `*httpx.Error`.
3. D4: PlatformAccessToken through `gen.Apply`.
4. Wire the logger.
5. C8: the request deadline.
6. Move the consumer interfaces to `internal/api/deps.go`.

**Step 4: move knowledge to its owner (2 lanes, then 1)**

- **Lane 4a: `internal/appfiles/*`.** Add `DataTypes()`, `PartyTypesAllowed()` and `ProcessDefinition()` (D6, D7),
  moving the parser from `api/instances_model.go` by copy. Add new `internal/platform/authentication` and
  `internal/platform/orgs` packages from `api/session.go` and `api/orgdata.go` by copy (D1).
- **Lane 4b: `<pkg>test` fake packages.** One per client (C14), added next to the in-package fakes, which stay for now.
- **Then one lane** on `internal/api/*`, `app/*` and tests. Switch to the new accessors, clients and fake packages.
  Delete the ad hoc structs, the copied files and the in-package fakes. `register.OwnerOf` returns
  `instance.InstanceOwner` (D8).

**Step 5: test and cleanup (parallel by directory)**

Adopt `authtest`, `localtest` and `jsontest` (D15–D17). Replace the pointer helpers with `new(expr)` (D14). Remove the
unused exports (C15) and the comments that tell history (C16). Add the field-coverage test for the wire types (D10).
