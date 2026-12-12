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

- [`dotnet-oddities.md`](dotnet-oddities.md): 93 and counting, by area, each with the .NET file and line, whether a shared test enforces it,
  what the frontend does and what the Go port does. The frontend/backend differences in expressions and validation are reported as
  [altinn-studio#22545](https://github.com/Altinn/altinn-studio/issues/22545). Not reported anywhere yet: calculations (C1 to C10), the
  process and workflow engine (P1 to P39), data annotations (S1 to S7), API and authorization (A1 to A12).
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
