# M4 part 5, WP T1 result: service owner token sources

Done 2026-12-13, worktree `app-lib-go-m2`. Plan: [`design/m4.md`](../design/m4.md) section 5 (T1; O16 and O17 take the
recommended defaults). Paths `NET/` = `altinn-studio` `src/App/backend/src/` at `c2519eb667` (`Core/` =
`Altinn.App.Core/`), as in the plan.

> **The Maskinporten source has NEVER BEEN RUN AGAINST REAL MASKINPORTEN**, and must not be: not test Maskinporten, not
> production, no real client registration, no real key, no tt02/at22. Everything below was run against in-process
> fakes (`httptest`) on this machine. The owner ruled anything else out for this research.

## What was built

| What | Files |
| --- | --- |
| One token cache for every source: single flight (one fetch for N concurrent callers, which outlives a caller that gives up), refresh a margin before `exp`, failures never kept, a token that arrives already inside the margin is an error (`ErrTokenExpired`), HTTP errors stripped of body and headers so a server echoing a token cannot put it into an error | `internal/platform/orgtoken/cache.go` |
| The localtest source moved onto that cache (margin stays 60 s, O16); behaviour otherwise unchanged | `internal/platform/orgtoken/orgtoken.go` |
| Maskinporten grant client: settings file (with reload), JWT-bearer assertion signed RS256 with the app's JWK, well-known issuer as `aud`, grant `POST {authority}/token`, retry policy, token response checks | `internal/platform/maskinporten/settings.go`, `client.go` (new package) |
| Maskinporten service owner source: grant, then `GET {ApiAuthenticationEndpoint}exchange/maskinporten`, cached with .NET's 30 s margin | `internal/platform/orgtoken/maskinporten.go` |
| Selection and the start-up log line | `internal/platform/orgtoken/select.go`; `app/app.go` (`processClients` only: the old inline localtest branch replaced by `orgtoken.FromConfig`); `internal/config/config.go` (one key, `AppMaskinportenFile`) |
| Strict fake Maskinporten + fake Authentication exchange | `internal/platform/maskinporten/maskinportentest/fake.go` |
| Tests | `internal/platform/maskinporten/client_test.go`, `settings_test.go`; `internal/platform/orgtoken/maskinporten_test.go`, `select_test.go`; `app/orgtoken_select_test.go` |

No new dependency (go-jose v4 was already one).

### Selection (`orgtoken.FromConfig`)

In .NET's order (`NET/Core/Features/Maskinporten/MaskinportenClient.cs:162-165`):

1. **localtest** when `GeneralSettings__HostName`, without a port, is `local.altinn.cloud` or `altinn3local.no`
   (case-insensitive, `NET/Core/Internal/RuntimeEnvironment.cs:22-36`): `/Home/GetTestOrgToken` on the origin of
   `PlatformSettings__ApiStorageEndpoint`, as today. A Maskinporten file is then not even read: the runners write a
   local client into the secrets directory on every localtest-v2 run (`LT/CONVENTIONS.md:442-452`), so "settings
   present" cannot be what picks Maskinporten on localtest.
2. **maskinporten** when `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME` is set: the file is read at start and must be
   usable, or the app does not start (as .NET's start-up check outside localtest,
   `NET/Core/Features/Maskinporten/MaskinportenSettingsStartupCheck.cs:150-156`).
3. **none**: the source is nil and `process/next` and `process/resume` answer 501 as before
   (`internal/api/process.go:141`); with a workflow engine configured a warning says so.

One info line at start, always:

```
level=INFO msg="service owner token source" source=localtest detail=http://local.altinn.cloud:8000/Home/GetTestOrgToken
level=INFO msg="service owner token source" source=none detail="not localtest and RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME is not set"
level=INFO msg="service owner token source" source=maskinporten detail="client client-1 at http://127.0.0.1:34443/maskinporten/, exchange at http://local.altinn.cloud:8000/authentication/api/v1/exchange/maskinporten (NEVER RUN AGAINST REAL MASKINPORTEN)"
```

(captured from `TestServiceOwnerTokenSourceIsLogged`; the Maskinporten authority there is the test's fake.)

### Settings

The settings names were checked in the .NET source, and they are not the ones in the brief. The monorepo backend
(`c2519eb667`) reads the client **only** from the provisioned file. It does not bind `MaskinportenSettings__*`
environment variables, and it has no fixed `maskinporten-settings.json`
(`NET/Core/Features/Maskinporten/Extensions/ServiceCollectionExtensions.cs:40-53`,
`NET/Core/Internal/ProvisionedSecrets/ProvisionedSecretFiles.cs:20-23`, `ProvisionedSecrets.cs:282-299`). The code says
this is deliberate: "There is deliberately no way for the app to configure those credentials". Go does the same:

| Variable | Meaning |
| --- | --- |
| `RUNTIME_APP_SECRETS_DIR` | the secrets directory (also holds the app codes file) |
| `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME` | the file name inside it. A path, `.` or `..` is refused (`ProvisionedSecretFile.cs:137-145`). The runners and the operator name it `maskinporten-settings.json` |
| `PlatformSettings__ApiAuthenticationEndpoint` | exchange base (`…/authentication/api/v1/`) |
| `PlatformSettings__SubscriptionKey` | `Ocp-Apim-Subscription-Key` on the exchange, when set |
| `GeneralSettings__HostName` | localtest detection (above) |

File content (`NET/Core/Features/Maskinporten/Models/MaskinportenSettings.cs`):

```json
{ "MaskinportenSettings": { "authority": "https://…/", "clientId": "…", "jwk": { "kty": "RSA", "use": "sig", "kid": "…", "alg": "RS256", "n": "…", "e": "…", "d": "…", "p": "…", "q": "…", "qi": "…", "dp": "…", "dq": "…" } } }
```

`jwkBase64` (standard base64 of the JWK JSON) can be used instead of `jwk` and wins when both are set (`:64-86`). The
names are matched case-insensitively. As in .NET, all twelve JWK members must be non-empty (`:172-194`). Go also
requires an RSA private key of at least 2048 bits that passes `rsa.PrivateKey.Validate`. Error messages name fields and
never values.

**Reload (O17, yes):** like the app codes file, the file is read again at most once a second. A changed file that cannot
be used is not taken, and the last good settings stay in use (`File.ReloadError`). A rotated key is used for the next
grant. A token already cached is kept until it expires, as in .NET, whose cache key is the scopes and not the key.

**app-lib 8** reads `{AppSettings:RuntimeSecretsDirectory}/maskinporten-settings.json` instead
(`LT/reviews/2026-10-23-app-maskinporten.md:46`). Go does not read that layout.

### The grant (RFC 7523), compared with .NET

A sonnet subagent captured what .NET sends by running `JsonWebTokenHandler.CreateToken` from
`Microsoft.IdentityModel.JsonWebTokens` 8.17.0 (the version the backend restores through
`Microsoft.IdentityModel.Protocols.OpenIdConnect` 8.17.0) on the descriptor of `MaskinportenClient.GenerateJwtGrant`
(`:388-408`). The capture ran in a scratch console app, offline apart from the NuGet restore:

| | .NET (captured) | Go |
| --- | --- | --- |
| header | `{"alg":"RS256","kid":"<jwk.kid>","typ":"JWT"}` and nothing else | same (go-jose; `kid` set explicitly) |
| alg when the JWK says `"alg":"RS512"` | still RS256 (the credentials' algorithm wins) | RS256 always |
| claims | `aud, iss, exp, iat, scope, jti, nbf` | the same seven |
| `aud` | issuer from `{authority}.well-known/oauth-authorization-server`, resolved as a relative URL against the authority; fallback authority + `/` (`:523-650`) | same, including the relative resolution |
| `iss` | `clientId` | same |
| `iat`, `nbf`, `exp` | integers. `nbf` = `iat` (added by the handler, not by the app). `exp` = `iat` + 120 | same |
| `scope` | split on whitespace, de-duplicated, ordinal sort, single spaces (`Models/MaskinportenTokenRequest.cs:35-60`) | same (`FormatScopes`) |
| `jti` | `Guid.NewGuid()` | random v4 UUID (`internal/guid`) |
| request | `POST {authority.Trim('/')}/token`, `application/x-www-form-urlencoded`, `grant_type`, `assertion` (`:247-252,416-423`) | same, no other form fields, no charset parameter |
| response | `access_token` (must be a JWT), `token_type`, `expires_in`, `scope`, all required (`Models/MaskinportenTokenResponse.cs:16-34`) | same; expiry from the JWT's `exp`, as .NET (`JwtToken.ExpiresAt`) |
| scopes asked for | `altinn:serviceowner`, `…/instances.read`, `…/instances.write` | same (`orgtoken.DefaultScopes`) |

### The exchange, compared with .NET (`:281-336`)

`GET {ApiAuthenticationEndpoint without trailing /}/exchange/maskinporten`. The request adds `?test=true` when the org
is `ttd` (case-insensitive, `:294-297,379`), and carries `Authorization: Bearer <Maskinporten token>` and
`Ocp-Apim-Subscription-Key`. The response body is the raw Altinn JWT. Go caches the result until `exp` − 30 s
(`MaskinportenRefreshBefore`, `:28,668-669`; O16). A token that arrives with less than 30 s left is
`ErrTokenExpired`, both the Maskinporten token and the exchanged one (`:705-711,734-740`).

## Verified (all against fakes, `go test`)

The fake (`maskinportentest`) is stricter than localtest's fake Maskinporten, which does not verify the signature
(`LT/localtest/Maskinporten/MaskinportenApi.cs:113`). It refuses anything that deviates in one point, and
`TestFakeIsStrict` proves that for each rule:

- signature: RS256, verified with the registered public key that `kid` names. Header members exactly `alg, kid, typ`
  with `typ` `JWT`.
- claims exactly the seven above. `aud` is one string equal to the well-known issuer, which the fake deliberately makes
  different from the authority. `iss` is the client id. `iat` is within 10 s of now, `nbf` = `iat`, and `exp − iat` is
  in (0, 120]. `exp` is in the future. `scope` is sorted, de-duplicated and single-spaced. `jti` is a GUID that has
  not been used before (replay is refused).
- `Content-Type` exactly `application/x-www-form-urlencoded`, form fields exactly `grant_type` and `assertion`, no
  query.
- registered keys can expire. An unknown `kid` (a rotated-out key) and an expired key are `invalid_grant`.
- the exchange requires a bearer signed by the fake Maskinporten and not expired by Authentication's clock, the exact
  subscription key header (or none), the exact query (`test=true` for ttd, nothing otherwise), and the
  `altinn:serviceowner` scope.

Tests and what they show:

| Test | Shows |
| --- | --- |
| `TestGrantMatchesDotNetAssertion` | header and claims as in the table above; token expiry from the JWT |
| `TestEveryGrantHasANewJTIAndWellKnownIsCached` | new `jti` per grant; well-known read once, again after 12 h |
| `TestAudienceFallsBackToAuthority`, `TestAuthorityWithoutTrailingSlash` | fallback `aud`, 30 s failure window, recovery; .NET's relative-resolution quirk reproduced |
| `TestInvalidGrantIsNotRetried`, `TestKeyErrors` | 400 `invalid_grant` (wrong client, unknown kid, expired key, wrong key under the kid, 5 min clock skew) surfaces code and description, one request, no retry |
| `TestRetryPolicy` | 502/503/504 and connection errors are retried twice, each time with a **new assertion** (new `jti`). 500 and 4xx are not retried. `WithRetries(0)` turns retries off. Cancelling during backoff stops the retries |
| `TestBadResponsesDoNotLeak` | non-JSON, missing members, an opaque or `exp`-less access token, and error bodies that echo the assertion: errors say what is wrong and never repeat the body |
| `TestRotatedKeyIsUsed`, `TestFile_Reload` | a rotated key is used on the next grant. A broken file keeps the last good settings |
| `TestMaskinportenSourceEndToEnd`, `…OtherOrg` | grant → exchange → Altinn token (`urn:altinn:org` ttd), bearer, subscription key, `?test=true` only for ttd, cached |
| `TestMaskinportenSourceSingleFlight` | 30 concurrent callers: 1 grant, 1 exchange |
| `TestMaskinportenSourceRefreshMargin` | the token is reused until 30 s before `exp`, then replaced |
| `TestMaskinportenSourceErrors` | `invalid_grant` and exchange 401 are not cached (the next call succeeds). Exchange 503 is retried (httpx GET policy) and 500 is not. A non-JWT exchange answer, an exchanged token inside the margin, and a Maskinporten token inside the margin (then no exchange is made) are errors. Authentication refuses an expired bearer. No error contains the token |
| `TestParseSettings_*`, `TestLoadFile_*` | file format, case-insensitive names, `jwkBase64` wins, every error names fields and never key material |
| `TestFromConfig_*`, `TestIsLocaltestHost`, `TestServiceOwnerTokenSourceIsLogged` | the selection order, a localtest host wins over a (even broken) Maskinporten file, none → nil source, an unusable file stops `app.New`, the log line |
| existing `orgtoken` tests | the localtest source unchanged on the shared cache, plus `TestLocaltestTokenWithinMarginIsAnError` |

Run:

```sh
gofmt -l .                                   # nothing
go vet ./...                                 # clean
go test -race -count=1 ./internal/platform/... ./internal/config/... ./app/...   # ok
```

A quick mutation check: with the assertion lifetime changed to 3 minutes, `TestGrantMatchesDotNetAssertion` fails on
the fake's `exp - iat must be in (0, 120] s, got 180`.

## Not verified

- **Anything against real Maskinporten or a real Authentication.** That includes whether real Maskinporten accepts this
  exact assertion, what it actually answers for an error, and whether the real exchange returns a raw JWT body. The
  fake's behaviour is modelled on .NET's client and RFC 7523, not on observed Maskinporten traffic.
- The run against localtest's fake Maskinporten and the real Authentication exchange on the default stack (WP T2, which
  depends on the stack switch S2). It will prove only the call shape, because that fake does not check signatures.
- The `process/next` flow end to end with the Maskinporten source. Only the source was tested. The process routes use
  it through the same `orgtoken.Source` interface as the localtest source.
- Whether .NET sends an empty `Ocp-Apim-Subscription-Key` header when no key is configured (see the oddities below).

## Differences from .NET

| | .NET | Go |
| --- | --- | --- |
| Retry | none on the grant or the exchange | grant: up to 2 retries on transport errors and 502/503/504, each with a new assertion (a repeated `jti` would be refused). Exchange: the httpx default (2 retries on transport errors and 502/503/504, GET) |
| Maskinporten token cache | cached separately per scopes (`:174-224`) | not cached. Only the exchanged token is (the Maskinporten token is only used for the exchange) |
| Well-known refresh | background service every 12 h (`MaskinportenWellKnownRefreshService.cs:24,60`) | checked inline: an issuer older than 12 h is read again on the next grant. A failure keeps the last good issuer |
| Token requests supported | scopes, `consumer_org`, `resource`, system user (`MaskinportenTokenRequest.cs:67-151`); `IMaskinportenClient` is public for app code | plain service owner token with fixed scopes only. No app-facing Maskinporten client yet |
| Start without a file, outside localtest | the host stops | the app starts with no source (501) when `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME` is unset. It does not start when the variable is set and the file is unusable |
| Localtest host detection | strips the port, accepts `altinn3local.no` | now the same (before T1 Go compared the whole `HostName` with `local.altinn.cloud` only) |
| Key size | not checked at load (IdentityModel is expected to refuse < 2048 bits at signing time; not verified) | refused at load |
| Errors | response bodies can be put in exception messages (see the oddities below) | never any body, token, assertion or key |
| Subscription key header | added even when not configured (see the oddities below) | only when configured |

## For docs/dotnet-oddities.md

Candidates. Ids are left to the owner of that file (the plan's next free id was A13, and A13–A27 are already earmarked
by the plan). Area: Tokens. Shared test for all of them: n/a. Frontend: -. Paths `NET/` as above.

1. **The grant's error and parse paths put the whole response body into the exception message.**
   `.NET:` `NET/Core/Features/Maskinporten/MaskinportenClient.cs:446-448` (non-2xx: `…: {content}`) and `:456-459`
   (invalid JSON: `Maskinporten replied with invalid JSON formatting: {content}`). On a 2xx whose JSON does not
   deserialize, for example a missing `scope`, the content includes the access token, so the token ends up in the
   exception and in whatever logs it. `Go port:` differs: only the status, the OAuth `error` and a clipped
   `error_description` are kept, and never the body (`TestBadResponsesDoNotLeak`). `Assessment:` looks like a bug
   (credential in logs), although it needs a malformed answer from Maskinporten.
2. **The JWK's `alg` and `use` are required, and then `alg` is ignored.**
   `.NET:` `Models/MaskinportenSettings.cs:172-194` refuses a JWK with an empty `use` or `alg`, but
   `MaskinportenClient.cs:403` always signs with `SecurityAlgorithms.RsaSha256`. Captured: a JWK with
   `"alg":"RS512"` gives a header with `RS256`. `Go port:` mirrors both (the twelve members are required, RS256
   always). `Assessment:` quirk. The required `alg` suggests a choice that does not exist.
3. **An authority without a trailing slash loses its last path segment in the well-known lookup.**
   `.NET:` `MaskinportenClient.cs:635`: `new Uri(new Uri(authority), ".well-known/oauth-authorization-server")`.
   `https://host/maskinporten` resolves to `https://host/.well-known/…`, the fetch fails, and the fallback
   (`:621-625`) adds the slash. The token URL uses `authority.Trim('/') + "/token"` (`:247`), so the two disagree on
   what the authority means. `Go port:` mirrors (`TestAuthorityWithoutTrailingSlash`). `Assessment:` quirk that turns
   into a wrong `aud` whenever the issuer is not the authority. `LT/CONVENTIONS.md:444` already warns that "the
   trailing slash matters".
4. **The token endpoint is taken from the authority, not from the well-known document.**
   `.NET:` `MaskinportenClient.cs:247` builds `{authority}/token`, although the document it fetched for `aud` names
   `token_endpoint`. `Go port:` mirrors. `Assessment:` quirk. It works for Maskinporten's own layout and for
   localtest's fake.
5. **`Ocp-Apim-Subscription-Key` is added to the exchange even when no key is configured.**
   `.NET:` `MaskinportenClient.cs:302-305` calls `TryAddWithoutValidation(SubscriptionKeyHeaderName,
   _platformSettings.SubscriptionKey)` unconditionally. Whether a null or empty value sends an empty header was not
   verified at runtime. `Go port:` differs: the header is sent only when set, as by the other Go platform clients.
   `Assessment:` probably harmless; inconsistent with the other clients.
6. **A27 (plan) settled as far as the source shows:** the debug lines `:216` and `:289` log a `JwtToken`, whose
   `ToString` masks the signature (`Models/JwtToken.cs:103`, header and payload stay readable). The token is
   therefore not usable from the log, but its claims are there. `MaskinportenTokenResponse.ToString`
   (`Models/MaskinportenTokenResponse.cs:39`) goes through the same masking. Item 1 is the real leak.

## For docs/to-discuss.md

1. **Selection order differs from the plan's wording.** T1 in the plan says "Maskinporten when the secrets file is
   configured, else localtest". Implemented: localtest host first (.NET's order), then Maskinporten. With the plan's
   order, every localtest-v2 run would switch to Maskinporten, because the runners always write a local client there.
   T2 already plans for this: it sets `GeneralSettings__HostName` to something else.
2. **Settings names.** The brief asked for `maskinporten-settings.json` / `MaskinportenSettings__*`. The monorepo .NET
   reads neither name directly. It reads only `$RUNTIME_APP_SECRETS_DIR/$RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME`, by
   design. app-lib 8 reads `{AppSettings:RuntimeSecretsDirectory}/maskinporten-settings.json`. Go follows the monorepo.
   Should Go also accept app-lib 8's layout, or environment overrides for development?
3. **Unusable file stops the start.** Go mirrors .NET outside localtest. The alternative is to start with no source
   (501) and log an error. Owner's call.
4. **Retry policy.** Go retries where .NET does not (above). Is a retry on the grant wanted, given that Maskinporten
   counts requests per client? Should the exchange's 500 be retried?
5. **No app-facing Maskinporten client.** .NET apps call `IMaskinportenClient` for their own APIs (scopes,
   `consumer_org`, `resource`, system user, `UseMaskinportenAuthorisation`). `maskinporten.Client` could become that
   API. Not in M4.
6. **Never against real Maskinporten.** Any later step that wants evidence beyond the fakes, for example a test client
   in test Maskinporten, needs the owner's explicit decision, a registered client and key handling. This WP did none of
   that.
