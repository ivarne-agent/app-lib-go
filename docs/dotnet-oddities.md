# .NET app library behaviours that look odd or like bugs

One list of behaviours of the .NET app library (Altinn.App.Core and Altinn.App.Api) that the Go port ran into and that
look odd or wrong. It is meant for deciding, item by item, whether .NET should change. Some of these behaviours are
mirrored in Go on purpose and some are not. Compiled on 2026-12-12 from the M0 to M2 notes and the reviews, and extended
on 2026-12-13 with the M4 items (A13 to A42, S8, M1 to M7, F1, P50 to P56) from `docs/m4-*-result.md` and
`design/m4.md`. Every item was checked again against the source; where a line reference of an M4 note was wrong it was
corrected, and "line not verified" marks the ones that could not be found. Extended on 2026-12-26 with the M5 items
(L3, A43 to A64): A43 to A51 and L3 from the subforms design (`design/subforms.md`) and A52 to A64 from the SSB code
lists (`docs/m5-ssb-codelists-result.md`). Their .NET references are as the authors gave them, from
`origin/main` at `c4e645bea2`, and were not checked again here.

The frontend/backend disagreements of this list (E1 to E4, E6, E8 to E12, V1, R1, R2, L1) and the shared tests that are
disabled for one side were reported on 2026-12-12 as
[altinn-studio#22545](https://github.com/Altinn/altinn-studio/issues/22545). The thousands separator of `round` (E1)
already had [altinn-studio#22396](https://github.com/Altinn/altinn-studio/issues/22396).

Sources and path conventions:

- .NET: `Altinn/altinn-studio` at `c2519eb667`. Paths are relative to `src/App/backend/src/`. The M5 items (L3, A43 to
  A64) cite `c4e645bea2`; A52 to A64 give paths relative to `src/App/`, because `Altinn.Codelists` is in
  `src/App/codelists/`.
- Frontend: paths are relative to `src/App/frontend/src/` of the same commit.
- Designer's C# model generator: paths are relative to `src/Designer/backend/src/DataModeling/`.
- Go: paths are relative to this repository.
- The prefixes are E (expressions), L (layout), V (expression validation), R (required), S (schema and DataAnnotations),
  T (texts), C (calculations), A (API and other), M (Maskinporten and the service owner token, from M4), F (the app
  frontend, from M4) and P (process, workflow engine and Storage). The plan of M4 (`design/m4.md`) earmarked A27 and A28
  for the Maskinporten logging and `?test=true`; they are M6 and M7 here, so A27 onwards are the later attachment items.
- `Altinn.Common.PEP` (A2, A4, A5) is a NuGet package (5.0.0, `Directory.Packages.props:8`) and is not in the commit.
  Those items were read in a vendored copy of `Altinn.Authorization.PEP` whose exact version is not known.

Numeric claims were run on .NET 8, 10 and 11 in a scratch console app and on Node 24: `round` ties, -0, number
formatting, `Enum.TryParse` and invariant-culture `Contains`.

Each item has a one-line statement and a block with these lines:

- `.NET:` where the behaviour is and what the code does.
- `Shared test:` whether `testdata/expression-tests` (an unchanged copy of the shared frontend/backend tests, 824
  files) pins the behaviour. The status is one of three:
  - **enforced by shared test**: changing the behaviour is a contract change for both frontend and backend.
  - **contradicted/disabled**: a test exists, but has `disabledFrontend` or `disabledBackend`.
  - **no shared test**: the line says what was searched.
  - Items outside expressions, the layout model, validation and calculations say "n/a".
- `Frontend:` what the app frontend does, where it was found.
- `Go port:` whether Go mirrors the .NET behaviour or differs, and how.
- `Assessment:` whether it looks like a bug or only a quirk.

`go test ./internal/sharedtests/ ./internal/expr/... ./internal/calculate/` was green when this list was written.

## Summary

| ID | Area | Behaviour | Shared test | Go mirrors |
| --- | --- | --- | --- | --- |
| E1 | Expressions | `round` uses .NET `N` format: thousands separators, negative precision gives "N-5" | none | yes |
| E2 | Expressions | `round` rounds exact ties to even (2.5 gives "2") | none | yes |
| E3 | Expressions | Decimal arithmetic can return -0, so `equals(plus(-5,5), 0)` is false | none | yes |
| E4 | Expressions | Numbers as text use .NET exponent form (`1E-05`, `1E+17`) | none | yes |
| E5 | Expressions | Numeric and comma-separated function names parse (`"1"` is `dataModel`) | none | no |
| E6 | Expressions | An unknown function parses and fails only when evaluated; the frontend falls back to the default | message only (invalid/, functions/unknown/) | yes |
| E7 | Expressions | String functions compare with the invariant culture, not ordinally | none | no |
| E8 | Expressions | `stringSlice` with end before start throws ArgumentOutOfRangeException | none | yes |
| E9 | Expressions | `formatDate` `a` gives AM for 12:00-12:59 | none | yes |
| E10 | Expressions | `formatDate` `H`, `m`, `s` give "" at zero | none | no |
| E11 | Expressions | `formatDate` has no quoting; unknown letters are copied literally | none | yes |
| E12 | Expressions | A timestamp without offset is read in the server's local zone | none | no |
| E13 | Expressions | An object or array as text escapes non-ASCII (`å`) | none | no |
| E14 | Expressions | `gatewayAction` and `language` ignore extra arguments | none | yes |
| L1 | Layout | Mutually dependent `hidden` expressions or `text` variables overflow the stack | none | no |
| L2 | Layout | Layouts are parsed into components on every use, so a semantic error appears at the first request | timing not tested | no |
| L3 | Layout | A missing default data element of the task folder gives no component contexts, so subform entries get no Required validation and no hidden-data removal | none | yes |
| V1 | Expression validation | A field whose value is null is skipped (the frontend validates it) | contradicted/disabled (`ignore-value-null.json`) | yes |
| V2 | Expression validation | Hidden check is a string prefix: hidden `form.name` also hides `form.nameExtra` | none | yes |
| V3 | Expression validation | Validates every field in the data, also fields no component shows | none | yes |
| V4 | Expression validation | `validation.json` is parsed on every validation run; config errors appear then | none | no |
| V5 | Expression validation | A definition can only `ref` a definition earlier in the file | none | yes |
| R1 | Required | A whitespace-only string is empty (the frontend: filled) | none | yes |
| R2 | Required | Every binding of a required component is checked (the frontend: only `simpleBinding` for option components) | none | yes |
| R3 | Required | `componentTitle` is left out when the title is an expression (TODO in code) | none | yes |
| S1 | DataAnnotations | `code`, `description` and `customTextKey` are all the English attribute message | n/a | no |
| S2 | DataAnnotations | `[Required]` is generated only for value types | n/a | no |
| S3 | DataAnnotations | `pattern` must match the whole value; the frontend searches | n/a | no |
| S4 | DataAnnotations | The generator adds checks that are not in the schema; the gMonth and gDay regexes are malformed | n/a | no |
| S5 | DataAnnotations | `totalDigits` is enforced by .NET only | n/a | yes |
| S6 | DataAnnotations | `enum`, `const`, `maxItems`, `exclusiveMinimum`/`exclusiveMaximum`, `multipleOf` and `format*` are not enforced | n/a | no |
| S7 | DataAnnotations | A schema `errorMessage` never reaches the attribute | n/a | no |
| S8 | DataAnnotations | The generated C# property of `SF_validate-tags` is `SF_validatetags` | n/a | n/a |
| T1 | Texts | A text resource whose value is null translates to its key | none | no |
| C1 | Calculations | Any exception during evaluation is only logged, so a failed Storage read saves the write without the calculation | enforced for data errors (`errors/evaluation-error.json`, `errors/unknown-function.json`); none for Storage failures | yes |
| C2 | Calculations | Every calculated form data element of the task is loaded and calculated on every write | none | yes |
| C3 | Calculations | The v8 check reads the first `calculations` property (any case), deserialization the last | none | yes |
| C4 | Calculations | Result row ids must be hyphenated GUIDs; row ids in the data are read in any GUID format | none for the format (`lists/row-id-not-a-guid.json` pins the result side only) | yes |
| C5 | Calculations | Elements added by processors or `DataCreation` are never calculated | none | yes |
| C6 | Calculations | Running after the app's data write processors depends on service registration order | n/a | no |
| C7 | Calculations | Result object keys with `.` or `[` are read as paths | none | yes |
| C8 | Calculations | A number written to a decimal field is rounded to 28 decimals (`1e-30` gives 0) | none | no |
| C9 | Calculations | Null into a non-nullable value type writes the C# default with a warning | enforced (`null/null-into-value-type.json`, `expectsBackend` + `expectsWarnings`) | no |
| C10 | Calculations | A malformed field path is found only when a write reaches it, which then fails (500) | none | no |
| A1 | API/other | `AuthorizeActions` on PDP failure returns an empty map, then KeyNotFoundException (500) | n/a | no |
| A2 | API/other | A `urn:altinn:resource` claim is stored in the party id slot | n/a | yes |
| A3 | API/other | Multi-decision: echoed actions that were never requested become true | n/a | yes |
| A4 | API/other | An unparsable authentication level obligation throws (500) | n/a | no |
| A5 | API/other | PDP null response: 403 in controllers, 500 in the policy handler | n/a | no |
| A6 | API/other | `GET api/jsonschema/{unknown}` is a 500 | n/a | no |
| A7 | API/other | JSON resources are returned as `Ok(string)`, so the content type depends on negotiation | n/a | partly |
| A8 | API/other | Option files are deserialized per request | n/a | no |
| A9 | API/other | Party lookup at instantiation: the 401 branch is dead; every failure is a 404 that echoes the error | n/a | no |
| A10 | API/other | CSRF is checked only for the `AltinnStudioRuntime` cookie | n/a | no |
| A11 | API/other | A binary data element without a file name is served inline with its stored content type | n/a | yes |
| A12 | API/other | `GET validate` passes Storage's raw response body to the client when reading data fails | n/a | no |
| A13 | API/other | The file name of an upload is never percent-decoded, so the frontend's encoded name is stored | n/a | no |
| A14 | API/other | `application/octet-stream` in `allowedContentTypes` lets any upload through, and the submit check then refuses it | n/a | yes |
| A15 | API/other | The built-in count, size, content type and scan checks run only for data types bound to the task | n/a | yes |
| A16 | API/other | `maxCount` reached is a 409 problem, not an `uploadValidationIssues` 400 | n/a | yes |
| A17 | API/other | The `maxSize` limit is `int` arithmetic and overflows from 2048 MB | n/a | no |
| A18 | API/other | An upload without `Content-Length` is a 500 | n/a | no |
| A19 | API/other | Misleading codes in the upload restriction check | n/a | yes |
| A20 | API/other | A binary `PUT` skips most of what a `POST` does and answers 201 | n/a | not built |
| A21 | API/other | The `dataType` check of `DELETE data/{dataGuid}` is dead | n/a | no |
| A22 | API/other | Neither delete nor tags checks `locked` | n/a | yes |
| A23 | API/other | Unknown ids in `enabledFileAnalysers` and `enabledFileValidators` are skipped silently | n/a | no |
| A24 | API/other | An `allowedContributors` entry without `:` throws | n/a | no |
| A25 | API/other | `AuthorizeAction` runs the app's user action authorizers, `AuthorizeActions` (`enriched`) does not | n/a | not checked |
| A26 | API/other | `process/next`'s 403 has no `RequiredAuthenticationLevel`, instantiate's has | n/a | not checked |
| A27 | API/other | Upload and delete validate only when `ignoredValidators` is given, which the frontend never sends for them | n/a | yes |
| A28 | API/other | A `maxSize` of 0 blocks every upload in one check and means "no limit" in another | n/a | yes |
| A29 | API/other | A pending file scan with `validationErrorOnPendingFileScan: false` gives no issue | n/a | yes |
| A30 | API/other | The obsolete `allowedContributers` wins over `allowedContributors` when both are set | n/a | yes |
| A31 | API/other | `SetTags` validates the tag names before it reads the instance | n/a | no |
| A32 | API/other | `DELETE data/{id}` with no current task is a 500 | n/a | no |
| A33 | API/other | Storage's `PUT data/{id}` writes `/filename` from the header; every upload's file name is URL-decoded | n/a | n/a |
| A34 | API/other | The `ContentTypeNotAllowed` issue can come twice | n/a | yes |
| A35 | API/other | Instantiate's PDP check: 403 whether the PDP denies or is down | n/a | differs (Storage decides) |
| A36 | API/other | `ValidateInstantiation` checks nothing for a service owner | n/a | yes |
| A37 | API/other | `GET parties` ignores `allowedToInstantiateFilter` for an organisation or a service owner | n/a | yes |
| A38 | API/other | `bootstrap-form` with two data elements of one referenced data type answers 500, not 400 | n/a | no (400) |
| A39 | API/other | Altinn Authentication's JWKS encodes `n` and `e` in standard base64 with padding, not base64url | n/a | differs (accepts both since the full-stack run) |
| A40 | API/other | The unchecked party lookup turns every Register failure except 404 into "Unauthorized for party", so an outage is a 403 at instantiation | n/a | no (502) |
| A41 | API/other | Access Management gives every person `privatperson` (legacy `priv`) on their own party; a structural role removed from the test data stays | n/a | n/a |
| A42 | API/other | Real Register's `GET parties/{id}` refuses (401) a party the caller cannot represent; the minimal stack's emulator serves it | n/a | n/a (Go now reads unchecked, as .NET) |
| A43 | API/other | A subform data type without `taskIds` can be created and edited in any task, but is only half validated and calculated | n/a | no (startup error, proposed) |
| A44 | API/other | POST and DELETE of data answer with the whole instance, PATCH with only the elements the caller may read | n/a | yes |
| A45 | API/other | `bootstrap-form/{uiFolder}` checks neither `actionRequiredToRead` nor that the folder belongs to the current task | n/a | yes (Storage decides reads) |
| A46 | API/other | The bootstrap validates the whole task but attaches only the issues of the elements it loaded | n/a | yes |
| A47 | API/other | Prefill and `DataCreation` run over a body the client sent; with `allowOverwrite` the prefill replaces what the client posted | n/a | yes (proposed) |
| A48 | API/other | `PrefillSI` keeps `allowOverwrite` in an instance field, so a reused service can carry it from one data type's file to another's | n/a | no (per file) |
| A49 | API/other | DELETE refuses a `classRef` type with `maxCount 1` and `minCount 1`, but `minCount` is checked nowhere else | n/a | yes |
| A50 | API/other | DELETE declares `DataPostResponse` and returns `DataDeleteResponse` | n/a | n/a (OpenAPI only) |
| A51 | API/other | Test apps set `allowUserCreate`, `allowUserDelete` and `allowInSubform`, which nothing reads | n/a | yes (ignored) |
| A52 | API/other | An SSB outage empties a code list until midnight | n/a | no (error; the last good list is served) |
| A53 | API/other | The SSB language fallback to `nb` never fires for KLASS's real answers | n/a | no (404 and 400) |
| A54 | API/other | KLASS query values are not URL-escaped | n/a | no |
| A55 | API/other | The `date` downstream parameter is in US format (`MM/dd/yyyy`) | n/a | yes |
| A56 | API/other | A bad `date` query parameter of an SSB list is a 500 | n/a | yes |
| A57 | API/other | `orderBy=selectCodes` sorts by substring position | n/a | yes |
| A58 | API/other | SSB code lists sort with the server's culture | n/a | no (bytes) |
| A59 | API/other | The SSB cache is unbounded and its keys come from the query | n/a | no (1000 entries) |
| A60 | API/other | Every query parameter is echoed into the downstream parameters, so the loop that adds "any other parameters" adds nothing | n/a | yes |
| A61 | API/other | The options endpoint prefers a provider over a file, the form bootstrap prefers the file | n/a | yes |
| A62 | API/other | `kommuner` options carry the long historical notes as help text | n/a | yes |
| A63 | API/other | The doc comment of `AddSSBClassificationCodelistProvider` names an enum value, `Custom`, that does not exist | n/a | n/a |
| A64 | API/other | A duplicate options provider id is silently ignored | n/a | no (startup error) |
| M1 | Maskinporten | **Security:** the grant's error and parse paths put the whole response body, possibly the token, in the exception message | n/a | no |
| M2 | Maskinporten | The JWK's `alg` and `use` are required, and then `alg` is ignored (always RS256) | n/a | yes |
| M3 | Maskinporten | An authority without a trailing slash loses its last path segment in the well-known lookup | n/a | yes |
| M4 | Maskinporten | The token endpoint is built from the authority, not taken from the well-known document | n/a | yes |
| M5 | Maskinporten | `Ocp-Apim-Subscription-Key` is added to the exchange even when no key is configured | n/a | no |
| M6 | Maskinporten | The debug lines log the cached token and the bearer of the exchange (masked) | n/a | not checked |
| M7 | Maskinporten | `?test=true` on the exchange for the org `ttd` only, hard-coded | n/a | not checked |
| F1 | Frontend | An empty integer field shows a minimum error when the form opens (Ajv `coerceTypes`) | n/a | same |
| P1 | Process | A `reject` the BPMN does not list still abandons the task when `write` is permitted | n/a | no (design) |
| P2 | Process | A custom action needs its own grant and a task type action grant | n/a | yes |
| P3 | Process | A user action's data is saved before validation and stays when validation fails | n/a | n/a |
| P4 | Process | The callback body's `commandKey` is never compared with the route | n/a | no (design) |
| P5 | Process | A command key the token does not list gets 401; the doc says 404 | n/a | yes |
| P6 | Process | A missing state (422) is reported before an unknown command (404) | n/a | yes |
| P7 | Process | Deterministic command errors are retryable, retried for a day | n/a | no (design) |
| P8 | Process | The instance inside the callback state is PascalCase | n/a | no (design) |
| P9 | Process | `CommonTaskFinalization` runs elements in parallel on one mutator; `saveToDataType` duplicates | n/a | no (design) |
| P10 | Process | Gateways take flows from `<outgoing>`, other elements from `sourceRef` | n/a | no (design) |
| P11 | Engine | `operationId` length is not validated; the database error is retried | n/a | n/a |
| P12 | Engine | A 2xx body that is not the response object, or a defer without delay, fails the step for good | n/a | n/a |
| P13 | Process | `altinn:flowtype` is read and never used | n/a | yes |
| P14 | Process | `currentTask.ended` is never set | n/a | yes (design) |
| P15 | Process | Hidden data is removed at task end without the user's language | none | no (design) |
| P16 | Process | `autoPdfTaskIds` go into the PDF URL unescaped | n/a | no (design) |
| P17 | Process | An app gateway is silently ignored when a flow of the gateway has a condition | n/a | n/a |
| P18 | Process | A gateway reads the data type of the task being left (or the start event); only JSON `true` passes | none | yes (design) |
| P19 | Process | `process_status_conflict` on a callback's own save is an unhandled 500 | n/a | no (design) |
| P20 | Process | Every `process/next` 409 has `"validationIssues": null` except `concurrentTransition` | n/a | no (design) |
| P21 | Storage | A mutation replay ignores the body and returns the current instance | n/a | yes (design) |
| P22 | Engine | Any unmarked 404 is retried for a day; the host's non-retryable status list is unused | n/a | n/a |
| P23 | Process | Instantiation stamps its events at request time from two clock reads | n/a | n/a |
| P24 | Process | After a service task the process ends at the time the task was entered, before the PDF exists (captured) | n/a | yes (design) |
| P25 | Process | An action no task declares is accepted when the PDP permits it and `write` (captured) | n/a | no (design) |
| P26 | Process | Localtest: a new service owner token before every call (captured) | n/a | no (design) |
| P27 | Storage | `process/history` shows only the last visit of each task, `occured` = process start (captured) | n/a | yes (design) |
| P28 | Process | `processTasks` lists user tasks first, then service tasks, whatever the file order | n/a | yes |
| P29 | Process | A `reject` action with surrounding whitespace in the BPMN is not recognised | n/a | no |
| P30 | Process | A gateway `default` that names no outgoing flow is silently no default | n/a | no |
| P31 | Process | A flow to a non-existent element is dropped, and the transition then fails with a 500 | n/a | no |
| P32 | Process | A gateway without conditions and without outgoing flows yields nothing instead of failing | n/a | no |
| P33 | Process | A code rotation can fail callbacks permanently across replicas | n/a | yes |
| P34 | Process | A broken reloaded app codes file makes every mint and callback throw (500), not 401 (from code, not run) | n/a | no |
| P35 | Process | `ListWorkflows` fetches every workflow with its full state | n/a | no |
| P36 | Process | The callback token and the callback state are signed with the same key, without domain separation | n/a | yes |
| P37 | Storage | Storage URL-decodes a multipart part's file name | n/a | n/a |
| P38 | Storage | `PUT datavalues` bypasses the processing lock and the versions | n/a | yes |
| P39 | Storage | A mutation's instance events may omit `instanceId`; `PUT process/instanceandevents` requires it | n/a | no |
| P40 | Storage | `process/history` answers 500 for good after a process event without `processInfo` | n/a | no |
| P41 | Storage | The SQL guard against unfenced writes to a processing instance never fires | n/a | yes |
| P42 | Storage | `expectedProcessStatus` is matched case-insensitively | n/a | yes |
| P43 | Process | A gateway loop recurses without bound | n/a | no |
| P44 | Storage | Multipart part names are compared with their escapes intact | n/a | no |
| P45 | Engine | A permanently failed acquire blocks the instance until it is resumed or abandoned | n/a | yes |
| P46 | Process | The release that hard-deletes is not idempotent | n/a | yes |
| P47 | Engine | The engine's read API hands out the sealed state | n/a | n/a |
| P48 | Process | Reading an instance depends on the workflow engine | n/a | yes |
| P49 | Process | The PDF file name depends on the host OS | n/a | yes |
| P50 | Process | `process/next` after a failed acquire answers 500 `stepFailed`, not 409 `resumeRequired` | n/a | yes |
| P51 | Engine | The attempt that exhausts a step's retries is recorded with `wasRetryable: false` | n/a | n/a |
| P52 | Engine | A resume resets `retryCount` and `firstFailedAt` but keeps the `errorHistory` | n/a | n/a |
| P53 | Engine | A step past `maxExecutionTime` is recorded with no status and the text of any cancellation | n/a | n/a |
| P54 | Process | For a failed acquire, `workflow.targetTask` in `enriched` is the transition's target while the instance is in the old task | n/a | yes |
| P55 | Process | `process/resume`'s failure answer carries the title of `process/next` | n/a | not checked |
| P56 | Process | Stripping shadow fields drops every `null` of the model (JSON round trip) | n/a | no |

Totals:

- Items per area: Expressions 14, Layout 3, Expression validation 5, Required 3, DataAnnotations 8, Texts 1,
  Calculations 10, API/other 64, Maskinporten 7, Frontend 1, Process and workflow engine 56. That is 172 in all (103
  before the M4 additions of 2026-12-13: A13 to A42, S8, M1 to M7, F1 and P50 to P56, whose `Go mirrors` column says
  what the Go code does; "not checked" means the M4 notes only have the planning entry). The P items were found while
  designing M3 (2026-12-12), from the source and (P20, P24 to P27) from the .NET run recorded in
  `docs/m3-reference/`, and their `Go mirrors` column says what the design prescribes ("design") until the code
  exists. P28 to P49 were recorded by the M3 implementers (WP1 to WP5, 2026-12-12) while building the Go code, so
  their `Go port:` lines say what the Go code does. P50 to P56 are from M4. L3 and A43 to A64 (23 items) are from M5 (2026-12-26): L3 and
  A43 to A51 were found by reading the source for the subforms design, so their `Go mirrors` column says what the design
  proposes where it is not built; A52 to A64 come with the SSB code lists, built in M5.
- Shared tests:
  - C9 is enforced in full, as a recorded difference: the test's `expectsBackend` pins the C# default and its
    `expects` the frontend's kept value.
  - C1 is enforced for evaluation errors that come from the data, with the same result on both sides, but not for
    Storage failures.
  - E6 is pinned only in its error message.
  - V1 has a test that is disabled for the frontend.
  - The other expression, layout, validation and calculation items have no shared test.
- M1 is the one item that looks like a real security bug (a credential in an exception message).

## Expressions

### E1. `round` formats with .NET `N`: thousands separators, and a negative precision is literal text

- `.NET:` `Altinn.App.Core/Internal/Expressions/ExpressionEvaluator.cs:649-670`,
  `number.ToString($"N{precision}", CultureInfo.InvariantCulture)` (669).
  - `["round", 1234567.891, 2]` gives "1,234,567.89".
  - `["round", 2.5, -5]` gives "N-5".
  - `["round", -3.2, -5]` gives "-N-5".
- `Shared test:` no shared test. `evaluation/functions/round/` has 12 files, all with values under 10 and precision
  null, 0 or 2.
- `Frontend:` `features/expressions/expression-functions.ts:622-626` uses `toFixed`.
  - There is no separator: "1234567.89".
  - A negative precision throws a RangeError.
- `Go port:` mirrors (`internal/expr/round.go`; `internal/expr/eval_test.go:225,229-230`).
- `Assessment:` a bug. A function named `round` that returns a number with grouping separators cannot be read back as
  a number (`ParseNumber` rejects the comma), and it disagrees with the frontend.

### E2. `round` rounds exact binary ties to even

- `.NET:` same line (669). Runs on .NET 8, 10 and 11 gave the same results:
  - `2.5` with precision 0 gives "2".
  - `-2.5` gives "-2".
  - `0.125` with precision 2 gives "0.12".
- `Shared test:` no shared test (same folder, no tie).
- `Frontend:` `toFixed` rounds an exact tie away from zero: "3", "-3", "0.13" (Node 24).
- `Go port:` mirrors (`internal/expr/round.go:66`; `internal/expr/eval_test.go:220-222`).
- `Assessment:` a bug for users: the frontend shows "3" where the backend computes "2" for the same data.

### E3. Decimal arithmetic can return negative zero

- `.NET:` `ExpressionEvaluator.cs:915-919` (`Plus`) and `1122-1136` (`PerformArithmeticWithReducer`).
  - The arithmetic runs in `decimal` and is cast back to `double`.
  - `-5m + 5m` keeps the sign, so the result is the double -0. The same holds for `["minus", -5, -5]` and
    `["multiply", -5, 0]`.
  - `ToStringForEquals` writes it as "-0" (`ExpressionValue.cs:384`).
  - So `["equals", ["plus", -5, 5], 0]` is false, and `concat` gives "-0".
- `Shared test:` no shared test.
  - The plus, minus and multiply cases that expect 0 never produce -0 in .NET, and the runners compare numbers by
    value.
  - No test passes an arithmetic result into `equals`, `notEquals` or `concat`.
- `Frontend:` `expression-functions.ts:377-379` (decimal.js). `equals` casts numbers with `JSON.stringify`
  (`features/expressions/index.ts:274`), which writes -0 as "0", so the frontend gives true.
- `Go port:` mirrors (`internal/expr/decimal.go:13`; `internal/expr/eval_test.go:195`).
- `Assessment:` a bug. A sum that cancels out to zero is "not equal to 0" only on the backend.

### E4. Numbers as text use .NET's exponent form

- `.NET:` `ExpressionValue.cs:384`, `Number.ToString(CultureInfo.InvariantCulture)`.
  - This is used by `equals`, `concat` and the string functions.
  - 0.00001 gives "1E-05", 1e17 gives "1E+17" and 1e21 gives "1E+21". A plain form is used only from 1E-04 to 1E+16.
- `Shared test:` no shared test. A search for exponent-form expectations and large or small literals found only
  exponent inputs to arithmetic (`divide`, `average`, `greaterThan` etc.), never a number turned into text.
- `Frontend:` `JSON.stringify` (`features/expressions/index.ts:274`) gives "0.00001", "100000000000000000" and
  "1e+21". So `["equals", 0.00001, "0.00001"]` is true in the frontend and false in .NET.
- `Go port:` mirrors (`internal/expr/value.go:301` `FormatNumber`; `internal/expr/eval_test.go:186,314-319`).
- `Assessment:` a quirk with a real disagreement. It is rarely hit (amounts are seldom that small or large).

### E5. Numeric and comma-separated function names are accepted

- `.NET:` `Altinn.App.Core/Models/Expressions/ExpressionConverter.cs:119-127` uses
  `Enum.TryParse<ExpressionFunction>(name, ignoreCase: false, ...)`, which accepts numbers and comma lists.
  - `"1"` is `dataModel` (`ExpressionFunction.cs:19-25`: `LITERAL_VALUE = -1`, `INVALID = 0`, then the functions).
  - `"a, b"` is the bitwise OR of two members.
  - `"99"` parses to an undefined value and then throws `UnreachableException` at evaluation
    (`ExpressionEvaluator.cs:131`).
- `Shared test:` no shared test.
  - `functions/unknown/` and `invalid/` test unknown names, a wrong case and a non-string name, but no numeric name.
- `Frontend:` the name must be a key of the function table; anything else is "Function "1" not implemented"
  (`features/expressions/validation.ts:178`).
- `Go port:` differs. These names are unknown functions.
- `Assessment:` a bug (an artefact of `Enum.TryParse`), harmless in practice.

### E6. An unknown function, or a wrong argument count, is found only when the expression is evaluated

- `.NET:` the converter turns an unknown name into `INVALID` without an error (`ExpressionConverter.cs:103-107`). The
  error comes at evaluation: `ExpressionEvaluator.cs:128-130`, "Function ... not implemented in backend".
  - A layout or `validation.json` with such an expression loads fine.
  - The error is a failed request (validation, PDF, process next) the first time that expression is evaluated, and
    only if it is evaluated at all.
- `Shared test:` enforced only in its message.
  - `evaluation/invalid/func-not-implemented.json`, `invalid/wrong-function-capitalization.json` and
    `functions/unknown/*.json` (3 files) expect `Function "<name>" not implemented`.
  - No test says when the error is raised or what happens to the component.
- `Frontend:` validates the expression before evaluating it.
  - On an error it logs (`features/expressions/validation.ts:241-259`) and uses the property's default value
    (`features/expressions/evaluateDescriptor.ts:33-35`), for example "not hidden".
  - So the frontend shows the form, and the backend fails the request.
- `Go port:` mirrors (`internal/expr/expr.go:31`, `internal/expr/eval.go:120-122`). The layouts and `validation.json`
  are parsed at startup (`internal/api/validation.go`), but the function name is still only checked when evaluated.
- `Assessment:` a quirk with a real disagreement. An app with a typo works in the browser and fails on the server.
  Checking names at load time would be a small, safe change.

### E7. String functions compare with the invariant culture

- `.NET:` `ExpressionEvaluator.cs`:
  - `contains` (317), `endsWith` (513), `startsWith` (534) and `stringIndexOf` (582) use
    `StringComparison.InvariantCulture`.
  - `commaContains` (555) uses `StringComparer.InvariantCulture`.
  - `stringReplace` (601) uses `StringComparison.InvariantCulture`.
  - A soft hyphen and NUL are ignored, and a combining sequence equals its precomposed form. On .NET 11, `"abc"`
    contains `"a­b"`, and `"abc".IndexOf("­")` is 0.
  - `equals` is ordinal (`ExpressionEvaluator.cs:984`), so `contains(a, b)` can be true where `equals(a, b)` is false.
- `Shared test:` no shared test. `contains/case-sensitivity.json` and `startsWith/case-sensitivity.json` pin case
  sensitivity only, which both comparisons share. No test has an ignorable or combining character.
- `Frontend:` ordinal `includes`, `startsWith`, `endsWith` and `indexOf` (`expression-functions.ts:705-729,753-768`).
- `Go port:` differs. Go compares ordinally (`internal/expr/functions_string.go:12`).
- `Assessment:` a bug. Culture-sensitive matching is not what a form rule expects, and the frontend disagrees.

### E8. `stringSlice` with an end before the start throws a .NET exception

- `.NET:` `ExpressionEvaluator.cs:604-647`.
  - After clamping, `subject.Substring(start, end - start)` (646) gets a negative length.
  - `["stringSlice", "hello", 3, 1]` throws `ArgumentOutOfRangeException`, not an expression error.
- `Shared test:` no shared test. `stringSlice/end-before-start.json` (`"hello", 0, -8`) clamps the end to 0, which
  equals the start, so its length is 0.
- `Frontend:` `String.prototype.slice` gives "" (`expression-functions.ts:739-751`).
- `Go port:` mirrors, with the .NET message (`internal/expr/eval_test.go:164`).
- `Assessment:` a bug (a missing clamp of `end` to `start`).

### E9. `formatDate` token `a` treats 12:00-12:59 as AM

- `.NET:` `Altinn.App.Core/Internal/Expressions/UnicodeDateTimeTokenConverter.cs:106-107`,
  `when.Value.Hour <= 12 ? "AM" : "PM"` (and "a.m."/"p.m." for nb and nn).
- `Shared test:` no shared test. `formatDate/valid-lowercase-a-{en,nb,nn,noLanguage}.json` use 05:06 and 15:06 only.
- `Frontend:` `utils/dateUtils.ts:71,133` uses `Intl.DateTimeFormat('en', {hour12: true})`, which gives PM for
  12:30.
- `Go port:` mirrors (`internal/expr/datefmt/format.go:55-63`; `format_test.go:56,58`).
- `Assessment:` a bug (off by one: should be `< 12`).

### E10. `formatDate` single-letter `H`, `m` and `s` give an empty string at zero

- `.NET:` `UnicodeDateTimeTokenConverter.cs:116`, `converted.TrimStart('0')` on the two-digit value. Midnight with
  `H` gives "", and `m` at :00 gives "".
- `Shared test:` no shared test. `formatDate/valid-uppercase-h.json` uses 05. No single-letter `m` or `s` test has a
  zero value.
- `Frontend:` `utils/dateUtils.ts:116` strips one leading zero from `H`, giving "0". `m` and `s` come from
  `Intl.DateTimeFormat` with `minute: 'numeric'`, which gives "0" (Node 24).
- `Go port:` differs on purpose: "0" (`internal/expr/datefmt/format.go:77-83`).
- `Assessment:` a bug.

### E11. `formatDate` has no quoting, and unknown letters are copied literally

- `.NET:` `UnicodeDateTimeTokenConverter.cs:87-145`.
  - The pattern is cut into runs of one letter.
  - A run without a mapping, including `'`, is appended as it is (139).
  - A known letter inside quotes is still formatted, so `"'at' HH"` becomes `'AMt' 05`.
  - `uuu` maps to `yyy` (33), unlike `u`, `uu` and `uuuu` (`yyyy`).
- `Shared test:` no shared test. No `formatDate` file has a quote or an unsupported letter.
  `valid-lowercase-uuu.json` expects "2023", which both mappings give for a four-digit year.
- `Frontend:` `utils/dateUtils.ts:52-76` splits on non-alphanumerics. An unknown token becomes `Unsupported: ...`, which
  `formatDate` turns into an error (`expression-functions.ts:611-613`).
- `Go port:` mirrors (`internal/expr/datefmt/doc.go:13`).
- `Assessment:` a quirk. LDML quoting is standard, and the two sides disagree (literal output against an error).

### E12. A timestamp without an offset is read in the server's local time zone

- `.NET:` `UnicodeDateTimeTokenConverter.cs:184-190`, `DateTimeOffset.TryParse(..., DateTimeStyles.RoundtripKind)`.
  - A value without an offset gets the machine's offset.
  - On a machine in Europe/Oslo, `2023-03-26T02:30:00`, which does not exist there, gives `+01:00` without an error.
  - This matters only for comparisons (`isBefore` etc.) of two offset-less values across a DST change.
  - The result depends on the host's TZ setting.
- `Shared test:` no shared test (no DST case in `compare-*`).
- `Frontend:` treats them as browser-local, and refuses to compare a local timestamp with a zoned one, as .NET does
  (`expression-functions.ts:1120-1126`).
- `Go port:` differs. It uses UTC wall clock (`docs/m2-expressions-notes.md` section 3, Dates).
- `Assessment:` a quirk. The result depends on the host, which is unusual for a server.

### E13. An object or array as text escapes non-ASCII

- `.NET:` `ExpressionValue.cs:385-386`, `JsonSerializer.Serialize(this)` with the default encoder. `{"a":"blåbær"}`
  becomes `{"a":"blåbær"}` in `concat`, in `equals` against a string, and in error messages.
- `Shared test:` no shared test. `object/object.json` has non-ASCII, but compares the object as JSON, not as text.
- `Frontend:` `JSON.stringify` keeps the characters.
- `Go port:` differs. It writes UTF-8 unescaped.
- `Assessment:` a quirk, rarely visible.

### E14. `gatewayAction` and `language` ignore their arguments

- `.NET:` `ExpressionEvaluator.cs:114-115` call the state without checking `args.Length`.
- `Shared test:` no shared test. `language/*.json` and `gatewayAction/*.json` call them without arguments.
- `Frontend:` both are declared with `args()` (`expression-functions.ts:159-162,223-226`), so an extra argument is a
  validation error ("Expected 0 argument(s)").
- `Go port:` mirrors (`internal/expr/eval.go:234`).
- `Assessment:` a quirk. Every other function checks its argument count.

## Layout model and hidden

### L1. Mutually dependent `hidden` expressions, or `text` variables that refer to each other, overflow the stack

- `.NET:` the hidden state is memoised only after it is computed.
  - `Altinn.App.Core/Models/Expressions/ComponentContext.cs:93-104` sets `_isHidden` after `Component.IsHidden`
    returns.
  - A `component` lookup evaluates the target's hidden state (`ExpressionEvaluator.cs:276`).
  - So A hidden by `["component", "b"]` and B hidden by `["component", "a"]` recurse without end.
  - The same happens for a text variable with `dataSource: "text"` that points back
    (`Altinn.App.Core/Internal/Texts/TranslationService.cs:252,317`, no depth limit).
  - A StackOverflowException cannot be caught in .NET, so this ends the process, not just the request.
- `Shared test:` no shared test. `context-lists/recursiveGroups/*` are nested groups, not cycles. No test has
  mutually dependent hidden expressions or text resources.
- `Frontend:` not checked.
- `Go port:` differs. It returns an error, "the hidden expression of component X depends on itself"
  (`internal/layout/context.go:139-146`), and limits text nesting to 32 levels (`internal/layout/text.go:10-27`).
- `Assessment:` a bug. An app configuration mistake can crash the app process.

### L2. Layouts are parsed into components on every use, so a semantic error shows at the first request, not at startup

- `.NET:` at startup `Altinn.App.Core/Internal/App/AppFilesLoader.cs:153-165` checks only that every JSON file parses.
  - Calculations are an exception: they are fully parsed at load (166-178).
  - The layouts are turned into components on each `GetLayoutModelForFolder`
    (`Altinn.App.Core/Implementation/AppResourcesSI.cs:194-212`), with `JsonDocument.Parse` and `PageComponent.Parse`
    per page (273-274).
  - A page that is listed but missing, both `$Pages.Order` and `$Pages.Groups`, a duplicate component id or a
    malformed component fails then (`AppResourcesSI.cs:247-269`).
  - Also: the parsed model is not cached, so every validation re-parses every page of every folder.
- `Shared test:` no shared test of the timing. `invalid/two-components-same-id.json`, `invalid/two-groups-same-child.json`
  and `invalid/group-missing-child.json` (`disabledFrontend`) pin the error message, not when it appears.
- `Frontend:` parses the layouts when the form loads.
- `Go port:` differs. It parses the layouts once at startup and refuses to start on an error
  (`internal/api/validation.go`, `newValidators`).
- `Assessment:` a quirk, plus a performance cost. Calculations already show that load-time parsing is the intended
  direction.

### L3. A missing default data element of the task folder gives no component contexts, so subform entries are not validated or cleaned

Found while designing subforms (`design/subforms.md`, 2026-12-26, from reading source).

- `.NET:` `Altinn.App.Core/Models/Layout/LayoutModel.cs:44-47`: when the task folder's own default data element is
  missing, `GenerateComponentContexts` returns nothing. The contexts of a Subform component's entries are generated from
  the task folder's contexts, so no entry gets Required validation or hidden-data removal.
- `Shared test:` none.
- `Frontend:` -
- `Go port:` mirrors (`internal/layout/state.go:54-58`).
- `Assessment:` a quirk. It needs a task whose data type has no element, which the minimum count of the type normally
  prevents at `process/next`.

## Expression validation

### V1. A field whose value is null is not validated

- `.NET:` `Altinn.App.Core/Features/Validation/Default/ExpressionValidator.cs:173-176`,
  `if (formDataWrapper.Get(resolvedField.Field) == null) return;` with the comment "Assume that the required
  validator will catch empty fields."
- `Shared test:` contradicted/disabled: `validation/ignore-value-null.json`.
  - It has `disabledFrontend: true`.
  - It has a rule with `condition: true` on `personer.navn`, where every row's value is null.
  - It expects no issues.
- `Frontend:` `features/validation/deriveValidationState.ts:104-152` (`getExpressionValidations`) evaluates the
  condition whatever the value is. So the same rule shows three errors in the browser and none from the backend.
- `Go port:` mirrors (`internal/validate/expression.go:324`).
- `Assessment:` the two sides disagree, and the shared test records the disagreement instead of resolving it.
  - Rules like "if X is checked, Y must be filled" (a condition on a null value) are silently backend-only no-ops.
  - Whichever side is right, one of them has a bug.

### V2. The hidden-field check is a plain string prefix

- `.NET:` `ExpressionValidator.cs:126-133`,
  `resolvedField.Field.StartsWith(d.Field, StringComparison.InvariantCulture)`.
  - A hidden component bound to `form.name` also suppresses rules on `form.nameExtra`.
  - A hidden `people[1]` also suppresses `people[10]` to `people[19]`.
  - The prefix is needed for groups and rows, but there is no check for a `.` or `[` after it.
- `Shared test:` no shared test.
  - None of the 11 `validation/*.json` files has a field that is a string prefix of another.
  - The .NET-only `Features/Validators/expression-validation-tests/backend/hidden-*.json` (copied to
    `internal/sharedtests/testdata/dotnet-validation-backend/`) do not have one either.
- `Frontend:` skips by the node's own hidden state (`deriveValidationState.ts:413`), not by path.
- `Go port:` mirrors (`internal/validate/expression.go:361`).
- `Assessment:` a bug.

### V3. Every field in the data is validated, including fields no component shows

- `.NET:` `ExpressionValidator.cs:118-123` expands each configured field over the data with `GetResolvedKeys`. It runs
  the rules for every row unless a hidden component covers the field (V2).
  - A field that is in the data model but not bound to any component is validated.
  - A field on a page that is not in the page order is validated too.
- `Shared test:` no shared test. In all 11 `validation/*.json` files every validated field is bound to a component.
- `Frontend:` runs expression validations per component node for that node's bindings only
  (`deriveValidationState.ts:104-112,303-308`). An unbound field is never validated in the browser.
- `Go port:` mirrors (`internal/validate/expression.go:292-307`).
- `Assessment:` likely a bug.
  - `process/next` can be blocked by an error the user cannot see or fix in the form.
  - A third-party or system-filled field is the typical case.

### V4. `validation.json` is parsed on every validation run, so a configuration error appears only then

- `.NET:`
  - `ExpressionValidator.cs:90-95` reads the file for each data element at each validation.
  - `ParseExpressionValidationConfig` (`375-440`, called at 116) resolves definitions and deserializes every rule
    each time.
  - An expression that does not parse, or a severity other than `error`, `warning`, `info` or `success`, throws then:
    the first `PATCH`, `validate` or `process/next` fails, not startup. At load only JSON syntax is checked
    (`AppFilesLoader.cs:153-165`).
  - Two more effects of building the result before resolving it:
    - The list entry of a field is created before its rules are resolved (420-424), so a field whose every rule was
      skipped is still expanded over the data.
    - A malformed field name still throws.
- `Shared test:` no shared test.
- `Frontend:` resolves the config once when the data model loads (`features/customValidation/customValidationUtils.ts:120`).
- `Go port:` differs. It parses once at startup and fails there (`internal/validate/expression.go:57`,
  `internal/api/validation.go`). What .NET only logs is collected in `Skipped()` and logged.
- `Assessment:` a quirk with a cost: repeated parsing, and late failure of a broken app. It matches E6 and L2.

### V5. A definition can only refer to a definition earlier in the file

- `.NET:`
  - `ExpressionValidator.cs:235` looks the `ref` up in the definitions resolved so far.
  - A forward reference is logged ("Could not resolve reference ...") and the definition is dropped.
  - The result depends on JSON property order.
- `Shared test:` no shared test. `override.json`, `many-errors.json` and `many-errors-direct.json` use refs only from
  `validations` to `definitions`.
- `Frontend:` the same rule, with the log text "Make sure it is defined before it is referenced"
  (`features/customValidation/customValidationUtils.ts:21-27`).
- `Go port:` mirrors.
- `Assessment:` a quirk that both sides share. Low priority.

## Required validation

### R1. "Empty" differs from the frontend: a whitespace-only string is empty in .NET

- `.NET:` `Altinn.App.Core/Internal/Expressions/LayoutEvaluator.cs:154-158` treats as empty:
  - null,
  - `string.IsNullOrWhiteSpace`,
  - an `ICollection` with `Count == 0`.
- `Shared test:` no shared test. The shared tests have no Required validation (`validation/` is expression validation
  only).
- `Frontend:` `features/validation/nodeValidation/emptyFieldValidation.ts:30-36`.
  - A value is filled when `String(value).length > 0` for a string, number or boolean.
  - So `"  "` is filled.
  - An object or a non-empty list counts as empty there.
- `Go port:` mirrors .NET (`internal/validate/required.go:83-90`).
- `Assessment:` a quirk. The two sides disagree: a user who types a space sees no error and is then stopped at
  `process/next`.

### R2. Every binding of a required component is checked

- `.NET:` `LayoutEvaluator.cs:151` loops over all `DataModelBindings`. For an option component that includes `label`
  and `metadata`.
- `Shared test:` no shared test (as R1).
- `Frontend:` checks only `simpleBinding` (`validateEmptyFieldOnlyOneBinding`) for Dropdown, RadioButtons,
  LikertItem, PersonLookup, OrganizationLookup and BrokerFileTransfer (`layout/*/index.tsx`, for example
  `layout/Dropdown/index.tsx:58-60`). Checkboxes, MultipleSelect, List and ImageUpload have their own checks.
- `Go port:` mirrors (`internal/validate/required.go:66`).
- `Assessment:` a bug. A required Dropdown with an empty `label` binding fails `process/next` with no error shown in
  the form.

### R3. `componentTitle` is left out when the title is an expression

- `.NET:` `LayoutEvaluator.cs:164-173`. A non-literal `title` reaches `// TODO: consider evaluating the expression and
  translate the result`, and the parameter stays null.
- `Shared test:` no shared test.
- `Frontend:` evaluates the title for its own required message.
- `Go port:` mirrors (`internal/validate/required.go:27`).
- `Assessment:` a known gap (the TODO), not a bug.

## Schema and DataAnnotations validation

These concern the `DataAnnotations` validator: MVC model validation on the C# model that Designer generates. The Go
port replaces it with JSON Schema validation that follows the frontend (`docs/m2-schema-validation-notes.md`).
"Go mirrors" is therefore "no" except where noted.

### S1. `code`, `description` and `customTextKey` are all the English attribute message

- `.NET:` `Altinn.App.Core/Features/Validation/Helpers/ModelStateHelpers.cs:48,51,52` set all three to the message,
  for example "The field X must be between A and B."
  - Severity comes from configurable prefixes (`GeneralSettings` soft, fixed, info and success prefixes), which are
    stripped (62-102).
- `Shared test:` n/a.
- `Frontend:` uses `customTextKey` as a text key, with the fallback `description || code || customTextKey`
  (`features/validation/backendValidation/backendValidationUtils.ts:189-196`). The user sees the raw English sentence
  in every language.
- `Go port:` differs. `code` is the keyword, and the text is in nb, nn or en.
- `Assessment:` a bug for a Norwegian user. A message is used as a key.

### S2. `[Required]` is generated only for value types

- `.NET (Designer):` `Converter/Csharp/JsonMetadataToCsharpConverter.cs:246-249` (also 221-224 with the comment
  `// Why [Required] only on value types?`, and 419-422).
  - A property that is required and not nillable (or has `minItems` > 0) gets `[Required]` only if it is int,
    decimal, bool, DateTime and similar.
  - It is never added for a string, an object or a list.
  - The value-type property is emitted nullable (`int?`, 253), so the attribute does fire on null.
- `Shared test:` n/a.
- `Frontend:` drops the schema `required` keyword. Required is left to the layout's `required`.
- `Go port:` differs. There is no issue for `required` (layout `required` only, as the frontend).
- `Assessment:` an inconsistency that the generator's own comment questions: an empty required string passes and an
  empty required number fails.

### S3. `pattern` must match the whole value

- `.NET (Designer):` `JsonMetadataToCsharpConverter.cs:484-485,515-516` copy `pattern` into
  `[RegularExpression(@"...")]` without anchors.
  - The BCL `RegularExpressionAttribute` accepts only a match that starts at 0 and covers the whole string. This is
    from the BCL documentation; it was not read in this repository.
- `Shared test:` n/a.
- `Frontend:` Ajv tests the pattern unanchored, as JSON Schema specifies.
- `Go port:` differs. It is unanchored, as Ajv.
- `Assessment:` a bug against the JSON Schema meaning. A pattern without `^...$` is stricter on the backend.

### S4. The generator adds checks that are not in the schema; two of its regexes are malformed

- `.NET (Designer):` `JsonMetadataToCsharpConverter.cs:571-628`, applied when the schema has no range (445-450).
  - `[Range]` for `@xsdType` integer types: Int32 or Int64 bounds; `positiveInteger` at least 1, and so on
    (630-657).
  - Regexes for gYear, gYearMonth, gMonth, gDay, time, duration and date.
  - gMonth `^0[1-9]|1[0-2]$` (596) and gDay `^0[1-9]|[1,2][0-9]|3[0,1]$` (600) anchor only the outer alternatives, and
    use `[1,2]` and `[0,1]`, which also match a comma (so "3," passes as a gDay).
- `Shared test:` n/a.
- `Frontend:` none of these checks exist.
- `Go port:` differs. They are not made (`docs/m2-schema-validation-notes.md` section 4, ".NET" row d).
- `Assessment:` the range checks are a deliberate quirk. The two regexes are bugs, masked partly by the whole-value
  match of S3.

### S5. `totalDigits` is enforced only by .NET

- `.NET (Designer):` `JsonMetadataToCsharpConverter.cs:495-506` and `Utils/RestrictionsHelper.cs:29,36` build a
  `[RegularExpression]` from `totalDigits`.
- `Shared test:` n/a.
- `Frontend:` Ajv ignores the keyword. There is no `totalDigits` anywhere in `src/App/frontend/src`.
- `Go port:` mirrors .NET: it is enforced, so `process/next` keeps rejecting what the frontend accepts.
- `Assessment:` a quirk with a real disagreement: an error appears only after submit.

### S6. Many schema keywords are not enforced by .NET

- `.NET (Designer):` the generator writes attributes for these keywords only:
  - `minLength` and `maxLength` (461-469),
  - `minimum`/`maximum` (or `minInclusive`/`maxInclusive`) (470-474),
  - `pattern`,
  - `totalDigits`,
  - `readOnly` (`[BindNever]`, 440-443),
  - `required`/`minItems` (S2).
  - `exclusiveMinimum` and `exclusiveMaximum` are collected (`Converter/Metadata/MetamodelRestrictionUtils.cs:26-27`)
    but never read.
  - `enum`, `const`, `maxItems`, `multipleOf`, `format` and the `format*` limits have no mapping.
- `Shared test:` n/a.
- `Frontend:` enforces all of them through Ajv.
- `Go port:` differs. It enforces them, as the frontend does.
- `Assessment:` a gap. A client other than the app frontend (API, system user) can store values the schema forbids.

### S7. A schema `errorMessage` never reaches the C# attribute

- `.NET (Designer):` `JsonMetadataToCsharpConverter.cs:433-436` would add `ErrorMessage = "..."` from
  `element.Texts`. Nothing in `DataModeling` fills `Texts` (`ElementMetadata.cs:20,94`).
- `Shared test:` n/a.
- `Frontend:` uses `errorMessage` as the text key (`features/validation/schemaValidation/SchemaValidation.tsx:72-73`).
- `Go port:` differs. It uses `errorMessage` as `customTextKey`, as the frontend does.
- `Assessment:` dead code in the generator. Low priority.

### S8. The generated C# property of `SF_validate-tags` is `SF_validatetags`

- `.NET:` the generated model of the test app, `src/test/apps/expression-validation-test/App/models/skjema.cs:88-90`,
  has `SF_validatetags` (with a `ShouldSerialize` method), and the app's `logic/Validation/AllTagsValidator.cs:23`
  reads `SF_validatetags`. The JSON property is `SF_validate-tags`. Which part of the Designer generator drops the
  hyphen was not looked up (line not verified).
- `Shared test:` n/a.
- `Frontend:` uses the JSON name.
- `Go port:` n/a; the Go code reads the JSON name (`examples/expression-validation-test/main.go`).
- `Assessment:` not a bug, but app code ported from C# must translate property names.

## Texts

### T1. A text resource whose value is null translates to its key

- `.NET:`
  - `Altinn.App.Core/Internal/Texts/TranslationService.cs:202-222` returns null for a null `value`.
  - `Altinn.App.Core/Internal/Expressions/LayoutEvaluatorState.cs:371` turns null into the key.
  - So `text`, `pageName` and `componentTitle` show `some.key`.
- `Shared test:` no shared test. No `text/*.json` file has a null value.
- `Frontend:` not checked.
- `Go port:` differs. A null value reads as "" (`internal/layout/data.go:40`, `internal/layout/text.go:33`).
- `Assessment:` a quirk. "Missing" and "explicitly null" look the same to the user.

## Calculations

`DataModelFieldCalculator` runs the expressions in `models/{dataType}.calculation.json` and writes their results into
the data model. The shared tests are `testdata/expression-tests/calculation/` (60 files, format in
`testdata/expression-tests/README.md`). Their `expectsBackend`, `expectsFailureBackend` and `expectsWarnings` fields
can record a result for the backend alone, so an "enforced" test may pin a behaviour on which the two sides differ.

### C1. Any exception during evaluation is only logged, so a failed Storage read saves the write uncalculated

- `.NET:` `Altinn.App.Core/Features/DataProcessing/DataModelFieldCalculator.cs:161-176` puts
  `EvaluateExpressionToExpressionValue` in `catch (Exception e)`. It logs "Error while evaluating calculation for
  field {Field}" and returns, and the field keeps its value.
  - The comment (172-173) is about bad data, such as text where a number is expected.
  - The catch also takes failures that are not about the data. `["dataModel", x, "otherType"]` reads the other element
    through the accessor (`Altinn.App.Core/Internal/Expressions/LayoutEvaluatorState.cs:224-244`), which loads it
    from Storage on first use (`Altinn.App.Core/Internal/Data/InstanceDataUnitOfWork.cs:172-190`). When Storage
    fails, the calculation is skipped and the PATCH saves and answers 200 with a stale calculated field. Cancellation
    and evaluator bugs are swallowed the same way.
  - The element's own data is read outside the try (119), so a failure there still fails the request.
- `Shared test:` enforced by shared test for errors that come from the data, with the same result on both sides:
  - `errors/evaluation-error.json`: `["if", "yes", 1, "else", 2]` keeps the old value, the next calculation still
    runs, `expectsErrors: ["Expected boolean, got value \"yes\""]`.
  - `errors/unknown-function.json`: `expectsErrors: ["noSuchFunction"]`.
  - A Storage or other infrastructure failure has no shared test. The runners have no Storage.
- `Frontend:` `features/formData/calculations.ts:425-434` evaluates with `defaultValue: undefined` and skips the write
  on an error. All data is in memory, so there is no read that can fail.
- `Go port:` mirrors. `internal/calculate/run.go:96-108` logs any evaluation error, including a Storage error from the
  loader, and goes on. The element's own document is read outside (`run.go:83-86`) and its error fails the request.
- `Assessment:` a bug for infrastructure failures. A transient Storage error silently saves data that disagrees with its
  own calculations, where failing the request would let the client retry.

### C2. Every form data element of the task is calculated on every write, also elements the write did not touch

- `.NET:` `DataModelFieldCalculator.cs:54-75` runs for every form data element bound to the task
  (`GetFormDataElementsForTask`, 77-110). The changes are used only to add elements being created (98-108).
  - `CalculateFormData` loads each element's data (119), so a PATCH of one element reads every other form data element
    of the task that has a calculation file from Storage.
  - It is called for every data write through `DataModelFieldCalculatorProcessor.cs:28-36`.
- `Shared test:` no shared test. The README leaves which data types are calculated to each side's own tests
  (`testdata/expression-tests/README.md:110-111`). `dataTypes/per-data-type.json` and
  `dataTypes/without-calculations.json` calculate every element with a configuration, but they have no notion of
  which element was written.
- `Frontend:` the same. `runCalculations` (`calculations.ts:400-405`) runs every writable data model with a
  configuration whenever any model changed (`FormDataWriteStateMachine.tsx:319-325`).
- `Go port:` mirrors (`internal/api/calculation.go:33-61`). A document the calculations change is saved and returned.
- `Assessment:` a quirk with a cost. The result agrees with the frontend, but every PATCH reads every calculated element
  of the task from Storage.

### C3. The v8-format check reads the first `calculations` property, and deserialization reads the last

- `.NET:` `Altinn.App.Core/Models/Calculation/CalculationConfig.cs:59-76` (`HasCalculationsObject`) stops at the first
  property whose name is `calculations` in any case. `JsonSerializer.Deserialize` (47) with
  `PropertyNameCaseInsensitive` (18-20) keeps the last one.
  - `{"calculations": {}, "Calculations": [...]}` is refused as v8, although the list would be used.
  - `{"calculations": [...], "Calculations": {}}` passes the check and then fails as "must be an array" or a
    deserialization error, not with the v8 message.
- `Shared test:` no shared test. The runners wrap the test's list as `{"calculations": ...}`, so a test cannot have
  two properties, and no test has a v8 object (searched `calculation/` for `"calculations": {` outside the per-data-type
  form and for `v8`).
- `Frontend:` `calculations.ts:23-29` reads `calculations` case-sensitively. An object gives no calculations at all,
  without a v8 message.
- `Go port:` mirrors (`internal/calculate/config.go:57-66`; `internal/calculate/calculate_test.go:87`).
- `Assessment:` a quirk. Only a hand-edited file with two spellings of the property hits it, and the file is refused
  at startup in both cases.

### C4. A row id in a result must be a hyphenated GUID, while a row id in the data is read in any GUID format

- `.NET:` `DataModelFieldCalculator.cs`:
  - `GetRowId` (392-397), for result rows, uses `Guid.TryParseExact(value, "D")`.
  - `GetCurrentRowId` (399-405), for rows in the data, takes a `Guid` from the model, or `Guid.TryParse` of a string,
    which also accepts braces, parentheses and 32 digits without hyphens.
  - So a result row that copies an id written `{...}` does not match the row it came from. It gets a warning and keeps
    the existing id (`MergeObject`, 215-219), or is merged by position. In practice the data holds `D` text, since .NET
    writes a `Guid` that way.
- `Shared test:` no shared test for the format difference. `lists/row-id-not-a-guid.json` pins the result side for
  text that is not a GUID, null, empty text, a number, the empty GUID and an upper-case `D` GUID (stored in lower
  case). No test has a brace or 32-digit id in the result or in the data.
- `Frontend:` strict on both sides. `asRowId` (`calculations.ts:289-299`) uses a hyphenated pattern for result rows
  (320) and for current rows (351).
- `Go port:` mirrors (`internal/calculate/run.go:427-441` `resultRowID`, `446-459` `parseGUID`).
- `Assessment:` a harmless quirk. It is worth making the two rules the same when the code is touched.

### C5. Elements that a processor or hook adds are never calculated

- `.NET:`
  - `GetFormDataElementsForTask` (`DataModelFieldCalculator.cs:77-110`) takes the elements on `Instance.Data`, and the
    `Created` entries of the changes it is given.
  - An element that an app's `IDataWriteProcessor` adds with `AddFormDataElement`
    (`InstanceDataUnitOfWork.cs:320-357`) is staged, not on `Instance.Data`. It is also not in the `changes` object
    passed to the calculator (`Altinn.App.Api/Helpers/Patch/InternalPatchService.cs:293-299`).
  - At task start,
    `Altinn.App.Core/Internal/WorkflowEngine/Commands/ProcessNext/TaskStart/CommonTaskInitialization.cs:54-86` passes
    only the auto-created elements (`created`). An element that `IInstantiationProcessor.DataCreation` (72) adds is
    not calculated.
  - So such an element is saved with its calculated fields not set. The frontend then calculates them when it loads.
- `Shared test:` no shared test. The runners place the data elements on the instance directly and have no processors
  (README: which data types are calculated stays in each side's tests).
- `Frontend:` - (it calculates the data models of its bootstrap, so it fills the fields at the next load).
- `Go port:` mirrors (`internal/api/calculation.go:18-19,33`, which goes over `in.Data` only).
- `Assessment:` likely a bug. It breaks the stated goal that "a new instance stores the same values the frontend
  calculates" (`DataModelFieldCalculator.cs:50-53`).

### C6. Whether calculations run after the app's own data write processors depends on registration order

- `.NET:`
  - The calculator is an ordinary `IDataWriteProcessor`, registered with `AddTransient` in
    `Altinn.App.Core/Extensions/ServiceCollectionExtensions.cs:198`.
  - `InternalPatchService.cs:293-299` runs every `IDataWriteProcessor` in the order of `GetServices`, which is the
    registration order (`Altinn.App.Core/AppImplementationFactory.cs:52-53`). The legacy `IDataProcessor`s always
    run before (264-291).
  - The template calls `RegisterCustomAppServices` before `AddAltinnAppServices` (from the repository root,
    `src/App/template/v9/src/App/Program.cs:31,34`), so the app's processors run first, and the calculations see what
    they wrote.
  - An app that registers a processor after `AddAltinnAppServices` gets it after the calculator. Its writes are then
    not calculated, and it can overwrite calculated fields.
- `Shared test:` n/a (no processors in the runners).
- `Frontend:` -
- `Go port:` differs. The calculations always run after the `DataWritten` hooks (`internal/api/data.go:528-531`).
- `Assessment:` a quirk that rests on a template convention. A fixed position would be safer.

### C7. Object keys in a result are joined into paths, so a key with `.` or `[` writes somewhere else

- `.NET:` `MergeObject` (`DataModelFieldCalculator.cs:209-223`) writes each property at `$"{path}.{property.Name}"`
  (221). That path is parsed again, so `["object", "a.b", 1]` into `object` writes `object.a.b`, and a key `x[0]`
  writes a list item.
- `Shared test:` no shared test. No `calculation/*.json` has a result key with `.` or `[` (searched the
  `["object", ...]` keys). `objects/unknown-key.json` covers only a key the model does not have.
- `Frontend:` the same. `mergeObject` (`calculations.ts:272-287`) writes `${target}.${key}` through `dot-object`.
- `Go port:` mirrors (`internal/calculate/run.go:163-165`).
- `Assessment:` a quirk that both sides share. Real model property names cannot have these characters, so it only
  matters for odd results.

### C8. A number written to a decimal field is rounded to 28 decimals

- `.NET:` `Altinn.App.Core/Internal/Expressions/ExpressionValue.cs:702-712` (`DoubleToDecimal`) parses the shortest
  text of the double as a `decimal`, used for a decimal field in `TryConvertNumber` (718-739).
  - `decimal` keeps at most 28 decimals, so `1e-30` is stored as `0.0000000000000000000000000000` (checked on .NET 10).
  - A value beyond ±79228162514264337593543950335 is refused with a warning.
- `Shared test:` no shared test. `scalars/decimal-precision.json` pins the shortest-text conversion (0.1 + 0.2 gives
  0.3) on both sides. No test has a number below 1e-28 or with more than 28 decimals (searched for exponent and long
  literals).
- `Frontend:` stores the JavaScript number as it is (`calculations.ts:140-151`), and takes the backend's value after
  the save.
- `Go port:` differs. It stores the exact shortest text (`internal/calculate/convert.go:104-110`,
  `formdata/number.go:181-187`). Both refuse the same range.
- `Assessment:` a quirk of the C# `decimal` type. It is rarely hit, but the frontend shows a different value until the
  save returns.

### C9. Null into a non-nullable value type writes the C# default, with a warning

- `.NET:` `DataModelFieldCalculator.cs:407-427` (`SetLeaf`). Setting null on a non-nullable `decimal`, `int` or `bool`
  gives it the value of a new object, such as 0, false or a property initializer. The calculator then warns "Could
  not calculate null into the non-nullable field ...". A required number or boolean in the schema is such a type.
- `Shared test:` enforced by shared test, as a recorded difference. `null/null-into-value-type.json` has `expects`
  (the frontend keeps 1, true and 7) and `expectsBackend` (0, false and 5, the initializer), with
  `expectsWarnings` for the three fields.
- `Frontend:` keeps the value and warns (`calculations.ts:235-238`). It gets the default when the save returns, so the
  two agree after one save.
- `Go port:` differs. The document follows the JSON Schema, does not read `required` and has no initializers, so it
  stores null and logs nothing. The test is skipped (`internal/sharedtests/calculation_test.go:35-42`).
- `Assessment:` a quirk of the typed C# model, documented and tested. A calculation that clears a required number
  sets it to 0 instead, which could pass validation that null would fail.

### C10. A malformed calculation field is found only when a write reaches it, and then fails the request

- `.NET:`
  - At load, `CalculationItem` checks only that `field` is a non-blank string
    (`Altinn.App.Core/Models/Calculation/CalculationItem.cs:34-37`).
  - On each write, `GetResolvedKeys` (`DataModelFieldCalculator.cs:123`) parses the field
    (`Altinn.App.Core/Helpers/DataModel/DataModelWrapper.cs:133-142,276-292`). An empty part (`a..b`) throws
    `DataModelException`, and a bad index (`a[x]`) throws from `int.Parse`.
  - This is outside the try of C1, so every write that reaches the field fails (500).
- `Shared test:` no shared test. All `field` values in `calculation/*.json` are well formed.
- `Frontend:` `resolveCalculationTargets` (`calculations.ts:56-59`) gives no targets for a part that does not match,
  so the calculation is silently skipped.
- `Go port:` differs. A malformed path is a startup error (`internal/calculate/config.go:116,144-146`).
- `Assessment:` a quirk with a cost, the same pattern as L2 and V4: a broken app starts and then fails on every write.

## API and other

### A1. `AuthorizeActions` on a PDP failure returns an empty map, and the caller then crashes

- `.NET:`
  - `Altinn.App.Core/Infrastructure/Clients/Authorization/AuthorizationClient.cs:184-190` returns
    `new Dictionary<string, bool>()`.
  - `Altinn.App.Core/Internal/Auth/AuthorizationService.cs:125` indexes it, `authDecisions[action.Value]`, which
    throws KeyNotFoundException. That is a 500 from the process state enricher.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. Every requested action is false, and `ErrPDPUnavailable` is returned
  (`internal/authorization/authorizer.go:69-85`).
- `Assessment:` a bug. The single-action call returns false for the same failure (`AuthorizationClient.cs:166`).

### A2. A `urn:altinn:resource` claim is put in the party id slot

- `.NET (Altinn.Common.PEP):` `Helpers/DecisionHelper.cs:287-295`. The `IsResourceClaim` branch assigns
  `partyIdAttribute = CreateXacmlJsonAttribute(AltinnXacmlUrns.ResourceId, ...)`.
  - A later party id claim overwrites it.
  - The resource id identity can never be sent on its own.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/authorization/subject.go:173-174`, "// .NET quirk").
- `Assessment:` a bug (wrong variable name). Narrow impact.

### A3. Multi-decision: echoed actions that were never requested become true

- `.NET:` `Altinn.App.Core/Helpers/MultiDecisionHelper.cs:69-71`, `actions[attribute.Value] = true;`, adds keys the
  request did not have.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/authorization/decision.go:160-175`).
- `Assessment:` a quirk. Callers read only requested keys.

### A4. An authentication level obligation that is not an integer throws

- `.NET (Altinn.Common.PEP):` `Helpers/DecisionHelper.cs:685` (also 693, 703, 719) use `Convert.ToInt32(...)`. A value
  like "abc" or "3.0" throws FormatException, which is a 500.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It denies and reports the raw value as the required level
  (`internal/authorization/decision.go:117-127`).
- `Assessment:` a robustness quirk. It fails closed, and only a broken policy triggers it.

### A5. A null PDP response is a 403 in the controllers and a 500 in the policy handler

- `.NET:` the controllers' `AuthorizeAction` goes through `AuthorizationClient.cs:160-166` and returns false, which is
  a 403.
  - `Altinn.Common.PEP` `Authorization/AppAccessHandler.cs:54-57` (and `ResourceAccessHandler.cs:56`) throw
    `InvalidOperationException("PDP returned null-response")`, which is a 500. These handlers serve the `Instance*`
    policies.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. There is one path: a denied `Decision` plus `ErrPDPUnavailable`, which handlers map to 403
  (`internal/authorization/authorizer.go:14-16`).
- `Assessment:` an inconsistency. Both fail closed.

### A6. `GET api/jsonschema/{unknown}` is a 500

- `.NET:` `Altinn.App.Core/Implementation/AppResourcesSI.cs:89-91` throw `FileNotFoundException`.
  `Altinn.App.Api/Controllers/ResourceController.cs:33` does not catch it.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It answers a 404 problem (`internal/api/resources.go:97-102`).
- `Assessment:` a bug (an unknown id is a client error).

### A7. JSON resources are returned as `Ok(string)`

- `.NET:` `Altinn.App.Api/Controllers/ResourceController.cs`:
  - jsonschema (34), layouts (67), layoutsettings (83), footer (121) and validationconfig (137) return the JSON as a
    string.
  - There is no `[Produces]`, so MVC negotiation picks `text/plain`, or a JSON-quoted string for
    `Accept: application/json`.
- `Shared test:` n/a.
- `Frontend:` reads the body as text and parses it, so it works.
- `Go port:` partly mirrors.
  - It returns the JSON unquoted as `text/plain` for jsonschema, layouts, layoutsettings and footer.
  - It returns `application/json` for validationconfig (`internal/api/resources.go:13-15,103-153`).
  - `docs/m0-runtime-notes.md` says `application/json` for all five. That note is out of date.
- `Assessment:` a quirk. A JSON client that sends `Accept: application/json` gets double-encoded JSON.

### A8. Option files are deserialized per request

- `.NET:`
  - JSON syntax is checked at load (`AppFilesLoader.cs:153-165`).
  - `Altinn.App.Core/Features/Options/AppOptionsFileHandler.cs:27-32` deserializes into `List<AppOption>` on every
    call.
  - A file with valid JSON but the wrong shape fails only at `GET api/options/{id}`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It parses at load (`internal/appfiles/files.go:155-158`, `documents.go:178-186`).
- `Assessment:` a quirk, the same pattern as L2 and V4.

### A9. Party lookup at instantiation: the 401 branch is dead, and every failure is a 404 that echoes the error

- `.NET:`
  - `Altinn.App.Api/Controllers/InstancesController.cs:434-444` returns 403 only for a `ServiceException` with 401.
  - `LookupParty` (1915-2018) wraps every failure in `ServiceException(BadRequest, ...)`, so the 401 branch cannot be
    reached.
  - The response is `NotFound($"Cannot lookup party: {message}")` with the inner exception text, including the
    Register body and the SSN or org number.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. A 401 gives 403 and other failures give 404 (`docs/review/c-verified.md:44-47`; not re-checked
  in code).
- `Assessment:` a bug (dead branch and information leak).

### A10. CSRF is checked only when the `AltinnStudioRuntime` cookie is present

- `.NET:` `Altinn.App.Api/Infrastructure/Filters/ValidateAntiforgeryTokenIfAuthCookieAuthorizationFilter.cs:77-79`
  validates only when that cookie exists.
  - A request authenticated by the `.ALTINNTOKEN` cookie is never CSRF-checked.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It checks for both cookies (`internal/api/csrf.go:92-99`).
- `Assessment:` a security gap if `.ALTINNTOKEN` is ever sent to the app. Exploitability is not shown
  (`docs/review/b-verified.md`, B1).

### A11. A binary data element without a file name is served inline with its stored content type

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:907`,
  `File(dataStream, dataElement.ContentType, dataElement.Filename)`. `Content-Disposition: attachment` is sent only
  when there is a file name, so a stored `text/html` without one renders in the app's origin.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/api/data.go:331-334`).
- `Assessment:` an unsafe pattern (stored XSS), limited by which content types Storage and the data type accept
  (`docs/review/b-verified.md`, B6).

### A12. `GET validate` passes Storage's raw response body to the client when reading data fails

- `.NET:` `Altinn.App.Api/Controllers/ValidateController.cs:106-113` (`ValidateInstance`). On a
  `PlatformHttpException` it answers with the Storage status and `detail: exception.Message`. That message is
  `PlatformHttpResponse.BuildMessage` (`Altinn.App.Core/Helpers/PlatformHttpResponse.cs:120-133`, used by
  `Altinn.App.Core/Helpers/PlatformHttpException.cs:104`): `"<status> - <reason> - <Storage response body>"`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It maps the Storage status as the other handlers do, without the body: 401, 403 and 409 keep
  their status, 404 is "Not Found", other client errors keep their status with a fixed detail, and the rest are 502
  (`internal/api/validation.go:291-298`, `internal/api/instances_common.go:34-51`).
- `Assessment:` an information leak of Storage's internal error text, the same pattern as A9
  (`docs/review/m2-validation-and-calculation.md`, V-5).

The items A13 to A34 and S8 come from the M4 attachments work package (A1 to A5, 2026-12-13,
`docs/m4-attachments-result.md`) and from the planning list in `design/m4.md`, part 3 and 5 (A13 to A26 were earmarked
there; the plan's A27 and A28 are M6 and M7 below). A35 to A38 come from the PDF and authorization preparation
(`docs/m4-pdf-authz-prep-result.md`); A39 to A42 from the run on the full localtest stack (`docs/m4-full-stack-result.md`), two of them about the platform and localtest rather than the app library. Where the Go port line says "mirrors", the Go code does what .NET
does on purpose. Storage paths use `ST/` for `src/platform/storage/src/Storage/`.

### A13. The file name of an upload is never percent-decoded, so the frontend's encoded name is stored

- `.NET:` the frontend sends `Content-Disposition: attachment; filename=<customEncodeURI(name)>`
  (`frontend/src/core/queries/queries.ts:69`).
  - `Altinn.App.Api/Helpers/RequestHandling/DataRestrictionValidation.cs:152-165` (`GetFileNameFromHeader`) and
    `184-190` (`TryGetFileNameFromHeader`) take `FileNameStar ?? FileName`, trim quotes and call `AsFileName(false)`.
    Nothing decodes.
  - The name goes into the mutation's `Filename` (`Altinn.App.Core/Internal/Data/InstanceDataUnitOfWork.cs:956`), so
    "Mitt vedlegg æ.pdf" is stored as `Mitt%20vedlegg%20%C3%A6.pdf`. From reading the code, not from a .NET run.
  - Storage's legacy routes decode instead (`ST/Helpers/DataElementHelper.cs:117`, `ST/Controllers/DataController.cs:780`),
    so the same header gives a different name by the route. See also P37 and A33.
- `Shared test:` n/a.
- `Frontend:` sends the encoded name (`customEncodeURI`) and shows the name the instance has.
- `Go port:` differs. It decodes (`filename*` before `filename`, quotes trimmed, `url.PathUnescape`, the raw value when
  it does not decode, then `/` and NUL replaced), so "Mitt vedlegg æ.pdf" is stored decoded (checked in Storage by
  `scripts/smoke-m4-attachments.sh`). No shared test.
- `Assessment:` probably a bug: a user sees `%20` in the file name. Not run against .NET.

### A14. `application/octet-stream` in `allowedContentTypes` lets any upload through, and the submit check then refuses it

- `.NET:` `Altinn.App.Api/Helpers/RequestHandling/DataRestrictionValidation.cs:128-131` accepts any content type when
  the list contains `application/octet-stream`.
  - `Altinn.App.Core/Features/Validation/Default/DefaultDataElementValidator.cs:36-57` compares the stored content type
    (parameters after `;` cut off) with the list entries, case-insensitively, and has no octet-stream rule. Such an
    element fails `ContentTypeNotAllowed` at submit.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors both (`internal/api/attachments.go`, `internal/validate/datacount.go`).
- `Assessment:` a bug: the two checks disagree about what the list means.

### A15. The built-in count, size, content type and scan checks run only for data types bound to the task

- `.NET:` `Altinn.App.Core/Features/Validation/Default/DefaultTaskValidator.cs:32` loops over
  `DataTypes.Where(et => et.IsBoundToTask(taskId))`, and `Altinn.App.Core/Features/IInstanceDataAccessor.cs:324-337`
  (`GetDataElementsForTask`) does the same for the element checks. An attachment type with no `taskIds` gets no
  `maxCount`, `minCount`, size or scan check from the backend.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/validate/datacount.go`; design question O11 at its default).
- `Assessment:` a quirk. The upload route itself still enforces `maxCount` at upload time (A16).

### A16. `maxCount` reached is a 409 problem, not an `uploadValidationIssues` 400

- `.NET:` `Altinn.App.Core/Internal/Data/DataElementAccessChecker.cs:181-190` returns a `ProblemDetails` "Max Count
  Exceeded" with status 409. The other upload refusals are a 400 with `uploadValidationIssues`.
- `Shared test:` n/a.
- `Frontend:` shows only its generic upload error for the 409.
- `Go port:` mirrors (`internal/api/attachments.go`; the 11th upload in the smoke script gives 409).
- `Assessment:` a quirk with a UX cost: the user is not told that the limit is reached.

### A17. The `maxSize` limit is `int` arithmetic and overflows from 2048 MB

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:323` and `1058` compute `dataType.MaxSize * 1024 * 1024` with
  `MaxSize` an `int?`, before the result is widened to `long`. From 2048 MB the product wraps (not run). The
  restriction check casts first (`Helpers/RequestHandling/DataRestrictionValidation.cs:43`,
  `(long?)dataType?.MaxSize * 1024 * 1024`), and `DefaultDataElementValidator.cs:63` too, so the three disagree.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. The product is `int64` (`internal/appfiles/model.go:72`).
- `Assessment:` a bug for a limit of 2 GB or more, which Storage probably refuses anyway.

### A18. An upload without `Content-Length` is a 500

- `.NET:` `Altinn.App.Core/Extensions/HttpContextExtensions.cs:48-49` throws
  `InvalidOperationException("Content-Length header is missing")` in `ReadBodyAsByteArray`, used by the upload at
  `DataController.cs:323` and the binary PUT at `1057`. A chunked body therefore gives 500.
- `Shared test:` n/a.
- `Frontend:` always sends a length.
- `Go port:` differs. It reads up to the limit and answers 413 above it
  (`scripts/smoke-m4-attachments.sh`, "chunked over the limit 413").
- `Assessment:` a bug (a client error answered as a server error).

### A19. Misleading codes in the upload restriction check

- `.NET:` `Altinn.App.Api/Helpers/RequestHandling/DataRestrictionValidation.cs`:
  - a missing `Content-Disposition` has code `ContentTypeNotAllowed` (34);
  - a missing `Content-Type` and a `Content-Type` that does not match the extension's MIME type have code
    `InvalidFileNameFormat` (102, 117; the comparison is at 112);
  - a `Content-Type` with parameters (`application/pdf; x=y`) never matches the MIME map.
- `Shared test:` n/a.
- `Frontend:` shows the description text, which is right.
- `Go port:` mirrors (`TestUploadRefusals`).
- `Assessment:` a quirk. A client that switches on `code` is misled.

### A20. A binary `PUT` skips most of what a `POST` does and answers 201

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:1021-1097` (`PutBinaryData`) has no `filename*`
  handling and no `AsFileName` sanitizing (`1087` uses `contentDispositionHeader.FileName`), and, from the planning
  list and not re-checked, no 0-byte check, does not use the unit of
  work or the data processors, and returns `Created` (1096) for a replace.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not built. There is no binary `PUT data/{id}` route; only `PUT data/{id}/tags` exists
  (`internal/api/attachments.go:33`).
- `Assessment:` a quirk, probably a bug (201 for an update; no sanitizing).

### A21. The `dataType` check of `DELETE data/{dataGuid}` is dead

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:750` has the route `{dataGuid:guid}` only, and `765` takes
  `[FromRoute] string? dataType = null`, which no route segment fills. The mismatch check at `779` never fires.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. The route has only `dataGuid` and there is no check.
- `Assessment:` dead code.

### A22. Neither delete nor tags checks `locked`

- `.NET:` `Altinn.App.Core/Internal/Data/DataElementAccessChecker.cs:236-271` (`GetDeleteProblem`) never reads
  `Locked`. Storage ignores the lock for both: `ST/Controllers/DataController.cs:239` (delete,
  `IgnoreLock: true`) and `1320` (`Update`, which the tags use, `IgnoreLock = true`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a bug if `locked` is meant to protect an element from users. Whether it is meant to is the question
  (to-discuss, M4 attachments).

### A23. Unknown ids in `enabledFileAnalysers` and `enabledFileValidators` are skipped silently

- `.NET:` `Altinn.App.Core/Features/FileAnalysis/FileAnalyzerFactory.cs:27` and
  `Altinn.App.Core/Internal/Validation/FileValidatorFactory.cs:29` filter the registered implementations by the listed
  ids, so a misspelt id is no check at all. `Altinn.App.Core/Internal/Files/FileService.cs:25-41` runs the validators
  with an empty analysis list when the data type enables validators but no analysers.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. An id a data type lists that nobody registered stops the start.
- `Assessment:` a quirk: a security check can be silently off.

### A24. An `allowedContributors` entry without `:` throws

- `.NET:` `Altinn.App.Core/Helpers/AllowedContributorsHelper.cs:36-37`: `item.IndexOf(':')` gives -1 and
  `item.AsSpan(0, -1)` throws `ArgumentOutOfRangeException`, which is a 500 on every request that reaches the check.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. The start is refused for an entry without `kind:`.
- `Assessment:` a quirk of the same pattern as L2 and V4.

### A25. `AuthorizeAction` runs the app's `IUserActionAuthorizerProvider`s, `AuthorizeActions` does not

- `.NET:` `Altinn.App.Core/Internal/Auth/AuthorizationService.cs:84-98` (`AuthorizeAction`) runs the registered user
  action authorizers after the PDP. `104-132` (`AuthorizeActions`, used for the `enriched` state) does not. `enriched`
  can therefore say `authorized: true` for an action `process/next` then refuses.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not checked in the M4 notes (the planning list only).
- `Assessment:` an inconsistency, probably a bug.

### A26. `process/next`'s 403 has no `RequiredAuthenticationLevel`, instantiate's has

- `.NET:` `Altinn.App.Api/Controllers/ProcessController.cs:443-452` builds a `ProblemDetails` from the error message.
  `Altinn.App.Api/Controllers/InstancesController.cs:2207-2214` (`Forbidden`) returns the failed obligations, where the
  required level is. Step-up authentication therefore works at instantiation only.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not checked in the M4 notes (the planning list only).
- `Assessment:` an inconsistency.

### A27. Upload and delete validate only when `ignoredValidators` is given, and the frontend never gives it

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:379` (upload) and `818` (delete) run an incremental validation
  only `if (ignoredValidators is not null)`. The frontend sends the parameter for tags but not for an upload or a
  delete, so `validationIssues` is always `[]` there. A validator that depends on attachments refreshes only through the
  frontend's follow-up PATCH, and not at all when the component has no data model binding.
- `Shared test:` n/a.
- `Frontend:` see above.
- `Go port:` mirrors (`internal/api/attachments.go:430`).
- `Assessment:` a quirk, probably unintended: the response field exists and is always empty.

### A28. A `maxSize` of 0 blocks every upload in one check and means "no limit" in another

- `.NET:` `Altinn.App.Api/Helpers/RequestHandling/DataRestrictionValidation.cs:43-44` gives `maxSize = 0` and refuses
  any request with `ContentLength > 0`, and `Altinn.App.Api/Controllers/DataController.cs:323` reads at most 0 bytes.
  `Altinn.App.Core/Features/Validation/Default/DefaultDataElementValidator.cs:61-63` treats 0 as no limit.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors both.
- `Assessment:` a quirk.

### A29. A pending file scan with `validationErrorOnPendingFileScan: false` gives no issue at all

- `.NET:` `Altinn.App.Core/Features/Validation/Default/DefaultDataElementValidator.cs:87-97` adds `FileScanPending` only
  when the flag is true; with false the element passes, not even as a warning.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (unit tested only; no file scan on localtest).
- `Assessment:` a quirk. The name of the flag suggests an error versus a warning.

### A30. The obsolete `allowedContributers` wins over `allowedContributors` when both are set

- `.NET:` `Altinn.App.Core/Helpers/AllowedContributorsHelper.cs:12-19` reads the misspelt list first and the correct
  one only when it is empty.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/appfiles/model.go:75`).
- `Assessment:` a quirk. Someone who adds the correct list and leaves the old one keeps the old behaviour.

### A31. `SetTags` validates the tag names before it reads the instance

- `.NET:` `Altinn.App.Api/Controllers/DataTagsController.cs:267` checks the names and `276` then checks access. A
  caller without access to the instance learns whether a tag name is valid (400 versus 403 or 404).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It reads the instance first (design/authorization.md).
- `Assessment:` a small information leak, no practical weight.

### A32. `DELETE data/{id}` with no current task is a 500

- `.NET:` `Altinn.App.Api/Controllers/DataController.cs:797-799` throws `InvalidOperationException("Instance have no
  process")`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It answers 409 "No current task".
- `Assessment:` a bug (a state error answered as a server error).

### A33. Storage's `PUT data/{id}` writes `/filename` from the header, and URL-decodes every upload's file name

- `.NET (Storage):` `ST/Controllers/DataController.cs:1061` writes `/filename` as
  `HttpUtility.UrlDecode(contentFileName)` on every replace, so a replace without a `Content-Disposition` clears the
  file name. `ST/Helpers/DataElementHelper.cs:117` and `ST/Controllers/DataController.cs:780` decode the name of every
  upload, so a client that sends a raw `a+b.pdf` gets `a b.pdf`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` the Go client sends the name percent-encoded (`storage.ContentDisposition`), checked against the localtest
  Storage: `my file+æ.pdf` round-trips. The Go runtime has no binary replace.
- `Assessment:` a quirk of the same kind as P37.

### A34. The `ContentTypeNotAllowed` issue can come twice

- `.NET:` `Altinn.App.Core/Features/Validation/Default/BuiltInValidationIssues.cs:46-51` documents that
  `MimeTypeValidator` in `Altinn.FileAnalyzers` raises the same code and text key, for the content type it detects in
  the file. An element can therefore get two issues with one code and key.
- `Shared test:` n/a.
- `Frontend:` shows both messages.
- `Go port:` mirrors; the Go runtime has no `MimeTypeValidator`.
- `Assessment:` a quirk.

### A35. Instantiate's PDP check: 403 whether the PDP denies or is down

- `.NET:` `Altinn.App.Api/Controllers/InstancesController.cs:447-458` (`Post`) asks the PDP itself
  (`AuthorizeAction(..., "instantiate", ...)`, local method at `:1875`) and answers `Forbidden(enforcementResult)`.
  - `Forbidden` (`:2207-2214`) gives 403 with the failed obligations as body when there are any
    (`{"RequiredAuthenticationLevel":"3"}`), otherwise an empty 403.
  - A PDP failure becomes a deny in two steps. `PDPAppSI.GetDecisionForRequest` (`Altinn.Common.PEP` NuGet, read in the
    vendored `Altinn.Authorization.PEP`: `Implementation/PDPAppSI.cs`, exact version not known) catches every
    exception except cancellation, logs it and returns null. Then `InstancesController.cs:1897-1905` returns an empty
    `EnforcementResult` for a null response, which is not authorized, so the result is the plain empty 403 (same
    mechanism as A5).
  - The caller therefore cannot tell a deny from an outage.
- `Shared test:` n/a.
- `Frontend:` the empty 403 is not a step-up; only the body with `RequiredAuthenticationLevel` starts a login
  (`utils/maybeAuthenticationRedirect.ts:7,17`).
- `Go port:` differs, on purpose (design/m4.md O13). `internal/api/instances_stepup.go:19-40`
  (`instantiateStepUp`, called at `internal/api/instances.go:118`) asks the PDP only to learn a level shortfall and
  answers `{"RequiredAuthenticationLevel":"3"}` as .NET. A plain deny and a PDP error (logged) both go on to Storage,
  whose answer decides; Storage's 403 is `instance_forbidden` with no level
  (`src/platform/storage/src/Storage/Authorization/AuthorizationProblems.cs:35-41`). The client sees a 403 either way.
- `Assessment:` a quirk that fails closed. A plain deny with no body and an outage with no body are different
  conditions that cannot be told apart.

### A36. `ValidateInstantiation` checks nothing for a service owner

- `.NET:` `Altinn.App.Api/Controllers/PartiesController.cs:150-153` answers `Valid = true` for any `partyId` without
  looking up the party. An organisation is checked against its own party and `partyTypesAllowed` (`:122-149`). The
  endpoint is obsolete.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/api/parties.go:162-176`, the service owner and organisation branches).
- `Assessment:` a quirk. The party is checked at the real `POST instances`.

### A37. `GET parties` ignores `allowedToInstantiateFilter` for an organisation or a service owner

- `.NET:` `Altinn.App.Api/Controllers/PartiesController.cs:55-64` answers the caller's own party, whatever the filter,
  also when `partyTypesAllowed` excludes organisations. Only a user's list (`:52`) honours the filter.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/api/parties.go:82-88`, `handleParties`).
- `Assessment:` a quirk. The list says "allowed to instantiate" for a party the instantiate check refuses
  (`InstantiationHelper.IsPartyAllowedToInstantiate`, `InstancesController.cs:454`).

### A38. `bootstrap-form` with two data elements of one referenced data type answers 500, not 400

- `.NET:` `Altinn.App.Core/Features/Bootstrap/FormBootstrapService.cs:249-257` takes the elements of a data type
  referenced by the layouts and throws `InvalidOperationException("Multiple data elements found for data type '...'")`
  (`:256`) when there are two or more. `Altinn.App.Api/Controllers/FormBootstrapController.cs:130-146` turns only a
  `ServiceException` into a problem response with the title "Failed to load form data"; the general catch (`:147-155`)
  logs and rethrows, so this exception is a 500. Not specific to PDF mode.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. `internal/api/bootstrap.go:105-108` answers 400 with the title "Failed to load form data" and the
  detail "Multiple data elements found for data type '...'".
- `Assessment:` a bug (a state of the instance answered as a server error), the same pattern as A32.

### A39. Altinn Authentication's JWKS encodes `n` and `e` in standard base64 with padding, not base64url

Found on the full localtest stack (2026-12-13, `docs/m4-full-stack-result.md`). Not the app library: the platform's
Authentication component, read in the copy that localtest-research vendors (`localtest/components/authentication/
vendor/src/apps/Altinn.Authentication/src/Altinn.Platform.Authentication/`, vendored at `26d3b7e1` of that repository).

- `.NET:` `Controllers/OpenIdController.cs:105-106` (`GetJsonWebKeySetAsync`) writes `exponent` and `modulus` with
  `Convert.ToBase64String`, so `n` contains `+`, `/` and `==`. RFC 7518 6.3.1 requires base64url without padding. The
  app library validates tokens through IdentityModel, which evidently accepts it (whether through a lenient decoder
  or through `x5c`, which the same document carries, was not checked).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs since the full-stack run. go-jose refuses the key set ("illegal base64 data at input byte 25"), so
  before the fix every token was rejected and every user was anonymous on the full stack (index 302 to the login,
  API 401), with only a debug line in the log. `internal/auth/validator.go` (`parseKeySet`) now rewrites `n`, `e`,
  `x` and `y` to base64url before parsing, skips a single key that still does not parse, and
  `internal/auth/middleware.go` logs a key set that cannot be used at warn level
  (`TestValidateAcceptsStandardBase64KeySet`, `TestUnusableKeySetIsLoggedAsWarning`). The minimal stack's emulator
  serves base64url, which is why M0 to M3 never saw it.
- `Assessment:` a bug in Authentication against the RFC; any strict JOSE library (Go, many others) fails on it.

### A40. The unchecked party lookup turns every Register failure except 404 into "Unauthorized for party"

- `.NET:` `Altinn.App.Core/Internal/Registers/RegisterClient.cs:98-142` (`GetPartyListUnchecked`, used by
  `GetPartyUnchecked` `:87-96`) posts `parties/partylist?fetchSubUnits=true` (`:106`); 200 is the list, 404 an empty
  list (`:129-132`), and anything else (a 500, a 503, a 401) is logged with the body and thrown as
  `ServiceException(HttpStatusCode.Unauthorized, "Unauthorized for party")` (`:134-141`). At instantiation
  `InstancesController.cs:434-441` turns that into an empty 403. `LookupParty` (`:1915-1933`) reads a party id only
  this way, so whether the caller may act for the party is left to the PDP and Storage.
- `Shared test:` n/a.
- `Frontend:` an empty 403 at instantiation shows "no access", not an error.
- `Go port:` reads the party unchecked as .NET since the full-stack run (`register.Client.GetPartyUnchecked`, used by
  instantiate, `enriched` and the `process/next` answer; before, Go used the checked `GET parties/{id}`, see A42).
  Failures differ: 401 is 403, other 4xx 404 "Cannot lookup party.", 5xx and transport errors 502
  (`internal/api/instances.go` `partyLookupFailed`).
- `Assessment:` a quirk: a Register outage looks like a missing right.

### A41. Access Management gives every person `privatperson` (legacy `priv`) on their own party

Localtest and Access Management, not the app library.

- `.NET:` the real Access Management stores a `privatperson` assignment from each person to itself, imported from the
  Register (seen in `authorizationdb`, `dbo.assignment`, for all three test users of go-form-app), and the PDP sees it
  as the role code `priv`. The localtest refresh treats `privatperson`, `selvregistrert`, `hovedenhet` and
  `rettighetshaver` as structural and never prunes them
  (`localtest-research` `localtest/components/access-management/fakes/Sync/LocaltestRefreshService.cs:50,175-183`).
  Consequences seen: user 30003, given only `seln` on its own party in `testData.json`, was permitted by rule 1
  (`priv`) of the example policy and could instantiate, read and delete on its own party; and `seln` became
  `selvregistrert`, which stayed after `seln` was removed from the file and the app re-registered.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a. The example's test data now gives 30003 `regna` on 530001 only (a role the policy does not grant),
  and `smoke-m4-authz.sh` row 6 asks there.
- `Assessment:` production behaviour (every person may act for themselves); the stale structural role is a localtest
  quirk. A test user "without a role on their own party" cannot exist.

### A42. Real Register's `GET parties/{id}` refuses a party the caller cannot represent; the emulator serves it

- `.NET:` the full stack's Register answered, with user 30001's token and the app's platform access token: `GET
  parties/530001` 200, `GET parties/530002` 401, `GET parties/599999` (unknown) 401, `POST
  parties/partylist?fetchSubUnits=true` with `[530002]` 200 and the party, with `[599999]` 404 (probed
  2026-12-13). The minimal stack's emulator serves any party on both routes
  (`localtest-research` `localtest/localtest/Emulation/Register/RegisterEmulation.cs:53-60`, and the GET route next to it).
  The app library never uses the checked route for the instance owner (A40).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` used `GET parties/{id}`, so on the full stack instantiating for someone else's party was 404 "Cannot lookup
  party." instead of the PDP's/Storage's 403 (`smoke-m4-authz.sh` row 5 failed). Fixed: unchecked as .NET
  (`TestDenyMatrixInstantiateOtherParty`, `TestGetPartyUnchecked`).
- `Assessment:` not a .NET bug; an emulator difference that hid a Go divergence until the full stack ran.

The items A43 to A51 come from the subforms design (`design/subforms.md`, 2026-12-26, from reading source only), A52 to
A64 from the SSB code lists (`docs/m5-ssb-codelists-result.md`, 2026-12-26). Their .NET references were checked against
`origin/main` at `c4e645bea2`, not `c2519eb667`, and were not read again for this list. The SSB items are in
`Altinn.Codelists`, a library of its own.

### A43. A subform data type without `taskIds` can be created and edited in any task, but is only half validated and calculated

- `.NET:`
  - A data type without `taskIds` passes the task check of create and edit in any task
    (`Altinn.App.Core/Extensions/DataTypeExtensions.cs:22-23`).
  - Calculations skip it (`Altinn.App.Core/Features/DataProcessing/DataModelFieldCalculator.cs:99-106`), while the
    bootstrap still sends its `calculationConfig` (`FormBootstrapService.cs:283`).
  - Expression validation skips it (`ExpressionValidator.cs:89`).
  - DataAnnotations (`FormDataValidatorWrapper.cs:52`), Required and hidden-data removal (`SubFormComponent.cs:66-79`,
    `TaskFormDataCleaner.cs:79-85`) reach it.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` proposed to differ: a startup error when a Subform's data type is not bound to the task of its folder
  (`design/subforms.md` 4.4, O2), so all validation, calculation and cleanup apply to every entry. Not built.
- `Assessment:` a bug or a configuration trap: the same entry is validated by some checks and not by others.

### A44. POST and DELETE of data answer with the whole instance, PATCH with only the elements the caller may read

- `.NET:` `DataController.cs:398-404,829-835` put the whole instance in the answer of
  POST and DELETE; PATCH filters it to the elements the caller may read (`:719`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors, without a filter (`design/subforms.md` O6; Go has no `actionRequiredToRead` filter anywhere yet).
- `Assessment:` a quirk, an inconsistency between the three answers.

### A45. `bootstrap-form/{uiFolder}` checks neither `actionRequiredToRead` nor that the folder belongs to the current task

- `.NET:` `DataController.cs:473` (GET data checks `actionRequiredToRead`) against
  `FormBootstrapController.cs:81-108` (the bootstrap does not, and does not check the folder against the task).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors; Storage decides reads.
- `Assessment:` a quirk. Storage's own read check is the protection.

### A46. The bootstrap validates the whole task but attaches only the issues of the elements it loaded

- `.NET:` `FormBootstrapService.cs:471-538` runs the validation of the task and keeps the issues of the loaded data
  elements, so issues of other subform entries are dropped.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a quirk. The other entries' issues appear when their own bootstrap runs.

### A47. Prefill and `DataCreation` run over a body the client sent; with `allowOverwrite` the prefill replaces what the client posted

- `.NET:` `DataController.cs:289-296`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` proposed to mirror (`design/subforms.md` 4.1 and 4.3). Not built.
- `Assessment:` a quirk; the setting does what its name says, but it can surprise a client that posted values.

### A48. `PrefillSI` keeps `allowOverwrite` in an instance field, so a reused service can carry it from one data type's file to another's

- `.NET:` `PrefillSI.cs:28,86-90`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the setting is per prefill file (`design/subforms.md` 4.3). Not built.
- `Assessment:` a bug if the service is registered as a singleton or reused across data types; the lifetime was not
  checked.

### A49. DELETE refuses a `classRef` type with `maxCount 1` and `minCount 1`, but `minCount` is checked nowhere else on create or delete

- `.NET:` `DataElementAccessChecker.cs:251-261` ("Not sure why this restriction is required"); DELETE does not check
  `minCount` otherwise, and create checks `maxCount` but not `minCount`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` proposed to mirror, with no `minCount` check on DELETE. Not built.
- `Assessment:` a quirk. `DefaultTaskValidator` checks `minCount` at `process/next`.

### A50. DELETE declares `DataPostResponse` and returns `DataDeleteResponse`

- `.NET:` `DataController.cs:751,759` (declared) and `:830` (returned).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a (OpenAPI only).
- `Assessment:` a bug in the generated OpenAPI document only.

### A51. Test apps set `allowUserCreate`, `allowUserDelete` and `allowInSubform`, which nothing reads

- `.NET:` `src/test/apps/navigation-test-subform/App/config/applicationmetadata.json` and `src/test/apps/subform-test/...`
  set them under `appLogic`. A `git grep` over the backend, the Storage interface and the frontend found them only in
  test data and test names. The real switches are `disallowUserCreate` and `disallowUserDelete`.
- `Shared test:` n/a.
- `Frontend:` not read.
- `Go port:` mirrors: ignored.
- `Assessment:` a quirk of the test apps, with a risk: an app author who copies them believes that creation is
  restricted.

### A52. An SSB outage empties a code list until midnight

Paths of A52 to A64 are relative to `src/App/` (`codelists/src/Altinn.Codelists/...` and `backend/src/...`); a bare
file name is in the same directory as the last full path.

- `.NET:` `ClassificationsHttpClient.GetClassificationCodes` returns an empty `ClassificationCodes` for every
  non-success answer other than a 404 it can fall back from
  (`codelists/src/Altinn.Codelists/SSB/Clients/ClassificationsHttpClient.cs:71-90`), and
  `ClassificationsHttpClientCached` caches whatever is not null, so a 5xx of a few seconds gives an empty dropdown until
  midnight (`ClassificationsHttpClientCached.cs:53-75`; the `data is null` branch never runs).
- `Shared test:` n/a (not an expression).
- `Frontend:` -
- `Go port:` differs. It returns an error, caches nothing, and serves the last good list when it has one
  (`docs/m5-ssb-codelists-result.md`).
- `Assessment:` a bug.

### A53. The language fallback to `nb` never fires for KLASS's real answers

- `.NET:` the fallback is only on 404 (`ClassificationsHttpClient.cs:78`), but KLASS answers 200 for `nn` and `en`
  (falling back itself) and 400 for a language it does not know (`se`: "No enum constant ... Language.SE"), so an app
  with a fourth language gets empty SSB lists.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It falls back on 404 and 400.
- `Assessment:` a bug.

### A54. KLASS query values are not URL-escaped

- `.NET:` `ClassificationsHttpClient.cs:46-59`: a `variant` or `selectCodes` with `&`, `#` or `+` changes the request.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It escapes them (`url.Values`).
- `Assessment:` a bug.

### A55. The `date` downstream parameter is in US format

- `.NET:` the provider echoes the date with `dateOnly.ToString(CultureInfo.InvariantCulture)`, which is `MM/dd/yyyy`
  (`ClassificationCodelistProvider.cs:112`), while it sends `yyyy-MM-dd` to KLASS (`ClassificationsHttpClient.cs:50`)
  and parses the query parameter leniently with `DateOnly.Parse` (`ClassificationCodelistProvider.cs:83`). A component
  that stores the downstream parameters stores `date=12%2F26%2F2026`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors the format, for compatibility of stored data.
- `Assessment:` a quirk.

### A56. A bad `date` query parameter of an SSB list is a 500

- `.NET:` `DateOnly.Parse` throws `FormatException` (`ClassificationCodelistProvider.cs:83`), which `OptionsController`
  does not catch (it catches only `HttpRequestException`, `OptionsController.cs:76`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors: 500, since a provider has no way to say 400.
- `Assessment:` a bug; it should be a 400.

### A57. `orderBy=selectCodes` sorts by substring position

- `.NET:` `ClassificationCodelistProvider.cs:207-213`: `selectCodes.IndexOf(value)`. Codes not literally in the text
  (from a wildcard `03*` or a range `03-05`) get -1 and come first, and a short code can match inside a longer one.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a bug for wildcards and ranges.

### A58. SSB code lists sort with the server's culture

- `.NET:` `orderBy` and `orderByDesc` sort strings through `Comparer<object>.Default`
  (`ClassificationCodelistProvider.cs:199-230`), culture-sensitive with the process's current culture, so Æ, Ø and Å
  sort differently under invariant, nb-NO or ICU-less globalization.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It sorts by bytes (ordinal). Which order .NET gives in practice was not checked.
- `Assessment:` a quirk.

### A59. The SSB cache is unbounded and its keys come from the query

- `.NET:` the cache key contains `language`, `date`, `level`, `variant` and `selectCodes` from the query
  (`ClassificationsHttpClientCached.cs:51,81-91`) in an `IMemoryCache` without a size limit, so a client can grow it at
  will (each new key also costs an SSB call).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It bounds the cache at 1000 entries.
- `Assessment:` a bug (memory, and load on SSB).

### A60. Every query parameter is echoed into the downstream parameters

- `.NET:` `Parameters` start as a copy of all query parameters (`ClassificationCodelistProvider.cs:105`); the loop that
  adds "any other parameters" afterwards (`:117-125`) therefore never adds anything.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` same result; it copies once.
- `Assessment:` a quirk, harmless.

### A61. The options endpoint prefers a registered provider over a file, the form bootstrap prefers the file

- `.NET:` `AppOptionsFactory.cs:28-42` (endpoint) against `FormBootstrapService.cs:404-420` (bootstrap). An app with
  both for one id shows the file's list on load and the provider's after any refetch.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors both.
- `Assessment:` a bug.

### A62. `kommuner` options carry the long historical notes as help text

- `.NET:` `MapNotesToHelpText` defaults to true (`ClassificationOptions.cs:45`), so the options carry notes such as "I
  1980 ble del av 0231 Skedsmo overført til 0301 Oslo ..." as help text.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a quirk; a surprising default.

### A63. The doc comment of `AddSSBClassificationCodelistProvider` names an enum value that does not exist

- `.NET:` the comment says "otherwise Custom will be used as enum value"
  (`codelists/src/Altinn.Codelists/SSB/Extensions/ServiceCollectionExtensions.cs:82,111,137`), but `Classification` has
  no `Custom`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a.
- `Assessment:` a wrong comment only.

### A64. A duplicate options provider id is silently ignored

- `.NET:` `AppOptionsFactory` returns the first provider whose id matches, ignoring case (`AppOptionsFactory.cs:31-38`);
  calling `AddAltinnCodelists()` and registering an own `kommuner` provider after it silently keeps SSB's.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It refuses a duplicate at startup.
- `Assessment:` a quirk that hides a mistake.

## Maskinporten and service owner token

Found while porting the Maskinporten client (M4 token work package, 2026-12-13, `docs/m4-token-result.md`). Paths are
relative to `src/App/backend/src/Altinn.App.Core/` unless they start with `src/`. The Go code is in
`internal/platform/maskinporten/`. None of this was run against a real Maskinporten. The plan's items A27 and A28
(`design/m4.md`) are M6 and M7 here.

### M1. SECURITY: the error and parse paths of the grant put the whole response body in the exception message

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:446-448` (a non-2xx answer) builds
  `Maskinporten authentication failed with status code ...: {content}`, and `456-459` (a body that does not
  deserialize) builds `Maskinporten replied with invalid JSON formatting: {content}`, where `content` is the whole
  response body read at `440`.
  - `MaskinportenTokenResponse` (`Features/Maskinporten/Models/MaskinportenTokenResponse.cs:14-35`) has `required`
    `access_token`, `token_type`, `expires_in` and `scope`. A 2xx answer with a valid token and, for example, no
    `scope` fails the deserialization with a `JsonException`, and the catch at `454` puts the body, including the
    access token in clear, in the exception message. The message ends up in whatever logs the exception.
  - The only mask is `JwtToken.ToString` (`Models/JwtToken.cs:103`), which is not used on a raw string.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It keeps the status, the OAuth `error` and a clipped `error_description`, never the body
  (`TestBadResponsesDoNotLeak`).
- `Assessment:` looks like a real security bug: a credential in the logs (compare the information leaks A9 and A12). It needs a malformed answer from Maskinporten, so the
  likelihood is low and the impact is a valid token (short lived, typically 120 s) in a log.

### M2. The JWK's `alg` and `use` are required, and then `alg` is ignored

- `.NET:` `Features/Maskinporten/Models/MaskinportenSettings.cs:172-194` (`Validate`) refuses a JWK with an empty
  `use` or `alg` (all twelve members are required), but `Features/Maskinporten/MaskinportenClient.cs:403` always signs
  with `SecurityAlgorithms.RsaSha256`. Captured: a JWK with `"alg":"RS512"` gives a header with `RS256`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors both (`internal/platform/maskinporten/settings.go:52`, RS256 always, `client.go:209`).
- `Assessment:` a quirk. The required `alg` suggests a choice that does not exist.

### M3. An authority without a trailing slash loses its last path segment in the well-known lookup

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:635`:
  `new Uri(new Uri(authority), ".well-known/oauth-authorization-server")`. `https://host/maskinporten` resolves to
  `https://host/.well-known/...`, the fetch fails, and the fallback (`GetAuthorityFallback`, `621-625`) adds the
  slash. The token URL uses `Settings.Authority.Trim('/') + "/token"` (`247`), so the two disagree about what the
  authority is. The token notes cite `LT/CONVENTIONS.md:444` (localtest) for a warning that "the trailing slash
  matters"; that file was not opened (line not verified).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`TestAuthorityWithoutTrailingSlash`).
- `Assessment:` a quirk that gives a wrong `aud` whenever the issuer is not the authority.

### M4. The token endpoint is built from the authority, not taken from the well-known document

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:247` builds `{authority}/token`, although the document it
  fetches for `aud` carries `token_endpoint`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`internal/platform/maskinporten/client.go:179`).
- `Assessment:` a quirk. It works for Maskinporten's own layout and for localtest's fake.

### M5. `Ocp-Apim-Subscription-Key` is added to the exchange even when no key is configured

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:302-305` calls `TryAddWithoutValidation` with
  `_platformSettings.SubscriptionKey` unconditionally. Whether a null or empty value sends an empty header was not
  verified at runtime.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. The header is sent only when set, as by the other Go platform clients.
- `Assessment:` probably harmless; inconsistent with the other clients.

### M6. The debug lines log the cached token and the bearer of the exchange (masked)

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:216` logs the cached token, `245` the grant assertion
  (`Mask(jwtGrant)`), and `288-291` the Maskinporten bearer. All are `JwtToken` values, whose `ToString`
  (`Models/JwtToken.cs:103`) prints header and payload and `<masked>` for the signature; `MaskinportenTokenResponse.ToString`
  (`Models/MaskinportenTokenResponse.cs:39-42`) goes through the same masking. The token cannot be used from the log,
  but its claims are readable. M1 is the real leak. (The plan's A27.)
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not checked for logging.
- `Assessment:` a quirk; settled as far as the source shows.

### M7. `?test=true` on the exchange for the org `ttd` only, hard-coded

- `.NET:` `Features/Maskinporten/MaskinportenClient.cs:294-297` adds `?test=true` when `IsTestOrg` (`379`), which is
  `string.Equals(org, "ttd", OrdinalIgnoreCase)`. (The plan's A28.)
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not checked in the result notes (the planning list only).
- `Assessment:` a quirk. Another test org gets production exchange.

## Frontend

### F1. An empty integer field shows a minimum error when the form opens

- `.NET:` n/a. The data from the backend has `"alder": null`, in both runtimes. The frontend's schema validation runs
  Ajv with `coerceTypes: true` (`frontend/src/features/validation/schemaValidation/schemaValidationUtils.ts:17`),
  which turns `null` into `0` for `type: integer`.
- `Shared test:` n/a (outside expressions); the Cypress tests only look at the field after typing, so they pass.
- `Frontend:` the untouched "Alder" field is marked invalid with "Minste gyldig tall er 15" as soon as the form opens.
- `Go port:` the same as .NET: it sends `null` (`docs/m4-cypress-app-result.md`).
- `Assessment:` a frontend bug or quirk with a user-visible effect. It does not depend on the backend.

## Process and workflow engine

Found while writing [`design/process.md`](../design/process.md) (2026-12-12), before any Go process code existed. The
`Go port:` line therefore says what the design tells the implementers to do. Items about the workflow engine and
Storage give repository-relative paths (`src/Runtime/...`, `src/platform/storage/...`); they are not app library code
but are part of the same contract.

### P1. A `reject` that the BPMN does not list still abandons the task

- `.NET:` `Altinn.App.Core/Internal/Process/ProcessEngineAuthorizer.cs:84-110`: an action that is neither in the task
  type's allowed set nor a BPMN-listed `reject` falls through to "is any allowed action permitted". With `write`
  permitted, an unlisted `reject` is allowed. `ProcessEngine.cs:497` then validates (only a listed reject skips it),
  and `ProcessEngine.cs:899-901,918-921` make it an abandon: `AbandonCurrentMoveToNext`, `process_AbandonTask`, the
  abandon steps, no `CommonTaskFinalization`.
- `Shared test:` n/a.
- `Frontend:` sends `reject` only from `SigningActions` and an `ActionButton` configured with it.
- `Go port:` differs by design (Q3): an unlisted `reject` is an ordinary action; the task is completed, not abandoned.
- `Assessment:` looks like a bug: "reject only if the BPMN lists it" holds for the authorization shortcut but not for
  the transition.

### P2. A custom process action needs its own grant and a grant for a task type action

- `.NET:` `ProcessEngineAuthorizer.cs:84-110`: the action is checked first; if it is not in the allowed set, the loop
  also needs one of the task type's actions (`write` for a data task).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (there are no custom actions in M3).
- `Assessment:` a quirk; a policy granting only the custom action is not enough, and nothing says so.

### P3. A user action's data is saved before validation, and stays when validation then fails

- `.NET:` `ProcessEngine.cs:739-799` saves the `IUserAction`'s changes as the user (`:791`); validation runs
  afterwards (`:485-502`). A 409 for validation leaves the action's changes stored.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not applicable in M3 (no user actions).
- `Assessment:` a quirk; possibly intended, but a failed `process/next` that changes data is surprising.

### P4. The callback body's `commandKey` is never compared with the route

- `.NET:` `Altinn.App.Api/Controllers/WorkflowEngineCallbackController.cs:59-105` resolves the command from the route
  key only; `AppCallbackPayload.CommandKey` is required and ignored.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: 400 when they differ.
- `Assessment:` harmless today (the engine builds both from the same value); a cheap consistency check is missing.

### P5. A command key the token does not list gets 401, not 404

- `.NET:` `Internal/WorkflowEngine/Authentication/WorkflowCallbackTokenValidator.cs:162-173` rejects the token when
  the route key is not in `commands`, which is a 401 before the controller's 404 check
  (`WorkflowEngineCallbackController.cs:103-120`). `src/App/backend/docs/workflow-engine-integration.md` says "404: no
  command has the key".
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (the token check comes first).
- `Assessment:` doc and code disagree; both outcomes are permanent for the engine, so only the diagnosis differs.

### P6. A missing state is reported before an unknown command

- `.NET:` `WorkflowEngineCallbackController.cs:76-120` checks `state` (422) before looking up the command (404).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors the order of design/process.md 2.5.
- `Assessment:` a quirk.

### P7. Errors that can never succeed are classified as retryable

- `.NET:`
  - `Commands/AltinnEvents/CompletedAltinnEvent.cs:28-31` and `MovedToAltinnEvent.cs:28-31` treat a missing end
    event or task as retryable.
  - `Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs` treats a missing shadow field `saveToDataType` as
    retryable.
  - `Commands/ProcessNext/TaskStart/CommonTaskInitialization.cs:45-89` has no try/catch, so an exception from prefill
    or `IInstantiationProcessor` is an empty 500.
  - `Models/WorkflowCallbackStateCarry.cs:35-55` throws `InvalidOperationException` instead of
    `WorkflowCallbackStateException`, also a 500.
  - (All under `Altinn.App.Core/Internal/WorkflowEngine/`.)
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: a command returns a permanent failure for a deterministic error; only I/O is retryable.
- `Assessment:` a bug pattern: each of these is retried for the engine's whole budget, a day by default, before it
  fails.

### P8. The instance inside the callback state is PascalCase

- `.NET:` `Internal/WorkflowEngine/WorkflowCallbackStateService.cs:87` serializes `WorkflowCallbackState` with
  System.Text.Json defaults. `Instance` (`Altinn.Platform.Storage.Interface`) has only Newtonsoft `[JsonProperty]`
  attributes, so its keys come out as `"Id"`, `"InstanceOwner"`, `"Process"`, while the rest of the state is
  camelCase.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: camelCase throughout (design/process.md D3).
- `Assessment:` a quirk that is invisible inside one runtime, and a trap for any second implementation of the state.

### P9. `CommonTaskFinalization` works on all elements in parallel on one mutator, and repeats the layout work

- `.NET:` `Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:57-77` runs `Task.WhenAll` over the elements; each
  builds a layout evaluator state for the whole task and calls `RemoveHiddenData` on the shared mutator. With
  `saveToDataType`, every non-replayed run adds another element, so a task ended again gets duplicates.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: one layout state per task, elements in order.
- `Assessment:` possible concurrency hazard and wasted work; the shadow field duplicate is a bug.

### P10. Gateways take their flows from `<outgoing>`, every other element from `sourceRef`

- `.NET:` `Internal/Process/ProcessReader.cs:176` (next elements: flows with `SourceRef == id`) and `:193`
  (`GetOutgoingSequenceFlows`: flows whose id is in the element's `<outgoing>` list, used for gateways by
  `ProcessNavigator.cs`). A BPMN file whose two lists disagree navigates differently at gateways than elsewhere.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: navigation uses `sourceRef`; startup refuses a gateway whose `<outgoing>` list disagrees.
- `Assessment:` a latent bug; Designer writes both consistently.

### P11. The engine does not validate the length of `operationId`

- `Workflow engine:` `src/Runtime/workflow-engine/src/WorkflowEngine.Core/Utils/ValidationUtils.cs:122-140` checks only
  that `operationId` is not blank; the columns are `varchar(100)`
  (`src/Runtime/workflow-engine/src/WorkflowEngine.Data/Entities/WorkflowEntity.cs:16`, `StepEntity.cs:16`). The
  comment at `WorkflowEngine.Core/Engine.cs:497-501` notes the database error, which the retry classifier treats as
  transient.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` keeps operation ids short (`Process next: {from} -> {to}` with BPMN ids).
- `Assessment:` an engine bug: a long task id gives a retried enqueue instead of a 400. Not run.

### P12. The engine fails a step permanently for a 2xx body it cannot read, and for a deferral without a delay

- `Workflow engine:` `src/Runtime/workflow-engine-app/src/WorkflowEngine.App/Commands/AppCommand/AppCommand.cs:169-194`:
  an empty 2xx is success, a 2xx whose body is not a JSON object of the callback response shape (`OK`, `[]`) is a
  critical error. `src/Runtime/workflow-engine/src/WorkflowEngine.Core/WorkflowHandler.cs:440-457`: a `defer` with no
  positive `delay` fails the step.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` always answers a JSON object with `state`.
- `Assessment:` a quirk of the contract worth knowing; a 2xx that means "failed for good" is unusual.

### P13. `altinn:flowtype` on sequence flows is read and never used

- `.NET:` `Internal/Process/Elements/SequenceFlow.cs:32-33` reads it (namespace `http://altinn.no`, not
  `http://altinn.no/process`); `Helpers/ProcessHelper.cs:104-118` `GetSequenceFlowType` has no caller. The flow type
  comes from the action (`reject` or not).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` does not read it.
- `Assessment:` dead code.

### P14. `currentTask.ended` is never set

- `.NET:` `ProcessEngine.cs:856-982` sets `started` on a new task and `ended` on the process; the left task's
  `ended` stays null, also in the `process_EndTask` event's `processInfo`.
- `Shared test:` n/a.
- `Frontend:` reads `currentTask.ended` in its type (`types/shared.ts:339-350`) but never uses it.
- `Go port:` mirrors.
- `Assessment:` a quirk; the event's `created` carries the end time.

### P15. Hidden data is removed at task end without the user's language

- `.NET:` `Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:88-95`: `RemoveFieldsOnTaskComplete(..., string?
  language = null)` is called without a language, although the actor's language is available. A `hidden` expression
  that uses `["language"]` evaluates differently at submit than in the form.
- `Shared test:` none (`hidden` with `language` at task end).
- `Frontend:` evaluates `hidden` with the current language.
- `Go port:` differs: passes the actor's language.
- `Assessment:` a bug of small reach.

### P16. `autoPdfTaskIds` are put into the PDF URL unescaped

- `.NET:` `Internal/Pdf/PdfService.cs:182-189` appends `&{key}={value}` for each extra query parameter, without
  escaping.
- `Shared test:` n/a.
- `Frontend:` reads `task=` with `URLSearchParams`.
- `Go port:` escapes.
- `Assessment:` harmless for BPMN ids; a bug in principle.

### P17. An app's `IProcessExclusiveGateway` is silently ignored when any flow of the gateway has a condition

- `.NET:` `Internal/Process/ProcessNavigator.cs:96-107`: with a condition on any outgoing flow, only the built-in
  expression gateway runs. Startup validation does not report the unused app gateway.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` no app gateway code in M3.
- `Assessment:` a quirk that deserves a startup warning.

### P18. A gateway without `connectedDataTypeId` reads the data type of the task being left, or of the start event

- `.NET:` `Internal/Process/ExpressionsExclusiveGateway.cs:82-97` uses the UI folder of
  `instance.Process.CurrentTask.ElementId`: the task being left, also for a gateway behind a gateway, and the start
  event's id at instantiation (which has no UI folder, so no data). A `["dataModel", "x"]` without data then throws
  (`Features/IInstanceDataAccessor.cs:236-243`), a 500. Only a JSON boolean `true` makes a flow valid (`:106`), and no
  hidden data is removed for gateways (`:54-59`).
- `Shared test:` none for gateways.
- `Frontend:` does not evaluate gateways.
- `Go port:` mirrors.
- `Assessment:` a quirk; the error for a missing data type should be a startup check.

### P19. A `process_status_conflict` on a callback's own save is an unhandled 500

- `.NET:` `Internal/Data/InstanceDataUnitOfWork.cs:876-893` maps 412 to stale (422); a 409 with problem type
  `process_status_conflict` is mapped only by the acquire (`ProcessingStatusAcquirer.cs:111-119`). Elsewhere it is
  retried for a day.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: 422 (permanent); the instance is not `processing` as the step expects, so a retry cannot help.
- `Assessment:` a bug of the same kind as P7.

### P20. Every 409 from `process/next` carries `"validationIssues": null`, except `concurrentTransition`

- `.NET:` `Altinn.App.Api/Controllers/ProcessController.cs:417-432` writes the key always; the concurrent-transition
  answer is built elsewhere (`:471-486`) without it. Captured: "Process is ended." is
  `{"status":409,"detail":"Process is ended.","validationIssues":null}`, without a `title`, while the validation 409
  has one (`docs/m3-reference/exchanges/C-09-next-on-ended.md`, `C-03-next-required-missing.md`).
- `Shared test:` n/a.
- `Frontend:` checks for a non-empty list (`core/queries/process/processMutations.ts:60`), so null and absent are the
  same.
- `Go port:` writes `validationIssues` only on the validation 409.
- `Assessment:` a quirk.

### P21. Storage replays a mutation by key and version without comparing the body, and returns the current instance

- `Storage:` `src/platform/storage/src/Storage/Migration/FunctionsAndProcedures/tryreplayinstancemutation.sql:26-59`.
  The replay answer has `replayed: true`, the stored created ids, and the instance as it is now, not as the replayed
  save left it.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` relies on it as .NET does (design/process.md 2.9).
- `Assessment:` by design (a retry may produce other bytes), but a client bug that reuses a key is silently absorbed.

### P22. The engine retries a 404 from the front door, and the app host's non-retryable status list has no effect

- `Workflow engine:` `src/Runtime/workflow-engine-app/src/WorkflowEngine.App/Commands/AppCommand/AppCommand.cs:205-216`
  retries any 404 without the `nonRetryable` marker, including localtest's "No app is registered" and a wrong
  callback URL in a cluster, for the retry budget (a day). `WorkflowEngine.App/appsettings.json:29` sets
  `nonRetryableHttpStatusCodes: [400,401,403,404,422]`, which only the webhook command reads
  (`src/Runtime/workflow-engine/src/WorkflowEngine.Commands/Webhook/WebhookCommand.cs:91-95`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a.
- `Assessment:` the 404 retry is deliberate (rolling deploys); the unused setting is misleading.

### P23. Instantiation stamps its process events at request time, from two clock reads

- `.NET:` `ProcessEngine.cs:811,849` read `DateTime.UtcNow` twice in `CreateInitialProcessState`; a `process/next`
  stamps all its times with the acquire step's `executionReferenceTime` instead (`ProcessingStatusAcquirer.cs:78-82`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` instantiation writes no process events yet (design/process.md D5).
- `Assessment:` a quirk; the start event and the first task can differ by microseconds.

### P24. After a service task the process ends at the time the task was entered, before its PDF exists

- `.NET:` the transition after a service task is computed and stamped inside `ExecuteServiceTask`
  (`Api/Controllers/WorkflowEngineCallbackController.cs:296-315`, `ProcessEngine.cs:1083-1109`) with that step's
  `executionReferenceTime`, which the engine sets to `workflow.startAt ?? step.createdAt`
  (`src/Runtime/workflow-engine-app/src/WorkflowEngine.App/Commands/AppCommand/AppCommand.cs:130`): the time the
  workflow that entered the service task was enqueued.
- Captured: run A, `process.ended` and the events `process_EndTask` (Task_Pdf), `process_EndEvent`, `Submited` carry
  21:27:15.052, the PDF element was created at 15.096 (`docs/m3-reference/engine-records/A-storage-instanceevents.json`).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (design/process.md 2.8, "Stamping").
- `Assessment:` a quirk with a visible effect: Storage's timeline shows the process ended before the receipt was
  made. Stable across retries, which is why the reference time is used.

### P25. An action that no task declares is accepted when the PDP permits it and a task type action

- `.NET:` `ProcessEngineAuthorizer.cs:84-110` never compares the action with the task's `<altinn:actions>`; an action
  that is not in the allowed set falls through to "any allowed action permitted". `ProcessEngine.cs:444-483` looks
  for an `IUserAction` with that id and does nothing when there is none.
- Captured: `{"action":"foo"}` on a valid Task_1 moved the process to Task_2
  (`docs/m3-reference/exchanges/C-32-next-action-unknown-valid.md`); the localtest PDP permits everything, so a real
  policy without `foo` would give 403 (not run).
- `Shared test:` n/a.
- `Frontend:` sends only actions from its components.
- `Go port:` differs by design (Q10): 403 for an action that is neither allowed for the task type nor declared on the
  task.
- `Assessment:` a quirk that leans on the policy; together with P1 it makes the BPMN `actions` list advisory.

### P26. In localtest a new service owner token is fetched before every call

- `.NET:` the localtest branch of `Features/Maskinporten/MaskinportenClient.cs:162-163,346-369` calls
  `GET /Home/GetTestOrgToken` and does not cache the result.
- Captured: 91 token requests from the start of run B to the end of run C (`docs/m3-reference/README.md`,
  "Surprises" 5); every callback save is preceded by one.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the token is cached until shortly before `exp`.
- `Assessment:` harmless locally, but the localtest path then never exercises the caching the Maskinporten path has.

### P27. `process/history` shows only the last visit of each task, with odd times

- `Storage:` `src/platform/storage/src/Storage/Controllers/ProcessController.cs` `GetProcessHistory` maps the process
  events with `ProcessHelper.MapInstanceEventsToProcessHistory`.
- Captured: after Task_1 → Task_2 → reject → Task_1 → Task_2 → end, the history has Task_1 and Task_2 once each, every
  `occured` equals the process start, and the PDF task's `started` equals the process start
  (`docs/m3-reference/exchanges/C-27-get-history.md`). The app passes Storage's answer on.
- `Shared test:` n/a.
- `Frontend:` does not call it.
- `Go port:` mirrors (pass-through).
- `Assessment:` looks like a bug in Storage's mapping; the helper was not read.

### P28. `processTasks` is ordered by element type, not by file order

- `.NET:` `Internal/Process/ProcessReader.cs:65` returns `[.. Tasks, .. ServiceTasks]`, so a service task that comes
  before a user task in the file is listed after it.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a quirk; it matters only where something reads the list as the order of the process.

### P29. A `reject` action with surrounding whitespace is not recognised

- `.NET:` `Internal/Process/ProcessReaderExtensions.cs:22` compares the raw XML text of `<altinn:action>` with the
  action; `<altinn:action> reject </altinn:action>` does not allow reject. Found by reading the code, not by a run.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: action ids are trimmed (existing `appfiles` behaviour).
- `Assessment:` a quirk that a hand-edited BPMN file can hit.

### P30. A gateway `default` that names no outgoing flow is silently no default

- `.NET:` `Internal/Process/ProcessNavigator.cs:92` finds no flow for the id and goes on without a default; the gateway
  fails only when no condition holds (`:136-141`). `ProcessTaskConfigurationValidationService.cs`
  `ValidateExclusiveGateways` uses the same lookup (`:251`) and does not report it.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: startup refuses it.
- `Assessment:` a quirk: a typo in `default` is found only on the request where it matters.

### P31. A flow to a non-existent element is dropped, and the transition then fails with a 500

- `.NET:` `Internal/Process/ProcessReader.cs:176-179` adds nothing for a `targetRef` that matches no element. When that
  leaves no next element, `ProcessEngine.cs:862-864` throws "Next process element was unexpectedly null".
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: startup refuses it.
- `Assessment:` a quirk: a broken BPMN file is found at the first transition, with a message that does not name the flow.

### P32. A gateway without conditions and without outgoing flows yields nothing instead of failing

- `.NET:` `Internal/Process/ProcessNavigator.cs:136-141` throws for an empty choice only when a gateway filter ran; a
  gateway that has no filter and no flows takes no flow (`:142-145`). The caller ends in the same "unexpectedly null"
  as P31.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the error names the gateway.
- `Assessment:` a quirk of the same kind as P31.

### P33. A code rotation can fail callbacks permanently across replicas

- `.NET:` `Internal/WorkflowEngine/Authentication/WorkflowCallbackSecretProvider.cs:31-45` signs with the first
  unexpired code in file order; `AppCode.IssuedAt` (`Infrastructure/Clients/Secrets/AppCodesSettings.cs:14`) is read
  nowhere. The secret file is polled, so replicas see a rotation at different times. A token minted by a pod with the
  new code whose callback lands on a pod without it fails the `secret_id` lookup and gets 401
  (`WorkflowCallbackTokenValidator.cs:97-105`), and the engine treats a 401 as permanent
  (`src/Runtime/workflow-engine-app/src/WorkflowEngine.App/Commands/AppCommand/AppCommand.cs:219-224`, `CriticalError`).
  Only a rotation that adds the new code below the old one first and moves it up later is safe; nothing in the code
  says so. From reading the code, not from a run.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (file order, `IssuedAt` unused).
- `Assessment:` a quirk with a failure mode that is likely only during a rotation, and the rule is undocumented.

### P34. A broken reloaded app codes file makes every mint and callback throw, not answer 401

- `.NET:` the validator is `IValidateOptions<AppCodesSettings>` with `ValidateOnStart`
  (`Internal/WorkflowEngine/DependencyInjection/ServiceCollectionExtensions.cs:45-47`), and the file reloads on change
  (`Internal/ProvisionedSecrets/ProvisionedSecrets.cs:107-108`). After a reload that fails validation,
  `IOptionsMonitor.CurrentValue` throws `OptionsValidationException`. The token validator
  (`WorkflowCallbackTokenValidator.cs:67`) and the state signer (`Internal/WorkflowEngine/WorkflowStateSigner.cs:83`)
  catch only `WorkflowCallbackSecretNotFoundException`, so callbacks answer 500 (retried for a day) and `process/next`
  fails when it enqueues. From reading the code, not from a run.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: it keeps the last valid codes and reports the reload error.
- `Assessment:` looks like a bug: startup validation is fail-fast, but a reload has no fallback.

### P35. `ListWorkflows` fetches every workflow with its full state

- `.NET:` `Internal/WorkflowEngine/Http/WorkflowEngineClient.cs:415-450` (`BuildListWorkflowsUrl`) never sends
  `includeState`, and the engine defaults it to true
  (`src/Runtime/workflow-engine/src/WorkflowEngine.Core/Endpoints/EngineEndpoints.cs:550`). Every
  `GET workflows?collectionKey=` after a `process/next` therefore carries the `initialState` of every workflow and the
  `stateOut` of every step of the instance's history. In the capture the answers were 18 KB after instantiation and 53
  KB and 84 KB later (raw log seq 37, 117, 156; sizes from the notes, not measured again), and they grow with every
  transition. The app reads only the statuses.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: it sends `includeState=false`.
- `Assessment:` a performance quirk that grows with the history of the instance.

### P36. The callback token and the callback state are signed with the same key, without domain separation

- `.NET:` the token is HMAC-SHA256 under the raw code bytes (`WorkflowCallbackTokenGenerator.cs:48-49`); the
  callback-state signature uses the same key, because its domain has no tag "so old state blobs still verify"
  (`Internal/WorkflowEngine/WorkflowStateSigner.cs:128-135`). A JWT signing input cannot parse as a state payload (JSON)
  or the reverse, so it is not exploitable today.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors, for compatibility.
- `Assessment:` a quirk: the mailbox domain already has the separation, and the callback state does not.

### P37. Storage URL-decodes a multipart part's file name

- `Storage:` `src/platform/storage/src/Storage/Controllers/InstanceMutationsController.cs:1601` applies
  `HttpUtility.UrlDecode` to `ContentDispositionHeaderValue.GetFilename()`, which has already decoded `filename*` (the
  latter from the notes; not checked in the framework). A part named `a+b%41.pdf` without a `filename` in the JSON is
  stored as `a bA.pdf` (run against Storage, `TestIntegrationPartFileNameIsURLDecoded`). The vendored copy has it at
  `:1634`.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the Go commands put the file name in the JSON create, which wins
  (`FirstNonEmpty(create.Filename, staged.FileName)`, `:1075`), as .NET's saves do.
- `Assessment:` latent in .NET, whose saves send the file name in the JSON; a client that relies on the part header
  gets a changed name.

### P38. `PUT datavalues` bypasses the processing lock and the versions

- `Storage:` `src/platform/storage/src/Storage/Controllers/InstancesController.cs:1073` (the doc comment of the action
  at `:1085`): it "applies only the supplied keys, including while the process is processing, without advancing either
  storage version". The notes say every other single-purpose write is refused during `processing` and that a
  mutation's `dataValues` moves the instance version; both are from the notes and the run, and the refusals were not
  read again.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors, in the fake Storage: `UpdateDataValues` works while processing and counts no version.
- `Assessment:` a quirk that is documented in the code: a data value written by another caller during a transition is
  invisible to the version fences.

### P39. A mutation's instance events may omit `instanceId`; `PUT process/instanceandevents` requires it

- `Storage:` `src/platform/storage/src/Storage/Controllers/InstanceMutationsController.cs:395-396` compares the
  `instanceId` of an event only when it is not null; `ProcessController.cs:334-336` answers 400 "Missing instance ID in
  InstanceEvent" when it is empty.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the client sets `instanceId` on both paths.
- `Assessment:` a quirk: two Storage endpoints that take the same event type disagree on what is required.

### P40. `process/history` answers 500 for good after a process event without `processInfo`

- `.NET:` Storage `src/platform/storage/src/Storage/Helpers/ProcessHelper.cs:45` dereferences
  `instanceEvent.ProcessInfo.Ended` for a `process_EndEvent`, and `:54` `instanceEvent.ProcessInfo.CurrentTask.ElementId`
  for a `process_StartTask`. The `process_EndTask` branch is null-safe itself, but it adds an entry with a null
  `ElementId`, and the next task event's `history.Find(i => i.ElementId.Equals(...))` then throws; a
  `process_StartEvent` without `processInfo` does the same. The mutation endpoint accepts such events
  (`InstanceMutationsController.cs` event checks only `user` and `instanceId`), so one bad save breaks the history of
  that instance, and the running Storage put the stack trace in the 500 body (run).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: the Go client (`storage.CheckProcessEvents`, on `Mutate` and `UpdateProcessAndEvents`) refuses a
  `process_StartEvent`, `process_StartTask`, `process_EndTask` or `process_EndEvent` without `processInfo` and its
  element id before sending, and the storagetest fake refuses it too (PP-1). The process code always sets them.
- `Assessment:` a bug: the instance's history is unreadable for good after one bad write.

### P41. The SQL guard against unfenced writes to a processing instance never fires

- `.NET:` the `process_status_conflict` branch for unfenced callers in
  `src/platform/storage/src/Storage/Migration/FunctionsAndProcedures/applyinstancemutation.sql` (`:49`, `:144`) cannot
  be reached from the mutation endpoint, because the controller always passes the snapshot process-state version to the
  SQL (`InstanceMutationsController.cs:301`, `PreparedMutationWorkBuilder.Build`). A caller that sent no fence
  therefore gets a 412 `process_state_version_mismatch` when a process write lands between the controller's read and
  the SQL (run, from code).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors the observed behaviour in the fake.
- `Assessment:` dead branch; the guard the SQL describes does not exist for this endpoint.

### P42. `expectedProcessStatus` is matched case-insensitively

- `.NET:` Storage reads the value with Newtonsoft's `StringEnumConverter`, which reads `"Idle"` as idle (run), while
  the design and Storage's own messages speak of lowercase values.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (aligned): the Go fake now accepts it case-insensitively like Storage.
- `Assessment:` a quirk.

### P43. A gateway loop recurses without bound

- `.NET:` `Altinn.App.Core/Internal/Process/ProcessNavigator.cs:145` (`NextFollowAndFilterGateways`) calls itself on
  the chosen flow's targets with no visited set, and `ProcessTaskConfigurationValidationService.cs` has no cycle
  check. So `G1 -> G2 -> G1`, or a gateway whose chosen flow leads back to itself, recurses until the stack overflows,
  which ends the process (from code, not run).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: it refuses such graphs at startup and guards in `resolve`.
- `Assessment:` a bug: a process file error takes the whole process down at runtime.

### P44. Multipart part names are compared with their escapes intact

- `.NET:` Storage `src/platform/storage/src/Storage/Controllers/InstanceMutationsController.cs:1548` strips the outer
  quotes of the `name` parameter (`HeaderUtilities.RemoveQuotes`) but does not unescape `\"` or `\\`, so an
  RFC-correct escaped name never matches its `contentPartName` (400 `Unexpected multipart part`) (run).
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs: Go limits part names to RFC 7230 token characters in `CheckMutation`, so it never sends an
  escaped name (PP-3).
- `Assessment:` a quirk; only a part name with a quote or backslash is affected.

### P45. A permanently failed acquire blocks the instance until it is resumed or abandoned

- `.NET:` the acquire workflow uses the default `DependsOnHeads = true`
  (`Internal/WorkflowEngine/Models/Engine/WorkflowRequest.cs:64`, built at
  `Internal/WorkflowEngine/ProcessNextRequestFactory.cs:185-193`), and its key is per instance version. After a
  permanent failure before the commit, Storage is still `idle`. A new `process/next` from the same version gets the
  failed workflow back. From a newer version, its acquire is `DependencyFailed` on the failed head. A resume reruns
  the same step with the same token, payload and state.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors; PA-1 is one way to trigger it.
- `Assessment:` a quirk of the design; recovery needs an explicit resume.
- `Update (M4):` measured on 2026-12-13 (F-c and F-c2 of `docs/m4-failure-paths-result.md`), the instance is not blocked
  for good. `process/resume` reruns the failed acquire and recovers when the cause is gone
  (`Internal/Process/ProcessEngine.cs:242-330`, which resumes the failed workflow whatever it is). It stays blocked
  only when the cause is in what was enqueued (token, state, payload). `cancel` refuses a `Failed` workflow;
  `abandon` releases the idempotency key (`src/Runtime/workflow-engine/src/WorkflowEngine.Data/Repository/EngineRepository.Writes.cs:2264-2293`),
  so the next `process/next` from the same version starts afresh. The planning item P41 of `design/m4.md` is this one.

### P46. The release that hard-deletes is not idempotent

- `.NET:` a repeated `ReleaseProcessingStatus` after the hard delete gets 404, which
  `Internal/Data/InstanceDataUnitOfWork.cs:880-884` does not handle (it maps only 412), so the callback fails as
  retryable.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (PA-3).
- `Assessment:` a bug: a replayed step cannot succeed.

### P47. The engine's read API hands out the sealed state

- `.NET:` `GET {ns}/workflows?collectionKey=` and `GET {ns}/workflows/{id}` return `initialState`, the signed callback
  state with every form data document of the instance, without authentication (seen on the localtest engine). In
  clusters only the NetworkPolicy protects it. The callback token is not returned.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a: the engine is not part of the Go port.
- `Assessment:` looks like a security weakness; see also P35.

### P48. Reading an instance depends on the workflow engine

- `.NET:` `Internal/Process/ProcessStateEnricher.cs` asks the engine for `process.workflow` on every `enriched`,
  `GET process` and `process/next` answer, and turns a failure or the 5 s budget (`:115`) into an exception
  (`TimeoutException`, `:145`). An engine outage therefore makes the frontend's main read a 500 even for an idle
  instance with a current task.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors.
- `Assessment:` a design choice with a wide reach: the read path has a hard dependency on the engine.

### P49. The PDF file name depends on the host OS

- `.NET:` `Helpers/Extensions/StringExtensions.cs:21`: `AsFileName(false)` replaces every character of
  `Path.GetInvalidFileNameChars()` with `_`. That is only `/` and NUL on Linux, and also `\ : * ? " < > |` and control
  characters on Windows. A PDF name from the same app title differs by host.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` replaces `/` and NUL, as on Linux.
- `Assessment:` a quirk; the same instance can get another file name on another OS.

The items P50 to P56 come from the M4 failure-path work package (`docs/m4-failure-paths-result.md`, P50 to P54), from
the planning list (`design/m4.md`, P55) and from the converted test app (`docs/m4-cypress-app-result.md`, P56). Engine
and Storage paths are repository-relative as above; `NET/` is `src/App/backend/src/Altinn.App.Core/`.

### P50. `process/next` after a failed acquire answers 500 `stepFailed`, not 409 `resumeRequired`

- `.NET:` `Internal/Process/ProcessEngine.cs:420-430` reads the blocking status from Storage only, and
  `1244-1269` (`CreateProcessStatusBlockedResult`) asks the engine for the task status. After a failed acquire the
  instance is still `idle` in Storage, so the gate lets the call through, the same enqueue key gets the failed
  workflow back (P45), and the answer is 500 `stepFailed`. After any other failure it is 409 `resumeRequired`.
  Measured in F-c.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`processIdle`).
- `Assessment:` an inconsistency: the same stuck state gives 500 the second time and 409 after a change.

### P51. The attempt that exhausts a step's retries is recorded with `wasRetryable: false`

- `.NET:` `src/Runtime/workflow-engine/src/WorkflowEngine.Core/WorkflowHandler.cs:414-423` (no more retries) records
  `WasRetryable: false` although the step failed with a retryable status (500). Compare `363-372` (a critical error,
  also false) and `402-404` (a retry, true). F-e shows `[(500,True)]*3 + [(500,False)]`. A reader cannot tell "the
  app said permanent" from "the retries ran out" from the last entry.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a (the engine is shared).
- `Assessment:` a quirk that hides the cause.

### P52. A resume resets `retryCount` and `firstFailedAt` of the steps but keeps their `errorHistory`

- `.NET:` `src/Runtime/workflow-engine/src/WorkflowEngine.Data/Repository/EngineRepository.Writes.cs:2040-2052` resets
  `requeue_count`, `first_failed_at` and the defer columns of every non-completed step, and nothing resets the error
  history. After F-e's resume the step reads `retryCount 0` with four errors.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a (the engine is shared).
- `Assessment:` a quirk.

### P53. A step that runs past `maxExecutionTime` is recorded with no status and the text of any cancellation

- `.NET:` `src/Runtime/workflow-engine/src/WorkflowEngine.Core/WorkflowExecutor.cs:306-315` cancels a linked token
  after the timeout. The engine's own token is not cancelled, so the `OperationCanceledException` falls to the
  generic catch at `177-181`, which returns `RetryableError(e)`: `httpStatusCode: null` and "The operation was
  canceled." (F-g), the same as any other cancellation. The notes cited `61-67`, which is the check for an invalid
  timeout value; corrected here.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` n/a (the engine is shared).
- `Assessment:` a quirk; a timeout cannot be told from a cancellation.

### P54. For a failed acquire, `workflow.targetTask` in `enriched` is the transition's target while the instance is still in the old task

- `.NET:` `Internal/WorkflowEngine/WorkflowEngineService.cs:201` (`ResolveWorkflowTaskStatus`), `306-307` and
  `726-742` (`ExtractTargetTask`, the failed head's `processNextTargetTask` label) give `Task_Pdf` while the instance
  is in `Task_1`. The frontend correctly treats the task as not owned by the current task, but the field reads as if the
  instance were there.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` mirrors (`resolveWorkflowStatus`).
- `Assessment:` a quirk.

### P55. `process/resume`'s failure answer carries the title of `process/next`

- `.NET:` `Altinn.App.Api/Controllers/ProcessController.cs:403` (`GetResultForError`) writes the fixed title
  "Something went wrong while moving to the next task.", and `ResumeCurrentTask` uses the same function (`291`). The
  planning list gave line 401; the title is on 403.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` not checked in the M4 notes (planning list only).
- `Assessment:` a quirk. Planning item P40 of `design/m4.md` is this one; its P41 is P45 above.

### P56. Stripping shadow fields drops every `null` of the model, and is done by a JSON round trip

- `.NET:` `Altinn.App.Core/Helpers/JsonSerializerIgnorePrefix.cs:31` serializes with
  `DefaultIgnoreCondition = WhenWritingNull` and deserializes back. For a C# model the nulls come back as nulls, so it
  is a no-op for them. The caller's comment says "TODO: Use reflection or code generation instead of JsonSerializer"
  (`Altinn.App.Core/Internal/WorkflowEngine/Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:127`). A
  port that strips on JSON must not copy the null dropping by accident, or must when stored JSON is compared. See also
  P9.
- `Shared test:` n/a.
- `Frontend:` -
- `Go port:` differs. It sets every property with the prefix to null at any depth
  (`formdata.Document.RemovePrefixed`), which keeps the stored shape complete.
- `Assessment:` a quirk.

## Dropped candidates

- "A group binding that is not a list counts the characters of a string"
  (`docs/m2-expressions-notes.md`, Layout): refuted.
  - The live path `IFormDataWrapper.GetRowCount` (`Altinn.App.Core/Internal/Data/IFormDataWrapper.cs:273-281`) counts
    only `ICollection<T>`, and a string gives null, so 0 rows.
  - Only the unused `DataModelWrapper.GetModelDataCount` (`Altinn.App.Core/Helpers/DataModel/DataModelWrapper.cs:39-52`)
    would count characters.
- `and`, `or` and `if` do not short-circuit: the frontend evaluates every argument as well, so it is shared behaviour
  and not odd.
- The dead code in `ReferenceComponent.ClaimChildren` and `GetFormDataWrapper` (`docs/m2-expressions-notes.md`) is not
  a behaviour.
- "Options are parsed per request" (`docs/review/b-verified.md`, B15) is narrowed to A8: at `c2519eb667` JSON syntax is
  checked at load.
- "Rows added before a failure stay" (`docs/m2-calculation-notes.md`): true in code but not reachable.
  - `MergeRows` (`DataModelFieldCalculator.cs:313-331`) returns when an `AddRow` or `Set` fails, and rows it already
    added stay, despite the comment "a list that cannot hold the result is left as it is".
  - Every new row is the same `{ "altinnRowId": ... }` object for the same list, so if the first add succeeds, the
    later ones do too. No case was found where a later add fails.

## How to add to this list

Add an item under its area with the next free id, fill in all five lines after checking the .NET source at the
commit in the introduction, and add a row to the summary table and to the totals.
