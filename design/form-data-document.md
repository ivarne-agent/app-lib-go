# Form data as a dynamic document addressed by path

Status: direction chosen by the decision maker on 2026-12-08. The API below is a sketch, no code exists.

## Decisions

1. Form data in the Go runtime is a dynamic JSON document. App code and the runtime address it with paths passed as
   strings, in the way `IFormDataWrapper` works in .NET
   (`src/App/backend/src/Altinn.App.Core/Internal/Data/IFormDataWrapper.cs` in `Altinn/altinn-studio`).
2. Both path syntaxes are supported everywhere a path is accepted: the Altinn dotted path (`applicant.children[2].age`)
   and JSON Pointer, RFC 6901 (`/applicant/children/2/age`).
3. Typed structs are not part of the first version. The options are in
   [`research/03-data-models-validation-expressions.md`](../research/03-data-models-validation-expressions.md),
   section 7, and all of them can be added on top of the document later.

## Where each syntax comes from

| Syntax | Used by |
| --- | --- |
| Dotted | Layout data model bindings, expressions (`dataModel`), `validation.json`, `calculation.json`, prefill, `dataFields`, and the `field` of the validation issues the frontend reads |
| JSON Pointer | JSON Patch operations from the frontend (`path`, `from`), JSON Schema validation output (instance location) |

The runtime needs both whatever app code uses, so the cost of offering both to app code is the detection rule only.

## One parsed path, two spellings

A path is parsed once into segments, and the document only works on segments.

```go
package formdata

// Path is a parsed location in a document. The zero value is the document root.
type Path struct{ segments []segment }

type segment struct {
	key     string // property name, when index < 0
	index   int    // row index, or -1
	isIndex bool
}

func ParseDotted(s string) (Path, error)  // a.b[2].c
func ParsePointer(s string) (Path, error) // /a/b/2/c, with ~0 and ~1 unescaped
func Parse(s string) (Path, error)        // either, see the detection rule

func (p Path) Dotted() string  // a.b[2].c
func (p Path) Pointer() string // /a/b/2/c
func (p Path) Child(key string) Path
func (p Path) Row(index int) Path
```

### Detection rule for strings

`Parse` reads a string that starts with `/` as a JSON Pointer and everything else as a dotted path. The empty string
is the root in both. This is unambiguous because a dotted path starts with a property name, and the dotted syntax
has no way to write a name containing `/` at the start, or `.`, `[` or `]` anywhere.

Consequence: a property whose name contains `.`, `[` or `]` can only be addressed by JSON Pointer. Models generated
by Studio do not have such names (not verified against the generator).

### Differences the parser and document must handle

| Topic | Dotted | JSON Pointer |
| --- | --- | --- |
| Index on a list | Optional. `group.field` is completed with row indexes from the context, as `AddIndexToPath` does in .NET | Always explicit |
| Is `2` an index or a key? | `[2]` is always an index | Decided by the node: index when the parent is an array, key when it is an object. For a path that does not exist yet, the schema decides |
| Append a row | `AddRow(path, value)` | `-` as the last token (RFC 6902), mapped to `AddRow` |
| Escaping | None | `~0` for `~`, `~1` for `/` |
| Output | Validation issues, expression results, logs | JSON Patch responses |

Because of the second row, a pointer is resolved against the document, or the schema, before it is turned into a
dotted path. `Path.Dotted()` on an unresolved pointer segment that looks like a number is an error, not a guess.

## The document

The Go counterpart to `IFormDataWrapper`, with the same operations.

```go
// Document is the form data of one data element. It keeps key order and keeps numbers as their source text.
type Document struct{ /* root node, schema */ }

func (d *Document) Get(path string, rows ...int) Value        // rows complete a dotted path without indexes
func (d *Document) Set(path string, value any, rows ...int) error // coerced and checked against the schema type
func (d *Document) AddRow(path string, value any, rows ...int) (Path, error)
func (d *Document) Remove(path string, opt RowRemoval) error  // DeleteRow, SetToNull or Ignore
func (d *Document) RowCount(path string, rows ...int) (int, bool)
func (d *Document) Rows(path string, rows ...int) []Row       // each Row knows its indexed Path
func (d *Document) Resolve(path string, rows ...int) (Path, error) // .NET AddIndexToPath
func (d *Document) Clone() *Document

// The same operations on a parsed Path, for the runtime's own hot paths.
func (d *Document) GetPath(p Path) Value
func (d *Document) SetPath(p Path, value any) error

// Value is a read result. A missing path, a null and a present value are three different states.
type Value struct{ /* node, path */ }

func (v Value) Exists() bool
func (v Value) IsNull() bool
func (v Value) IsEmpty() bool // missing, null or ""
func (v Value) String() (string, bool)
func (v Value) Int() (int64, bool)
func (v Value) Decimal() (Decimal, bool)
func (v Value) Bool() (bool, bool)
func (v Value) Path() Path
```

A path string that cannot be parsed is a programming error in the app. `Get` returns a missing `Value` that carries
the error (`Value.Err()`), so reads can still be chained, and `Set`, `AddRow` and `Remove` return it.

## Checking path strings against the JSON Schema in development

Wanted by the decision maker: a path string that does not exist in the data type's `*.schema.json` should be caught
while developing, since the compiler cannot see it. A path that is valid in the schema but has no value yet is not
an error, so the check is against the schema, never against the data.

Three layers, cheapest first. They build on the same schema model the runtime already loads for coercion and list
detection, so only the third is extra machinery.

| Layer | When it reports | What it catches | What it misses |
| --- | --- | --- | --- |
| 1. Strict mode at run time | When the line runs, in development and in tests | Every path, also those built at run time | Code that is not exercised |
| 2. Declared paths checked at startup | When the app starts | Paths declared on registration, in every environment | Paths used inside the hook body |
| 3. Static analysis | In the editor and in CI, without running | Constant strings passed to `Document` methods | Paths built at run time, and calls where the data type cannot be determined |

**1. Strict mode.** The document has a mode where `Get`, `Set`, `AddRow`, `Remove` and `Rows` fail on a path the
schema does not have. The error names the path, the data type and the nearest existing property, for example
`path "applicant.agee" is not in the schema of "model": "applicant" has no property "agee", did you mean "age"?`.
The typed readers are checked too: `.Int()` on a property the schema types as `string` fails. Strict mode is on when
the app runs locally through studioctl and in the `apptest` package, and off in deployed environments, where an
unknown path is logged once per path as a warning and reads as missing. Whether `Set` should fail in production as
well is open question 2.

**2. Declared paths.** Registrations that name paths are checked when the app starts, in the way the .NET library
validates service task registrations at startup. That covers the incremental validation option and anything similar:

```go
a.Validate("model", fn, app.OnChangeOf("applicant.age", "guardian.nationalId")) // both checked in a.Run
```

A wrong path here stops the app from starting in every environment, since it can never be right.

**3. Static analysis.** An analyzer built on `golang.org/x/tools/go/analysis` that finds calls to `Document` methods
with a constant string, works out the data type from the enclosing registration (`a.Validate("model", …)`), loads
that schema from `App/models`, and reports unknown paths and reader type mismatches with file and line. It runs
through `go vet -vettool`, as a golangci-lint plugin, or as a studioctl command. The same command can check the
language-neutral files against the schema, which .NET does not do today: layout bindings, `validation.json`,
`calculation.json`, prefill and `dataFields`. Not verified: how the analyzer can be shown in editors, since gopls
does not load third-party analyzers as far as I know.

Layer 1 belongs in the first version, since it is a flag on code that exists anyway. Layer 2 comes with the
registrations that take paths. Layer 3 is a separate tool and can come later. Generated path constants (research 03,
section 7.5) are an alternative to layer 3 that needs a generator instead of an analyzer.

## App code

Both lines read the same value:

```go
a.Validate("model", func(ctx context.Context, v *app.Validation) ([]validation.Issue, error) {
	age, ok := v.Data.Get("applicant.age").Int()
	// age, ok := v.Data.Get("/applicant/age").Int()
	if ok && age < 18 && v.Data.Get("guardian.nationalId").IsEmpty() {
		return []validation.Issue{validation.Error("guardian.nationalId", "guardian.missing")}, nil
	}
	return nil, nil
})

a.OnDataWrite("model", func(ctx context.Context, w *app.DataWrite) error {
	total := formdata.Zero
	for _, row := range w.Data.Rows("expenses") {
		if amount, ok := row.Get("amount").Decimal(); ok { // relative to the row
			total = total.Add(amount)
		}
	}
	return w.Data.Set("totalExpenses", total)
})
```

Issues are sent to the frontend with the dotted spelling whichever syntax the app used, since that is what the
frontend matches against its bindings.

## Not .NET behaviour to carry over

| `IFormDataWrapper` member | Go document |
| --- | --- |
| `BackingDataType`, `BackingData<T>()`, `ReplaceBackingData` | None. There is no typed backing object |
| `Get` returning `object?` | `Value` with typed readers |
| `Set(path, ExpressionValue)` returning `bool` | `Set` returning `error`, with the schema type deciding coercion |
| `InitializeAltinnRowIds`, `RemoveAltinnRowIds` | Kept, internal to the runtime |
| `GetResolvedKeys` | `Rows` and `Resolve` |

## Open

1. Whether unknown properties in a patch are rejected or kept (research 03, section 7.4).
2. Whether `Set` on a path the schema does not have is an error in production, or only in strict mode. A write to an
   unknown property would otherwise be stored, or rejected later, depending on question 1.
3. The decimal type: own minimal type over the number text, or a dependency.
