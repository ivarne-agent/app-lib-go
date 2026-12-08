# Review A: public packages (`formdata`, `validation`, `app`, `instance`, `examples/form-app`)

Reviewed: frozen checkout `.worktrees/app-lib-go-review`, commit 8825386, Go 1.27.3. Paths below are relative to the
module root. "Confirmed" means a throwaway test was run in a copy of the module (the tests are kept in
`/tmp/claude-1000/-home-agent-code/1452c7fc-41c9-40a1-a0d4-62990c69f2a6/scratchpad/review-a/`); `go vet` is clean,
`go test` passes, `golangci-lint` (unused, unparam, staticcheck) was run on the four packages.

## Summary

1. `formdata` is the strongest part: careful, well tested, no panics on input; its smells are internal duplication (two type checkers, four path walkers) and an API that fights its only caller over null.
2. The hook API in `app` is well designed on paper but **not wired**: registered hooks never reach the handlers and the startup check never runs (A1). Every hook test calls the registry directly, so nothing noticed.
3. Several confirmed bugs sit in the hook runner's edges: interchangeable validator options that silently disable validators (A2), a shared mutable `Previous` handed to validators (A4), an inconsistent `Previous()` accessor (A5).
4. Duplication across package boundaries is the main structural smell: "is this a form data type", BPMN task reading, pointer-token/index detection, UUID generation and sorted map keys each exist two to four times, and some copies disagree.
5. `instance` and `validation` are small and sound; `instance`'s hand-written unknown-property preservation (15 copies of the same boilerplate, plus reflection) can be replaced by `encoding/json/v2`.

## Findings

Severity counts: bug 10, design 6, smell 8, nit-worth-fixing 2.

### A1 — bug — Registered hooks never run; the startup check never runs (confirmed)

- `app/app.go:68-75`, `app/app.go:146`, `app/app.go:159-193`, `app/hooks.go:170-185`, `app/hooks.go:317-321`
- `options.hooks` is only set by `withHooks`, which nothing calls (`golangci-lint`: `app/app.go:75:6: func withHooks is unused`). `api.New` therefore always gets `Hooks: nil` and falls back to `noHooks`. Every `a.OnDataWrite`, `a.Validate`, `a.OnInstantiate` and `a.Task(...)` registration lands in the package-level `registries` map and is never consulted. `checkHooks`/`checkHooksFromFiles` are called only from tests, so a typo in a data type or task id is never reported, contrary to `design/hooks.md` ("Startup checks (returned from `a.Run`)") and to the doc comments on `App.OnDataWrite`/`App.Validate` ("this is checked at startup").
- Why it matters: the public hook API is a no-op in a running app, silently. The example app registers no hooks, and every hook test calls `a.registry().Run…` directly, so neither caught it.
- Change (small): add `hooks hooks` to `App`, build `a := &App{…}` before `api.New` and pass `Hooks: &a.hooks` (see A13 for the field); call `a.registry().check(...)` at the top of `Run` (and from a new exported `(*App) Check() error` that test helpers call when they use `Handler()` without `Run`); delete `withHooks`, `options.hooks` and the comment at `app/app.go:68-75`. Add one end-to-end test through `New` + `Handler()` that PATCHes form data and asserts an `OnDataWrite` hook ran (A26).

### A2 — bug — `OnChangeOf` and `OnChangeOfData` are interchangeable and silently break validators (confirmed)

- `app/hooks.go:94-126`, `app/hooks_run.go:147`, `app/hooks_run.go:172`, `app/hooks_run.go:184-196`, `app/hooks.go:296-302`
- Both return `ValidateOption`, so both compile on both `App.Validate` and `Task.Validate`. `OnChangeOf` on a task validator stores the paths under data type `""`; `taskRelevant` asks `Changes.Touched("", p)`, which matches no element, so the validator **never runs in incremental validation** (test: changed `soker.postnummer`, `Task("Task_1").Validate(fn, OnChangeOf("soker.postnummer"))` does not run). `OnChangeOfData` on a data type validator is ignored: `touchesAny(…, relevant[""])` gets nil and runs on any change. The startup check skips `""` and accepts both.
- Change (small): two option types, `type DataValidateOption func(*validatorOpts)` returned by `OnChangeOf` and `type TaskValidateOption func(*validatorOpts)` returned by `OnChangeOfData`, so misuse does not compile. Drop the `set` flag by testing `relevant != nil`.

### A3 — bug — Design layers 1 and 2 for path checking are not implemented

- `app/hooks.go:268-306` (check), `formdata/document.go:27-36` (strict options), `design/form-data-document.md` "Checking path strings against the JSON Schema"
- The design says declared paths (`app.OnChangeOf("applicant.age", …)`) are checked against the schema in `a.Run` and "a wrong path here stops the app from starting", and that strict mode is on locally/in tests and an unknown path is logged once in production. The check validates only data type ids; nothing in the module calls `WithStrict` or `WithReport`; there is no "log once" mode. A typo in an `OnChangeOf` path makes the validator never run incrementally, with no signal (from reading).
- Change (medium): `hooks.check` takes the parsed schemas (`map[string]*formdata.Schema`) and runs `schema.Lookup(path)` for each `OnChangeOf`/`OnChangeOfData` path, reporting `*PathError` with the registration site. Strict mode: see A16 for where the switch belongs.

### A4 — bug — Validators get the handler's own `Previous` document (confirmed)

- `app/hooks_run.go:137`, `app/hooks_run.go:150-151`, `app/hooks.go:56-66`
- `DataValidation.Data` is a private copy, as documented, but `DataValidation.Previous` is `api.ChangedData.Previous` itself. A validator calling `v.Previous.Set(...)` changes the document the handler later compares against to decide what to save (test: `poststed` became `"Bergen"` in the fixture's `prev`). The doc comment of the accessor ("read-only in effect: … private copies") is untrue for this field.
- Change (small): hand validators `prev.Clone()` (cache it in `state.prevView`, already used by `previous.FormData`), or better, add the read-only view from the hooks notes' open question 1 (`formdata.Document.ReadOnly()`) and use it for both fields instead of copies.

### A5 — bug — `Previous()` accessor is inconsistent after `Remove`; created elements keep an empty id (confirmed)

- `app/data.go:292-304` vs `app/data.go:323-332`; `app/hooks_run.go:55-58`; `app/data.go:141-155`
- `previous.FormData` looks the element up in `byID` directly, `previous.Binary` delegates to `unit.Binary`, which calls `find` and rejects removed elements. After `d.Remove("e-vedlegg")`, `Previous().FormData` of a removed form element works but `Previous().Binary` of a removed attachment fails with `ErrDataElementNotFound`, although the element existed before the request.
- Second, smaller gap: `newUnit` gives a changed element without id a `pending-N` id in its own `state`, but `RunInstantiation` fills `in.Created` from the original `w.Changed`, so `in.Data.FormData(ctx, in.Created[0].DataElement.ID)` fails with `not found: ""`. Today's handler passes stored elements with ids, so it is latent.
- Change (small): give `previous` its own `binary(ctx, st)` that loads through the loader without `find`; build `in.Created` from the unit's `state` (`st.el`) instead of `w.Changed`.

### A6 — bug — `PatchOperation` caches its parsed value and ignores later changes to `Value` (confirmed)

- `formdata/patch.go:62`, `formdata/patch.go:105-131`, `formdata/patch.go:150-154`
- `UnmarshalJSON` stores the parsed value in the unexported `value`; `ApplyPatch` re-validates only when `value == nil`. Decoding `{"op":"add","path":"/a","value":1}` and then setting `ops[0].Value = json.RawMessage("2")` applies `1`. `ApplyPatch` also writes the cache into the caller's slice (`op.Validate()` on `&ops[i]`), a hidden side effect on input.
- Change (small): remove the `value` field; parse `Value` inside `ApplyPatch` (one `parseNode` per op is negligible next to the atomic clone). Keep `Validate()` as a pure check.

### A7 — bug — `validation.Dotted` guesses pointer tokens, contrary to the design and to `formdata` (confirmed)

- `validation/validation.go:102-137`
- The design says a pointer is resolved against the document or schema before it is spelled dotted, and that guessing is an error. `dottedFromPointer` turns every numeric token after the first into a row index: `/years/2020/sum` gives `years[2020].sum`, while `doc.Resolve("/years/2020/sum")` gives `years.2020.sum` for an object `years`. It also re-implements pointer unescaping with a `strings.Replacer` that accepts invalid escapes (`/a~2b` becomes `a~2b`; `ParsePointer` rejects it).
- Change (small): keep the path string as given in `Issue` (add an unexported `rawPath` or keep it in `Field`), and let the runner normalise it in `appendIssues` (`app/hooks_run.go:207`) with `doc.Resolve(path)` + `Dotted()`, where the document is at hand. Delete `dottedFromPointer`. For task validators, normalise against the document of `DataElementID` when set.

### A8 — bug — "Is this a form data type" and "which tasks exist" are decided three and two different ways

- `app/hooks_startup.go:25` (`appLogic` present and not null), `internal/api/instances_model.go:48` (`appLogic.classRef != ""`), `internal/api/index.go:303` (`classRef != nil`); `app/hooks_startup.go:35-56` (any element named `task` or `*Task`) vs `internal/api/instances_model.go:197-203` (only `<task>`)
- A data type with `"appLogic": {}` or no `classRef` passes the hook check but is not form data for the handlers, so its hooks never run. A `serviceTask` id passes the hook check but the handlers do not know the task (from reading).
- Change (medium): one reader in `internal/appfiles`, for example `Files.DataTypes() []appfiles.DataType` with `IsForm() bool` (classRef rule, as .NET) and `Files.Process() (*appfiles.Process, error)` with `TaskIDs()`. `app.checkHooksFromFiles`, `DataTypeInfo` and `taskIDs` go away; the handlers' `dataType`, `dataTypeLogic` and `bpmnDefinitions` use the same types.

### A9 — bug — Nil documents panic in exported functions (confirmed)

- `formdata/diff.go:14-16`, `formdata/document.go:114`, `app/hooks.go:48-53`
- `ChangedPaths(nil, doc)` and `doc.Equal(nil)` dereference nil. `DataWrite` is an exported struct an app test can build; `(&app.DataWrite{Data: d}).Changed("x")` panics, while `DataValidation.Changed` handles nil `Previous`. The package doc promises "does not panic on malformed input"; nil is not malformed input, but these are reachable from app code.
- Change (small): treat a nil `*Document` as missing in `ChangedPaths` (`var root *node; if prev != nil { root = prev.root }`) and in `Equal`; make `DataWrite.Changed` share `DataValidation.Changed` (A19).

### A10 — bug — The out-of-range checks for numbers are dead code (confirmed)

- `formdata/convert.go:177`, `formdata/value.go:130`
- `strconv.ParseFloat("1e400")` returns `+Inf` *with* `ErrRange`, so `err == nil && math.IsInf(f, 0)` is never true: `Set("n", json.Number("1e400"))` on a `number` property succeeds although the comment says it is refused. In `Value.Float` the `f > MaxFloat64` test is unreachable for the same reason (harmless there, since `err == nil` already fails).
- Change (small): `if _, err := strconv.ParseFloat(n.s, 64); errors.Is(err, strconv.ErrRange)`; add the same check to `CheckShape` so patch and `Set` agree (A17); delete the dead comparison in `Value.Float`.

### A11 — design — Null handling is split between `formdata` and the API layer, which works around it

- `formdata/document.go:335-340` (`Set(nil)` removes non-nullable scalars), `formdata/shape.go:43-47` (CheckShape rejects such nulls), vs `internal/api/data.go:28-75` (`fillNulls` re-adds every missing property as null through `ApplyPatch`, "because Document.Set removes a property instead of storing null") and `internal/api/data.go:79-90` (`shapeProblems` drops every CheckShape error on a null)
- The only production caller disagrees with both rules and builds JSON Patch operations to get around `Set`. A hook that does `Set("alder", nil)` removes the property, and the handler then puts the null back.
- Change (medium): decide once, in `formdata`: `Set(nil)` stores null; CheckShape accepts null everywhere (what the API already enforces, and what the .NET generator's nullable model properties do); add `(*Document).FillNulls()` (schema-driven, the current `collectNulls`) and delete `fillNulls`/`collectNulls`/`shapeProblems` from `internal/api`. Update `docs/m1-formdata-notes.md` items 10 and 15.

### A12 — design — Runtime-only types are exported from `app`, one of them exposing an internal type

- `app/data.go:69-105` (`DataOutcome`, `AddedData`, `UpdatedBinary`), `app/data.go:74` (`Changed []api.ChangedData`), `app/hooks_run.go:15` (`ErrOutcomeNotSupported`), `app/hooks.go:261-264` (`DataTypeInfo`), `app/data.go:15` (`DataElementID = string`)
- App developers never receive a `DataOutcome` (the runner methods are on the unexported `hooks`), yet it is in the public API and carries `internal/api.ChangedData`, which app code cannot name. `DataTypeInfo` serves only the unexported check. `DataElementID` is an alias, so it adds a name without adding type safety.
- Change (small): move `DataOutcome`, `AddedData`, `UpdatedBinary` into `internal/api` (the plan in `docs/m1-hooks-notes.md` already says so) without aliases in `app`; make `DataHooks` return the outcome and delete `ErrOutcomeNotSupported`, `noLoss`, `Instantiated`/`DataWritten` wrappers; unexport or delete `DataTypeInfo` (A8). Either make `DataElementID` a defined type or drop it and use `string`.

### A13 — design — The package-level registry map, and how to remove it

- `app/hooks.go:169-185`
- Known shortcut. Beyond keeping every `App` alive, it lets `var a App` (zero value, used in tests) work while `a.Run` on that value serves `http.DefaultServeMux` (nil handler).
- Change (small), in one step with A1: `type App struct { …; hooks hooks }`; `func (a *App) registry() *hooks { return &a.hooks }`; delete `registriesMu`/`registries`; in `New`, allocate `a` first and pass `&a.hooks` to `api.Deps.Hooks` (the registry fills after `New` returns, which is fine because it is read per request); `Task.h` stays a pointer into `a.hooks`. Make `Run` fail on a zero `App` (`if a.handler == nil { return errors.New("app: use app.New") }`).

### A14 — design — `Value.String()` is not a `fmt.Stringer`, and three readers overlap (confirmed)

- `formdata/value.go:89-94`, `formdata/value.go:144-155`, `formdata/value.go:62-67`
- `String() (string, bool)` hides the `Stringer` method, so `fmt.Sprint(doc.Get("a"))` prints `{0x2b58e642f260 0x2b58e645d0e0 {[{1 a 0}]} <nil> <nil>}`, in logs and error messages. `Path.String()` and `Document.String()` return `string`, so the same name means two things in one package. `Text()` already is the natural string rendering.
- Change (small): rename the typed reader to `Str() (string, bool)` (or `AsString`), rename `Text()` to `String() string`. Update `design/form-data-document.md` and `design/hooks.md` examples.

### A15 — design — `Path` has no matching API, so `app` re-implements it on strings

- `app/task.go:105-152` (`touches`, `tokens`, `isIndex`, `related`), `formdata/path.go:347-365` (`Path.Equal`)
- `app` turns paths into pointer strings and splits them to compare, with its own index detection (`Atoi` plus a `unicode.IsDigit` check that is redundant with `Atoi`). It treats a numeric object key as a row index, so `Changed("a.b")` is true for a change at `/a/2/b` where `2` is a property name (from reading). `Path.Equal` cannot help because `segTok` and `segIdx` differ.
- Change (small): add `func (p Path) Overlaps(q Path) bool` to `formdata` (same, above or below; a property in `q` not followed by an index matches any row), using the segment kinds. `touches` becomes `formdata.Parse` + `Overlaps`; delete `tokens`, `isIndex`, `related`.

### A16 — design — Document options are per parse, but they are per data type and per environment

- `formdata/document.go:20-40`, `formdata/document.go:46-52`, `internal/api/data.go:20-26` (`schemaOpts` helper)
- Schema, strictness, report hook and unknown-property policy are passed on every `ParseDocument`/`New`, copied by `Clone`, and nobody sets three of the four (A3). The caller has to re-assemble the same options everywhere.
- Change (medium): a `formdata.Model` (or fold into `Schema`) made once per data type at startup, `model := formdata.NewModel(schema, formdata.Strict(dev), formdata.Report(fn))`, with `model.Parse(b)` and `model.New()`; documents keep a pointer to it. Strict mode becomes one switch the runtime sets from the environment.

### A17 — smell — Two parallel type checkers: `fit` (Set) and `shape` (CheckShape) (confirmed divergence)

- `formdata/convert.go:142-228`, `formdata/shape.go:38-115`
- The same switch over `Kind` with the same rules (non-nullable scalars, whole numbers, unknown properties, the row-id exception, list-of-objects rows) is written twice and already disagrees: a row with `"altinnRowId": 5` is `ErrNotInSchema` ("has no property altinnRowId") from `Set` and "expected string, found number" from `CheckShape`; the range check exists only in `fit` (and is dead, A10).
- Change (medium): one walker `conform(n *node, t *Type, at []segment, isRow bool, coerce bool, report func(ShapeError) bool)` that coerces when `coerce` and reports otherwise; `fit` stops at the first report, `CheckShape` collects all. Scalar rules in one `scalarFits(n *node, t *Type) (fixed *node, msg string)`.

### A18 — smell — Four path walkers and four copies of the "is this token an index" rule

- Walkers: `formdata/document.go:148-239` (`resolve`), `formdata/document.go:463-482` (`nodeAt`), `formdata/schema.go:360-387` (`Lookup`/`step`), `formdata/patch.go:208-247` (`pointerTokens` turns a parsed `Path` back into strings, `lookupTokens` re-parses them), plus `app/task.go:138` (A15).
- Index rule: `formdata/path.go:204` (inline), `formdata/patch.go:221` (`arrayIndex`), `validation/validation.go:124`, `app/task.go:129`.
- Why: each walker has its own null, missing and kind handling, so behaviour drifts (for example `Lookup` lets a name after a list descend into items, `resolve` demands a row index). `resolve` is already cyclomatic complexity 50.
- Change (medium): keep the parsed `Path` in patch code (walk `segments`, using `segTok`/`segAppend`), replacing `pointerTokens`, `arrayIndex`, `equalTokens`; one `isPointerIndex(tok string) (int, bool)` next to `parseIndex`; A7 and A15 remove the copies in `validation` and `app`. Split `resolve` into `resolveToken(seg, base, typ)` and `completeRows(...)`.

### A19 — smell — Copy-pasted hook types and registration code in `app`

- `app/hooks.go:35-45` vs `app/hooks.go:56-66` (`DataWrite`/`DataValidation`: same 7 fields), `app/hooks.go:47-53` vs `app/hooks.go:68-72` (`Changed`), `app/hooks.go:142-156` + `app/task.go:23-32` (five registration structs of the shape `{fn, [opts,] site}`), five copies of the nil-fn check (`app/hooks.go:201`, `:218`, `:237`, `app/task.go:43`, `:56`), `app/hooks.go:137` (`callerSite(skip)` always gets 1, per `unparam`).
- Change (small): embed one `DataContext{Instance, DataElement, DataType, TaskID, Language string; Data, Previous *formdata.Document}` with one `Changed`/`ChangedPaths` in both structs; one generic `type reg[F any] struct{ fn F; opts validatorOpts; site site }` and a helper `func register[F any](h *hooks, kind string, fn F, opts ...) (reg[F], bool)`; drop the `skip` parameter.

### A20 — smell — The current and previous accessors duplicate each other

- `app/data.go:174-268` (`unit`) vs `app/data.go:270-332` (`previous`): `Instance`, `TaskID`, `Language`, `DataElements`, `FormDataOfType` are written twice with a different filter, and the "not found" error text differs (`in the previous state`).
- Change (small): one implementation parameterised by a predicate and a document selector, for example `type view struct{ u *unit; visible func(*state) bool; doc func(*state) *formdata.Document }`; `unit` and `previous` become two `view` values. This also fixes A5 by construction.

### A21 — smell — Small duplicates inside `formdata` and with other packages

- `formdata/document.go:563-577` vs `formdata/document.go:633-648`: `Row.Rows` resolves the same path twice (`listAt` then `resolve`) and rebuilds the same loop as `Document.Rows`. Extract `func (d *Document) rowsAt(p Path) ([]Row, error)` returning the resolved path from `listAt`.
- `formdata/document.go:65-78` vs `formdata/document.go:97-107`: the "root must be an object" check twice; extract `parseRoot(data) (*node, error)`.
- `formdata/document.go:657` and `app/hooks.go:308`: two `sortedKeys` generics; use `slices.Sorted(maps.Keys(m))`.
- `formdata/rowid.go:9-15` and `internal/platform/storage/storagetest/fake.go:71-77`: byte-identical UUID v4 generators. Move to `internal/uuid.New()`.
- Estimate: small.

### A22 — smell — `instance` unknown-property preservation: 15 copies of boilerplate, reflection, re-ordering (confirmed)

- `instance/extra.go:19-77`, every `*Plain` alias with its `UnmarshalJSON`/`MarshalJSON` in `instance/instance.go`, `instance/dataelement.go`, `instance/events.go`
- Each object is parsed twice, `jsonNames` reflects over the type on every call, and nested types repeat it per level (`Unmarshal` of a small instance: 17 µs, 101 allocs). When `Extra` is non-empty, `marshalExtra` round-trips through a map, so the whole object is re-emitted in alphabetical key order (`{"id":…,"appId":…,"zz":1}` becomes `{"appId":…,"id":…,…,"zz":1}`).
- Change (medium): Go 1.27 builds `encoding/json/v2` by default (as `formdata` already relies on for `jsontext`): an `Extra jsontext.Value `json:",unknown"`` (or `map[string]jsontext.Value`) field keeps unknown members natively and removes all aliases, methods and `extra.go`. Unverified: whether the v1 `json.Marshal` used by the Storage client honours `,unknown`; if not, the client switches to `json/v2` calls. The `IsRead: true` default stays as a small `UnmarshalJSONFrom` on `DataElement`, or a `*bool`.

### A23 — smell — `instance` helpers are unused while internal packages re-implement them

- `instance/instance.go:59-99` (`SplitID`, `GUID`, `AppName`, `DataElementsOfType`) are used only by their own tests. `internal/appfiles/documents.go:56` and `internal/authorization/request.go:75` each split `org/app` with a stricter rule than `AppName` (which accepts `"a/b/c"`); `app/data.go:229-244` filters data elements by type by hand.
- Change (small): one strict `instance.SplitAppID(id string) (org, app string, err error)` used by `appfiles` and `authorization`; delete `AppName`, `GUID` and `DataElementsOfType` unless a caller appears (an exported helper nobody uses is API to maintain).

### A24 — nit-worth-fixing — Doc comments that describe something else

- `app/app.go:68-75`: "The hook registry sets it from an Option it defines" — nothing does (A1). Also links `docs/m1-foundation-notes.md` from code.
- `app/hooks.go:317`: "checkHooks is what app.New or Run calls" — neither does.
- `app/hooks.go:169`: history narration ("until the App struct gets a field").
- `validation/validation.go:158-159`: says `source` is "null when empty"; `Source` is a plain `string` and marshals as `""` (confirmed). Use `ptr(i.Source)` or fix the comment.
- `formdata/diff.go:20`: the `diffNodes` comment sits on `emit`.
- `formdata/errors.go:21-22`: `ErrNotContainer` is documented as "goes through a value that has no children, such as a string", but its message is "not an object" and it is also used for a key on an array.
- `examples/form-app/main.go:14`: the package doc of `app` shows `//go:embed all:App`, the only example reads the working directory and registers no hooks; it is the place where A1 would have shown. Add one `OnDataWrite` and one `Validate` to the example.
- Estimate: small.

### A25 — nit-worth-fixing — `ChangedPaths` is recomputed on every question

- `app/hooks.go:48-53`, `app/hooks.go:70-72`, `app/hooks_run.go:147`
- `DataWrite.Changed(path)` diffs the whole document per call (about 9 µs for the 330-field benchmark document); a hook asking about ten fields does ten diffs, and `RunValidators` diffs once per validator registration of the same element. Correct, but quadratic in "questions × size".
- Change (small): in `RunValidators` compute the diff once per element before the registration loop. For `DataWrite`, cache the result keyed on a document version counter (`Document.version`, bumped by every mutator) so it stays live.

### A26 — smell — Tests that would pass if the code were wrong

- No test goes through `app.New`/`Handler()` with a registered hook (`app/app_test.go`), which is why A1 passes; all hook tests call `a.registry()` directly (`app/hooks_test.go:110` and others).
- No test of `OnChangeOf` on a task validator or `OnChangeOfData` on a data type validator (A2), of `Previous()` after `Remove` (A5), or of mutating a decoded `PatchOperation` (A6).
- `app/hooks_test.go:496`: `strings.Count(msg, "hooks_test.go:") != 6` asserts the number of sites rather than which registrations failed; it breaks if two errors share a line.
- `app/hooks_test.go:57`: fixture field `summary` is unused; `app/hooks_test.go:518`: `a.Task("T") != a.Task("T")` (staticcheck SA4000) reads like a tautology; write `t1, t2 := a.Task("T"), a.Task("T")`.
- Change (small): add the end-to-end hook test of A1 and the four regression tests (the scratch tests above can be adapted).

## Duplication clusters

| What is duplicated | Where | Proposed single home |
| --- | --- | --- |
| "Is this data type form data" | `app/hooks_startup.go:25`, `internal/api/instances_model.go:48`, `internal/api/index.go:303` (three different rules) | `internal/appfiles`: `DataType.IsForm()` (A8) |
| Reading task ids from `process.bpmn` | `app/hooks_startup.go:35`, `internal/api/instances_model.go:181-247` (disagree on `serviceTask`) | `internal/appfiles`: `Process.TaskIDs()` (A8) |
| Application metadata `dataTypes` structs | `app/hooks_startup.go:15-18`, `internal/api/instances_model.go:23`, `internal/api/index.go:294` | `internal/appfiles.DataType` |
| Type conformance rules | `formdata/convert.go:142` (`fit`), `formdata/shape.go:38` (`shape`) | one `conform` walker in `formdata` (A17) |
| Path walking | `formdata/document.go:148`, `:463`, `formdata/schema.go:360`, `formdata/patch.go:228`, `app/task.go:138` | `resolve` + segment-based patch walker; `Path.Overlaps` (A15, A18) |
| Pointer index-token rule | `formdata/path.go:204`, `formdata/patch.go:221`, `validation/validation.go:124`, `app/task.go:129` | `formdata.isPointerIndex` (A18) |
| Pointer to dotted conversion | `validation/validation.go:120`, `formdata/path.go:293` + `Document.Resolve` | `formdata`, called by the hook runner (A7) |
| UUID v4 in .NET form | `formdata/rowid.go:9`, `internal/platform/storage/storagetest/fake.go:71` | `internal/uuid` (A21) |
| Sorted map keys | `formdata/document.go:657`, `app/hooks.go:308` | `slices.Sorted(maps.Keys(m))` (A21) |
| `org/app` id split | `instance/instance.go:81`, `internal/appfiles/documents.go:56`, `internal/authorization/request.go:75` | `instance.SplitAppID` (A23) |
| Null filling / null acceptance | `formdata/document.go:335`, `formdata/shape.go:43`, `internal/api/data.go:28-90` | `formdata` (`Document.FillNulls`, one null rule) (A11) |
| Unknown-property preservation | 15 alias + method pairs in `instance/*.go`, `instance/extra.go` | `json/v2` `,unknown` field (A22) |
| Hook context structs and registration records | `app/hooks.go:35`, `:56`, `:142-156`, `app/task.go:23-32` | embedded `DataContext`, generic `reg[F]` (A19) |
| Accessor implementations | `app/data.go:174-268`, `app/data.go:270-332` | one `view` type (A20) |
| `Rows` construction | `formdata/document.go:563`, `:633` | `Document.rowsAt` (A21) |

## Good, keep as it is

- `formdata`'s core: an order-preserving tree that keeps number source text, parsed with `jsontext` (duplicate names, invalid UTF-8 and depth rejected), byte-exact round trip, and the documented "missing / null / present" distinction in `Value`.
- `Document.resolve` as a faithful, table-tested port of .NET `AddIndexToPath` (`formdata/resolve_test.go`), and `PathError` with the closest-property suggestion.
- Atomic `ApplyPatch` with error kinds that map one-to-one to 400/409/422, and the fuzz targets on paths, round trip and patches.
- `Decimal` kept small (no division, no dependency) and exact.
- The hook design itself: two shapes, registration sites captured with `runtime.Caller`, every registration mistake reported at once with `errors.Join`, `HookError` that keeps `errors.Is` working, and the per-request unit of work that loads lazily and saves by diff.
- `validation.Issue` as a plain value with copy-returning `With…` builders and a wire struct tested against the captured frontend exchange.
- `instance`'s decision to preserve unknown Storage properties (only the mechanism should change, A22).
