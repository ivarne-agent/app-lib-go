# 06 – Ecosystem, deployment and parity testing for a Go app runtime

Researched 2026-12-08 against `Altinn/altinn-studio` at commit `c2519eb667`. Paths without a repository name are
relative to the root of that repository. Other sources: the two app repositories in `apps/`
(`askespredning-soknad`, `ra0419-02`) and `altinn-studio-docs`.

Scope decisions from the decision maker that this report reflects:

- The Go runtime does not have to copy every .NET feature. XML on the app's APIs and XML as the storage format of
  form data can be dropped in favour of JSON only.
- Fully typed data model objects are not required. A dynamic model driven by the JSON Schema is acceptable, so a
  Go model generator in Designer is optional.
- Full feature parity with .NET is not the goal. The Go runtime only has to do enough to use the same backend
  services (Storage, the PDP, the workflow engine and so on) correctly and to serve the same frontend.

## Summary of conclusions

1. **Most of an app repository is already language-neutral.** Layouts, texts, process, policy, options, schemas
   and application metadata are JSON, XML or BPMN files that Designer, preview, localtest and Storage read as
   files or over HTTP. The .NET-specific part is `App.csproj`, `Program.cs`, `models/*.cs`, `logic/**/*.cs`,
   `appsettings*.json` and, in v8 only, `views/Home/Index.cshtml`. One .NET name leaks into the neutral
   configuration: `dataTypes[].appLogic.classRef` in `applicationmetadata.json`.
2. **The build and deploy path assumes a Dockerfile, not .NET.** `build-app.yaml` runs `docker build` on a
   `Dockerfile` at the repository root or in `App/`. Nothing in the pipeline runs `dotnet`.
3. **The platform already has a written, versioned, language-neutral app contract** in
   `src/common/app-contract` (ports, routes, health paths, environment variables, mounted files, image labels),
   and its domain model already has a case for an app that is *not* built on Altinn.App: `CustomApp`, which
   declares `spec.runtimeVersion: 9` in `deployment/app.yaml`. A Go app is, to the deploy path, a custom app on
   runtime version 9. This is the single most useful finding for a first phase.
4. **A Go app can be developed outside Designer and still be released and deployed through it**, with small
   gaps: default Maskinporten scopes are only added for library version 9 or later, and the container must run
   as uid 1654 with a read-only root file system. Designer's *editors* partly work, partly misbehave, because
   Designer derives "v8 or v9" from the `Altinn.App.Api` version in a `.csproj`.
5. **Local development is where .NET is hard-wired.** `studioctl run` builds `App/*.csproj` with `dotnet`, and
   `studioctl-server` discovers a running app by a process name that contains `Altinn.App`. Localtest itself is
   neutral: it reads the app over HTTP.
6. **Parity assets are substantial and mostly neutral at the HTTP level**: 430 Cypress tests in 126 spec files
   against 13 test apps, 824 shared expression test files, an OpenAPI snapshot with 67 paths and 77 operations,
   243 HTTP request/response snapshots from localtest-based integration tests, and 71 k6 scripts. The 13 test
   apps hold about 13,300 lines of C#, of which about 5,200 are hand-written logic. All 13 store form data as
   XML only, so they must be switched to JSON before they can verify a JSON-only runtime.
7. **Operations tooling keys on .NET names in a few places.** Dashboards, alerts and the gateway query the
   metrics `altinn_app_lib_*` and ASP.NET route templates such as
   `PUT {org}/{app}/instances/{instanceOwnerPartyId:int}/{instanceGuid:guid}/process/next`.
8. **The workflow engine is a hard dependency and is not available everywhere.** A v9 app runs every process
   transition through the Workflow Engine App in its cluster. It runs in at23 and tt02 for all service owners,
   and in prod only for `ttd`. A Go runtime that uses "the same backend services" inherits that limit and must
   implement the engine's callback side.
9. **Against the smaller goal, the test target is two questions, not .NET equivalence:** does the unchanged
   frontend work, and are the platform services called correctly. Ten of the 13 Cypress suites (419 of
   430 tests) cover the frontend minimum; payment and signing can be left out by decision.
10. **An existing ADR says the opposite of a Go app library.** `docs/adr/2025-10-17-using-go.md` (status:
   Proposed) adopts Go for runtime services and lists "App Backend libraries: .NET" as an example. A Go runtime
   for apps needs a new or amended ADR.

## 1. Anatomy of an app repository

Tree of a v9 app as Designer creates it from `src/App/template/v9/src`, plus the files real apps add. Class:
(a) language-neutral configuration, (b) .NET-specific, (c) build and deploy.

| Path                                         | Role                                                              | Class |
| -------------------------------------------- | ----------------------------------------------------------------- | ----- |
| `App/config/applicationmetadata.json`        | App id, data types, party types. Storage keeps it as `Application` | a (1) |
| `App/config/process/process.bpmn`            | The process                                                       | a     |
| `App/config/authorization/policy.xml`        | XACML policy                                                      | a     |
| `App/config/texts/resource.<lang>.json`      | Text resources                                                    | a     |
| `App/ui/<task>/Settings.json`, `layouts/*`   | UI folders (v9). v8: `ui/layout-sets.json` and `ui/<set>/`        | a     |
| `App/ui/footer.json`                         | Footer                                                            | a     |
| `App/ui/<set>/RuleHandler.js`                | Legacy dynamics (v8 apps)                                         | a     |
| `App/models/<name>.schema.json`              | Data model as JSON Schema                                         | a     |
| `App/models/<name>.xsd`                      | The same model as XSD, generated by Designer                      | a (2) |
| `App/models/<name>.prefill.json`             | Prefill                                                           | a     |
| `App/models/<name>.calculation.json`, `.validation.json` | Expression-based calculation and validation           | a     |
| `App/options/*.json`                         | Static code lists                                                 | a     |
| `App/wwwroot/*`                              | Images and other static files                                     | a     |
| `.altinnstudio/settings.json`                | `repoType`, `useNullableReferenceTypes`, templates                | a (3) |
| `App/models/<name>.cs`                       | Generated C# model class                                          | b     |
| `App/App.csproj`, `App.sln`                  | Project, with `Altinn.App.Api` and `Altinn.App.Core` references   | b     |
| `App/Program.cs`                             | Host start-up and `RegisterCustomAppServices`                     | b     |
| `App/logic/**/*.cs`, other `*.cs`            | Custom logic: validators, data processors, options, controllers   | b     |
| `App/appsettings*.json`, `Properties/launchSettings.json` | ASP.NET Core configuration                           | b     |
| `App/views/Home/Index.cshtml`                | v8 only. Razor page that loads the frontend from the CDN          | b     |
| `Dockerfile`, `.dockerignore`                | Image build. Root of the repository (or `App/`)                   | c     |
| `deployment/values.yaml`, `values.<env>.yaml`| Helm values for releases without a runtime version (v8 setup)     | c     |
| `deployment/app.yaml`                        | App spec for releases with a runtime version (v9 setup)           | c     |
| `deployment/Chart.yaml`, `templates/`        | Leftovers. The pipeline refuses `templates/` except for one org   | c     |

Notes:

1. `dataTypes[].appLogic.classRef` holds a .NET type name, such as `Altinn.App.Models.model.model`. It is also
   the marker for "this data type is form data" in the app frontend
   (`src/App/frontend/src/features/datamodel/useAvailableDataModels.tsx`, `utils/schemaUtils.ts`), in preview
   (`src/core/preview/src/Altinn.Studio.Preview/AppApi/DataTypes.cs`) and in localtest
   (`src/Runtime/localtest/src/Controllers/HomeController.cs`). A Go app must keep the field, with a value whose
   last segment matches a definition in the schema, even if it has no class.
2. The template's model data type has `allowedContentTypes: ["application/xml"]`. A JSON-only app changes this
   value; the file stays.
3. `useNullableReferenceTypes` only steers C# generation.

Measured in the two real apps: `askespredning-soknad` (v8.12.9) has 835 lines of C# and 7 layouts;
`ra0419-02` (v9.0.0-preview.14) has 4,153 lines of C#, 29 layouts, three extra NuGet packages (one from Altinn,
two from the service owner) and a custom controller. Both store form data as XML only. Shared NuGet packages
from a service owner are a migration cost that a count of lines does not show.

## 2. Build and deploy pipeline

### How a release is built

| Step | What happens | Source |
| ---- | ------------ | ------ |
| 1 | Designer reads a `git archive` of the commit from Gitea and builds an `AppDescription` from the project files, `Directory.*.props`, the index page, UI settings, `.gitattributes` and `deployment/app.yaml` | `src/Designer/backend/src/Designer/Services/Implementation/ReleaseAcceptor.cs`, `src/common/dotnet/Altinn.Studio.Common/src/Domain/App/AppDescriptionReader.cs` |
| 2 | It decides the runtime version. A forms app gets it from its `Altinn.App` version (9.0.0-rc.1 up to 10.0.0 gives 9). An app without `Altinn.App` and without `app.yaml` gets none. An app without `Altinn.App` and with `spec.runtimeVersion` in `app.yaml` gets that version | `.../Domain/App/RuntimeVersionDecision.cs`, `src/common/app-contract/app-contract.json` |
| 3 | It queues the Azure DevOps build definition with `APP_OWNER`, `APP_REPO`, `APP_COMMIT_ID`, `TAGNAME`, Maskinporten scopes and the release record (`APP_RUNTIME_VERSION`, `APP_FORMS_APP_LIBRARY_VERSION`, `APP_SPEC`) | `.../Services/Implementation/ReleaseService.cs` |
| 4 | The pipeline clones the commit, runs `docker build` in the folder that has `Dockerfile` (root, else `App/`), adds the labels `studio.altinn.maskinporten.scopes`, `studio.altinn.app-runtime.version`, `studio.altinn.forms-app.library.version`, `studio.altinn.app.spec`, and fails if the image has other values for them | `src/App/azure-pipelines/build-app.yaml` |
| 5 | It pushes `<org>altinnregistry01.azurecr.io/<org>-<app>:<TAGNAME>` | same |

The pipeline assumes a Dockerfile and a 15-minute limit. It runs no `dotnet` command and reads no `.csproj`.

### How a release is deployed

`src/App/azure-pipelines/deploy-app.yaml` pulls the image, reads its labels and takes one of two paths.

| | Release without a runtime version ("v8 setup") | Release with runtime version 9 |
| --- | --- | --- |
| Values come from | `deployment/values.yaml`, `values.<env>.yaml`, pipeline overrides | The renderer `src/Runtime/operator/cmd/apprelease` from the image labels; the repository is not read |
| Container port | `service.internalPort`, default 5005 | `http` 5005, from `src/common/app-contract/runtime-versions/9.json` |
| Route | `/{org}/{app}` on `{org}.apps.{host}` | same, from the contract's `routes` |
| Probes | `/health`, only if `readiness`/`liveness`/`startup` are enabled in values | startup, readiness and liveness on `/health`, always on; startup allows 2 minutes |
| User | uid 1000, gid 3000, no privilege escalation | uid 1654, gid 1654, non-root, read-only root file system, all capabilities dropped, default seccomp |
| Writable paths | The container file system | `/tmp` (emptyDir) and `/mnt/keys` (PVC) |
| Configuration | Environment variables in ASP.NET form (`PlatformSettings__SubscriptionKey`, `AppSettings__AppInsightsRoleName`, `AppSettings__AppVersion`), `envFrom` the config maps `apps-runtime-common-config-env` and secrets, including Application Insights | `ALTINN_ENVIRONMENT`, `ALTINN_APP_VERSION`, `OTEL_SERVICE_NAME`, `OTEL_RESOURCE_ATTRIBUTES`, `envFrom` the config map `app-runtime-9`; JSON files under `/mnt/altinn-runtime` |
| Mounted files | `/mnt/keys`, `/accesstoken`, `/mnt/app-secrets` | `/mnt/altinn-runtime/runtime-config/{10-common,20-environment}.json`, `app-secrets/secrets.json`, `provisioned-secrets/{app-codes,maskinporten-settings}.json` |
| Platform access | App sends the APIM subscription key itself | Through the platform proxy (`src/Runtime/platform-proxy`), which adds the key and access token |

Common to both (`charts/app/values.yaml`, `charts/app/templates/deployment.yaml`): requests 50m CPU and 256Mi
memory, no limits by default; autoscaling 2–6 replicas at 75 % CPU; `terminationGracePeriodSeconds: 30`, of which
Linkerd reserves 10; pod anti-affinity; PodDisruptionBudget; `automountServiceAccountToken: false`; Linkerd
injection. The chart is `charts/app`, version 3.16.0, still named `deployment`. `docs/repositories.md` says
`Altinn/altinn-studio-charts` held it only up to 3.13.0.

The memory request of 256Mi and the 2-minute startup allowance are sized for a .NET app. A Go runtime could
lower both, but `deployment/app.yaml` already lets an app set them per environment
(`src/common/app-contract/testdata/app-yaml/valid/environments.yaml`).

### What the contract asks of a container on runtime version 9

From `charts/app/README.md` and `src/common/app-contract/runtime-versions/9.json`:

- listen on 5005, serve `/{org}/{app}/` and answer `/health` for all three probes
- run as uid 1654 without root, write only to `/tmp` and the keys directory, use ports above 1024
- stop on SIGTERM within about 20 seconds
- read configuration in a fixed order, which the `formsApp` section of the contract defines for the .NET
  library: library defaults, app settings, environment variables, app secrets, runtime configuration. Keys use
  the .NET configuration form, such as `PlatformSettings:ApiStorageEndpoint`
- export OpenTelemetry over OTLP/gRPC to `OTEL_EXPORTER_OTLP_ENDPOINT`, every 15 s

The contract's README says that the `formsApp` section holds "what is there for the forms app library, which
apps of other kinds can leave alone". A Go runtime that serves the same forms is a third thing: not the .NET
forms library, but in need of the same platform endpoints. The contract has no name for that yet.

### Runtime services around the app

| Service | Role for an app | .NET assumption |
| ------- | --------------- | --------------- |
| Operator (`src/Runtime/operator`) | Writes the app's secrets, Maskinporten client, app codes; holds the release renderer | None found. File names and JSON sections (`MaskinportenSettings`, `AppCodes`) are fixed by the contract |
| Gateway (`src/Runtime/gateway`) | Designer's door to the cluster: deployments, metrics, alerts | Queries .NET metric and operation names, see section 6 |
| Kubernetes Wrapper | Lists deployments for Designer and tools | None |
| Platform proxy | Adds subscription key and access token to platform calls of v9 apps | None |
| Workflow Engine App | Runs process transitions and calls back into the app over HTTP (`.../workflow-engine-callbacks/{commandKey}` in the OpenAPI snapshot) | HTTP contract; the Go runtime must implement the callback side |
| pdf3 | Renders PDFs by loading the app's own page in a browser | None, but needs the app to serve the frontend |

### The workflow engine: how it is deployed and reached

| Question | Answer | Source |
| -------- | ------ | ------ |
| What is it | `src/Runtime/workflow-engine` is a library. `src/Runtime/workflow-engine-app` hosts it for apps and adds `AppCommand`, which runs a step by calling back to the app | `src/Runtime/README.md`, `src/Runtime/workflow-engine-app/README.md` |
| Is it optional for an app | No. "An app runs every process transition as workflows in the workflow engine", and instantiation too. `PlatformSettings:ApiWorkflowEngineEndpoint` is `required: always` in the contract | `src/App/backend/docs/workflow-engine-integration.md`, `runtime-versions/9.json` |
| How it is deployed | Not by Helm and not by the operator. Each runtime cluster's syncroot has a Flux `OCIRepository` and `Kustomization` that apply kustomize overlays from `oci://altinncr.azurecr.io/studio-apps/runtime-workflow-engine-app-repo` at the cluster's release ring, into the namespace `runtime-workflow-engine-app` | `infra/runtime/syncroot/{at23,tt02,prod}/workflow-engine-app.yaml`, `src/Runtime/workflow-engine-app/infra/kustomize`, `.github/workflows/deploy-runtime-workflow-engine-app.yaml` |
| Where it runs | at23, tt02 and prod syncroots. Every service owner can use it in tt02. In prod the Kustomization is suspended unless the platform sets `STUDIO_WORKFLOW_ENGINE_SUSPEND=false`, "today: only ttd". Overlays exist for at22, at24 and yt01, but no syncroot deploys them | `src/Runtime/workflow-engine-app/README.md`, `infra/runtime/syncroot/prod/workflow-engine-app.yaml` |
| Status | Opt-in per cluster in prod, gated on a provisioned database; default in tt02 | same |
| Database | One PostgreSQL server in adminservices, with a database per runtime cluster | `docs/infrastructure/environments.md`, `infra/admin` |
| How an app reaches it | In-cluster HTTP: `http://workflow-engine-app.runtime-workflow-engine-app.svc.cluster.local/api/v1/`, from `PlatformSettings:ApiWorkflowEngineEndpoint` in `10-common.json` (v9) or the common env config map (v8 setup) | `infra/runtime/apps-config/base/app-runtime-9-config.yaml`, `apps-runtime-common-env.yaml` |
| How it reaches the app | It calls the app's callback endpoint, `/{org}/{app}/instances/{party}/{guid}/workflow-engine-callbacks/{commandKey}`, once per step. The app mints a callback token at enqueue and signs the state it gets back | `workflow-engine-integration.md`, OpenAPI snapshot |
| Callback contract | 200, 200 with `defer`, 401, 404, 409, 422, 500, each with a defined meaning for retries; every command idempotent; changes staged and saved once per step; the instance held in `processing` by compare-and-set in Storage | `workflow-engine-integration.md` |
| Wire contract | JSON over HTTP, owned by the engine. `wire-contract.verified.json` describes the shapes, and the .NET app's copies are tested against it | `src/Runtime/workflow-engine-app/tests/WorkflowEngine.App.Tests/Contract/` |
| Locally | `studioctl env up` runs the build deployed to tt02 with its own database, proxied through localtest | `src/cli/internal/config/images.go`, `src/cli/README.md` |

Consequences for a Go runtime:

- It can go to production only where the engine runs. That is the same limit v9 .NET apps have, so the two
  roll-outs are tied together.
- The app side of the engine is not thin. Step planning (`WorkflowStepSet`), the acquire and release of
  processing status, callback tokens, signed state and idempotent commands live in
  `src/App/backend/src/Altinn.App.Core/Internal/WorkflowEngine` and must be rebuilt in Go. This is probably the
  largest single piece of "use the backend services correctly".
- `wire-contract.verified.json` is a ready, language-neutral description that a Go test can check its models
  against, in the same directional way as `AppWireContractTests`.
- The engine retries a 404 without the `nonRetryable` marker for a day. A Go app that replaces a .NET app while
  workflows are in flight must answer the same command keys, or those workflows fail. See also "in-flight
  workflows" in the integration document.

### How versions are detected and reported

| Where | What it reads | Effect on an app without `Altinn.App` |
| ----- | ------------- | ------------------------------------ |
| `AltinnAppGitRepository.GetAppLibVersion` | `PackageReference` to `Altinn.App.Api` in any `*.csproj` | Returns null |
| `AppVersionService.IsV9App` | The above; major ≥ 9 | False, so Designer writes the v8 format (`layout-sets.json`) |
| `AppDevelopmentController` `GET app-version` | The above | 404. 12 frontend files use `useAppVersionQuery` |
| Release record | `Altinn.App` version → label `studio.altinn.forms-app.library.version` | No label |
| Admin `ApplicationsController` | `altinnNugetVersion` in the application metadata that the running app serves, and `Index.cshtml` at the released commit | Depends on what the Go app reports in that field |
| App frontend | `altinnNugetVersion` in application metadata; v8 frontend chooses backend features from it (`src/core/preview/README.md`) | The Go runtime must report a value the frontend accepts |
| Telemetry | Resource attribute `altinn.app_runtime.version` | Set by the chart, neutral |

The v9 frontend ships inside the `Altinn.App.Api` NuGet package and the app serves it as static files
(`src/App/README.md`, `src/App/backend/src/Altinn.App.Api/Altinn.App.Api.csproj`). A Go runtime needs its own
way to carry a matching frontend build, and frontend and runtime versions must be released together, as today.

## 3. Designer features that need Go awareness

Estimates of size are mine, from reading the code, not measured: S is up to a few days, M one to three weeks,
L more than that.

| Feature | Source | Today | Needed for Go | Size |
| ------- | ------ | ----- | ------------- | ---- |
| Create app from template | `Services/Implementation/AppTemplateCatalog.cs`, `RepositoryService.cs`, `src/Designer/Dockerfile` (copies `src/App/template/v8`, `v9` to `Templates/AspNet`) | Each folder with `apptemplate.json` is a template | Add a `go` template folder, one line in the Dockerfile, the template workflows and `renovate.json` (`src/App/template/README.md`). The catalog itself is neutral | S |
| Custom templates | `CustomTemplateService.cs`, `Helpers/CsprojPatcher.cs` | Can add NuGet `PackageReference`s to a `.csproj` | Ignore or reject `packageReferences` for a Go app | S |
| v8/v9 switch | `AppVersionService.cs`; 22 backend files call `IsV9App` or `GetAppLibVersion` | From the csproj | A second source of the app's generation, such as `deployment/app.yaml` or a Go module version. This is the change that most editors depend on | M |
| Data model: save | `SchemaModelService.UpdateSchema`, `src/Designer/backend/src/DataModeling` (11,819 lines) | Writes `.schema.json`, `.xsd`, `.cs` and `classRef` | See the next table | S–M |
| Preview | `src/core/preview` (2,952 lines) | A mock of the app API over the working copy. It never runs the app. Picks the frontend by the `Altinn.App` version | Needs the frontend version from another source. Code lists made in code are empty today for .NET too | S |
| Release acceptance | `ReleaseAcceptor.cs`, `Domain/App/*` (6,081 lines) | Already knows `CustomApp` | Possibly a third kind, "forms app on the Go library", with its own version range in `app-contract.json` | S–M |
| Default Maskinporten scopes | `ReleaseService.EnsureDefaultMaskinportenScopesForBuild` | Added only when `LibraryVersion.Major >= 9` | Extend the condition, or add scopes by hand in Designer's settings | S |
| Version dialog, publish page, process editor selection | `frontend/app-development/layout/VersionDialog`, `features/appPublish/components/CreateRelease.tsx`, `features/processEditor/ProcessEditor.tsx`, `features/uiEditor/UiEditor.tsx` | Read `app-version`; 404 without a csproj | Handle "not a .NET app" | S–M |
| Upgrade tooling | `src/cli/studioctl-server/Studioctl/Upgrade` (about 50,000 lines of C#, Roslyn-based C# API migration, csproj and Dockerfile rewrites) | `studioctl app upgrade v9` | Not applicable to Go apps. A .NET-to-Go migration tool would be new work; the JSON migrations inside it are reusable in principle | L if wanted |
| Studio Assistant | `src/AI/assistant/agents/skills` (24 of 47 files mention C#, `Program.cs` or csproj), `agents/altinn/app_version/detection.py`, `benchmarks/build_check.py` | Writes C# and builds with dotnet | A second set of skills and build checks | M–L |
| Policy, process, text, layout, options, code list editors | Controllers of the same names | Edit JSON/XML/BPMN files under `App/` | Nothing, once the v8/v9 switch works | – |
| Syntax-aware editing of C# | – | I found none in Designer besides model generation and `CsprojPatcher` | – | – |
| Deploy-time registration | `ApplicationInformationService.UpdateApplicationMetadataAndPoliciesAsync` | Sends application metadata, policy and texts from the repository to the platform | Nothing | – |

### Data models when typed Go models are optional

What Designer already produces that a Go app can use unchanged:

- `App/models/<name>.schema.json`, the source of truth that the editor saves first
- `App/models/<name>.xsd`, converted from the schema on every save (`UpdateXsdFromJsonSchema`,
  `GenerateAppModelFiles`). A JSON-only runtime needs it only if it must read stored XML or serve
  `/api/xsdschema/{id}`
- the data type entry in `applicationmetadata.json`, with `taskIds` and `autoCreate`

What Designer does today that fails or is superfluous without a `.cs` model:

| Behaviour | Source | Effect on a Go app |
| --------- | ------ | ------------------ |
| Writes `App/models/<name>.cs` on every save in a repository of type `App` | `SchemaModelService.UpdateSchema`, `AltinnAppGitRepository.SaveCSharpClasses` | A dead C# file appears in the Go repository and comes back if deleted |
| Compiles the generated C# with Roslyn as a check, and fails the save if it does not compile | `DataModeling/Converter/Csharp/JsonMetadataToCsharpConverter.cs`, `Compiler.cs` | A schema that is fine as JSON can be refused for C# reasons, such as names that are not C# identifiers |
| Reports the model as out of date when the `.cs` or `.xsd` is missing or differs | `SchemaModelService.AreModelFilesOutOfDate`, `DatamodelsController` | Permanent "out of date" warning if the `.cs` is not kept |
| Sets `classRef` to `Altinn.App.Models.<name>` (v8) or `Altinn.App.Models.<name>.<name>` (v9) | `UpdateApplicationWithAppLogicModel`, `Helpers/DataModelClassRef.cs` | Harmless if the Go runtime treats it as an opaque marker; the v8 or v9 form depends on the csproj-based switch |
| Refuses a new model whose C# class name another data type has | `DataModelClassRef.ThrowIfAnotherDataTypeHasClass` | Still reasonable, since the frontend maps `classRef` to a schema definition |
| Deletes `.schema.json`, `.xsd` and `.cs` together | `SchemaModelService.DeleteSchema` | Works |

`UpdateSchema` already has a `saveOnly` path and a branch for repositories of type `Datamodels` that writes the
schema and XSD and no C#. A third branch for Go apps is a small change. Generating typed Go structs would be a
new converter beside `JsonMetadataToCsharpConverter`; with a dynamic model it is not needed.

### Can a Go app be developed outside Designer and still deploy through it?

Yes for release and deploy, with caveats.

- A repository in Gitea with a root `Dockerfile` and `deployment/app.yaml` containing `spec.runtimeVersion: 9` is
  accepted as a `CustomApp` and gets the v9 setup. The valid test case is
  `src/common/app-contract/testdata/app-yaml/valid/runtime-version.yaml`. Without `app.yaml` the release gets the
  v8 setup: uid 1000, ASP.NET-style environment variables, values from `deployment/values.yaml`.
- Releases and deployments can also be started without the Designer UI, through the Gitea Actions in
  `als/actions`, which call Designer's API with an API key (`src/Designer/backend/README.md`).
- Designer sends application metadata, policy and texts to the platform from the repository at deploy.
- The glossary says a forms app is "the only kind of app Altinn Studio has today" (`GLOSSARY.md`). The
  `CustomApp` path is tested in the domain model and the chart tests (`charts/app/test/app/Dockerfile` is a
  busybox stand-in), but I found no evidence that a custom app runs in any environment.
- Gaps: default Maskinporten scopes, the uid in the image, and the dashboards and gateway metrics of section 6.

Editing such an app in Designer's UI before the v8/v9 switch is fixed is risky: for a repository without a
csproj, `IsV9App` is false, so Designer would write `layout-sets.json` and v8-style `classRef` into an app that
uses v9 UI folders.

## 4. Local development

| Step | Today | Source | For a Go app |
| ---- | ----- | ------ | ------------ |
| Detect the app | `App/config/applicationmetadata.json` first, else an `App/*.csproj` that mentions `Altinn.App` | `src/cli/internal/context/detect.go` | Works through the metadata file |
| `studioctl run` (process mode, default) | Globs `App/*.csproj`, runs `dotnet build`, asks MSBuild for `TargetPath`, starts it with `dotnet` | `src/cli/internal/cmd/app/run.go`, `internal/cmd/run.go` | Fails with "app project not found". Needs a Go branch: `go build` and run the binary |
| `studioctl run --mode container` | Uses the app's Dockerfile, or generates one from its build image and final stage around `dotnet restore` and `dotnet publish` | `src/cli/internal/appimage/dockerfile.go`, `spec.go` | The app's own Dockerfile path may work; the generated one cannot |
| Environment given to the app | `Kestrel__EndPoints__Http__Url`, `ASPNETCORE_ENVIRONMENT`, `PlatformSettings__*`, `GeneralSettings__*`, `AppSettings__*`, secrets directory and file names, OTLP endpoint | `src/cli/internal/cmd/app/env.go` | The Go runtime must read these names, or studioctl must emit a second set. `9.json` has a `localRun` value for each start-up variable |
| Port and host | 5005 by default, or a random port; reached through `local.altinn.cloud:8000` | `internal/appcontainers`, `src/Runtime/localtest/README.md` | Same |
| Registration with localtest | `studioctl-server` finds listening processes whose name or command line contains `Altinn.App` or `Altinn.Application`, or whose PID studioctl started; containers by label. It then probes `GET /org/app/api/v1/applicationmetadata?checkOrgApp=false` | `src/cli/studioctl-server/Discovery/Process/ProcessDiscovery.cs`, `AppMetadataProbe.cs`, `Container/ContainerDiscovery.cs` | A Go binary started outside studioctl (from an IDE) is not found by name. Started by studioctl, the PID path applies |
| What localtest reads from the app | `/{org}/{app}/api/v1/applicationmetadata`, `/api/v1/meta/authorizationpolicy`, `/api/v1/texts/{lang}`, `POST /instances`, `/testData.json` | `src/Runtime/localtest/src/Services/LocalApp/Implementation/LocalAppHttp.cs` | The Go runtime must serve these. All are HTTP |
| Prefill upload on localtest's start page | Sends the uploaded file as the content of the first data type with a `classRef`; the variable is named `xmlDataId` | `src/Runtime/localtest/src/Controllers/HomeController.cs` | Check that JSON content works there |
| `studioctl doctor` | Checks for `dotnet` | `src/cli/internal/cmd/doctor` | Check for `go` when the app is a Go app |
| `studioctl app upgrade` | .NET only | `studioctl-server/Studioctl/Upgrade` | Not applicable |

Smallest change that lets a Go app run locally: a Go branch in `BuildDotnetRunSpec` and its callers, and a
language-neutral way for `studioctl-server` to recognise the process. studioctl is itself written in Go with a
.NET helper process, so the team already builds and ships Go there.

## 5. Parity testing

### Assets that exist

| Asset | Where | Size | Neutral? |
| ----- | ----- | ---- | -------- |
| Cypress end-to-end tests | `src/App/frontend/test/e2e/integration/<app>/` | 126 spec files, 430 `it` blocks | Yes. They drive a browser against a running app and localtest |
| Test apps for those tests | `src/test/apps/` | 13 apps, 108 C# files, about 13,300 lines, of which about 5,200 outside `models/` | No. Each is a .NET app that references the backend as a project |
| Shared expression tests | `src/common/expression-tests/` | 752 evaluation, 61 calculation, 11 validation JSON files | Yes. Frontend and backend both run them; `disabledFrontend`/`disabledBackend` mark known differences |
| OpenAPI snapshot of the app API | `src/App/backend/test/Altinn.App.Api.Tests/OpenApi/OpenApiSpecChangeDetection.SaveJsonSwagger.verified.json` (and `SaveCustomOpenApiSpec`) | 67 paths, 77 operations | Yes as a shape contract. Preview's tests already compare a mock with it |
| HTTP snapshots from integration tests | `src/App/backend/test/Altinn.App.Integration.Tests/**/_snapshots` | 243 files, 46 tests | Partly. Each holds a full request and response through localtest, with scrubbers, but includes .NET details such as `Server: Kestrel` |
| Integration test harness | `src/App/backend/test/Altinn.App.Integration.Tests/_fixture` | Runs an app with `studioctl run --mode process` behind localtest | The harness is C#, the traffic is HTTP |
| In-process API tests | `src/App/backend/test/Altinn.App.Api.Tests` | 579 tests | No. `WebApplicationFactory` with mocked services |
| Unit tests | `Altinn.App.Core.Tests` | 2,512 tests | No. A specification to read, not to run |
| k6 API tests | `src/test/K6/src` | 71 scripts for app and platform APIs | Yes, against a deployed environment |
| Contract tests | `src/common/app-contract/testdata`, `charts/app/test` | – | Yes. The chart tests can run any image |
| Telemetry snapshots | Verify snapshots in the backend tests | – | A reference for metric and span names |

Cypress tests per app: frontend-test 251, component-library 85, process-transition-test 22, subform-test 17,
stateless-app 11, multiple-datamodels-test 10, anonymous-stateless-app 8, expression-validation-test 6,
payment-test 5, service-task 5, navigation-test-subform 4, signing-test 4, signering-brukerstyrt 2.

Hand-written C# per test app (lines outside `models/`): frontend-test 1,924, multiple-datamodels-test 457,
component-library 408, process-transition-test 405, subform-test 344, payment-test 314, signering-brukerstyrt
296, service-task 274, anonymous-stateless-app 265, stateless-app 182, expression-validation-test 121,
signing-test 100, navigation-test-subform 63.

All model data types in the 13 test apps, and in both real apps, allow `application/xml` only. The .NET library
already stores form data as JSON when `application/json` is first in `allowedContentTypes`
(`src/App/backend/src/Altinn.App.Core/Helpers/Serialization/ModelSerializationService.cs`,
`altinn-studio-docs` `content/altinn-studio/v8/reference/data/persistence/_index.en.md`).

### The target: the frontend works and the platform is used correctly

With full parity off the table, the suite answers two questions and no more:

1. **Does the unchanged app frontend work against the Go runtime?** Covered by Cypress.
2. **Does the Go runtime use Storage, the PDP, Register, Profile, Events and the workflow engine correctly?**
   Cypress sees this only indirectly. It needs checks on the traffic between the app and localtest and on the
   state left in Storage.

Equality with .NET output is then a tool, useful where the reference is cheap to get, and not a requirement.

Which Cypress suites cover the minimum:

| Suite | Tests | What it proves | Needed for the minimum |
| ----- | ----- | -------------- | ---------------------- |
| frontend-test | 251 | Form rendering, data patching, validation, options, attachments, repeating groups, process steps, PDF, receipt | Yes. The core. It also holds .NET-specific logic that need not be ported one to one |
| component-library | 85 | Each component against a live backend | Yes |
| process-transition-test | 22 | Process transitions and gateways, hence the workflow engine | Yes |
| service-task | 5 | Service tasks through the workflow engine | Yes, if service tasks are in scope |
| multiple-datamodels-test | 10 | Several data models in one task | Yes |
| subform-test, navigation-test-subform | 21 | Subforms | Yes, if subforms are in scope |
| stateless-app, anonymous-stateless-app | 19 | Stateless and anonymous use | Yes, if stateless is in scope |
| expression-validation-test | 6 | Expression validation from the backend | Yes |
| payment-test | 5 | Payment task | Only if payment is in scope |
| signing-test, signering-brukerstyrt | 6 | Signing tasks | Only if signing is in scope |

The ten suites outside payment and signing hold 419 tests. Each suite maps to one feature area, so the decision "is X in scope"
turns directly into "is suite X run".

Which existing integration tests cover "platform used correctly"
(`src/App/backend/test/Altinn.App.Integration.Tests`): `Basic`, `WorkflowEngine`, `ProcessNextConcurrency`,
`InstanceDataMutator`, `PartyTypesAllowed` and `Prefill` exercise instantiation, data, process and the engine
through localtest. `CustomScopes` (most of the 243 snapshots) covers API scopes for service owners and system
users, which matters as soon as anything other than the frontend calls the app. `Signing` and `Telemetry` follow
their features. The harness is C#, but its scenarios and snapshots can be replayed from any language.

What no existing asset checks, and must be added for question 2:

- a recording of the app's calls to Storage, the PDP and the engine, with assertions on what must hold, such as
  "every data write during a transition comes from the workflow's save", "the instance is `idle` after the last
  step", "the PDP is asked before each protected action"
- the engine's callback contract from the engine's side: retries, deferrals and the 4xx meanings in the table
  above
- the state in Storage after a flow: process state, data elements and their content types, events

### Must behave identically, and deliberately different

"Identical" below means identical as the frontend or a platform service observes it, not identical to .NET in
every byte.

| Class | What | Who depends on it | How to test |
| ----- | ---- | ----------------- | ----------- |
| Identical | JSON request and response shapes of the endpoints the frontend calls: bootstrap, data read and patch, validation, options, process, texts, layouts, instances, parties | App frontend, preview | Cypress suites; OpenAPI shape check; differential replay |
| Identical | Expression evaluation, calculation and validation results | Frontend shows what the backend later enforces | Shared expression tests, with a Go runner |
| Identical | Calls to Storage, Authorization, Register, Profile, Events and the workflow engine: order, payloads, resulting instance and process state | Platform, service owners' systems that read instances | Differential test against localtest; compare the instance and data elements localtest holds afterwards |
| Identical | Authorization outcome for each request: status code for allowed, forbidden and unauthenticated, scopes | Platform security | The CustomScopes snapshots (most of the 243), replayed |
| Identical | Metadata endpoints that localtest and the platform read: application metadata, policy, texts | Localtest, Storage, Authorization | Byte or JSON comparison |
| Identical | Health path, port, shutdown, labels, runtime directory | Chart, renderer | `charts/app/test` with the Go image |
| Different by decision | No `application/xml` or `text/xml` for form data on the data endpoints. 35 of 67 paths in the OpenAPI snapshot mention XML, most of them through ASP.NET's default formatters | Service owners' and end-user systems that send or fetch XML | Assert the Go behaviour explicitly: `415` or `406`, not silence |
| Different by decision | Form data stored as `application/json` in Storage | Service owners who fetch from Storage; eFormidling and Fiks Arkiv payloads | Compare with the .NET app configured for JSON storage, where it is identical |
| Different by decision | No typed model: property order, defaults of non-nullable value types (`0`, `false`) and null handling may differ. The calculation tests already separate `expects` from `expectsBackend` for this reason | Stored data and anything that reads it | Per-test expectation, see below |
| Different, unavoidable | Response headers (`Server`), error message texts, problem-details wording, trace output | Nobody should | Normalise away in the differ |
| To decide | `/api/xsdschema/{id}`, `altinnNugetVersion`, Swagger UI, custom controllers, operation and metric names | Tools, dashboards | List each in the deviation register |

Policy (`policy.xml`) and process (`process.bpmn`) are XML configuration and stay. "JSON only" is about form
data.

### Expressing intended deviations in a conformance suite

The repository already has the pattern: a shared test carries `disabledBackend: true` and a `comment`, or a
separate `expectsBackend`, and the README requires the marker to be removed when both sides agree
(`src/common/expression-tests/README.md`). The same idea extends to three runtimes:

- **A deviation register**, one file in the conformance suite, with one entry per intended difference: an id,
  the scope (endpoint, test file or assertion), what .NET does, what Go does, why, and a link to the decision.
  A test may be skipped or have a different expectation for Go only by naming an entry. A Go skip without an
  entry fails the run, and so does an entry that no test uses.
- **Per-runtime expectations in shared JSON tests**: add `disabledGo` and `expectsGo` beside the existing
  fields, each requiring a deviation id.
- **Cypress**: a `runtime` value in `--env`, and a helper that skips or branches by deviation id, so that
  `grep` over the suite lists every difference.
- **Differential diffing**: normalisers for the "unavoidable" class are global; anything else that differs must
  match a rule from the register, such as "the data element's `contentType` is `application/json` where the
  reference has `application/xml`".
- **Make the reference agree where possible**: run the .NET reference app with JSON storage, so that the storage
  format is an identical behaviour and not a deviation. The register then holds only what .NET cannot be
  configured to match.

### Proposed conformance strategy

The order follows the smaller goal: prove the frontend and the platform contracts, and use .NET as a reference
only where that is cheaper than writing an assertion.

1. **Shared expression tests first.** Write a Go runner for `src/common/expression-tests`. It needs no app, no
   platform and no Designer, gives 824 files of pass/fail, and tests the part where frontend and backend must
   agree exactly.
2. **OpenAPI shape check.** Run a v9-template app on the Go runtime and validate every response against the
   OpenAPI snapshot, as preview's tests do (`.github/workflows/core-preview-build-test.yaml`).
3. **Switch one small test app to JSON storage on .NET and run its Cypress tests.** This shows what breaks from
   the storage change alone, before any Go code is involved. No test app covers JSON storage today.
4. **Port test apps to Go in order of size and run the unchanged Cypress suites.** Start with
   navigation-test-subform (63 lines of logic, 4 tests) or signing-test, then component-library (408 lines,
   85 tests, widest component coverage per line). frontend-test is the goal: 251 tests, 1,924 lines of logic
   in 30 files, six data models. CI already runs the suite against localtest with apps started by studioctl
   (`.github/workflows/app-frontend-cypress.yml`), so the Go apps fit the same workflow once `studioctl run`
   can start them.
5. **Differential replay.** Record the requests that Cypress and the integration tests send, replay them against
   the .NET app and the Go app, each with its own fresh localtest, and diff the responses and the state localtest
   ends with. The 243 existing snapshots show the request and response format and the scrubbers needed
   (`<instanceGuid>`, `<date>`, `<localtestPort>`).
6. **Platform-facing check.** Put a recording proxy between the app and localtest and compare the calls the two
   runtimes make to Storage, Authorization and the workflow engine. This is the "what the platform needs" half,
   which Cypress does not see.
7. **Deploy check.** Run `charts/app/test` and its e2e tests in a Kind cluster (`src/Runtime/devenv`) with the Go
   image under the v9 security context.

8. **Workflow engine contract.** Check the Go models against `wire-contract.verified.json`, and run the
   `WorkflowEngine` and `ProcessNextConcurrency` scenarios against the Go app with the real engine image that
   `studioctl env up` starts.

Limits of this strategy: the Cypress suites test what the frontend exercises. Service-owner API use, eFormidling,
Fiks Arkiv, payment and signing integrations with real counterparts are covered thinly or by .NET unit tests
only. Under the smaller goal that is acceptable only if those features are declared out of scope for Go apps,
which makes the deviation register the place where the scope is written down.

## 6. Operations

| Area | Expectation today | Source | For Go |
| ---- | ----------------- | ------ | ------ |
| Telemetry transport, v9 | OTLP/gRPC to the router collector, metrics every 15 s, cumulative temporality | `docs/observability.md`, `9.json` | The Go setup in `src/common/go/telemetry` already does this for our Go services |
| Telemetry destination | App telemetry belongs to the service owner and goes to their Application Insights | `docs/observability.md` | Same pipeline |
| Telemetry, v8 setup | Application Insights connection through environment variables, `AppSettings__AppInsightsRoleName` | `deploy-app.yaml` | Avoid; use the v9 setup |
| Resource attributes | `service.name` = app, `service.version` = app version, `k8s.pod.uid`, `altinn.service_owner`, `altinn.app`, `altinn.app_runtime.version`; `service.instance.id` per process; gauge `altinn.workload.start_time` | `charts/app/templates/deployment.yaml`, `docs/observability.md` | Set by the chart or the shared Go setup |
| Metric names dashboards use | `altinn_app_lib_instances_created`, `_instances_completed`, `_processes_started`, `_processes_ended` | `infra/runtime/grafana-manifests/dashboards/altinn-apps.yaml`, `src/Runtime/gateway/src/Altinn.Studio.Gateway.Api/Clients/MetricsClient/AzureMonitorClient.cs` | Emit the same names, or change dashboards and gateway |
| Operation names alerts use | `POST {org}/{app}/instances`, `POST {org}/{app}/instances/create`, `PUT {org}/{app}/instances/{instanceOwnerPartyId:int}/{instanceGuid:guid}/process/next`, with and without a leading slash, plus Application Insights SDK forms | `infra/runtime/grafana-manifests/alert-rules/altinn-apps.yaml`, gateway `AzureMonitorClient.cs` | The `:int` and `:guid` parts are ASP.NET route constraints. A Go router names routes differently, so the alerts "failing process/next" and "failing instantiations", and Designer's app metrics, would be silent for Go apps unless names are matched or queries extended |
| Role name | `cloud_RoleName` / `AppRoleName` = app name | same | From `service.name` |
| Logs | Through OTLP; the pipeline drops logs below WARN; one ERROR record per failed unit of work, in the span's context | `docs/observability.md` | Follow the standard |
| Probes | `/health`, left out of traces and request metrics | `WebApplicationBuilderExtensions.cs`, `HealthTelemetryFilter.cs` | Same |
| Shutdown | Pod grace period 30 s, Linkerd waits 5 s before exit and keeps 5 s; the library sets a 20 s application shutdown timeout | `charts/app`, `Altinn.App.Api/Extensions/ServiceCollectionExtensions.cs` | Handle SIGTERM, drain within 20 s |
| Scaling | 2–6 replicas, 75 % CPU, requests 50m/256Mi; per app and environment in `deployment/app.yaml` | `charts/app/values.yaml` | Lower memory requests are possible if measured |
| Scale to zero | The operator's `inactivityscaler` and Designer's `AppInactivityUndeployService` | `src/Runtime/operator/internal/controller/inactivityscaler` | Fast start makes this more attractive; not examined in detail |
| Security posture | Non-root, read-only root file system, no capabilities, no privilege escalation, default seccomp, no Kubernetes API token | `charts/app/README.md` | A static Go binary meets it easily. The uid is fixed at 1654, Microsoft's `app` user |
| Data protection keys | `/mnt/keys` PVC shared by replicas, for ASP.NET Data Protection (cookies, antiforgery) | chart, `9.json` | The Go runtime needs an equivalent that replicas share. Mixed .NET and Go replicas cannot read each other's protected values |
| Secrets | JSON files in the runtime directory; Key Vault secrets synced by the operator | chart, operator | Read the files |

I found no document that lists security requirements for apps as such, beyond the chart's README and the
contract.

## 7. Strategic alternatives

Plausible motivations, not ranked: (M1) memory and CPU per app across more than 100 clusters, (M2) image size
and start-up time, including scale to zero, (M3) build time in the pipeline, (M4) app developers who prefer or
only know Go, or want freedom of language, (M5) one language across runtime services and apps, (M6) fewer
breaking upgrades than the yearly .NET cadence, (M7) a simpler, smaller runtime by dropping legacy (XML, typed
models), (M8) apps without custom code that need no compiler at all, (M9) supply-chain and attack surface.

The table judges each alternative against the reduced goal: same frontend, same backend services, no promise
of .NET feature parity, JSON only, dynamic model.

| Alternative | Pros | Cons | Addresses |
| ----------- | ---- | ---- | --------- |
| (a) Full native Go runtime, logic written in Go | Best resource figures; static binary fits the v9 security context; chance to drop legacy; deploy path is ready (custom app on runtime version 9) | Even the reduced scope needs the frontend-facing API, expressions, validation, process and gateways, the workflow engine's app side and the platform clients; signing, payment, eFormidling and Fiks can be left out, but then apps that need them stay on .NET; local tooling, Designer, Assistant, docs and upgrade tools all need a Go branch; existing apps and service owners' shared NuGet packages do not move | M1, M2, M3, M4 (Go only), M5, M6, M7, M9 |
| (b) Language-neutral runtime process, custom logic out of process (HTTP/gRPC hooks or WASM) | One runtime to maintain per platform version; logic in any language; the workflow engine already calls back into apps over HTTP, so the pattern exists; no-code apps fall out for free | The hook interface becomes a public API that is hard to change; today's logic interfaces get the whole typed model and services in process, which hooks cannot offer cheaply; two processes per pod or a sidecar raises M1 again unless the runtime is small; WASM tooling for .NET guests is heavy; latency on each data patch | M4 (any language), M6, M8; M1 and M2 only if the runtime itself is rewritten |
| (c) Go runtime for config-only apps first | Closest to the reduced goal, which is nearly this plus a way to add logic; small, testable scope; no SDK for app developers to design yet; the frontend-facing contract and expression tests define it; could be one shared binary or image for all such apps, so no build per app; a real step toward (a) or (b) | Unknown share of apps qualify, since both sampled apps have custom C#; a "config-only" app that later needs code must move to .NET or wait for hooks; still two runtimes | M1, M2, M3, M8, partly M7 |
| (d) Status quo plus NativeAOT, trimming, chiseled images | No second runtime; one team skill; `charts/app/test/dotnet-app/chiseled.Dockerfile` shows chiseled images are already being tried; the ADR measured 44 MB and 11 Mi for a minimal AOT service against 8 MB and 2 Mi for Go | Altinn.App uses reflection, MVC controllers, XML serialisers and service owners' own packages, all hard for AOT; apps are compiled by service owners, so every app must be AOT-clean; the gains for a real app are unmeasured; does nothing for the wish to shed XML and typed models | M1, M2 partly, M9 partly |

How the reduced goal shifts the comparison:

- (a) and (c) move closer together. With no parity promise, (a) can start as (c) and add a Go logic API later.
  The open design choice is whether that logic API is in-process Go (a) or hooks (b).
- (b) loses some of its appeal as a way to avoid a rewrite, since a smaller rewrite is now accepted, but keeps
  its appeal for language freedom.
- (d) is the only alternative that keeps one runtime. It serves M1 and M2 and none of the others.
- The dependency on the workflow engine is the same for every alternative that targets v9 behaviour.

Ongoing cost of two runtimes, for (a) and (c) and for (b) if the .NET library stays. The reduced goal lowers
the first item and raises the importance of the second:

- a feature gap that is intended, and therefore permanent: someone must decide for each new .NET feature whether
  Go gets it, and service owners must be able to find out before they choose a runtime
- the contracts with the frontend, Storage and the workflow engine now have two consumers. A change to the
  bootstrap response, the wire contract or Storage's checks must land in both runtimes before the frontend or
  the engine that needs it is released. Today the frontend and the .NET library ship as one package

- every in-scope feature, bug fix and security fix twice
- version skew: the frontend is released with the .NET package today; a third artefact must be kept in step, and
  `app-contract.json` needs a second library version range
- two sets of documentation, templates, Assistant skills, upgrade tools and local tooling paths
- support must ask "which runtime" first; dashboards, alerts and Designer's metrics must cover both
- parity tests become a permanent CI cost, and the deviation register must be owned
- service owners with both kinds of app carry two skill sets; shared code such as `StatisticsNorway.Altinn3.App.*`
  packages has no Go counterpart

## 8. Risks and open questions for the decision maker

### JSON-only form data

- **Service owners who fetch data from Storage.** Form data elements are stored with the content type the app
  chose, and the docs say XML is "most common so far"
  (`altinn-studio-docs` `content/api/guides/endusersystems/submitdata/_index.en.md`). A service owner whose
  back-office system downloads the XML and validates it against the XSD gets JSON from a Go app instead. That is
  a change to their integration, not only to the app. Who tells them, and is there a transition offer, such as a
  conversion endpoint outside the app?
- **End-user systems that submit XML** to the app's data endpoints would get an error. Is that acceptable for
  every service, or only for new ones?
- **eFormidling and Fiks Arkiv** examples in the docs build XML payloads from the model
  (`content/altinn-studio/v9/receive-data/eFormidling/_index.en.md`). Receivers may require XML by agreement.
- **Migrating an existing .NET app with stored XML instances.** The docs state that existing data elements are
  not converted and that `application/xml` must stay in `allowedContentTypes`. A Go app that replaces a .NET app
  under the same app id meets active instances whose form data is XML. The options are to drain all active
  instances first, to deploy the Go app under a new app id and run both, to convert stored data once, or to give
  the Go runtime a read-only XML reader driven by the XSD. Each has a cost; the last one keeps part of what was
  to be dropped. Conversion also touches data elements that are locked or signed.
- **Archived instances** stay XML in Storage for as long as they are kept. Anything that reads old and new
  instances of one app must handle both formats.
- **The XSD** is still generated by Designer. Should a Go app keep it in the repository and serve it?

### Other risks

- The ADR `docs/adr/2025-10-17-using-go.md` places app backend libraries in .NET. It is only "Proposed", but a
  Go app runtime contradicts its heuristic and needs its own decision record.
- The `CustomApp` deploy path looks untested in production. The first Go app would also be the first custom app.
- Without typed models, Go app developers write logic against a dynamic document. That is a different developer
  experience from the one the docs and the Assistant teach.
- Metric and operation names: if not matched, Go apps are invisible to existing alerts.
- `classRef` and `altinnNugetVersion` are read by the frontend, preview and admin views. What a Go app puts there
  must be decided once.
- The frontend is distributed inside a NuGet package. A Go runtime needs another distribution and a rule for
  compatible versions.
- Service owners' own NuGet packages and custom controllers (seen in `ra0419-02`) have no migration path.

### Open questions

1. Which motivation carries the decision? The alternatives differ mostly in which of M1–M9 they serve.
2. Who writes Go apps: service owners, or only Digdir for a no-code runtime? This decides whether a public Go
   SDK with stability promises is needed.
3. How many of the roughly 1,250 deployed apps (the count in `AppDescription.cs`) have no custom C# beyond the
   template? That number sizes alternative (c). It is not in the repository.
4. Is a Go app a new kind in the contract (its own library version range and label), or a `CustomApp`?
5. Must Designer's editors work for Go apps in the first phase, or only release and deploy?
6. Will Go apps and .NET apps of one service owner share dashboards and alerts, so that names must match?
7. Is replacing a running .NET app in place a goal, or are Go apps always new services?
8. Which features are explicitly out for Go, beyond XML and typed models? Each needs a line in the deviation
   register before work starts.
9. Who owns the conformance suite and the register, and does a failing Go parity run block a .NET release?
10. What is the policy when .NET gets a feature first: a deadline for Go, or permanent divergence?

## Not verified

- I did not build or run anything: no app, no studioctl, no Cypress, no chart test. All behaviour is from
  reading source.
- Whether any custom app (an app without `Altinn.App`) is deployed anywhere. I only saw tests.
- Whether `studioctl run --mode container` works with a non-.NET Dockerfile. The code path that uses the app's
  own Dockerfile (`appDockerfileWithConfigCopy`) was not read in full.
- How Designer's frontend behaves on a 404 from `app-version`. I counted the callers and did not read them.
- Whether localtest's prefill upload and the receipt and PDF paths work with JSON form data.
- Whether signing or data-element locking makes a one-off XML-to-JSON conversion of stored data impossible. It
  is a question for the Storage and signing research, raised here as a risk only.
- The Azure DevOps build definitions themselves (ids, agent images, service connections) live outside the
  repository. I read only the YAML in `src/App/azure-pipelines`.
- `Altinn/altinn-studio-charts`, `als/actions`, `altinn-dashboards-grafana` and `altinn-studio-infra` were not
  opened. For the chart I relied on `charts/app` and the statement in `docs/repositories.md`.
- Six `gh search issues` queries in `Altinn/altinn-studio` and `Altinn/app-lib-dotnet` for Go, other languages,
  WASM and NativeAOT returned no results. I did not search discussions or other repositories, so earlier
  discussion of the topic may exist.
- The line counts and test counts are from `wc` and `grep` (`it(` blocks, `[Fact]`/`[Theory]` attributes) and
  can be off by a few. "Hand-written logic" is all C# outside `models/`, which includes `Program.cs`.
- The size estimates in section 3 are judgements, not measurements.
- Resource use of a real Altinn app on .NET, with or without NativeAOT, against a Go equivalent. The only
  numbers in the repository are the ADR's "hello world" figures.
- The share of deployed apps with JSON storage, and the share with no custom code.
