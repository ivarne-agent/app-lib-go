# M2 notes: calculations

Package `altinn.studio/app-lib-go/internal/calculate`, a port of `DataModelFieldCalculator`, `CalculationConfig` and
`CalculationItem` (Altinn.App.Core, `Features/DataProcessing`, `Models/Calculation`), wired into `internal/api` for
PATCH and instantiation. .NET reference: altinn-studio `c2519eb667` (2026-12-08).

## 1. API

```go
package calculate

type Calculation struct {
	Field      string    // base field as written, such as "rows.total" or "rows[].x"
	Expression expr.Expr
}
type Config struct{ /* unexported */ }   // immutable, safe for concurrent use

func Parse(data []byte) (*Config, error)
func (c *Config) Calculations() []Calculation
func (c *Config) Run(state *layout.State, dataElementID string, log func(Event)) error

type Level uint8
const (
	LevelWarning Level = iota + 1  // a value that could not be written; the field keeps its value
	LevelError                     // an expression that failed, or a list result whose rows cannot be matched
)
func (l Level) String() string

type Event struct {
	Level   Level
	Field   string  // the resolved field of the calculation, such as rows[1].total
	Message string  // the .NET log message with its arguments filled in
	Err     error   // the evaluation error, for an expression that failed
}
func (e Event) String() string  // Message, then ": " + Err
```

Added to `internal/layout`: `func (s *State) FormData(dataElementID string) (*formdata.Document, error)`, the document
the state reads, so that writes are seen by later evaluations.

**Parse (startup).** Everything is an error; nothing is logged and skipped, because .NET has no skip path either:
`AppFilesLoader` runs `CalculationConfig.Parse` on every calculation file when it loads the app and refuses to start
on an error. Errors: invalid or empty JSON, a root that is not an object (`null`: "The calculation configuration is
null"), `calculations` missing ("missing required properties including: 'calculations'"), null or not a list
(`"calculations" must be an array`), an object (the v8 message, "Run studioctl app upgrade v9"), a null item
(`"calculations" must not contain null`), an item that is not an object or lacks `field`/`expression`, a field that is
null or blank (`"field" must be a non-empty string`) or not a string, an expression that is `null`
(`"expression" must not be null`) or does not parse. Property names match case-insensitively, the last duplicate
wins, unknown properties are ignored (System.Text.Json with `PropertyNameCaseInsensitive`). Go adds one check: a
field path that is not `name`, `name[]` or `name[n]` parts is a startup error (.NET throws when the calculation reaches
it, see 3).

**Run (each write).** Calculations run in file order; for each, `State.ResolvedKeys` expands the field against the
current data (so a later calculation sees rows an earlier one created), and each resolved field is evaluated in
`State.NewContext(rowIndices(field), id)` with argv 0 = the resolved field. Results are written as .NET writes them:

- object: each property written by these rules (`MergeObject`); `altinnRowId` only when it is a non-empty GUID in D form
  (whitespace trimmed, stored lower case) and the object is a row, else a warning;
- list containing an object: `MergeRows` (all rows by id or all by position; mixed, duplicate ids or a non-object row is
  an error and the list is left alone; in-place adds/removes when rows do not move, else the list is rewritten in the
  result order; new rows get a new id immediately, so a later calculation can copy it);
- anything else: `SetLeaf`, converted by the schema type as `ExpressionValue.TryDeserialize` does (number → string as
  .NET `double.ToString`; string → number via `expr.ParseNumber`, whitespace and exponent allowed, comma not;
  number/string → boolean via `BoolLoose` (1, 0, "1", "0", "true", "false"); boolean → string; number fields take the
  shortest round-trip text, integer fields only whole numbers; lists item by item; null clears, except an item of a
  non-nullable number/boolean list). No schema or a `KindAny` node: written as is.

Logged as `Event`, field unchanged: evaluation error (LevelError, "Error while evaluating calculation for field X",
with `Err`), row-list problems (LevelError, .NET texts), conversion/unknown field ("Could not set calculated value for
field X in data element Y. The field does not exist ...") and list-of-objects into a non-list ("... the rows of the
field cannot be set to objects") (LevelWarning). Returned error: only form data that cannot be read (as .NET, where
`GetFormDataWrapper` throws).

### `internal/api`

- `validators`/`newValidators` became `formLogic`/`newFormLogic` (new file `formlogic.go`, field `Server.logic`); it
  also parses `models/<dataType>.calculation.json` of every form data type, error prefixed with the file name, so a bad
  file stops startup.
- `calculation.go`, `runCalculations`: every data element in `in.Data` whose type is form data, bound to the current
  task and has a calculation file, in instance order, skipping elements in `outcome.Removed`; one `layout.State` over
  the request's loader (the task's layout model, as `GetLayoutEvaluatorState`). A document outside the tracked changes
  and `outcome.Changed` that the calculations change is appended to `outcome.Changed` with a clone taken before as
  `Previous`, so `saveWork` writes it and PATCH returns it in `newDataModels`. Events are logged with slog at Warn/Error
  with instance, data element, file and field.
- PATCH sequence: apply patches + CheckShape → `DataWritten` hooks → **calculations** → save → validation → response.
  .NET: patch → `IDataProcessor.ProcessDataWrite` → app `IDataWriteProcessor`s → `DataModelFieldCalculatorProcessor`
  (registered by `AddAltinnAppServices`, after the app's own in the template's `Program.cs`) → abandon check → save
  (row ids initialised) → incremental validation. Same position.
- Instantiation sequence: auto-create elements → `Instantiated` hooks → **calculations** (only when something was
  auto-created) → save. .NET `CommonTaskInitialization`: create model → prefill → `IInstantiationProcessor.DataCreation`
  → `AddFormDataElement` → `DataModelFieldCalculator.Calculate(..., new DataElementChanges(created))` when
  `created.Count > 0`. Same position; elements a hook adds are not calculated in either.
- Tests: `internal/api/calculation_test.go` (`TestCalculationsAtInstantiation`, `TestPatchCalculations`: field from the
  patched one, reads what a hook wrote, every row, a failed conversion is logged and keeps the value, another element of
  the task is calculated, saved and returned, and once stable is not written again; `TestBrokenCalculationFileStopsStartup`).
  `platformOpts.log` added to capture the app log.

### Example app

`examples/form-app/App/models/skjema.calculation.json`: `initialer` = upper case of the first letter of `navn` and of
`etternavn`; new string `initialer` in the schema, a read-only Input with title and description in `Side1.json`, nb/en
texts. The hooks write `antallTotalt`, `fulltNavn` and `eier`, so nothing collides. The fixture-app drift test reason
names the new field. Checked by loading the example app through `api.New` and running the calculation (gives "ON",
"", "Å"); not run in a browser.

## 2. Shared calculation tests

`internal/sharedtests/calculation_test.go`, `TestSharedCalculations`, runs every `*.json` under
`testdata/expression-tests/calculation/` recursively (except `model.schema.json`) as `SharedCalculationTests` does:
instance `1337/fa0678ad-...` of `org/app` in `Task_1`, `dataModel` as element `30844cc0-...` of type `default`, every
data type schema-backed with `formdata.ParseSchema` of `model.schema.json`, no layouts, each config parsed from
`{"calculations": ...}` (a parse error is the failure of the case), `Run` per element with a config in instance order,
`InitializeRowIDs`, then the .NET `Compare` (missing expected property must be null; numbers by value; `<new>`,
`<new:label>`), `expectsFailureBackend ?? expectsFailure` as substring, errors/warnings with `AssertLogs` rules. Every
file is run by construction; skip entries that name no file or case fail the test; fixture files are read with
unknown fields disallowed.

```
folder     files disabled  folder   map    run  passed  failed  skipped
dataTypes      3        0       0     0      3       3       0        0
errors         3        0       0     0      3       3       0        0
lists         19        0       0     0     33      33       0        0
null           6        0       0     1     13      13       0        1
objects        8        0       0     0      8       8       0        0
order          7        0       0     0      7       7       0        0
scalars        7        0       0     0     28      28       0        0
targets        7        0       0     0     11      11       0        0
total         60        0       0     1    106     106       0        1
```

60 fixture files (61 with the schema), 107 cases: 106 passed, 1 skipped, 0 failed. No `disabledBackend` case exists.

Skipped (`skipCalculations`): `null/null-into-value-type.json` — the C# test model has non-nullable value types in
`valueTypes` (`decimal`, `int`, `bool`, and `numberDefaultFive` with initialiser 5); .NET sets the C# default and warns
when a calculation gives null. The Go document follows the JSON Schema, does not read `required` (what marks a value
type in a Studio schema) and has no initialisers, so it stores null and logs nothing.

Unit tests in `internal/calculate` (table tests for parse errors and run behaviour: no schema, `KindAny`, number ranges,
plain-notation numbers, evaluation error events, row id on a row vs a plain object, list into non-list, lenient current
ids, strict documents, row-relative reads) and `FuzzRun` (30 s, about 2.5 million executions, no panic).

## 3. Differences from .NET, suspected .NET bugs, not verified

Differences:

- Null into a required (non-nullable C#) number/boolean stores null, no warning, no C# default (the skipped test).
- Integer fields accept any whole number in the int64 range; .NET refuses what does not fit the C# type (`int` vs
  `long`), which the schema does not say.
- Number fields: `DoubleToDecimal` rounds to 28 decimals, so `1e-30` becomes `0.0000000000000000000000000000` in .NET
  (checked with .NET 10); Go stores `0.000…1` exactly. Beyond ±79228162514264337593543950335 both refuse.
- A malformed field path is a startup error; .NET accepts the file and throws from `GetResolvedKeys` on every write
  that reaches it (PATCH 500).
- `IDataElementAccessChecker.CanRead` (`actionRequiredToRead`) is not checked; the runtime has no such check yet
  (validation does not check it either). The telemetry span `DataModelFieldCalculator.Calculate` is not ported.
- Without a schema, fields are resolved from the data (`ResolvedKeys`), so a field missing from the data is not
  calculated; .NET always has a typed model. Runtime documents always have a schema when the data type has one.
- Writes through formdata: a moved list is rewritten from the stored JSON (nothing is lost); .NET re-serialises the C#
  rows and loses `[JsonIgnore]` properties.
- Only PATCH and instantiation are wired, the only write endpoints the Go runtime has. .NET also calculates on PUT,
  POST (create element) and DELETE of data elements, at multipart instantiation and at later task starts
  (`CommonTaskInitialization`).

Suspected .NET bugs or oddities, mirrored (not added to `docs/dotnet-oddities.md` because the task keeps me out of
`docs/` except this file):

- `DataModelFieldCalculator.RunCalculation` catches every exception from evaluation, including a Storage failure
  while reading another data element for `["dataModel", x, "otherType"]`; the calculation is skipped with an error log
  and the write is saved without it. No shared test.
- Every form data element of the task with a calculation file is loaded and calculated on every PATCH, also when the
  patch did not touch it.
- `CalculationConfig.HasCalculationsObject` checks the first property named `calculations` (any case), deserialisation
  uses the last, so `{"calculations":{},"Calculations":[...]}` is rejected as v8. Unit-tested in Go; no shared test.
- `GetRowId` (result rows) uses `Guid.TryParseExact(..., "D")` (trims whitespace, checked with .NET 10), while
  `GetCurrentRowId` uses lenient `Guid.TryParse` (braces, 32 digits). Mirrored.
- Elements an `IInstantiationProcessor.DataCreation` or an app data write processor adds are not calculated: they are
  neither on `Instance.Data` nor in the changes passed to `Calculate`.
- In `MergeRows`, a failing `AddRow` after earlier adds succeeded leaves those rows ("stop before the rows beyond the
  result are removed"); a partial list. Only reachable in theory, since adds to one list fail alike.
- Whether the calculator runs after the app's `IDataWriteProcessor`s depends on registration order
  (`RegisterCustomAppServices` before `AddAltinnAppServices` in the template).
- Object keys are joined into paths, so a key with `.` or `[` writes somewhere else (`["object","a.b",1]` into `object`
  writes `object.a.b`). Mirrored.

Not verified:

- The .NET shared calculation tests were not run here; the .NET behaviour is from reading the source and the
  fixtures' own claims. Only the Guid parsing and decimal rounding were checked with a .NET 10 console.
- Nothing against the frontend, the real localtest stack or the running example app; the handler tests use the
  Storage fake.
- `.NET` for an object key that is `""` (Go logs a warning for the unparsable path `object.`; the .NET wrapper may throw).
- `KindAny` (`oneOf`) targets, recursive schemas, and strict mode (`APP_STRICT_FORMDATA`) against real apps (only a
  unit test).
- Log text for warnings uses the .NET templates with values filled in; .NET's structured properties are not reproduced.
