# M4 P1 (PDF prerequisites) and Z1 (authorization preparation): result

Written 2026-12-13. The first session stopped early because the usage limit was reached; a second session the same
night finished the open items (section "Continuation" at the end). The checklist for the full-stack switch is current
as of the continuation. The sections up to "State at stop" are the first session's record, kept as written.

## Built

| What | Files | Tests |
| --- | --- | --- |
| Org 991825827 (Digdir, party 500006, `STAT`, the seed's definition) in the example's test data. This fixes the 500 on the instance page for a service owner, because the emulated Register now finds the org (O5 default: fix the data and keep .NET's behaviour). | `examples/form-app/App/wwwroot/testData.json` (`orgs`) | live probe (below); `TestGlobalDataOrganisationParty` already covered the code path |
| User 30003 / party 530003 (Siri Utenrolle, ssn 01019050420), whose only role on its own party is `seln` (Z1) | same file | `GetTestUserToken/30003` answers 200 after re-registration |
| Party routes for org and service-owner callers, as `PartiesController`: `GET api/v1/parties[?allowedtoinstantiatefilter=true]` returns `[own party]`, masked (was 501). `PUT api/v1/parties/{id}` accepts only the caller's own party, with .NET's 400 texts. The obsolete `validateInstantiation` is always valid for a service owner; for an organisation it checks own party and `partyTypesAllowed`. | `internal/api/parties.go` | `internal/api/parties_org_test.go` (6 tests: both kinds, with and without the filter, Register 404/down → 500, no client → 501, cookie, both 400 texts, validateInstantiation branches) |
| O13 step-up at instantiation. After the party lookup, when a PDP is configured, the app asks it for `instantiate` on the party. If the level obligation fails, it answers 403 `{"RequiredAuthenticationLevel":"3"}` as .NET does, before Storage is called. A plain deny or a PDP error is left to Storage, which stays the authority (a deliberate, smaller exception to `design/authorization.md` than .NET's own 403). | `internal/api/instances_stepup.go` (new), one call in `internal/api/instances.go` `handleInstantiate` | deny-matrix tests (below) |
| `scripts/smoke-m4-authz.sh`, the 4.2 matrix as checks, meant for the full stack. It detects the mode with `scripts/stack-mode.sh` and, unless the mode is `full`, prints `SKIP …` and exits 0. `FORCE=1` runs it anyway. Rows 10 (policy variant) and 11 (PDP unreachable) are SKIP with instructions. The GET-instance rows use `enriched`, because the Go app has no plain `GET instances/{p}/{g}` route. | `scripts/smoke-m4-authz.sh` | `bash -n`; `shellcheck -x -P SCRIPTDIR` clean; minimal run → SKIP, exit 0; `FORCE=1` on minimal: the control row, `foo` 403 and org-ttd read PASS, and the deny rows FAIL as expected (permit-all emulation) |
| Deny matrix as handler tests with `authorization.Fake` (**partial**) | `internal/api/deny_matrix_test.go` | `TestDenyMatrixInstantiateLevel2StepUp`: level 2 gives 403 with the exact body and no Storage create; level 3 gives 201; the PDP request is checked field by field. `TestDenyMatrixStorage403OnInstanceRead`: Storage 403 on GET process, enriched, PATCH data and process/next gives 403 with no PDP call. `TestDenyMatrixRemainingRows` is a `t.Skip` placeholder listing the missing rows |

`O13` was built without the full-stack measurement. Reading Storage at `c2519eb667` shows that its instantiate 403 is
`AuthorizationProblems.Forbidden()`: `{type: instance_forbidden, title: Forbidden, status: 403}`, with no level
(`src/platform/storage/src/Storage/Authorization/AuthorizationProblems.cs:35-41`,
`Controllers/InstancesController.cs:430-433`). So the plan's condition "if the body is missing" holds by the source.
The live measurement is on the checklist.

## Verified on the running minimal stack

The test reproduced what pdf3 does: headless Chromium (Playwright with `$CHROME_PATH`), cookie
`AltinnStudioRuntime=<GetTestOrgToken org=ttd orgNumber=991825827 level 3, the three serviceowner scopes>`,
domain = page host, SameSite Lax, then `goto`, a 30 s wait for `#readyForPrint`, and an A4 print with 0.75in margins.
The script lives in the session scratchpad and is not kept in the repo; the steps above are the whole of it.

- Before (probed): the instance page gave 500 ("building global data", Register 404 for 991825827) and
  `api/v1/parties?allowedtoinstantiatefilter=true` gave 501.
- After, on go-form-app (5005, rebuilt and re-registered with `FORMAPP_TEST_FAULTS=1 scripts/run-example.sh`): index
  200, parties 200 `[{"partyId":500006,…}]`. Opening `…/instance/530001/{guid}/Task_Pdf?pdf=1&lang=nb&task=Task_1`
  reached `#readyForPrint` in 777 ms, with **0 failed requests, 0 responses ≥ 400 and 0 console errors** out of 13
  requests.
- App requests in PDF mode: the index page, `instances/{p}/{g}/enriched`, `api/v1/parties?allowedtoinstantiatefilter=true`,
  `instances/{p}/{g}/bootstrap-form/Task_1?…`, and the layout schema. The rest is the frontend bundle and CDN fonts and
  logo. List: `docs/m4-evidence/pdf/go-form-app-task1.requests.txt`.
- Evidence: `docs/m4-evidence/pdf/go-form-app-task1.pdf` (pdftotext shows the receipt header: "Go skjemaapp", sender
  "010190*****-Gunnar Skjema", recipient "Testdepartementet") and `go-form-app-task1.png`.
- Limitation: the instance was **at Task_1, not Task_Pdf**, and had no form values (fresh instance, deleted
  afterwards). The frontend rendered it anyway. A render of an instance parked in Task_Pdf with filled values is not
  done. The fault wrapper's `permanent` mode on `ExecuteServiceTask` would park one there.
- `examples/expression-validation-test` (5006) was not run. Nothing listens on 5006.

## Not done (left)

- Deny-matrix rows still to write (see the placeholder): instantiate with a plain deny, with the PDP down (must wrap
  `authorization.ErrPDPUnavailable`, or `permits` gives 500, not 403: `internal/api/process.go:467`) and with no
  Authorizer; process/next denied at level 2 (no level body); enriched with actions denied (flags false) and with the
  PDP down (500); org confirm on Task_2. For that row, a `ttd` service owner passes the actor check
  (`internal/workflow/actor.go`), so its 403 comes from the PDP (rule 2 has no `confirm`). Org principals must use bearer
  tokens in tests, because XSRF is bound to the user.
- Frontend facts from the partial research (frontend at `c2519eb667`, `src/App/frontend/src/`):
  - Any error on `parties` is fatal: `features/party/PartiesProvider.tsx:76-82` wraps the whole app.
  - `enriched` is retried 3 times (about 14 s) before it is fatal: `core/queries/instance/instance.queries.ts:63-64`.
  - A `bootstrap-form` error is fatal: `features/form/FormProvider.tsx:116-122`.
  - `keepAlive` is off in PDF mode: `core/queries/auth/index.tsx:54`.
  - `texts/{lang}` is fetched only when `lang` differs from the texts in the global data.
  - The instance need not be at Task_Pdf, but Task_Pdf must appear in `process.processTasks` with `altinnTaskType`
    `pdf`: `features/instance/useProcessQuery.ts:59-71`, `features/pdf/PdfWrapper.tsx:56-77`.

- The PDF-mode request catalogue against the frontend at `c2519eb667` and .NET (research subagent) did not finish
  before the stop. The live run above shows the routes this app needs. Routes for components the example does not use
  (`options`, `datalists`, attachments, signing, payment) are not checked for a service-owner principal.
- No dedicated unit test of index, `enriched` and `bootstrap-form` with a service-owner principal over storage fakes.
  The global data for an org principal is covered by `TestGlobalDataOrganisationParty`, and the parties by
  `parties_org_test.go`.
- The 5006 example, the Task_Pdf-parked render, and a check of the frontend's fatal-error triggers in
  `ProcessWrapper.tsx:143-240` against the Go answers.
- `scripts/run-example.sh` still prints only users 30001 and 30002 in its hint (owned by F2; not touched).

## State at stop (check before relying on it)

- `gofmt -l .` is empty, `go vet ./...` is clean and `go test -race -count=1 ./...` is green, all with every change in
  the tree.
- smoke-m0, m1, m2 and m3 PASS on the minimal stack after the rebuild and re-registration.
- go-form-app runs on 5005, rebuilt, with `FORMAPP_TEST_FAULTS=1`. Nothing runs on 5006.

## Checklist for the agent that switches to the full stack (S2)

Current after the continuation. Before the switch: go-form-app runs on 5005 without fault injection, nothing runs on
5006, no test instance of this work is left.

1. After `localtest-up.sh --full --switch`, run `scripts/run-example.sh` (add `FORMAPP_TEST_FAULTS=1` only for step 6b).
   Check that the registration report has no test-data load warning for the new org or user (`GET
   register/api/localtest/apps`): the real Register checks mod-11 (both pass) and merges the app's file with the
   seed, which already has Digdir 500006. A merge conflict on party 500006 / org 991825827 is possible. If one is
   reported, remove the `orgs` entry from `examples/form-app/App/wwwroot/testData.json` (the seed provides it in full
   mode) and re-register.
2. Measure O13. `AUTH_LEVEL=2`, user 30001, `POST instances?instanceOwnerPartyId=530001` → expect 403
   `{"RequiredAuthenticationLevel":"3"}` from the app, and no instance in Storage. Also call Storage `POST
   storage/api/v1/instances?appId=ttd/go-form-app` directly with the level-2 token and record its body (expected
   `{type: instance_forbidden, title: Forbidden, status: 403}`, no level). Keep both bodies in `docs/m4-evidence/authz/`.
3. Check that the real PDP's obligation carries level 3 for `instantiate` (`policy.xml:124-135`), so
   `Decision.RequiredAuthenticationLevel` is "3", not empty. If it is empty, step 2 gives Storage's 403 instead, and
   `authorization.Decision.ForbiddenBody` / the client's obligation parsing is what to look at.
4. Run `scripts/smoke-m4-authz.sh` (no FORCE). Every row except 10 and 11 must PASS. Expected answers, as the handler
   tests pin them (`internal/api/deny_matrix_test.go`): row 3 (level 2 `process/next`) 403 "User is not authorized…"
   with no level body; row 4 (level 2 `enriched`) 403 from Storage's read, or 200 with `read`/`write` false if
   Storage lets level 2 read; row 5 instantiate on 530002: Register knows it in full mode, the step-up check is a plain
   deny, so the 403 is Storage's (`instance_forbidden`), not the step-up body; row 6 (30003) the same; row 8 org `ttd`
   `confirm` on Task_2 403 "…Action: confirm." from the PDP (the actor check passes for a service owner). Row 6 needs
   user 30003 known to the real Access Management (AM refresh after registration).
5. Check that 30003 with role `seln` really has no `priv` on its own party in Access Management. If AM derives `priv`
   for a person's own party, row 6 permits and the test user must change (for example a role only on another party).
6. PDF with the real pdf3.
   a. Submit an instance (smoke-m3 run A) and check that the PDF task completes, that `docker logs localtest-v2-pdf3`
      has one request and no `ErrElementNotReady`, and that the app log shows, as the service owner, all 2xx: the
      index, `enriched` (twice while the workflow is `processing`), `parties?allowedtoinstantiatefilter=true`,
      `bootstrap-form/Task_1?pdf=true&language=nb` and the layout schema. Then run `pdftotext` on `ref-data-as-pdf`
      (WP P2): it must contain the submitted values (on minimal it is the 602-byte stub, "Minimal PDF without content").
   b. Optional, to compare with the minimal-stack evidence: park an instance at Task_Pdf with
      `FORMAPP_TEST_FAULTS=1` and a `defer` fault on `ExecuteServiceTask` (count 0, delay `01:00:00`), as described
      under "Continuation"; to delete it afterwards, clear the fault and `process/resume` first (Storage refuses a hard
      delete while the process status is `processing`). Restart without fault injection at the end.
7. Org party in full mode: the real Register must resolve 991825827 (index page `selectedParty` 500006). The org
   token is ttd/Digdir; see localtest-research `cb7a2541`, which is not in image `sha-ed6d018`.
8. Re-run smoke-m0..m3 on the full stack, and `go test -tags integration ./internal/authorization` against the real
   PDP (written for the permit-all emulation: it checks the wire contract; a failure there that is a deny, not a wire
   error, is expected policy behaviour to record).
9. Afterwards: record the PDP-down row (11) by hand: point the app's `PlatformSettings__ApiAuthorizationEndpoint` at a
   dead URL: `process/next` 403, `enriched` 500, instantiate goes on to Storage (201 when Storage's own PDP call works).

## For docs/dotnet-oddities.md and docs/to-discuss.md

Merged in the continuation: A35 to A38 in `docs/dotnet-oddities.md`, and the subsection "Authorization and PDF (P1,
Z1)" in `docs/to-discuss.md`. The text that was here is there, with the line numbers checked.

## Command results

- `gofmt -l .`: empty. `go vet ./...`: ok. `go test -race -count=1 ./...`: all ok.
- `scripts/smoke-m0.sh` … `smoke-m3.sh`: PASS, PASS, PASS, PASS.
- `scripts/smoke-m4-authz.sh` on minimal: SKIP, exit 0.
- Headless render: ready in 777 ms, 0 failed requests, 0 console errors.

## Continuation (2026-12-13, second session)

### Deny matrix completed (`internal/api/deny_matrix_test.go`)

The `t.Skip` placeholder is replaced. All rows of design/m4.md 4.2 that can be expressed with the fakes are covered:

| Test | Row | Asserts |
| --- | --- | --- |
| `TestDenyMatrixInstantiateLeftToStorage` (8 subtests) | instantiate with a plain deny (also 30003, `seln`), PDP down (error wrapping `ErrPDPUnavailable`), an unwrapped PDP error, no Authorizer; each with Storage permitting and with Storage 403 | the app never denies on its own: Storage's `CreateInstance` is always called; Storage 403 → 403 problem without the step-up body; Storage permits → 201; the PDP is asked except without an Authorizer |
| `TestDenyMatrixInstantiateOtherParty` | 30001 on 530002 | with the fake Register (which does not know 530002) "Cannot lookup party." 404 before PDP or Storage; the full-stack answer is Storage's 403 (checklist 4) |
| `TestDenyMatrixProcessNextLevel2` (3 subtests) | `process/next` at level 2; PDP down; unwrapped PDP error | 403 `Unauthorized` "…Task ID: Task_1. Task type: data. Action: none." with no level body and nothing enqueued; PDP down the same 403; unwrapped error 500 "Process next failed."; the PDP request (write, party, guid, Task_1) |
| `TestDenyMatrixEnriched` | `enriched` with actions denied, and with the PDP down | Task_2: 200, `read` true, `write`/`confirm`/`reject` false in `actions` and `userActions`; one multi request for read, write, confirm, reject on Task_2; PDP down 500 |
| `TestDenyMatrixServiceOwnerConfirm` | org `ttd` `confirm` on Task_2 (bearer token) | 403 "…Task ID: Task_2. Task type: confirmation. Action: confirm." from the PDP (asked for confirm on Task_2), nothing enqueued; when the PDP permits, 200 (the actor check passes for a service owner) |
| `TestDenyMatrixOrganisationProcessNext` | an organisation (no `urn:altinn:org`) on `process/next` | permitted by the PDP, refused by the actor check: 403 with `ErrActorForbidden`'s text, nothing enqueued |

The undeclared action row is `TestProcessNextForbidden`; the Storage-403 rows are
`TestDenyMatrixStorage403OnInstanceRead`. Rows 10 (policy variant) and 11 (PDP unreachable, live) stay on the
checklist. No runtime bug was found by these tests. A mutation check (treating `ErrPDPUnavailable` as an error in
`permits`) makes `TestDenyMatrixProcessNextLevel2/PDP_down` fail, so the wrapping note above is pinned.

### PDF mode with a service owner (`internal/api/pdfmode_test.go`)

`TestPDFModeServiceOwnerInstanceAtTask1` and `TestPDFModeServiceOwnerInstanceAtTaskPdf` (the second parks the
instance at Task_Pdf by pausing the fake engine before `ExecuteServiceTask`) send what the PDF browser sends (the
service owner cookie and `X-Altinn-IsPdf: true`) and check that every Storage call carries the service owner's token
and only reads: the index page (200, no redirect, `selectedParty` 500006, no `userProfile`), `enriched` (Task_Pdf in
`processTasks` as `pdf`/`ServiceTask`; `workflow.status` `processing` at Task_Pdf, which makes the frontend poll
`enriched`), `bootstrap-form/Task_1?pdf=true&language=nb`, `parties?allowedtoinstantiatefilter=true` (`[500006]`),
`texts/en`, `applicationmetadata`, `applicationsettings` and `footer`. `procEnv` got `soTok` and the Digdir party in its
Register fake.

**Bug fixed:** `bootstrap-form?pdf=true` sent `expressionValidationConfig` and `calculationConfig` for a writable
element; .NET leaves both out in PDF mode (`FormBootstrapService.cs:271,283`). `internal/api/bootstrap.go` now leaves
them out and matches `pdf` ignoring case, as ASP.NET binds a bool. It did not break the render (the automatic PDF
form is read-only), but it was a wire difference.

Per-route comparison with .NET for a service owner in PDF mode (.NET at `c2519eb667`):

| Route | .NET | Go |
| --- | --- | --- |
| index `instance/{p}/{g}/Task_Pdf?pdf=1…` | no party redirect (`HomeController.cs:248-263`); `userProfile` null (`BootstrapGlobalService.cs:94-104`); `selectedParty` from the org (`:133-137`) | same, 200 |
| `parties?allowedtoinstantiatefilter=true` | `[org party]`, filter ignored (`PartiesController.cs:42-64`, A37); any error is fatal in the frontend | same, 200 |
| `enriched` | PDP `read` first (403 on deny or outage), no read-status update for the app's own org (`InstancesController.cs:231-307`) | 200; no read-status call at all; flags from the multi decision |
| `bootstrap-form/Task_1?pdf=true` | no validation, no calculation dependencies, no save, no configs (`FormBootstrapService.cs:111-114,139-142,270-283,572-576`) | same after the fix; no calculation-dependency loading in any mode (to-discuss) |
| `texts/{lang}` (only when `lang` differs), `applicationmetadata`, `applicationsettings`, `footer`, layout schema | served | 200 |
| `keepAlive` | not called in PDF mode (`core/queries/auth/index.tsx:53-55`) | n/a |
| `options/{id}` on the instance, `datalists` | served | not registered (404); no example uses them, frontend handling not checked |

The frontend's fatal-error guards in `ProcessWrapper.tsx:143-240` do not run for the automatic PDF: `PdfWrapper` sits
outside `ProcessWrapper` (`routes/task/task.route.tsx:13-21`) and all those guards have `!isPdfMode`. `ReadyForPrint`
waits only for loaders and `[data-fatal-error]`, and every route answers 200.

### Rendered at Task_Pdf with form values (minimal stack)

- Parked: go-form-app restarted with `FORMAPP_TEST_FAULTS=1 APP_PROCESS_WAIT_TIMEOUT=15s`; as user 30001 (level 3) an
  instance was created and filled by one PATCH (navn `Kari-PDFTEST`, etternavn `Nordmann-PDFTEST`, alder 47,
  harKommentar `nei`, two `varer` rows); a `defer` fault on `ExecuteServiceTask` (count 0, delay `01:00:00`) was set
  before `process/next`, which answered 202. `GET process`: current task Task_Pdf, workflow `processing`, 4 of 5 steps
  done. That is exactly the state in which the real PDF service opens the page.
- Opened exactly the generator's URL (`pdfPageURL`, `internal/api/pdftask.go`):
  `http://local.altinn.cloud:8000/ttd/go-form-app/instance/530001/{guid}/Task_Pdf?pdf=1&lang=nb&task=Task_1`, with the
  setup above (org cookie, A4, 0.75in).
- Result: `#readyForPrint` in 796 ms; 13 requests, **0 failed, 0 responses ≥ 400, 0 console errors**. `pdftotext`
  contains every value: "Kari-PDFTEST", "Nordmann-PDFTEST", 47, "Nei", "Eple-PDFTEST" 3, "Pære-PDFTEST" 2, the
  calculated "Antall totalt 5", "Fullt navn Kari-PDFTEST NORDMANN-PDFTEST", "Initialer KN", and the receipt header.
- Evidence: `docs/m4-evidence/pdf/go-form-app-taskpdf.{pdf,png,requests.txt,txt}`.
- `examples/expression-validation-test` on 5006 (user 12345, party 512345): it has a PDF task `PdfTask_Task_1`, but no
  fault injection, so the instance was at Task_1 when the generator's URL `…/PdfTask_Task_1?pdf=1&lang=nb&task=Task_1`
  was opened. Ready in 710 ms, 14 requests, 0 failed, 0 ≥ 400, 0 console errors; the PDF text has the entered values.
  Evidence: `docs/m4-evidence/pdf/expression-validation-test-task1.{pdf,png,requests.txt,txt}`. Its process/next then
  ended the instance with the minimal stack's stub PDF (602 bytes).
- Cleanup: faults cleared; the parked instance could not be hard-deleted while `processing` (Storage 409), so it was
  resumed and then deleted; both instances hard-deleted; 5006 deregistered and stopped; go-form-app restarted without
  fault injection (`_test/faults` 404); browsers closed. The render script is in the session scratchpad, not kept.

### Documents

- `design/authorization.md` now matches the code: a section "Where the app asks the PDP today" with the three
  exceptions (`process/next`/`resume`; the task flags of `enriched`, `GET process` and the `process/next` answer; the
  instantiate step-up), what each asks, its answer on deny, PDP down and no PDP, and why it exists; the operations
  table and "State of the code" are corrected. One correction to O14: .NET's `enriched` answers 403, not 500, when the
  PDP is down, because its own `read` check comes first (`InstancesController.cs:245-257,1895-1903`).
- `docs/dotnet-oddities.md`: A35 to A38 (145 items). `docs/to-discuss.md`: "Authorization and PDF (P1, Z1)".

### Still open

- Everything on the checklist (full stack).
- `GET instances/{p}/{g}` (plain instance read) is not a Go route (404); the frontend does not use it in PDF mode.
- `scripts/run-example.sh` still prints only users 30001 and 30002 in its hint.

### Command results (continuation)

- `gofmt -l .`: empty. `go vet ./...`: ok. `go test -race -count=1 ./...`: all ok.
- After rebuilding go-form-app (with the `bootstrap.go` fix, no fault injection): `smoke-m0` … `smoke-m3` PASS;
  `smoke-m4-authz.sh` SKIP (minimal).
