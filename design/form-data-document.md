# Form data as a dynamic document addressed by path

Status: direction chosen by the decision maker on 2026-12-08. The API below is as built in `formdata/` (M1), with the
later decisions of the same day; where the original sketch differed, the text says so.

## Decisions

1. Form data in the Go runtime is a dynamic JSON document. App code and the runtime address it with paths passed as
   strings, in the way `IFormDataWrapper` works in .NET
   (`src/App/backend/src/Altinn.App.Core/Internal/Data/IFormDataWrapper.cs` in `Altinn/altinn-studio`).
2. Both path syntaxes are supported everywhere a path is accepted: the Altinn dotted path (`applicant.children[2].age`)
   and JSON Pointer, RFC 6901 (`/applicant/children/2/age`).
3. Typed structs are not part of the first version. The options are in
   [`research/03-data-models-validation-expressions.md`](../research/03-data-models-validation-expressions.md),
   section 7, and all of them can be added on top of the document later.
4. (2026-12-08) `formdata` owns the stored shape. A document that has a schema always has every property of its schema,
   `null` when unset, in every object and every row; the package keeps it so at every point where the shape can change,
   and the HTTP layer does not fill nulls. `Set(path, nil)` stores null and never removes a property; `Remove` of a
   property sets it to null when a schema is attached.
5. (2026-12-08) The typed readers are `AsString`, `AsInt`, `AsDecimal`, `AsBool` (and `AsFloat`, `AsNumber`), and `Value` has a
   real `String() string` that prints the JSON text, so `fmt` works on a `Value`.
6. (2026-12-08) When app code adds form data of a data type, the schema can be attached: `AddFormData` attaches the data
   type's schema, `NewFormData` makes a document that has it, and `Document.AttachSchema` is the normal operation behind
   both. Strict mode is switched on by the environment variable `APP_STRICT_FORMDATA` (default off) and applied by the
   runtime to every document it hands to hooks; the test harnesses in `app` and `scripts/run-example.sh` turn it on.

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

func (p Path) Dotted() (string, error) // a.b[2].c; an error for an unresolved token that looks like a number
func (p Path) Pointer() string         // /a/b/2/c
func (p Path) String() string          // for messages: dotted when it can be, else the pointer
func (p Path) Equal(o Path) bool
func (p Path) Overlaps(o Path) bool // one is the other or below it
func (p Path) Child(key string) Path
func (p Path) Row(index int) Path
func (p Path) Parent() Path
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
dotted path (`Document.Resolve`). `Path.Dotted()` on an unresolved pointer segment that looks like a number is an
error, not a guess; this is why it returns `(string, error)` and not a string as the first sketch had it.

## The document

The Go counterpart to `IFormDataWrapper`, with the same operations.

```go
// Document is the form data of one data element. It keeps key order and keeps numbers as their source text.
type Document struct{ /* root node, schema, strict, report */ }

func New(opts ...Option) *Document                          // {}; completed when WithSchema is given
func ParseDocument(data []byte, opts ...Option) (*Document, error) // the root must be an object; completed when WithSchema is given
func (d *Document) Clone() *Document
func (d *Document) Schema() *Schema
func (d *Document) Bytes() []byte // also String, MarshalJSON, UnmarshalJSON, Equal

func (d *Document) Get(path string, rows ...int) Value            // rows complete a dotted path without indexes
func (d *Document) Set(path string, value any, rows ...int) error // coerced and checked against the schema type
func (d *Document) AddRow(path string, value any, rows ...int) (Path, error)
func (d *Document) Remove(path string, opt RowRemoval, rows ...int) error // DeleteRow, SetToNull or Ignore
func (d *Document) RowCount(path string, rows ...int) (int, error)
func (d *Document) Rows(path string, rows ...int) ([]Row, error) // each Row knows its indexed Path
func (d *Document) Resolve(path string, rows ...int) (Path, error) // .NET AddIndexToPath

// The same operations on a parsed Path, for the runtime's own hot paths.
func (d *Document) GetPath(p Path) Value
func (d *Document) SetPath(p Path, value any) error

func (d *Document) ApplyPatch(ops []PatchOperation) error // RFC 6902, atomic
func (d *Document) CheckShape() []ShapeError              // the hard type check a patch must pass
func (d *Document) AttachSchema(s *Schema) error          // see "Attaching a schema"
func (d *Document) Configure(opts ...Option)              // strict, report, allow-unknown; not the schema
func (d *Document) InitializeRowIDs() bool                // also RemoveRowIDs
func ChangedPaths(prev, next *Document) []Path

// Options for New and ParseDocument.
func WithSchema(s *Schema) Option
func WithStrict(on bool) Option
func WithReport(fn func(error)) Option
func WithAllowUnknownProperties(on bool) Option

// Value is a read result. A missing path, a null and a present value are three different states.
type Value struct{ /* node, path, error */ }

func (v Value) Exists() bool
func (v Value) IsNull() bool
func (v Value) IsEmpty() bool // missing, null or ""
func (v Value) AsString() (string, bool)
func (v Value) AsInt() (int64, bool)
func (v Value) AsDecimal() (Decimal, bool)
func (v Value) AsBool() (bool, bool)
func (v Value) AsFloat() (float64, bool)
func (v Value) AsNumber() (string, bool) // the number as stored, "1.50"
func (v Value) Text() string             // any scalar as text, "" for missing, null, object and list
func (v Value) String() string           // the JSON text; "<missing>" for nothing at the path
func (v Value) Path() Path
func (v Value) Err() error
```

The first sketch had `Parse` for paths only and no `ParseDocument`, readers named `String`, `Int`, `Decimal` and `Bool`
(`String() (string, bool)` hid the `fmt.Stringer` method, so `fmt.Sprint(doc.Get("a"))` printed pointers), and
`RowCount` and `Rows` without an error. All three changed as the decisions above say.

A path string that cannot be parsed is a programming error in the app. `Get` returns a missing `Value` that carries
the error (`Value.Err()`), so reads can still be chained, and `Set`, `AddRow` and `Remove` return it.

## The stored shape

The frontend sends JSON Patch operations that start with a `test` of the old value, and a `test` of a path that is
missing fails (422), so the stored document has to have a `null` for every property that is not set, as the serialized
.NET model has. The rule is in `formdata/complete.go`, not in the HTTP layer:

- A document with a schema has every property of its schema, `null` when unset, in every object and every row.
- The package applies it itself, so a caller cannot end up with an incomplete document: `New` and `ParseDocument` (with
  `WithSchema`), `UnmarshalJSON`, `AttachSchema`, `Set` and `AddRow` (the value stored, and an object created on the
  way), `ApplyPatch` (the result) and `Remove` (below). `Get` and `Set` pay nothing for it: they do not walk the
  document. Completion is idempotent, adds missing properties at the end in schema order and never moves one.
- An object or list that is not set stays `null`, it is not an object of nulls; it gets its properties when something is
  written below it. A list is never given rows. This is what the reference traffic shows (`bootstrap-form`: `"varer":null`;
  a row is `{"altinnRowId", "navn": null, "antall": null}`; the `remove` of `/navn` in exchange 19 gives `"navn": null`
  again). The captured model has no nested object, so "unset object is null" follows from .NET writing null for a
  reference property that was never set.
- `Set(path, nil)` stores null, on every property and with or without a schema. It never removes a property. Into an item of a
  list of integers, numbers or booleans it is an error.
- `Remove` of a property sets it to null in place when the document has a schema (the property is part of the shape) and
  deletes it when there is none. Removing a row removes the row (`DeleteRow`), sets it to null (`SetToNull`) or leaves it.
- `CheckShape` accepts null for every property, whatever its type, because the shape has it and the .NET properties of
  optional scalars are nullable. It refuses null only as an item of a list of non-nullable integers, numbers or booleans.
- A document without a schema is not completed, `Set(nil)` stores null, and `Remove` deletes.

## Attaching a schema

`WithSchema` makes a document that has a schema from the start. `AttachSchema(s)` gives an existing document one:
the content is coerced as `Set` would coerce it (`"12"` becomes `12` in an integer property), checked and completed. When it
does not fit (a value of the wrong type, a property the schema does not have) it returns a `*PathError` naming the first
problem and the document is unchanged. The same schema again is accepted, another schema is an error.

In the runtime, app code reaches this through the mutator: `DataMutator.NewFormData(dataType)` returns an empty complete document
with the schema of the data type and strict mode as configured, and `AddFormData(dataType, doc)` attaches the schema to a
document that has none, so coercion, completion, `CheckShape` and path checking apply to it like to a loaded one. It fails
with an error that names the data type and the first problem when the document does not fit or has another schema.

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
The typed readers are checked too: `.AsInt()` on a property the schema types as `string` fails (a reader returns only
`(value, ok)`, so the mismatch goes to the function of `WithReport`). Strict mode is turned on by the environment variable
`APP_STRICT_FORMDATA=true`, read by `internal/config` (default off). The runtime applies it to every document it hands to
hooks (`WithStrict` when it parses, `Document.Configure` for a document an app adds); `scripts/run-example.sh` sets it, so local
runs are strict, and so do the test harnesses in `app`. When it is off, an unknown path reads as missing and is reported to
`WithReport` once per path and document; the runtime logs it at warn level once per path while the process runs.
`Set` and `AddRow` on a path the schema does not have fail in both modes, since the value cannot be stored (decided in M1).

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
	age, ok := v.Data.Get("applicant.age").AsInt()
	// age, ok := v.Data.Get("/applicant/age").AsInt()
	if ok && age < 18 && v.Data.Get("guardian.nationalId").IsEmpty() {
		return []validation.Issue{validation.Error("guardian.nationalId", "guardian.missing")}, nil
	}
	return nil, nil
})

a.OnDataWrite("model", func(ctx context.Context, w *app.DataWrite) error {
	total := formdata.Zero
	rows, _ := w.Data.Rows("expenses")
	for _, row := range rows {
		if amount, ok := row.Get("amount").AsDecimal(); ok { // relative to the row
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
| `Get` returning `object?` | `Value` with typed readers (`AsString`, `AsInt` ...) |
| `Set(path, ExpressionValue)` returning `bool` | `Set` returning `error`, with the schema type deciding coercion |
| `InitializeAltinnRowIds`, `RemoveAltinnRowIds` | Kept, internal to the runtime |
| `GetResolvedKeys` | `Rows` and `Resolve` |

## Open

1. Whether unknown properties in a patch are rejected or kept (research 03, section 7.4). Built as an option, default reject
   (`WithAllowUnknownProperties`), see `docs/m1-formdata-notes.md` item 9.

Answered: whether `Set` on an unknown path fails in production (it does, `ErrNotInSchema`, strict or not); the decimal type
(own minimal type over the number text, `formdata.Decimal`); what `Set(nil)` means; how strict mode is switched on; how a
schema reaches a document an app creates.
