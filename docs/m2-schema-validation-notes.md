# M2 notes: package `schemavalidation`

Package `altinn.studio/app-lib-go/internal/schemavalidation`, directory `internal/schemavalidation/`. It validates a
`formdata.Document` against the JSON Schema of its data type (`App/models/<dataType>.schema.json`) and returns
`validation.Issue` values. It replaces the data-annotation validator of the .NET app backend (source
`DataAnnotations`) and follows the frontend's own schema validation (Ajv) where the two differ. No I/O: nothing is
loaded from the network or from files.

Verification: `oracle_test.go` runs 18 fixture schemas (10 copied from real apps and Designer test data, 8 handmade)
with 226 documents through the package and compares field, keyword, parameter and `errorMessage` key with what the
frontend's real Ajv setup plus its filter reports (`internal/schemavalidation/testdata/oracle/run.mjs`; ajv 8.20.0,
ajv-formats 3.0.1, ajv-formats-draft2019 1.6.1, Node 24). Result: 267 pairs, 232 identical, 35 explained by named
rules, 0 unexplained. The 35: additionalProperties 11, null-coerced 6, multipleOf-float 6, totalDigits 5,
regex-engine 3, anyOf-wrapper 2, non-object-root 2. Three more fixtures are invalid schemas: `"type": 12` and a
`$ref` to a missing `$defs` entry fail `Compile` with the file name; an unbalanced pattern compiles with a warning.
Origins of the fixtures are in `internal/schemavalidation/testdata/README.md`.

## 1. The exported API and how the HTTP layer calls it

```go
type Option func(*config)
func WithClassRef(classRef string) Option
func Compile(name string, schema []byte, opts ...Option) (*Validator, error)
func (v *Validator) Validate(doc *formdata.Document, language string) []validation.Issue
func (v *Validator) Warnings() []string
```

| Call | Behaviour |
| --- | --- |
| `Compile` | `name` is the file name, used in errors. Accepts a UTF-8 BOM, `//` and `/* */` comments and trailing commas. Returns an error for invalid JSON, a root that is not an object, nesting deeper than 256 levels, an unknown `$schema`, a `$ref` outside the file, or a schema the library rejects. |
| `WithClassRef` | The `appLogic.classRef` of the data type; see "Where validation starts". |
| `Validate` | Returns nil for no issues and for a nil document. Reads the document through `doc.Bytes()`; no accessor was added to `formdata`. Issues come in document order, then by keyword. `Field` is the indexed dotted path (`varer[1].antall`), a JSON Pointer only for a name the dotted syntax cannot spell. Severity is always error. `DataElementID` and `Source` are left empty. |
| `Warnings` | What `Compile` could not enforce: patterns that are not checked, unknown formats, `format: "url"`, a format limit on a format that cannot be compared, a `totalDigits` that is not a positive integer. A copy of the list. |

`language`: `nb`, `nn`, `en` (case-insensitive); anything else gets `nb`, the frontend's default.

A `Validator` is immutable and safe for concurrent use (race test, 16 goroutines). The library's `Compiler` is not, so it
is kept behind a mutex for the subschemas that coercion validates against later.

### Startup

For each data type with app logic: read `App/models/<dataType>.schema.json`, call
`Compile(fileName, bytes, WithClassRef(appLogic.classRef))`. An error names the file and stops startup. Log each
`Warnings()` entry. Keep one `*Validator` per data type.

### Per validation

On `GET .../validate` and `process/next`, and on PATCH only if the request's `ignoredValidators` does not list the
source: `issues := v.Validate(doc, language)`, then the caller sets `DataElementID` and `Source` on every issue.

Recommended source is `DataAnnotations`, the .NET validator this replaces. The frontend sends
`ignoredValidators=DataAnnotations,Required,Expression` on PATCH and validate and classifies that source as a standard
backend validation (`ValidationMask.Backend`, shown only after a failed `process/next`;
`altinn-studio/src/App/frontend/src/features/validation/backendValidation/backendValidationUtils.ts`).

### Where validation starts

Mirrors the frontend's `getRootElementPath` (`altinn-studio/src/App/frontend/src/utils/schemaUtils.ts`), first match wins:

1. `info.rootNode`: a `#/...` pointer as the frontend reads it; a plain name is a root property, as
   `formdata.ParseSchema` reads it.
2. SERES `info.meldingsnavn`: the `$ref` of that root property (only when the schema has root `properties`; a `$ref`
   outside the file is an error).
3. The `$defs` or `definitions` entry named by the classRef without `Altinn.App.Models.`.
4. The schema root.

In the surveyed real schemas `info.rootNode` is always `""` or absent.

### Schema reading

- No `$schema`, or the unversioned `http://json-schema.org/schema#`, is read as draft-07, as Ajv does. Drafts 2020-12,
  2019-09, 07, 06 and 04 are supported.
- In a draft-07 schema, keywords next to `$ref` are applied (rewritten into `allOf`), as Ajv applies them in every draft.
- Three real schema files have a BOM or comments. `formdata.ParseSchema` only strips the BOM and rejects the comment in
  `testdata/frontend-test-servicemodel-errormessage.schema.json`, and it ignores `info.meldingsnavn`. Open point for
  formdata; not changed here.

### How the frontend renders a backend issue

Read from `getValidationIssueMessage` in `backendValidationUtils.ts` and `getUnprocessedTextValueByLanguage` in
`altinn-studio/src/App/frontend/src/features/language/useLanguage.ts`; not run in a browser. The message is the key
`customTextKey`, with fallback `description || code || customTextKey`. Lookup:

1. An app text resource with the key wins; its variables with `dataSource: customTextParameters` are filled by name.
2. A key that is not in the frontend's built-in language shows the fallback.
3. A built-in key shows the built-in text. Backend issues carry no positional params, so a `{0}` in it is not
   replaced. `customTextKey: validation_errors.min` from a backend would render "Minste gyldig tall er {0}".

Therefore `CustomTextKey` is set only for the text without placeholder, `validation_errors.pattern`, and for a schema
`errorMessage`. For the texts with `{0}` the `Description` carries the frontend's own text in the requested language
with the value filled in, and `CustomTextKey` is empty. The 12 `validation_errors.*` texts in nb, nn and en are
embedded in `internal/schemavalidation/texts.go`, copied from `altinn-studio/src/common/ts/language/src/texts/{nb,nn,en}.ts`.
`Code` is always the failing JSON Schema keyword. `CustomTextParameters` always carries the frontend's parameter name
and value.

Cost: an app that overrides `validation_errors.min` in its text resources does not get the override on backend issues.
Open: a caller-side translation step like .NET's `TranslateValidationIssues`, or new keys with named `{limit}`
placeholders, as .NET's built-in issues use.

## 2. Mapping table and filter rules

One row per keyword. "Frontend" is Ajv plus `deriveSchemaValidations`; ".NET" is what the generated C# model and its
attributes send. The English text is for `en`; the nb example is the `Description`.

| Keyword | Code | CustomTextKey | CustomTextParameters | Description (nb example) | Frontend | .NET |
| --- | --- | --- | --- | --- | --- | --- |
| `minimum`, `exclusiveMinimum` | the keyword | - | `limit`, as written in the schema (e.g. `1000000.0`) | "Minste gyldig tall er 18" | same text (`validation_errors.min`) | `[Range]`: "The field X must be between A and B." for `minimum`; nothing for `exclusiveMinimum` |
| `maximum`, `exclusiveMaximum` | the keyword | - | `limit` | "Største gyldig tall er 120" | same (`validation_errors.max`) | `[Range]`; nothing for `exclusiveMaximum` |
| `minLength` | `minLength` | - | `limit` | "Bruk 2 eller flere tegn" | same | `[MinLength]`: "The field X must be a string or array type with a minimum length of 'N'." |
| `maxLength` | `maxLength` | - | `limit` | "Bruk 5 eller færre tegn" | same | `[MaxLength]`: "... maximum length of 'N'." |
| `pattern` | `pattern` | `validation_errors.pattern` | `pattern` | "Feil format eller verdi" | same | `[RegularExpression]`: "The field X must match the regular expression 'P'." The whole value must match; Ajv and this package search unanchored |
| `format` | `format` | `validation_errors.pattern` | `format` | "Feil format eller verdi" | same | nothing for `format` itself; a type regex for the XSD date and time types (date, gYear, gYearMonth, time, ...); DateTime and number parsing fails earlier |
| `type`, after Ajv-style coercion | `type` | `validation_errors.pattern` | `type` (e.g. `integer, null`) | "Feil format eller verdi" | same | deserialization fails before validation |
| `enum` | `enum` | - | `allowedValues` (`rod, gronn, bla`) | "Kun verdiene rod, gronn, bla er tillatt" | same | nothing |
| `const` | `const` | - | `allowedValue` | "Kun verdiene 1.0 er tillatt" | same (`validation_errors.enum`) | nothing (becomes a fixed-value property) |
| `minItems`, `maxItems` | the keyword | - | `limit` | "Minst 1 rader er påkrevd", "Maks 3 rader er tillatt" | same; `minItems` is in the frontend's "required" category | nothing |
| `formatMinimum`, `formatExclusiveMinimum` | the keyword | - | `limit` | "Minste gyldig verdi er 2000-01-01" | same; dropped when `format` itself fails (mirrored) | nothing |
| `formatMaximum`, `formatExclusiveMaximum` | the keyword | - | `limit` | "Største gyldig verdi er 2030-12-31" | same | nothing |
| `totalDigits` | `totalDigits` | `validation_errors.pattern` | `totalDigits` | "Feil format eller verdi" | nothing (Ajv ignores the keyword) | `[RegularExpression]` built from the keyword |
| `multipleOf` | `multipleOf` | - | `multipleOf` | English: "The value must be a multiple of 0.01." | the literal key `validation_errors.multipleOf` (no text exists) | nothing |
| `not`, `uniqueItems`, `minProperties`, `maxProperties`, `dependentRequired`, `dependencies`, `propertyNames`, `additionalItems`, `contains` (and `minContains`, `maxContains`), a `false` schema | the keyword (`false` for a false schema) | - | `limit` for `minProperties` and `maxProperties` only | a short English sentence | the literal key | nothing |
| any keyword whose own schema object has a string `errorMessage` | the keyword | the `errorMessage` string | none | the `errorMessage` string | the `errorMessage` as text key | the default English message (Designer's generator would copy an error text into `ErrorMessage`, but nothing in Designer fills it) |
| a keyword the package does not know | the first segment of its keyword path, else `invalid` | - | none | "The value is not valid." | - | - |

.NET wire shape for all of the above: `Code`, `Description` and `CustomTextKey` are all the message
(`altinn-studio/src/App/backend/src/Altinn.App.Core/Features/Validation/Helpers/ModelStateHelpers.cs`), the field is the
JSON path with indexes. The English .NET messages are from memory of the DataAnnotations resources, not found in any
test.

### Dropped, no issue

| What | Here | Frontend | .NET |
| --- | --- | --- | --- |
| a value that is null or `""` | dropped | dropped | null skips every attribute |
| `required` | dropped | dropped | `[Required]` ("The X field is required.") only for a property that is in `required`, not nillable, and a C# value type (int, short, decimal, double, long, bool, DateTime); never for strings, objects or lists |
| `additionalProperties`, `unevaluatedProperties: false` | dropped | shows the literal key, also for `altinnRowId` in every row | not applicable |
| the `oneOf` wrapper | dropped | dropped | not applicable |
| errors of a `{type: "null"}` branch | dropped | dropped | not applicable |
| the `anyOf` wrapper | dropped | shows the literal key | not applicable |

### Filter and wrapper rules as implemented

- `$ref`, `allOf`, property and items groups, and an `anyOf` or `oneOf` that no branch matched are unwrapped to the
  errors of single keywords.
- If a branch is valid after coercion, or a `oneOf` matched several branches, there are no leaves. This matches the
  frontend, which drops `oneOf`.
- Identical issues from a definition reached twice are reported once.
- `if/then/else`: only the `then` and `else` leaves. Ajv also emits an `if` error; not compared, no fixture has `if`.
- A format limit is dropped when `format` fails on the same value.
- Type coercion mirrors Ajv `coerceTypes: true` for scalars (ajv 8.20.0 `lib/compile/validate/dataType.ts`). On a type
  error the value is coerced ("12" to 12 for a number, 12 to "12" for a string, true/false to 1/0 and back, "true" and
  "false" to boolean) and checked again against the same schema. So "17" in a `minimum: 18` field gives a `minimum`
  issue and "abc" gives `type`. null is never coerced. `formdata.CheckShape` remains the hard type gate on save.
- After a type error, `const` and `enum` on the same schema object are still checked, as Ajv does with `allErrors`.
- `errorMessage` is read from the schema object that holds the failing keyword, after `$ref` is followed, as the
  frontend reads `error.parentSchema`. One inside a `$defs` entry applies to keywords in that entry; one next to a
  `$ref` does not apply to errors from the referenced definition; a value that is not a string is ignored.
- `totalDigits` is counted on the number's source text. For `number` all digits count (`12.50` has 4); for integers
  only the digits before the point; an exponent is expanded first. It mirrors Designer's
  `TotalDigitsDecimalRegexString(n)` = `^-?(([0-9]){1}(\.)?){0,n}$` and the integer form
  `^[\-−]?[0-9]{1,N}(?:[.,]0+)?$` (`altinn-studio/src/Designer/backend/src/DataModeling/Utils/RestrictionsHelper.cs`,
  `.../Converter/Csharp/JsonMetadataToCsharpConverter.cs`).
- `totalDigits` and the four `format*imum` keywords are one custom vocabulary in `internal/schemavalidation/keywords.go`.
  Limits compare `date`, `time`, `date-time`, `iso-time` and `iso-date-time`; a limit on another format is a warning
  and is skipped (Ajv fails to compile such a schema).

### Formats

`format` is asserted as in the frontend. Check: the frontend's format table
(`altinn-studio/src/App/frontend/src/features/validation/schemaValidation/SchemaValidation.test.tsx`) plus 51 edge rows,
110 rows in all, with verdicts taken from real ajv 8.20.0, ajv-formats 3.0.1 and ajv-formats-draft2019 1.6.1: 0 rows
differ. An unknown format is ignored with a warning (the frontend ignores it too). `format: "url"` is not ported
(warning).

## 3. Library, version and patterns RE2 cannot compile

### JSON Schema library

`github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 (Apache-2.0; released 2026-06-28, latest on proxy.golang.org on
2026-12-12). The choice of research/05, confirmed against its source:

- Drafts 4 to 2020-12 with embedded metaschemas.
- `ValidationError` has `SchemaURL`, `InstanceLocation []string`, a typed `ErrorKind` (package `kind`) and `Causes`.
  `SchemaURL` points at the schema object that holds the keyword after `$ref`, which the `errorMessage` lookup needs.
- Unknown keywords (`@xsd*`, `totalDigits`, `errorMessage`, `info`) are ignored.
- `UseRegexpEngine` lets the package supply the pattern engine.
- `AssertFormat()`: format is annotation-only by default in 2020-12.
- `RegisterFormat`: custom formats override built-ins, except `regex`.
- `RegisterVocabulary`: needs `AssertVocabs()` for 2019 and later.
- Numbers are `json.Number` and `big.Rat`, so limits and `multipleOf` are exact.
- `KeywordPath()` is nil for Not, Group, Schema, FalseSchema and RefCycle, so the code switches on the kind's type.
- The library's default loader would read `file://` refs; a loader that refuses everything is installed.

`go.mod`: the three requirements (`jsonschema/v6` v6.0.3, `regexp2` v1.12.0, `golang.org/x/text` v0.14.0) were added
with `go get`. `golang.org/x/text` (`message` package) became a direct import because the library's `ErrorKind`
interface requires it. `go mod tidy` was not run (another dependency was being added concurrently), so the require
block is not grouped as tidy would group it.

### Format ports

The bare library disagreed with the frontend on 28 of the 110 format rows (time and date-time offsets `+0100`, `+01`,
space separator; uuid `urn:uuid:`; duration `P1W2D`, `P1.5Y`; email `a@localhost`, quoted local part, IP literal;
uri and uri-reference with non-ASCII or spaces; uri-template; idn-email, idn-hostname, iri, iri-reference unknown to the
library; year, year-month; int32; regex). `internal/schemavalidation/keywords.go` therefore registers ports of the
ajv-formats patterns, including a Punycode encoder for `idn-hostname` and the scheme list of npm `schemes` 1.4.0 for
`iri`.

### Patterns: regexp2 in ECMAScript mode for every pattern

`github.com/dlclark/regexp2` v1.12.0 (MIT), mode `regexp2.ECMAScript`, is used for every `pattern`
(`internal/schemavalidation/regex.go`). Go `regexp` is not used.

Reason: the same pattern must mean the same as in the frontend, which runs JavaScript `RegExp` without the `u` flag
(Ajv `unicodeRegExp: false`). RE2 rejects lookarounds, backreferences, named groups, `\uXXXX` and `[^]`, and differs on
`\s`, `.` against `\r`, `\b` next to æøå, `\A`, `\z` and `\Q..\E`. RE2 first with a fallback would give two semantics
depending on the pattern, and nothing that regexp2 in ECMAScript mode rejects but RE2 accepts is valid JavaScript.

| Aspect | Behaviour |
| --- | --- |
| Input | Values are matched as UTF-16 code units. A non-BMP character in the pattern is rewritten as two `\u` escapes. `.{1,35}` counts as the browser counts. |
| Real schemas | 12 distinct patterns in 117 schemas; one needs this engine: `^((?!client).)*$` (`altinn-studio/src/test/apps/frontend-test/App/models/ServiceModel-test.schema.json`). Designer's C# generator produces `(?=(?:P)$)...` for integer types, but in the C# attribute, not in the schema. |
| Pattern no engine compiles, e.g. `([a-z]` | `Compile` does not fail. The pattern matches every value and `Warnings()` has `pattern "..." is not checked: <error>`, once per pattern (the library calls the engine twice per pattern, at the metaschema check and at compile). Ajv throws for such a schema, so the frontend is broken for it anyway. A panic inside regexp2 is treated the same way. |
| `format: "regex"` after `Compile` | Goes through a strict variant: a value that does not compile is invalid, as with `new RegExp` in the frontend. |
| ReDoS | regexp2 backtracks. `MatchTimeout` is 100 ms and a timeout counts as "no match", so the value is reported as a pattern violation (fail closed). Nothing is logged. |
| Concurrency | A compiled regexp2 is safe for concurrent use (per-match runners handed out under a mutex in regexp2's `runner.go`; race test 16 goroutines x 500 matches). |

Measured:

| Case | Result |
| --- | --- |
| `^(a+)+$` against "a...a!", no timeout | 16 chars 5 ms, 20 chars 79 ms, 24 chars 1.24 s, 26 chars 5.0 s |
| same with the timeout | 40 chars stop after about 200 ms (regexp2's timeout clock ticks every 100 ms, so a lower value buys nothing) |
| `^[0-9]{11}$` on 11 chars (arm64) | Go `regexp` 81 ns/op, 0 allocs; this engine 132 ns/op, 1 alloc; the Designer lookahead form about 260 ns/op |

Known remaining differences from JS `RegExp`, each a test row in `internal/schemavalidation/regex_test.go`:

- `.` matches U+2028 and U+2029.
- `\b` and `\B` treat Unicode letters as word characters.
- `\p{L}` is a Unicode class (in JS without `u` it is the literal text "p{L}"; .NET reads it as Go does).
- `\A`, `\z` and `\Z` are anchors, and `\e` and `\a` are control characters (letters in JS).
- `\c` without a letter fails.
- A capture inside a repeated group is kept from an earlier repetition.
- `(?i)`, atomic groups and possessive quantifiers are accepted with their .NET meaning (JS throws).

regexp2 v2 (`github.com/dlclark/regexp2/v2` v2.14.0, needs Go 1.25 or later) targets the ECMAScript spec, agreed with
Node on the whole comparison table except the syntax JS rejects, and has a backtracking stack limit. It was only run
against the table in a throwaway module (no race, timeout or benchmark test), so v1.12.0 is pinned and v2 is a
follow-up.

## 4. Choices that differ from the frontend or from .NET

### From the frontend

| # | Frontend | Here |
| --- | --- | --- |
| a | A null in a non-nullable numeric field: Ajv coerces null to 0 and reports `minimum`, `const`, `enum` on it. | null never gives an issue. |
| b | `additionalProperties` (including `altinnRowId` in rows) and the `anyOf` wrapper are shown as literal keys. | Dropped. Unknown properties are `formdata.CheckShape`'s job. |
| c | Ajv ignores `totalDigits`. | Enforced, as .NET does, so `process/next` can reject what the frontend showed as valid; the same as with .NET today. |
| d | `multipleOf`: Ajv divides in floating point (0.07 fails 0.01). | Exact. |
| e | A property name containing `/` or `~`: the frontend's field keeps `~1` and `~0`. | The field is the real name (dotted path, or JSON Pointer when the dotted syntax cannot spell it). |
| f | An uncompilable pattern is a broken schema in Ajv. | A warning; the pattern matches everything. |
| g | JavaScript `RegExp` semantics. | The remaining regexp2 differences listed in section 3. |
| h | Format-limit comparison of a time without zone uses local time in the browser. | Uses UTC. |
| i | A document whose root is not an object gets a root `type` error. | Cannot be a `formdata.Document`; no issue. |
| j | Looks the text up through its own language lookup, so an app override of `validation_errors.*` applies. | Parameterised texts come as `Description` in nb, nn or en from the request language; they do not follow an app's override, and other languages get nb. |

### From .NET

| # | .NET | Here |
| --- | --- | --- |
| a | `[Required]` for required, non-nillable value-type properties. | No issue. Left to the layout's `required` (source `Required`), as the frontend does. A complete formdata document has every schema property present as null anyway. |
| b | `Code`, `Description` and `CustomTextKey` are the English attribute message. | `Code` is the keyword; text as in section 1. |
| c | Never raises these. | Raised because the frontend raises them: `enum`, `const`, `format`, `minItems`/`maxItems`, `exclusiveMinimum`/`exclusiveMaximum`, `multipleOf`, `formatMinimum`/`formatMaximum`, `errorMessage` as text key, and restrictions .NET's metamodel drops (a `pattern` or `maxLength` on a `format: date` string, restrictions next to `allOf`). |
| d | Adds checks that are not in the schema: the type `[Range]` for `@xsdType` integer types without min and max (int: Int32 range; positiveInteger at least 1; nonNegativeInteger at least 0; negativeInteger at most -1; nonPositiveInteger at most 0; long: Int64 range) and the regexes for gMonth, gDay, time and duration XSD types. | NOT made here. |
| e | `pattern`: the whole value must match. | A pattern without `^...$` matches anywhere, as in Ajv. |
| f | Severity prefixes in messages (`*WARNING*` and so on). | Do not exist; every issue is an error. |
| g | Hand-written attributes in an edited C# model. | No counterpart. |

### Survey numbers

117 distinct data model schemas: 105 with `$schema` 2020-12, 6 draft-07, 5 unversioned, 1 without `$schema`. Keyword
occurrences: `@xsdType` 1036, `minimum` 293, `const` 287, `maximum` 99, `maxLength` 87, `minLength` 66, `format` 42,
`enum` 35, `oneOf` 31, `minItems` 19, `maxItems` 17, `pattern` 16, `multipleOf` 13, `totalDigits` 7, `@xsdNillable` 5,
`formatMinimum` 1, `errorMessage` 1. `additionalProperties`, `not`, `if` and `patternProperties` never occur.
Designer writes a nillable primitive as `"type": ["integer","null"]` and a nillable reference as
`{"$ref": ..., "@xsdNillable": true}`, not `oneOf` with null. The usual root is `properties` at the root (69) or
`oneOf: [{"$ref": "#/$defs/X"}]` (19).

## Not verified

- Rendering in a browser. The `{0}` finding is from reading the frontend source.
- Whether the frontend shows a duplicate when its own schema validation and a backend issue with source
  `DataAnnotations` hit the same field after a failed `process/next`.
- The exact .NET default messages.
- Ajv's `if` error, and draft-04 and draft-06 schemas against Ajv.
- regexp2 under `-race` when several matches time out at once.
- .NET's `[RegularExpression]` behaviour on the surveyed patterns.
- `getRootElementPath` with a real classRef. The oracle passes no data type; `WithClassRef` is covered by Go tests only.
- The HTTP layer wiring. It is not part of this package.
