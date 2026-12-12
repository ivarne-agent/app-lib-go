# M3 WP3: Storage additions, service owner token, PDF client

Written 2026-12-12 for [design/process.md](../design/process.md) section 8, WP3. Claims are marked **[capture]**
(replayed from `docs/m3-reference`), **[run]** (against the localtest-v2 stack at `http://local.altinn.cloud:8000`,
Storage image `localtest-storage:sha-ed6d018`), **[code]** or **[not verified]**.

## 1. Exported API as built

As designed, with these additions (nothing designed was changed or left out):

```go
package storage

type Versions struct{ Instance, ProcessState int }
type Mutation, CreateDataElement, UpdateDataElement, DeleteDataElement, DeleteInstance, MutationPart,
     MutationOptions, MutationResult // field for field as designed

// API gains:
GetInstanceVersioned(ctx, instanceID string) (*instance.Instance, Versions, error) // error when the headers are missing
Mutate(ctx, instanceID string, m Mutation, parts []MutationPart, o MutationOptions) (*MutationResult, error)
ProcessHistory(ctx, instanceID string) (json.RawMessage, error)

func ProblemType(err error) string
// added:
func ErrorVersions(err error) (Versions, bool)            // the Instance-Version/Process-State-Version headers of a 412
func CheckMutation(o MutationOptions, parts []MutationPart) error // what Mutate refuses before sending; the fake uses it
const HeaderInstanceVersion, HeaderProcessStateVersion, HeaderIfInstanceVersionMatch,
      HeaderIfProcessStateVersionMatch, HeaderIdempotencyKey
const ProblemProcessStatusConflict, ProblemTaskBindingConflict, ProblemInstanceVersionMismatch,
      ProblemProcessStateVersionMismatch, ProblemMalformedVersion, ProblemAuthorizationUnavailable
```

`Mutate` details: JSON body `application/json; charset=utf-8` (as .NET), or multipart with the first part
`form-data; name="mutation"` (`application/json; charset=utf-8`) and each `MutationPart` with its content type and, when
it has a file name, `filename="<ASCII, others as _>"; filename*=utf-8''<RFC 5987>` (as .NET's
`MultipartFormDataContent`). Events in `m.ProcessState.Events` get `instanceId` (as `UpdateProcessAndEvents` does; the
caller's slice is not changed). `NoRetry`. `IdempotencyKey` must be a GUID and needs `IfInstanceVersion` (Storage
answers 400 otherwise, so the client refuses first). `MutationResult.Versions` is zero if Storage sent no headers.

```go
package storagetest

func (f *Fake) GetInstanceVersioned / Mutate / ProcessHistory  // storage.API
func (f *Fake) Events(id string) []instance.InstanceEvent     // added: the events kept, for assertions
type MutationContractConfig struct{ Org, App, PartyID, TaskID, PDFDataType string } // added
func ContractMutations(t, ctx, api storage.API, cfg MutationContractConfig)          // added, see 3
```

```go
package orgtoken

type Source interface{ Token(ctx context.Context) (string, error) }
func NewLocaltest(platformBase, org string, scopes []string, http ...httpx.Option) (Source, error) // scopes nil = DefaultScopes
var DefaultScopes []string
const RefreshBefore = 60 * time.Second // added
```

```go
package pdf

type Cookie struct{ Name, Value, Domain, SameSite string } // JSON name, value, domain, sameSite
type Request struct {
	URL                  string   `json:"url"`
	Options              Options  `json:"options"`
	SetJavaScriptEnabled bool     `json:"setJavaScriptEnabled"`
	WaitFor              any      `json:"waitFor"` // selector string or milliseconds
	Cookies              []Cookie `json:"cookies"`
}
type Options struct{ DisplayHeaderFooter bool; HeaderTemplate, FooterTemplate string; PrintBackground bool; Format string; Margin Margin }
type Margin struct{ Top, Left, Bottom, Right string }
func NewRequest(pageURL string, cookies []Cookie) Request // .NET defaults; empty cookie Domain = page host, SameSite = "Lax"
func RuntimeCookie(token string) Cookie                    // added: AltinnStudioRuntime
const RuntimeCookieName, WaitForSelector                   // added
type Client struct{ /* unexported */ }
func New(endpoint string, http ...httpx.Option) (*Client, error) // full URL; its last path segment is the request path
func (c *Client) Generate(ctx context.Context, r Request) ([]byte, error) // not retried; empty 2xx body is an error
```

`orgtoken`: one fetch at a time per `Source` (callers wait on it; a caller whose context ends returns `ctx.Err()`
while the fetch goes on for the others, `context.WithoutCancel`); a failed fetch is not cached; response body bounded
to 64 KiB; `exp` read from the JWT payload without checking the signature (the token is passed on, not trusted); no
error contains the response body of a 2xx. One `Source` per (org, scopes): the cache key is the source.

## 2. What is verified

| What | Against | How |
| --- | --- | --- |
| `Mutate` request: path, `If-Instance-Version-Match`, `If-Process-State-Version-Match`, `Idempotency-Key`, content type, the mutation JSON (compared after dropping null, `[]`, `{}` and `addCompleteConfirmation:false`, which .NET writes and Go omits), multipart part names, content types, file names and bytes; result versions from headers, `createdDataElementIds` | **[capture]** A-12 seq 609 (acquire), 614 (commit with two events), 622 (PDF, multipart), 631 (release) | `storage/mutation_test.go` `TestMutateReplaysCapturedSaves`, testdata cut from `raw/proxy-logs.jsonl.gz` into `storage/testdata/m3-capture/` |
| `GetInstanceVersioned` versions 9/4 | **[capture]** seq 599 | `TestGetInstanceVersionedReadsCapturedHeaders` |
| `ProcessHistory` passes the body on | **[capture]** seq 768 | `TestProcessHistoryPassesCapturedBodyOn` |
| `GetTestOrgToken` query (org, authenticationLevel, scopes), no auth header, exp of the captured token | **[capture]** seq 608 | `orgtoken_test.go` `TestRequestMatchesCapture` |
| PDF request body equal to the captured one minus the trace cookie, `Content-Type: application/json; charset=utf-8`, no `Authorization` | **[capture]** seq 619 | `pdf_test.go` `TestGenerateMatchesCapture` |
| The mutation contract: acquire idle→processing with both fences and a key (versions +1/+1), replay (`replayed: true`, same versions), stale instance version (412 `instance_version_mismatch`, headers = current), stale process version (412 `process_state_version_mismatch`), expected idle while processing (409 `process_status_conflict`), PUT presentationtexts while processing (409), PUT datavalues while processing (200, no version moves), create without its part (400), multipart PDF create with `generatedFromTask` (reference `GeneratedFrom`/`Task`, +1/+0) and its replay (same created id, one element), content readable, commit to the end event with events (archived, `archived` set), release, versions read back, history lists the events | **[run]** real Storage with the token from `orgtoken.NewLocaltest`, and the fake | `storagetest.ContractMutations` from `TestIntegrationMutationContract` and `TestFakeSatisfiesMutationContract` |
| Versions start 1/1; POST data moves the instance version only; a user's data-only multipart update with `expectedCurrentBlobVersion` and a key replays; the same update unkeyed is a 412 with a plain-text body, no problem type, with version headers; `process/history` | **[run]** | `TestIntegrationVersionsAndUserDataMutationReplay` |
| Localtest org token: `urn:altinn:org` ttd, orgNumber 991825827, `maskinporten`, `scope` = `DefaultScopes` (so `+` for space in the query works), ~30 min, second call cached; accepted by Storage (all of the contract runs on it) | **[run]** | `orgtoken/integration_test.go`, storage integration |
| PDF emulator: 602 bytes, `%PDF`, identical to `localtest/Emulation/Pdf/minimal.pdf` (md5 69a30df4…) | **[run]** | `pdf/integration_test.go` |
| Fake refusals one by one (no op, processState with data op, create without part / without contentPartName, unexpected part, element twice, update without change, unknown element 404, soft or combined deleteInstance, event without user, stale versions, status conflict, unfenced write while processing, stale blob version, key from another instance 409) and that a refused mutation changes nothing; replay rules (body not compared, 412 once the instance moved past the produced version or for another `IfInstanceVersion`); effects (content and references of updates, data values, complete confirmation, archive, events, history, terminal hard delete); `RequireToken`, `Fail`, `Record` | the fake | `storagetest/mutation_test.go` |
| Single-flight (20 callers, 1 request, a cancelled caller does not cancel the fetch), refresh 60 s before exp, failure not cached, no body in errors, size bound | `httptest` | `orgtoken_test.go` |

Run: `go test -race ./internal/platform/...` and, with the stack up, `go test -tags integration ./internal/platform/storage/ ./internal/platform/orgtoken/ ./internal/platform/pdf/`.
The integration tests hard delete what they create (Storage keeps hard deleted rows visible to the org, M1 notes 4).

## 3. Deviations from the design

1. **The stack's Storage is older than the `ST/` source.** The design reads `ST/` from altinn-studio `c2519eb667` and
   calls it "the Storage that the localtest stack runs". The image `localtest-storage:sha-ed6d018` is built from
   `ivarne-agent/localtest-research@ed6d0187` (label `org.opencontainers.image.revision`), which vendors
   `Altinn/altinn-storage@9e72a9f` (`localtest/components/storage/vendor/UPSTREAM.md` at that commit). Between that copy
   and `ST/`, the mutation controller differs only in two request checks: **`processState.state` together with data
   element operations** (400 in `ST/Controllers/InstanceMutationsController.cs:1723-1741`) and `substatus.label`. The
   running Storage **accepts** `processState` with a create [run]. The capture was made against this older Storage.
   The fake refuses the combination with 400 as the design and the task ask; `ContractMutations` does not assert it.
   Commands must not combine them anyway (the .NET source never does).
2. **PUT `datavalues` is not refused while processing**, and it moves no version: "Applies only the supplied keys,
   including while the process is processing, without advancing either storage version"
   (`ST/Controllers/InstancesController.cs:1073`; same in the running copy) [run]. Design 4.1 lists `datavalues` among
   the refused writes; `presentationtexts` is refused as listed [run]. The fake follows Storage: `UpdateDataValues`
   works while processing and counts no version; every other write outside `Mutate` (instance delete, `PUT process`,
   `instanceandevents`, `presentationtexts`, data create/replace/delete) answers 409 with Storage's plain-text body
   while the status is not idle, and moves the instance version (process writes also the process state version).
   A mutation's `dataValues` does move the instance version (`applyinstancemutation.sql`, any instance update).
3. The mutation contract is a separate `storagetest.ContractMutations`, not part of `Contract`: `Contract` also runs
   with an end user's token, and the process saves are the service owner's.
4. `orgtoken.NewLocaltest` sends `org`, `authenticationLevel=3`, `scopes` as the design and the `c2519eb667` source
   (`Features/Maskinporten/MaskinportenClient.cs:357-359`); preview.15 also sent `orgNumber=991825827` [capture]. Localtest gives ttd its
   number either way [run]. The scopes go out as `+`-separated (`url.Values`), .NET used `%20`; the token's `scope`
   claim is the same [run].
5. Not built because the design's `Mutation` has no field for it: `substatus`, `locked`, `metadata`,
   `userDefinedMetadata`, `tags` on creates and updates. They can be added as fields without changing callers.
6. The fake does not model authorization, application metadata (data types, content types, `taskIds` and the 409
   `task_binding_conflict`), data element locks, file scan, or the 412 titles' exact text. A hard deleted instance
   is gone from the fake (404) while Storage keeps serving it to the org with `isHardDeleted` (unchanged from M1).
   The fake's `IsRead` of created elements is always true (Storage: false when the org writes in its own instance).

## 4. Not verified

- A `Mutate` from Go with `deleteInstance` in the terminal release save against real Storage (fake only), and the
  `addCompleteConfirmation` path against real Storage (needs `complete`; fake only).
- `task_binding_conflict` and `authorization_unavailable` on the wire (no test provokes them; the constants are
  from the source).
- The PDF generator for real (pdf3 renders the page; the emulator ignores the request), and a timeout long enough for
  it: callers pass `httpx.WithTimeout`.
- The Maskinporten source of `orgtoken` (not built, M4).
- Concurrency of two real Storage writers racing for the same version (only sequential stale writes were run).

## 5. For docs/dotnet-oddities.md

1. **Storage URL-decodes a multipart part's file name.** `ST/Controllers/InstanceMutationsController.cs:1601`
   (running copy `:1634`) applies `HttpUtility.UrlDecode` to `ContentDispositionHeaderValue.GetFilename()`, which has
   already decoded `filename*`. A part named `a+b%41.pdf` without a `filename` in the JSON is stored as `a bA.pdf`
   [run, `TestIntegrationPartFileNameIsURLDecoded`]. Latent in .NET, whose saves also put the file name in the JSON
   create, which wins (`FirstNonEmpty`, `:1075`); the Go commands should do the same. Area: Storage.
2. **PUT `datavalues` bypasses the processing lock and the versions**, while every other single-purpose write is
   refused during `processing` and a mutation's `dataValues` moves the instance version
   (`ST/Controllers/InstancesController.cs:1073`, documented there; [run]). A data value written by another caller
   during a transition is therefore invisible to the version fences. Go mirrors it in the fake. Area: Storage.
3. **A mutation's instance events may leave out `instanceId`; `PUT process/instanceandevents` requires it.**
   `ST/Controllers/InstanceMutationsController.cs:395-401` checks it only when present;
   `ST/Controllers/ProcessController.cs:334-337` answers 400 "Missing instance ID in InstanceEvent". The Go client sets
   it on both paths. Area: Storage.
