# 05 — The Go side: ecosystem fit, conventions, architecture and roadmap

Research for a Go runtime for Altinn apps. Sources: the Altinn Studio monorepo at commit `c2519eb667` (paths below are
relative to its root), Go 1.27.3 on linux/arm64, the Go module proxy and the GitHub API queried on 2026-12-08.

Scope as adjusted by the decision maker during the research:

1. JSON only. XML on the APIs and XML as the stored form data format are dropped.
2. The runtime core works on a dynamic JSON document. Generated typed Go structs are an optional layer for app code.
3. No feature parity. The target is a small runtime where a typical form app works with the standard frontend, the
   platform services (Storage, PDP and the others) and the workflow engine. Everything beyond that is optional.

## Summary of conclusions

- **Go is already an accepted language in the monorepo, but not for this.** There are 18 Go modules on Go 1.27.3 with
  one shared lint setup. The ADR that adopted Go names "App Backend libraries" as a .NET case, because of shared
  domain logic (`docs/adr/2025-10-17-using-go.md`). A Go app runtime needs a new ADR that argues against that example.
- **The ecosystem covers the reduced target with very few dependencies.** The standard library covers routing, JSON
  (`encoding/json/v2` is in the Go 1.27 API), multipart, templates, logging, crypto and CSRF protection. Four
  third-party areas remain: OpenTelemetry, JOSE/JWT, JSON Schema, and JSON Patch. All have maintained, permissively
  licensed libraries, and the first two are already used in the monorepo.
- **The real cost is domain logic, not libraries.** No Go library exists for the expression language, the layout
  model, the workflow engine integration, BPMN reading or XACML request building. These are ports of Altinn code.
  `Altinn.App.Core` and `Altinn.App.Api` are about 100,000 lines of C# with 177,000 lines of tests.
- **"Process handled by the workflow engine" does not remove process logic from the app.** The engine queues and
  retries steps and calls the app back for each one. The app still reads the BPMN, runs gateways, plans the steps and
  saves to Storage (`src/App/backend/docs/workflow-engine-integration.md`). This is the largest piece of the target.
- **Measured on this machine**, a Go server linking the proposed dependency set is a 18.9 MB static binary that
  answers in about 20 ms and uses about 22 MB RSS. The v9 .NET template app answers `/health` after 650–820 ms and
  uses 174–206 MB RSS. The Go image would be roughly 8 MB compressed against at least 67 MB for .NET.
- **Shared conformance assets already exist**: 824 JSON expression tests run by both the frontend and the .NET
  backend (`src/common/expression-tests`), and an app contract with test data that both the .NET and the Go domain
  model read (`src/common/app-contract`). A Go runtime should be built against these from the first day.
- **Rough effort to the target: 12–24 person-months**, with the assumptions in
  [section 7](#7-recommendation-and-roadmap). The estimate does not include the changes outside the library that a second runtime needs (studioctl, Designer
  build and deploy, the app template, the operator's release handling).

## 1. Existing Go conventions in the monorepo

### Modules and versions

| Fact                | Value                                                                                          |
| ------------------- | ---------------------------------------------------------------------------------------------- |
| Go version          | `go 1.27.3` in all 18 `go.mod` files, moved together by Renovate (`renovate.json`, "Go toolchain") |
| Module paths        | `altinn.studio/<name>`: `studioctl`, `common`, `app-contract`, `operator`, `pdf3`, `devenv`, … |
| Cross-module use    | `replace altinn.studio/common => ../../common/go` with version `v0.0.0`                        |
| Layout              | `cmd/<binary>/main.go`, everything else under `internal/`, e2e tests in a `test/` submodule    |
| Workspace           | No `go.work`. Each module has its own `Makefile`, `.golangci.yml` and CI workflow              |

`altinn.studio/...` is not a resolvable import path: `https://altinn.studio/common?go-get=1` returns no `go-import`
tag, and no module is tagged for external use. Every Go module today is built inside the monorepo. An app library is
the first Go module that code in *other* repositories must import, so it needs either a vanity import path served
from `altinn.studio`, or a `github.com/Altinn/...` path. It also needs tags of the form `<module dir>/vX.Y.Z`, which
is what the Go toolchain requires for a module in a subdirectory. The releaser's tags are `<component>/vX.Y.Z`
(`docs/releasing.md`), so the two only agree if the component name equals the module's directory path, or if the
library lives in its own repository.

### Lint, format and test

| Area        | Convention                                                                                            |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| Linter      | golangci-lint v2.15.0, `linters.default: all` with about 17 disabled (`src/cli/.golangci.yml`)         |
| Limits      | `funlen` 80 lines, `gocyclo` 16, `gocognit` 20, `nestif` 4, `exhaustruct_v5` on, `errcheck` strict     |
| Suppression | `nolintlint` requires the linter name and an explanation (`docs/coding-standards.md`, "Go")           |
| Format      | `gofmt`, `goimports` with `altinn.studio/` as local prefix, `golines` at 120 columns                  |
| Make        | `make check` = `tidy fmt lint test`; tests run with `-race` (`src/common/go/Makefile`)                |
| CI          | One workflow per module: format check with `git diff --exit-code`, lint, test (`common-go-build.yaml`) |
| Unit tests  | Standard `testing` with table tests and `t.Fatalf`. No testify anywhere in the repo                    |
| Other tests | The operator uses Ginkgo and Gomega (kubebuilder scaffold); 23 test files import Gomega               |
| Snapshots   | `altinn.studio/common/snapshot`, files under `_snapshots/`, fails in CI when `CI` is set               |
| E2E         | `test/cmd/tester` in a separate module starts kind or localtest fixtures (`src/Runtime/pdf3/Makefile`) |

`exhaustruct_v5` and the complexity limits are strict for a library with large configuration structs and an
expression evaluator. Expect either more small functions than a typical Go library or a few documented exclusions.

### Libraries in use

| Concern        | What the Go modules use today                                                                       |
| -------------- | --------------------------------------------------------------------------------------------------- |
| HTTP server    | `net/http` only, with `http.NewServeMux` and Go 1.22 patterns (`/clients/{clientId}`). No framework  |
| Problem details| Hand-written RFC 9457 struct (`src/Runtime/pdf3/internal/http/http.go`)                              |
| Logging        | `log/slog`, bridged to OpenTelemetry with `otelslog` (pdf3, platform-proxy). The operator uses zap  |
| Telemetry      | OpenTelemetry Go 1.47, OTLP over gRPC, `otelhttp`, runtime instrumentation                          |
| JOSE/JWT       | `github.com/go-jose/go-jose/v4` (operator)                                                          |
| Azure          | `azidentity`, `azsecrets`, `azcore` (operator)                                                      |
| Retry          | `github.com/cenkalti/backoff/v5` (operator)                                                         |
| Config         | Environment variables read by hand (`src/Runtime/pdf3/internal/config/config.go`)                   |
| DI             | None. Constructors and explicit wiring in `main`                                                    |

Dependency policy (`docs/architecture.md`, "Minimal dependencies"): standard library first, dependencies must be open
source, permissively licensed and actively maintained, and public library APIs must not expose third-party types
except where an open standard is the contract. That last rule shapes the public API of an app library: no
third-party type may appear in a hook signature.

### Build and release

- Images are multi-stage: `golang:1.27.3-trixie` pinned by digest, `CGO_ENABLED=0`, cross-compiled with
  `--platform=$BUILDPLATFORM`, then `FROM scratch` with CA certificates and `USER nobody`
  (`src/Runtime/platform-proxy/Dockerfile`).
- The version is set with `-ldflags -X` and reported as `service.version`.
- Versioned components are released by `src/tools/releaser` from `CHANGELOG.md` (`docs/releasing.md`). studioctl is
  the only Go artifact released that way today. The app libraries release to nuget.org through the same tool.

### Packages an app runtime can reuse

| Package                                            | Use for an app runtime                                             | Reusable as is |
| -------------------------------------------------- | ------------------------------------------------------------------ | -------------- |
| `src/common/go/telemetry`                          | OTLP setup for traces, metrics and logs; `SetError`; attribute names | Yes          |
| `src/common/go/domain/app`, `serviceowner`, `environment` | Validated app names, org codes, environments; the app contract model | Yes     |
| `src/common/app-contract`                          | Ports, health paths, startup variables, mounted files for runtime version 9 | Yes   |
| `src/common/go/snapshot`                           | Snapshot tests, the counterpart of Verify                          | Yes            |
| `src/common/expression-tests`                      | 824 language-neutral JSON tests for expressions and calculations   | Yes (data)     |
| `src/Runtime/operator/internal/crypto`             | JWK, JWKS and JWT helpers on go-jose                               | No, `internal` |
| `src/Runtime/operator/internal/maskinporten`       | Maskinporten well-known, JWT grant, token fetch with retry          | No, `internal` |
| `src/Runtime/operator/cmd/fakes`                   | Fake Maskinporten for tests                                        | No, a binary   |
| `src/Runtime/platform-proxy/internal/accesstoken`  | Platform access token as `Altinn.Common.AccessTokenClient` issues it | Not needed   |
| `src/Runtime/pdf3/internal/http`, `assert`, `log`  | Problem details writer, assertions, component loggers              | Copy the pattern |
| `src/Runtime/devenv`, `src/cli`                    | Local environment and `studioctl run`                              | Needs Go app support |

Two findings matter most here:

- The platform proxy adds the APIM subscription key and the platform access token for v9 apps, "so v9 apps send
  neither" (`src/Runtime/platform-proxy/README.md`). A Go runtime that targets the v9 contract does not need a port of
  `Altinn.Common.AccessTokenClient`.
- v9 apps export OTLP to the cluster's router, and the gateway collector sends it to the service owner's Application
  Insights (`docs/observability.md`). A Go runtime needs no Azure Monitor exporter, which is fortunate, since
  Microsoft does not publish one for Go (see the table below).

studioctl and the release tooling assume .NET: `src/cli/internal/cmd/app/run.go:207` and
`src/cli/internal/context/detect.go:152` find an app by its `App/*.csproj`. The app contract's startup values include
`ASPNETCORE_ENVIRONMENT` and a `formsApp.configurationOrder` that describes .NET configuration layering
(`src/common/app-contract/runtime-versions/9.json`).

## 2. Capability to Go library mapping

What the .NET library depends on (`src/App/backend/Directory.Packages.props`) and how the target is covered in Go.
"Need" is relative to the reduced target: **Core** is required, **Opt** is optional or later, **Out** is dropped.
Versions and dates are from `proxy.golang.org/<module>/@latest`, licences and archive status from the GitHub API,
both on 2026-12-08.

### Core for the target

| Capability | Need | Recommendation | Maturity and licence | Gaps and notes |
| ---------- | ---- | -------------- | -------------------- | -------------- |
| HTTP server and routing | Core | `net/http` `ServeMux` with method and wildcard patterns (`GET /{org}/{app}/instances/{partyId}/{guid}`) | Standard library | No route groups or per-route middleware; write a 30-line helper. chi v5.5.0 (MIT, 2026-10) is the fallback, not needed |
| JSON | Core | `encoding/json/v2` and `encoding/json/jsontext` | In `api/go1.27.txt`; compiles without `GOEXPERIMENT` (tested). `encoding/json` v1 is now backed by the v2 implementation, opt-out `GOEXPERIMENT=nojsonv2` ([release notes](https://go.dev/doc/go1.27)) | v2 is case-sensitive, rejects duplicate names (tested), has `omitzero`, `inline` and `unknown` fields. No `RawMessage`; use `jsontext.Value` |
| Dynamic JSON document | Core | Own type on `jsontext.Value` or `map[string]any` | To write | Number precision: decode numbers as text or `json.Number`, not `float64` |
| JSON Patch (RFC 6902) | Core | `github.com/evanphx/json-patch/v5` v5.9.11 | BSD-3-Clause, used by Kubernetes, last release 2025-01 | Works on bytes. On an own document tree a hand-written patch is about 300 lines and can run the public json-patch-tests suite |
| JSON Pointer (RFC 6901) | Core | Write it (about 60 lines) | — | `go-openapi/jsonpointer` v1.0.4 (Apache-2.0) exists, not worth a dependency |
| JSON diff (patch generation) | Opt | `github.com/wI2L/jsondiff` v0.7.2 | MIT, 2026-11 | Only if the API returns patches; the .NET API returns the new model |
| JSON Schema validation | Core | `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 | Apache-2.0, 2026-06, drafts 4 to 2020-12 | Error messages differ from the .NET ones; map to Altinn validation issues. `google/jsonschema-go` v0.4.4 (MIT) is newer and pre-1.0 |
| JWT validation | Core | `github.com/go-jose/go-jose/v4` v4.1.9 | Apache-2.0, 2026-11, already in the operator (v4.1.6) | `golang-jwt/jwt/v5` v5.4.0 (MIT) is the alternative |
| OIDC discovery and JWKS cache | Core | Write it on go-jose (about 150 lines), or `coreos/go-oidc/v3` v3.22.0 | Apache-2.0, 2026-12 | Altinn's well-known endpoint and the `AltinnStudioRuntime` cookie are specific; go-oidc pulls in `x/oauth2` |
| Cookie reading | Core | `net/http` | Standard library | — |
| Anti-forgery | Core | Double-submit by hand: cookie `XSRF-TOKEN`, header `X-XSRF-TOKEN`, HMAC with `crypto/hmac` | Standard library | Must match what the frontend sends (`Altinn.App.Api/Extensions/ServiceCollectionExtensions.cs:596`). `http.CrossOriginProtection` (Go 1.25+, `Sec-Fetch-Site`) can replace tokens only if the frontend contract allows. `gorilla/csrf` v1.7.3 last released 2025-01 |
| XACML JSON request (PDP) | Core | Hand-written structs | To write | No Go library. Port of `Altinn.Common.PEP` request building and `MultiDecisionHelper` |
| BPMN reading | Core | `encoding/xml` into hand-written structs | Standard library | Read-only parse of a known subset with Altinn extension elements; `encoding/xml` handles that. No usable Go BPMN model library found |
| Expression language | Core | Port | To write, about 3,400 lines of C# in `Internal/Expressions` | Conformance by `src/common/expression-tests`. Date formatting and culture are the hard part, see below |
| Layout model | Core | Port | To write | Needed for hidden-field removal and required validation |
| Workflow engine client and callbacks | Core | `net/http`, `crypto/hmac` | To write, the .NET side is about 9,700 lines | The state the app signs is its own, so it need not match .NET byte for byte (inferred from the integration doc; another researcher covers this) |
| Maskinporten client | Core (likely) | go-jose plus `net/http`; extract from `src/Runtime/operator/internal/maskinporten` | Existing code | Needed if callbacks call Storage as service owner. Confirm with the workflow engine research |
| Platform HTTP clients | Core | `net/http` with `otelhttp` transport | Standard library | Storage, register, profile, authorization, PDF, events. Models written by hand or generated, see OpenAPI below |
| Retry | Core | `github.com/cenkalti/backoff/v5` v5.0.3 or 40 lines by hand | MIT, already in the operator | The .NET library has no Polly; it retries by hand too |
| Caching | Core | `sync.Map` or a mutex and map with expiry; `x/sync/singleflight` | Standard library, `x/sync` v0.25.0 | Replaces `HybridCache`/`IMemoryCache` for tokens, JWKS, texts. `otter/v2` v2.4.0 (Apache-2.0) if eviction is needed |
| Multipart parsing | Core | `mime/multipart` | Standard library | Used for instantiation with prefilled data and for uploads |
| OpenTelemetry | Core | `altinn.studio/common/telemetry` on `go.opentelemetry.io/otel` (repo pins 1.47.0, latest 1.48.0) | Apache-2.0 | Logs SDK and `otelslog` bridge are pre-1.0 (v0.21.x) |
| Structured logging | Core | `log/slog` with `otelslog` | Standard library | — |
| Configuration | Core | `encoding/json/v2` plus `os.Getenv`, layered by hand | Standard library | The contract's keys use .NET's `Section:Key` form in mounted JSON. `knadh/koanf/v2` v2.4.1 (MIT) is the option, not needed |
| HTML for the index page | Core | `html/template` | Standard library | Auto-escaping by context |
| PDF | Core | `net/http` call to the PDF service | Standard library | — |
| Decimal arithmetic | Core (narrow) | Keep numbers as text in the document; `math/big` where exact maths is needed | Standard library | `shopspring/decimal` v1.6.0 (MIT per its LICENSE; the GitHub API reports NOASSERTION) or `cockroachdb/apd/v3` v3.2.3 (Apache-2.0) if app code wants a decimal type |
| Dependency injection | Core | None: constructors and a registry of hooks | — | `google/wire` is archived (2025-08). `uber-go/fx` v1.24.0 (MIT) is maintained and not needed |

### Testing

| Capability | Recommendation | Maturity and licence | Notes |
| ---------- | -------------- | -------------------- | ----- |
| HTTP tests | `net/http/httptest`, `testing/synctest` | Standard library | Replaces `WebApplicationFactory` and WireMock.Net for most cases |
| Snapshot tests (Verify) | `altinn.studio/common/snapshot` | In the repo | `gkampitakis/go-snaps` v0.5.26 (MIT) is the external option. Neither has Verify's scrubbers; write them |
| Assertions | Plain `testing`, `google/go-cmp` v0.7.0 for diffs | BSD-3-Clause | Matches the repo. testify v1.12.1 (MIT) is not used in the repo |
| Mocking (Moq) | Hand-written fakes behind small interfaces | — | `matryer/moq` v0.8.1 (MIT) or `go.uber.org/mock` v0.6.0 (Apache-2.0) if generation is wanted |
| Containers | `testcontainers/testcontainers-go` v0.45.0 | MIT, pre-1.0 | The repo prefers its own `tester` binaries and studioctl-driven localtest |
| Public API check | `golang.org/x/exp/cmd/apidiff` or `gorelease` | Go team, experimental | Counterpart of `PublicApiGenerator` snapshots |

### Optional or out of scope

| Capability | Need | Library situation |
| ---------- | ---- | ----------------- |
| XML serialization of form data | Out | `encoding/xml` has no `xsi:nil`, weak namespace prefix control, and no `ShouldSerialize` counterpart. It would not reproduce `XmlSerializer` output without a custom encoder |
| XSD to Go structs | Out | `xuri/xgen` (BSD-3-Clause, active, untagged), `GoComply/xsd2go` v0.1.11 (Unlicense), `droyo/go-xml` (MIT, last push 2024-05). None is at the level of the Designer's C# generator. XSD validation needs cgo (`lestrrat-go/libxml2`) |
| Typed model codegen from JSON Schema | Opt | Write a generator, in Go or in `src/Designer/backend/src/DataModeling`. Generic tools do not know Altinn's schema conventions |
| OpenAPI document | Opt | Hand-maintained spec plus a test, or `getkin/kin-openapi` v0.153.0 (MIT) to build it at runtime. Swagger UI is out |
| OpenAPI client codegen for platform APIs | Opt | `oapi-codegen/oapi-codegen/v2` v2.9.0 (Apache-2.0) or `ogen-go/ogen` v1.27.0 (Apache-2.0). Worth it only if the platform publishes accurate specs |
| Spec-first server | Opt | `ogen` or `oapi-codegen` strict server; `danielgtaylor/huma/v2` v2.41.0 (MIT) is code-first. All put third-party types in handler signatures, which stay internal |
| Azure Key Vault and identity | Opt | `azidentity` v1.15.0, `azsecrets` v1.5.1 (MIT), already in the operator. v9 mounts secrets as files, so the target does not need them. Linking them costs several MB of binary |
| Azure Monitor export | Out | No Microsoft exporter for Go; only the collector's `azuremonitorexporter`. `microsoft/ApplicationInsights-Go` last released 2021. Use OTLP |
| MIME sniffing and file analysis | Opt | `net/http.DetectContentType` for a first cut; `gabriel-vasile/mimetype` v1.4.16 (MIT, 2026-10) for real coverage |
| Feature flags | Opt | Two string constants in .NET (`Features/FeatureFlags.cs`); a config map is enough. `open-feature/go-sdk` v1.20.1 is overkill |
| JMESPath expression function | Opt | `jmespath/go-jmespath` v0.4.0 (Apache-2.0, last release 2020, last push 2024). Stable but dormant; the community fork last released 2023. A risk if the function is required |
| Struct-tag validation (DataAnnotations) | Opt | `go-playground/validator/v10` v10.30.6 (MIT). Not needed with a dynamic model: JSON Schema carries the constraints |
| Fiks IO, eFormidling, payment, signing, correspondence, notifications | Opt | Ports of Altinn code. Fiks needs AMQP (`rabbitmq/amqp091-go` v1.17.0) and ASiC-E encryption with no ready Go client |
| Resilience policies | Opt | `failsafe-go/failsafe-go` v0.9.8 (MIT) if circuit breakers are wanted |

### Gaps that are not about libraries

- **Culture-aware formatting.** The .NET image installs `icu-libs` and `icu-data-full`
  (`src/App/template/v9/src/Dockerfile`). Go has no ICU. `formatDate` has 135 shared test files, the most of any
  function. `golang.org/x/text` v0.44.0 covers number formatting and collation in part. Date patterns must be
  implemented by hand against the shared tests. Time zones need `time/tzdata` embedded when the image has no zoneinfo.
- **Error message parity.** JSON Schema and built-in validation messages are text keys and strings the frontend
  shows. They must be mapped deliberately; no library gives the .NET wording.
- **Behavior defined only by the .NET code.** Where the frontend relies on a detail that has no shared test, the Go
  runtime needs a recorded HTTP conformance suite (see [section 6](#6-prior-art)).

## 3. Proposed architecture for `app-lib-go`

### Principles

1. One Go module, one small public surface, everything else `internal`.
2. The runtime works on a dynamic JSON document. Typed structs are a convenience on top, never a requirement.
3. App configuration files keep their current paths and formats, so Designer and the frontend see no difference.
4. No DI container, no reflection-based discovery. An app registers functions on an `*app.App` in `main`.
5. No third-party type in the public API.
6. The runtime honors the app contract (`src/common/app-contract`): port 5005, `/health`, the `OTEL_*` variables,
   the mounted runtime configuration and secrets.

### Package layout

```text
app-lib-go/
├── go.mod
├── app/                   public   App, New, Run, options, hook registration, typed helpers
├── formdata/              public   Document: get/set by JSON Pointer, patch, row helpers for repeating groups
├── instance/              public   Instance, DataElement, read-only accessors that hooks receive
├── validation/            public   Issue, Severity, well-known sources
├── apptest/               public   in-memory platform fakes and a test server for app repositories
├── cmd/
│   └── altinn-app-modelgen/        optional, later: JSON Schema to Go structs
└── internal/
    ├── api/               HTTP handlers, one file per resource; route table; problem details
    ├── auth/              JWT cookie and bearer validation, OIDC discovery, CSRF, authenticated principal
    ├── authorization/     XACML JSON request building, PDP client, decision mapping
    ├── config/            app contract startup values, mounted JSON files, appsettings.json
    ├── appfiles/          fs.FS access to applicationmetadata, texts, layouts, layout sets, process, schema
    ├── expressions/       parser and evaluator, run against src/common/expression-tests
    ├── layout/            layout model, component tree, hidden evaluation
    ├── validate/          JSON Schema, required, expression validation; calls app validators
    ├── process/           BPMN model, gateways, step planning
    ├── workflow/          engine client, callback endpoint, state signing, commands
    ├── platform/
    │   ├── storage/       instances, data elements, aggregate mutation
    │   ├── register/  profile/  events/  pdf/
    │   └── maskinporten/  service owner token
    ├── telemetry/         wraps altinn.studio/common/telemetry, app-specific attributes and instruments
    └── httpx/             client with retry, otelhttp transport, problem details decoding
```

Mapping from the .NET layout: `Altinn.App.Api/Controllers` becomes `internal/api`; `Internal/Expressions` becomes
`internal/expressions`; `Internal/Process` and `Internal/WorkflowEngine` become `internal/process` and
`internal/workflow`; `Infrastructure/Clients` becomes `internal/platform`; the `Features/I*.cs` interfaces become
function types registered through `app`.

### Public API stability

| Mechanism | Use |
| --------- | --- |
| `internal/` | Everything except `app`, `formdata`, `instance`, `validation`, `apptest`. The compiler enforces it, which .NET's `internal` plus `InternalsVisibleTo` does less strictly |
| `v0.x` | Until the target is reached and two or three real apps run on it. Go semver allows breaking changes in v0 |
| `v1` | When the hook signatures have survived real apps. A later break means a `/v2` import path, which is expensive, so wait |
| API diff in CI | `apidiff` against the last tag, as the .NET libraries snapshot their public API |
| Option functions | `app.New(opts ...app.Option)` and context structs passed to hooks, so new inputs do not change signatures |
| Runtime version | The image label `studio.altinn.app-runtime.version` (`app-contract.json`) ties a release to a contract version. A Go library needs its own entry, or its own app kind, in the contract |

Hooks receive a pointer to a context struct (`*app.DataWrite`) and not a parameter list. Adding a field to the struct
is not a breaking change, which matters because Go has no overloads or default parameters.

### An app repository in Go

```text
my-app/
├── go.mod                       module and the app-lib-go version
├── go.sum
├── main.go                      embeds App/, registers logic, runs
├── logic/                       the app's own code
│   ├── datawrite.go
│   └── validate.go
├── App/                         unchanged paths, so Designer keeps working
│   ├── config/
│   │   ├── applicationmetadata.json      data type content type becomes application/json
│   │   ├── authorization/policy.xml
│   │   ├── process/process.bpmn
│   │   └── texts/resource.nb.json
│   ├── ui/
│   │   ├── layout-sets.json
│   │   └── Task_1/layouts/*.json, Settings.json
│   ├── models/
│   │   ├── model.schema.json             the source of truth; model.xsd and model.cs are gone
│   │   └── model.go                      optional, generated
│   └── appsettings.json                  optional overrides
├── deployment/                  unchanged
└── Dockerfile                   golang builder, then scratch or distroless static
```

`main.go` sits at the repository root because `//go:embed` patterns cannot contain `..`: the embedding package must
be at or above `App/`. Whether Designer accepts a repository without `App/App.csproj` is outside this research.

### Embedded files or a runtime directory

| Option | For | Against |
| ------ | --- | ------- |
| `embed.FS` compiled into the binary | One static file is the whole app; the image is what was released; works in `scratch`; no path configuration | A layout change needs a rebuild, about 0.6 s incremental here |
| Directory read at run time (`os.DirFS`) | Edit layouts and texts without rebuilding; same as .NET today | The image must carry the files; a second way to get it wrong |

Recommendation: the library takes an `fs.FS`. The template embeds, and `ALTINN_APP_FILES_DIR` (a new, hypothetical
variable) switches to `os.DirFS` for local development, where studioctl or the frontend dev loop wants live files.
Deploy-time configuration is never embedded: it comes from the mounted runtime directory that the contract defines.

### Registering custom logic, dynamic and typed

```go
package main

import (
	"context"
	"embed"
	"log/slog"
	"os"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"

	"example.org/my-app/App/models"
)

//go:embed all:App/config all:App/ui all:App/models
var files embed.FS

func main() {
	a, err := app.New(app.WithFiles(files, "App"))
	if err != nil {
		slog.Error("configure app", "error", err)
		os.Exit(1)
	}

	// Dynamic style: the hook gets the JSON document and addresses it by JSON Pointer.
	a.OnDataWrite("model", func(ctx context.Context, w *app.DataWrite) error {
		if !w.Changed("/applicant/postalCode") {
			return nil
		}
		code, _ := w.Data.String("/applicant/postalCode")
		return w.Data.Set("/applicant/city", lookupCity(ctx, code))
	})

	// Typed style: a generic helper decodes into a struct, runs the hook and writes the changes back.
	// A method cannot have type parameters, so the helper is a function that takes the app.
	app.OnDataWriteAs(a, "model", func(ctx context.Context, w *app.DataWrite, m *models.Model) error {
		if m.Applicant != nil && m.Applicant.Income != nil {
			m.Summary.Deductible = deductible(*m.Applicant.Income)
		}
		return nil
	})

	a.Validate("model", func(ctx context.Context, v *app.Validation) ([]validation.Issue, error) {
		if age, ok := v.Data.Int("/applicant/age"); ok && age < 18 {
			return []validation.Issue{validation.Error("/applicant/age", "applicant.too_young")}, nil
		}
		return nil, nil
	})

	a.Options("municipalities", func(ctx context.Context, q *app.OptionsQuery) ([]app.Option, error) {
		return municipalities(ctx, q.Language)
	})

	a.OnInstantiate(func(ctx context.Context, i *app.Instantiation) error {
		return i.Data("model").Set("/applicant/partyId", i.Instance.Owner.PartyID)
	})

	if err := a.Run(context.Background()); err != nil {
		slog.Error("run app", "error", err)
		os.Exit(1)
	}
}
```

How the typed helper stays safe on top of a dynamic core:

- It decodes the document with `encoding/json/v2`, calls the hook, encodes the struct and applies the *difference*
  to the document. Fields the struct does not know survive.
- Generated structs carry an `unknown` inline field (`json:",unknown"`), so a struct that is older than the schema
  does not drop data.
- Optional values are pointers with `omitzero`, so "absent" and "zero" stay distinct.
- A struct is never the stored form. The document is, and Storage gets its JSON.

Registration errors (an unknown data type, two hooks where one is allowed) are returned from `Run` at startup, in the
way the .NET library validates service task registrations at startup.

## 4. Benefits and costs against the .NET runtime, with numbers

Environment for the measurements: this sandbox VM, linux/arm64, 4 vCPU, 8 GiB, no container limits, Go 1.27.3,
.NET SDK 11.0.100. Startup is wall time from process start to the first `200` on `/health`, polled every 5 ms. RSS is
`VmRSS` after the first request and after 200 sequential requests. Each figure is from 2–3 runs. These are single
machine measurements, not benchmarks.

| Subject | Binary or publish size | Startup to first 200 | RSS after 1 / 200 requests | Source |
| ------- | ---------------------- | -------------------- | -------------------------- | ------ |
| Go, trivial `net/http` server, static, stripped | 6.2 MB (2.5 MB gzip) | 6–19 ms | 6.1 / 7.1 MB | Measured |
| Go, server linking OTel SDK with OTLP gRPC, go-jose, jsonschema, json-patch, azidentity, azsecrets, mimetype, jmespath, decimal, backoff (47 modules) | 18.9 MB (6.9 MB gzip) | 16–34 ms | 20.8 / 22.6 MB | Measured |
| .NET v9 template app, `Altinn.App.Api` 9.0.0-preview.15, framework-dependent, `Development` | 24 MB publish dir (10.4 MB tar.gz) plus the shared runtime | 750–820 ms | 197–198 / 205–206 MB | Measured |
| Same, `ASPNETCORE_ENVIRONMENT=Production` | same | 640–650 ms | 174 / 178 MB | Measured |
| Go hello service in kind | 8.04 MB image | — | 2 Mi | Cited, `docs/adr/2025-10-17-using-go.md` |
| .NET NativeAOT hello service in kind | 44.2 MB image | — | 11 Mi | Cited, same ADR |

Caveats for the .NET rows: the app ran outside localtest with stub secret files, so its background OIDC fetch failed
and `/health` is the only endpoint exercised. With 4 cores and no memory limit .NET picks server GC, and a pod with
a CPU limit below 2 would use workstation GC and less memory. The Go "realistic" binary does no real work either. The
comparison shows the floor of each runtime, not behavior under load.

| Subject | Value | Source |
| ------- | ----- | ------ |
| `mcr.microsoft.com/dotnet/aspnet:11.0-alpine`, amd64, compressed layers | 57.0 MB | Measured with `skopeo inspect` |
| `mcr.microsoft.com/dotnet/sdk:11.0-alpine`, amd64, compressed | 347.7 MB | Measured |
| `golang:1.27.3-trixie`, amd64, compressed | 316.5 MB | Measured |
| `gcr.io/distroless/static-debian12:nonroot`, amd64, compressed | 0.7 MB | Measured |
| .NET app image, compressed | at least 67 MB (57.0 base + 10.4 app), plus `icu-libs`, `icu-data-full`, `tzdata` | Derived; ICU layer not measured |
| Go app image, compressed | about 8 MB (6.9 binary + 0.7 base, plus embedded app files) | Derived |
| Go cold build, empty build cache, realistic binary | 15.0 s | Measured |
| Go build after a one-line change | 0.6 s | Measured |
| `dotnet publish` of the template, warm NuGet cache | 13 s | Measured |
| `dotnet build` after a one-line change, build server warm | 0.8 s | Measured |

Reading the numbers:

- **Memory and startup are where Go wins clearly**: about 8 times less resident memory and 30 times faster to the
  first response at idle. For clusters with many small, mostly idle apps this is the main operational argument, and
  it matches decision driver D1 in the Go ADR. Fast start also makes scale-to-zero practical; the operator already
  has an `inactivityscaler` controller.
- **Image size**: roughly 8 times smaller compressed. Pulls and node disk use improve, and the image has no shell,
  package manager or libc.
- **Build time is not a differentiator** for the inner loop: both are under a second incrementally. Cold CI builds
  are similar.
- **Supply chain**: the realistic Go binary links 47 modules, checked against `go.sum` and the checksum database, and
  `govulncheck` reports only vulnerabilities in functions that are actually called. The .NET publish directory has 87
  files, including `Microsoft.Identity.Client`, `Azure.Core`, `Newtonsoft.Json` and Swashbuckle. The target set
  without the Azure SDK would be smaller still (not measured).
- **Static binary and distroless**: `CGO_ENABLED=0` gives one file for `scratch`, as every Go service in the repo
  ships today. Constraint: no cgo, which rules out libxml2-based XML tooling. That is acceptable with XML out of scope.

Costs:

| Cost | Why it matters |
| ---- | -------------- |
| A second implementation of the domain logic | Every change to expressions, validation, process rules and the frontend API must land twice. This is the con the Go ADR lists (D6) |
| Team competence | "Most backend developers have .NET competence" (ADR). Service owners' developers are .NET developers too |
| No ecosystem for Altinn in Go | Service owners lose NuGet packages they use in apps today (Fiks, code lists, file analyzers, their own shared libraries) |
| Tooling outside the library | studioctl, Designer's build and deploy pipeline, the template, the release record and the chart assume .NET in places |
| Go has no ICU | Culture-dependent formatting must be written and tested by hand |
| Two runtimes to secure | Authentication, authorization and CSRF are reimplemented; each needs its own review |

## 5. Language-fit concerns

| Concern | Effect on the port | Mitigation |
| ------- | ------------------ | ---------- |
| No attributes | No `[Authorize]`, `[HttpGet]`, `[Required]`, `[JsonPropertyName]`, no attribute-driven OpenAPI | Routes and policies in an explicit table in `internal/api`; struct tags for JSON only; constraints from JSON Schema, not from the type |
| Generics: no generic methods, no specialization, no covariance | `IFormDataValidator<TModel>` style APIs cannot be methods on `App` | Package-level generic functions (`app.OnDataWriteAs[T]`), as in the sketch |
| No inheritance | Base classes such as `GenericFormDataValidator<T>` and controller base types do not translate | Function types and small interfaces; embedding for shared fields |
| No expression trees | `LinqExpressionHelpers` turns `m => m.Applicant.Age` into a field path; Go cannot | Paths are JSON Pointer strings. Typed apps could get generated path constants later |
| Null handling | C# nullable reference types against Go zero values: `0`, `""` and `false` are not "absent" | Dynamic document keeps absence exactly. Typed layer uses pointers and `omitzero`. JSON `null` against missing must be defined once, in `formdata` |
| Errors instead of exceptions | A hook that fails returns `error`; there is no unhandled exception that becomes a 500 | The callback contract already separates results from exceptions: a returned error maps to a retryable 500, a typed `app.Permanent(err)` to 422. `recover` in the HTTP layer turns panics into 500 |
| `context.Context` | No ambient `HttpContext` or `IHttpContextAccessor` | `ctx` is the first parameter everywhere; the authenticated principal travels in it |
| Reflection | Slower and clumsier than .NET's; the .NET library moved to a source-generated `IFormDataWrapper` to avoid it | The dynamic model needs no reflection for path access. Only the typed helper uses `encoding/json/v2` |
| Plugin model | No assembly scanning, no runtime loading; `plugin` is not usable with static binaries | Compile-time registration in `main`. This is simpler than DI scanning, and misconfiguration fails at startup |
| No DI container | `services.AddTransient<IDataProcessor, X>()` has no direct counterpart; apps cannot replace internal services | Deliberate: only the registered hooks are extension points. Reduces the supported surface a great deal |
| Decimals | No built-in decimal; `float64` loses precision for money | Numbers stay text in the document; exact maths through `math/big` or a decimal library in app code |
| Enums | No closed enums; `exhaustive` linter checks switches | Typed string constants; the lint setup already enables `exhaustive` |
| Dates and cultures | `DateTime`/`CultureInfo` formatting has no counterpart | Hand-written formatter verified by the shared `formatDate` tests |
| Async | No `async`/`await`; blocking calls on goroutines | A simplification. Cancellation through `ctx` |
| Analyzers and source generators | `Altinn.App.Analyzers` (about 9,800 lines) checks app code and generates wrappers | Not needed for the dynamic model. A `go vet`-style analyzer is possible later |

Overall: the dynamic-document decision removes most of the hard language-fit problems (reflection, expression
trees, source generators, XML attributes). What remains is ordinary Go API design.

## 6. Prior art

**Altinn.** No other-language implementation of the app backend was found. The Altinn GitHub organization has three
Go repositories by search: `altinn-platform` (infrastructure), and the archived `altinn-k8s-operator` and
`dotnet-monitor-sidecar-cli`. The app frontend is a second implementation of part of the domain (expressions,
validation, calculations) in TypeScript, and the monorepo keeps it aligned with the backend through shared tests.

**Patterns already in the monorepo for keeping two implementations aligned:**

- `src/common/expression-tests`: JSON cases that the frontend and the .NET backend both run, with
  `disabledFrontend`/`disabledBackend` markers for known differences, and a rule that a new function folder cannot be
  left out of a runner.
- `src/common/app-contract`: JSON contract files plus `testdata/app-yaml`, read by the .NET tests and the Go tests
  "so the two models can't drift apart".

**How multi-language SDKs elsewhere stay consistent** (from general knowledge; only repository existence was checked
today):

| Project | Approach |
| ------- | -------- |
| Dapr | The sidecar exposes one HTTP and gRPC API defined in protobuf. SDKs are thin clients, so behavior lives in one place ([dapr/dapr](https://github.com/dapr/dapr)) |
| Temporal | Go and Java SDKs are native. TypeScript, Python, .NET and Ruby share a Rust core ([temporalio/sdk-rust](https://github.com/temporalio/sdk-rust)). [temporalio/features](https://github.com/temporalio/features) holds "behavior and history compatibility testing for Temporal SDKs" |
| Azure Functions | One host; language workers speak a gRPC protocol ([azure-functions-language-worker-protobuf](https://github.com/Azure/azure-functions-language-worker-protobuf)). Go has no worker and uses "custom handlers" over HTTP |
| OpenTelemetry | A written specification and a compliance matrix per language |

The lesson for Altinn: consistency comes from either a shared core behind a protocol, or a shared, language-neutral
test suite. The workflow engine and the platform services are already the first kind. For what stays in the app
process (the frontend-facing HTTP API, expressions, validation), the second kind is the only option short of a
sidecar, and it has to be extended from expressions to recorded HTTP exchanges.

## 7. Recommendation and roadmap

### Build strategy

1. **Write an ADR first.** The Go ADR names the app backend libraries as a .NET case. The decision needs to say why
   a second implementation is worth its permanent cost, and who it is for.
2. **Standard library plus four dependencies**: OpenTelemetry through `altinn.studio/common/telemetry`, go-jose,
   `santhosh-tekuri/jsonschema`, and JSON Patch (library or own code). Everything else in the target is `net/http`,
   `encoding/json/v2`, `encoding/xml` for BPMN, `html/template`, `log/slog` and `crypto`.
3. **Conformance before features.** Wire `src/common/expression-tests` into the Go module in the first milestone.
   Add a recorded HTTP suite: run the .NET integration test apps (`src/App/backend/test/Altinn.App.Integration.Tests`)
   and the Go runtime behind the same requests and compare responses.
4. **Target the v9 contract only**: platform proxy for platform calls, OTLP for telemetry, mounted files for secrets,
   workflow engine for process. No support for the pre-v9 model.
5. **Dynamic document core, public API of five packages, v0** until real apps have used it.
6. **Decide the home early.** In the monorepo the library shares CI, lint, `src/common` and the conformance data, but
   needs a resolvable module path and tags that fit both Go and the releaser. In its own repository it is easy to
   import but loses direct access to the shared tests.

### Roadmap

Effort is in person-months for developers who know both Go and the .NET app library. Ranges are rough.

| Milestone | Content | Effort |
| --------- | ------- | ------ |
| M0 Skeleton | Module, lint and CI as the other Go modules; config from the app contract; `/health`; telemetry; `fs.FS` app files; index page with `html/template` that loads the standard frontend; endpoints for application metadata, texts, layouts, layout sets and settings; JWT cookie validation against localtest. Result: the frontend loads a form in localtest and shows the first page | 1–2 |
| M1 Instances and data | Storage, register, profile and PDP clients; XACML request building; instantiate; instance and party endpoints the frontend calls at startup; `formdata.Document`; data GET and PATCH with JSON Patch; JSON stored in Storage; CSRF; `OnDataWrite` and `OnInstantiate` hooks. Result: fill in a form and reload it | 2–4 |
| M2 Expressions and validation | Expression engine passing the shared tests; layout model and hidden evaluation; JSON Schema, required and expression validation; validation endpoints; options and static code lists; `Validate` and `Options` hooks. Result: dynamics and validation behave as in a .NET app | 3–6 |
| M3 Process through the workflow engine | BPMN reader; `process/next` with authorization, task validation and expression gateways; step planning; engine client; callback endpoint with signed state; processing status; Storage aggregate mutation with idempotency keys; Maskinporten token if callbacks need it; PDF through the PDF service; process end. Result: data task, confirm, PDF, archived instance | 3–6 |
| M4 Typical form app in a test environment | Attachments (upload, delete, basic content type check); studioctl `run` for Go apps; Go app template and Dockerfile; app contract entry; recorded HTTP conformance suite against .NET; security review of authentication and authorization; load and memory test in a cluster; documentation. Result: the target | 3–6 |
| **Total to target** | | **12–24** |

With two to three developers this is roughly 6 to 10 calendar months.

### Deliberately out of scope

| Feature | Reason |
| ------- | ------ |
| XML form data in Storage, XML on the API, XSD | Decision: JSON only |
| Parity with `Altinn.App.Core` and `Altinn.App.Api` | Decision: small runtime |
| Replaceable internal services through DI | Only registered hooks are extension points |
| Platform access token and APIM subscription key in the app | The platform proxy adds them for v9 |
| Application Insights SDK and Azure Monitor exporter | OTLP only |
| Swagger UI and attribute-generated OpenAPI | Not needed by the frontend |
| Process execution without the workflow engine, pre-v9 hosting | One process model only |
| Newtonsoft-specific JSON behavior, legacy `RuleHandler.js` support | Legacy |

### Optional, after the target

| Feature | Note |
| ------- | ---- |
| Typed model codegen (`altinn-app-modelgen`) and `...As` helpers for every hook | 1–2 person-months; helpers can come earlier with hand-written structs |
| Prefill from register and profile, presentation fields, data values | Common in real apps; first candidates |
| File analysis and validation, malware scan status | `mimetype` library |
| Stateless apps, multiple data models, subforms, copy instance | Each a contained addition |
| User actions, custom service tasks, custom gateways in code | Extends `internal/workflow` commands |
| Signing, payment, notifications, correspondence, access management lookups | Ports of 1,400–3,800 lines of C# each |
| eFormidling, Fiks | Large; Fiks has no Go client |
| Key Vault secrets, Maskinporten client for app code, external API registry | Libraries exist |
| OpenAPI document for the app API | Hand-maintained spec with a test |
| `jmespath` expression function | Depends on a dormant library |

### Assumptions behind the estimate

- The frontend can run against a JSON-only data model without changes, and Storage, PDF and receipt handle
  `application/json` form data. `ModelSerializationService.cs` already has a JSON path, but it is not the default.
- The workflow engine's callback contract lets the app choose its own command set and state format.
- Developers are fluent in Go and know the .NET library. Learning either adds to the range.
- The 12–24 months cover the library, its tests, the template and studioctl's `run`. Designer's build and deploy
  pipeline, the operator's release handling, the Helm chart and Altinn Studio's UI for creating a Go app are not
  included.
- Maintenance after the target is not included: each later change in the .NET library, the frontend API or the
  shared tests has to be followed.

### Open questions for the decision maker

1. Who writes Go apps? If the audience is service owners, their .NET competence and NuGet ecosystem argue against.
   If it is a few high-volume or resource-sensitive apps, the memory numbers argue for.
2. Is a permanent second implementation of expressions, validation and process planning acceptable, given that the
   Go ADR listed exactly this as the reason to keep the app libraries in .NET?
3. Where does the module live, and under which import path and tag scheme?
4. Does the Go runtime get its own runtime version or app kind in `src/common/app-contract`?
5. Will Designer support repositories without `App/App.csproj`, and build Go images?

## Not verified

- That the standard frontend works unchanged with JSON-only data types, and which endpoints it calls at minimum.
  The route list for M0–M2 is taken from controller names, not from a traced frontend session.
- That Storage, the PDF service and the receipt handle JSON form data end to end.
- The workflow engine's exact callback wire format and whether the app-defined state and command keys are free for
  a second implementation. Inferred from `src/App/backend/docs/workflow-engine-integration.md` only.
- Whether workflow callbacks need a Maskinporten service-owner token in v9, or whether the platform proxy covers it.
- Whether Designer, the operator's `apprelease` code and the app chart work for a non-.NET image.
- The .NET figures under realistic conditions: in a container with CPU and memory limits, with localtest available,
  under load. Only idle `/health` on a 4-core VM was measured. The ICU layer of the .NET image was not measured.
- The Go figures on amd64 and under load. Binary sizes are for arm64.
- Library facts beyond latest version, release date, licence identifier and archive status: no library's code, open
  issues or security history was reviewed. `shopspring/decimal` and `rabbitmq/amqp091-go` report licence
  `NOASSERTION` through the GitHub API; MIT for shopspring is from memory. `adamko147/opentelemetry-azure-monitor`
  appeared in a search and was not examined.
- That `santhosh-tekuri/jsonschema` accepts the schemas Altinn Studio generates, including its custom keywords.
- That `encoding/xml` reads every construct in real `process.bpmn` files, including Altinn's extension elements.
- The statements about Dapr, Temporal, Azure Functions and OpenTelemetry are from general knowledge; only the
  existence and descriptions of the linked repositories were checked.
- Effort ranges are judgment, derived from the size of the C# code (about 82,000 lines in Core, 18,000 in Api) and
  not from a work breakdown.
- `golang.org/x/exp/cmd/apidiff` and `gorelease` status, and the public json-patch-tests suite, were not checked today.
