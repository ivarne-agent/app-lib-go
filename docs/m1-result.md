# M1 result

Run 2026-12-08, worktree `app-lib-go-m0-spike`, localtest stack (minimal mode, real Storage) at `http://local.altinn.cloud:8000`, untouched. Only what was run is claimed.
The M1 parts (handlers, hook API, `formdata`, platform clients) existed; this step wired the hooks, ran the flow in a browser and implemented the owner decision on `taskIds`.

## What was run

```sh
gofmt -l . ; go vet ./... ; go test -race -count=1 ./...     # all green, nothing listed
shellcheck scripts/*.sh                                      # clean (SC2015 info disabled in smoke-m1.sh, the "A && pass || bad" idiom)
scripts/run-example.sh                                       # build, start on 5005, register ttd/go-form-app (HTTP 200)
scripts/smoke-m0.sh                                          # SMOKE M0: PASS
scripts/smoke-m1.sh                                          # SMOKE M1: PASS (three times)
playwright-cli open --browser=chromium http://local.altinn.cloud:8000/ttd/go-form-app/   # picker: Gunnar Skjema, level "3 (substantial)", Log in
playwright-cli fill/press/click ... ; playwright-cli requests ; playwright-cli console ; playwright-cli screenshot
playwright-cli route "**/api/v1/parties*" --status=500 ; playwright-cli goto .../instance-selection   # parties loop
scripts/stop-example.sh
```

Evidence: `docs/m1-evidence/` (`01-after-instantiate.png`, `02-form-filled.png`, `03-after-reload.png`, `04-instance-selection.png`, `network.md`, `console.md`).

## Flow in the browser

Steps in order, compared with the .NET capture (`docs/m1-reference/exchanges`). Details in `docs/m1-evidence/network.md`.

| Step | Requests (Go) | Result | Compared to .NET |
|---|---|---|---|
| Login picker, redirect to the app root | page load, bundle | landed on the app | same |
| Instantiate | `POST instances` 201, `enriched` 200 x2, `parties` 200, `keepAlive` 200, `bootstrap-form` 200, layout schema 200 | form shown, `Innsender (parti-id)` = 530001 from the OnInstantiate hook (`01-after-instantiate.png`) | same requests, same order, same statuses (04 to 09) |
| Type navn, etternavn, alder | 3 x `PATCH data` 200 | values kept; `Fullt navn` = `Ola NORDMANN` appeared after the PATCH response (task hook) | same (10 to 12) |
| Radio ja, comment text, radio nei | 3 x PATCH 200 | comment field shown on ja, hidden on nei (frontend expression) | same (13 to 15) |
| Add row, row navn, row antall | 3 x PATCH 200 | row with `Epler` / 3; `Antall totalt` 0 after add, 3 after quantity (data type hook) | same (16 to 18) |
| Clear navn, refill navn | 2 x PATCH 200 | required label shown (frontend; no backend message, validation is M2), `Fullt navn` `NORDMANN`, then `Kari NORDMANN` (`02-form-filled.png`) | same (19, 20); .NET sends the same 11 PATCHes |
| Reload | `enriched`, `parties`, `keepAlive`, `bootstrap-form` (all 200) | every field, the row, the computed fields back (`03-after-reload.png`) | same (22 to 25) |
| App root again | `POST instances` 201 + the instantiate sequence | a second instance, form shown | same (26 to 32) |
| `/party-selection/explained` | `parties`, `keepAlive` | "Hvem vil du sende inn for?" | same (33 to 35) |
| `/instance-selection` | `parties`, `GET instances/530001/active`, `keepAlive` | "Du har allerede startet å fylle ut dette skjemaet.", two rows (`04-instance-selection.png`) | same requests; the "Endret av" column says Gunnar Skjema for both rows (.NET: empty for the instance last written by the system) |

Console: 0 messages (0 errors, 0 warnings) after every step. No 4xx or 5xx, no 409 or 422, no field that lost its value. Row ids: the id the frontend generated for the row
(`altinnRowId`) is the one in Storage after the PATCHes and after the reload.

Not driven: process next / submit (M3), anything with validation messages from the backend (M2).

## Bugs fixed

None in the browser run: I found no difference in the request sequence, status codes or visible behaviour that is a bug. Differences found, all expected or cosmetic:

| Difference | Why | Status |
|---|---|---|
| Instance selection says "Gunnar Skjema" for an instance that only instantiated | the instance and its data are written with the user's token, no workflow engine before M3 (.NET: system, empty name) | expected gap |
| Stored JSON has `navn` last after "clear and refill" | `remove` turns into `null` through `fillNulls` (`add` appends), then the refill replaces it in place. JSON key order has no meaning and the frontend does not care; .NET always serializes in declaration order | cosmetic, not fixed |
| `GET parties` loop with a failing response | see below | frontend behaviour |

Changes made in this step (not bugs found by the browser): see "Wiring changes" and "The `taskId` removal".

## Parties loop (the M0 `GET /api/v1/parties` storm)

Verdict: the `handlers-notes` analysis is **confirmed**: it is the frontend, it is independent of the backend, and it does not occur when parties answers 200.

- Failing response injected in the browser (`route "**/api/v1/parties*" --status=500`, then `goto /ttd/go-form-app/instance-selection`): **2118** `GET /api/v1/parties` requests in the first 10 s (about 210 per second), the console log filled with one error per request, the page stays in the loader. The Go app was not involved in these requests (Playwright answered them); the same page with the real 200 answer made one parties request.
- Real backend failure: with `PlatformSettings__ApiProfileEndpoint` at a closed port (separate run, same binary) the index page itself answers 500 (the global data needs the profile) and redirects to `party-selection/403`; the SPA never starts, so no parties request is made at all. With `PlatformSettings__ApiAccessManagementEndpoint` at a closed port the app degrades as designed: **one** `GET /api/v1/parties`, 200, the form works, 0 console messages.
- I could not make the real backend answer a non-2xx for parties while the SPA was running (the two inputs it needs are also the inputs of the index page; an invalid cookie sends the page load to login before the SPA starts), so "real backend 4xx/5xx for parties" is only covered by the injected 500.
- Consequence: any non-2xx for parties while the SPA runs makes the frontend loop. The handler's job is to answer 200 whenever .NET does, which it does (`TestPartiesDegradeInsteadOfFailing`). The loop itself is a frontend defect (query client `retry: false` plus a loader that prefetches again); I did not try to confirm the exact trigger in the frontend source.

## Wiring changes

- **Registry**: `App.hooks` (type `hooks`) replaces the package-level `map[*App]*hooks`; `New` creates the `App` before `api.New` and passes `a.registry()` as `Deps.Hooks`. `withHooks` and `options.hooks` are deleted. `App` also holds `files`.
- **Startup check at `Run`**: hooks are registered after `New`, so `Run` calls the new public `App.CheckRegistrations()` first and returns `hook registrations: ...` (every mistake, with `file:line`: unknown data type, no `appLogic`, unknown task id, nil function) before it listens. Users of `Handler()` without `Run` call `CheckRegistrations()` themselves; `Handler()` does not. Tests: `TestRunReturnsRegistrationErrors`.
- **Registration after serving started**: `Run` seals the registry; for a handler used without `Run`, the first request that runs a hook seals it. A later registration is a documented no-op (dropped, warning in the log with the site). Registration holds a mutex, a sealed registry is read without a lock. Tests `TestRegistrationAfterRunIsIgnored`, `TestFirstRunSealsRegistry` pass with `-race`.
- **Seam** (`internal/api/hooks.go`): `DataHooks.Instantiated` and `DataWritten` return `(DataOutcome, error)`; `DataOutcome{Changed, Added, Updated, Removed}`, `AddedData`, `UpdatedBinary` live in `api`, `app` has aliases. The hooks package's `ErrOutcomeNotSupported`, `noLoss` and the extra `RunInstantiation`/`RunDataWrite` are deleted (`Instantiated`/`DataWritten` are the methods now). The prefill parameter was left out because nothing passes prefill (multipart instantiation is 501), and `Instantiation.Prefill` was removed with it (breaking change to the hook API of the notes, no user yet).
- **Save step** (`Server.saveWork`, `internal/api/data.go`, used by instantiation and PATCH): documents of the work and `Outcome.Changed` (not removed ones) get `fillNulls` and row ids and are replaced when they differ from their previous state; then `Added` are created (form data with its schema shape and row ids; binary with content type and file name; the temporary `pending-N` id never leaves the handler), `Updated` binaries replaced, `Removed` deleted. A hook-added form data type that is not a data type with `appLogic` is a 500. The PATCH response's `newDataModels` lists the patched elements, then the outcome's changed documents, then added form data with its real id, never a removed element (.NET `GetNewDataModels`: every form data change that is not a deletion). Tests: `internal/api/outcome_test.go` (`TestPatchOutcome` with six kinds plus the error cases, `TestInstantiateOutcome`), through the HTTP handler with the Storage fake.
- **Example app** (`examples/form-app/main.go`, 71 lines): data type hook on `skjema` (`antallTotalt` = sum of `varer.antall`), task hook on `Task_1` with the `DataMutator` (`fulltNavn` = first name + upper-cased last name), `OnInstantiate` hook (`eier` = owner party id), and a validator registration (not called before M2). Schema, layout (read-only inputs) and nb/en texts got the three fields. `smoke-m1.sh` checks the three hooks.

## The `taskId` removal

`dataType` in `internal/api/instances_model.go` has no `TaskID` field and no fallback; only `taskIds` binds a data type (auto creation, `boundTo`, `conflictsWith`, `writable`). Tests: the two fallback cases were deleted, `TestLegacyTaskIDIsNotRead` added, the fixture in `index_test.go` uses `taskIds`. `examples/form-app/App/config/applicationmetadata.json` already bound `skjema` with `taskIds: ["Task_1"]` and no `taskId`.

Kept for output parity: `internal/appfiles/metadata.go` lists `taskId` among the data type properties (`dataTypeProps`) because the .NET `DataType` serializes `TaskId` (null when unset), so the pass-through of `/api/v1/applicationmetadata` and the global data stays byte-equal to .NET. It is an emitted property of the pass-through only, not a field of any Go model. `internal/api/testdata`, `internal/testdata` and the appfiles tests still have `taskId` in fixtures where they test that pass-through or non-binding.

## Known gaps and assumptions in the code

- Authorization flags are assumed: `taskPermissions` makes read, write and the declared actions true for everyone (`docs/m1-handlers-notes.md`); the PDP decision is Storage's.
- No validation (M2): `validationIssues` is `[]`, no `initialValidationIssues`; the registered validators are never called.
- No workflow engine, no process next (M3); the instance is created with the process state in the template; `lastChangedBy` is the user.
- Multi-element save is not atomic (one Storage call per element, no `mutations`); a failure in the middle leaves the earlier writes, now also for added, updated and removed elements.
- No read status (`PUT readstatus`) on `enriched`; no prefill, no multipart instantiation, no `IInstantiationValidator`, no calculators.
- A hook-added element is created with the user's token; Storage decides.
- Removing the auto-created element at instantiation is carried out (tested) although an app would not normally do it.
- Hooks are not recovered from panics here (net/http recovers).
- JSON key order of stored form data can differ from the schema order after a remove (see above).

## Measured

- Startup to first `/health` 200 (binary, polling with curl, three runs): 19, 8 and 5 ms. `run-example.sh` as a whole 0.7 s with a cached build.
- Binary 15.3 MB. RSS (`/proc/PID/status`): 27.6 MB right after start, **33.7 MB** (`VmRSS` = `VmHWM`) after three runs of `smoke-m1.sh` (about 40 requests each) and 200 more requests. This process is not the one the browser used: the app was restarted several times for the failure runs, so RSS "after the browser flow" was not measured on the browser's process. (M0: 17 MB idle, 21 MB after 200 requests; the example now registers hooks and the M1 clients are in.)

## Not verified

- RSS of the process after the browser flow (see above).
- A real backend 4xx or 5xx for `GET /api/v1/parties` while the SPA is running (only the injected 500).
- The exact frontend cause of the parties loop.
- Two rows summing in the browser (unit-level only: the hook is simple, the browser showed 0 and 3 with one row).
- Any browser behaviour with a user who may read but not write; the second test user (Gro Tester); organisation callers.
- Frontend bundle of today's `main` (the run used the 2026-11-20 dist copy in `scripts/.run/frontend-dist`).
- `-race` on a real multi-request load against the hooks; the race tests are the registration ones and `go test -race ./...`.
- Storage's behaviour for hook-added binaries against the real Storage (the outcome tests use the Storage fake).
- Disk: the VM disk was full when I started (`no space left on device` when linking tests); I removed dangling Podman images (`podman image prune`) and `/tmp/node-compile-cache` to continue.
