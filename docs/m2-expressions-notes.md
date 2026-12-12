# M2 notes: expressions and layout model (first half)

Packages `altinn.studio/app-lib-go/internal/expr`, `internal/expr/datefmt`, `internal/layout` and the test runner
`internal/sharedtests`. They port the layout expression engine and the layout model of Altinn.App.Core (`Models/Layout`,
`ComponentContext`, `LayoutEvaluatorState`, `LayoutEvaluator`, `ExpressionValue`, `UnicodeDateTimeTokenConverter`).
This file records what was built, where Go differs from .NET on purpose, and what is not verified.

## 1. Packages and exported API

Signatures below are the ones `go doc` prints.

### `internal/expr`

Parsing, values and evaluation. No dependency on layouts or storage: everything an expression reads from outside comes
through `Source`. All functions of the .NET `ExpressionFunction` enum are implemented.

```go
// Expr: a literal or a call. The zero Expr is the literal Undefined.
func Parse(data []byte) (Expr, error)                  // *SyntaxError: object, empty array, array not starting with a string
func Literal(v Value) Expr
func Call(function string, args ...Expr) Expr          // name checked when evaluated, as .NET
func (e Expr) Function() string                        // "" for a literal
func (e Expr) Args() []Expr
func (e Expr) IsLiteral() bool; IsLiteralString() bool
func (e Expr) Value() Value                            // Undefined for a call
func (e Expr) String() string; MarshalJSON() ([]byte, error)
func (e *Expr) UnmarshalJSON([]byte) error

// Value: JSON value with the coercions of ExpressionValue. Numbers are float64. Object/array kept as compact JSON.
type Kind uint8   // KindUndefined, KindNull, KindBool, KindString, KindNumber, KindObject, KindArray
var Undefined, Null, True, False Value
func Bool(b bool) Value; Number(n float64) Value; String(s string) Value
func FromJSON(data []byte) (Value, error)
func (v Value) Kind() Kind; KindName() string; IsNull() bool          // IsNull: Null or Undefined
func (v Value) AsBool() (value, ok bool); AsNumber() (float64, bool); AsString() (string, bool)
func (v Value) BoolLoose() (value, ok bool)                           // .NET ToBoolLoose
func (v Value) EqualsString() (text string, ok bool)                  // .NET ToStringForEquals; ok=false for null
func (v Value) Text() (text string, ok bool)                          // .NET ToStringForText; ok=false for Null
func (v Value) JSON() string; String() string; MarshalJSON() ([]byte, error)
func (v *Value) UnmarshalJSON([]byte) error
func ParseNumber(s string) (float64, bool)    // trims whitespace; no thousands separator, no decimal comma
func FormatNumber(f float64) string           // .NET double.ToString, invariant culture

// Evaluation
func Evaluate(e Expr, src Source, positional []Value) (Value, error)  // positional: the values of argv; nil = none
type Source interface {
	DataModel(field, dataType string) (Value, error)        // dataType "" = data element of the context; nothing = Null
	Component(id string) (Value, error)                     // simpleBinding of the closest component; hidden = Null
	CountDataElements(dataType string) int
	InstanceContext(key string) (string, error)
	FrontendSetting(key string) (value string, ok bool)
	Text(key string) (string, error)
	Language() string
	GatewayAction() (action string, ok bool)
	TimeZone() *time.Location                               // nil keeps the offset of the timestamp
}
type Error struct{ Message string }        // evaluation type error: wrong argument type or count, unknown function, overflow
type SyntaxError struct{ Message string }  // error of Parse
```

`Evaluate` checks the arguments that must be literals first (the data type of `dataModel`, the `else` of `if`, the
operator of `compare`), then evaluates every argument (`and`, `or` and `if` do not short-circuit), then runs the
function. An error returned by a `Source` method ends the evaluation and is returned unchanged, not wrapped in `*Error`.
Error messages are the .NET ones because the shared tests match on them.

### `internal/expr/datefmt`

```go
func Parse(s string) (t time.Time, hasZone bool, err error)  // ISO 8601 subset .NET accepts; no offset = UTC wall clock
func Format(t time.Time, pattern, language string) string    // LDML pattern; "" = default of the language
type ParseError struct {
	Input string
	Recognized bool   // right shape, not a valid date or time
}
```

Only the standard library. Month, weekday and era names are built-in tables for nb (and no), nn and en.

### `internal/layout`

Layout sets, components, contexts and the hidden/required state. `State` implements `expr.Source` for a context.

```go
// Parsing
type Page struct{ Name string; JSON []byte }                          // Name without ".json"
func ParseLayoutSet(name, defaultDataType string, pages []Page) (*LayoutSet, error)
func NewModel(sets []*LayoutSet, defaultSet string) (*Model, error)   // "" = the first set
func (s *LayoutSet) Name() string; DefaultDataType() string; Page(name string) (*Component, bool); Pages() []*Component
func (m *Model) DefaultSet() *LayoutSet; DefaultDataType() string; Set(name string) (*LayoutSet, bool); Sets() []*LayoutSet

// Bindings and texts
type Binding struct{ Field string; DataType string }                  // DataType "" = data element of the context
type NamedBinding struct{ Name string; Binding Binding }
type NamedExpr struct{ Name string; Expr expr.Expr }
type DataReference struct{ DataElementID, Field string }              // all row indexes written out
type DataType struct{ ID string; MaxCount int; HasAppLogic bool }
type TextResource struct{ ID, Value string; Variables []TextVariable }
type TextVariable struct{ Key, DataSource string; DefaultValue *string }

// What the HTTP layer and tests supply
type Data interface {
	Instance() *instance.Instance
	FormData(dataElementID string) (*formdata.Document, error)
	DataType(id string) (DataType, bool)
	TextResources(language string) ([]TextResource, error)       // nil when the language has none
	FrontendSettings() map[string]string
	Language() string                                            // "" = "nb"
	GatewayAction() string                                       // "" = none
	TimeZone() *time.Location                                    // may be nil
}

// State: one per request or task step; contexts, hidden states and form data are read once and kept. Not concurrent.
func NewState(model *Model, data Data) *State                        // model may be nil (task without layouts)
func (s *State) Contexts() ([]*Context, error)                       // page contexts of the default set
func (s *State) AllContexts() ([]*Context, error)                    // depth first, pages and rows included
func (s *State) FindContext(componentID string, rowIndices []int, dataElementID string) (*Context, error)
func (s *State) NewContext(rowIndices []int, dataElementID string) *Context    // no component; for gateway conditions
func (s *State) DefaultDataElementID() (string, bool)
func (s *State) Evaluate(e expr.Expr, c *Context, positional []expr.Value) (expr.Value, error)
func (s *State) ResolveBinding(b Binding, c *Context) (DataReference, error)
func (s *State) ModelData(b Binding, c *Context) (expr.Value, error)
func (s *State) HiddenFieldsForRemoval(evaluateRemoveWhenHidden bool) ([]DataReference, error)
func (s *State) RemoveHiddenData(opt formdata.RowRemoval, evaluateRemoveWhenHidden bool) error
func (s *State) Translate(key string, c *Context) (string, error)
func (s *State) DataReferences(c *Context) ([]DataReference, error)
func (s *State) Data() Data; Model() *Model

// Context: a component in one place (row indexes of the groups around it, default data element)
func (c *Context) Hidden() (bool, error)                             // own expression evaluated once; parent hidden = hidden
func (c *Context) HiddenForRemoval(evaluateRemoveWhenHidden bool) (bool, error)
func (c *Context) Required() (bool, error)                           // evaluated each time
func (c *Context) ReadOnly() (bool, error)
func (c *Context) Evaluate(e expr.Expr, positional []expr.Value) (expr.Value, error)
func (c *Context) Component() *Component                             // nil for a context from NewContext
func (c *Context) RowIndices() []int                                 // outermost first; nil outside groups
func (c *Context) DataElementID() string
func (c *Context) Parent() *Context; Children() []*Context; Descendants() []*Context
func (c *Context) String() string

// Component: immutable, shared by all its contexts
func (c *Component) ID() string; Type() string; Kind() Kind; PageID() string; LayoutSetID() string
func (c *Component) IsRow() bool; MaxCount() int; SubformLayoutSet() string
func (c *Component) Binding(name string) (Binding, bool); Bindings() []NamedBinding; GroupBinding() (Binding, bool)
func (c *Component) TextResourceBinding(name string) (expr.Expr, bool); TextResourceBindings() []NamedExpr
func (c *Component) Hidden() expr.Expr; HiddenRow() expr.Expr; ReadOnly() expr.Expr; Required() expr.Expr
func (c *Component) RemoveWhenHidden() expr.Expr                     // true when not set
func (c *Component) ChildIDs() []string; Components() []*Component

// Kind: KindUnknown (Input, Paragraph ...), KindPage, KindGroup (non-repeating group, accordion),
// KindRepeatingGroup, KindRepeatingGroupRow ("<id>__group_row"), KindGrid, KindTabs, KindCards, KindLikert, KindMap,
// KindOptions (checkboxes, radiobuttons, dropdown, multipleselect), KindOptionsRow ("<id>_row"), KindSubform
func (k Kind) String() string

func SortForRemoval(refs []DataReference) []DataReference   // data element id descending, then field descending, numbers by value
```

Rows of repeating groups and of options components backed by a group have contexts of their own. `Hidden` of a row is
also true when the row is null in the data. `RemoveHiddenData` removes later rows before earlier ones; the contexts of
the `State` are not updated afterwards, so use a new `State` to evaluate the changed data.

What the next step calls:

- Parse a layout set: `ParseLayoutSet` for each ui folder, then `NewModel`.
- Evaluator state: `NewState(model, data)`.
- Enumerate contexts: `State.AllContexts` (`Contexts` for the pages only).
- Is a component hidden: `Context.Hidden`.
- Evaluate in a context: `State.Evaluate(e, c, positional)`. A nil context is no rows on the default data element.
- Binding to an indexed path: `State.ResolveBinding`.

### `internal/sharedtests`

The runner of the shared expression tests in `testdata/expression-tests`:

- `TestSharedFunctions`: every file in `functions/` (also `TestSharedFunctionFolders`, see section 2).
- `TestSharedFunctionFolders`: every function folder is either run or on a skip list.
- `TestSharedInvalid`: `invalid/`, expressions or layouts that must fail with a given message.
- `TestSharedContextLists`: `context-lists/`, the context tree generated from a layout and data (uses `internal/layout`).

Run with the per-folder summary: `go test -v -run TestShared ./internal/sharedtests/`. Each test logs a table at the end.

### Dependency

`github.com/jmespath/go-jmespath v0.4.0`, added with `go get`. `go.mod` marks it `// indirect` because `go mod tidy` was
not run; the next tidy moves it.

## 2. Shared test results

Test data: `testdata/expression-tests`, an unchanged copy of the shared tests of altinn-studio (see its `SOURCE.md`).
Last run of `go test -count=1 -v -run TestShared ./internal/sharedtests/`:

| Suite | Files | Run | Passed | Failed | Skipped |
| --- | ---: | ---: | ---: | ---: | ---: |
| functions | 722 | 937 | 937 | 0 | 106 cases (10 files disabled with `disabledBackend`, 58 files in skipped folders) |
| invalid | 11 | 11 | 11 | 0 | 0 |
| context-lists | 19 | 19 | 19 | 0 | 0 |

Per folder, functions (`disabled` = files with `disabledBackend`, `folder` = files in a skipped folder, `skipped` in
cases):

```
folder                     files disabled  folder   map    run  passed  failed  skipped
_experimentalSelectAndMap      3        0       3     0      0       0       0        3
and                           17        0       0     0     17      17       0        0
argv                           5        0       0     0      5       5       0        0
authContext                    5        0       5     0      0       0       0        5
average                        2        0       0     0     28      28       0        0
commaContains                  6        0       0     0      6       6       0        0
compare-equals                 3        0       0     0      3       3       0        0
compare-error                  7        0       0     0      7       7       0        0
compare-greaterThan            2        0       0     0      2       2       0        0
compare-isAfter                2        0       0     0      2       2       0        0
compare-isAfterEq              1        0       0     0      1       1       0        0
compare-isBefore               5        0       0     0      5       5       0        0
compare-isBeforeEq             1        0       0     0      1       1       0        0
compare-isSameDay              5        0       0     0     12      12       0        0
component                     31        1       0     0     39      39       0        1
concat                         7        0       0     0      7       7       0        0
contains                       9        0       0     0      9       9       0        0
count                          3        0       0     0     19      19       0        0
countDataElements              3        0       0     0      3       3       0        0
dataModel                     17        0       0     0     30      30       0        0
dataModelMultiple              5        0       0     0      5       5       0        0
displayValue                  30        0      30     0      0       0       0       30
divide                         1        0       0     0     37      37       0        0
endsWith                       8        0       0     0      8       8       0        0
equals                        36        0       0     0     36      36       0        0
externalApi                    5        0       5     0      0       0       0        5
formatDate                   135        0       0     0    139     139       0        0
formatNumber                   6        6       0     0      0       0       0       37
frontendSettings               5        0       0     0      5       5       0        0
gatewayAction                  1        1       0     0      0       0       0        2
greaterThan                   47        0       0     0     47      47       0        0
greaterThanEq                 39        0       0     0     39      39       0        0
if                            16        0       0     0     16      16       0        0
instanceContext               13        2       0     0     11      11       0        2
jmespath                       2        0       0     0     21      21       0        0
language                       2        0       0     0      2       2       0        0
lessThan                      39        0       0     0     39      39       0        0
lessThanEq                    39        0       0     0     39      39       0        0
linkToComponent                3        0       3     0      0       0       0        3
linkToPage                     5        0       5     0      0       0       0        5
list                           1        0       0     0      7       7       0        0
lowerCase                      5        0       0     0      5       5       0        0
lowerCaseFirst                 3        0       0     0      3       3       0        0
minus                          1        0       0     0     35      35       0        0
multiply                       1        0       0     0     36      36       0        0
not                            9        0       0     0     17      17       0        0
notContains                    7        0       0     0      7       7       0        0
notEquals                     24        0       0     0     24      24       0        0
object                         1        0       0     0      7       7       0        0
optionLabel                    3        0       3     0      0       0       0        9
or                            13        0       0     0     13      13       0        0
plus                           2        0       0     0     40      40       0        0
round                         12        0       0     0     12      12       0        0
startsWith                    10        0       0     0     10      10       0        0
stringIndexOf                  7        0       0     0      7       7       0        0
stringLength                   7        0       0     0      7       7       0        0
stringReplace                  5        0       0     0      5       5       0        0
stringSlice                   11        0       0     0     11      11       0        0
sum                            4        0       0     0     30      30       0        0
text                          10        0       0     0     10      10       0        0
unknown                        3        0       0     0      3       3       0        0
upperCase                      5        0       0     0      5       5       0        0
upperCaseFirst                 3        0       0     0      3       3       0        0
value                          4        0       4     0      0       0       0        4
total                        722       10      58     0    937     937       0      106
```

invalid: 11 files, 11 run, 11 passed. context-lists: groups 4, nonRepeatingGroups 9, recursiveGroups 4, simple 2; 19 run,
19 passed.

### Skip list

- Folders "not yet implemented in the .NET backend", skipped as .NET `TestFunctions` does: `authContext`, `externalApi`,
  `value`.
- Frontend-only folders, skipped as .NET does: `_experimentalSelectAndMap`, `displayValue`, `linkToComponent`,
  `linkToPage`, `optionLabel`.
- Files with `disabledBackend: true` (the .NET runner skips them too): all 6 files of `formatNumber` (the backend has no
  formatNumber function), `gatewayAction/frontend-unavailable.json` (checks the frontend stub),
  `instanceContext/instanceOwnerNamePerson.json`, `instanceContext/instanceOwnerNameOrg.json` and
  `component/hidden-by-child-visibility-callback.json`.
- The per-file and per-case skip map (`skipFiles`) is empty: no shared test is skipped because the Go implementation
  cannot pass it.
- `TestSharedFunctionFolders` fails when a folder under `functions/` with a backend-enabled file is neither in the run
  list nor in the skip lists, like .NET `Ensure_tests_For_All_Folders`.

### How a file is interpreted (mirrors the .NET runners)

- `expectsFailureBackend` replaces `expectsFailure`.
- A failure is a case-insensitive wildcard substring match (FluentAssertions `WithMessage`), anchored at the start for
  `invalid/`. A parse error must equal `expectsFailure` exactly.
- Numbers compare as float64; objects and arrays compare with property order.
- The runner runs the file-level expression and all `testCases` for every folder. .NET runs only `testCases` for plus,
  minus, multiply, divide, list and object.

### Runs outside the runner

- `internal/expr` runs the 501 files (752 cases) that need no layout or data directly (`TestSharedPureFunctions`).
- `internal/expr/datefmt` runs the 135 formatDate files (139 cases, 4 skipped there because the evaluator handles null
  and non-string arguments before parsing).
- `internal/layout` runs the 19 context-lists files.

## 3. Deliberate differences from .NET, .NET behaviour that looks like a bug, and what the tests do not cover

### Numbers and arithmetic

Checked against a .NET 11 runtime on about 26,000 operand pairs, no mismatch.

- `FormatNumber` follows .NET `double.ToString`: the shortest digits that read back to the same number, in plain
  notation when the decimal exponent is from -4 to 16, otherwise `1.5E+17` or `1E-05`. So `1e-5` gives `1E-05`, `1e16`
  gives `10000000000000000` and `1e17` gives `1E+17`.
- `round` is .NET `ToString("N<precision>")`: thousands separators, and on .NET 11 exact ties round to even (`2.5` gives
  "2", `0.125` with 2 gives "0.12"); `-0.001` gives "-0.00". A negative precision gives the literal "N-5" as .NET does.
  A precision above 10,000 is an error in Go (own limit).
- plus, minus, multiply, divide, sum and average use .NET decimal semantics (28-29 digits, the overflow and
  divide-by-zero messages), including the sign of zero: `["plus", -5, 5]` is -0, so `["equals", ["plus", -5, 5], 0]` is
  false in .NET and in Go. This looks like a .NET bug; it is mirrored.

### Strings

- contains, notContains, startsWith, endsWith, stringIndexOf, stringReplace and commaContains compare ordinally. .NET
  uses invariant-culture comparison (combining characters equal their precomposed form, soft hyphen and NUL are
  ignored). Deliberate difference.
- Lengths and indexes are UTF-16 code units as in .NET; a slice that splits a surrogate pair gives U+FFFD.
- Upper and lower casing is Go's, with İ (U+0130) and ı (U+0131) special-cased to match .NET invariant casing (compared
  for every code point).
- "true", "false" and "null" in `equals` fold ASCII case only, as .NET OrdinalIgnoreCase.
- An object or array as text (concat, equals) is its compact JSON without escaping non-ASCII; .NET escapes non-ASCII
  there. The quoted values in error messages likewise.

### Parsing

- .NET `Enum.TryParse` accepts numeric function names (`"1"` is dataModel) and comma-separated names; in Go these are
  unknown functions. A .NET bug, not copied.
- `gatewayAction` and `language` ignore any arguments (as .NET).
- `stringSlice` with end before start fails with the .NET ArgumentOutOfRange message.

### Dates (`datefmt`)

- No ICU. Month, weekday and era names are hand-written tables for nb, nn and en; any other language gets the invariant
  English names where .NET would use ICU. Only the entries the shared tests exercise are confirmed (all nb full weekday
  names, "mar", "mars", "lør", "lau", "laurdag", en Mar, March, Sat, Saturday, and the eras); the rest are CLDR from
  memory.
- Deliberate difference: single-letter `H`, `m` and `s` give "0" at zero, where .NET `TrimStart('0')` gives an empty
  string (a .NET bug).
- .NET quirks kept: `a` treats 12:00-12:59 as AM (`Hour <= 12`); there is no quoting syntax in patterns (an `a` inside
  quoted text is formatted); `uuu` maps to `yyy`; unknown token runs are copied literally; `SS` and `SSS` truncate.
- Parse: the .NET verification regex, then the range checks .NET applies (month, day, hour 24, second 60, offset beyond
  ±14:00, year 0000, instant outside 0001..9999). Fractions are rounded half-even to 100 ns as .NET does; one trailing
  "\n" is accepted as .NET does. A timestamp without offset is UTC wall clock; .NET uses the machine's local zone, which
  only matters for comparisons across DST.

### jmespath

- Uses go-jmespath; .NET uses DevLab JmesPath. Objects returned unchanged from the data keep the property order of the
  data (as .NET); an object the query builds (multiselect hash, merge) is written with sorted property names, where
  .NET keeps query order. The error text inside `Jmespath error: "..."` differs. Compliance differences between the two
  libraries are not examined beyond the shared tests.

### Layout

- Built-in text resources (`BuiltInTextResources`) are not ported. `appName` falls back to `ServiceName`, then to the
  app part of the instance's appId (the title in the application metadata is not reachable through `Data`).
- Cycles give an error where .NET overflows the stack: mutually dependent hidden expressions, `text` variables nested
  more than 32 levels, a subform showing its own layout set.
- A read that addresses nothing (a list without index, an index beyond the list, a property under a scalar) is null as in
  .NET. An unparsable path (`a..b`) or a path outside the schema of a strict document is an error where .NET gives null.
- A group binding that is not a list counts as 0 rows; .NET counts the characters of a string (looks like a .NET bug).
- An empty `appId`, `instanceId` and party id are errors (.NET only fails on null). A text resource whose value is JSON
  null reads as ""; .NET returns the key.
- Layout parse errors keep the .NET text but are prefixed with layout set, page and component.
- `SortForRemoval` orders ordinally with numbers by value; .NET uses invariant-culture numeric ordering.
- .NET dead code noticed: the "claimed twice" branch in `ReferenceComponent.ClaimChildren` and the final "Data element
  with type X not found on instance" throw in `GetFormDataWrapper` cannot be reached.
- Go `regexp` has no lookaheads. Nothing in the expression engine or layout model needs a user-supplied regex (the only
  patterns are the fixed number and date patterns), so this is untouched here. It becomes relevant for schema `pattern`
  validation.

### Not covered by the shared tests

Covered only by unit tests in the packages, or not at all: subforms, Map, Likert, options backed by a group, hidden-data
removal, several layout sets, -0, decimal overflow, round precision outside 0-2, time zone conversion in formatDate other
than UTC, culture-sensitive comparison, jmespath beyond simple queries.

## 4. Not verified

- Nothing was run against a real app, the HTTP layer, or schema-backed strict documents. The `validation/` and
  `calculation/` shared tests are a later step.
- Date name tables beyond the tested entries; .NET behaviour for cultures other than nb, nn and en. The date fraction
  rounding and range checks rest on reading the .NET source, not on a run.
- The order of `HiddenFieldsForRemoval` against .NET `HashSet` order (Go keeps first-found order).
- Exact .NET messages for deeply malformed grid, tabs and cards JSON.
- jmespath library differences beyond the shared tests.
- Fuzzing: the `datefmt` fuzz targets ran 20 s each without findings; `go test -fuzz` for `internal/expr` stalled in the
  VM after about a million executions (no panic found up to there).
- The .NET comparison of arithmetic and casing used the .NET 11 runtime in the sandbox; older target frameworks may
  differ (for example `round` ties).
