# To discuss

Things found or decided while the owner was away, collected in one place. Each line points to where the detail is.

## Decisions taken by default (overrule any of them)

| What | Default built | Where |
| --- | --- | --- |
| Who authorizes the user's action at `process/next` | The PDP, through `internal/authorization`. An exception to `design/authorization.md` | `design/process.md` D4, Q1 |
| M3 depends on the workflow engine | Yes, no in-request fallback | D1, Q2 |
| An action no task declares (`foo`, or `reject` where the BPMN does not list it) | 403 before the PDP is asked. .NET accepts `foo` and treats `reject` as an abandon | Q3, Q10, `docs/m3-wp45-notes.md` section 3 |
| Callback state and token format | Go's own (camelCase instance); a running app cannot be handed from .NET to Go mid-transition | D3, Q4 |
| Service owner token outside localtest | Not built; Maskinporten in M4. The process routes answer 501 there | Q5 |
| `OnInstantiate` hooks for data auto-created at a later task | Not run | Q6 |
| Instance events at instantiation | Not written (instantiation is not in the engine) | D5, Q7 |
| App startup on files that cannot be used (layout, schema, `validation.json`, `calculation.json`, `process.bpmn`) | The app refuses to start. .NET fails at first use | `docs/m2-result.md`, `docs/m3-wp1-notes.md` |
| A schema `pattern` that takes too long | One budget of 500 ms per validation; values not reached are treated as valid and the run is logged as incomplete | `docs/review/m2-validation-and-calculation.md` V-1 |
| JSON Schema validation raises what the frontend raises, not what .NET's data annotations raise | `enum`, `format`, `minItems` give issues; schema `required` does not | `docs/m2-schema-validation-notes.md` |
| Example app policy | Merged with the reference app's, keeping minimum authentication level 3 for the org (reference: 2) | `docs/m3-wp6-config-notes.md` |
| `language` (or `lang`) of `process/next` that is not a short language code | 400. A code is 2 to 16 ASCII letters and hyphens, starting with a letter (`nb`, `nb-NO`, `zh-Hant`). .NET takes any string, and a long one makes the callback token too big | `docs/review/m3-process-api.md` PA-1 |
| `process/next` and `process/resume` without `PlatformSettings__ApiAuthorizationEndpoint` | 501, with a startup warning when the engine is configured (before: every action permitted). The task flags of `GET process` still assume every action is permitted | `docs/review/m3-process-api.md` PA-2 |
| The release that hard deletes the instance (`autoDeleteOnProcessEnd`), delivered again | Done: Storage's 404 counts as already deleted. .NET fails it as retryable and the engine retries it for a day | `docs/review/m3-process-api.md` PA-3 |
| A process state too big for the engine and the callback route (`workflow.MaxEscapedStateSize`, 28,000,000 bytes measured as the engine escapes it) | Refused by `workflow.Seal`: in `process/next` before anything is enqueued (today a 500 "Process next failed"), and in a callback as a permanent 422 "State Too Large" (the instance then stays `processing`, as before, but with a reason). Before: a state that grew inside a chain was refused only as a 413 by the next callback | `docs/review/m3-platform-packages.md` PP-7 |
| `process.bpmn` that .NET would read differently | Elements and attributes are matched by namespace; a root other than `bpmn:definitions`, a second `bpmn:process` and a repeated attribute stop the app at startup. All example, fixture and Studio test-app files parse as before. .NET does not refuse a second process element | `docs/review/m3-platform-packages.md` PP-8 to PP-10 |
| What the Storage client refuses before sending a save | A process event without `processInfo` (Storage would break `process/history` for good, P40), a multipart part name that is not an RFC 7230 token, a content type with CR/LF/NUL, and part headers over 8 KiB (a file name of about 1,100 or more non-ASCII characters). The fakes refuse the same | `docs/review/m3-platform-packages.md` PP-1 to PP-4 |
| `UpdateDataElement.Refs` | `nil` leaves the refs alone (sent as `null`), an empty slice clears them (sent as `[]`). Before, both were left out and an empty slice could not clear them | `docs/review/m3-platform-packages.md` PP-5 |

## Strange things

- [`dotnet-oddities.md`](dotnet-oddities.md): 172 and counting, by area, each with the .NET file and line, whether a shared test enforces it,
  what the frontend does and what the Go port does. The frontend/backend differences in expressions and validation are reported as
  [altinn-studio#22545](https://github.com/Altinn/altinn-studio/issues/22545). Not reported anywhere yet: calculations (C1 to C10), the
  process and workflow engine (P1 to P56), data annotations (S1 to S8), layout (L1 to L3), API and authorization (A1 to A64, A43 to A64 from M5), Maskinporten (M1 to M7) and the
  frontend (F1). M1 looks like a real security bug (the whole Maskinporten response body, possibly with the token, goes into an exception
  message) and should be reported first.
- A code rotation can fail callbacks for good: a replica that has not read the new codes file answers 401, and the engine treats 401 as
  permanent (P33). The Go port behaves the same.
- The Storage in the localtest stack is older than the source the design was read from: it accepts a process state change together with
  data operations in one save, and `PUT datavalues` is not refused while the process is moving and skips the version checks (P38,
  `docs/m3-wp3-notes.md`).
- The frontend evaluates an expression validation on a null value, the backends skip it (V1).
- go-jose refuses HMAC keys under 32 bytes, .NET and studioctl allow 16, so the callback token is built with the standard library
  (`docs/m3-wp2-notes.md`).
- Nobody is named as the one who rewrites the app codes file when a code rotates (`docs/m3-wp6-config-notes.md`).

## Open questions from the README that M3 touched

- README open question 1 (may a second client use the engine's callback and Storage's mutation contracts while v9 is preview) is now a
  practical one: the Go runtime does use both, and a contract change on either side breaks it. See Q9 for contract tests.

## M4 (2026-12-13)

From the M4 result documents (`docs/m4-cypress-app-result.md`, `docs/m4-failure-paths-result.md`,
`docs/m4-attachments-result.md`, `docs/m4-token-result.md`, `docs/m4-pdf-authz-prep-result.md`). The "oddities" they found are in
[`dotnet-oddities.md`](dotnet-oddities.md) (A13 to A38, S8, M1 to M7, F1, P50 to P56).

### Cypress app (`examples/expression-validation-test`)

- **Frozen SSB lists.** The Go app ships a copy of SSB's `kjønn` and `kommuner` as of 2026-12-12. Keep that for test apps, or should the
  runtime get a small code-list provider (an `options` hook, or a built-in SSB client like `Altinn.Codelists`)? Apps in production use
  `AddAltinnCodelists` and expect current lists.
  **Decided 2026-12-26:** the runtime gets a built-in SSB client, like `Altinn.Codelists`. Not built yet.
- **Test users of the converted app.** The app has no `testData.json`, as the .NET app, so the localtest Register serves its whole seed
  beside `go-form-app`'s two users while this app is registered (only when every app posts test data is the seed left out). Should the
  Go example ship a `testData.json` with Ola Nordmann, to keep the user list small and deterministic?
  **Decided 2026-12-26:** no, keep it as the .NET app, without `testData.json`.
- **Keeping the frontend worktree.** `/home/agent/code/.worktrees/as-cypress` (altinn-studio at `c2519eb667`, with `node_modules` and the
  Cypress 15.20.1 binary in `~/.cache/Cypress`) was kept for re-running the six tests. Remove it with
  `git -C /home/agent/code/altinn-studio worktree remove --force /home/agent/code/.worktrees/as-cypress` when no longer needed.
- **Instances left in Storage** (also from the attachments work). The Cypress runs and the manual walks created about 40 instances of
  `ttd/expression-validation-test` for party 512345 that were not deleted (the specs do not clean up; the smoke scripts do). Harmless in
  localtest.

### Failure paths

Defaults taken:

| What | Default built | Where |
| --- | --- | --- |
| Test-only step retry settings (O3) | An app option, `app.WithTestStepOverride`, answered per instance and command, refused unless `ASPNETCORE_ENVIRONMENT=Development`; not the plan's two environment variables (one global setting cannot run F-d and F-e in one process) | `docs/m4-failure-paths-result.md`, "What was built" |
| `APP_PROCESS_WAIT_TIMEOUT` | Go runtime variable, a Go duration; unset is 100 s. Not test-only (an operator may want it), but nothing sets it outside the smoke script | `internal/config/config.go` |
| The fault wrapper | In the example app only, behind `FORMAPP_TEST_FAULTS=1` and Development; the control route has no authentication | `examples/form-app/faults.go` |
| O1 | Nothing built: `process/resume` already resumes a failed acquire. Abandon-and-restart for a persistent cause proposed, not built | `docs/m4-failure-paths-result.md`, "O1" |
| O2, O4 | Not in M4, as planned (the 202 path is covered by the wrapper's `defer`) | `design/m4.md` 1.4 |

Strange things:

- A persistent acquire failure has no way out short of `abandon` against the engine. The frontend offers none, and tells the user to contact
  support. Should `process/resume` abandon and restart an acquire whose transition never committed? (P45 update)
  **Decided 2026-12-26:** no. Go mirrors .NET; P45 and P50 are to be reported upstream as oddities.
- `process/next` answers 500 the second time and 409 `resumeRequired` after a change, for the same stuck state (P50).
- The front door answers 503 for an app that was killed, and 404 without the marker for an app that was unregistered; both are retried, so a
  restart or redeploy during a chain is harmless (F-i, F-j). The `process/next` that was waiting at that moment answered 503 to the user (its
  connection went with the app); the next `enriched` showed the ended instance.
- After F-e, the resumed step shows `retryCount 0` and four errors (the engine resets the count on resume, P52).

### Attachments

- **Form data through `POST data/{type}`** (subforms): 501 now. Build it with prefill and `OnInstantiate`-like hooks, or keep subforms out of
  scope?
  **Decided 2026-12-26:** build all of it: create and delete of form data elements with prefill and a hook, and the
  Subform component in the layout model, validation and PDF. Not built yet.
- **Locked elements**: .NET and Storage let a user delete or retag a locked element (A22). Mirror (done) or refuse in Go?
  **Decided 2026-12-26:** leave it as it is. Locked elements are deprecated in v9, so it does not matter much.
- **Validation after upload/delete**: mirror .NET's "only with `ignoredValidators`" (done, A27), or always validate incrementally, which would
  refresh attachment-only validators without a follow-up PATCH?
- **Upload atomicity**: the element is created before the task hooks run; a hook error leaves it. Stage it (needs the `mutations` endpoint,
  O8) or accept?
- **PATCH got stricter**: it now runs the full `GetUpdateProblem` (PDF type, `allowedContributors`), as .NET does.
- **A file validator in `go-form-app`** (A5's `kun-a4`): not added, since `examples/form-app` was owned by the concurrent process work. Add it
  once that work is merged, with a smoke check on the real stack.
  **Done 2026-12-26:** added with `scripts/smoke-m5-file-validator.sh` (10 checks on the minimal stack), see
  `docs/m5-file-validator-result.md`. `minCount` is 0, not the plan's 1. The upload was not tried in the browser.

### Token (Maskinporten)

- **Selection order differs from the plan's wording.** T1 in the plan says "Maskinporten when the secrets file is configured, else
  localtest". Implemented: localtest host first (.NET's order), then Maskinporten. With the plan's order, every localtest-v2 run would
  switch to Maskinporten, because the runners always write a local client there. T2 already plans for this: it sets
  `GeneralSettings__HostName` to something else.
- **Settings names.** The brief asked for `maskinporten-settings.json` / `MaskinportenSettings__*`. The monorepo .NET reads neither name
  directly, only `$RUNTIME_APP_SECRETS_DIR/$RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME`, by design. app-lib 8 reads
  `{AppSettings:RuntimeSecretsDirectory}/maskinporten-settings.json`. Go follows the monorepo. Should Go also accept app-lib 8's layout, or
  environment overrides for development?
- **Unusable file stops the start.** Go mirrors .NET outside localtest. The alternative is to start with no source (501) and log an error.
  Owner's call.
- **Retry policy.** Go retries where .NET does not (see `docs/m4-token-result.md`). Is a retry on the grant wanted, given that Maskinporten
  counts requests per client? Should the exchange's 500 be retried?
- **No app-facing Maskinporten client.** .NET apps call `IMaskinportenClient` for their own APIs (scopes, `consumer_org`, `resource`, system
  user, `UseMaskinportenAuthorisation`). `maskinporten.Client` could become that API. Not in M4. (Related: the row "Service owner token
  outside localtest" above.)
- **Never against real Maskinporten.** Any later step that wants evidence beyond the fakes, for example a test client in test Maskinporten,
  needs the owner's explicit decision, a registered client and key handling. The token work did none of that.
- **Report M1.** The .NET `MaskinportenClient` puts the whole response body, possibly the access token, in an exception message
  (`dotnet-oddities.md` M1). Report it upstream, privately if the repository has a security policy?

### Authorization and PDF (P1, Z1)

From `docs/m4-pdf-authz-prep-result.md`, `design/m4.md` (O13 and O14, the table of section 4.3) and
`design/authorization.md`. The oddities found are A35 to A38 in [`dotnet-oddities.md`](dotnet-oddities.md).

Defaults taken:

| What | Default built | Where |
| --- | --- | --- |
| O13, step-up at instantiation | The app asks the PDP for `instantiate` after the party lookup, only to learn a level shortfall, and answers 403 `{"RequiredAuthenticationLevel":"3"}` as .NET. A plain deny or a PDP error goes on to Storage, which decides (its 403 is `instance_forbidden`, no level). An exception to `design/authorization.md`, limited to `instantiate` and to the step-up hint; Storage still decides every other deny. `design/authorization.md` was updated on 2026-12-13 and now lists the three places the app asks the PDP (`process/next` and resume; the task flags of `enriched`, `GET process` and the `process/next` answer; the instantiate step-up) and why | `design/m4.md` O13, `design/authorization.md`, `internal/api/instances_stepup.go`, A35 |
| `enriched` when the PDP denies `read` | 200 with `currentTask.read` false; Storage's read of the instance decides access. .NET asks the PDP for `read` itself and answers 403 (`InstancesController.cs:245-257`), although Storage has already authorized the read with the same token. Overrule? | `internal/api/instances.go` `handleEnriched`, `internal/api/instances_permissions.go` `taskPermissions` |
| PDP outage | `process/next` 403 (a deny), `enriched` 500 (O14, kept; the .NET 500 of A1 comes from the multi decision, but .NET's own `read` check, before it, would already answer 403 for an outage); `instantiate` goes on to Storage | `design/m4.md` O14, A1, A35 |

Questions:

- **Digdir org in the example's test data.** Should `examples/form-app/App/wwwroot/testData.json` keep the Digdir org (991825827, party
  500006) once the localtest image includes localtest-research `cb7a2541` (service owners are always parties)? It is redundant there and may
  conflict with the seed in full mode. The image `sha-ed6d018` does not have the commit yet.
- **`bootstrap-form?pdf=true`** now leaves out `expressionValidationConfig` and `calculationConfig` as .NET does
  (`FormBootstrapService.cs:271,283`) and matches `pdf` ignoring case (`internal/api/bootstrap.go:66-68`). Before, Go sent both configs
  for a writable element. Fixed, not a question. A38 (two data elements of one type, 500 in .NET, 400 in Go) was found there.
- **Open: no counterpart to `IncludeCalculationDependencies`** in Go (`FormBootstrapService.cs:111-114`, `:615`). Irrelevant in PDF mode.
- **Open: secure `options` and `datalists` routes** are not registered in Go, so an app that uses them in a PDF gets 404 (the frontend's
  handling was not checked).
- **Open: hard delete while `processing`.** Storage refuses a hard delete (409 "Process status did not match expected status") while
  the instance's process status is `processing`, and cancelling the engine workflow does not clear it. Observed on the minimal stack
  while cleaning up a test instance parked at Task_Pdf (resume, then delete, worked).

### Full localtest stack (S2, P2/P3, Z2/Z3, T2)

From [`m4-full-stack-result.md`](m4-full-stack-result.md). Oddities A39 to A42 in [`dotnet-oddities.md`](dotnet-oddities.md).

Defaults taken:

| What | Default built | Where |
| --- | --- | --- |
| JWKS in standard base64 (A39) | Accept it: `n`, `e`, `x`, `y` are rewritten to base64url before go-jose parses the key set; one unparsable key is skipped, not the whole set. A key set that cannot be used at all is a warning in the log (it was a debug line, and every user was silently anonymous) | `internal/auth/validator.go`, `internal/auth/middleware.go` |
| Instance owner lookup (A40, A42) | Unchecked, as .NET (`POST parties/partylist?fetchSubUnits=true`), for instantiate, `enriched` and the `process/next` answer; failures keep Go's mapping (5xx is 502, not .NET's 403) | `internal/platform/register/client.go`, `internal/api/instances.go`, `internal/api/process.go` |
| A Storage 403 on a workflow callback | Still retried (500), now with an error line that names `config/authorization/policy.xml` and the org, as .NET's `ServiceOwnerAuthorizationDiagnostics` does. Should it be permanent (422 `nonRetryable`) instead? A policy fix makes the retried chain finish by itself (seen: row 10 of the deny matrix recovered once the policy was restored), which a permanent failure would not | `internal/api/callbacks.go` |
| Access log | Every line names the caller's kind (`principal=user|service-owner|organisation|anonymous`) and marks the PDF browser's API calls (`pdf=true`, from `X-Altinn-IsPdf`); the workflow callbacks show as `anonymous` (their token is not an Altinn JWT) | `internal/api/api.go` |
| A new Maskinporten token | One info line per new token (client, expiry, never the token) | `internal/platform/orgtoken/maskinporten.go` |
| User 30003 | `regna` on 530001 only (a role the policy does not grant); a person always has `priv` on their own party in the real Access Management (A41) | `examples/form-app/App/wwwroot/testData.json` |
| Cleanup in the scripts | As the instance's owner, not the service owner: the example policy gives the org no `delete`, so the real PDP refuses the org's hard delete (the permit-all emulation allowed it) | `scripts/smoke-m4-authz.sh`, `scripts/smoke-m4-pdf.sh`; the older scripts already fell back to the user's token |

Strange things:

- **The localtest Storage image lags its source.** `localtest-storage:sha-ed6d018` answers a denied instantiation with an empty 403
  (`return Forbid()` at that commit), while the vendored source at HEAD and altinn-studio at `c2519eb667` answer
  `AuthorizationProblems.Forbidden()` (`{type: instance_forbidden, ...}`). Anything measured against the image is the older behaviour.
- **Level 2 on an existing instance** never reaches the app's own PDP check: Storage refuses the level-2 read of the instance first, so
  `process/next` and `enriched` both answer Storage's plain 403, not "User is not authorized to perform process next…". Only
  instantiation can tell the frontend to step up.
- **The service owner cannot delete instances of the example app** (rule 2 has no `delete`). Should the example policy give the org
  `delete`, as many service owners need for cleanup? Not changed.
- **The front door does not log the fake Maskinporten's grants** at its default level in image `sha-ed6d018`, so a run shows which
  token source was used only through the app's log.
- **Localtest's fake Maskinporten accepts an assertion with a broken signature** (by design, `MaskinportenApi.cs` `TryReadAssertion`);
  `smoke-m4-token.sh` shows it on every run, so the T2 result proves the call shape only.

Questions:

- Keep the full stack as the default for demos and the minimal stack for quick runs? Both pass every script now; the full stack costs
  about 1 GB more (measured: containers 1.1 GB minimal, 2.1 GB full, idle).
- Should Go answer a Register outage at instantiation as .NET does (403, A40) or keep 502?

## M5 (2026-12-26)

From `docs/m5-ssb-codelists-result.md`, `design/subforms.md` and `docs/m5-file-validator-result.md`. The oddities they found are in
[`dotnet-oddities.md`](dotnet-oddities.md): L3 and A43 to A51 (subforms), A52 to A64 (SSB code lists). The file validator found none.
Of the file validator only the browser check of the refusal message under the upload component remains (see "Attachments" above).

### SSB code lists

Defaults taken (from "Differences from .NET" in the result document):

| What | Default built | Where |
| --- | --- | --- |
| SSB answers 5xx, times out or cannot be reached | An error (500), not cached; the last good list for the same query (no `date`) is served instead when there is one, and kept for a minute before SSB is asked again. .NET gives an empty list cached until midnight (A52). The HTTP client times out after 10 s, .NET after 100 s | `docs/m5-ssb-codelists-result.md`, `codelists/ssb` |
| Language fallback to `nb` | On 404 and 400 (A53); an empty `language` is `nb` | same |
| Query values in the KLASS URL | Escaped (A54) | same |
| `date` parameter | `yyyy-MM-dd` only, an invalid one is a 500, empty is today; the downstream parameter keeps .NET's `MM/dd/yyyy` (A55, A56) | same |
| Sorting | By bytes, not by the process's culture (A58); the downstream parameters sorted by key | same |
| Cache | At most 1000 entries (A59) | same |
| Duplicate options provider id | Startup error (A64) | same |
| Instance options providers (`secure: true` components) | Not built | same |

Questions:

- **Provider errors are always 500.** .NET maps the status of an `HttpRequestException` (e.g. 404 from the library API) to the problem
  status. Go has no way for a provider to answer 400 (bad `date`) or 502 (upstream down). Add an error type with a status to the public
  API, or keep 500?
- **Serving the last list when SSB is down** is a deliberate deviation. Is a day-old list acceptable for `kommuner` on 1 January, when
  municipalities change?
- **Kartverket (`fylker-kv`, `kommuner-kv`) and Posten (`poststed`)** are part of `AddAltinnCodelists()` and not built. Build them the
  same way when an app needs them?
- **Instance options providers** (`IInstanceAppOptionsProvider` and the `instances/.../options/{id}` route the frontend uses for
  `secure: true` components) are not built. Next step for options?
- **Re-run the Cypress specs of `expression-validation-test`** on localtest now that `kjønn` and `kommuner` come from SSB (help texts on
  `kommuner` are new; the specs pick Oslo by `/Oslo/`). No localtest or browser run was made, since another agent owned the stack.

### Subforms

From [`design/subforms.md`](../design/subforms.md), section 6, written from reading source only. The layout model, validation and
bootstrap already handle several elements of a type; the gaps are `POST` of form data, prefill (not built at all) and a creation hook.
Seven work packages, S1 to S7, about 2 weeks of agent time without S5 and S6. Questions and the default taken in the design if they are not
answered:

| # | Question | Default |
| --- | --- | --- |
| O1 | `OnFormDataCreated(dataType)` beside `OnInstantiate`, or make `OnInstantiate` run at every creation (as .NET's `DataCreation`)? | The new hook. Settles Q6 |
| O2 | Refuse at startup a Subform whose data type is not bound to the task? .NET allows it (A43) | Refuse |
| O3 | Build the `subformPdf` service task (S5), or only the task PDF that shows all entries? | Task PDF only; S5 later |
| O4 | Prefill in a workflow callback (auto-create at a later task): `UserProfile` of which user, read with which token? | ER and DSF with the service owner token; `UserProfile` of the user who sent `process/next`, from the callback state |
| O5 | Task hooks after the Storage create with a compensating delete, or all staged before the write as .NET? | After, with the real id |
| O6 | Filter the `instance` of the POST and DELETE answers by read access, as PATCH does in .NET (A44)? | Mirror .NET (no filter); Go has no `actionRequiredToRead` filter anywhere yet |
| O7 | S6 (`subform-test` converted) in this round? | After S4, if wanted |

Not decided and not built: nothing of the design is built (it follows the owner's decision of 2026-12-26 under "Attachments" above).
