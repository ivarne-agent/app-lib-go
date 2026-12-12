# M2 notes: the Required and Expression validators

Package `altinn.studio/app-lib-go/internal/validate`, a port of `LayoutEvaluator.RunLayoutValidationsForRequired` with
`BuiltInValidationIssues.Required` (source `Required`) and of `ExpressionValidator` (source `Expression`) from
Altinn.App.Core. Both are pure functions over a `*layout.State`: no HTTP, no Storage, no logging.

## 1. API

```go
package validate

const (
	SourceRequired   = "Required"
	SourceExpression = "Expression"
)
const (
	RequiredCode    = "required"
	RequiredTextKey = "validation_errors.required"
)

func Required(state *layout.State) ([]validation.Issue, error)

type ExpressionRule struct {
	Condition expr.Expr
	Message   expr.Expr
	Severity  validation.Severity
}
type FieldRules struct {
	Field string          // base field as written, such as "form.people.name"
	Rules []ExpressionRule
}
type ExpressionConfig struct{ /* unexported */ }   // immutable, safe for concurrent use

func ParseExpressionConfig(data []byte) (*ExpressionConfig, error)
func (c *ExpressionConfig) Fields() []FieldRules
func (c *ExpressionConfig) Skipped() []string
func (c *ExpressionConfig) Validate(state *layout.State, dataElementID string) ([]validation.Issue, error)
```

Issues come back without `Source`; the runtime sets `SourceRequired` or `SourceExpression`, as the .NET validation
service does with `ValidationSource`. Running Expression once per data element of a type that has a
`validation.json` (the task loop, `ShouldRunForTask` and `IDataElementAccessChecker.CanRead` of .NET) is the caller's job.

Parsing (`ParseExpressionConfig`): built once at startup from the file bytes. The bytes must be strict JSON (the
`appfiles` loader already strips comments and trailing commas). Empty bytes are an empty config. The split follows
.NET:

- What .NET logs with `LogError` and skips (a reference to a definition that does not exist, comes later in the file or
  was itself skipped; a rule without `message` or `condition`; a `null` rule or definition) is skipped and the .NET log
  messages, in order, are returned by `Skipped()`. The caller should log them.
- What makes .NET throw (JSON that cannot be read, a root, `definitions`, `validations` or rule of the wrong JSON type,
  an expression that does not parse, a severity other than `error`, `warning`, `info`, `success`, a non-string `ref`) is
  an error from `ParseExpressionConfig`. .NET parses the file on every validation run and throws there; the Go caller
  can fail at startup instead.

Added to `internal/layout`:

```go
func (s *State) ResolvedKeys(ref DataReference) ([]DataReference, error)  // .NET GetResolvedKeys
```

It expands a base field to every indexed field in the data: lists in the middle of the path over their non-null rows,
a list at the end is the list itself, `a[]` gives every row, `a[2]` the one row; a property not in the model gives
nothing. Whether a property exists and is a list comes from the schema of the document; without a schema (or under a
`KindAny` node) from the data. Tests in `internal/layout/resolvedkeys_test.go`.

Nothing was added to `validation`: `validation.Issue` already has every property .NET puts on the wire for these two
issues (`severity`, `dataElementId`, `field`, `componentId`, `rowIndexes`, `code`, `description`, `source`,
`customTextKey`, `customTextParameters`). The one property it lacks, the obsolete `customTextParams` list, is null for
both validators and so not written (`JsonIgnoreCondition.WhenWritingNull` on `ValidationIssueWithSource`).

## 2. Shared validation tests

`internal/sharedtests/validation_test.go`, `TestSharedValidation`, runs `testdata/expression-tests/validation/` as
`ExpressionValidatorTests.RunExpressionValidationTestsForShared` does: the layouts as the set "layout" of data type
"default", `formData` as the one data element, `textResources` as nb, instance `1337/fa0678ad-...` of `org/app`; the
issues must equal `expects` by (message = customTextKey, severity, field) in any order (FluentAssertions
`BeEquivalentTo`). `componentId`/`componentIdFrontend` of the expectations are frontend-only and not compared, as in
.NET. Skip list `skipValidationFiles`: empty; `disabledBackend` files are skipped without an entry, as
`FileNamesInFolderDataAttribute` does.

```
folder      files disabled  folder   map    run  passed  failed  skipped
validation     11        1       0     0     10      10       0        1
```

Passed (10): component-lookup-hidden, ignore-value-null, many-errors-direct, many-errors, nested-repeating, override,
repeating-direct, repeating, single-field-equals, warning. Skipped (1): value-function.json, `disabledBackend: true`
(the `value` function is not implemented in the .NET backend either).

Also run: `TestDotnetValidationBackend`, the 6 backend-only files of .NET
(`Features/Validators/expression-validation-tests/backend`, copied unchanged to
`internal/sharedtests/testdata/dotnet-validation-backend` with a `SOURCE.md`): hidden-field, hidden-page,
nested-repeating-hidden-row, nested-repeating-hidden, repeating-hidden-row, repeating-hidden. 6 run, 6 passed.

Unit tests in `internal/validate`: Required (hidden component, hidden group, hidden page, repeating group rows with
`hiddenRow` and a nested group with a `required` expression, whitespace and NBSP strings, 0/false/{} not empty, missing
field, empty list, several bindings of an Address, children before parent, title text resource with a variable, title
expression gives no componentTitle, the full JSON, no model, errors); Expression parsing (references, overrides,
severities, the skip messages, null properties, case-sensitive names, duplicate properties, a field listed twice, every
error class) and validation (argv, hidden field and prefix, null/missing value, rows and hidden rows, null and number
messages, non-boolean condition, evaluation errors, no layouts as `ValidateFormData_TaskWithoutLayouts_ValidatesAllFields`,
the JSON).

## 3. Wire shape

As `ValidationIssueWithSource`, from a component `name` with `"title": "name.title"` in a repeating group bound to
`people`, on page `Side1` (text "Første side") of layout set `form`.

Required, .NET:

```json
{"severity":1,"dataElementId":"0f1e...","field":"people[0].name","componentId":"name","rowIndexes":[0],
 "code":"required","description":null,"source":"Required","customTextKey":"validation_errors.required",
 "customTextParameters":{"field":"people[0].name","layoutId":"form","pageId":"Side1","componentId":"name",
 "bindingName":"simpleBinding","pageName":"Første side","componentTitle":"Navn"}}
```

`description` is null: `RequiredDefinition.Description` is documentation and `ValidationIssueDefinition.Create` does not
set it. `componentTitle` is left out when the title is not a literal string; `pageName` is always there (the page id
when it has no text). `rowIndexes` is left out outside repeating groups (null). `noIncrementalUpdates` is false and left
out.

Expression, .NET:

```json
{"severity":2,"dataElementId":"0f1e...","field":"people[0].name","code":"name.invalid","description":null,
 "source":"Expression","customTextKey":"name.invalid"}
```

No `componentId`, no `rowIndexes`, no `customTextParameters`. `code` and `customTextKey` are the text of the message
(`ToStringForText`); a message that is null gives `"code":null` and no `customTextKey`.

Differences in the Go output (tests `TestRequiredIssue`, `TestExpressionIssueJSON`):

- `customTextParameters` is a Go map, so its keys are written sorted (`bindingName, componentId, componentTitle, field,
  layoutId, pageId, pageName`); .NET writes insertion order. Same JSON value.
- Go writes non-ASCII as UTF-8 (`"Første side"`); System.Text.Json's default encoder writes `"Første side"` unless
  the API configures another encoder (not checked). Same JSON value.
- A message whose text is the empty string: .NET writes `"code":"","customTextKey":""`; Go writes `"code":null` and
  leaves out `customTextKey`, because `validation.Issue` treats "" as unset.

## 4. Differences from .NET, suspected .NET bugs, not verified

Differences:

- `Required` on a state without a model returns no issues. .NET only runs the validator for a task with a ui folder,
  and a state without a component model would throw there.
- `ParseExpressionConfig` fails once at startup for what .NET throws on per run; `Skipped()` carries the log messages
  instead of a logger. Go records both log lines .NET writes for a skipped item (the specific one and
  "... could not be resolved").
- `Validate` returns evaluation errors unchanged and does not log; .NET logs "Error while evaluating expression
  validation for {field}" and rethrows. The non-boolean error has the .NET text, with the record `ToString` of
  `DataReference` (`Validation condition for DataReference { Field = a, DataElementIdentifier = <id> } did not evaluate
  to a boolean`).
- `ResolvedKeys` without a schema decides from the data: a property missing from the data is not in the model, where
  .NET (typed C# model) resolves it. No issue can differ from this, since a missing value is skipped anyway. With a
  schema it follows .NET, including descending through a null non-list object to a leaf.
- A malformed key part (`a[x]`, `a[-1]`) is an error with a Go message; .NET throws `FormatException` from `int.Parse`.
  An index on a part that is not a list is dropped (`name[0]` gives `name`), as .NET does.
- Whitespace in Required: `unicode.IsSpace` against .NET `char.IsWhiteSpace`; both are the Unicode White_Space set
  (compared from documentation, not run).
- Empty in Required: null, missing, a whitespace string or a JSON `[]`. .NET tests `ICollection { Count: 0 }` on the C#
  value; an object (`{}`) is not empty in either.
- The built-in texts of .NET (`BuiltInTextResources`) are not in `layout.Translate`, so a page id that is only a
  built-in text key keeps the id as `pageName` (from the layout notes).

Suspected .NET bugs, mirrored:

- The hidden-field check is a string prefix test (`resolvedField.Field.StartsWith(d.Field)`): a hidden `form.name`
  also hides `form.nameExtra`. Covered by a test.
- A definition can only `ref` a definition earlier in the file, so the result depends on JSON property order.
- .NET parses `validation.json` on every validation run, and creates the list entry of a field before resolving its
  rules, so a field whose rules were all skipped is still resolved (and a malformed field name still throws).
- `componentTitle` is not set for a title that is an expression (a TODO in `RunLayoutValidationsForRequiredRecurs`).

Verified by running .NET (net8.0 and net10.0 console with System.Text.Json and stand-ins for `ExpressionConverter` and
`FrontendSeverityConverter`; Altinn.App.Core targets net11.0): a `null` message, condition, severity or ref is unset;
the last of duplicate properties wins (also for `JsonElement.TryGetProperty`); property names are case-sensitive;
`"severity": "Error"` and `"ref": 1` throw; a `null` rule deserializes to null.

Not verified:

- Nothing was run against a real app, the HTTP layer or the .NET validation service end to end; the .NET wire examples
  are from reading `ValidationIssueWithSource`, not captured.
- The order of issues against .NET: Required follows the context recursion (same as .NET); Expression follows the
  file order of fields, which .NET `Dictionary` keeps in practice.
- The encoder the .NET API uses for non-ASCII.
- `ResolvedKeys` against .NET for recursive schemas, `oneOf` (KindAny) nodes and lists of scalars.
