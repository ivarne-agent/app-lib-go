# M5 SSB code lists: result

Done 2026-12-26. Carries out the decision of 2026-12-26 in [`to-discuss.md`](to-discuss.md) (section "Cypress app",
"Frozen SSB lists"): the Go runtime gets a built-in SSB code-list client like .NET's `Altinn.Codelists`, instead of
the frozen files of [`m4-cypress-app-result.md`](m4-cypress-app-result.md) (G1, gap 5 "No app options providers").

.NET reference: altinn-studio `origin/main` at `c4e645bea2`. Paths below are under `src/App/` of that repository:
`codelists/src/Altinn.Codelists/` (the SSB client and providers) and `backend/src/Altinn.App.Core|Api/` (the options
pipeline).

Result: options providers in the public `app` package, a `codelists/ssb` package that mirrors the SSB part of
`Altinn.Codelists`, and `examples/expression-validation-test` switched to it with its frozen `kjønn.json` and
`kommuner.json` removed. `go build ./... && go vet ./... && go test ./...` pass. The app was **not** run on localtest
or in a browser (see "Not verified").

## What was built

### 1. Options providers (`app/optionsprovider.go`, `internal/api/options.go`)

```go
type OptionsFunc func(ctx context.Context, r *OptionsRequest) (*OptionList, error)
type OptionsRequest struct { ID, Language string; Query map[string]string }
type OptionList struct { Options []OptionItem; Parameters map[string]string }
type OptionItem struct { Value any; Label, Description, HelpText string; Tags map[string]string }
func (a *App) OptionsProvider(id string, fn OptionsFunc)
```

Registered like `FileAnalyzer` and the other hooks: between `New` and `Run`, with the registration site in errors,
sealed at the first request. Example: `ExampleApp_OptionsProvider` (`app/optionsprovider_example_test.go`).

| Behaviour | .NET | Go |
| --- | --- | --- |
| Lookup | `AppOptionsFactory.GetOptionsProvider` (`AppOptionsFactory.cs:28-42`): first registered provider whose id matches ignoring case, else `DefaultAppOptionsProvider` (the file) | Same matching; provider first, then `options/<id>.json` |
| Same id registered twice | The first one registered wins silently | Startup error (as `FileAnalyzer`) |
| What the provider gets | `language` ([FromQuery], null when absent) and `[FromQuery] Dictionary<string,string>` of every query parameter, language included (`OptionsController.cs:56-67`) | `Language` ("" when absent) and `Query`, every parameter, first value of a repeated one |
| Options null | 404 (`OptionsController.cs:81-91`) | nil `*OptionList`: 404 |
| Provider error | `HttpRequestException` only: problem with its status, 500 without one, title "Something went wrong while getting optionsIdOrLibraryRef: {id}", the exception message as detail (`OptionsController.cs:76-79,185-202`); anything else unhandled 500 | Any error: 500 with the same title, no detail (the cause is logged, not sent) |
| `Altinn-DownstreamParameters` | `Parameters.ToUrlEncodedNameValueString(',')`, dictionary order, `WebUtility.UrlEncode` | Same encoding (`webURLEncode`), keys sorted |
| Option value | `AppOptionValueType` string/number/bool/null | `Value any` checked to be string, number, bool or nil; anything else is a 500 |
| Form bootstrap (`staticOptions`) | `FormBootstrapService.LoadStaticOptions` (`FormBootstrapService.cs:389-445`): for each referenced id the **file first**; else, for ids that are "statically configured" (`LayoutAnalysisService.cs:108-182`: an `optionLabel` expression, or a component without `mapping` and `queryParameters`), the provider with the bootstrap language (default `nb`, `FormBootstrapController.cs:90`) and no query parameters; `downstreamParameters` when non-empty; a failing provider is logged and left out | Same (`loadStaticOptions`, `analyzeLayouts` now also returns the static set), providers in parallel as `Task.WhenAll`. The frontend fetches `api/options` for an id missing from `staticOptions` (`useGetOptions.ts:143-165`) |

### 2. `codelists/ssb`

```go
type Classification int // Sex=2, IndustryGrouping=6, Occupations=7, MaritalStatus=19,
                        // BaseAmountNationalInsurance=20, Counties=104, Municipalities=131, Countries=552
type Code struct { Code, ParentCode, Level, Name, ShortName, PresentationName, Notes string }
type Query struct { Language string; Date time.Time; Level, Variant, SelectCodes string }

func NewClient(opts ...ClientOption) *Client          // WithBaseURL, WithHTTPClient, WithLogger
func (c *Client) Codes(ctx context.Context, id Classification, q Query) ([]Code, error)
func (c *Client) Provider(id Classification, opts ...ProviderOption) app.OptionsFunc
                                                      // WithDefaults, WithDescription, WithHelpText; Notes
func AddClassifications(a *app.App, c *Client)
```

Example: `ExampleAddClassifications` (`codelists/ssb/example_test.go`).

Mirrored from .NET:

- **Default registrations** (`AddSSBClassifications`, `SSB/Extensions/ServiceCollectionExtensions.cs:17-35`, called
  by `AddAltinnCodelists`, `Extensions/ServiceCollectionExtensions.cs:16-23`): `kjønn` 2, `næringsgruppering` 6,
  `yrker` 7, `sivilstand` 19, `grunnbeløpfolketrygden` 20, `fylker` 104, `kommuner` 131, `land` 552.
- **A further classification under an own id** (`AddSSBClassificationCodelistProvider`, four overloads,
  `:62-164`): `a.OptionsProvider(id, client.Provider(ssb.Classification(n), opts...))`, with
  `WithDefaults(map)` for `defaultKeyValuePairs` and `WithDescription`/`WithHelpText` for `ClassificationOptions`.
- **Query parameters** (`ClassificationCodelistProvider.cs:77-128`): `date` (default today), `level` (→
  `selectLevel`), `variant` (→ `variantAt?variantName=`), `selectCodes`, `parentCode` (filtered after the fetch),
  `orderBy` / `orderByDesc` (`name`, `code`, `description`, `helpText`; `orderBy=selectCodes` by
  `selectCodes.IndexOf(value)`), the request language (default `nb`). Query parameters override the defaults.
- **Request** (`ClassificationsHttpClient.cs:37-102`): `GET {base}{id}/codesAt` or `/variantAt`, `language`, `date`
  as `yyyy-MM-dd`, `Accept: application/json;charset=utf-8`, base `https://data.ssb.no/api/klass/v1/classifications/`.
- **Mapping**: value = `code`, label = `name`, description empty, help text = `notes` (`ClassificationOptions.cs`:
  `MapNotesToDescription` false, `MapNotesToHelpText` true; custom functions win).
- **Downstream parameters**: the merged parameters, plus `id`, `variant`, `date`, `language`, `level`, `parentCode`
  when the query does not have them, with the date as .NET formats it (`MM/dd/yyyy`, see the oddities).
- **Cache** (`ClassificationsHttpClientCached.cs`): in memory, key = id, language asked for, date, level, variant,
  selectCodes; expires at local midnight.

Not mirrored (see "Differences from .NET" for the reasons): failure handling, the 400 language fallback, URL
escaping, the cache bound, sort comparison, date leniency.

Checked against the real KLASS API (read-only GETs with `curl` and a throwaway test, deleted again, through
`ssb.NewClient()` with no options): `Sex` in `en` gives "Male"; `Sex` in `se` falls back to "Mann" (KLASS answers
400 for `se`); `Municipalities` gives 358 codes; `Counties` in `nn` 16; `IndustryGrouping` level 1 gives 22; an
unknown variant gives KLASS 404 → empty list with a warning; `Countries` with `selectCodes=NOR,SWE` 2;
`Provider(Municipalities)` with `selectCodes=03*,11*&orderBy=name` 24 options, first "Bjerkreim". Also with `curl`:
KLASS answers 200 for `nn` and `en` for all eight default classifications (it falls back itself; for `kommuner` the
`en` names are the Norwegian ones), 404 for an unknown classification id or variant, 400 for an unknown language or a
date that is not `yyyy-MM-dd`.

### 3. Not built (other lists of `Altinn.Codelists`)

`AddAltinnCodelists()` also registers, and this work does **not** build:

- Kartverket administrative units: `fylker-kv` and `kommuner-kv` (`Kartverket/AdministrativeUnits/
  CountiesCodelistProvider.cs:12`, `MunicipalitiesCodelistProvider.cs:14`, `AddKartverketAdministrativeUnits`).
- Posten postal codes: `poststed` (`Posten/PostalCodesCodelistsProvider.cs:23`, `AddPosten`).

The package also has a RestCountries client (`RestCountries/`, `AddRestCountriesClient`), which `AddAltinnCodelists`
does not register and which has no options provider. Not built either. Nor are the code list sources of
`Altinn.App.Core` itself: Altinn 2 metadata code lists (`Altinn2CodeListProvider`) and the Altinn 3 library code
lists (`lib**org**id**version`, still 501 in Go).

### 4. `examples/expression-validation-test`

`main.go` calls `ssb.AddClassifications(a, ssb.NewClient())`, as the .NET app's `Program.cs:41` calls
`AddAltinnCodelists()`; `App/options/kjønn.json` and `kommuner.json` are deleted. `main` is split into `newApp(fsys,
root, codes, opts...)` so that `main_test.go` builds the app against a fake SSB (`httptest`) and checks that
`api/options/kjønn` and `kommuner` come from it, that `applicationdocs` still comes from its file, and that the frozen
file is not back. The test runs offline; the runtime calls `data.ssb.no`.

Visible change for this app: `kommuner` options now carry SSB's notes as help text (e.g. Oslo's history), as in
.NET; the frozen file had none.

## Tests

- `app/optionsprovider_test.go`: endpoint, language and query, value types and JSON, header encoding, provider wins
  over the file, nil list 404, error 500 without the cause, registration mistakes (duplicate ignoring case, empty id,
  nil fn).
- `internal/api/options_internal_test.go`: statically configured ids of the layout analysis, `loadStaticOptions`
  (file first, provider for static ids only, language, downstream parameters, failing provider left out),
  `webURLEncode`.
- `codelists/ssb/client_test.go`: request shape and escaping, `codesAt`/`variantAt`, cache until midnight and per
  key, language fallback on 404 and 400, refused request = empty list cached, failure not cached, last list served
  for a minute when SSB fails, dated queries get no stale list, HTTP client timeout and context deadline, bounded
  cache.
- `codelists/ssb/provider_test.go`: mapping options, defaults and overrides, `parentCode`, downstream parameters and
  date format, bad date, every sort, all eight ids of `AddClassifications` through the app handler.
- `examples/expression-validation-test/main_test.go` as above.

## Not verified

- **No localtest or browser run.** Deliberately: another agent owns the localtest stack. So the Cypress specs of the
  converted app were not re-run against the SSB-backed lists, and the form bootstrap with provider options was only
  tested with fakes (`TestLoadStaticOptions`), not with the real frontend.
- The real runtime calling `data.ssb.no` from inside the app was not run; only the client was, from a test process
  on this machine (via the sandbox's TLS-intercepting proxy).
- Behaviour under a real SSB outage (only fakes: 503, 429, a hanging server).
- Whether .NET's sort order differs from Go's ordinal order in practice depends on the culture of the .NET process,
  which was not checked.

## Differences from .NET

| Topic | .NET | Go | Why |
| --- | --- | --- | --- |
| SSB 5xx | Empty list, cached until midnight | Error (500), not cached; the last good list for the same query (no `date`) is served instead when there is one, and kept for a minute before SSB is asked again | An outage of minutes should not empty a dropdown for the rest of the day |
| Network error / timeout | `HttpRequestException` → 500 at the endpoint; a timeout (`TaskCanceledException`, after `HttpClient`'s 100 s) unhandled → 500 | Error → 500 after at most 10 s (client timeout, plus the request's context), or the last list as above | A user should not wait 100 s |
| SSB 4xx (unknown id, variant, date) | Empty list, cached | Same, with a warning in the log. 408 and 429 count as failures | Mirrors .NET; deterministic for the key |
| Language fallback to nb | Only on 404 | On 404 and 400 | KLASS answers 400, not 404, for a language it does not know, and 200 for nn/en; the .NET fallback never fires for the default lists |
| Empty `language` | Sent as `language=` → KLASS 400 → empty list | `nb` | |
| Query values in the KLASS URL | Not escaped | `url.Values` | A variant name with `&` or `#` breaks the .NET URL |
| Cache size | Unbounded `IMemoryCache`, key built from user input | At most 1000 entries (expired ones first, then any) | Memory |
| Concurrent misses | Each fetches (`GetOrCreateAsync` does not deduplicate) | Each fetches | Same |
| `date` parameter | `DateOnly.Parse(InvariantCulture)`, lenient; invalid → unhandled 500; empty → 500 | `yyyy-MM-dd` only; invalid → 500; empty = today | |
| Sorting | `Comparer<object>.Default` on strings: culture-sensitive, current culture | Ordinal (bytes) | Deterministic; no culture in Go |
| Downstream parameter order | Dictionary order | Sorted by key | Go maps have no order |
| `ClassificationCode` | Has `ValidFrom`, `ValidTo`, `ValidFromInRequestedRange`, `ValidToInRequestedRange` | Left out | Not used by the mapping; KLASS sends null for `codesAt` |
| Duplicate options id | First wins | Startup error | As the other registrations |
| Instance options providers | `IInstanceAppOptionsProvider`, `instances/{p}/{g}/options/{id}` (for `secure: true` components) | Not built; that route does not exist in Go | Out of scope |

## Files

- `app/optionsprovider.go`, `app/optionsprovider_test.go`, `app/optionsprovider_example_test.go`; one field in
  `app/hooks.go` (`optionsProviders`), one line in `app/app.go` (`Options: a.registry()`) and its doc comment.
- `internal/api/options.go` (the endpoint moved here from `resources.go`, `loadStaticOptions`, `encodeParameters`),
  `internal/api/options_internal_test.go`; `api.Deps.Options`; `bootstrap.go` uses `loadStaticOptions`.
- `codelists/ssb/{client,classification,provider}.go` and tests.
- `examples/expression-validation-test/main.go`, `main_test.go`; two option files deleted.
- `design/hooks.md`: section "Options providers".

## For docs/dotnet-oddities.md

Merged on 2026-12-26 into `docs/dotnet-oddities.md` as A52 to A64, in the order of the list below (outage A52, language
fallback A53, escaping A54, US date A55, bad date A56, `selectCodes` order A57, culture A58, cache A59, echoed
parameters A60, precedence A61, help text A62, doc comment A63, duplicate ids A64).

- **SSB outage empties the list until midnight.** `ClassificationsHttpClient.GetClassificationCodes` returns an empty
  `ClassificationCodes` for every non-success answer other than a 404 it can fall back from
  (`codelists/src/Altinn.Codelists/SSB/Clients/ClassificationsHttpClient.cs:71-90`), and
  `ClassificationsHttpClientCached` caches whatever is not null, so a 5xx of a few seconds gives an empty dropdown
  until midnight (`ClassificationsHttpClientCached.cs:53-75`; the `data is null` branch never runs). Go returns an
  error, caches nothing, and serves the last good list when it has one.
- **The language fallback never fires for KLASS's real answers.** The fallback to `nb` is only on 404
  (`ClassificationsHttpClient.cs:78`), but KLASS answers 200 for `nn` and `en` (falling back itself) and 400 for a
  language it does not know (`se`: "No enum constant ... Language.SE"), so an app with a fourth language gets empty
  SSB lists. Go falls back on 404 and 400.
- **KLASS query values are not URL-escaped** (`ClassificationsHttpClient.cs:46-59`): a `variant` or `selectCodes`
  with `&`, `#` or `+` changes the request. Go escapes them.
- **The `date` downstream parameter is in US format.** The provider echoes the date with
  `dateOnly.ToString(CultureInfo.InvariantCulture)`, which is `MM/dd/yyyy` (`ClassificationCodelistProvider.cs:112`),
  while it sends `yyyy-MM-dd` to KLASS (`ClassificationsHttpClient.cs:50`) and parses the query parameter leniently
  with `DateOnly.Parse` (`ClassificationCodelistProvider.cs:83`). A component that stores the downstream parameters
  stores `date=12%2F26%2F2026`. Go mirrors the format for compatibility of stored data.
- **A bad `date` query parameter is a 500.** `DateOnly.Parse` throws `FormatException`
  (`ClassificationCodelistProvider.cs:83`), which `OptionsController` does not catch (it catches only
  `HttpRequestException`, `OptionsController.cs:76`). Go also answers 500, since a provider has no way to say 400.
- **`orderBy=selectCodes` sorts by substring position** (`ClassificationCodelistProvider.cs:207-213`:
  `selectCodes.IndexOf(value)`): codes not literally in the text (from a wildcard `03*` or a range `03-05`) get -1 and
  come first, and a short code can match inside a longer one. Go mirrors it.
- **Sorting depends on the server culture.** `orderBy`/`orderByDesc` sort strings through `Comparer<object>.Default`
  (`ClassificationCodelistProvider.cs:199-230`), i.e. culture-sensitive with the process's current culture, so Æ, Ø,
  Å sort differently under invariant, nb-NO or ICU-less globalization. Go sorts by bytes.
- **Unbounded cache with user-controlled keys.** The cache key contains `language`, `date`, `level`, `variant` and
  `selectCodes` from the query (`ClassificationsHttpClientCached.cs:51,81-91`) in an `IMemoryCache` without a size
  limit, so a client can grow it at will (each new key also costs an SSB call). Go bounds it at 1000 entries.
- **Every request is echoed into the downstream parameters.** `Parameters` start as a copy of all query parameters
  (`ClassificationCodelistProvider.cs:105`); the loop that adds "any other parameters" afterwards
  (`:117-125`) therefore never adds anything. Harmless; Go copies once.
- **Bootstrap and endpoint disagree on precedence.** The options endpoint prefers a registered provider over a
  file (`AppOptionsFactory.cs:28-42`), the form bootstrap prefers the file (`FormBootstrapService.cs:404-420`). An
  app with both for one id shows the file's list on load and the provider's after any refetch. Go mirrors both.
- **Help text from the notes by default.** `MapNotesToHelpText` defaults to true (`ClassificationOptions.cs:45`), so
  `kommuner` options carry long historical notes ("I 1980 ble del av 0231 Skedsmo overført til 0301 Oslo ...") as
  help text. Go mirrors it.
- **Doc comment names an enum value that does not exist.** `AddSSBClassificationCodelistProvider` says "otherwise
  Custom will be used as enum value" (`SSB/Extensions/ServiceCollectionExtensions.cs:82,111,137`), but
  `Classification` has no `Custom`.
- **Duplicate provider ids are silent.** `AppOptionsFactory` returns the first provider whose id matches ignoring
  case (`AppOptionsFactory.cs:31-38`); calling `AddAltinnCodelists()` and registering an own `kommuner` provider
  after it silently keeps SSB's. Go refuses a duplicate at startup.

None of these is enforced by a shared test in `/testdata` (they are not expressions).

## For docs/to-discuss.md

Merged on 2026-12-26 into `docs/to-discuss.md`, section "M5 (2026-12-26)", "SSB code lists".

- **Provider errors are always 500.** .NET maps the status of an `HttpRequestException` (e.g. 404 from the library
  API) to the problem status. Go has no way for a provider to answer 400 (bad `date`) or 502 (upstream down). Add an
  error type with a status to the public API, or keep 500?
- **Serving the last list when SSB is down** is a deliberate deviation (see the table). Is a day-old list acceptable
  for `kommuner` on 1 January, when municipalities change?
- **Kartverket (`fylker-kv`, `kommuner-kv`) and Posten (`poststed`)** are part of `AddAltinnCodelists()` and not
  built. Build them the same way when an app needs them?
- **Instance options providers** (`IInstanceAppOptionsProvider` and the `instances/.../options/{id}` route the
  frontend uses for `secure: true` components) are not built. Next step for options?
- **Re-run the Cypress specs of `expression-validation-test`** on localtest now that `kjønn` and `kommuner` come from
  SSB (help texts on `kommuner` are new; the specs pick Oslo by `/Oslo/`).

## For README.md

Merged on 2026-12-26 into `README.md` (the package list and the section "M5").

- Public packages: `app` gains `App.OptionsProvider` (code lists from code, the counterpart of
  `IAppOptionsProvider`); new package `codelists/ssb` (SSB KLASS classifications, the SSB part of
  `Altinn.Codelists`/`AddAltinnCodelists()`; Kartverket and Posten not built).
- `examples/expression-validation-test` gets its `kjønn` and `kommuner` from SSB at runtime; its tests use a fake.
