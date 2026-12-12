# M4 P1 (PDF prerequisites) and Z1 (authorization preparation): result

Written 2026-12-13. Stopped early because the usage limit was reached. The sections below separate what was done
from what is left. Nothing is committed.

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

1. After `localtest-up.sh --full --switch`, run `FORMAPP_TEST_FAULTS=1 scripts/run-example.sh`. Check that the
   registration report has no test-data load warning for the new org or user (`GET register/api/localtest/apps`): the
   real Register checks mod-11 (both pass the check) and merges the app's file with the seed, which already has Digdir
   500006. A merge conflict on party 500006 / org 991825827 is possible. If one is reported, remove the `orgs` entry
   (the seed provides it in full mode).
2. Measure O13. Run `AUTH_LEVEL=2`, user 30001, `POST instances?instanceOwnerPartyId=530001` → expect 403
   `{"RequiredAuthenticationLevel":"3"}` from the app. Also call Storage `POST storage/api/v1/instances?appId=ttd/go-form-app`
   directly with the level-2 token and record its body (expected `instance_forbidden`, no level).
3. Check that the real PDP's obligation carries level 3 for `instantiate` (policy.xml:124-135), so `Decision.RequiredAuthenticationLevel`
   is "3", not empty. If it is empty, the step-up never fires and Storage's 403 is returned.
4. Run `scripts/smoke-m4-authz.sh` (no FORCE). Every row except 10 and 11 must PASS. Row 6 needs user 30003 known to the
   real Access Management (Access Management refresh after registration).
5. Check that 30003 with role `seln` really has no `priv` on its own party in Access Management. If AM derives `priv`
   for a person's own party, row 6 permits and the test user must change (for example a role only on another party).
6. PDF with the real pdf3: submit an instance (smoke-m3 run A) and check that the PDF task completes, that `docker logs
   localtest-v2-pdf3` has one request and no `ErrElementNotReady`, and that the app log shows the 2.2 requests as the
   service owner, all 2xx: index, `enriched`, `parties?allowedtoinstantiatefilter=true`, `bootstrap-form/Task_1`.
   Then run `pdftotext` on `ref-data-as-pdf` (WP P2).
7. Org party in full mode: the real Register must resolve 991825827. The org token is ttd/Digdir; see localtest-research
   `cb7a2541`, which is not in image `sha-ed6d018`.
8. Re-run smoke-m0..m3 on the full stack.

## For docs/dotnet-oddities.md

- **Instantiate's PDP check: 403 whether the PDP denies or is down.** .NET `InstancesController.Post` asks the PDP
  itself and answers 403 for a plain deny (empty body) and for a PDP failure
  (`src/App/backend/src/Altinn.App.Api/Controllers/InstancesController.cs:447-458,2207-2214`). Go asks only to learn the
  level shortfall and otherwise lets Storage decide, so a plain deny and a PDP outage both get Storage's answer.
- **`ValidateInstantiation` checks nothing for a service owner.** It answers valid for any `partyId` without looking up
  anything (`Altinn.App.Api/Controllers/PartiesController.cs:150-153`). An organisation is checked against its own
  party and `partyTypesAllowed` (`:123-148`). Go mirrors this.
- **`GET parties` ignores the filter for an organisation or a service owner.** `allowedToInstantiateFilter` is ignored,
  and the org's own party is returned even when `partyTypesAllowed` excludes organisations
  (`PartiesController.cs:54-63`). Go mirrors this.

## For docs/to-discuss.md

- O13 as built is an exception to `design/authorization.md` ("the app has no PDP client on its request path"),
  limited to `instantiate` and to the step-up hint. Storage still decides every other deny. `design/authorization.md`
  has not been updated (it is also outdated about process/next and enriched, which already ask the PDP).
- Test data: should the example's `testData.json` keep the Digdir org once the localtest image includes `cb7a2541`
  (service owners are always parties)? It is redundant there and may conflict with the seed in full mode.

## Command results

- `gofmt -l .`: empty. `go vet ./...`: ok. `go test -race -count=1 ./...`: all ok.
- `scripts/smoke-m0.sh` … `smoke-m3.sh`: PASS, PASS, PASS, PASS.
- `scripts/smoke-m4-authz.sh` on minimal: SKIP, exit 0.
- Headless render: ready in 777 ms, 0 failed requests, 0 console errors.
