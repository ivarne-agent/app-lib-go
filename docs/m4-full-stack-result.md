# M4 phase 2 on the full localtest stack: result

Written 2026-12-13 (night), worktree `app-lib-go-m2`, from `3e80b69`. Plan: [`design/m4.md`](../design/m4.md) phase 2
(work packages S2, P2/P3, Z2/Z3, T2), checklist of [`m4-pdf-authz-prep-result.md`](m4-pdf-authz-prep-result.md).
Stack: localtest-v2 images `sha-ed6d018`, pdf3 `runtime-pdf3-worker:tt02`, studioctl from `localtest-research`
`cb7a2541`. **Nothing was run against real Maskinporten or any real Altinn environment**; the token run used
localtest's fake Maskinporten, which does not check signatures.

**State left:** full stack running, `ttd/go-form-app` on 5005 without fault injection, nothing on 5006, browsers
closed, every test instance deleted (checked per party in Storage).

## 1. The switch and memory (S2)

`scripts/localtest-up.sh --full --switch` worked the first time, in 83 s; the eight full-mode images were already
present, so nothing was pulled. Back to minimal (`--switch`) and to full again for the verification of section 6 also
worked. The order was: full (all work of sections 2 to 5 and the full column of section 6), minimal (the minimal
column of section 6), full again (smoke-m0, smoke-m4-authz and smoke-m4-pdf PASS once more; left running).

| | `free -m` available | containers (`docker stats`, sum) |
| --- | --- | --- |
| before, minimal, 5 containers | 5182 MB | 1.12 GB (postgres 297, storage 386, workflow-engine 251, localtest 100, otel-files 90 MB) |
| full, right after start | 5028 MB | 1.25 GB (still warming up) |
| full, after the smoke runs, 13 containers | 4336 MB (a Chromium of the browser walk still open) | 2.10 GB (storage 386, access-management 360, workflow-engine 227, postgres 166, pdf3 161, profile 155, register 115, resource-registry 115, authentication 109, authorization 101, notifications 79, events 65, localtest 62 MB) |

| full again, as left (fresh start, after smoke-m0, authz and pdf) | 4697 MB | 1.55 GB |

So the full stack costs about 1 GB more than the minimal one, as the plan estimated. pdf3 rose from 77 to 161 MB after
a few renders. Raw output: `docs/m4-evidence/stack/before-minimal.txt`, `after-full.txt`.

## 2. Checklist (from the prep result), item by item

| # | Item | Result |
| --- | --- | --- |
| 1 | Re-register, test-data merge (org 991825827 / party 500006) | `GET register/api/localtest/apps`: `{"status":"TestData","persons":3,"orgs":1}`, `"conflicts":[]`, `"warnings":[]`, 3 users, 4 parties. No conflict with the seed's Digdir; the `orgs` entry stays. `docs/m4-evidence/authz/register-testdata-report.json` |
| — | (found first) every token rejected | The app answered every user with a redirect to the login (index) or 401 (API). Cause: the real Authentication's JWKS has `n` in standard base64; go-jose refuses it, and the app logged only at debug level. **Runtime bug, fixed** (section 3, A39) |
| 2 | O13: level-2 instantiate | App: **403 `{"RequiredAuthenticationLevel":"3"}`**, no instance in Storage (query for 530001: `count 0`). Storage directly with the same token: **403 with an empty body** (`Content-Length: 0`), not the `instance_forbidden` problem the prep read in the source: image `sha-ed6d018` still has `return Forbid()` there. Either way Storage gives no level, so O13's step-up is needed. `docs/m4-evidence/authz/o13-level2-instantiate.txt` |
| 3 | PDP obligation for instantiate | Direct `POST authorization/api/v1/decision` (30001, level 2, instantiate, party 530001): `Permit` with obligations `urn:altinn:obligation:authenticationLevel1` = `3` (category `minimum-authenticationlevel`) and `authenticationLevel2` = `3` (`minimum-authenticationlevel-org`). `Decision.RequiredAuthenticationLevel` is therefore "3" (checked by the integration test). `docs/m4-evidence/authz/pdp-instantiate-{request,response}.json` |
| 4 | `smoke-m4-authz.sh` | First run: 2 FAIL (rows 5, 6) and 4 instances not deleted. Row 5 was a **runtime bug** (Go read the owner party with the checked Register route: 404 "Cannot lookup party." instead of the PDP's/Storage's 403; fixed, A42/A40). Row 6 and the cleanup were **script expectations** (30003 has `priv` on its own party; the org may not delete). After the fixes: **PASS**, rows 10 and 11 SKIP (done by hand, below). `docs/m4-evidence/authz/smoke-m4-authz-full.txt` |
| 5 | 30003's rights in Access Management | `authorizationdb.dbo.assignment`: Siri Utenrolle → herself: `privatperson` and `selvregistrert` (from `seln`). The PDP permitted her `instantiate`, `read`, `delete` on 530003 and `NotApplicable` for `foo`. Access Management's `authorizedparties` shows `authorizedRoles: []` even so. So a person always has `priv` on their own party (A41). Test data changed: 30003 now has `regna` on 530001 only; PDP for her on 530001: `NotApplicable`; row 6 asks there |
| 6a | Real PDF | Done in section 4 (both apps, script and browser) |
| 6b | Park at Task_Pdf (optional) | Not repeated: the full-stack run renders the parked state for real (the PDF service opens `…/Task_Pdf` while the instance is at Task_Pdf) |
| 7 | Org party in full mode | The real Register resolves 991825827; the PDF browser's requests (index, `enriched`, `parties`, `bootstrap-form`) all answered 200 as `service-owner` |
| 8 | smoke-m0..m3 and the integration test | smoke-m0, m1, m2, m3 **PASS** unchanged. `go test -tags integration ./internal/authorization` failed once: it expected a permit-all PDP (`sign` permitted). **Test expectation**, fixed: it now tells the PDPs apart by `sign` and on the real PDP also checks that level 2 gives `RequiredAuthenticationLevel` "3" and that 530002 is a plain deny. PASS on both stacks |
| 9 | Row 11, PDP unreachable (by hand) | `APP_PDP_URL=http://127.0.0.1:1/ scripts/run-example.sh` (new knob). Instantiate **201** (warn "PDP check of instantiate failed; leaving the decision to Storage"); `enriched` **500**; `process/next` **403** "User is not authorized to perform process next. Task ID: Task_1. Task type: data. Action: none."; `GET process` **500** "Failed to access process …". As designed (O14, asymmetric) |
| — | Row 10, policy variant (by hand) | Rule 2's `write` removed, app re-registered with `APP_PROCESS_WAIT_TIMEOUT=20s`: `process/next` **504** `{"workflowFailure":{"kind":"timeout"}}` after 20 s; the log shows `AcquireProcessingStatus` → Storage `mutations` 403 → 500, retried by the engine. Policy restored and re-registered: the same instance's chain then finished on its own (ended, real PDF of 25 167 bytes). The log line did not say why; **improved**: a Storage 403 on a callback now logs that `policy.xml` must give the org read and write (as .NET's diagnostic) |

The deny matrix of `design/m4.md` 4.2 as measured on the real PDP (row numbers of the script):

| Row | Caller / call | Answer |
| --- | --- | --- |
| 1 | 30001 L3: instantiate, PATCH, enriched | 201, 200, 200 with `read`/`write` true |
| 2 | 30001 L2: instantiate | 403 `{"RequiredAuthenticationLevel":"3"}` (from the app, O13) |
| 3 | 30001 L2: `process/next` | 403 problem `{"title":"Forbidden","status":403}`: Storage refuses the level-2 read of the instance before the app's own PDP check, so not the "User is not authorized…" text the handler test pins for a readable instance |
| 4 | 30001 L2: `enriched` | 403 (Storage's read) |
| 5 | 30001 L3 on 530002: instantiate; `enriched` of 30002's instance | 403 `{"title":"Forbidden","status":403}` (Storage's empty 403 mapped); 403 |
| 6 | 30003 L3 on 530001 (`regna`): instantiate | 403 |
| 7 | 30001 L3 `process/next {"action":"foo"}` | 403 "User is not authorized to perform process next. Task ID: Task_1. Task type: data. Action: foo." (before the PDP) |
| 8 | org ttd: `enriched`; `confirm` on Task_2 | 200; 403 |
| 9 | org skd: `enriched` | 403 |
| 10 | policy without org `write` | 504 timeout, callbacks retried (by hand, above) |
| 11 | PDP unreachable | instantiate 201, `enriched` 500, `process/next` 403 (by hand, above) |

## 3. Bugs found and fixed (runtime), with regression tests

| Bug | Fix | Tests |
| --- | --- | --- |
| **No token validated on the full stack.** Altinn Authentication serves the JWKS with `n`/`e` in standard base64 with padding (`OpenIdController.cs:105-106` of the vendored Authentication); go-jose refused the whole key set, every caller was anonymous, and the only trace was a debug line | `internal/auth/validator.go` `parseKeySet`: `n`, `e`, `x`, `y` rewritten to base64url first; a key that still does not parse is skipped. `internal/auth/middleware.go`: a key set that cannot be used is a warning, not a debug line | `internal/auth/jwks_base64_test.go`: `TestValidateAcceptsStandardBase64KeySet` (a modulus with `+`/`/` and padding; fails without the rewrite, checked), `TestUnusableKeySetIsLoggedAsWarning` |
| **Someone else's party was a 404.** Go read the instance owner with `GET parties/{id}`, which the real Register refuses (401) for a party the caller cannot represent; .NET reads it unchecked (`POST parties/partylist?fetchSubUnits=true`) and leaves the decision to the PDP and Storage | `register.Client.GetPartyUnchecked` (`internal/platform/register/client.go`, fake in `fake.go` with a `Checked` set that mimics the real Register), used for instantiate, `enriched` and the `process/next` answer | `TestGetPartyUnchecked` (request shape, 404 / missing party → not found, 401/400/500 → status error); `TestDenyMatrixInstantiateOtherParty` rewritten: someone else's party reaches the PDP and Storage (403, no step-up body) and is read unchecked only; an unknown party stays 404 (fails with the old call, checked) |

Smaller changes for diagnosis (also tested):

- Storage 403 on a workflow callback: the error line names `config/authorization/policy.xml` and the org
  (`internal/api/callbacks.go`; `TestCallbackServiceOwnerRefusedNamesThePolicy`, 403 vs 502).
- Access log: `principal=user|service-owner|organisation|anonymous` and `pdf=true` for the PDF browser's API calls
  (`internal/api/api.go`; `TestAccessLogNamesPrincipalAndPDF`). This is what the PDF check reads.
- Maskinporten source: one info line per new token, never the token (`internal/platform/orgtoken/maskinporten.go`;
  `TestMaskinportenSourceLogsNewTokens`).

## 4. Real PDF (P2, P3)

New script `scripts/smoke-m4-pdf.sh` (WP P2): submits one instance with values, downloads the stored PDF, and checks
on the full stack: `%PDF`, more than 5000 bytes, `pdftotext` has every value and the receipt header; pdf3's log has
exactly one request for the instance, "Completed PDF request" and no error or warning; every app request the PDF
browser made answered 2xx as `principal=service-owner`, the instance page among them. On the minimal stack it checks
the emulator's 602-byte stub instead. `EVIDENCE_DIR` keeps the PDF, a PNG of page 1, the text and both log excerpts.

| App | process/next | PDF | pdf3 render | App requests of the PDF browser |
| --- | --- | --- | --- | --- |
| go-form-app (30001 / 530001) | 200, ended, 959 ms | 24 691 bytes, text has Kari-PDFTEST, Nordmann-PDFTEST, 47, Nei, Eple-PDFTEST 3, Pære-PDFTEST 2, Antall totalt 5, Fullt navn, Initialer KN, the header (Go skjemaapp, 010190*****-Gunnar Skjema, Testdepartementet) | 503 ms | 7, all 200 as service-owner: `instance/530001/{g}/Task_Pdf`, the bundle `.js`/`.css`, `enriched`, `api/v1/parties`, `bootstrap-form/Task_1`, the layout schema |
| expression-validation-test (12345 / 512345, port 5006) | 200, ended, 943 ms | 32 899 bytes, text has the name, 47, Kvinne, the e-mail, Stavanger, "Expression validation test", Ola Nordmann | 602 ms | 8, all 200 as service-owner |

Evidence: `docs/m4-evidence/pdf-real/go-form-app.{pdf,txt,pdf3.log,app-requests.log}`, `go-form-app-page1.png`, and the
same for `expression-validation-test`.

Browser walk (playwright-cli, Chromium, by a subagent): login at the localtest picker as Gunnar Skjema at level 3,
the form filled (Kari-BROWSER, Nordmann-BROWSER, 47, Nei, Eple-BROWSER 3; the calculated fields showed), "Send inn",
the receipt page at `…/ProcessEnd`, download of `Kvittering.pdf` (23 289 bytes, text has the three values). **0
console messages (0 errors, 0 warnings), 0 responses ≥ 400** out of 28 requests. Evidence: `browser-0-login.png`,
`browser-1-form-filled.png`, `browser-2-receipt.png`, `browser-receipt.pdf`, `browser-console.txt`,
`browser-requests.txt` in the same folder. The instance was deleted.

## 5. Service owner token from the fake Maskinporten (T2)

New script `scripts/smoke-m4-token.sh` (WP T2), full stack only:

1. Shows the limit first: a grant whose signature is garbage gets a token from localtest's fake (200). **The fake does
   not check signatures; this proves the call shape only.**
2. Writes a throw-away RSA key as a JWK into `scripts/.run/secrets/maskinporten-settings.json` (client
   `ttd-localtest`, authority `http://local.altinn.cloud:8000/localtest/api/maskinporten/`), restarts go-form-app with
   `RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME` and `APP_HOSTNAME=go-t2.local.altinn.cloud` (a new `run-example.sh`
   knob, so the localtest short cut is not taken). App log: `source=maskinporten detail="client ttd-localtest at …,
   exchange at …/authentication/api/v1/exchange/maskinporten (NEVER RUN AGAINST REAL MASKINPORTEN)"`.
3. Runs smoke-m3 (runs A and B: 28 checks PASS), every workflow callback acting as the service owner with the
   exchanged token; the app logged one new token from the source and no token error.
4. Removes the key file and restarts the app with the localtest source.

Result: **PASS**. The host name change did not disturb anything the API-level runs use (it only feeds the cookie
domain of the session refresh, not used by the smoke runs). The front door does not log the fake's grants at its
default level, so the app's line is the evidence.

## 6. Smoke scripts and Cypress on both stacks

| Script | Full stack | Minimal stack (after the changes) |
| --- | --- | --- |
| smoke-m0 | PASS | PASS |
| smoke-m1 | PASS | PASS |
| smoke-m2 | PASS | PASS |
| smoke-m3 | PASS | PASS |
| smoke-m4-process.sh --destructive | PASS (135 checks) | PASS (135 checks) |
| smoke-m4-attachments.sh (5006) | PASS (66 checks) | PASS (66 checks) |
| smoke-m4-authz.sh | PASS (rows 10, 11 SKIP; by hand above) | SKIP (by design) |
| smoke-m4-pdf.sh (new), go-form-app / expression-validation-test | PASS / PASS | PASS (602-byte stub) / PASS (stub) |
| smoke-m4-token.sh (new) | PASS | SKIP (by design) |
| `go test -tags integration ./internal/authorization` | PASS (real PDP branch) | PASS (permit-all branch) |
| Cypress `expression-validation.ts` (5 tests) | 5 passing | not run |
| Cypress `tags-validation.ts` (1 test) | 1 passing | not run |

Cypress: `/home/agent/code/.worktrees/as-cypress/src/App/frontend`, `yarn cy:run:localtest --browser "$CHROME_PATH"
--spec test/e2e/integration/expression-validation-test/<spec>.ts`, one spec per run; their six instances were deleted
afterwards. Outputs: `docs/m4-evidence/stack/smoke-*-full.txt`, `smoke-*-minimal.txt`.

## 7. Script changes

| Script | Change | Kind |
| --- | --- | --- |
| `smoke-m4-authz.sh` | Cleanup as the instance owner (user 300NN for party 5300NN) instead of the org: the policy gives the org no `delete` | wrong expectation |
| `smoke-m4-authz.sh` | Row 6: 30003 on 530001 (`regna`, not granted) instead of her own party (where she always has `priv`) | wrong expectation |
| `smoke-m4-pdf.sh` | New (P2), mode-aware | new |
| `smoke-m4-token.sh` | New (T2), full only | new |
| `run-example.sh` | `APP_PDP_URL` (row 11), `APP_HOSTNAME` (T2); the hint lists 30003 | new knobs |
| `internal/authorization/integration_test.go` | Tells the permit-all PDP from the real one; real-PDP checks of the level obligation and a plain deny | wrong expectation |
| `examples/form-app/App/wwwroot/testData.json` | 30003: `regna` on 530001 instead of `seln` on her own party | test data |

## 8. Unverified / left

- Anything against real Maskinporten, a real Authentication or a real Altinn environment (never run, by order).
- Whether .NET's IdentityModel accepts the standard-base64 JWKS through a lenient decoder or through `x5c` (A39).
- The Cypress tests on the minimal stack after these changes (they passed there before, `m4-attachments-result.md`).
- A frontend step-up walk in the browser (level 2 login → instantiate → redirect to the level picker) and 30003's "no
  access" page in the browser (design/m4.md Z3's browser part); the API answers are measured.
- The PDF of an instance with attachments (the PDF of part 3) and `options`/`datalists` in PDF mode.
- Row 10 is manual; `smoke-m4-authz.sh --policy-variant` is still a SKIP stub.
- Memory under load (one sample after the runs).

## 9. Files changed

Go: `internal/auth/validator.go`, `internal/auth/middleware.go`, `internal/auth/jwks_base64_test.go` (new),
`internal/platform/register/{client,fake,client_test}.go`, `internal/api/{instances,process,callbacks,api}.go`,
`internal/api/{deny_matrix,process_helpers,callbacks,pdfmode}_test.go`,
`internal/platform/orgtoken/{maskinporten,select,maskinporten_test}.go`, `internal/authorization/integration_test.go`.
Example: `examples/form-app/App/wwwroot/testData.json`. Scripts: `scripts/smoke-m4-authz.sh`, `scripts/run-example.sh`,
`scripts/smoke-m4-pdf.sh` (new), `scripts/smoke-m4-token.sh` (new). Docs: this file, `docs/dotnet-oddities.md` (A39
to A42, 149 items), `docs/to-discuss.md` (section "Full localtest stack"), `docs/m0-localtest-runbook.md` (section
1.1), evidence under `docs/m4-evidence/{stack,authz,pdf-real}/`.

Checks: `gofmt -l .` empty, `go vet ./...` clean, `go test -race -count=1 ./...` green, `shellcheck -x` clean on all
scripts.
