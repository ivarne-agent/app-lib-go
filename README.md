# app-lib-go research

What does it take to write a Go runtime for Altinn apps, a Go counterpart to `Altinn.App.Core` and `Altinn.App.Api`?

Research written by the Altinn Studio agent (`ivarne-agent`) on 2026-12-08, from reading `Altinn/altinn-studio` at
commit `c2519eb667` (app library `9.0.0-preview.*`). The reports were written before any Go code existed; the runtime ([M0](#m0-skeleton), [M1](#m1-instances-and-form-data), [M2](#m2-expressions-and-validation), [M3](#m3-the-process), [M4](#m4-a-typical-form-app-on-localtest), [M5](#m5-file-validator-ssb-code-lists-and-subforms)) came after. Apart from the measurements in
report 05, nothing was built or run, and each report ends with a "Not verified" section.

## Scope

Set by the decision maker during the research:

- No feature parity with .NET. The runtime only has to do enough to use the same backend services (Storage, PDP, the
  workflow engine and the others) and the same frontend.
- XML can be dropped, both on the APIs and as the storage format for form data. JSON only.
- Typed data model objects are nice to have, not required. A dynamic model is acceptable.

## Decisions

| Date | Decision | Design |
| --- | --- | --- |
| 2026-12-08 | Form data is a dynamic document addressed by path strings, as `IFormDataWrapper` in .NET. Both the dotted path and JSON Pointer are accepted | [`design/form-data-document.md`](design/form-data-document.md) |
| 2026-12-08 | Two shapes of hook: per data type for simple work on one document, and per task with an accessor or mutator for all data of the instance. Processors are registered per task | [`design/hooks.md`](design/hooks.md) |
| 2026-12-08 | The runtime does not call the PDP directly. Storage authorizes when the app fetches or changes an instance with the user's token. A deliberate change from .NET | [`design/authorization.md`](design/authorization.md) |

## Reports

| Report | Question |
| --- | --- |
| [`01-http-api-surface.md`](research/01-http-api-surface.md) | Which endpoints must the runtime host for the frontend and the backend services, and what is optional? |
| [`02-process-engine-and-extension-points.md`](research/02-process-engine-and-extension-points.md) | What does the workflow engine do, what stays in the app, and which extension points do app developers need? |
| [`03-data-models-validation-expressions.md`](research/03-data-models-validation-expressions.md) | How should form data be modelled in Go, and how much of validation and expressions must run on the backend? |
| [`04-platform-integrations-and-auth.md`](research/04-platform-integrations-and-auth.md) | Which platform services does the runtime call, with what tokens and configuration? |
| [`05-go-ecosystem-and-architecture.md`](research/05-go-ecosystem-and-architecture.md) | Which Go libraries cover the need, how would the module look, and what is the roadmap? |
| [`06-ecosystem-deployment-and-parity.md`](research/06-ecosystem-deployment-and-parity.md) | What around the library assumes .NET (Designer, studioctl, deploy, operations), and how can a Go runtime be tested? |

## Main findings

**The target is reachable, and the cost is domain logic, not libraries.**
The standard library plus four dependencies (OpenTelemetry, go-jose, a JSON Schema validator, JSON Patch) covers the
reduced scope. The expression language, the layout model, XACML request building, BPMN reading and the workflow
engine integration have no Go library and must be ported. (05)

**The workflow engine is the only process model in v9, and it does not make the app thin.**
It is a generic durable step runner: queueing, retries, timers, per-instance ordering and crash recovery. It knows
nothing about BPMN, tasks, authorization or Storage, so the app still reads the BPMN, evaluates gateways, plans the
steps and saves to Storage. The app owes the engine an enqueue client, one callback route answering about 20 command
keys, an app-minted callback token, signed state and idempotent commands. Inside callbacks there is no user, so
Storage calls need a service owner token, which puts Maskinporten in the minimum for real environments. The contract
is still preview, has .NET as its only client, and the engine runs in production only for `ttd`. (02, 04, 06)

**The frontend needs a small part of the API.**
The index page with its embedded global data, the frontend bundle, 15 endpoints that are always used and up to 23
more that each belong to one feature. The whole surface is 84 method and route combinations. The frontend uses XML
only in a devtools button. The bundle ships inside the `Altinn.App.Api` NuGet package today, so a Go runtime needs
its own way to pin a frontend build. (01)

**A dynamic JSON document is enough for the runtime core.**
The .NET engine already reaches form data through one path-based interface; the C# classes exist for the XML
serializer, attribute validation and custom code. The JSON Schema can replace what the types gave: validation,
coercion and list detection. Typed structs can be added later as an optional layer. `appLogic.classRef` must stay
in application metadata, because the frontend finds the schema root from it. (03)

**Expressions and validation are part of the minimum.**
The frontend validates schema, required and expressions itself, but the backend must run them again at
`process/next`, with calculations and gateway conditions. The 824 shared test files in `src/common/expression-tests`
(about 1,160 cases) can be run verbatim by a Go engine. Go has no ICU, so culture-aware formatting is hand-written,
and Designer-generated regex patterns use lookaheads that Go's `regexp` rejects. (03, 05)

**Platform clients are small.**
A form app needs Storage, the PDP decision endpoint, Access Management authorized parties, Register, Profile and
Authentication, about 3,900 lines of C# clients with no retry policy. Under runtime version 9 the Go platform proxy
adds the platform access token and subscription key, so those need no port. Storage stores bytes and content type
untouched, so JSON-only form data works there. (04)

**Deploy is not tied to .NET, local development and Designer are.**
The build pipeline runs `docker build`, a versioned app contract exists (`src/common/app-contract`), and a non-.NET
`CustomApp` kind is already modelled. `studioctl run` needs `App/*.csproj` and `dotnet`. Designer always writes a
`.cs` model, fails the save if it does not compile, and derives the library version from the csproj. Alerts and the
gateway key on `altinn_app_lib_*` metric names and ASP.NET route names. (06)

**Measured difference** (arm64 VM, idle `/health`, not under load or container limits):
an 18.9 MB static Go binary answers in 16–34 ms with about 22 MB RSS; the v9 .NET template takes 640–820 ms with
174–206 MB RSS. (05)

## Effort

Estimates are judgement from code size and test coverage, not a work breakdown or a prototype.

| Milestone | Person-months |
| --- | --- |
| M0 Skeleton: config, health, telemetry, index page, static app files, token validation | 1–2 |
| M1 Instances and data: platform clients, instantiate, data GET and PATCH on a dynamic document | 2–4 |
| M2 Expressions and validation: shared expression tests pass, layout model, validation, options | 3–6 |
| M3 Process through the workflow engine: BPMN, `process/next`, callbacks, PDF, process end | 3–6 |
| M4 Typical form app in a test environment: attachments, studioctl, template, conformance suite, security review | 3–6 |
| **Total** | **12–24** |

This excludes changes to Designer, the operator, charts and Studio UI. For comparison, the .NET minimum for
instantiate → fill → validate → submit → PDF → end is roughly 45,000–50,000 lines of C#, about half of Core and Api.
Signing, payment, eFormidling, FIKS, correspondence and notifications (about 24,000 lines) are outside the target.

## Answered questions

Answers from the decision maker, 2026-12-08.

| Question | Answer |
| --- | --- |
| What is the motivation, and who writes Go apps? | This is a research project. The APIs should still be good enough for eventual public use outside Digdir |
| Is a permanent second implementation acceptable? | Yes. If the project succeeds, the Go runtime is a permanent second implementation, kept in sync with .NET by AI agents |
| What do eFormidling and FIKS get when form data is JSON? | Out of scope for now. eFormidling is not looked at yet. Nothing in the runtime itself needs XML |
| Must Designer's editors work with Go apps? | No. Designer is not touched, and can be made to support pure Go apps later |
| Should the Go runtime copy the authorization gaps found in the .NET API? | No. Every endpoint starts with a Storage read with the user's token ([`design/authorization.md`](design/authorization.md)) |

What follows from the answers:

- The public packages (`app`, `formdata`, `validation`, `instance`, and since M5 `codelists/ssb`) are designed as if
  they were public: small, documented, with examples. They may still change while this is research. `app` gained
  `App.OptionsProvider` (code lists from code, the counterpart of `IAppOptionsProvider`); `codelists/ssb` is the SSB
  KLASS part of `Altinn.Codelists`/`AddAltinnCodelists()` (Kartverket and Posten are not built).
- Keeping two implementations in sync by agents needs something to sync against. The shared expression tests, the
  recorded .NET traffic in [`docs/m1-reference/`](docs/m1-reference/) and the smoke scripts are the start of that
  conformance suite; each milestone should add to it.
- The Go ADR in `Altinn/altinn-studio` (`docs/adr/2025-10-17-using-go.md`, Proposed) names app backend libraries as
  a .NET case. It needs a new ADR if this leaves research.

## Open questions

1. Will the workflow engine and Storage teams accept a second consumer of the callback and mutation contracts, with
   shared contract tests, while v9 is in preview? Does the Go runtime wait for the engine to reach general production?
   This decides when M3 can start.
2. Are Go apps always new services, or must they take over .NET apps with stored XML instances and in-flight
   workflows?
3. What do service owner systems that fetch form data from Storage get when it is JSON? Is a one-way XML export
   wanted later?
4. Do Go apps target only runtime version 9 behind the platform proxy? Is a Go app a `CustomApp` or a new kind in the
   app contract?
5. How is a frontend build pinned to a Go runtime version?
6. Where does the module live, under which import path and tag scheme? `altinn.studio/...` paths do not resolve
   outside the monorepo, which matters once the APIs are meant for public use.
7. Which features are out for Go, and who owns that list and the conformance suite? The usage evidence here rests on
   two apps and the docs, so a survey of real app repositories may be needed.

## M0: skeleton

A first runtime skeleton exists, written 2026-12-08: `app/` and `internal/` (about 4,400 lines of Go, one dependency,
go-jose), the example app `ttd/go-form-app` in [`examples/form-app/`](examples/form-app/) and scripts that run it
against the localtest stack of `ivarne-agent/localtest-research` in minimal mode.

| What | Result |
| --- | --- |
| Registration with the front door, with no csproj and no .NET | Works: one `PUT localtest/api/apps/{org}/{app}`, then the front door reads metadata, policy, texts and test data from the app's API |
| Standard v9 frontend in Chromium, logged in through the test-user picker | Index page and bundle load, no JavaScript error. It stops at `POST /instances`, which answers 501 on purpose (M1). [Screenshot](docs/m0-evidence/frontend-stuck-at-501.png) |
| `scripts/smoke-m0.sh` through the front door | 49 checks pass, with cookie and with bearer token |
| Go app process | 7–11 ms from start to first `/health`, 17–21 MB RSS |

Not shown yet: anything after instantiation. The v9 frontend fetches layouts, texts and the schema only when an
instance exists, so those endpoints are covered by curl and unit tests, not by the browser. The JSON shapes come from
reading the .NET code; no .NET app was run for comparison. The frontend bundle is a build from 2026-11-20.

How to run it: [`docs/m0-localtest-runbook.md`](docs/m0-localtest-runbook.md). Result and evidence:
[`docs/m0-result.md`](docs/m0-result.md). What the runtime implements and where the research was wrong:
[`docs/m0-runtime-notes.md`](docs/m0-runtime-notes.md).

## M1: instances and form data

Done 2026-12-08. Instantiate, load and patch JSON form data against real Storage, with hooks for app code
(`a.OnDataWrite`, `a.Validate`, `a.OnInstantiate`, `a.Task(..)`). The standard frontend runs the whole fill-in flow
with the same requests, in the same order and with the same statuses as a .NET app that was recorded for comparison
([`docs/m1-reference/`](docs/m1-reference/)). Result: [`docs/m1-result.md`](docs/m1-result.md). Three code reviews
and what was done about each finding: [`docs/review/`](docs/review/).

## M2: expressions and validation

Done 2026-12-12. Result and evidence: [`docs/m2-result.md`](docs/m2-result.md).

| What | Result |
| --- | --- |
| Shared expression tests, read unchanged from a copy in [`testdata/expression-tests/`](testdata/expression-tests/) | 937 function cases, 11 invalid-input files, 19 context-list files and 10 validation files pass, and 106 of 107 calculation cases. Skipped: what the .NET runner skips, and one calculation case that depends on a non-nullable C# value type |
| Layout model | Pages, components, repeating groups, hidden, required, text variables, hidden-data removal |
| Calculations | `calculation.json` is run on PATCH and at instantiation, after the app's hooks and before the save |
| Validation | Required, expression validation (`validation.json`), JSON Schema (source `DataAnnotations`) and the app's Go validators, on `GET validate`, in the PATCH response and in the form bootstrap |
| Standard v9 frontend in Chromium | The issue of a Go validator shows on its field after a PATCH and goes away when fixed; no console message, no failed request |
| `scripts/smoke-m2.sh` through the front door, real Storage | 35 checks pass |

What M2 says about the research claims:

- "The shared tests can be run verbatim by a Go engine" holds, and they were the reason the port was quick: the
  engine, the layout model and both validators were written against them in one day by agents.
- "Go has no ICU" cost little so far: `formatDate` is hand-written for nb, nn and en, and string functions compare
  ordinally. No shared test needs more.
- "Designer-generated regex patterns use lookaheads that Go's `regexp` rejects" is solved with a second regex engine
  (`regexp2` in ECMAScript mode) for schema patterns, at the price of a dependency and a match timeout.
- JSON Schema replaces data annotations, but not one to one: the Go runtime raises what the frontend's schema
  validation raises, which is more than .NET's attributes do (`enum`, `format`, `minItems`) and less in one place
  (`required` is left to the layout). At `process/next` this can reject data a .NET app accepts.
- Dependencies are now five: go-jose, jsonschema, regexp2, go-jmespath and `golang.org/x/text`.

Behaviour of the .NET implementation that looked odd while porting, with whether a shared test enforces it:
[`docs/dotnet-oddities.md`](docs/dotnet-oddities.md).

## M3: the process

Done 2026-12-12. Contract: [`design/process.md`](design/process.md). A .NET app recorded through the whole process
for comparison: [`docs/m3-reference/`](docs/m3-reference/). Result and evidence:
[`docs/m3-result.md`](docs/m3-result.md).

| What | Result |
| --- | --- |
| Process of the example app | Data task → gateway → confirmation task with confirm and reject → gateway → PDF service task → end, the same as the recorded .NET app |
| `process/next` through the real workflow engine and real Storage | Works: submit to the end with the PDF in about 170 ms, reject back and confirm, the validation 409. `scripts/smoke-m3.sh`: 28 checks pass |
| Engine records of a Go run against the .NET capture | The same workflows, steps, operation ids, key formats and labels |
| Standard v9 frontend in Chromium | Submit, confirmation page, reject, confirm, receipt with the PDF link and download; no console message, no failed request |

What M3 says about the research claims:

- "The workflow engine does not make the app thin" holds. The app side is about 10,000 lines of Go with tests, not counting the Storage additions: the
  BPMN model and step plan, the engine client, the callback token and sealed state, Storage mutations with version
  fences, nine commands and the wait for the chain.
- "Inside callbacks there is no user, so Storage calls need a service owner token" holds. On localtest the token
  comes from the front door. Outside localtest it needs Maskinporten, which M3 did not build (M4 did, against fakes
  only), so the process works on localtest only.
- The engine and Storage contracts could be implemented from recorded traffic and source, without help from the
  teams that own them. They are preview contracts with .NET as the only other client, and nothing tells this
  runtime when they change (open question 1).
- Not verified in M3: every failure, retry and replay path against the real services (nothing failed), a rendered PDF
  (the localtest PDF service returns a fixed file), and a PDP that denies (the localtest one permits everything). M4
  ran all three.

Decisions taken by default while the owner was away, and strange things to look at:
[`docs/to-discuss.md`](docs/to-discuss.md).

## M4: a typical form app on localtest

Done 2026-12-13, on localtest only: **nothing was run against real Maskinporten or any real Altinn environment**, by the
owner's decision, and localtest's fake Maskinporten checks no signature. Plan: [`design/m4.md`](design/m4.md). Result and
evidence: [`docs/m4-result.md`](docs/m4-result.md); the parts in [`docs/m4-failure-paths-result.md`](docs/m4-failure-paths-result.md),
[`docs/m4-attachments-result.md`](docs/m4-attachments-result.md), [`docs/m4-cypress-app-result.md`](docs/m4-cypress-app-result.md),
[`docs/m4-token-result.md`](docs/m4-token-result.md), [`docs/m4-pdf-authz-prep-result.md`](docs/m4-pdf-authz-prep-result.md)
and [`docs/m4-full-stack-result.md`](docs/m4-full-stack-result.md).

| What | Result |
| --- | --- |
| Failure paths of the process against the real engine and Storage | 13 cases provoked on purpose (retries, permanent failure and `process/resume`, timeout, replay, deferral, 202, the app killed or unregistered mid-chain): all behave as designed. `scripts/smoke-m4-process.sh`: 135 checks, on both stacks. Browser: the retry button, the "still working" text and the terminal failure page |
| Attachments | Upload, delete and tags with .NET's checks and answers, file analysers and validators as app hooks, count and element validation, shadow fields. `scripts/smoke-m4-attachments.sh`: 66 checks |
| A Cypress test app converted to Go | `ttd/expression-validation-test`: all 6 tests of the frontend's own specs pass, unmodified, on both stacks |
| Real PDF | The full localtest stack (13 containers, about 1 GB more than minimal): pdf3 renders the Go app's own instance page as the service owner, and the PDF text has the submitted values |
| A PDP that denies | Real PDP and Access Management: an 11-row deny matrix measured, including the step-up at instantiation (403 `{"RequiredAuthenticationLevel":"3"}`). `scripts/smoke-m4-authz.sh`: 17 checks |
| Service owner token outside localtest | A Maskinporten grant client and source, tested against a strict fake and run once through localtest's fake Maskinporten and the real Authentication exchange (`scripts/smoke-m4-token.sh`). **Never run against real Maskinporten** |
| M3 review fixes | 16 findings (PA-1 to PA-3, PP-1 to PP-13) fixed with regression tests |

What M4 says about the research claims:

- "Inside callbacks there is no user, so Storage calls need a service owner token, which puts Maskinporten in the
  minimum for real environments" holds, and the source is built, but only against fakes. Whether real Maskinporten
  accepts the grant is the largest open fact of the project.
- The step-up needs the app: Storage answers a denied instantiation with an empty 403, so the frontend only sends the
  user to a higher authentication level because the Go app asks the PDP itself for `instantiate`. A third exception to
  `design/authorization.md`.
- Running against the real stack found three runtime bugs that no fake showed: Altinn Authentication serves its key set
  in standard base64, which go-jose refuses, so no token validated; someone else's party was a 404 instead of a 403;
  and `bootstrap-form?pdf=true` sent two configs that .NET leaves out.
- The workflow engine behaves as the source says, and recovery is better than the plan feared: `process/resume`
  restarts a failed acquire. The one way out of a failure that is fixed in the enqueue itself is the engine's `abandon`.
- Dependencies are still five. The code is now 68,437 lines of Go (36,572 outside tests, 31,865 in tests) and the example
  app's binary 18.8 MB.
- 46 more oddities of the .NET implementation (149 in all): [`docs/dotnet-oddities.md`](docs/dotnet-oddities.md).

Not verified: anything against a real Altinn environment; .NET against the same faults, denials and uploads (nothing
of .NET was run in M4); analysers and validators, `minCount` at `process/next`, file scan and a denying
`actionRequiredToWrite` on a real stack; the step-up and the "no access" page in the browser; the M4 code was not
reviewed. Open decisions: [`docs/to-discuss.md`](docs/to-discuss.md), section "M4".

## M5: file validator, SSB code lists and subforms

Done 2026-12-26. Three separate pieces, only the first two built. Results: [`docs/m5-file-validator-result.md`](docs/m5-file-validator-result.md),
[`docs/m5-ssb-codelists-result.md`](docs/m5-ssb-codelists-result.md) and the design [`design/subforms.md`](design/subforms.md).

| What | Result |
| --- | --- |
| A file validator in `go-form-app` | `kun-a4` refuses a file sent as `image/png` that is not a PNG of 595 x 842 pixels, with a 400 and one issue (PDFs are not checked); `vedlegg` has `minCount` 0. `scripts/smoke-m5-file-validator.sh`: 10 checks on the minimal stack. Regression runs of `smoke-m1.sh` to `smoke-m3.sh` and `smoke-m4-attachments.sh` pass |
| SSB code lists and options providers | `app.OptionsProvider` (the counterpart of `IAppOptionsProvider`) and a `codelists/ssb` client for KLASS classifications, so `examples/expression-validation-test` gets `kjønn` and `kommuner` from SSB at runtime instead of frozen files. `go build`, `go vet` and `go test ./...` pass; the tests use fakes for SSB |
| Subforms | Designed, **not built**. Most of it already works through the layout model of M2; what is missing is `POST data/type/{type}` of form data, prefill (built nowhere) and a hook for a new element. Seven work packages (S1 to S7), about 2 weeks of agent time without the `subformPdf` task and the second test app |

Not verified:

- The file validator's refusal message in the browser (no frontend bundle on that machine), and `smoke-m0.sh` (it needs the
  bundle; the failure is environmental).
- SSB: **no localtest or browser run**. The Cypress specs of the converted app were not re-run against the SSB-backed
  lists, the form bootstrap with provider options was only tested with fakes, and the runtime calling `data.ssb.no` from
  inside the app was not run (only the client was, from a test process). An SSB outage was only simulated.
- Subforms: the design is from reading source only. Nothing was built or run, no .NET app with subforms was recorded, and
  most of its .NET and frontend line references were read once.

23 more oddities of the .NET implementation (172 in all): L3 and A43 to A64 in [`docs/dotnet-oddities.md`](docs/dotnet-oddities.md),
9 from the subforms design and 13 from the SSB client. Decisions and questions: [`docs/to-discuss.md`](docs/to-discuss.md),
section "M5".

## What remains after M4

The M4 row of the effort table said "a typical form app in a test environment: attachments, studioctl, template,
conformance suite, security review". Attachments are done; the test environment was ruled out. What remains, in order of
what blocks most:

1. **A run against real Maskinporten and a real environment (test Maskinporten, tt02 or at22).** Needs the owner's
   decision, a registered client and key handling. Without it, the process runs on localtest only in practice.
2. **A security review of the M4 code** (attachments, token source, step-up, PDF mode), as the M1 to M3 code had.
   Report oddity M1 upstream (the whole Maskinporten response body, possibly the token, goes into an exception message).
3. **A conformance suite.** Today: the shared expression tests, the recorded .NET traffic and nine smoke scripts. Missing:
   contract tests for the Storage and workflow engine contracts, a run in CI, and the same faults, denials and uploads
   against a .NET app for comparison.
4. **`studioctl run` for an app without `App/*.csproj`**, and **an app template** in Studio. Neither is started.
5. **Features the frontend and .NET apps have and Go lacks** (checked against the routes in `internal/api`): secure
   `options` and `datalists` routes and instance options providers (static `options/<id>.json` and, since M5, app
   options providers such as SSB are served; Kartverket and Posten lists are not built), subforms (designed in M5, not
   built: `POST data/{type}` of form data answers 501), stateless and anonymous data
   (`v1/data`, `POST instances/create` answers 501), `GET instances/{partyId}/{instanceGuid}` (404), prefill, process
   hooks and user actions, SSE instead of polling the engine, and an app-facing Maskinporten client.
6. **Open question 1 still stands**: a second client of the engine and Storage contracts while v9 is in preview.
