# M1 notes: authorization (XACML + PDP client) and the Register, Profile and Access Management clients

Written 2026-12-08. Packages: `internal/authorization`, `internal/platform/register`, `internal/platform/profile`,
`internal/platform/accessmanagement`. Sources of truth (read-only): Altinn/altinn-studio `c2519eb667`
(`src/App/backend/src/Altinn.App.Core`), Altinn/altinn-auth tag `Altinn.Authorization.PEP-v5.0.0`
(`src/pkgs/Altinn.Authorization.PEP`, the version the app references: `Directory.Packages.props`
`Altinn.Common.PEP 5.0.0`), the localtest-v2 emulations (`localtest-research/localtest/localtest/Emulation/`).

Every claim is marked **[golden]** (the Go output equals what the real .NET code produced, see section 4), **[code]**
(read in the source named), **[run]** (a command run against the localtest-v2 stack) or **[unverified]**.

> Status: sections 1.1 and 3.5 describe `internal/authorization`, which is kept but not wired: the runtime never calls the PDP and
> relies on Storage (design/authorization.md). The Register, Profile and Access Management clients are wired in `app.New`.

## 1. API as built

Standard library only. Nothing here depends on `internal/httpx` or `internal/platform/storage` (written at the same
time by another agent): each package has its own small unexported-in-spirit `do` helper over `net/http`. The integration
agent may unify them later; the only shared behaviour is "Bearer token, Accept, optional `Ocp-Apim-Subscription-Key`,
optional `PlatformAccessToken`, 8 MB body cap, error text with a 300 byte body excerpt".

### 1.1 `internal/authorization`

```go
// What handlers code against. Both read the caller's claims from p.Token (the already validated JWT).
type Authorizer interface {
    Authorize(ctx context.Context, p *auth.Principal, req Request) (Decision, error)
    AuthorizeActions(ctx context.Context, p *auth.Principal, inst InstanceRef, actions []string) (map[string]bool, error)
}
func NewService(pdp Decider) *Service                       // Authorizer backed by a PDP
func NewFake(denied ...string) *Fake                        // permit-all + deny list (+ RequiredLevel, Err, call recording)

type Request struct { Org, App, Action string; PartyID int; InstanceGUID, Task string }
type InstanceRef struct { ID, AppID, OwnerPartyID, Task, EndEvent string } // ID "{party}/{guid}" or guid; AppID "org/app"
type Decision struct { Authorized bool; RequiredAuthenticationLevel string }
func (Decision) ForbiddenBody() (body []byte, ok bool)       // {"RequiredAuthenticationLevel":"3"} or no body
func (Decision) FailedObligations() map[string]string        // EnforcementResult.FailedObligations

// The PDP client
type Config struct { BaseURL, SubscriptionKey string; HTTPClient *http.Client }
func NewClient(cfg Config) (*Client, error)
func (*Client) Decide(ctx context.Context, req RequestRoot) ([]Result, error)
func WithForwardedFor(ctx context.Context, v string) context.Context
var ErrPDPUnavailable error                                   // transport error, status != 200, bad body, no "response"

// Building blocks (also public, used by the tests)
func ClaimsFromToken(jwt string) ([]Claim, error)             // ordered claims as .NET sees them
func SubjectAttributes(claims []Claim) []Attribute            // DecisionHelper.CreateSubjectAttributes
func BuildRequest(claims []Claim, r Request) (RequestRoot, error)
func BuildMultiRequest(claims []Claim, inst InstanceRef, actions []string) (RequestRoot, error)
func Marshal(v any) ([]byte, error)                           // JSON bytes identical to System.Text.Json web defaults
func Evaluate(results []Result, claims []Claim) Decision      // ValidatePdpDecisionDetailed
func EvaluateMulti(actions map[string]bool, results []Result, claims []Claim) map[string]bool
```

Semantics a handler needs to know:

* `Authorize` returns a **denied** `Decision` and a non-nil error wrapping `ErrPDPUnavailable` when the PDP gave no
  usable answer. .NET (`AuthorizationClient.AuthorizeAction`, the controllers' private `AuthorizeAction`) treats that as
  "not authorized" and answers a plain **403**, so handlers can do `if errors.Is(err, ErrPDPUnavailable) -> 403`. The
  policy-attribute handler (`AppAccessHandler`, used by `[Authorize(Policy="InstanceRead")]` and friends) instead throws
  `InvalidOperationException("PDP returned null-response")`, a **500**. Context cancellation is returned unwrapped.
* `AuthorizeActions` always returns a map with an entry for every requested action (false on failure). .NET returns an
  **empty** dictionary on a PDP failure and then crashes with `KeyNotFoundException` in `AuthorizationService.AuthorizeActions`
  (a 500). The Go version gives all-false plus the error; decide per handler.
* Task-less actions: instantiate, instance-level policies and data-type `actionRequiredToRead/Write`
  (`DataElementAccessChecker`) send **no** `urn:altinn:task`. Process next / user actions send the current task id
  (`ProcessEngineAuthorizer`, `ActionsController`). `Request.Task == ""` omits it.
* `PartyID` is always sent (even `0`), `InstanceGUID == ""` omits `urn:altinn:instance-id`. Blank org/app/task are omitted.
* `AuthorizeActions` for the process state: pass `Task` for the current task, or `EndEvent` when the process has ended
  (`Task` wins when both are set, as in `MultiDecisionHelper`). Actions to ask: `read`, `write` plus the task's
  `altinn:actions`.
* The request is sent with `x-forwarded-for` only when `WithForwardedFor` put one in the context.

`Fake`: `NewFake("sign")` permits everything except `sign`; `f.RequiredLevel["instantiate"] = 3` makes a principal with
`AuthLevel < 3` get `RequiredAuthenticationLevel: "3"`; `f.Err` simulates an outage; `f.Requests` / `f.Multi` record calls.

### 1.2 `internal/platform/register`

```go
type Client interface {
    GetParty(ctx context.Context, token string, partyID int) (*Party, error)            // ErrPartyNotFound for 401/404/400
    LookupParty(ctx context.Context, token string, l Lookup) (*Party, error)            // *StatusError for anything but 200
}
func New(cfg Config) (*HTTPClient, error)   // Config{BaseURL, SubscriptionKey, PlatformAccessToken func(ctx)(string,error), HTTPClient}
func NewFake(parties ...*Party) *Fake
type Lookup struct{ SSN, OrgNo string }
func OwnerOf(p *Party, externalIdentity *string) instance.InstanceOwner   // InstantiationHelper.PartyToInstanceOwner
func MaskSSN(string) string; func MaskParty(Party) Party // NationalIdentityNumberExtensions.Mask, PartySsnMasking
type PartyType int // Person=1, Organisation=2, SelfIdentified=3, SubUnit=4, BankruptcyEstate=5; reads number or name, writes number
```

`Party` marshals exactly like the frontend's `IParty` (camelCase, `partyTypeName` as a number, nulls written).
`OwnerOf` returns the `instance.InstanceOwner` (`PartyID`, `PersonNumber`, `OrganisationNumber`, `Username`, `ExternalIdentifier`) that goes
into the Storage instance template as it is. For a self-identified party pass the logged-in user's `profile.ExternalIdentity`
(pointer; `nil` = unknown, then the identifier is derived from the name, an empty string stays empty, exactly like
.NET's `??=`).

### 1.3 `internal/platform/profile`

```go
type Client interface { GetUserProfile(ctx context.Context, token string, userID int) (*UserProfile, error) } // ErrNotFound for 404
func New(cfg Config) (*HTTPClient, error)
func NewCached(inner Client, ttl time.Duration) *Cached   // ProfileClientCachingDecorator: by user id, 540 s, success only, token ignored
func NewFake(profiles ...*UserProfile) *Fake
func (*UserProfile) Language() string
func MaskUserProfile(UserProfile) UserProfile
```

`UserProfile` is what `window.altinnAppGlobalData.userProfile` holds (frontend `IProfile`): `userId, userUuid, userName,
externalIdentity, isReserved, phoneNumber, email, partyId, party, userType (number), profileSettingPreference{language,
preSelectedPartyId, doNotPromptForParty, ...}`. **The global data carries it unmasked** (`BootstrapGlobalService`:
`UserProfile = await userProfileTask`, no `PartySsnMasking`), only the app's `GET api/v1/profile/user` masks it.
.NET collapses 404 and every other failure to `null`; Go separates `ErrNotFound` and `*StatusError`.

### 1.4 `internal/platform/accessmanagement`

```go
type Client interface { GetAuthorizedParties(ctx context.Context, token string) ([]register.Party, error) }
func New(cfg Config) (*HTTPClient, error)   // Config{BaseURL, SubscriptionKey, HTTPClient}  (no PlatformAccessToken, see below)
func NewFake(parties ...register.Party) *Fake

// pure logic
func ToParties([]AuthorizedParty) []register.Party                                    // AuthorizedPartyMapper
func ContainsPartyWithAccess(parties []register.Party, partyID int) bool              // PartyListHelper
func FindParty(parties []register.Party, partyID int) *register.Party                 // InstantiationHelper.GetPartyByPartyId
func IsPartyAllowedToInstantiate(p *register.Party, allowed *PartyTypesAllowed) bool
func FilterByAllowedPartyTypes(parties []register.Party, allowed *PartyTypesAllowed) []register.Party
func ResolveSelectedPartyID(cookieValues []string, tokenPartyID int) (id int, unusable bool)

// orchestration = Authenticated.User.LoadDetails
func LoadUserDetails(ctx, Deps{Profile, Register, Parties}, UserInput{Token, UserID, TokenPartyID, SelectedPartyID,
    SelectionUnusable, PartyTypesAllowed}, validateSelectedParty bool) (*Details, error)
type Details struct { UserParty, SelectedParty register.Party; Profile *profile.UserProfile; RepresentsSelf bool;
    Parties, PartiesAllowedToInstantiate []register.Party; CanRepresent *bool }
func (*Details) CanRepresentParty(int) bool; CanInstantiateAsParty(int) bool; ValidateInstantiation(int) InstantiationValidation
```

* **Global data**: `userProfile = details.Profile`, `selectedParty = details.SelectedParty` (BootstrapGlobalService calls
  `LoadDetails(validateSelectedParty: true)` and throws "Couldn't validate selected party" when `CanRepresent == nil`;
  `CanRepresent == nil` happens only when the authorized-party list could not be read). The party-selection redirect in
  `HomeController.GetPartySelectionRedirect` uses `CanRepresent`, `len(PartiesAllowedToInstantiate)` and the profile
  (`DoNotPromptForParty`, application metadata `promptForParty`); all inputs are in `Details`.
* **`GET api/v1/parties?allowedtoinstantiatefilter=`**: `Details.PartiesAllowedToInstantiate` or `Details.Parties`, each
  through `register.MaskParty`. **`POST api/v1/parties/validateInstantiation`**: `Details.ValidateInstantiation(partyId)`
  (messages copied from `PartiesController`). **`PUT api/v1/parties/{id}`** (select party): `CanRepresentParty`/the list.
* The .NET `ValidateSelectedParty` of `AuthorizationClient` (`ContainsPartyWithAccess(GetPartyList(), id)`) is
  `ContainsPartyWithAccess(GetAuthorizedParties(...), id)`. The controller action using it is unroutable in .NET (research 01).
* `FilterByAllowedPartyTypes` **mutates its input like .NET** (it sets `ChildParties` and `OnlyHierarchyElementWithNoAccess`
  on the shared objects), which is why `Details.Parties` (the unfiltered endpoint) already shows the filtered children
  for kept parties, and why `ValidateInstantiation` says "does not represent" for a parent that is only a hierarchy
  element. Test `TestFilterByAllowedPartyTypes` pins this.
* A nil `PartyTypesAllowed` means different things in the two functions, as in .NET: `IsPartyAllowedToInstantiate` allows
  everything, `FilterByAllowedPartyTypes` returns an empty list (the Org/ServiceOwner `CanInstantiate` check uses the
  former, the user list the latter). The metadata of apps built from the templates always has the object.

## 2. Outbound calls

All use `Accept: application/json`. "Token" is the caller's raw JWT (`auth.Principal.Token`) as a bearer, i.e. the
.NET default `StorageAuthenticationMethod.CurrentUser()`; background jobs and service owners would pass another token.
`Ocp-Apim-Subscription-Key` is sent only when `PlatformSettings:SubscriptionKey` is non-empty. "PAT" = `PlatformAccessToken`
header, only when the optional provider returns a non-empty value (localtest and runtime version 9 need none, research 04 0.6).

| Call | Method + URL | Headers | Body | Response | .NET source |
|---|---|---|---|---|---|
| Single decision | `POST {ApiAuthorizationEndpoint}decision` | `Content-Type: application/json; charset=utf-8`, `Accept`, `Ocp-Apim-Subscription-Key`, `x-forwarded-for` (if known). **No bearer, no PAT** | XACML JSON, section 3.1 | `200 {"response":[Result]}`; anything else is "no answer" | `Altinn.Common.PEP` `AuthorizationApiClient.AuthorizeRequest`, `AuthorizationClient.AuthorizeAction` |
| Multi decision | same | same | XACML JSON with `multiRequests`, section 3.2 | `200 {"response":[Result per action]}` with the permitted action ids echoed in `category` | `MultiDecisionHelper.CreateMultiDecisionRequest`, `AuthorizationClient.AuthorizeActions` |
| Authorized parties | `GET {ApiAccessManagementEndpoint}enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true` | `Authorization: Bearer <user JWT>`, `Accept`, `Ocp-Apim-Subscription-Key`. **No PAT** (`GetAsync(token, url, cancellationToken:)` passes none) | none | `200 {"data":[AuthorizedParty]}` (camelCase); non-200 = list unavailable | `AuthorizationClient.GetPartyList`, `AuthorizedPartyMapper` |
| Party by id | `GET {ApiRegisterEndpoint}parties/{partyId}` | Bearer, Accept, subscription key, PAT | none | `200 Party`; 401/404/400 = no such party (null); other = exception | `AltinnPartyClient.GetParty` |
| Party lookup | `POST {ApiRegisterEndpoint}parties/lookup` | Bearer, Accept, `Content-Type: application/json`, subscription key, PAT | `{"ssn":null,"orgNo":"910000000"}` (both properties, the unset one `null`) | `200 Party`; anything else is an exception (`PlatformHttpException`) | `AltinnPartyClient.LookupParty`, `JsonSerializerPermissive.Serialize` |
| User profile | `GET {ApiProfileEndpoint}users/{userId}` | Bearer, Accept, subscription key, PAT | none | `200 UserProfile`; non-200 = null; `userId == 0` is refused before the call | `ProfileClient.GetUserProfile`, `ProfileClientCachingDecorator` |

Not built (not needed by M1): `POST users` (profile by SSN), `GET users/byuuid/{uuid}`, `POST apps/parties/query?fields=id,user.id`
and `POST access-management/parties/query` (party id/uuid by URN), the key-role PDP request
(`GetKeyRoleOrganizationParties`, action `access` on resource `altinn_keyrole_access`), `RegisterERClient`, `PersonClient`.

## 3. XACML request

### 3.1 Wire format (a correction to research 04, see section 8)

`System.Text.Json` with `JsonSerializerDefaults.Web`: **camelCase property names, nulls written, properties in class
declaration order**, `dataType` is the short `"string"`, `issuer` is `"Altinn"` for action/resource attributes and the
**token's `iss`** (or `LOCAL AUTHORITY` when the token has none) for subject attributes. The default `JavaScriptEncoder`
escapes non-ASCII and `" & ' + < > \`` as `\uXXXX` (uppercase hex); `authorization.Marshal` reproduces that, so bytes are
equal. Example (single decision, localtest user 30001, read on an instance in `Task_1`; whitespace added):

```json
{"request":{"returnPolicyIdList":false,"combinedDecision":false,"xPathVersion":null,"category":null,
 "resource":[{"categoryId":null,"id":null,"content":null,"attribute":[
   {"attributeId":"urn:altinn:partyid","value":"530001","issuer":"Altinn","dataType":"string","includeInResult":false},
   {"attributeId":"urn:altinn:instance-id","value":"530001/1dd16477-...","issuer":"Altinn","dataType":"string","includeInResult":false},
   {"attributeId":"urn:altinn:org","value":"ttd", ...}, {"attributeId":"urn:altinn:app","value":"go-form-app", ...},
   {"attributeId":"urn:altinn:task","value":"Task_1", ...}]}],
 "action":[{"categoryId":null,"id":null,"content":null,"attribute":[
   {"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"read","issuer":"Altinn","dataType":"string","includeInResult":false}]}],
 "accessSubject":[{"categoryId":null,"id":null,"content":null,"attribute":[ ...subject attributes, section 3.3... ]}],
 "recipientSubject":null,"intermediarySubject":null,"requestingMachine":null,"multiRequests":null}}
```

Resource attribute order, single decision: `urn:altinn:partyid`, `urn:altinn:instance-id` (`{party}/{guid}`, only with a guid),
`urn:altinn:org`, `urn:altinn:app`, `urn:altinn:task` (blank values left out). All `includeInResult: false`.

### 3.2 Multi decision

Category ids: subject `s1`, resource `r1`, actions `a1..aN` (`includeInResult: true`), `multiRequests.requestReference`
= one `{"referenceId":["s1","aK","r1"]}` per action. Resource attribute order: `urn:altinn:task` **or**
`urn:altinn:end-event` (task wins, end event only when there is no current task), `urn:altinn:instance-id`
(**`includeInResult: true`**; the id as is when it contains `/`, else `{ownerPartyId}/{guid}`), `urn:altinn:partyid`,
`urn:altinn:org`, `urn:altinn:app` (org/app are the two halves of `Instance.AppId`, which must contain exactly one `/`).

### 3.3 How each principal type maps to subject attributes **[golden]**

The XACML subject is built from the token's claims only (`DecisionHelper.CreateSubjectAttributes`); the `Authenticated`
variants are not consulted. `ClaimsFromToken` reproduces the claims the .NET `JwtSecurityTokenHandler` gives:
payload order, one claim per array element, objects as JSON text, booleans as `true`/`false`, `iss` as issuer.
Processing, claim by claim, in payload order (the first matching rule wins):

| Claim | Effect |
|---|---|
| `urn:altinn:orgNumber` | held back: legacy `urn:altinn:organizationnumber` **and** `urn:altinn:organization:identifier-no` |
| `consumer` (Maskinporten `{"authority":"iso6523-actorid-upis","ID":"0192:974760673"}`) | held back: `urn:altinn:organization:identifier-no` = the part after `:`; **`null` value** when the claim has another shape |
| `scope` | appended: `urn:scope`, **the whole space separated string as one attribute** |
| `sid`, `jti` | appended once: `urn:altinn:sessionid` (the first of them wins) |
| `authorization_details` of type `urn:altinn:systemuser` with `systemuser_id` | held back: `urn:altinn:systemuser:uuid` = first id |
| `urn:altinn:userid` / `urn:altinn:person:uuid` / `urn:altinn:partyid` | held back as `urn:altinn:userid` / `urn:altinn:person:uuid` / `urn:altinn:partyid` |
| `urn:altinn:resource` | held back **in the party id slot** (a .NET bug; the intended resource id slot is never filled) |
| `urn:altinn:organization:identifier-no` | held back; also **cancels** the legacy org number pair |
| any other claim whose type starts with `urn:` | appended as is, with the claim's value and issuer (`urn:altinn:authlevel`, `urn:altinn:username`, `urn:altinn:org`, `urn:altinn:authenticatemethod`, `urn:altinn:party:uuid`, ...) |
| everything else (`sub`, `acr`, `amr`, `exp`, ...) | dropped |

After the loop **exactly one** held-back identity is appended, in this priority: person uuid, user id, party id,
system user (clears everything appended before), legacy org number pair, organisation number. So:

| Principal | Typical claims | Resulting attributes (in order) |
|---|---|---|
| End user (ID-porten, localtest) | `sid, urn:altinn:party:uuid, jti, urn:altinn:partyid, urn:altinn:userid, urn:altinn:username, urn:altinn:authlevel, urn:altinn:authenticatemethod, scope` | `sessionid, party:uuid, username, authlevel, authenticatemethod, scope, userid`. `partyid` is **not** sent (user id outranks it) |
| Self-identified user | same shape, `urn:altinn:authlevel: 0` | same; level 0 |
| User with person uuid | `urn:altinn:person:uuid` | other claims, then `person:uuid` alone (no userid) |
| Service owner | `urn:altinn:org, urn:altinn:orgNumber, urn:altinn:authlevel, consumer, scope` | `sessionid(jti), scope, org, authenticatemethod, authlevel`, then the legacy pair `organizationnumber, organization:identifier-no` (a `consumer` claim after `orgNumber` replaces only the second half's value) |
| Organisation (Maskinporten exchanged) | `urn:altinn:orgNumber` | other claims, `organizationnumber`, `organization:identifier-no` |
| Maskinporten, consumer only | `consumer, scope` | `scope, organization:identifier-no` |
| System user | `authorization_details:[{type:urn:altinn:systemuser, systemuser_id:[...]}]` | **only** `urn:altinn:systemuser:uuid` |

Order matters for attributes passed through; the golden files include several orderings.

### 3.4 Response handling **[golden]**

`Evaluate` = `ValidatePdpDecisionDetailed`: exactly one result (else denied), `decision` must equal `"Permit"` exactly
(`Deny`, `NotApplicable`, `Indeterminate`, `permit` are all denied; no distinction is made, no error), then the
authentication level obligations:

1. find the first obligation attribute assignment whose **`category`** (not `attributeId`) is
   `urn:altinn:minimum-authenticationlevel`; none: permitted;
2. user level = claim `urn:altinn:authlevel` (missing = 0); level >= obligation: permitted;
3. if the token has an `urn:altinn:org` claim and the result has `...-authenticationlevel-org`: level >= that: permitted,
   otherwise the required level reported becomes the org value;
4. if the token is a system user and the result has `...-authenticationlevel-systemuser`: permitted when that value <= 3
   **or** the general value <= 3 (a system user counts as level 3); otherwise the reported level becomes that value;
5. denied with `RequiredAuthenticationLevel` = the value from the last step that applied.

`EvaluateMulti`: every result that passes the same check marks the `action-id` values in its `category` attributes true
(including ids that were not requested). 

### 3.5 How the 403 with the required level is produced

`Decision.ForbiddenBody()` returns `{"RequiredAuthenticationLevel":"3"}` (key PascalCase, value a **string**; .NET
serialises the `Dictionary<string,string>` `FailedObligations` without a key naming policy even though the MVC options
use camelCase) when the denial came from the level obligation, and `ok == false` for every other denial. The handler:

```go
d, err := authz.Authorize(ctx, p, req)
if errors.Is(err, authorization.ErrPDPUnavailable) { d = authorization.Decision{} }  // .NET: plain 403
if !d.Authorized {
    if body, ok := d.ForbiddenBody(); ok { writeJSON(w, 403, body) } else { w.WriteHeader(403) }
}
```

Which endpoints send the body in .NET **[code]**: the private `AuthorizeAction` + `Forbidden(enforcementResult)` in
`InstancesController` (instantiate, instantiate with prefill, copy, ...), `StatelessDataController` and
`FormBootstrapController`. Endpoints guarded by the policy attributes (`InstanceRead`, `InstanceWrite`, `InstanceDelete`,
`InstanceComplete`, `InstanceInstantiate` through `AppAccessHandler`) answer a **plain 403 without body**, also when the
level obligation fails, and cannot start the step-up redirect. The frontend triggers it only for a 403 whose JSON body
has `RequiredAuthenticationLevel` and only when `platformFrontendSettings.upgradeAuthenticationLevelUrl` is set
(`frontend src/utils/maybeAuthenticationRedirect.ts`). A 403 from `InstancesController` also has other bodies (the
`InstantiationValidationResult` JSON for party problems), not produced by this package.

## 4. Golden-test provenance

`internal/authorization/testdata/golden/{requests,decisions,multidecisions}.json` were **generated by running the real
.NET code**, not hand-written. The generator is `internal/authorization/testdata/dotnet-generator/` (`Program.cs`,
`gen.csproj`): a console app on `net11.0` that references `Altinn.Common.PEP 5.0.0` (`DecisionHelper`), `Altinn.App.Core
9.0.0-preview.15` (`MultiDecisionHelper`) and `System.IdentityModel.Tokens.Jwt 8.18.0`. It builds a real
`ClaimsPrincipal` from each token payload with `JwtSecurityTokenHandler.ValidateToken` (the handler `JwtCookieHandler`
uses), calls the .NET builders and serialises with `new JsonSerializerOptions(JsonSerializerDefaults.Web)`, exactly like
`AuthorizationApiClient`. Run it (offline, from the NuGet cache) with
`dotnet restore --source ~/.nuget/packages && dotnet run -- <out dir>`. Nothing from the stack or secrets is in the files:
the tokens are synthetic payloads (the localtest one is a decoded, expired, unsigned test-user payload).

| File | Cases | Test |
|---|---|---|
| `requests.json` | 14 token payloads (localtest user, ID-porten user, self-identified, person uuid, service owner, organisation x2, Maskinporten consumer, system user as array and as object, duplicate sid/jti and passthrough claims, special characters, no `iss`, and the claims of `MultiDecisionHelperTests`) x 6 calls (instantiate; read with task; write without task; multi with task, with end event, with guid-only id) = 84 | `TestRequestsEqualDotNet`: byte equality of the serialised request |
| `decisions.json` | 15 PDP responses (permit, deny, not applicable, indeterminate, `permit`, two results, none, level obligations with org and system user variants, other category, deny with obligation) x 7 callers = 105 | `TestDecisionsEqualDotNet`: `authorized` and `RequiredAuthenticationLevel` equal |
| `multidecisions.json` | one 4-result response x 2 callers | `TestMultiDecisionsEqualDotNet` |

The repo's own snapshots `MultiDecisionHelperTests.*.verified.txt` (`test/Altinn.App.Core.Tests/Helpers/MultiDecisionHelper/`)
are Verify dumps of the C# object, not wire JSON, so they cannot be compared byte for byte; the generator's case
`dotnet-test-claims` uses the same claims and instances as those tests, and the resulting attribute order
(`authlevel`, `partyid`; resource `task, instance-id, partyid, org, app`; actions `a1/a2`) equals the snapshots.
The first-party `Altinn.Authorization.PEP.Tests` in altinn-auth were not used.

Differences between .NET versions **[code]**: `Altinn.Common.PEP` 5.0.0 (what the app references and the generator runs)
was also read at tag `Altinn.Authorization.PEP-v5.0.0`. The altinn-auth working tree (HEAD, newer than 5.0.0) changes
`ValidateAuthenticationLevelObligations` for **system users**: a system user is permitted whenever the general minimum
level is <= 3, even when the policy has no `-systemuser` obligation (5.0.0 only checks the fixed level 3 when that
obligation exists). Only the 5.0.0 behaviour is ported, because that is what the app version in the repo uses; if the app
moves to a later PEP package, change `checkAuthenticationLevel` and regenerate the golden files. The cached
`Altinn.App.Core 9.0.0-preview.15` was used instead of the exact `c2519eb667` build for `MultiDecisionHelper`; the source at
`c2519eb667` was read and has the same logic.

## 5. Config values the integration agent must add

When this was written `internal/config` had `Platform{Storage, Register, Profile, Authentication, Authorization}` only. The values below were needed and
are in `internal/config` now (`Platform.AccessManagement`, `Platform.SubscriptionKey`, the `AccessToken` and `Cache` sections); `Platform.Authorization`
was removed again because nothing reads it:

| Value | .NET key | Env var (localtest-v2 value) | Used by |
|---|---|---|---|
| `Platform.AccessManagement` | `PlatformSettings:ApiAccessManagementEndpoint` | `PlatformSettings__ApiAccessManagementEndpoint` = `http://local.altinn.cloud:8000/accessmanagement/api/v1/` | accessmanagement |
| `Platform.SubscriptionKey` | `PlatformSettings:SubscriptionKey` | `PlatformSettings__SubscriptionKey` (unset on localtest; the template has a placeholder) | all four |
| platform access token source | `AccessTokenSettings:*` (certificate) | `AccessTokenSettings__AccessTokenSigningCertificateFullPath` etc. | register, profile (`Config.PlatformAccessToken`); **not** the PDP, not Access Management. Nothing needed on localtest (the emulations do not check it) |
| profile cache lifetime | `CacheSettings:ProfileCacheLifetimeSeconds` (default 540) | `CacheSettings__ProfileCacheLifetimeSeconds` | `profile.NewCached` |
| `partyTypesAllowed` | application metadata | already in `appfiles` metadata (`partyTypesAllowed`) | `accessmanagement.UserInput.PartyTypesAllowed` |
| `PlatformFrontendSettings:UpgradeAuthenticationLevelUrl` | exists as `PlatformFrontend.UpgradeAuthenticationLevelURL` | | frontend step-up, no Go code needed |
| trusted `x-forwarded-for` | request header | | `authorization.WithForwardedFor` |

`auth.Principal` carries the raw `Token`, which is all the authorization package reads. The principal types in
`internal/auth` (`KindUser`, `KindOrganisation`, `KindServiceOwner`) have no system user kind yet; the XACML code does not
need it (it reads `authorization_details` itself), but `GET parties` / `LoadDetails` for org, service owner and system
user (Register lookups by org number, `Authenticated.Org.LoadDetails`) are **not built**: only the user path.

## 6. Integration results against the localtest-v2 stack **[run]**

`go test -tags integration -run Integration ./internal/authorization ./internal/platform/...` against
`http://local.altinn.cloud:8000` (stack up, app `ttd/go-form-app` registered with `testData.json`): all pass
(PDP: instantiate and a 3-action multi decision permitted, wrong path fails with `ErrPDPUnavailable`; Register: party
530001, unknown 999 gives `ErrPartyNotFound`, SSN lookup, unknown org gives 404; Profile: user 30001, unknown 1 gives
`ErrNotFound`; Access Management: one party for 30001, 401 without token; `LoadUserDetails` for 30001 valid and
`ValidateInstantiation(530001).Valid`). Unit tests: `go test -race -cover` coverage, authorization 94.5 %, register 92.8 %,
profile 90.4 %, accessmanagement 96.7 %.

Samples (token redacted; ids are the localtest test data):

```
POST /authorization/api/v1/decision   (request: golden localtest-user/instantiate-no-instance)
200 {"response":[{"decision":"Permit","status":{"statusCode":{"value":"urn:oasis:names:tc:xacml:1.0:status:ok"}},"category":[]}]}

POST /authorization/api/v1/decision   (multi, first two results shown)
200 {"response":[{"decision":"Permit","status":{...ok},"category":[
      {"categoryId":"urn:oasis:names:tc:xacml:3.0:attribute-category:action","attribute":[{"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"read","dataType":"http://www.w3.org/2001/XMLSchema#string","includeInResult":true}]},
      {"categoryId":"urn:oasis:names:tc:xacml:3.0:attribute-category:resource","attribute":[{"attributeId":"urn:altinn:instance-id","value":"1337/1dd16477-...","dataType":"http://www.w3.org/2001/XMLSchema#string","includeInResult":true}]}]},
    {"decision":"Permit", ... "value":"write" ...}, ...]}

GET /register/api/v1/parties/530001   Authorization: Bearer <redacted>
200 {"partyId":530001,"partyUuid":"00000000-0000-0000-0000-000000530001","partyTypeName":1,"orgNumber":null,"ssn":"01019050188","unitType":null,"name":"Gunnar Skjema","isDeleted":false,"onlyHierarchyElementWithNoAccess":false,"person":{"ssn":"01019050188","name":"Gunnar Skjema","firstName":"Gunnar","middleName":null,"lastName":"Skjema","telephoneNumber":null,"mobileNumber":"+4799530001",...},"organization":null,"childParties":null}
GET /register/api/v1/parties/999   -> 404

GET /profile/api/v1/users/30001
200 {"userId":30001,"userUuid":"00000000-0000-0000-0000-000000530001","userName":"GunnarSkjema","externalIdentity":"","isReserved":false,"phoneNumber":"+4799530001","email":"gunnar.skjema@example.com","partyId":530001,"party":{...as above...},"userType":1,"profileSettingPreference":{"language":"nb","preSelectedPartyId":0,"doNotPromptForParty":false}}

GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&...   Authorization: Bearer <redacted>
200 {"data":[{"partyUuid":"00000000-0000-0000-0000-000000530001","partyId":530001,"name":"Gunnar Skjema","organizationNumber":null,"personId":"01019050188","type":"Person","unitType":null,"isDeleted":false,"onlyHierarchyElementWithNoAccess":false,"authorizedAccessPackages":[],"authorizedResources":[],"authorizedRoles":["priv"],"authorizedInstances":[],"subunits":[]}]}
```

Full sample files: `internal/platform/profile/testdata/user-30001.json`, `.../accessmanagement/testdata/authorizedparties-30001.json`,
`.../register/testdata/party-person.json`.

## 7. What the emulated stack could not verify

1. **That the XACML request is accepted and evaluated by the real PDP.** The emulation (`AuthorizationEmulation.Decide`)
   permits every request, reads property names case-insensitively, and ignores subject attributes, resource attributes
   and action ids except for echoing `includeInResult` attributes. Correctness rests on the byte equality with .NET.
   Whether the real PDP (altinn-auth `DecisionController`, `PropertyNameCaseInsensitive`) accepts exactly this camelCase
   body is known from the .NET app doing the same **[code]**, not from a run.
2. **Obligations**: the emulation never returns obligations, so the level check was exercised only by the golden decision
   files and unit tests, never against a PDP answer. The real obligation JSON shape (`obligations[].attributeAssignment[]`
   with `category`) was read from the altinn-auth models and the .NET tests, not captured.
3. **Deny / NotApplicable / Indeterminate** answers and the real `status` structure.
4. **`x-forwarded-for` and `Ocp-Apim-Subscription-Key` handling** (the emulation ignores both).
5. **Register's 401 for "not your party"**: the emulation answers `200` for any known party, even without a token
   (`GET parties/530001` without `Authorization` returned 200), and 404 for unknown ones. So the `ErrPartyNotFound`
   mapping of 401 and 400 is only unit tested. `parties/lookup` for a party that does not exist answers 404 in the
   emulation; the real Register answers differently **[unverified]**.
6. **Authorized parties for organisations**: the test data of the registered app has users with only their own party
   (30001, 30002), so subunits, `onlyHierarchyElementWithNoAccess`, access packages, instance delegations and
   `includeInactiveParties` behaviour come from a hand written fixture (`authorizedparties-org.json`) built from the
   .NET mapper, not from the real Access Management. The emulation also ignores all seven query parameters.
7. **Profile `userType` and `profileSettingPreference` fields beyond `language/preSelectedPartyId/doNotPromptForParty`**
   (`preselectedPartyUuid`, `showClientUnits`, ...) are in the model but the emulation omits them.
8. **Platform access token** and **subscription key** are not checked by any emulation.
9. **Claim materialisation** of the .NET JWT handler for unusual claims (a `true` boolean claim, `1.5` numbers, nested
   arrays) was checked by running the .NET handler **[golden]**, but only for the shapes in the generator. Claims where
   the .NET code would throw (a `consumer` object whose `ID` is not a string: `InvalidOperationException`) give a `null`
   value here instead.
10. Real tokens from ID-porten/Maskinporten/Altinn Authentication were not available; the payloads are modelled on the
    claim names in `AltinnCoreClaimTypes` and the localtest token.

## 8. Corrections to the research reports

Research 04 (`04-platform-integrations-and-auth.md`):

* **0.3 / 3.2, JSON casing.** The request is **camelCase with nulls written** (`{"request":{"returnPolicyIdList":false,...,
  "accessSubject":[{"categoryId":null,"id":null,"content":null,"attribute":[{"attributeId":...,"value":...,"issuer":...,
  "dataType":"string","includeInResult":false}]}]...`), not PascalCase (`Request`, `AccessSubject`, `AttributeId`). The
  "Not verified" item about the casing is resolved: `AuthorizationApiClient` uses `JsonSerializerDefaults.Web`.
* **0.3 example**: the action attribute has `"DataType":"string"` and `"Issuer":"Altinn"`, the resource attributes also
  carry `issuer: "Altinn"` and `dataType: "string"`; the example's subject lacks `urn:altinn:userid` priority details:
  a user token sends **no `urn:altinn:partyid`** (user id outranks it).
* **0.3, subject rule "scope as urn:scope"**: one attribute with the whole space separated scope string, not one per scope
  token. **`sid` and `jti`**: only one `urn:altinn:sessionid`, the first of the two in the token.
* **3.2, the "resource id" identity** in the priority list can never be sent: `urn:altinn:resource` claims land in the party
  id slot (a bug in `DecisionHelper`), the resource slot is never filled.
* **3.2 multi decision**: the instance id attribute has `includeInResult: true`, and end event and task are exclusive
  (task wins); the report's "resource carries task or end-event" is right but not the `includeInResult` detail needed for
  the response mapping.
* **3.3 obligations**: the obligation is found by the assignment's `category`, and the -org / -systemuser variants can only
  relax the general requirement (and the reported level is the value of the last variant that applied).
* **3.1 / 3.3, where the 403 body comes from**: the body `{"RequiredAuthenticationLevel":"3"}` is only produced by the
  controllers' own `AuthorizeAction`/`Forbidden` (instantiate, stateless data, form bootstrap). The policy handler
  (`AppAccessHandler`) used by the `Instance*` policies produces an empty 403, and a PDP failure there is a 500 (see 1.1).
* **0.4 Register lookup body**: `POST parties/lookup` sends both properties, `{"ssn":null,"orgNo":"..."}`, not an object
  with only the set one. **Authorized parties**: no `PlatformAccessToken` header on that call (the "+ PAT" in the table
  applies to Register and Profile).
* **0.4 Profile**: `UserProfile` is `userType` (number) and `profileSettingPreference.language` as stated, and the global
  data puts it in **unmasked** (SSN in `party.ssn` and `party.person.ssn`); only the app's own profile endpoint masks.

Research 01: `userProfile` and `selectedParty` in `altinnAppGlobalData` are fully determined by `Details.Profile` and
`Details.SelectedParty` of `accessmanagement.LoadUserDetails` (section 1.4); the `selectedParty` for an organisation,
service owner or system user token is the Register party of that identity, which is **not** built in M1.

Done: `internal/api/globaldata.go` uses `details.Profile` / `details.SelectedParty` (the M0 placeholders are gone), and `ResolveSelectedPartyID` replaces the simple `AltinnPartyId` cookie parsing
(conflicting duplicate cookies and non-integers make the selection unusable and set `CanRepresent=false`, which sends the
user to `/party-selection/403`).
