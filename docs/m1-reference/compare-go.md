# Go runtime vs .NET v9 reference (same user, same stack)

Compared 2026-12-08 through the front door, same cookie jar (user 30001, party 530001, level 3), `ttd/dotnet-form-app`
(.NET, 9.0.0-preview.15) against `ttd/go-form-app` (Go example, as it was running when I started). Both apps use the
**same frontend bundle** (md5 `d382c6a6060a630588984704b5a665b4`, verified by fetching the JS from both). Both serve
the same config files, so every difference below that is not the app id is a runtime difference.
Everything here is **observed** (curl against both apps). Raw responses were kept in scratch, not in the repo.

## 1. Index page (`GET /ttd/{app}/`, also `/instance/...`, `/party-selection/...`, `/instance-selection`)

Status 200, `text/html; charset=utf-8`, `Cache-Control: no-store,no-cache` on both; the SPA deep links return the same page.

| Item | .NET | Go | Bug? |
|---|---|---|---|
| Bundle URLs | `http://localhost:8081/altinn-app-frontend.{js,css}` (my CORS server, `AppFrontendAssetBaseUrl`) | `/ttd/go-form-app/altinn-app-frontend/altinn-app-frontend.{js,css}` | no, a setup difference (the .NET default is the Go form) |
| `Pragma` response header | `no-cache` | absent | minor: add `Pragma: no-cache` |
| Header set otherwise | `X-Frame-Options: deny`, `X-Content-Type-Options: nosniff`, `X-XSS-Protection: 0`, `Referrer-Policy: no-referrer`, `Request-Context: appId=` | all of these except `Request-Context` (Go lacks it) | minor |
| `Set-Cookie` on the index | `AS-XSRF-TOKEN; path=/; samesite=strict; httponly` and `XSRF-TOKEN; path=/` (no SameSite) | `AS-XSRF-TOKEN; Path=/; HttpOnly; SameSite=Lax` and `XSRF-TOKEN; Path=/; SameSite=Lax` | SameSite differs (Strict vs Lax; XSRF-TOKEN none vs Lax); same cookie names |

### `window.altinnAppGlobalData`, field by field

Same top-level keys on both: `applicationMetadata, footer, ui, frontendSettings, availableLanguages, userProfile, selectedParty, textResources, orgName, orgLogoUrl, staticOptions?` (no: see below), `platformFrontendSettings`. Diff (path: .NET | Go):

| Path | .NET | Go |
|---|---|---|
| `applicationMetadata.altinnNugetVersion` | `"9.0.0.0"` | `"go-m0"` (frontend may branch on it; use `"9.0.0.0"` while claiming v9 compatibility) |
| `applicationMetadata.dataTypes[0].appLogic.disallowUserCreate` | `false` | **missing** |
| `applicationMetadata.dataTypes[0].appLogic.disallowUserDelete` | `false` | **missing** |
| `applicationMetadata.externalApiIds` | `[]` | **missing** (the key is dropped when null) |
| `orgName` | `{"nb":"Testdepartementet","nn":"Testdepartementet","en":"Test Ministry"}` | **missing** |
| `orgLogoUrl` | `"https://altinncdn.no/orgs/ttd/ttd.png"` | **missing** |
| `platformFrontendSettings.arbeidsflateInboxUrl` | `"http://af.local.altinn.cloud:8000/"` | `"http://local.altinn.cloud:8000/"` (env difference: Go example was started without the `PlatformFrontendSettings__ArbeidsflateInboxUrl` af. value, not a code bug) |
| `selectedParty.name` | `"Gunnar Skjema"` | `"GunnarSkjema"` (Go takes the user *name* claim instead of the party name) |
| `selectedParty.ssn` | `"01019050188"` | `null` |
| `selectedParty.partyUuid` | `"00000000-0000-0000-0000-000000530001"` | **missing** |
| `selectedParty.person` | `{ssn,name,firstName:"Gunnar",lastName:"Skjema",mobileNumber:"+4799530001"}` | **missing** |
| `userProfile.email` | `"gunnar.skjema@example.com"` | **missing** |
| `userProfile.phoneNumber` | `"+4799530001"` | **missing** |
| `userProfile.userUuid` | `"00000000-0000-0000-0000-000000530001"` | **missing** |
| `userProfile.isReserved` | `false` | **missing** |
| `userProfile.externalIdentity` | `""` | **missing** |
| `userProfile.party` | full party object (`partyId, partyUuid, partyTypeName:1, ssn, name, isDeleted, onlyHierarchyElementWithNoAccess, person{...}`) | **missing** |
| `userProfile.profileSettingPreference.language` | `"nb"` | `null` |
| `textResources.id` | `"ttd-dotnet-form-app-nb"` | `"ttd-go-form-app-nb"` (app name only: fine) |

The .NET values for `userProfile`/`selectedParty` come from Profile (`GET /profile/api/v1/users/30001`) and
Access Management (`GET /accessmanagement/api/v1/enduser/authorizedparties`) calls the index handler makes (observed in the
app's HTTP client log); Go evidently builds them from the token only. Also `GET https://altinncdn.no/orgs/altinn-orgs.json`
is how .NET gets `orgName`/`orgLogoUrl`.
Everything else (`footer`, `ui`, `frontendSettings`, `availableLanguages`, `textResources.resources`, `platformFrontendSettings.*Url`s other than inbox) was identical.
The frontend still rendered for the .NET page; whether Go's missing fields change rendering is not tested here (Go cannot start an instance yet).

## 2. App-file endpoints both implement

Order of columns: status | content type | notes. Bodies compared as parsed JSON, or byte-for-byte where noted.

| Endpoint | .NET | Go | Difference |
|---|---|---|---|
| `GET api/v1/applicationmetadata` (also `?checkOrgApp=false`) | 200 `application/json; charset=utf-8`, `Cache-Control: public,max-age=60` | same status/type/cache | **Body differs**: .NET serializes every property incl. nulls and defaults, in declaration order; Go emits keys alphabetically. Missing in Go: `dataTypes[0].{actionRequiredToRead,actionRequiredToWrite,allowedContributers,allowedContributors,allowedKeysForUserDefinedMetadata,description,grouping,maxSize,taskId}: null`, `appLogic.{disallowUserCreate:false,disallowUserDelete:false,schemaRef:null,shadowFields:null}`, `onEntry.instanceSelection: null`; `externalApiIds` `[]` vs `null`; `altinnNugetVersion` `"9.0.0.0"` vs `"go-m0"`. Quote .NET: `"onEntry":{"instanceSelection":null,"show":"new-instance"}`; Go: `"onEntry":{"show":"new-instance"}`. |
| `GET api/v1/applicationlanguages` | 200, JSON, `[{"language":"nb"},{"language":"en"}]`-shaped, 37 bytes | byte-identical | none |
| `GET api/v1/texts/{nb,en}` | 200 JSON, 853/854 B; resources `{"id","value","variables":null}` | 849/850 B | `resources` arrays equal; only `id` (app name) differs; key order differs (.NET `id,org,language,resources`, Go `id,language,org,resources`) |
| `GET api/v1/texts/xx` (unknown language) | 200, serves **nb** (`"id":"ttd-dotnet-form-app-nb"`) | 200, serves nb too | none |
| `GET api/v1/footer` | 200 **`text/plain; charset=utf-8`**, body JSON | 200 **`application/json; charset=utf-8`** | content type differs (body identical bytes). The frontend does not care; tests that assert the content type would. |
| `GET api/layouts/Task_1` | 200 `text/plain; charset=utf-8` | 200 `application/json; charset=utf-8` | content type only; body byte-identical (1741 B) |
| `GET api/layoutsettings/Task_1` | 200 `text/plain` | 200 `application/json` | content type only; body identical |
| `GET api/jsonschema/skjema` | 200 `text/plain` | 200 `application/json` | content type only; body identical |
| `GET api/layouts/Nope` | 200 `text/plain`, body `{}` | 200 `application/json`, `{}` | content type only |
| `GET api/layoutsets` | 400 `text/plain`, 183 B ("Layout-sets no longer exist" text) | identical bytes | none |
| `GET api/v1/meta/process`, `api/v1/meta/authorizationpolicy` | 200 `text/xml; charset=utf-8` | identical bytes, same type | none |
| `GET api/v1/applicationsettings` | 200 `{}` | 200 `{}` | none |
| `GET api/validationconfig/skjema` | 204 | 204 | none |
| `GET api/authentication/keepAlive` | 200, empty, sets `AltinnStudioRuntime` cookie (refreshed token from Authentication `GET /authentication/api/v1/refresh`) | 200 empty | not diffed for the cookie |
| `GET api/xsdschema/skjema` (no XSD) | 404 **`application/problem+json`** `{"type":"https://tools.ietf.org/html/rfc9110#section-15.5.5","title":"Not Found","status":404,"traceId":"00-..."}` | 404 `text/plain` `404 page not found` (19 B) | **differs**: unknown routes/misses should answer problem+json |
| `GET api/options/nope` | 404 problem+json (same shape as above) | 404 `text/plain` `404 page not found` | **differs** |
| `GET /health` (app prefix) | 404 empty body (the .NET app has `/health` at the **root**) | 404 `text/plain` `404 page not found` | body/type differ for every miss: .NET's default 404 is empty with no content type |
| `GET testData.json` | 200 `application/json`, 891 B | identical | none |

## 3. M1 endpoints (what the frontend needs; observed on .NET, Go answers 501 problem+json today)

Go (checked): `GET api/v1/parties?allowedtoinstantiatefilter=true`, `GET instances/{party}/active`,
`GET instances/{party}/{guid}/bootstrap-form/Task_1` answer `501` with a problem+json body naming milestone M1;
`POST instances?...` without the XSRF header answers 400 `The antiforgery token could not be validated.` (same as .NET would).
The shapes to implement are in `exchanges/` and in README.md. Not compared: `enriched`, `PATCH data`, since Go has no handler.

## 4. Bug list for the Go runtime (priority order)

1. `altinnAppGlobalData.userProfile` / `selectedParty` are incomplete (missing `party`, `partyUuid`, `person`, `email`, `phoneNumber`, `userUuid`, `isReserved`, `externalIdentity`; wrong `name`; null `ssn` and `profileSettingPreference.language`). Needs Profile/Access Management calls, as .NET does.
2. `orgName` and `orgLogoUrl` missing from global data (.NET reads `altinn-orgs.json` from `altinncdn.no`; a localtest has no org list of its own: ttd is in the CDN file).
3. `applicationmetadata` serialization is not the .NET one: omitted default/null properties (list above), `externalApiIds` null instead of `[]`, `altinnNugetVersion` `"go-m0"`. Fix by marshalling a struct that mirrors `ApplicationMetadata`/`DataType`/`AppLogic`/`OnEntry` with all properties (nulls included) in declaration order, and `disallowUserCreate`/`disallowUserDelete` in `appLogic`. The global-data copy of the metadata drops nulls (observed: .NET global data has `disallowUserCreate:false` but no `schemaRef`), so two different serializations are needed.
4. Content types: `footer`, `layouts`, `layoutsettings`, `jsonschema` are `text/plain; charset=utf-8` on .NET (JSON text in a ContentResult), `application/json` on Go.
5. Misses: .NET answers problem+json (`type` rfc9110 link, `title`, `status`, `traceId`) for `xsdschema`/`options` 404s; Go answers `404 page not found`.
6. `Pragma: no-cache` missing on the index page.
7. Go's `altinnNugetVersion` `"go-m0"`: set to a v9 value if the frontend feature-gates on it (not tested).
