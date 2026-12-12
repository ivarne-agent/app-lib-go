# Review: M3 platform packages

Reviewed 2026-12-12 at `029372d`: `internal/workflow`, `internal/platform/workflowengine`, `internal/platform/storage`
(M3 additions) and `storagetest`, `internal/platform/orgtoken`, `internal/platform/pdf`, `internal/process`,
`internal/appfiles/bpmn.go`. Known deviations in `docs/m3-wp1-notes.md`, `m3-wp2-notes.md` and `m3-wp3-notes.md` are
not repeated. Every finding below was reproduced with a throwaway test, which was then deleted. The integration
checks ran against the localtest stack's Storage (`localtest-storage:sha-ed6d018`, source
`localtest-research@ed6d0187`) and hard-deleted what they created. Nothing was fixed.

## Confirmed findings

| Id | Severity | Where | What happens | How verified | Suggested fix |
| --- | --- | --- | --- | --- | --- |
| PP-1 | medium | `internal/platform/storage/storagetest/mutation.go:489-517` | The fake accepts a mutation whose `processState.events` holds a `process_StartTask` (or `process_EndTask`/`process_EndEvent`) without `processInfo`, and its `ProcessHistory` then answers 200. Real Storage stores the same events, and from then on `GET process/history` for that instance answers 500 `NullReferenceException` (`ProcessHelper.cs:54`), permanently. A Go command that forgets `ProcessInfo` passes every fake-backed test and breaks history in production. | Throwaway integration test: the same two saves (`process_StartEvent` with `processInfo`, then `process_StartTask` without) gave a real 500 and a fake 200. | Have `checkMutationRequest` (or the fake) refuse task and end events without `processInfo` (and `currentTask` where Storage dereferences it), or make the fake's `ProcessHistory` fail where Storage does. |
| PP-2 | low | `internal/platform/storage/mutation.go:251-252`, `quote` at `:275` | A part's `ContentType` and `Name` go into the part headers unchecked. `ContentType: "application/pdf\r\nX-Injected: yes"` gives the part a real `X-Injected` header (Go's multipart reader parses it as one). A name with CR/LF injects the same way, because `quote` escapes only `"` and `\`. File names are safe (`asciiOnly` maps control bytes to `_`; `filename*` percent-encodes). Today the content types come from app code and the names are generated (`create-N`, `update-…`), so this is defence in depth. | Throwaway test: built a multipart body and read it back with `mime/multipart`; the injected header was present. | In `CheckMutation`, refuse CR, LF and NUL in `ContentType` (or require `mime.ParseMediaType` to succeed), and limit part names to RFC 7230 token characters. |
| PP-3 | low | `internal/platform/storage/mutation.go:268,276`; fake `storagetest/mutation.go` | A part name containing `"` or `\` is sent escaped (`name="a\"b"`). Storage only strips the outer quotes (`HeaderUtilities.RemoveQuotes`, `InstanceMutationsController.cs:1466`) and does not unescape, so it answers 400 `Unexpected multipart part 'a\"b'`. The fake accepts the part. | Throwaway integration test: real 400, fake 200. | Covered by PP-2's token-only rule for part names, applied in `CheckMutation` so the fake enforces it too. |
| PP-4 | low | `internal/platform/storage/mutation.go:270` | A 3000-character non-ASCII file name makes the part headers about 21 KB (ASCII fallback plus percent-encoded `filename*`). Storage answers 400 `Malformed multipart body: Multipart headers length limit 16384 exceeded`, which a callback turns into a permanent 422. The fake accepts it. | Throwaway integration test: real 400, fake 200. | Cap or truncate the file name in `CheckMutation` (for example to 1–2 KB of encoded header) so the client and the fake both enforce it. |
| PP-5 | low | `internal/platform/storage/mutation.go:81` (`refs,omitempty`); fake `storagetest/mutation.go:306,389` | `UpdateDataElement{DataElementID: d, Refs: []string{}}` goes out as `{"dataElementId":"…"}`, so a caller cannot clear `refs`. Real Storage answers 400 `No metadata or content changes…`. The fake answers 200 and stores `refs: []`. | Throwaway tests: the wire body showed no `refs`; integration gave real 400, fake 200. | Tell nil from empty (`*[]string` or a custom marshaller), or have the fake treat `len(Refs) == 0` as no refs, as the wire does. |
| PP-6 | low | `internal/platform/workflowengine/fake.go:67-111,199-224` | The engine fake validates nothing the engine refuses. It accepts an enqueue with an empty `context` (no org, app, `instanceOwnerPartyId`, `instanceGuid` or `callbackToken`), a workflow with no steps, a blank `operationId`, a step of command type `webhook` with no `commandKey`, and a `dependsOn` naming an unknown id. The engine answers 400 to all of these (`AppCommand.cs:54-82`, `ValidationUtils.cs:21-140`). `Resume` of an unknown or still active workflow and `Cancel` of an unknown or non-GUID id return nil, where the client gets 404 or 409. `ListWorkflows` ignores `Role`. The `internal/api` test driver posts callbacks with the context's token, which covers the token, but nothing else. | Throwaway test `TestZZFakeAcceptsWhatEngineRefuses`: every call succeeded. | Run the engine's enqueue checks in `Fake.Enqueue` (steps 1–50, non-blank `operationId` ≤ 100, type `app` with a `commandKey`, the context fields, `dependsOn` known or in the batch), and answer 404 and 409 from `Resume` and `Cancel` as the engine does. |
| PP-7 | low | `internal/workflow/state.go:48-69` (no bound) vs `:16` and `internal/api/callbacks.go:23` | `Seal` puts no size limit on the state, while `Open` takes at most 32 MiB and the callback route reads at most 33 MiB. Inside the callback body the envelope is JSON-escaped once more, and `json.Marshal` writes `<`, `>` and `&` as `<`. So 4.5 MB of form data made of `<` seals to 31.5 MB (accepted by `Open`) but arrives as a 40.5 MB callback body: 413, non-retryable, and the instance stays `processing`. The engine's Kestrel default (30,000,000 bytes; no override found in the engine source) refuses such an enqueue earlier, but a state that grows inside a chain (auto-created form data) is only refused at the next callback. Sizes are large, so this is an edge case. | Throwaway test `TestZZSealSize`: sealed 31,500,491 B, `Open` ok, callback body 40,500,632 B > 34,603,008 B. | Have `Seal` refuse a state whose envelope, escaped as a JSON string, exceeds one budget that is below both the route limit and the engine's request limit. The command then fails permanently, with a clear reason, before saving. |
| PP-8 | low | `internal/appfiles/bpmn.go:171-208` | The reader matches element and attribute names without namespaces, and `bpmnDefinitions` has no `XMLName`. Examples of what it reads:<br>• `<x:task id="XT"/>` (`xmlns:x="urn:other"`) as a task, and a foreign `x:sequenceFlow` as a flow.<br>• A foreign `x:process`: its tasks are merged in and its id replaces `Process.ID`.<br>• `<bpmn:task id="T1" x:id="T_shadow">` as `T_shadow`, and `x:targetRef` overrides `targetRef` (last one wins).<br>• A foreign `x:taskExtension/x:taskType` as the Altinn task type.<br>• `<foo><process>…` as a valid file.<br>.NET matches by namespace and requires `bpmn:definitions` as the root (`Internal/Process/Elements/Definitions.cs:9`), so Go and .NET can see different graphs in the same file. | Throwaway test `TestZZNamespaces` logged each case. | Put the BPMN namespace (`http://www.omg.org/spec/BPMN/20100524/MODEL`) and `http://altinn.no/process` in the tags. Accept only attributes with no namespace, and give `bpmnDefinitions` an `XMLName` in the BPMN namespace. |
| PP-9 | low | `internal/appfiles/bpmn.go:203-208,248-276` | A second `<bpmn:process>` (for example in a collaboration file) is merged into the first. With processes P1 and P2 the result was `ID="P2"`, `StartEvent="S1"`, tasks `[A B]`. `NewModel` accepts the mixed graph when the ids do not collide. | Throwaway test `TestZZDup`. | Decode `process` as a slice and refuse more than one. |
| PP-10 | low | `internal/appfiles/bpmn.go:245` | A duplicate attribute is accepted, and the last one wins: `<bpmn:startEvent id="S" id="S2"/>` gives `StartEvent="S2"`. The XML is not well-formed, and .NET's `XmlReader` refuses it, so the same app would not start under .NET. | Throwaway test `TestZZDup`. | Refuse duplicate attribute names when walking `StartElement.Attr`. |
| PP-11 | low | `internal/appfiles/bpmn.go:147-165`; used at `internal/process/model.go:136-151,258` and `navigate.go:94,98` | `FlowsFrom` and `Gateway` are linear scans, called per element at startup and per gateway visited on every `process/next`. That makes both quadratic in the size of the file. Timings for a chain of gateways (`NewModel` / `Next`): 2,000 gateways 29 ms / 14 ms; 8,000 gateways 0.56 s / 0.25 s; 32,000 gateways 7.5 s / 3.5 s. Only the app's own file can trigger this. | Throwaway test `TestZZLongChain` (timed without `-race`). | Build `flowsBySource` and `gatewaysByID` maps once in `parseProcess` or `NewModel`. |
| PP-12 | low | `internal/platform/storage/storagetest/mutation.go:182,189` | The fake stores the `created` slice in its replay record and also returns it to the caller. After `first.CreatedDataElementIDs[0] = "tampered"`, a replay returns `["tampered"]`. | Throwaway test `TestReviewFakeCreatedIDsAlias`. | Store `slices.Clone(created)` in the record. |
| PP-13 | low (latent) | `internal/process/transition.go:84-107` | `Stamp` writes through the shared `Events` slice and the `New.CurrentTask` pointer, so `cp := tr; cp.Stamp(...)` also stamps `tr`. Every event's `User` also shares the actor's `UserID` pointer and `Extra` map. No current caller is affected: the acquire payload is marshalled before stamping, and callbacks stamp a freshly decoded value. | Throwaway test `TestZZDeterminism` ("stamping a copy changed the original"). | Deep-copy `Events` and `New` at the start of `Stamp`, or document that it changes shared state. |

### Where the fake is stricter than Storage (misleading, hides nothing)

- **`expectedProcessStatus` is case-insensitive in Storage.** Real Storage accepted `"Idle"` (Newtonsoft `StringEnumConverter`); the fake answers 409. Design 4.2's "lowercase only" holds for what Storage stores, not for what it accepts.
- **A malformed `expectedCurrentBlobVersion` gets a different status.** Real Storage answers 400 `expectedCurrentBlobVersion must identify a blob version id`, and the fake answers 412. The fake's own blob ids (`"v1"`) are of a form Storage would reject. Both outcomes are permanent, so no command behaves differently.

## Checked and found sound

**`internal/workflow`**
- **Algorithm and header.** `alg` is pinned to exactly `HS256`; `typ`, if present, must be `JWT`; `crit` is refused.
- **What is parsed before the MAC.** Before the MAC is checked, only the header and claims are parsed, bounded to 8 KiB, and only `secret_id` is used: the same order as .NET (`WorkflowCallbackTokenValidator.cs:74-121`).
- **Key lookup and the MAC comparison.** The code is looked up by id. A code expired more than 5 minutes ago is refused (`now > ExpiresAt + 5 min`, as in .NET). The MAC is compared with `hmac.Equal`. Base64url is strict.
- **Lifetime.** `exp` is required, `nbf` is optional, and both get 5 minutes of skew, matching .NET's `TokenLifetimeValidator`. Overflow from extreme `exp` or `nbf` values fails closed, and only a signed token reaches that check.
- **Binding.** `jti` must equal the lower-cased route GUID, and the command must be in `commands` (ordinal), as .NET checks.
- **The state.** The state's HMAC is verified before the payload is parsed. The state is bound to `{party}/{guid}` (and, in the route, to the app). It is not bound to a command or step, as in .NET; a replayed old state fails at Storage's version fence.
- **Secrets in errors.** No error carries a code: JSON decode errors are replaced with a generic message.
- **Reload.** 8 goroutines minting and validating while the file was truncated and rewritten 400 times, cycling through a valid file, an empty file, partial JSON and a rotated file: no `-race` report. An empty or partial file is not taken, and the last good codes stay in use. Returned code lists are never mutated, only replaced.
- **Fuzzing.** `FuzzValidateToken` (617k executions) and `FuzzOpen` (695k executions), 45 s each, found nothing. `FuzzParseCodes` ran 45 s.

**`internal/platform/workflowengine`**
- **Retries.** Enqueue is retried on transport errors, 502, 503 and 504 with the same `Idempotency-Key`, which is safe because the engine joins the first attempt's workflows. `Resume` is `NoRetry`. `Cancel` is retried, and the engine answers 200 to a repeated cancel.
- **The namespace hook.** It runs on a fresh request per attempt, so `%2F` is never doubled. Org and app containing `/`, `%` or `\` are refused, and `.`/`..` segments are refused by httpx. `?`, `#` and spaces are escaped.
- **Response bounds.** Bodies are bounded at 16 MiB. `ListWorkflows` stops after 100 pages, requires GUID cursors (the engine's `Guid? NextCursor`, `CursorPaginatedResult.cs:12`) and refuses a repeated cursor.
- **The fake's fingerprint.** It matches the engine's `ComputeHash` field set: collection key, `ref`, `operationId`, the steps' `operationId`/`command`/`retryStrategy`, `startAt`, `dependsOn`, `links`, `dependsOnHeads`, `isHead` and `mailbox`. It leaves out the context, the state and the labels, as the engine does. The gap is validation (PP-6).
- **Tests.** `go test -race` passes.

**`internal/platform/storage` and `storagetest`**
- **Which token each call sends.** Every new call takes its token from the context, and a missing token is `ErrNoToken` before anything is sent. Callbacks use the service owner token. `ProcessHistory` and the request read use the user's token, as in design section 3.
- **Mutate request.** `Mutate` is `NoRetry`. An idempotency key must be a GUID and needs `IfInstanceVersion`.
- **Mutate response.** Missing or garbled version headers give zero versions, and the caller then reads the instance again.
- **`ProblemType` and `ErrorVersions`.** A plain-text 412 gives `""` with the versions from the headers.
- **`filename*`.** It follows RFC 5987.
- **Rules the fake models, compared with Storage.** These match:
  - replay: the key is global (a key used on another instance is a 409); another `IfInstanceVersion` is a 412; an instance that has moved past the produced version is a 412; a replay returns the current instance and the stored created ids; the body is not compared;
  - version counting;
  - fence order and the status check, with an absent `expectedProcessStatus` meaning idle;
  - unfenced writes while `processing` are accepted, as by Storage (see the Storage oddity below);
  - the `deleteInstance` rules, `addCompleteConfirmation` de-duplicated per stakeholder, and the event user check.
- **Races.** `-race` passes, including a concurrent stress test of the fake. Returned instances are deep copies; the only aliasing is PP-12.

**`internal/platform/orgtoken`**
- **Single flight and cancellation.** Callers share one fetch, and a caller that gives up does not cancel it (`WithoutCancel`, with the HTTP client's timeout still applying).
- **Caching.** A token is cached until 60 s before its `exp`. A failed fetch is not cached.
- **Never exposed.** The response is bounded to 64 KiB. Errors for a 2xx answer never contain the body or the token. httpx logs the path only, without the query.
- **Cache key.** There is one `Source` per org and scope set.

**`internal/platform/pdf`**
- **The call.** It carries no token and is not retried. The service owner token goes only into the cookie, whose domain is the page host. Error messages do not include the request body.

**`internal/process` and `bpmn.go`**
- **XML.** `encoding/xml` runs in Strict mode. Internal entity bombs and external `SYSTEM` entities fail with "invalid character entity". 200,000 nested elements parsed in 70 ms.
- **Fuzzing.** `ParseProcess` ran about 100 s (2.1M executions). `ParseProcess`, then `Next` from every element, then `NewModel` ran 75 s (5M executions). No panics and no hangs.
- **Termination.** `resolve` keeps a seen set per path. Startup's `gatewayLoop` refuses every gateway-only cycle, including a self-loop. A task with a flow to itself gives a new visit.
- **Determinism.** `Compute` called 200 times on the same input gave byte-identical acquire payloads. `Plan`, `Labels`, `OperationID` and the keys use no clock and no randomness, and maps are written with sorted keys. `Stamp` writes UTC and does not change the instance. `Compute` deep-copies the old state.
- **Match with .NET.** Event order, `processInfo`, flow numbering, `flowType` on reject and end event handling match `ProcessEngine.cs:856-1021`.

## For docs/dotnet-oddities.md

1. **`process/history` answers 500 for good after a process event without `processInfo`.** Storage
   `ProcessHelper.cs:53-55,79-81` dereferences `instanceEvent.ProcessInfo.CurrentTask.ElementId`, and `:45`
   `ProcessInfo.Ended` for an end event. The mutation endpoint accepts such events
   (`InstanceMutationsController.cs` event checks only `user` and `instanceId`), so one bad save breaks history for
   that instance, and the running Storage put the stack trace in the 500 body [run]. Go: the fake does not reproduce
   it (PP-1). Area: Storage.
2. **The SQL guard against unfenced writes to a processing instance never fires.** The `process_status_conflict`
   branch for unfenced callers in `applyinstancemutation.sql` cannot be reached from the mutation endpoint, because
   the controller always passes the snapshot process-state version (`InstanceMutationsController.cs` `Build`,
   `:2176`, `PreparedMutationWorkBuilder.Build`). A caller that sent no fence therefore gets a 412
   `process_state_version_mismatch` when a process write lands between the controller's read and the SQL [run, code].
   The Go fake matches the observed behaviour. Area: Storage.
3. **`expectedProcessStatus` is matched case-insensitively.** Newtonsoft's `StringEnumConverter` reads `"Idle"` as
   idle [run], while the design and Storage's own messages speak of lowercase values. Go's fake is stricter (409).
   Area: Storage.
4. **A gateway loop recurses without bound.** `Internal/Process/ProcessNavigator.cs:145`
   (`NextFollowAndFilterGateways`) calls itself on the chosen flow's targets with no visited set, and
   `ProcessTaskConfigurationValidationService.cs` has no cycle check. So `G1 → G2 → G1`, or a gateway whose chosen
   flow leads back to itself, recurses until the stack overflows, which ends the process [code, not run]. Go refuses
   such graphs at startup and guards in `resolve`.
5. **Multipart part names are compared with their escapes intact.** `InstanceMutationsController.cs:1466` strips the
   outer quotes of the `name` parameter (`HeaderUtilities.RemoveQuotes`) but does not unescape `\"` or `\\`, so an
   RFC-correct escaped name never matches its `contentPartName` (400 `Unexpected multipart part`) [run]. Go: PP-3.
   Area: Storage.

## Fixes

Fixed 2026-12-13 on `m0-spike`, not yet committed. Each regression test below fails on the code at `d35ebd0` and
passes now, except `TestFakeUpdateRefs`, `TestFakeEnqueueAcceptsValid` and `TestParseProcessKnownFiles`, which
guard that valid input is still accepted. `gofmt -l .`, `go vet ./...` and `go test -race -count=1 ./...` are clean.

| Id | What changed | Regression test |
| --- | --- | --- |
| PP-1 | New `storage.CheckProcessEvents`: a `process_StartEvent`, `process_StartTask`, `process_EndTask` or `process_EndEvent` needs `processInfo` with its element id (`startEvent`, `currentTask.elementId`, `endEvent`). The client runs it in `Mutate` and `UpdateProcessAndEvents` before sending, and the fake on both write paths, so a fake-backed test fails where production would break history. Production code cannot send such an event: events come only from `process.Compute`, which always sets `processInfo` (the task events carry the old or new current task, the end event its id), and `readAcquirePayload` (`internal/api/callbacks.go`) refuses a payload event without `processInfo`. | `TestProcessEventsWithoutProcessInfoAreNotSent`, `TestFakeRefusesProcessEventsWithoutProcessInfo` |
| PP-2 | `CheckMutation` refuses CR, LF and NUL in a part's content type and requires `mime.ParseMediaType` to accept it; part names must be RFC 7230 tokens. | `TestCheckMutation` (content type and name cases) |
| PP-3 | Covered by the token rule: a name with `"` or `\` is refused before sending, and the fake (which runs `CheckMutation`) refuses it too. `quote` stays as it is; it now only ever sees tokens. | `TestCheckMutation` ("name with quote", "name with backslash") |
| PP-4 | `CheckMutation` refuses a part whose `Content-Type` plus `Content-Disposition` exceed 8 KiB, half of ASP.NET's 16 KiB `HeadersLengthLimit`. That is about 1,100 non-ASCII characters of file name; refused, not truncated, so no file is stored under another name than the app gave. | `TestCheckMutation` ("long non-ASCII file name") |
| PP-5 | `UpdateDataElement.Refs` is sent without `omitempty`: `nil` goes out as `null` (Storage reads it as absent, as before) and an empty slice as `[]`, which clears the refs. The fake already treated the two apart. | `TestUpdateDataElementRefsOnTheWire`, `TestFakeUpdateRefs` |
| PP-6 | `workflowengine.Fake` runs the engine's enqueue checks (1 to 100 workflows, 1 to 50 steps, non-blank `operationId` of at most 100 characters on workflows and steps, command type `app` with a `commandKey`, the context's org, app, `instanceOwnerPartyId`, `instanceGuid` and `callbackToken`, duplicate refs, self-references, cycles, `dependsOn` naming a ref in the batch or an existing workflow, labels and collection key limits) and answers 400 as an `*httpx.Error`. `Resume` answers 404 for an unknown and 409 for a non-resumable workflow; `Cancel` 404 for an unknown and 409 for a finished one, nil when repeated. `ListWorkflows` filters on `Role`. No caller test needed changing. A non-GUID id gives the client's own "not a GUID" error, as the client refuses it before sending. | `TestFakeEnqueueRefusesWhatEngineRefuses`, `TestFakeResumeAndCancelStatuses`, `TestFakeListWorkflowsRole`, `TestFakeEnqueueAcceptsValid` |
| PP-7 | `workflow.Seal` measures the envelope as System.Text.Json's default encoder would write it inside a JSON string (`"`, `&`, `'`, `+`, `<`, `>`, `` ` ``, controls and every non-ASCII UTF-16 unit as `\uXXXX`; Go's encoder never writes more) and refuses more than `MaxEscapedStateSize` (28,000,000 bytes) with `ErrStateTooLarge`. That is below the engine's 30,000,000-byte request limit (2 MB left for the rest of the enqueue), the callback route's 33 MiB and `Open`'s 32 MiB, like `MintToken` refusing an oversized token. In `process/next` the user's request fails before anything is enqueued (`process.go` maps it to its generic 500; a clearer status is for the owner of that file). In a callback, `callbackFailed` now answers a permanent 422 "State Too Large" instead of a retryable 500. That seal comes after the callback's save, so the instance stays `processing` as before, now with a reason in the engine. | `TestSealRefusesStateTooLargeWhenEscaped`, `TestEscapedLen` |
| PP-8 | `bpmn.go` matches elements by namespace: `bpmnDefinitions` has an `XMLName` in the BPMN namespace, every BPMN element tag names it and the Altinn extension elements name `http://altinn.no/process`. Child elements of the process in other namespaces are skipped, and attributes are read from `,any,attr` taking only unqualified ones. The one exception is `altinn:action`'s `type`: .NET declares it in the Altinn namespace (`AltinnAction.cs:50`) while every app writes it unqualified, so both forms are read, the unqualified one first. A pre-pass (`checkDocument`) requires the root to be `{BPMN}definitions`. | `TestParseProcessNamespaces` |
| PP-9 | `checkDocument` refuses a second `bpmn:process` child of the root; `process` is decoded as a slice. A `bpmn:collaboration` beside one process is still accepted. | `TestParseProcessRefusesSecondProcessAndDuplicateAttributes` |
| PP-10 | `checkDocument` refuses any element that repeats an attribute's expanded name, anywhere in the file, with the line number. | `TestParseProcessRefusesSecondProcessAndDuplicateAttributes` |
| PP-11 | `parseProcess` builds `flowsFrom`, `gateways` and `tasks` maps (first id wins, as before), and `process.Model` indexes its tasks by id. `FlowsFrom` returns a copy. The chain test now takes about 11 times as long for 8 times the gateways. | `TestLongGatewayChainIsLinear` (2,000 vs 16,000 gateways: before 40 ms vs 2.5 s) |
| PP-12 | The replay record stores `slices.Clone(created)`. | `TestFakeReplayCreatedIDsAreCopies` |
| PP-13 | `Stamp` copies `New` and the events (with their `processInfo`, `Extra` and `relatedUser`) before writing, and gives each event its own copy of the user (`UserID`, `EndUserSystemID`, `Extra`). | `TestStampCopiesSharedState` |

The BPMN changes were checked against every `process.bpmn` there is: the examples, `internal/testdata`,
`internal/api/testdata/*`, `docs/m3-reference` and the 13 test apps in `altinn-studio/src/test/apps`. A dump of the
parsed `Process` (elements, tasks with types, actions and PDF config, flows with conditions, gateways, first task)
was byte-identical before and after for all of them. `TestParseProcessKnownFiles` keeps parsing them (the Studio apps
when the checkout is beside this one).

The two places where the fake was stricter than Storage are aligned:

- **`expectedProcessStatus`** is lower-cased before it is compared, so `"Idle"` is accepted and `"PROCESSING"` while
  idle is still a 409 (`TestFakeExpectedProcessStatusIgnoresCase`).
- **Blob versions.** The fake's blob version ids now have Storage's form (a GUID's 16 bytes, base64url, 22 characters)
  instead of `"v1"`. A malformed `expectedCurrentBlobVersion` is a 400 `expectedCurrentBlobVersion must identify a
  blob version id.`, a well-formed one that differs is still a 412, and the value is trimmed as Storage trims it
  ("malformed blob version" and "stale blob version" in `TestFakeMutationRefusals`).

The five items above are P40 to P44 in `docs/dotnet-oddities.md`. The behaviour changes users may notice are
rows in `docs/to-discuss.md`.
