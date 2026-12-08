# M1 notes: package `formdata`

Package `altinn.studio/app-lib-go/formdata`, directory `formdata/`. Pure Go, standard library only, no I/O, no
dependency on the rest of the module. It implements `design/form-data-document.md`; this file records what was
built, the decisions where the design was open or wrong, and what the API layer needs.

Parsing uses `encoding/json/jsontext` (the token decoder, which keeps number text and rejects duplicate property
names and invalid UTF-8); verified in Go 1.27.3. `encoding/json` is used only to marshal arbitrary Go values in
`Set` and for the wire format of `PatchOperation`.

Result: `go test -cover ./formdata/...` passes with **95.8 % of statements**; `go vet` and `gofmt` are clean; `-race`
passes. Four fuzz targets (`FuzzParsePath`, `FuzzDocumentRoundTrip`, `FuzzPathOperations`, `FuzzApplyPatch`) ran 20-30
seconds each without a finding.

## Public API as built

```go
// Paths
type Path struct{ /* segments */ }
func Parse(s string) (Path, error)        // '/' prefix: JSON Pointer, else dotted; "" is the root
func ParseDotted(s string) (Path, error)
func ParsePointer(s string) (Path, error)
func (p Path) Dotted() (string, error)    // error for an undecided pointer token, "-", pointer-only names
func (p Path) Pointer() string
func (p Path) Child(key string) Path
func (p Path) Row(index int) Path
func (p Path) Parent() Path
func (p Path) IsRoot() bool; Len() int; Equal(Path) bool; String() string

// Document
func New(opts ...Option) *Document
func ParseDocument(data []byte, opts ...Option) (*Document, error)
func WithSchema(*Schema) Option; WithStrict(bool) Option; WithReport(func(error)) Option; WithAllowUnknownProperties(bool) Option
func (d *Document) Get(path string, rows ...int) Value
func (d *Document) Set(path string, value any, rows ...int) error
func (d *Document) AddRow(path string, value any, rows ...int) (Path, error)
func (d *Document) Remove(path string, opt RowRemoval, rows ...int) error   // DeleteRow | SetToNull | Ignore
func (d *Document) RowCount(path string, rows ...int) (int, error)
func (d *Document) Rows(path string, rows ...int) ([]Row, error)
func (d *Document) Resolve(path string, rows ...int) (Path, error)          // .NET AddIndexToPath
func (d *Document) GetPath(p Path) Value; SetPath(p Path, value any) error
func (d *Document) Clone() *Document; Equal(*Document) bool; Bytes() []byte; String() string
func (d *Document) MarshalJSON() / UnmarshalJSON([]byte)
func (d *Document) ApplyPatch(ops []PatchOperation) error
func (d *Document) CheckShape() []ShapeError
func (d *Document) InitializeRowIDs() bool; RemoveRowIDs() bool
func ChangedPaths(prev, next *Document) []Path

// Row (relative access in a loop): Index, Path, Get(rel) Value, Set(rel, v) error, Rows(rel), Value()

// Value: Exists, IsNull, IsEmpty, IsObject, IsArray, Len, JSON, Err, Path,
//        String() (string,bool), Int() (int64,bool), Float() (float64,bool), Bool() (bool,bool),
//        Number() (string,bool) /*source text*/, Decimal() (Decimal,bool), Text() string

// Schema
func ParseSchema(dataType string, data []byte) (*Schema, error)
func (s *Schema) Root() *Type; Lookup(Path) (*Type, error); Name() string
// Type: Kind() (KindAny|Object|Array|String|Integer|Number|Boolean), Nullable(), Elem(), IsRowList(), Property(name), Properties()

// Patch
type PatchOperation struct{ Op, Path, From string; Value json.RawMessage }  // JSON-decodable, validated on decode
type PatchError struct{ Index int; Operation PatchOperation; Kind error; Msg string }
var ErrInvalidPatch, ErrPatchFailed, ErrPatchTestFailed error

// Decimal: ParseDecimal, DecimalFromInt, DecimalFromFloat, Zero; Add, Sub, Mul, Neg, Cmp, Sign, IsZero, Int64, Float64, String

// Errors (errors.Is): ErrSyntax, ErrPathSyntax, ErrAmbiguous, ErrNotInSchema, ErrNotList, ErrNoRowIndex,
//   ErrOutOfRange, ErrType, ErrNotContainer; *PathError{Kind, Path, DataType, Msg, Suggestion}; ShapeError{Path, Unknown, Message}
```

## Decisions where the design was ambiguous or wrong, and deviations

1. **`Parse` name clash.** The design names the path parser `Parse(string) (Path, error)` and the task also asked for
   `Parse([]byte) (*Document, error)`; both cannot exist. Kept the design's `Parse` for paths; the document parser is
   `ParseDocument`.
2. **`Path.Dotted()` returns `(string, error)`**, not `string`. The design says an unresolved numeric pointer token is
   "an error, not a guess"; a `string` result cannot carry that. The same error covers `-`, a row index with no
   property before it and names the dotted syntax cannot write (`.`, `[`, `]`, empty, leading `/`). `Path.String()`
   falls back to the pointer spelling for messages.
3. **Pointer tokens.** `ParsePointer` keeps a numeric token (`0` or no leading zero) as undecided. `Document.Resolve`
   decides per token, from the data first (array parent: index; object parent: key), then the schema, and returns
   `ErrAmbiguous` when neither knows (a missing parent without a schema). A token with a leading zero is always a key
   (RFC 6901). `-` is an append position; on an object it is the key `-`. `Get` of an undecidable path reads as
   missing; `Set` fails.
4. **Dotted syntax.** Names cannot be empty, start with `/` or contain `.`, `[`, `]`; indexes are non-negative decimal;
   several indexes in a row are allowed (`a[0][1]`). Stricter than .NET, whose `ParseKeyPart` accepts `key[]` as "no
   index", treats `key[1` as a plain name, and throws `DataModelException` for `[-1]`. Here all of these are
   `ErrPathSyntax`. Names with spaces and hyphens (`tidligere-adresse`) are fine.
5. **`Rows`, `RowCount` return errors** (`([]Row, error)`, `(int, error)`), the design had `[]Row` and `(int, bool)`. The
   task requires strict mode to fail on `Rows`, and an error also reports "this is not a list". A list with no rows yet
   gives 0 rows and no error. The design's `for _, row := range w.Data.Rows(...)` becomes
   `rows, err := ...`.
6. **`Remove(path, opt, rows ...int)`** takes context rows like the others.
7. **Strict mode.** With a schema, strict `Get/Remove/Rows/RowCount` return `*PathError` for a path the schema does not
   have (`path "applicant.agee" is not in the schema of "model": "applicant" has no property "agee", did you mean
   "age"?`; the suggestion is the closest sibling by edit distance, case-insensitive, within max(2, len/3)). Non-strict:
   the same reads give missing and `Remove` does nothing. **Typed readers return `(v, ok)` and cannot carry an error**,
   so a schema type mismatch in strict mode (`.AsInt()` on a `string` property) returns `ok=false` and is passed to
   `WithReport(func(error))`; `apptest` should set it to `t.Error`. Not strict: an unknown path reads as missing and is
   passed to `WithReport` once per path and document (row indexes ignored); the runtime logs it at warn level once per
   process. Strict is switched on by `APP_STRICT_FORMDATA` (foundation notes) through `Document.Configure`. Strict without
   a schema is a no-op.
8. **Open question 2 (Set on an unknown path): decided, `Set`/`AddRow` fail with `ErrNotInSchema` whenever a schema is
   loaded, strict or not.** .NET returns false for a property it does not have. Storing it would make the API layer's
   shape check reject every later write of that user's form because of an app typo. Without a schema nothing can be
   unknown and the value is stored.
9. **Open question 1 (unknown properties in a patch): an option, default reject.** `WithAllowUnknownProperties(true)`
   makes `CheckShape` and `Set` of objects accept them. `ApplyPatch` itself never checks the schema.
10. **Coercion on `Set`/`AddRow` (conservative, differs from .NET `ExpressionValue.TryDeserialize`).** Allowed: a string
    holding a JSON number (trimmed) into an integer/number property, `"true"`/`"false"` (lowercase) into a boolean, a
    whole float/`Decimal` into an integer property. **Refused with `ErrType`**: number or boolean into a string
    property, 0/1 or "1"/"0" into a boolean, non-whole number into an integer, anything else mismatching, unknown
    properties inside an object value. .NET converts number->string and bool->string and 1/0->bool; research 03 7.4
    lists those for the calculation engine, and the task said conservative. If the calculation port needs the .NET
    rules, add a separate loose entry point; `fit` in `convert.go` is the one place with the rules.
    `Set(path, nil)` (decided 2026-12-08, reverses the earlier "absent stays absent" rule): stores `null` on every
    property, whatever the type, with or without a schema; it never removes the property. `null` into an item of a list of
    integers/numbers/booleans is an error. Accepted Go inputs: nil, string, bool, all int/uint/float types, `json.Number`, `Decimal`,
    `json.RawMessage`, `Value`, `*Document`, `map[string]any` (keys sorted), `[]any`, and anything `encoding/json`
    can marshal. Invalid UTF-8 in a string is replaced with U+FFFD.
11. **`Set` creates objects, never rows.** Missing or `null` objects on the path are created (.NET creates null
    objects); an index at or beyond the end of a list is `ErrOutOfRange` (use `AddRow`), as .NET returns false. A
    failed `Set`/`AddRow` leaves the document unchanged (the tree is only modified after the leaf is placed). `Set` on a
    pointer ending in `-` is `AddRow`.
12. **`AddRow`** needs the list path itself: a path that ends in a row index (also from surplus context rows) is
    `ErrNotList`, like .NET `AddRow` returning false for an indexed last segment. A trailing `-` is accepted. It creates
    the list when missing or null, does **not** give the row an `altinnRowId` (`InitializeRowIDs` does), and returns
    the `Path` of the new row.
13. **`Remove`** follows `RemoveField`: with a trailing row index the option decides (`DeleteRow` splices, `SetToNull`
    stores null, `Ignore` leaves the row; out of range is a no-op, the .NET `SetToNull` would throw); otherwise the
    property is set to `null` in place when the document has a schema (the stored shape, item 21) and deleted without
    one, regardless of the option, as the .NET test does with `Ignore` on `skjemainnhold[0].navn` and on the whole list. Removing what is not there is a no-op;
    the root cannot be removed.
14. **Empty path is the root** (`Get("")` is the whole document as a `Value`); .NET `Get("")` returns null.
15. **Null in the data.** A `null` row or object on a path reads as missing below it. `null` is accepted by
    `CheckShape` and by `Set` of an object for every property, whatever its type (the stored shape has null for every unset
    property, and the .NET properties of optional scalars are nullable); it is refused only as an item of a list of
    non-nullable integers/numbers/booleans.
16. **Schema reading.** Understands `properties`, `items`, `type` (string or list, `null` makes nullable), local `$ref`
    (`#/$defs/..`, `#/definitions/..`, any local pointer, cycles OK), `allOf`/`anyOf`/`oneOf` wrappers (a single non-null
    alternative is merged, `{"type":"null"}` makes it nullable; several non-null alternatives give `KindAny`), a missing
    `type` with `properties` is an object. Root `oneOf:[{$ref}]` (askespredning) and `info.rootNode` naming a root
    property (older models) are unwrapped. `KindAny` constrains nothing. Ignored: `enum`, `const`, `pattern`,
    `required`, `additionalProperties`, `format`, `@xsd*`. An object type with no properties is closed (any property is
    unknown). External `$ref` is a load error. All schemas under `/home/agent/code/apps`, the Studio templates and
    `examples/` load (`TestRealSchemas`, skipped when none exist).
    `Schema.Lookup` also lets a dotted name after a list descend into the items (`group.field`).
17. **Row ids.** `altinnRowId` (the JSON name in the generated model, also the frontend's `ALTINN_ROW_ID`), written as
    the **first** property of the row, as the generated C# class declares it first. A UUID v4 in .NET `Guid.ToString()`
    form. `InitializeRowIDs` gives one to every object that is an item of an array, at any depth (also arrays in
    arrays), when it is missing, null, not a string, empty or the all-zero Guid; existing ids stay. .NET does it for
    the row classes the generator marks (`MaxOccurs > 1` types); that distinction does not exist in data, so all lists
    of objects are rows. `RemoveRowIDs` deletes the property from every row (`Guid.Empty` is not serialised by .NET).
    Both return whether anything changed (the .NET `RemoveAltinnRowId` does too). `CheckShape` accepts `altinnRowId`
    (string) on rows without it being in the schema, and rejects it elsewhere.
18. **`ChangedPaths`** compares rows by position, not by `altinnRowId`: a deleted first row is reported as changed
    fields in every following row plus the removed last index. Numbers compare by value (`1` = `1.0`), property order
    is ignored, missing differs from null. A property or row that appears or disappears is reported by its own path.
    Matching rows by id is a later refinement for `Changed(path)` precision.
19. **Decimal (open point 3): own small type, no dependency.** `big.Int` coefficient plus power-of-ten exponent, keeps
    the scale it was read with (`1.50`). Add, Sub, Mul, Neg, Cmp, Sign, Int64, Float64, String. No division or
    rounding: use float64 or add a library when needed. Exponents beyond +-1000 are not read as exact (the number is
    still stored and round-trips, `AsNumber()` returns its text). `Value.AsInt()` accepts any spelling of a whole number in
    the int64 range (`12`, `12.0`, `1.2e1`).
20. **Number round trip.** Untouched numbers are byte-exact. Strings are re-escaped, so `é` in the source becomes
    `é`; output is compact and deterministic, member order preserved. Depth is limited to 256 and duplicate member
    names are errors (matches the .NET patch model, which rejects duplicate names in values).
21. **Concurrency.** `Document` is not safe for concurrent use; `Schema` and `Type` are immutable and shared by clones.

## JSON Patch

- `PatchOperation` decodes from the wire format with `encoding/json` and validates on decode (`ErrInvalidPatch`): known
  `op`, `path` present (`""` is valid), `value` present for add/replace/test (`null` counts), `from` for move/copy,
  both pointers well formed, no duplicate property names in the value. Ops written in Go are validated by
  `ApplyPatch`.
- Operations: add, remove, replace, move, copy, test. **.NET rejects move and copy at decode**
  (`Api/Models/JsonPatchOperation.cs`: copy can grow a document without bound); the Go package implements them as the
  task asked, so an API that wants .NET's behaviour rejects `Op == OpMove || OpCopy` after decoding. The frontend sends
  only add, remove, replace, test (`src/App/frontend/src/features/formData/jsonPatch/createPatch.ts`): a `test` of the
  old value before each change (whole arrays included, compared as JSON), `add` with `-` or an index for rows, `remove`
  from the end of a list, whole-array `test`+`replace` for lists of strings.
- Equality for `test` is JSON equality: member order ignored, numbers by value.
- **Atomic**: applied to a copy of the tree and swapped in on success (cost: one clone, ~17 us for ~330 fields).
- **Error kinds, matching .NET** (`Api/Helpers/Patch/JsonPatchApplier.cs`, `InternalPatchService.ToPatchedModel`):
  `ErrPatchTestFailed` = a `test` whose target exists with another value -> **409** "Precondition in patch failed" with
  the previous model, data element id and `patchOperationIndex` (`PatchError.Index`); `ErrPatchFailed` = any other
  operation that cannot be applied, **a `test` of a path that does not exist included** (same as .NET) -> **422**;
  `ErrInvalidPatch` = malformed -> **400** (.NET: JSON/model-binding failure). A patched document that does not fit the
  model is a 422 in .NET ("Patch operation did not deserialize"): that is `CheckShape`.
- Pointer tokens are resolved against the data only (array parent: index, object parent: key). Index rules are RFC 6901:
  no leading zeros, `-` only for `add`, `add` may insert at 0..len.
- Replacing the root is allowed for an object only (`replace`/`add` with path `""`).

## .NET behaviours matched, with sources

(`src/App/backend/...` in altinn-studio at c2519eb667)

- `AddIndexToPath` (`Altinn.App.Core/Internal/Data/ReflectionFormDataWrapper.cs`, `AddIndexesRecursive`): context
  indexes fill list properties left to right; surplus indexes are ignored; an explicit index ends the use of context
  indexes (`rowIndexes = default`); a list in the last position without an index and without context left is the whole
  list; a list in the middle without an index fails; an index on a non-list is an error; an unknown property fails.
  The whole table of `test/Altinn.App.SourceGenerator.Integration.Tests/UnitTest/TestAddIndexToPath.cs` is ported in
  `resolve_test.go` (.NET `null` -> an error kind).
- `Set`/`AddRow` semantics and tables from `TestGeneratedSetter.cs` (simple values, whole objects and lists, null into
  lists/objects/rows, null into a list of integers refused, `AddRow` valid and invalid paths, out-of-range index,
  negative index is a syntax error) in `document_test.go`.
- `RemoveField` and `RowRemovalOption` (`TestGeneratedRemoval.cs`) in `TestRemove`.
- `altinnRowId` naming, position and Guid.Empty semantics: `Altinn.App.Core/Helpers/ObjectUtils.cs`,
  `Altinn.Designer .../JsonMetadataToCsharpConverter.cs` (`WriteAltinnRowId`).
- Patch error mapping and duplicate-name rejection: see above.

Deliberately not matched: number/bool to string and 0/1 to bool coercion (item 10); `null` returned for an empty path
and for unresolvable paths (errors instead); a row id
only on generator-marked classes; `GetResolvedKeys` (use `Rows`); `PrepareModelForXmlStorage`, `BackingData`,
`ReplaceBackingData` (no typed backing object, as the design says); move/copy rejection (see patch section).

## For the API layer (GET and PATCH of form data)

```go
// load: bytes from Storage, schema parsed once per data type at startup
schema, err := formdata.ParseSchema(dataTypeID, schemaBytes)        // errors: fail startup
doc, err := formdata.ParseDocument(body, formdata.WithSchema(schema)) // errors.Is(err, formdata.ErrSyntax)

// GET: with row ids for the frontend, and persist if that changed anything and the element is writable
changed := doc.InitializeRowIDs()
out := doc.Bytes()                      // or json.Marshal(doc); without ids: doc.RemoveRowIDs() first

// PATCH: one element
var ops []formdata.PatchOperation
err := json.Unmarshal(patchJSON, &ops)  // errors.Is(err, formdata.ErrInvalidPatch) -> 400
for _, op := range ops { if op.Op == formdata.OpMove || op.Op == formdata.OpCopy { /* 400, as .NET */ } }
prev := doc.Clone()
work := doc.Clone()
err = work.ApplyPatch(ops)
//   errors.Is(err, formdata.ErrPatchTestFailed) -> 409, body: previous model (doc.Bytes()), dataElementId, pe.Index
//   errors.Is(err, formdata.ErrPatchFailed)     -> 422, message from err
//   var pe *formdata.PatchError; errors.As(err, &pe) gives pe.Index and pe.Operation
if errs := work.CheckShape(); len(errs) > 0 { /* 422 "did not deserialize": errs[i].Path.Pointer(), errs[i].Message */ }
// data processors / hooks on work; Changed(path) = membership in formdata.ChangedPaths(prev, work)
work.InitializeRowIDs()
save(work.Bytes())                       // deterministic, compact; compare bytes with Storage's to detect changes
respond(work.Bytes())                    // full new model, as .NET does
```

Validation issues should report fields with `Path.Dotted()` of the issue path; resolve a pointer first with
`doc.Resolve(ptr)` (it fails for a path that cannot be spelled dotted, which only happens for names the frontend
cannot bind either). At task end: `doc.RemoveRowIDs()`.

## Benchmarks

`go test -bench . ./formdata/` on 4 arm64 cores (Go 1.27.3), document of ~330 fields (an applicant object, flags and
a list of 40 rows with 7 fields, a nested list and a list of strings, ~7.6 kB), with a schema.

| Benchmark | ns/op | allocs/op |
| --- | ---: | ---: |
| ParseDocument (7.6 kB; encoding/json into `map[string]any` for comparison: 111 us) | 54 000 | 1 619 |
| Bytes (marshal) | 18 100 | 15 |
| Clone | 16 800 | 821 |
| Get dotted, 3 levels | 179 | 4 |
| Get dotted, list rows from context, 3 levels | 193 | 4 |
| Get pointer, 3 levels | 332 | 9 |
| GetPath (pre-resolved path) | 184 | 5 |
| Set with coercion (`"12.5"` into a number) | 260 | 7 |
| SetPath | 167 | 3 |
| AddRow + Remove | 571 | 16 |
| Loop over 40 rows, `Get("amount").AsDecimal()` and sum | 12 400 | 408 |
| ApplyPatch, test + replace of one field | 17 700 | 832 |
| ApplyPatch, add row | 33 400 | 1 659 |
| CheckShape | 6 800 | 41 |
| ChangedPaths | 8 900 | 2 |
| InitializeRowIDs (all present) | 1 850 | 0 |

The patch cost is dominated by the clone that makes it atomic. If it matters, the alternative is an undo log of the
touched nodes; not worth it at this size. Object lookup is a linear scan over the members (fastest for the 5-30
properties of a form object); whole-object comparison (`Equal`, `test`, `ChangedPaths`) switches to a map above 32
members so a hostile document cannot make it quadratic.

## Open questions

1. Should `Set` coerce like .NET (number/bool into string, 0/1 into bool) for the calculation engine? Proposed: no
   for app code, a separate loose entry point when the calculation port needs it.
2. Row ids: should the schema declare `altinnRowId` (research 03 7.4)? Today a row's `altinnRowId` is accepted by
   convention, and `info.rootNode` and `oneOf` roots are unwrapped heuristically.
3. Reject `move` and `copy` at the API like .NET? Implemented here, the API layer decides.
4. `Value` typed readers cannot return strict-mode errors; `WithReport` is the workaround. Alternative: add
   error-returning readers (`ReadInt() (int64, error)`).
5. Match rows by `altinnRowId` in `ChangedPaths` when all rows have one (the calculation merge does that).
6. Date and `format` handling, `enum` and `required` are left to the validation milestone; `CheckShape` accepts any
   string for a `format: date-time` property.

## Decisions of 2026-12-08 (owner), as built

21. **`formdata` owns the stored shape** (`complete.go`). A document with a schema has every schema property, `null` when
    unset, in every object and row. Chosen variant: the package applies it itself, so no caller can hold an incomplete
    document: `ParseDocument`/`New`/`UnmarshalJSON` complete the content, `AttachSchema` completes what it accepts, `Set` and
    `AddRow` complete the value they store and an object they create on the way (one level, by schema lookup), `ApplyPatch`
    completes the result before it commits, `Remove` of a property sets it to null in place. No exported method; completion
    is idempotent and appends missing properties in schema order without moving any. Unset object or list properties
    stay `null` (not an object of nulls) until something is written below; a list never gets rows; a null row stays null.
    Cost (benchmarks, 3 runs, same machine): `Get`/`Set`/`SetPath` unchanged (about 250 and 245 ns, 400 ns coerced);
    `ParseDocument` unchanged within noise; `ApplyPatch` one field 23.5 to 33 microseconds (whole-document walk);
    add row patch 50 to 66 microseconds; `AddRowAndDelete` 0.9 to 1.3 microseconds (a row gets 7 nulls); `CheckShape` unchanged.
22. **Typed readers are `AsString`, `AsBool`, `AsInt`, `AsFloat`, `AsNumber`, `AsDecimal`**; `Value.String() string` is the JSON
    text (`<missing>` for nothing, `<error: ...>` for a failed read), so `fmt` prints a Value; `Text()` stays the scalar text.
23. **Attaching the schema.** `Document.AttachSchema(*Schema) error` (content is coerced as `Set` does, completed; a mismatch
    returns a `*PathError` and leaves the document unchanged; another schema is an error; the same schema is a no-op) and
    `Document.Configure(opts...)` (strict, report, allow-unknown; not the schema). `DataMutator.NewFormData(dataType)`
    makes a complete document with the schema attached; `AddFormData` attaches it (`api.DocumentSource.Adopt`) and fails with
    an error naming the data type and the first problem. `saveWork` adopts added documents again (idempotent).
