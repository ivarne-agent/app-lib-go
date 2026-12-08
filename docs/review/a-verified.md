# Review A, verified against HEAD a1ae51d

Method: every finding was checked on the current tree in a scratch copy of the module (Go 1.27.3), with throwaway tests
(not committed). Paths are current. Reviewer severity is from `a-public-packages.md`: bug (A1-A10), design (A11-A16), smell
(A17-A23, A26), nit (A24, A25). Fix size: S under an hour, M a few hours, L more.

Two facts that change the weight of several findings:

- `RunValidators` exists in `app/hooks_run.go:98` but **no handler calls it** (validation is M2). A2, A4, A7 and A25 are
  therefore real but latent until M2 wires validators in.
- The handlers always hand stored data elements with ids to the hooks, so A5 part 2 and A9 are only reachable from
  hand-built `DataWork`/`DataWrite` values (an app's own tests, a future `apptest`).

Totals: already fixed 2, confirmed 15, partly 6, needs owner decision 3, refuted 0 (parts of A8, A22, A23 are refuted, see
below).

## Summary table

| id | reviewer | verdict | reason | fix size |
| --- | --- | --- | --- | --- |
| A1 | bug | already fixed | `App.hooks` is wired into `api.Deps`; `Run` calls `CheckRegistrations`; proven through HTTP | none |
| A2 | bug | confirmed | `OnChangeOf` on a task validator never runs; `OnChangeOfData` on a data validator is ignored; check accepts both | S |
| A3 | bug | partly | layer 2 (declared paths vs schema) missing: confirmed; layer 1 (strict switch) needs a decision on how it is turned on | M / owner |
| A4 | bug | confirmed | validator can `Set` on the handler's `Previous` | S |
| A5 | bug | confirmed | `Previous().Binary` of a removed element fails while `FormData` works; created element without id (latent) | S |
| A6 | bug | confirmed | decoded `PatchOperation` applies the cached value, not `Value` | S |
| A7 | bug | confirmed | `validation.Dotted` guesses row indexes and accepts `~2`; contradicts design | M |
| A8 | bug | partly | data type rule differs (`appLogic:{}` passes the hook check, handler ignores it): confirmed; serviceTask acceptance is deliberate | S (rule) / M (reader) |
| A9 | bug | confirmed | `ChangedPaths(nil, d)`, `d.Equal(nil)`, `DataWrite.Changed` with nil `Previous` panic | S |
| A10 | bug | confirmed | `1e400` accepted for a number; overflow check is dead code | S |
| A11 | design | needs owner decision | end state is correct; split follows the documented `Set(nil)` rule (formdata notes 10) | M |
| A12 | design | partly | `ErrOutcomeNotSupported`, `noLoss`, wrappers gone; aliases of internal types, `DataTypeInfo`, `DataElementID` remain | S |
| A13 | design | already fixed | registry is a field; map and mutex gone (residual: `Run` on zero `App` panics) | none |
| A14 | design | needs owner decision | `fmt.Sprint(Value)` prints pointers; rename conflicts with the design sketch | S (mechanical) |
| A15 | design | confirmed | numeric object key read as row index; `Path.Overlaps` is the right home | S-M |
| A16 | design | needs owner decision | options are per parse today (2 call sites); a `Model` is an API choice | M |
| A17 | smell | confirmed | same switch twice; the divergence is message-only, not accept/reject | M (low value) |
| A18 | smell | confirmed | 4 walkers; the index rule exists 3 times and the copies disagree on `01` and 10 digits | S (rule) / M |
| A19 | smell | confirmed | real duplication; embedding `DataContext` breaks composite literals | S (partial) |
| A20 | smell | confirmed | `unit`/`previous` duplicate 5 methods; the copies disagree on removed elements (A5) | M |
| A21 | smell | confirmed | all five duplicates exist | S |
| A22 | smell | partly | boilerplate, reorder and cost confirmed; the proposed `,unknown` tag does not exist, `,embed` does and works | M |
| A23 | smell | partly | duplicate `org/app` check confirmed; helpers are public API; the `app/data.go` claim is wrong | S |
| A24 | nit | partly | 3 of 7 remain (validation source comment, `emit` comment, `ErrNotContainer`) | S |
| A25 | nit | partly | recompute is real, costs 9 us; not worth a version counter | S (hoist only) |
| A26 | smell | confirmed | no HTTP-level hook test, no regression tests for A2/A5/A6, 3 lint hits remain | S |

## Findings

### A1 - already fixed

Fixed by the integration step: `app/app.go:135-149` builds `a := &App{...}` first and passes `Hooks: a.registry()`;
`App.hooks` is a field (`app/app.go:65`); `withHooks` is gone; `Run` calls `CheckRegistrations` first
(`app/app.go:177-180`).

Proof through the HTTP handler: scratch test in package `app` that builds `app.New(...).Handler()` over the Storage and
platform fakes (a test-only hook that overrides `platformClients` after `newPlatformClients`; kept at
`/tmp/claude-1000/-home-agent-code/1452c7fc-41c9-40a1-a0d4-62990c69f2a6/scratchpad/verify-a/zz_e2e_test.go.txt`), real JWT,
XSRF, `POST instances` then `PATCH data`:

```
TestE2EHooksRun: instantiate hook ran 1; stored: {"navn":null,"etternavn":null,"alder":77,...}
PATCH 200; data hook ran 1, task hook 1; stored: {"navn":"Ola","etternavn":"FRAHOOK","alder":77,...}
TestE2EStartupCheckReportsBadRegistration:
  OnDataWrite("skjemaa"): no data type with that id in applicationmetadata.json
  Task("Task_9"): no task with that id in process.bpmn (tasks: [Task_1])
  Run -> "hook registrations: ..." (same text, returned before listening)
```

`internal/api/outcome_test.go` does not prove this: it uses `recordingHooks`, a fake. The only app-level tests are
`TestRunReturnsRegistrationErrors` and the sealing tests, none of which sends a PATCH (see A26).

### A2 - confirmed

Tests (copied from the reviewer, run on the current tree):

```
task validator with OnChangeOf did not run though soker.postnummer changed      (RunValidators, incremental)
startup check: <nil>                                                            (check accepts it)
OnChangeOfData on a data type validator ignored: ran although verge.fnr did not change
```

Cause unchanged: `app/hooks.go:93-117` (one `ValidateOption` type), `app/hooks_run.go:125` reads `relevant[""]`,
`app/hooks_run.go:150` calls `taskRelevant` which asks for data type `""`. Latent until M2.

Proposed change: two option types, `OnChangeOf` returns `DataValidateOption`, `OnChangeOfData` returns
`TaskValidateOption`, both setting the same `validatorOpts`. Correct and smallest. It changes the signatures of
`App.Validate` and `Task.Validate` (callers in `app/hooks_example_test.go`, `app/hooks_validate_test.go`,
`examples/form-app/main.go` keep compiling because they already use each option on the right method). Dropping `set` for
`relevant != nil` is fine. Size S.

### A3 - partly

Confirmed (layer 2): `a.Validate("x", fn, OnChangeOf("soker.postnumer.typo"))` passes `checkHooksFromFiles` with nil; the
check (`app/hooks.go:296-337`) never opens a schema. The design (`form-data-document.md`, "2. Declared paths") says a wrong
path stops the app from starting, and that layer 2 "comes with the registrations that take paths"; those exist now.
Schemas are reachable: `Files.Model(id).JSONSchema` (`internal/appfiles/files.go:184`), `formdata.ParseSchema`,
`Schema.Lookup(Path)` (`formdata/schema.go:360`).

Not a defect on its own (layer 1): `WithStrict`/`WithReport` exist and are tested but nothing in the runtime sets them.
The design wants strict "locally through studioctl and in the `apptest` package"; neither exists, and no switch is
defined. Owner decision: how the runtime learns it is local (environment `Development`, an `APP_` variable, or an option on
`app.New`).

Proposed change for layer 2: `hooks.check` takes `map[string]*formdata.Schema`; for each `OnChangeOf`/`OnChangeOfData`
path run `Parse` + `Lookup`; report with the registration site. Needs A2 first (the data type of a path is then known from
the option type). Size M. Strict mode: separate, owner decision.

### A4 - confirmed

```
validator changed handler's Previous: poststed="Bergen"       (RunValidators, v.Previous.Set(...))
```

`app/hooks_run.go:129` passes `Previous: prev` straight from `api.ChangedData`. Latent until M2. Proposed change (clone,
cached in `prevView`) is correct and small; the `Document.ReadOnly()` alternative is better long term but is an API
addition (M). Do the clone now.

### A5 - confirmed

Part 1:

```
Previous().FormData of removed e-sum: err=<nil>;  Previous().Binary of removed e-vedlegg: data element not found: "e-vedlegg"
```

`previous.Binary` (`app/data.go:293`) delegates to `unit.Binary`, which uses `find` and rejects removed elements;
`previous.FormData` (`:262`) does not. The `previous` copy is the correct one for "state before"; `unit.find` is correct for
the current state. Part 2 (latent, hand-built work only):
`Created[0].DataElement.ID not the temp id: data element not found: ""`. Fix as proposed: `previous.Binary` loads through the
loader without `find`; `in.Created` from the unit's state. Simpler for part 2: `newUnit` copies `w.Changed` and writes the
assigned id back, and `Instantiated` builds `Created` from `u.w.Changed` (`app/hooks_run.go:31`). Size S.

### A6 - confirmed

```
BUG: ApplyPatch used the cached value, not Value: {"a":1}      (decoded op, then ops[0].Value = json.RawMessage("2"))
```

`formdata/patch.go:62` (`value *node`), `:150` (re-validate only when nil). No code in the module mutates `Value` after
decoding, so latent. Proposed change (drop the cache, parse in `ApplyPatch`) is correct and removes the side effect on the
caller's slice. One parse per op is cheap next to the atomic `root.clone()`. Size S.

### A7 - confirmed

```
validation.Dotted(/years/2020/sum) = "years[2020].sum"; formdata Resolve->Dotted = "years.2020.sum"
validation.Dotted(/a~2b) = "a~2b"    (ParsePointer rejects it)
```

`validation/validation.go:102-136`. The doc comment of `Dotted` documents the guess, but `design/form-data-document.md`
("Because of the second row...") says it must not be one, so the code contradicts an owner decision, and the reviewer's fix
is the one the design asks for. Latent (validators not run). Proposed change is right in principle: keep the raw pointer in
the issue and normalise in the runner with `doc.Resolve`. Caveats: `Error(path, key)` builds `Field` at construction and
`validation_test.go` pins that; a task validator without `DataElementID` has no document, so a fallback is needed (keep the
current guess there, or leave the pointer). Cheap partial fix: make `dottedFromPointer` reject invalid escapes. Size M.

### A8 - partly

Confirmed (data type rule): three readers of "is form data". Test:

```
{"appLogic":{}}              isForm=false hasLogic=false   check (HasAppLogic): passes
{"appLogic":{"classRef":null}} isForm=false hasLogic=false  check: passes
```

Sites: `app/hooks_startup.go:25` (non-null `appLogic`), `internal/api/instances_model.go:41` (`classRef != ""`),
`internal/api/index.go:303` (`classRef != nil`). An `OnDataWrite` on such a data type passes the startup check and never
runs. The two handler rules also differ on `"classRef": ""`.

Refuted (tasks): `taskIDs` accepting `serviceTask` is pinned by `TestCheckHooksFromFiles` (`Task_2` is a
`bpmn:serviceTask` and must pass). A user data write never has a service task as current task, so the mismatch is harmless.

Proposed change (new `internal/appfiles` reader) is medium and touches three packages. Smaller fix for the real defect:
`checkHooksFromFiles` reads `classRef` and requires it non-empty (3 lines, `app/hooks_startup.go` only). Do that; do the
shared reader only if more consumers appear.

### A9 - confirmed

```
PANIC ChangedPaths(nil, doc): nil pointer dereference     (formdata/diff.go:14)
PANIC doc.Equal(nil): nil pointer dereference             (formdata/document.go:114)
(&DataWrite{Data: d}).Changed("x") -> nil pointer dereference   (app/hooks.go:50)
```

Reachable by app test code, not by handlers. Proposed change is right: nil `prev` means everything is new; for
`DataWrite.Changed` with nil `Previous`, treat as `DataValidation.Changed` does (every path counts as changed).
Size S, files `formdata/diff.go`, `formdata/document.go`, `app/hooks.go`.

### A10 - confirmed

```
Set("n", json.Number("1e400")) on a number property: nil;  CheckShape after patch: []
strconv.ParseFloat("1e400") -> +Inf, err = value out of range (ErrRange);  "1e-400" -> 0, nil
```

`formdata/convert.go:177` tests `err == nil && IsInf`, which cannot be true. `value.go:129` has the same dead comparison
(harmless). Proposed `errors.Is(err, strconv.ErrRange)` is right (it only rejects overflow, not underflow). Adding it to
`CheckShape` makes patch and `Set` agree; patch input of `1e400` is then a 422 instead of stored. Size S.

### A11 - needs owner decision

Accurate: `Set(nil)` removes a non-nullable scalar (`formdata/document.go:333-340`), and `fillNulls`/`shapeProblems`
(`internal/api/data.go:34-90`) compensate. End to end the result is right: a hook doing `Set("alder", nil)` ends with
`"alder":null` in Storage (tested via HTTP; the key moves to the end, already noted in `docs/m1-result.md`). Inside the hook
the property reads as missing (`IsNull()` false, `IsEmpty()` true) until the save step.

The `Set(nil)` rule is a documented decision (`docs/m1-formdata-notes.md` item 10, ".NET default value behaviour"), so the
reviewer's fix reverses a recorded choice. Options: (a) keep the rule and move `fillNulls` into `formdata` as
`Document.FillNulls` (no semantic change, M); (b) change `Set(nil)` to store null and `CheckShape` to accept nulls
(semantic change, update notes 10 and 15 and tests, M).

### A12 - partly

Already fixed: `ErrOutcomeNotSupported`, `noLoss`, the `RunInstantiation`/`RunDataWrite` wrappers (the methods are
`Instantiated`/`DataWritten` now), the seam types live in `internal/api/hooks.go`.

Remains: `app/data.go:71-75` re-exports `DataOutcome`, `AddedData`, `UpdatedBinary` as aliases of `internal/api` types
(visible in `go doc ./app`, nameable by nobody outside the module, returned by no public method); `DataTypeInfo`
(`app/hooks.go:289`) is exported but used by the unexported check and tests only; `DataElementID = string` adds no type
safety. Proposed change: delete the aliases and use `api.*` inside `app`, unexport `DataTypeInfo`, decide on
`DataElementID`. Size S, files `app/data.go`, `app/hooks.go`, `app/hooks_run.go`, `app/hooks_startup.go`, tests (3
references).

### A13 - already fixed

`hooks` is a field of `App` (`app/app.go:65`, `app/hooks.go:161`), `registriesMu`/`registries` are gone, `var a App` in tests
works via `a.registry()`. Residual nit: `var a App; a.Run(ctx)` panics with a nil dereference (`a.files` nil in
`CheckRegistrations`) instead of the error proposed. S, `app/app.go`; fold into any A-group app change.

### A14 - needs owner decision

Accurate:

```
fmt.Sprint(doc.Get("a")) = {0x2f617e2d260 0x2f617e4f0e0 {[{1 a 0}]} <nil> <nil>}
```

`Value.String() (string, bool)` (`formdata/value.go:89`) is not a `fmt.Stringer` and clashes with `Path.String()` and
`Document.String()`. But `design/hooks.md` and `form-data-document.md` write `.String()` for the typed reader, and ~28 call
sites use it. Options: (a) rename the reader (`Str`/`AsString`) and make `Text()` the `String() string`, updating design
text, example and tests; (b) keep the names and add a `Format` method so `%v` prints the JSON. (a) is cleaner, mechanical
(S), but is a change to an owner-sketched API.

### A15 - confirmed

```
changed paths [a.2.b]; Changed("a.b") = true   (a is an object with key "2", not a list)
```

`app/task.go:109-148` (`touches`, `tokens`, `isIndex`, `related`). Over-reports for numeric object keys and uses its own
index rule (A18). A false positive only runs a hook once more, so low impact. Proposed `Path.Overlaps` in `formdata` is the
right home (segments have `segKey`/`segIdx`). Size S-M; app change depends on the formdata one.

### A16 - needs owner decision

Accurate but small today: `schemaOpts` has two call sites (`internal/api/data.go:168`, `instances.go:266`), nobody sets
`WithStrict`/`WithReport`/`WithAllowUnknownProperties` (A3). One more real point: a document an app builds with
`formdata.New()` for `AddFormData` has no schema, so no coercion or strictness. Options: (a) a per-data-type `formdata.Model`
created at startup (cleaner, M, API change to `New`/`ParseDocument` callers); (b) keep options and let the runtime attach
the schema to documents passed to `AddFormData` (small, no API change). Decide together with the strict switch of A3.

### A17 - confirmed (duplication), divergence overstated

`fit` (`formdata/convert.go:142`) and `shape` (`formdata/shape.go:38`) are the same kind switch with the same row, unknown
property and nullability rules. Reproduced: row `"altinnRowId": 5` is an error in both, with different text
(`has no property "altinnRowId"` vs `expected string, found number`); `1e400` is accepted by both (A10). I found no input
where one accepts and the other rejects except the intended one (`Set` coerces `"12"` to an integer, `CheckShape` does
not). So the "already disagrees" claim is about messages only. Both walkers are fuzzed. A merged walker (M) is a real
simplification but risks the byte-exact behaviour the fuzz targets guard; low priority.

### A18 - confirmed

Walkers: `Document.resolve` (`formdata/document.go:148`), `nodeAt` (`:463`), `Schema.Lookup`/`step`
(`formdata/schema.go:360`), `pointerTokens`+`lookupTokens` (`formdata/patch.go:208,228`), plus `app/task.go:126`. Index
rule: `parseIndex` (`formdata/path.go:132`, 9 digits, leading zero accepted) with the leading-zero rule re-added at
`path.go:122` and in `arrayIndex` (`patch.go:221`, a wrapper that calls `parseIndex`, so 3 copies of the rule, not 4),
`validation/validation.go:124`, `app/task.go:133`. The copies disagree (test):

```
token        app.isIndex   validation.Dotted        formdata.ParsePointer
01           true          "a.01" (key)             key
1234567890   true          "a[1234567890]" (row)    key (more than 9 digits)
```

`Lookup` letting a dotted name descend into list items is documented and intended (dotted paths omit row indexes), so that
part of "drift" is by design. Cheap fix: one `isPointerIndex` in `path.go` used by `patch.go`, and A7/A15 remove the
`validation` and `app` copies (S). Replacing `pointerTokens` with segment walking and splitting `resolve` is M and optional.

### A19 - confirmed

`DataWrite` (`app/hooks.go:37`) and `DataValidation` (`:58`) share 7 fields; their `Changed` differ exactly on nil
`Previous` (A9: `DataValidation` is the correct copy). Five registration structs (`hooks.go:141-156`, `task.go:23-32`);
five `fn == nil` checks (`hooks.go:219,238,259`, `task.go:44,59`, each with its own message); `callerSite(skip)` is always
called with 1 (`hooks.go:217,236,257,271`, `task.go:42,57`; also an `unparam` hit). Caveat on the proposal: embedding a
`DataContext` removes the struct-literal form `&DataWrite{Instance: ..., Data: ...}` (promoted fields cannot be set in a
composite literal), which the app's own tests use and A9 expects app authors to use. Do the part that pays: drop `skip`,
share one `changed` helper between the two types. Leave the rest. Size S.

### A20 - confirmed

`unit` (`app/data.go:96-238`) and `previous` (`:243-302`): `Instance`, `TaskID`, `Language` identical; `DataElements`,
`FormDataOfType` differ only in the filter and the error suffix; `FormData` differs in which document it returns. The copies
disagree on removed elements (A5): `previous.FormData` is right, `previous.Binary` wrong. The proposed single `view` is a
reasonable cleanup (M) but A5 is fixed without it; do A5 first, do A20 only if the file is touched again.

### A21 - confirmed

All five exist: `Row.Rows` (`formdata/document.go:633-648`) calls `listAt` then `resolve` again (and ignores the second
error) and repeats the loop of `Document.Rows` (`:563-577`); the "root must be an object" check is in `ParseDocument`
(`:65-78`) and `UnmarshalJSON` (`:97-107`); `sortedKeys` in `formdata/document.go:657` (`sort.Strings`) and
`app/hooks.go:338` (`slices.Sort`) are the same function; `newUUID` (`formdata/rowid.go:9-15`) and `newGUID`
(`internal/platform/storage/storagetest/fake.go:71-77`) are byte-identical. No behavioural difference between copies. Size S.

### A22 - partly

Confirmed: 17 types carry the alias + two methods (`instance/instance.go` 9, `dataelement.go` 4, `events.go` 4);
`Unmarshal` of a small instance is 16.6 us and 101 allocs; with extras the output is re-ordered:

```
in : {"id":"1/a","appId":"o/a","zz":1,"instanceOwner":{"partyId":"1"}}
out: {"appId":"o/a","id":"1/a","instanceOwner":{"partyId":"1"},"zz":1}
```

Refuted: the tag. `json:",unknown"` does not exist in the Go 1.27 `encoding/json/v2` (a field tagged so is an ordinary
member; "Extra":{} appears in the output). The working mechanism is an "embedded fallback" field:
`Extra map[string]json.RawMessage` with tag `json:",embed"`. Tested on this toolchain with plain `encoding/json` (v1 API)
and v2: unknown members are captured, nested types keep their own, known members keep struct order and extras follow
(`{"id":"1","appId":"o/a","inner":{"a":1,"q":9},"ID2":1,"zz":{"k":[1,2]}}`). The field name and type stay, so the public API
does not change. Caveat: v1 honouring `embed` is a property of this toolchain (v1 implemented on v2); `go.mod` already says
`go 1.27`. `DataElement`'s `IsRead: true` default still needs a small `UnmarshalJSON` with one alias. Size M, files
`instance/*.go` only.

### A23 - partly

Confirmed: `strings.Cut(id, "/")` with `org == "" || app == "" || strings.Contains(app, "/")` is written twice,
`internal/appfiles/documents.go:56` and `internal/authorization/request.go:75` (same condition, different error text).
`SplitID`, `GUID`, `AppName`, `DataElementsOfType` (`instance/instance.go:59-99`) are used only by their tests.

Refuted: `app/data.go` does not hand-filter what `DataElementsOfType` returns; `unit.FormDataOfType` filters the unit's own
state (added elements included, removed ones excluded), which `DataElementsOfType(i.Data)` cannot give.
Deleting the public helpers is an API choice for the owner (an app author may call `in.GUID()`); the shared
`SplitAppID` is the small, safe part. Size S, files `instance/instance.go`, `internal/appfiles/documents.go`,
`internal/authorization/request.go`.

### A24 - partly

Fixed since: `app/app.go` "hook registry sets it from an Option" (comment gone), `checkHooks` "app.New or Run calls"
(correct now), the history comment on the registry, and the example registers hooks (`examples/form-app/main.go`).
Remain:

- `validation/validation.go:158`: "source ... null when empty" but `Source` is a plain `string` and marshals `"source":""`
  (pinned by `validation_test.go:49`). Fix the comment (and keep the output).
- `formdata/diff.go:20`: the `diffNodes` comment sits above `emit`.
- `formdata/errors.go:21`: `ErrNotContainer` says "no children, such as a string" with message "not an object"; it is also
  returned for a key under an array. Reword.

Size S, three files.

### A25 - partly

True: `DataWrite.Changed` diffs per call (`app/hooks.go:55`); `RunValidators` diffs per registration
(`app/hooks_run.go:125`). Measured `BenchmarkChangedPaths`: 9.4 us on the 330-field document. Ten questions cost 94 us per
request, below noise next to one Storage call. A version counter on `Document` is not justified. Only the hoist in
`RunValidators` is worth doing, together with M2. Size S.

### A26 - confirmed

Current state: no test sends a PATCH or an instantiation through `app.New(...).Handler()` with a registered hook
(`app/app_test.go` has none; `internal/api/outcome_test.go` uses fake hooks); no test of `OnChangeOf` on a task validator or
`OnChangeOfData` on a data validator (existing tests use each on the right method only); no test of `Previous()` after
`Remove`; no test of a mutated decoded `PatchOperation`. Still present: `app/hooks_test.go:496` (`strings.Count(... "hooks_test.go:") != 6`),
`:58` unused field `summary`, `:515` SA4000 (golangci-lint output: `SA4000`, `field summary is unused`). The A1 proof above
is the missing end-to-end test; the in-repo version needs a way to inject the platform fakes into `app.New` (an unexported
test hook, or an `Option` such as `withPlatform` in a `_test`-only file). Size S.

## Fix list

Groups touch disjoint files and can run in parallel. Inside a group the order is the order listed.

### Group F1: `formdata/patch.go`, `formdata/diff.go`

1. A6: remove `PatchOperation.value`, parse in `ApplyPatch` (`patch.go`). Test: mutate decoded `Value`.
2. A9 (diff part): nil `prev`/`next` in `ChangedPaths` (`diff.go`).
3. A24 (diff.go comment on `emit`).
4. A18 (cheap part, patch side): use the shared `isPointerIndex` from F2 in `arrayIndex`. Runs after F2 step 3.

### Group F2: `formdata/document.go`, `convert.go`, `shape.go`, `value.go`, `path.go`, `errors.go`, `internal/platform/storage/storagetest/fake.go`, new `internal/uuid`

1. A10: `errors.Is(err, strconv.ErrRange)` in `convert.go:177` and in `CheckShape` (`shape.go`); delete the dead test in
   `value.go:129`. Tests for `Set` and patch+`CheckShape` with `1e400`.
2. A9 (Equal part): `Document.Equal(nil)` (`document.go:114`).
3. A18 (rule): one `isPointerIndex` next to `parseIndex` in `path.go`.
4. A15 (formdata part): `Path.Overlaps` in `path.go`. Unblocks G1-app step A15.
5. A21: `rowsAt`, `parseRoot`, `slices.Sorted(maps.Keys(m))` in `document.go`; `internal/uuid.New()` used by `rowid.go` and
   `storagetest/fake.go`.
6. A24 (`errors.go` ErrNotContainer wording).
7. Optional: A17 (merged walker in `convert.go`/`shape.go`), A18 (resolve split).

### Group V: `validation/validation.go`

1. A24: fix the `source` comment (line 158).
2. A7: keep the raw path in the issue, remove `dottedFromPointer`, reject invalid escapes; export what the runner needs.
   The runner half is in group APP (`hooks_run.go`), after this step.

### Group I: `instance/*.go`, `internal/appfiles/documents.go`, `internal/authorization/request.go`

1. A23: `instance.SplitAppID`, used by the two internal sites.
2. A22: `Extra map[string]json.RawMessage` with `json:",embed"`, delete `extra.go` and the aliases; keep a small
   `DataElement.UnmarshalJSON` for `IsRead`. Keep the instance tests; add a key-order test.

### Group APP: `app/*.go`, `examples/form-app/main.go`

Order matters inside this group (they share files):

1. A2 (`hooks.go`, `hooks_run.go`, `task.go`): two option types. Everything below that touches validator options depends on it.
2. A4 (`hooks_run.go`): clone `Previous` for validators.
3. A5 (`data.go`, `hooks_run.go:31`): `previous.Binary` without `find`; `newUnit` writes assigned ids into its copy of
   `w.Changed` and `Instantiated` reads `Created` from it.
4. A9 (app part, `hooks.go`): `DataWrite.Changed` handles nil `Previous` like `DataValidation.Changed`.
5. A8 (rule, `hooks_startup.go`): require a non-empty `classRef`.
6. A3 layer 2 (`hooks.go`, `hooks_startup.go`, `app.go`): path check at `CheckRegistrations`, after step 1.
7. A12 (`data.go`, `hooks.go`, `hooks_run.go`, `hooks_startup.go`): drop aliases, unexport `DataTypeInfo`.
8. A15 (app part, `task.go`): `touches` via `Path.Overlaps`; delete `tokens`, `isIndex`, `related`. After F2 step 4.
9. A7 (runner part, `hooks_run.go` `appendIssues`): normalise with `doc.Resolve`. After group V step 2.
10. A13 residual: `Run` on a zero `App` returns an error. A19 (drop `skip`, shared `changed`). A25 hoist.
11. A26 (`app_test.go`, `hooks_test.go`, `hooks_validate_test.go`): end-to-end hook test through `Handler()`, regression
    tests for A2/A5, remove `summary`, fix SA4000, replace the `Count != 6` assertion with the expected registrations.
    Written last so it covers the final API; the E2E part can start immediately.

A20 only if `data.go` is reworked anyway.

### Needs owner decision before any work

A3 (strict switch), A11 (null semantics), A14 (`String()` naming), A16 (`Model`), A23 (delete public helpers).

### Ranking of confirmed items by importance

A2, A26, A3 (layer 2), A4, A5, A7, A8 (rule), A6, A10, A9, A22, A21, A19 (partial), A18 (rule), A15, A20, A17, A24, A25, A23.
