# M3 WP6, configuration part: notes

Scope: `examples/form-app/App/**` and `scripts/run-example.sh` (design/process.md section 8, WP6 item 1).

## Comparison with `docs/m3-reference/config/`

| File | Result | What differs and why |
| --- | --- | --- |
| `config/process/process.bpmn` | copied from the reference | Reference process (Task_1, Gateway_1, Task_2, Gateway_2, Task_Pdf, EndEvent_1). Differs from the old example in the process/definitions ids, no BPMN DI section (the reference has none). Task_1 is unchanged. |
| `config/authorization/policy.xml` | example file plus the reference's two `confirm`/`reject` AllOf blocks in the end user rule | Kept the example's Norwegian rule descriptions and the org minimum authentication level 3 (reference: 2; localtest's org token is level 3, so both pass). Org rule (read, write, instantiate, complete) was already identical. |
| `config/applicationmetadata.json` | `ref-data-as-pdf` data type added (verbatim) | `id` (`ttd/go-form-app`) and `title` stay the example's. `skjema` is identical (`taskIds: [Task_1]`, autoCreate). |
| `config/texts/resource.{nb,en}.json` | the five keys `pdf.filename`, `task2.title`, `task2.body`, `task2.confirm`, `task2.reject` added | Same values as the reference. `appName` stays "Go skjemaapp"/"Go form app". The example keeps its compact one-line-per-key format. |
| `ui/Task_2/Settings.json`, `ui/Task_2/layouts/Bekreft.json` | copied verbatim | Only in the reference (`defaultDataType: skjema`, `Heading`, `Paragraph`, two `ActionButton`s). |
| `ui/Task_1/**`, `ui/footer.json`, `models/skjema.{schema,validation,calculation}.json` | identical to the reference | nothing to change. (The reference's `skjema.cs` is a .NET-only class, not needed.) |
| PDF layout/settings | none added | The PDF task uses `autoPdfTaskIds [Task_1]` with no `ui/Task_Pdf`; the reference has no PDF layout either (the PDF is rendered by the emulated generator in localtest). |

The Go hooks in `main.go`, `wwwroot/testData.json` and the example-only fields in the schema/layout/texts are untouched.

## `scripts/run-example.sh`

Added, before `APP_FRONTEND_DIST`:
- `scripts/.run/secrets/app-codes.json` is written at each start with the localtest code (design 2.6; same content as studioctl).
- `RUNTIME_APP_SECRETS_DIR`, `RUNTIME_APP_SECRETS_APPCODES_FILENAME=app-codes.json`, `AppSettings__RuntimeSecretsDirectory` (as in `run-dotnet-reference.sh`).
- `AccessTokenSettings__AccessTokenSigningCertificateFullPath/KeysFolder/CertificateFileName`, only when `localtest-accesstoken.pfx` exists (`LOCALTEST_CERT` overrides the path). The reference run sets them; the design lets the Go app mint the platform access token.
- Already present and unchanged: `PlatformSettings__ApiPdf2Endpoint`, `GeneralSettings__ExternalAppBaseUrl`, `PlatformSettings__ApiWorkflowEngineEndpoint`, `ApiStorageEndpoint` + `GeneralSettings__HostName` (the base for `GetTestOrgToken`). No service owner token variable exists; it is fetched from the front door.
- Not done: `AppSettings__AppFrontendAssetBaseUrl` (reference-only, for its CORS frontend server; the Go app serves the bundle itself).

## Other

- `internal/api/fixture_app_test.go`: allow-list extended with `process.bpmn`, `policy.xml`, `applicationmetadata.json` (the fixture keeps the single-task app of the M1/M2 captures).
- Smoke scripts needed no change. Results: `go build/vet ./examples/...` ok; `run-example.sh` registered with 200; smoke-m0, m1, m2 all PASS.

## Unclear in the design

- Section 8 says "Copy ... the policy" but the reference policy has English descriptions and org auth level 2; I merged instead of copying (see above). Say if an exact copy is wanted.
- Section 2.6 says the app codes file is in `scripts/.run/secrets/`, but doesn't say who rewrites it when a code rotates; the script rewrites it on every start.
- It is unspecified whether the Go app needs `AccessTokenSettings__*` (design: "Go mints it"); the runbook says to add them "when the Go app calls Storage".
- The design says nothing on a PDF layout; the example has none, which matches the reference.
