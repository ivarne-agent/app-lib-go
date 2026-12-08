# Fix log of the three verified reviews

Status of every finding id of `a-verified.md`, `b-verified.md` and `c-verified.md` (the clusters D1 to D18 are in the
last one), read from the code at the end of wave 2, not taken from earlier summaries. Wave 1 is commit `83a146d`, wave 2
is the work after it (consolidation across packages).

Statuses: **fixed in wave 1**, **fixed in wave 2**, **already fixed** (before wave 1), **refuted**, **waiting for owner
decision**, **not done** (with the reason). A finding with two parts has two statuses.

## Review A: public packages (`app`, `formdata`, `validation`, `instance`)

| id | status | note |
|---|---|---|
| A1 | already fixed | hooks are wired into `api.Deps`; `Run` calls `CheckRegistrations` |
| A2 | fixed in wave 1 | two option types, `OnChangeOf` for data type validators, `OnChangeOfData` for task validators |
| A3 | layer 2 fixed in wave 1; layer 1 fixed (owner decision 2026-12-08) | declared paths are checked against the schema at `CheckRegistrations`; strict mode is `APP_STRICT_FORMDATA` (default off), applied to every document handed to hooks; not strict: an unknown path is logged once per path at warn level |
| A4 | fixed in wave 1 | validators get a copy of `Previous` |
| A5 | fixed in wave 1 | `previous.Binary` works for removed elements; created elements get their assigned id |
| A6 | fixed in wave 1 | `ApplyPatch` parses the current `Value` |
| A7 | fixed in wave 1 | issues keep the raw pointer and the runner resolves it against the document (`Issue.NeedsResolve`) |
| A8 | rule fixed in wave 1; reader fixed in wave 2 | one rule, non-empty `classRef`, now `appfiles.DataType.IsFormData`; tasks come from the one BPMN reader |
| A9 | fixed in wave 1 | nil documents in `ChangedPaths`, `Equal` and `DataWrite.Changed` |
| A10 | fixed in wave 1 | `strconv.ErrRange` is the overflow test in `Set` and `CheckShape` |
| A11 | fixed (owner decision 2026-12-08) | `formdata` owns the stored shape (`formdata/complete.go`); `Set(nil)` stores null; `Remove` of a property nulls it; `CheckShape` accepts null; `Server.shape` and the `CheckShape` filter are deleted |
| A12 | fixed in wave 1 | aliases of the seam types, the exported `DataTypeInfo` and `DataElementID` are gone; wave 2 also removed `dataTypeInfo` |
| A13 | already fixed; residual fixed in wave 1 | `Run` on a zero `App` returns an error |
| A14 | fixed (owner decision 2026-12-08) | readers are `AsString`, `AsBool`, `AsInt`, `AsFloat`, `AsNumber`, `AsDecimal`; `Value.String() string` prints the JSON |
| A15 | fixed in wave 1 | `Path.Overlaps`; `app/task.go` no longer has its own index rule |
| A16 | fixed (owner decision 2026-12-08) | `AddFormData` attaches the data type's schema (`Document.AttachSchema`), `DataMutator.NewFormData` makes a document with it; no `Model` type; strict switch as A3 |
| A17 | not done | optional and low value: merging `fit` and `shape` risks the byte-exact behaviour the fuzz targets guard |
| A18 | rule fixed in wave 1; resolve split not done | one `isPointerIndex`; splitting `resolve` was optional |
| A19 | fixed in wave 1 | `callerSite` has no `skip`; `DataWrite` and `DataValidation` share `changed`; the embedding of a context was left out on purpose (it breaks composite literals) |
| A20 | fixed in wave 2 | `previous` embeds the unit and shares `elements` and `only` with it |
| A21 | fixed in wave 1 | `rowsAt`, `parseRoot`, one `sortedKeys`; the GUID generator of the Storage fake is `internal/guid` (wave 2), `formdata` keeps its own on purpose (no dependencies) |
| A22 | fixed in wave 1 | `Extra` with `json:",embed"` replaced the alias boilerplate in `instance` |
| A23 | `SplitAppID` fixed in wave 1; helpers waiting for owner decision | whether to delete `SplitID`, `GUID`, `AppName`, `DataElementsOfType` is an API choice |
| A24 | fixed in wave 1 | the three leftovers (validation source comment, `emit` comment, `ErrNotContainer`) |
| A25 | fixed in wave 2 | `RunValidators` finds the changed paths once per element; no version counter on `Document` |
| A26 | fixed in wave 1; leftovers fixed in wave 2 | end-to-end hook tests and regression tests in wave 1; wave 2 removed the unused field, the SA4000 hit and the `Count != 6` assertion |

## Review B: `internal/api`, `internal/appfiles`, `internal/config`, `internal/auth`

| id | status | note |
|---|---|---|
| B1 | fixed in wave 1 | the CSRF check applies when either cookie is present |
| B2 | fixed in wave 1 | the party in the path must be the owner of the instance |
| B3 | fixed in wave 1 | return URLs must be `http` or `https` |
| B4 | fixed in wave 1 | JWKS refresh is rate limited and does not hold the lock during the fetch |
| B5 | fixed in wave 1 | `Config.IsProduction` compares case-insensitively; the `Org` against `Kind` remark was cosmetic |
| B6 | waiting for owner decision | `text/html` attachments served inline |
| B7 | waiting for owner decision | profile cache keyed by user id only |
| B8 | fixed in wave 1 | the org list is not refetched on every call after a failure |
| B9 | already fixed | the hook seam returns `DataOutcome`; one `saveWork` |
| B10 | refuted | .NET ignores `Locked` there too, and Storage refuses with 409 |
| B11 | fixed in wave 2 | one BPMN reader in `appfiles`: any task element can be first, a gateway directly after the start event is an explicit error |
| B12 | fixed in wave 2 | binding and model field were removed before; the M0 fixture uses `taskIds`; `design/hooks.md` already says `taskIds`; the pass-through still writes `taskId: null` like .NET |
| B13 | fixed in wave 2 | no global model: `appfiles.Load` parses once, the handlers ask `Files` |
| B14 | fixed in wave 2 | one typed decode of the application metadata in `appfiles`; the pass-through is unchanged |
| B15 | fixed in wave 2 | options, texts, layouts, settings, footer, `process.bpmn` and JSON schemas are parsed at `Load` and fail it with the file name |
| B16 | fixed in wave 2 (no behaviour change) | `Server.shape` is the one function; calls: create, read, after the patch, before the save (changed and added documents together); the no-op write is .NET parity |
| B17 | partly fixed in wave 2 | one problem writer, one type table, `hookError` is `internalError`; `badRequest` stays a thin helper because folding it into `writeValidationProblem` would add a `traceId` nobody has shown .NET writing there |
| B18 | fixed in wave 1 | `loadDetails` serves both handlers |
| B19 | fixed in wave 2 | `ExternalAppBaseURL` and `Platform.Authorization` removed (`WorkflowEngine` stays for the process work); `APP_FRONTEND_DIST` and `APP_ORG_LIST_URL` are read by `config`; one camel-casing function |
| B20 | fixed in wave 1 | CSRF exemption is by route pattern |
| B21 | not done | .NET uses the org and app of the URL here too; it is a deviation, not a defect |
| B22 | fixed in wave 2 | comments that narrated milestones or history were rewritten; the 501 bodies name the right milestone (`M2` validation, `M3` process) or `later`; an unconfigured client is a plain 501 |
| B23 | fixed in wave 1 and 2 | `httpStatus`, the dead branch, `taskPermissions` and `FromCookie` in wave 1; `HasText` removed in wave 2 |
| B24 | partly fixed in wave 2 | shared identity provider (`internal/auth/authtest`), one pointer idiom, one `json.Unmarshal`, `TestAutoCreateForTask` over real app files, drift test for the fixture; the two API harnesses (`env` and `platformEnv`) are still two |

## Review C: platform and cross-cutting

| id | status | note |
|---|---|---|
| C1 | fixed in wave 1 | a fixed body, the cause in the log; 404 for a refused lookup, 502 for a failing Register (the owner confirms later, kept as wave 1 did it) |
| C2 | fixed in wave 1 | the default HTTP client refuses a redirect to another host |
| C3 | fixed in wave 2 | the Storage fake has the token rule on in the API harness and the app's HTTP tests; every request's Storage calls are checked for its token |
| C4 | fixed in wave 1 | `httpx` rejects unsafe path segments |
| C5 | fixed in wave 1 | the timeout is applied after all options |
| C6 | fixed in wave 1 | page cap and `PageSize` in the fake |
| C7 | hygiene fixed in wave 1; cache key waiting for owner decision | copies, bound, one fetch per id |
| C8 | waiting for owner decision | request deadlines |
| C9 | fixed in wave 1 | an unparsable level obligation denies |
| C10 | waiting for owner decision | context or argument for the token; wave 2 added only `auth.TokenFromContext`, which the real client and the fake share |
| C11 | partly fixed in wave 1 | Register, Profile and Access Management use `httpx`; the PDP client, the session client, the org list and JWKS keep their own limits on purpose |
| C12 | partly fixed in wave 1 | errors unwrap to `*httpx.Error`; the three `StatusError` types remain and the handler still reads `register.StatusError`; not done: outside the list for wave 2 |
| C13 | fixed in wave 2 | one data type rule, one BPMN reader, one decode of `partyTypesAllowed` |
| C14 | aliasing fixed in wave 1; moving the fakes not done | the fakes return copies; moving them to `<pkg>test` is mechanical and low value |
| C15 | not done | unused exports (`MaskUserProfile`, `FindParty`, `RepresentsSelf`, `WithLogger` never passed) are deleted separately, as the report says |
| C16 | fixed in wave 2 | milestones in the 501 bodies are the README's, the history comments are gone |
| C17 | fixed in wave 2 | see "Docs corrected" below |
| C18 | fixed in wave 2 | `register.OwnerOf` returns `instance.InstanceOwner`; `TestWireTypesHaveEveryPropertyOfTheModel` is the coverage test for the response types |

## Clusters D1 to D18

| id | status | note |
|---|---|---|
| D1 | partly fixed in wave 1 | three clients on `httpx`; the rest stays by decision (see C11) |
| D2 | fixed in wave 1 | resolved with D1: `httpx` joins the base URL |
| D3 | fixed in wave 2 | `httpx.HeaderSubscriptionKey` and `HeaderPlatformAccessToken`; `internal/authorization` keeps its own constant (unwired); the differences in empty-value rules stay by design |
| D4 | not done | different shapes, skip (as the report says) |
| D5 | partly fixed in wave 1 | see C12 |
| D6 | fixed in wave 2 | `appfiles.DataType` |
| D7 | fixed in wave 2 | `appfiles.Files.PartyTypesAllowed` and `appfiles.Process` |
| D8 | fixed in wave 2 | `register.Owner` is gone; the wire types stay |
| D9 | fixed in wave 2 | `internal/guid` for Storage client, fake and handlers; `formdata` keeps its own generator; no `instance.ParseID` |
| D10 | fixed in wave 2 | kept, with the coverage test |
| D11 | not done | skip, as the report says |
| D12 | fixed in wave 2 | `internal/jsonenum` for `register.PartyType` and `profile.UserType` |
| D13 | not done | `internal/authorization` is unwired by decision |
| D14 | fixed in wave 2 | `new(expr)` replaced six pointer helpers; the three `""` to nil helpers stay |
| D15 | fixed in wave 2 | `internal/auth/authtest` serves `auth`, `api` (both harnesses) and `app` tests |
| D16 | not done | build-tagged integration helpers cannot be run in this sandbox without the stack, low value |
| D17 | not done | skip, as the report says |
| D18 | not done | skip, as the report says |

## Proposals the reports rejected (not done on purpose)

`Segments` instead of `Path`, `instance.ParseID`/`ID`, `internal/dotnetjson`, `internal/localtest`, `httpxtest`, `<pkg>test`
fake packages, a `deps.go`, renaming `storage.Options`, porting the PDP client, `session.go` and `orgdata.go` to `httpx`,
`formdata` importing `internal/guid`.

## Found in wave 2, not in the reviews

* `form-app`, a 15 MB binary built from `examples/form-app`, was committed at the root of the module in wave 1. It is
  deleted in the working tree; `scripts/run-example.sh` builds into `scripts/.run/`, which is ignored.
* The Storage fake was only checked for tokens in its own tests; the API suite stayed green with a handler that used a
  detached context, and one test read through a hook loader with `context.Background()`.
* `internal/api/testdata/m1/App` had drifted from the example in four files. It is now `testdata/form-app/App`, the frozen
  app of the .NET captures, with a test that lists the files that may differ.
* A hook that adds form data of a data type without `appLogic` now fails before anything of that request is saved
  (the type is checked before the first Storage write).
* `writeProblem` for 422 now carries the RFC 4918 type that ASP.NET writes; before, only `writeTitled` knew it.

## Docs corrected in wave 2

* `docs/m1-handlers-notes.md`: fixture path and what the fixture is; `fillNulls` is `Server.shape`; the process reader and the
  gateway error; the section about helpers that should move to `appfiles` now says what `appfiles` answers.
* `docs/m1-foundation-notes.md`: `Platform.Authorization` is gone; `APP_ORG_LIST_URL` and `APP_FRONTEND_DIST` are config fields;
  the Storage token comes from `auth.TokenFromContext`.
* `docs/m1-hooks-notes.md`: `hooks_startup.go` and `checkHooksFromFiles` are gone, the check takes the parsed app files; the
  aliases of the seam types are gone.
* `docs/m1-authorization-notes.md`: status banner (the PDP package is unwired), the config values it asked for exist, the
  placeholders of the M0 global data are gone, `OwnerOf` returns `instance.InstanceOwner`.
* `docs/m1-storage-notes.md`: the subscription key and access token settings exist; how the platform access token is wired.
* `docs/m1-result.md`: `fillNulls` is `shape`.
* `docs/m0-runtime-notes.md`: `ExternalAppBaseUrl` and the authorization endpoint are not read.
* Not edited (owner's files): `README.md`, `design/`. `design/hooks.md` is already correct.
