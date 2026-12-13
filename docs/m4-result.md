# M4 result

Run 2026-12-12 to 2026-12-13, worktree `app-lib-go-m2`, localtest stack on `http://local.altinn.cloud:8000`, in both modes: minimal
(real Storage and workflow engine, emulated PDF service, permit-all PDP) and full (13 containers, real PDP, real Access Management and
Register, real pdf3). Only what was run is claimed. **Nothing was run against real Maskinporten or any real Altinn environment (tt02,
at22, production).** The owner decided that explicitly, and localtest's fake Maskinporten checks no signature. The plan is
[`design/m4.md`](../design/m4.md); each part has its own result:
[`m4-failure-paths-result.md`](m4-failure-paths-result.md), [`m4-attachments-result.md`](m4-attachments-result.md) (with
[`m4-cypress-app-candidates.md`](m4-cypress-app-candidates.md) and [`m4-cypress-app-result.md`](m4-cypress-app-result.md)),
[`m4-token-result.md`](m4-token-result.md), [`m4-s1-notes.md`](m4-s1-notes.md), [`m4-pdf-authz-prep-result.md`](m4-pdf-authz-prep-result.md)
and [`m4-full-stack-result.md`](m4-full-stack-result.md). Things to decide are collected in [`to-discuss.md`](to-discuss.md).

## What was run

```sh
gofmt -l . ; go vet ./... ; go test -race -count=1 ./...          # all green, nothing listed (re-run without -race for this document)
shellcheck -x scripts/*.sh                                        # clean
scripts/localtest-up.sh [--full --switch] ; scripts/run-example.sh # either stack; build, start on 5005, register ttd/go-form-app
scripts/smoke-m0.sh ; smoke-m1.sh ; smoke-m2.sh ; smoke-m3.sh     # PASS x 4, on both stacks, at authentication level 3
scripts/smoke-m4-process.sh --destructive ; smoke-m4-attachments.sh ; smoke-m4-authz.sh ; smoke-m4-pdf.sh ; smoke-m4-token.sh
go test -tags integration ./internal/authorization               # PASS on both PDPs
yarn cy:run:localtest --browser "$CHROME_PATH" --spec <spec>      # Cypress, from a worktree of altinn-studio at c2519eb667, one spec per run
playwright-cli ... ; run-code ... ; console ; requests            # browser walks in Chromium
```

## What was built

| Part | What | Result |
| --- | --- | --- |
| Failure paths | `app.WithMiddleware`, `APP_PROCESS_WAIT_TIMEOUT`, `app.WithTestStepOverride` (Development only), a fault wrapper in the example app (`examples/form-app/faults.go`, `FORMAPP_TEST_FAULTS=1`) | 13 cases provoked against the real engine and Storage: retries, permanent failure and resume, timeout, replay, deferral (202), app killed or unregistered mid-chain |
| Attachments | `POST`/`DELETE` data and `PUT .../tags` (`internal/api/attachments.go`), the data type fields of .NET, `a.FileAnalyzer` and `a.FileValidator`, built-in count and element validators, shadow fields, `UpdateDataElement` in the Storage client | All six tests of the converted Cypress app pass |
| Converted app | `examples/expression-validation-test` from `src/test/apps/` (SSB code lists frozen as files, `AllTagsValidator` ported) | 6 of 6 tests, three runs each |
| Token sources | One cache for every source, `internal/platform/maskinporten` (RFC 7523 grant, settings file with reload), `orgtoken.FromConfig` (localtest, Maskinporten, none) | Unit-tested against a strict fake, run once through localtest's fake Maskinporten and the real Authentication exchange |
| Full stack | `localtest-up.sh --full --switch`, real pdf3, real PDP, the service owner as principal in PDF mode, the step-up at instantiation (`{"RequiredAuthenticationLevel":"3"}`) | PDF rendered from the Go app's own page; 11-row deny matrix measured |
| M3 review fixes | PA-1 to PA-3 and PP-1 to PP-13 of [`review/m3-process-api.md`](review/m3-process-api.md) and [`review/m3-platform-packages.md`](review/m3-platform-packages.md), each with a regression test | All 16 findings fixed |
| Bugs found on the way | JWKS in standard base64 refused (no token validated on the full stack); someone else's party was a 404 instead of a 403; `bootstrap-form?pdf=true` sent two configs .NET leaves out | Fixed, with tests (A39, A40/A42, `bootstrap.go`) |

## Failure paths against the real engine (`scripts/smoke-m4-process.sh`)

Minimal stack, `APP_PROCESS_WAIT_TIMEOUT=15s`, 135 checks, 111 s. Same result on the full stack. Detail per case, with the engine's records, in
[`m4-failure-paths-result.md`](m4-failure-paths-result.md).

| Case | Provocation | Result |
| --- | --- | --- |
| F-a | `ExecuteServiceTask` 500 three times | `process/next` 200 after about 8 s, `retryCount` 3, one PDF |
| F-b | 422 with `nonRetryable` | 500 `stepFailed` at once, next `process/next` 409 `resumeRequired`, `process/resume` 200, ended |
| F-c, F-c2 | `AcquireProcessingStatus` 422, then (c2) a PATCH | 500; same-version retry 500 again; `process/resume` recovers both when the cause is gone |
| F-d | `CommitProcessState` 500 until cleared | 504 `timeout` at 15 s, 409 `retrying` on `process/next` and `process/resume`, ended by itself after the fault was cleared |
| F-e | as F-d plus a step `retryStrategy` with `maxRetries` 3 | 500 `stepFailed` after 8 s, resume after clearing: 200 |
| F-f | `CommitProcessState` runs and its 200 is replaced by 500 | 200 after 2.7 s; Storage answered `replayed: true`; history and events without duplicates |
| F-g | step timeout of 5 s on a 9 s sleep | 200 after 6.8 s, one retry recorded as "The operation was canceled." |
| F-h | deferral of 10 s | **202** at 0.04 s, ended after 10 to 11 s |
| F-k | 25 s sleep, 15 s wait | 504 at 15 s, ended after another 10 to 11 s |
| F-l | two `process/next` at once | both 200, one acquire |
| F-i, F-j | app killed, app unregistered during a chain | the engine retried 503 and 404 until the app was back; ended |

Browser (F5, [`m4-evidence/process/`](m4-evidence/process/)): F-a showed the loader, the "having trouble" warning after two failed attempts and then the
receipt; F-b the service task failure page and, from "Prøv igjen", `process/resume` and the receipt; F-h the "still working" text and the receipt; F-c the
terminal "workflow failed" page without a retry button. Console: only the browser's own line for the deliberate 500.

O1 (a permanently failed acquire): `process/resume` already recovers it when the cause is gone, so nothing was built. When the cause is in the enqueue
itself (an oversized token), only the engine's `abandon` gets the instance out.

## Attachments and the Cypress app

Frontend specs unmodified, bundle built from `c2519eb667`, app on port 5006, one spec per run ([`m4-attachments-result.md`](m4-attachments-result.md)):

| Spec | Step 1 (no runtime change) | After attachments | Full stack |
| --- | --- | --- | --- |
| `expression-validation.ts`, 5 tests | 3 pass, 2 fail on the upload (405) | 5 pass (3 of 3 runs) | 5 passing |
| `tags-validation.ts`, 1 test | fails: no `AllTagsValidator`, then 405 | pass (3 of 3) | 1 passing |

`scripts/smoke-m4-attachments.sh`: 66 checks, about 1 s, on both stacks: the upload with an encoded file name and the stored name, every refusal with .NET's
codes, `maxCount`, tags, the app's `AllTagsValidator` through PATCH and tags, delete, submit, shadow fields after the end, and 409 after the process ended.
Browser walk ([`m4-evidence/attachments/`](m4-evidence/attachments/)): the three validation messages, upload and tag (the message goes away), delete (it
comes back), submit and receipt. Every request 2xx, console empty. A refused upload was not tried in the browser: the frontend checks size, count and
endings before it sends.

## Authorization and PDF on the full stack

Switch to the full stack: 83 s, no image pulled. The containers use about 2.1 GB against 1.1 GB for minimal (`docker stats`; `m4-evidence/stack/`).

| Check | Result |
| --- | --- |
| `scripts/smoke-m4-authz.sh` (17 checks) | PASS. Level 2 instantiate: 403 `{"RequiredAuthenticationLevel":"3"}`, no instance created. Someone else's party, 30003 without a role, an action no task declares, org `ttd` confirming, another org reading: 403. Control row: 201, 200, `read` and `write` true |
| Level 2 on an existing instance | Storage refuses the read first: `process/next` and `enriched` answer its plain 403, not the app's "User is not authorized…" text |
| Policy without org `write` (by hand) | 504 after 20 s, callbacks retried; after the policy was restored the same chain finished by itself |
| PDP unreachable (by hand) | instantiate 201, `enriched` 500, `process/next` 403 |
| `scripts/smoke-m4-pdf.sh` | PDF from pdf3: 24,691 bytes, 503 ms render, `pdftotext` has every submitted value and the receipt header; pdf3's log has one request and no error; the 7 requests of the PDF browser answered 200 as `service-owner` |
| The same for `expression-validation-test` | 32,899 bytes, 602 ms |
| Browser, form to receipt, download | `Kvittering.pdf` 23,289 bytes with the entered values; 0 console messages, 0 of 28 requests failed ([`m4-evidence/pdf-real/`](m4-evidence/pdf-real/)) |
| `go test -tags integration ./internal/authorization` | PASS on both PDPs (the test tells them apart by `sign`) |

Before the full-stack run, the PDF page was opened the way pdf3 does (service owner cookie, headless Chromium) on the minimal stack: ready in 777 ms, 0 failed
requests, also with the instance parked in `Task_Pdf` ([`m4-evidence/pdf/`](m4-evidence/pdf/)).

## Token sources

`scripts/smoke-m4-token.sh` (full stack only): writes a throw-away RSA key into a settings file, restarts the app with
`RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME` and a host name other than `local.altinn.cloud`, and runs `smoke-m3` (28 checks) with every callback
acting on a token that came from localtest's fake Maskinporten and the real Authentication exchange. PASS. The script first sends a grant with a broken
signature and gets a token, to show that **the fake proves the call shape only**.

The unit tests carry the rest: a strict fake that verifies RS256 against the registered key, `kid`, `iss`, `aud` (well-known and fallback), sorted `scope`,
`exp - iat` at most 120 s, unique `jti`, form fields, the exchange header and query (`TestFakeIsStrict` proves each rule). The grant's header and claims
were compared with what .NET's `JsonWebTokenHandler` produces for the same descriptor.

## What the runtime does now

| Part | Package |
| --- | --- |
| Attachment routes: upload, delete, tags, .NET's order of checks and answers, file name decoded | `internal/api/attachments.go`, `mimetypes.go` |
| `a.FileAnalyzer`, `a.FileValidator`, `app.Change` with `Binary` and `Deleted` | `app`, `internal/api/hooks.go` |
| Built-in validators for count, size, content type and file scan; shadow fields stripped at task end | `internal/validate/datacount.go`, `formdata/shadow.go` |
| Maskinporten grant client, settings file with reload, service owner source with the shared cache, selection | `internal/platform/maskinporten`, `internal/platform/orgtoken` |
| Service owner principal in PDF mode, parties for org callers, the step-up at instantiation, unchecked party lookup | `internal/api/parties.go`, `instances_stepup.go`, `internal/platform/register` |
| JWKS in standard base64 | `internal/auth/validator.go` |
| Test seams: `WithMiddleware`, `WithTestStepOverride`, `APP_PROCESS_WAIT_TIMEOUT`, `APP_PDP_URL`, `APP_HOSTNAME` | `app/options.go`, `internal/config`, `scripts/run-example.sh` |

## Decisions taken without the owner

The ones that change behaviour, all in [`to-discuss.md`](to-discuss.md):

- The app asks the PDP for `instantiate` to learn a level shortfall (O13), the third exception to `design/authorization.md` after `process/next` and the
  task flags.
- localtest is chosen before Maskinporten, as .NET does; the plan said the reverse, which would put every localtest-v2 run on Maskinporten.
- An unusable Maskinporten file stops the start outside localtest, as in .NET.
- File name decoded on upload (O7); validators see the file's bytes (O10); a form data type on `POST data/{type}` answers 501.
- A Storage 403 on a callback is still retried (500) and now names `policy.xml` in the log.

## Not verified

- **Anything against real Maskinporten, a real Authentication or a real Altinn environment.** Whether Maskinporten accepts this exact assertion, what it
  answers for an error, whether the real exchange returns a raw JWT. The fake is modelled on .NET's client and RFC 7523, not on observed traffic. A later
  run needs the owner's decision, a registered client and key handling.
- .NET against the same faults, the same deny matrix or the same uploads: nothing of .NET was run in M4. Every ".NET does" in the result documents is read
  from source at `c2519eb667`.
- File analysers and validators on the real stack: neither example app registers one (`kun-a4` of the plan was not added). `minCount` at `process/next`
  on localtest (the converted app has `minCount 0`), file scan (`enableFileScan` is false everywhere), `allowedContributors` with a service owner token,
  `actionRequiredToWrite` against a denying PDP.
- The step-up in the browser (level 2 login, redirect to the level picker) and the "no access" page for 30003: only the API answers are measured.
- The PDF of an instance with attachments, and `options` or `datalists` in PDF mode (the routes do not exist).
- Failure-storm breaker, a `Held` workflow, a deferral past the engine's wait budget, and faults in a confirmation-task transition or in
  `CommonTaskInitialization`/`DeleteDataOnProcessEnd`.
- The policy-variant row of the deny matrix is run by hand; `smoke-m4-authz.sh --policy-variant` is a stub.
- Cypress on the minimal stack after the full-stack changes; memory under load (one sample after the runs).
- Atomicity of an upload (the element is stored before the task hooks run).
- A review of the M4 code: the three review reports cover M1 to M3. The M4 code was written and tested by its authors only.

## Open decisions for the owner

The full list, with defaults, is in [`to-discuss.md`](to-discuss.md), sections "M4" onwards. The most important:

1. **Real Maskinporten.** Keep the research on fakes, or run once against test Maskinporten? It needs the owner's decision, a registered client and
   a key. Until then the process works on localtest only in practice.
2. **Report M1** ([`dotnet-oddities.md`](dotnet-oddities.md)): .NET's `MaskinportenClient` puts the whole response body, possibly the access token, in an
   exception message. Privately, if the repository has a security policy?
3. **A persistent acquire failure** has no way out short of the engine's `abandon`. Should `process/resume` abandon and restart an acquire whose
   transition never committed (O1)?
4. **A Storage 403 on a callback** (a policy without org `write`): keep retrying (the chain finishes by itself after a policy fix) or fail permanently?
5. **Subforms:** build form data through `POST data/{type}` with prefill, or keep subforms out of scope?
6. **Code lists:** keep frozen SSB files for test apps, or build an options provider hook or an SSB client? Apps in production expect current lists.
7. **Level 2 on an existing instance** gets Storage's plain 403; only instantiation can send the frontend to step up. Accept, as .NET's `process/next`
   403 has no level either (A26)?
8. **The example policy** gives the service owner no `delete`; the scripts clean up as the instance owner. Change the policy?
9. **`enriched` when the PDP denies `read`:** Go lets Storage's read decide (200 with `read` false); .NET asks the PDP itself and answers 403.

## Remaining gaps toward the M4 scope in the README

The README's M4 row named "attachments, studioctl, template, conformance suite, security review" in a test environment. Status, checked against the result
documents and `internal/api`:

| Item | Status |
| --- | --- |
| Attachments | Done for upload, delete, tags, validation and shadow fields |
| A test environment | **Not done.** Only localtest, in two modes. No tt02 or at22, by decision |
| studioctl support (`studioctl run` for an app without `App/*.csproj`) | Not started. The scripts of this repository start the example app; `studioctl` is only used to start the stack |
| App template for Studio | Not started. `examples/form-app` and `examples/expression-validation-test` are hand-made |
| Conformance suite | Started, not a suite: the shared expression tests, the recorded .NET traffic in `m1-reference/` and `m3-reference/`, and 9 smoke scripts. No contract tests against Storage and the engine, nothing in CI, no run against a .NET app in M4 |
| Security review | Not done. The M3 reviews found PA-1 (a denial of service through `language`) and PA-2; the M4 code (attachments, token source, step-up, PDF mode) was not reviewed |
| A Maskinporten run | Not done (above) |

Runtime features the frontend or .NET apps have and Go lacks, verified with `grep` in `internal/api` (routes are registered in `api.go`, `instances.go`,
`attachments.go` and `process.go` only):

- **Secure options and datalists:** `GET api/options/{id}` is the only options route and reads `options/<id>.json`; `lib**` answers 501 (the message still
  says "planned for milestone M3"). There is no instance-scoped options route, no `datalists` route, no options provider hook (`IAppOptionsProvider`), no
  data list provider.
- **Subforms:** `POST data/{type}` of a form data type answers 501.
- **Stateless and anonymous data:** no `v1/data` routes. `POST instances/create` answers 501 (`internal/api/stubs.go`).
- **`GET instances/{partyId}/{instanceGuid}`** is not a route (404); only `enriched` exists.
- **No app hooks for the process** (task start and end, process end), no prefill, no user actions. Signing, payment and eFormidling are outside the
  target, and a task type other than `data`, `confirmation`, `feedback` or `pdf` stops the start.
- **SSE** instead of polling the engine: not built (O4). **Deferral as an app API** (O2): not built; the 202 path is covered by the fault wrapper only.
- **An app-facing Maskinporten client** (`IMaskinportenClient`): not built. Only the service owner token exists.
- **Plain `PUT data/{id}`** of a binary (replace): not a route.

Other known gaps are in each result document under "Not verified" and "Differences from .NET".

## Measured

- Code: 68,437 lines of Go in 298 files (`git ls-files '*.go' | xargs wc -l`), 36,572 of them in 165 non-test files and 31,865 in 133 test files; 843 of them in
  the two examples; 692 test functions. M3: about 31,700 and 27,400.
- Dependencies: still five (go-jose, jsonschema, regexp2, go-jmespath, `golang.org/x/text`). The Maskinporten source added none.
- Binary of `examples/form-app`: 18.8 MB (18,821,472 bytes; `go build`, no flags).
- Oddities in [`dotnet-oddities.md`](dotnet-oddities.md): 149, 46 of them from M4 (A13 to A42, S8, M1 to M7, F1, P50 to P56).
- Scripts: 14 in `scripts/`, 9 of them smoke scripts.
- PDF: 503 to 602 ms in pdf3, `process/next` to the end with the real PDF 943 to 959 ms (M3 with the emulator: about 170 ms).
- Memory: 1.1 GB (minimal) and 2.1 GB (full) for the stack containers; pdf3 77 MB idle, 161 MB after a few renders.

## Contradictions between the documents

Found while writing this; none changes a result.

- `to-discuss.md` says "145 and counting" and lists A1 to A38 and A13 to A38; [`dotnet-oddities.md`](dotnet-oddities.md) has 149 items up to A42.
- `design/m4.md` earmarks P40 and P41 for the M4 oddities; P40 to P44 were taken by the M3 platform review, and the M4 ones are P50 to P56.
- [`m4-token-result.md`](m4-token-result.md) lists "the `process/next` flow end to end with the Maskinporten source" and the run against localtest's fake as not
  verified; [`m4-full-stack-result.md`](m4-full-stack-result.md) section 5 did both.
- [`m4-pdf-authz-prep-result.md`](m4-pdf-authz-prep-result.md) expected "User is not authorized…" for level 2 `process/next` and a possible 200 for `enriched`;
  measured: Storage's plain 403 for both (`m4-full-stack-result.md`, rows 3 and 4).
- `to-discuss.md` keeps the PDP-outage row "matches .NET's 500 on enriched (A1)"; `design/authorization.md` and the prep result say .NET answers 403 there,
  because its own `read` check comes first.
- `scripts/smoke-m0.sh` is reported as 49 checks ([`m0-result.md`](m0-result.md)); the saved run (`m4-evidence/stack/smoke-m0-full.txt`) has 48 check lines
  and the summary line.
