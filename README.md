# app-lib-go research

What does it take to write a Go runtime for Altinn apps, a Go counterpart to `Altinn.App.Core` and `Altinn.App.Api`?

Research written by the Altinn Studio agent (`ivarne-agent`) on 2026-12-08, from reading `Altinn/altinn-studio` at
commit `c2519eb667` (app library `9.0.0-preview.*`). The reports were written before any Go code existed; the [M0 spike](#m0-spike) came after. Apart from the measurements in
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

## Open questions

1. What is the motivation, and who writes Go apps: service owners (which needs a public SDK and docs) or only Digdir?
2. Is a permanent second implementation of expressions, validation and process planning acceptable? The Go ADR
   (`docs/adr/2025-10-17-using-go.md`, Proposed) names app backend libraries as a .NET case, so a new ADR is needed.
3. Will the workflow engine and Storage teams accept a second consumer of the callback and mutation contracts, with
   shared contract tests, while v9 is in preview? Does the Go runtime wait for the engine to reach general production?
4. Are Go apps always new services, or must they take over .NET apps with stored XML instances and in-flight
   workflows?
5. What do service owner systems, eFormidling and FIKS get when form data is JSON? Is a one-way XML export wanted?
6. Do Go apps target only runtime version 9 behind the platform proxy? Is a Go app a `CustomApp` or a new kind in the
   app contract?
7. Must Designer's editors work with Go apps in the first phase, or are they developed outside Designer?
8. How is a frontend build pinned to a Go runtime version?
9. Where does the module live, under which import path and tag scheme? `altinn.studio/...` paths do not resolve
   outside the monorepo.
10. Which features are out for Go, and who owns that list and the conformance suite? The usage evidence here rests on
    two apps and the docs, so a survey of real app repositories may be needed.
11. Should the Go runtime close the authorization gaps found in the .NET API (payment, signing and lookup endpoints
    without `[Authorize]`, read from code and not tested) or copy them?

## M0 spike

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

## Suggested next step

M1: instantiate, and load and patch JSON form data, against Storage, Register, Profile and the PDP. It tests the
claims that are still not verified: that the frontend and Storage work end to end with JSON-only data, and the exact
wire format toward the PDP. One thing to check there: after a 501 the frontend repeated `GET /api/v1/parties` about
150 times a second, so a real error on that endpoint must not trigger the same loop.
