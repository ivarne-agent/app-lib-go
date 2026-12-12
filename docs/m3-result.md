# M3 result

Run 2026-12-12, worktree `app-lib-go-m2`, localtest stack (minimal mode: real Storage and workflow engine, emulated PDF service and
permit-all PDP) at `http://local.altinn.cloud:8000`. Only what was run is claimed. The contract is in
[`design/process.md`](../design/process.md), the recorded .NET run in [`m3-reference/`](m3-reference/), and what each part built in
[`m3-wp1-notes.md`](m3-wp1-notes.md) (BPMN, navigation, step plan), [`m3-wp2-notes.md`](m3-wp2-notes.md) (engine client, callback token,
sealed state), [`m3-wp3-notes.md`](m3-wp3-notes.md) (Storage mutations, service owner token, PDF client),
[`m3-wp45-notes.md`](m3-wp45-notes.md) (process routes, callbacks, commands) and [`m3-wp6-config-notes.md`](m3-wp6-config-notes.md)
(example app). Things to decide are collected in [`to-discuss.md`](to-discuss.md).

## What was run

```sh
gofmt -l . ; go vet ./... ; go test -race -count=1 ./...          # all green, nothing listed
shellcheck scripts/*.sh                                           # clean
scripts/localtest-up.sh ; scripts/run-example.sh                  # stack; build, start on 5005, register ttd/go-form-app (HTTP 200)
scripts/smoke-m0.sh ; smoke-m1.sh ; smoke-m2.sh ; smoke-m3.sh     # PASS x 4 (M3: 28 checks)
playwright-cli open --browser=chromium ... ; run-code ... ; console ; requests
```

## The process of the example app

The same as the recorded .NET reference app: `Task_1` (data) → `Gateway_1` (`harKommentar` is `ja`?) → `Task_2` (confirmation, actions
`confirm` and `reject`) → `Gateway_2` (`gatewayAction` is `reject`? back to `Task_1`) → `Task_Pdf` (service task) → end.

## Against the stack (`scripts/smoke-m3.sh`)

| Run | Result |
| --- | --- |
| Submit with an empty required field | 409 with the body shape of the capture (`Validation failed for task`, all issues) |
| A: `harKommentar` nei, `PUT process/next?returnInstance=true` | 200 in about 170 ms with the ended instance: `process.ended`, end event, archived, one `ref-data-as-pdf` element `Kvittering.pdf` created by the service owner. A second `process/next`: 409 "Process is ended." |
| B: ja → `Task_2`, `reject` → `Task_1`, next → `Task_2`, `confirm` → end | flow numbers 3, 4, 5 as in the capture; `performedBy` in the history is the user's national identity number |
| Engine records of both runs | the same workflows as the .NET capture: order, operation ids, idempotency key formats, labels, statuses and steps (A: 3 workflows, 10 callbacks; B: 9 workflows). Left out: .NET's instantiation workflow, since Go instantiates in the request |
| Final instance and events of run A in Storage | equal to the capture, with events of one save compared as a group (Storage returns them in no fixed order) |

## In the browser

Standard v9 frontend (build of `c2519eb667`), Chromium, Gunnar Skjema. Evidence in [`m3-evidence/`](m3-evidence/). Console: 0 messages.
No failed request. Four `process/next` requests.

| Step | Result |
| --- | --- |
| "Send inn" with an empty required field | Stays in `Task_1`, "Du må fylle ut fornavn" (`01-submit-invalid.png`) |
| Fill in, answer Ja with a comment, "Send inn" | `Task_2/Bekreft`: "Bekreft innsendingen", buttons Avvis and Bekreft (`02-task2.png`) |
| "Avvis" | Back in `Task_1` with the data (`03-back-in-task1.png`) |
| "Send inn", then "Bekreft" | `ProcessEnd`: "Kvittering – Skjemaet er sendt inn", sender, receiver, reference number, and the link `Kvittering.pdf` (`04-receipt.png`) |
| Download the PDF link | 200, `application/pdf`, `attachment; filename=Kvittering.pdf`, 602 bytes (the emulator's fixed PDF) |
| Reload | The receipt again |
| The app root | A new instance in `Task_1` |

## What the runtime does now

| Part | Package |
| --- | --- |
| BPMN: tasks and task types, flows, exclusive gateways with expression conditions and default flow, end events, PDF configuration; startup checks | `internal/appfiles`, `internal/process` |
| Transition and step plan with the .NET command keys, labels and idempotency keys | `internal/process` |
| Workflow engine client; callback token (HS256 with the app codes); sealed state | `internal/platform/workflowengine`, `internal/workflow` |
| Storage `mutations` with version fences and idempotency key, versioned reads, history; service owner token (localtest); PDF client | `internal/platform/storage`, `orgtoken`, `pdf` |
| `PUT process/next`, `POST process/resume`, `GET process`, `GET process/history`; the wait for the chain; workflow status in `enriched` | `internal/api` |
| The callback route and nine commands: acquire, task finalization (hidden data removed, row ids), commit, cleanup, task initialization (auto-create), PDF service task, delete on end, confirm on end, release | `internal/api` |

## Decisions taken without the owner

The design lists ten questions (Q1 to Q10) with a default each, and the defaults were built. Two that change behaviour against .NET:

- An action that no task declares, `reject` included, is answered 403 before the PDP is asked. .NET lets `foo` through when the PDP permits
  it and treats an undeclared `reject` as an abandon.
- `process/next` asks the PDP for the user's right to the action. `design/authorization.md` says the runtime does not call the PDP; after
  the acquire step every write is the service owner's, so Storage cannot make this check.

## Known gaps

- Nothing failed on the stack, so retries, deferrals, replays, `process/resume`, the 202 and 504 answers and a failing step were run
  against fakes only.
- The PDF is the emulator's fixed file: no page was rendered, so the app serving a PDF view to the PDF service with a service owner cookie is untested.
- The PDP permits everything in minimal mode: no denial was exercised.
- Outside localtest there is no service owner token source (Maskinporten, M4): the process routes answer 501 there.
- The wait polls the collection; the SSE stream is not built.
- No app hooks for the process (task start and end, process end), no prefill, no user actions, no signing, payment or eFormidling.
- With `autoDeleteOnProcessEnd` on the application, the submit that ends the process probably answers 404, as the instance is gone when it is read for the answer. Not run, in Go or .NET.
- Every `enriched` and `process` answer needs the workflow engine, as in .NET: an engine outage is a 500 also for an idle instance.

## Measured

- `process/next` to the end with the PDF task: about 170 ms (.NET in the capture: under 210 ms per chain).
- Binary 18.4 MB (M2: 17.7). RSS 41.7 MB after the four smoke scripts and the browser run on one process (M2: 37.9).
- Code: about 31,700 lines of Go and 27,400 lines of tests.

## Not verified

See "Not verified" in `design/process.md` section 9 and in each notes file. The reviews of the M3 code are in
[`review/`](review/) (`m3-process-api.md`, `m3-platform-packages.md`).
