# M4 part 1 result: process failure paths against the real workflow engine

Run 2026-12-12/13, worktree `app-lib-go-m2`, localtest stack in minimal mode (real Storage and workflow engine,
emulated PDF service, permit-all PDP) at `http://local.altinn.cloud:8000`, example app `ttd/go-form-app` on port 5005.
Plan: [`design/m4.md`](../design/m4.md) section 1 (work packages F0 to F5, open questions O1 to O4). Only what was run
is claimed.

## What was run

```sh
gofmt -l . ; go vet ./... ; go test -race -count=1 ./...     # green, nothing listed (on HEAD plus this work's files;
                                                             # the shared tree had other sessions' half-done edits)
shellcheck scripts/*.sh                                      # clean
scripts/smoke-m4-process.sh --destructive                    # PASS, 13 cases (F-a .. F-l, F-c2), 135 checks, 111 s
scripts/smoke-m0.sh ; smoke-m1.sh ; smoke-m2.sh ; smoke-m3.sh  # PASS x 4, against the app without fault injection
```

`smoke-m4-process.sh` restarts the app with `FORMAPP_TEST_FAULTS=1 APP_PROCESS_WAIT_TIMEOUT=15s` and, at the end,
once more without them, so the app is left with fault injection off. `--destructive` adds F-i and F-j, which kill or
unregister the app. Single cases: `scripts/smoke-m4-process.sh F-b F-h`.

## What was built

| WP | What | Files |
| --- | --- | --- |
| F1 (a) | `app.WithMiddleware(func(http.Handler) http.Handler)`: wraps the app's handler; the first one given is the outermost | `app/options.go`, `app/app.go` |
| F1 (b) | `APP_PROCESS_WAIT_TIMEOUT` (a Go duration, `15s`) → `Config.ProcessWaitTimeout` → `api.Deps.WaitTimeout`. Unset is the 100 s of .NET; a value without a unit, zero or negative stops the start | `internal/config/config.go`, `app/app.go` |
| F1 (c) | `app.WithTestStepOverride(func(instanceGUID, commandKey string) app.StepOverride)`: per step of every workflow the app enqueues, a `retryStrategy` and a `maxExecutionTime`. `app.New` refuses it unless `ASPNETCORE_ENVIRONMENT=Development` | `app/options.go`, `app/app.go`, `internal/api/api.go` (`Deps.StepOverride`), `internal/api/process.go` (`enqueueWorkflow`) |
| F2 | The fault wrapper of the example app: `PUT/GET/DELETE /{org}/{app}/_test/faults`, modes `transient`, `permanent`, `replay`, `defer`, `sleep`, `override`, counted per step id (the callback's `Idempotency-Key`). Registered only with `FORMAPP_TEST_FAULTS=1`, and the app refuses to start with it outside Development | `examples/form-app/faults.go`, `examples/form-app/main.go` |
| F3 | The smoke script | `scripts/smoke-m4-process.sh`; `scripts/run-example.sh` (comment only: the two test variables pass through) |
| – | A log line when a callback's save is answered as a replay of an earlier attempt of the step, so F-f can see the replay branch | `internal/api/unitofwork.go` |

Tests: `TestProcessWaitTimeout` (config), `TestWithMiddlewareWrapsTheHandler`, `TestWithTestStepOverrideOnlyInDevelopment`,
`TestNewRefusesBadWaitTimeout` (`app/options_test.go`), `TestProcessNextStepOverride` (`internal/api/process_test.go`:
the override reaches the acquire, the primary and the continuation, only for the commands it names, and the strategy
goes to the engine as JSON), and `examples/form-app/faults_test.go` (every mode with `httptest`, including that `replay`
runs the command and `defer` echoes the request's `state`, a sleep the engine hangs up on, per-step counting, the
control route, and the `FORMAPP_TEST_FAULTS`/Development gate).

**Deviation from the plan (F1 c).** The plan named two environment variables, `APP_TEST_STEP_RETRY_STRATEGY` and
`APP_TEST_STEP_MAX_EXECUTION_TIME`, sent on every planned step. One process-wide setting cannot serve F-d (a step that
fails until the fault is cleared must not exhaust its retries) and F-e (the same failure must exhaust them within the
wait) in one run, nor F-g (5 s step limit) next to F-k (a 25 s step that must not be cancelled). So the seam is an
option with a function the example app answers per instance and command, from the same control route as the faults
(`"mode":"override"`). Same guard as the plan's O3: refused outside Development.

## F0: the 401 callback refusals of 23:37

Confirmed as the reviewer's deliberate reproduction of PA-1 (`docs/review/m3-process-api.md`), fixed in `9421efd`.
`scripts/.run/ttd-go-form-app.log:278-298` (that log is gone now; every restart rewrites it) shows exactly the sequence
the review describes for instance `fe98a64e…`: PATCH, `process/next` 500 after the acquire's callback got 401, the same
500 on a second `process/next` (same version, the engine handed back the failed workflow), `process/resume` 500 (it
reruns the acquire with the same oversized token), PATCH, `process/next` 409 (`resumeRequired`: the new acquire is
`DependencyFailed`), resume 500 again. The request log prints no query string, so the oversized `language` itself is
not in the log. The four refusals at 23:41 for instance `00000000-0000-0000-0000-000000000001` (`CommitProcessState`)
are the review's probes of the callback route (no token, user bearer, service owner bearer). No token bug: every
callback of the runs below passed the token check.

## The cases

`W` = engine workflows of the instance, oldest first; acquire = `Process next: Mark instance as processing`,
primary = `Process next: Task_1 -> Task_Pdf`, continuation = `Process next: Task_Pdf -> EndEvent_1`. Error entries are
`(httpStatusCode, wasRetryable)` as `GET workflows?collectionKey=` returns them. All with `APP_PROCESS_WAIT_TIMEOUT=15s`.

| Case | Provocation (fault of the instance) | HTTP answers observed | Engine records observed | Final | Result |
| --- | --- | --- | --- | --- | --- |
| F-a | `ExecuteServiceTask` 500 × 3, then passes | `process/next` 200 after 7.9–8.4 s (backoff 1, 2, 4 s with jitter) | `ExecuteServiceTask: 0` Completed, `retryCount` 3, errors `[(500,True)]×3`; 3 workflows Completed | ended, archived, one `Kvittering.pdf`, `idle` | PASS |
| F-b | `ExecuteServiceTask` 422 + `nonRetryable` once | `process/next` 500 at once: `workflowFailure {kind stepFailed, stepOperationId "ExecuteServiceTask: 0", retryAction resumeWorkflow, retryTargetWorkflowId = workflowId, retryCount 0}`, `processStateChanged: true`, `processState` in `Task_Pdf`. `enriched`: `Task_Pdf`, workflow `failed`, `targetTask Task_Pdf`. Second `process/next` 409 `resumeRequired`. `process/resume` 200 (ended process) | step Failed `[(422,False)]`, primary Failed; after the resume the same step Completed (the error kept), 3 workflows Completed | ended, one PDF | PASS |
| F-c | `AcquireProcessingStatus` 422 once | `process/next` 500 `stepFailed` on the acquire, no `processStateChanged`. `enriched`: `Task_1`, Storage `idle`, workflow `failed`. Second `process/next` (same version) 500 again, still one workflow. `process/resume` 200 | acquire Failed `[(422,False)]`; after the resume Completed and the chain ran, 3 workflows | ended, one PDF | PASS; see O1 |
| F-c2 | as F-c, then a PATCH (new version) | `process/next` 500; after the PATCH `process/next` 409 `resumeRequired`; `process/resume` 200 | `[Failed, DependencyFailed]`, after the resume 4 workflows Completed: the old acquire ran again and was superseded (412 → 200, nothing enqueued), the cascade started the new acquire | ended, one PDF | PASS; see O1 |
| F-d | `CommitProcessState` 500 until cleared | `process/next` 504 at 15.0 s, `workflowFailure {kind timeout}`, "Timeout while waiting for workflows to complete.", nothing committed. `process/next` 409 `retrying`, `process/resume` 409 `retrying`. `enriched`: `processing`, `retrying: true`, `failedAttempts` ≥ 3, `firstFailedAt`, `targetTask Task_Pdf`. Fault cleared: ended by itself after 1–16 s (the next backoff) | `CommitProcessState` Completed, `retryCount` 4–5, every error `(500,True)` | ended, one PDF | PASS |
| F-e | as F-d, plus a step `retryStrategy` `{Exponential, 00:00:01, maxRetries 3}` on `CommitProcessState` | `process/next` 500 after 7.8–8.2 s, `stepFailed` on `CommitProcessState`, `retryCount` 3, nothing committed. `process/next` 409 `resumeRequired`. Fault cleared, `process/resume` 200 | step carries the strategy (read API and `engine.steps.retry_strategy_json`), Failed with `[(500,True)]×3 + [(500,False)]`; after the resume Completed with `retryCount` 0 and the four errors kept | ended, one PDF | PASS |
| F-f | `CommitProcessState` runs, its 200 replaced by 500, once per step | `process/next` 200 after 2.7 s | both `CommitProcessState` steps (primary, continuation) Completed with `retryCount` 1, `[(500,True)]` | ended, one PDF; the app logged the replay branch twice; `process/history` without duplicates; Storage events `process_EndTask` × 2, `process_StartTask`, `process_EndEvent`, `Submited` once each | PASS |
| F-g | `maxExecutionTime` 5 s (override) on `ExecuteServiceTask`, which sleeps 9 s once | `process/next` 200 after 6.8 s | `ExecuteServiceTask: 0` Completed, `retryCount` 1, `[(null,True,"The operation was canceled.")]`; the wrapper saw the engine hang up and did not run the command | ended, one PDF | PASS |
| F-h | `ExecuteServiceTask` answers `defer {delay 00:00:10, reason "m4 test deferral"}` once | `process/next` **202** at 0.04 s with the instance in `Task_Pdf`, workflow `processing`, `waitingReason "m4 test deferral"`. Ended and `idle` after 10–11 s | `deferCount` 1, `lastDeferReason` set, no error, 3 workflows Completed | ended, one PDF | PASS |
| F-k | `ExecuteServiceTask` sleeps 25 s once (inside its 10 min limit) | `process/next` 504 at 15.0 s, `kind timeout`, `processStateChanged: true`, `processState` in `Task_Pdf`. `enriched`: `processing`, not retrying. Ended after another 10–11 s | no retry anywhere, 3 workflows Completed | ended, one PDF | PASS |
| F-l | two `process/next` at once, same version | both 200 | one acquire (both requests got the same workflow: same key and fingerprint), 3 workflows Completed | ended, one PDF | PASS |
| F-i | `ExecuteServiceTask` sleeps 15 s; the app gets SIGKILL during the sleep and is started again | the waiting `process/next` got 503 from the front door. After the restart ended within 1–4 s; `process/next` 409 "Process is ended." | `ExecuteServiceTask: 0` Completed, `retryCount` 2–3, errors `(503,True)` (the front door for the dead app) | ended, one PDF | PASS (`--destructive`) |
| F-j | `ExecuteServiceTask` sleeps 10 s; `stop-example.sh` (unregister + stop) during the sleep, 8 s pause, `run-example.sh` | the waiting `process/next` got 503. Ended within 1–5 s of the restart | errors `(503,True)`, then `(404,True,"…no 'nonRetryable' marker, so no callback route matched…")` × 2–3, Completed | ended, one PDF | PASS (`--destructive`) |

The plan expected F-c's second `process/next` and resume as "open question O1" and F-l from smoke-m3 (it was not there;
it is in this script now).

## O1: a permanently failed acquire

Measured (F-c, F-c2, and two manual probes with a fault that never clears):

1. A `process/next` from the same instance version gets the failed acquire back (same idempotency key, same
   fingerprint) and answers **500 `stepFailed`** again, not 409 `resumeRequired`: the status gate of `process/next` looks
   only at Storage, which is still `idle` (Go `processIdle`, `internal/api/process.go`; .NET
   `ProcessEngine.cs:420-430`). After a change (a new version), the new acquire is `DependencyFailed` and the answer
   is 409 `resumeRequired`.
2. **`process/resume` already recovers it when the cause is gone**: it resolves the failed acquire as the failed
   workflow and resumes it with `cascade=true`. Same version (F-c): the acquire runs again and the whole chain
   completes, 200. After a change (F-c2): the old acquire runs again, loses to the newer version (412, "superseded":
   200 with the incoming state, nothing enqueued), the cascade starts the `DependencyFailed` new acquire, which runs
   the transition from the new version, 200. .NET's `ResumeCurrentTask` (`ProcessEngine.cs:242-330`) takes the same
   path; not run.
3. **When the cause persists** (PA-1's oversized token was such a cause: the token and the state are fixed at enqueue),
   resume reruns the same step with the same token and state and fails again, for good. The engine's
   `POST workflows/{id}/cancel` refuses a `Failed` workflow (409 "already in a terminal state"). **`POST
   workflows/{id}/abandon` is the way out**: it answered 202, the head became `Abandoned`, `enriched` went back to
   `idle`, and the next `process/next` *from the same version* enqueued a new acquire (abandoning releases the
   idempotency key, `WE/WorkflowEngine.Data/Repository/EngineRepository.Writes.cs:2268-2292`) and completed. Today
   that is an operator action against the engine.
4. The frontend shows the terminal "workflow failed" page with no retry for this case (the failure is not owned by a
   current service task, `FE/components/process/WorkflowEngine.tsx:177-182,286-295`); its text says recovery is an
   ops-driven resume, which matches 2.

The plan's default for O1 was "resume the failed acquire from `process/resume`". That works already, so **F4 was not
built**. A way out for a persistent cause that the app could offer, not built because it changes what resume means
and needs an `Abandon` in the engine client and its fake (owned by other work): when the failed workflow is an acquire
and Storage is still `idle` (nothing committed), `process/resume` abandons it and runs `process/next` again, with a
fresh token and state from the current version. Nothing is lost, since nothing was committed. For the owner (see
"For docs/to-discuss.md").

## Browser (F5)

Standard v9 frontend (build of `c2519eb667`), Chromium through playwright-cli, Gunnar Skjema, app in test mode.
Screenshots in [`m4-evidence/process/`](m4-evidence/process/). Times are counted from the click on "Send inn".

| Case | What the page showed | Requests | Console |
| --- | --- | --- | --- |
| F-a (500 × 3) | Loader "Vent litt, vi henter det du trenger" (`01-fa-waiting.png`). From about 4.5 s, after two failed attempts, the "having trouble" warning: "Vi kan ikke behandle skjemaet ditt akkurat nå, men vi prøver igjen automatisk. Opplysningene dine er lagret. …" (`01b`, `01c`). Then the receipt at about 9.4 s (`02-fa-receipt.png`) | one `process/next` 200 after 9.4 s | none |
| F-b (422 once, after the commit) | Service task failure view: "Noe gikk galt – En feil oppstod under automatisk behandling av skjemaet. Du kan prøve å utføre behandlingen på nytt ved å klikke på "Prøv igjen". …", with the button "Prøv igjen" (`04-fb-failure.png`). The view did not change for 20 s (`04b`). The button sent `process/resume` (200, ended), and the receipt followed within 2.5 s (`05-fb-receipt.png`) | `process/next` 500 at 0.1 s; `process/resume` 200 | only the browser's "Failed to load resource: 500" for `process/next` |
| F-h (deferral 10 s) | Loader, and from about 8 s the "still working" text "Dette tar uvanlig lang tid. Opplysningene dine er lagret, og arbeidet fortsetter automatisk. …" (`06`, `06b`). Receipt by 15 s (`07-fh-receipt.png`) | `process/next` 202 at 0.1 s, then polling | none |
| F-c (acquire 422 once) | The terminal page: "Noe gikk galt – Vi klarte ikke å fullføre behandlingen av skjemaet ditt, og feilen retter seg ikke av seg selv. Du må ta kontakt for å få hjelp til å komme videre. …", no retry button (`09-fc-failed.png`). Details: "Feiltype: Et steg i behandlingen feilet", the time, the instance and the workflow id (`10-fc-details.png`). The same after a reload (`11-fc-reloaded.png`). A `process/resume` sent from the browser's context answered 200 (ended). After a reload, the page stayed on the URL of `Task_1/Side1` and showed "Denne delen av skjemaet er ikke tilgjengelig" (`12`). Opening `ProcessEnd` showed the receipt (`13`) | `process/next` 500 at 0.1 s | the same 500 line |

A permanent failure answers at once (no engine retries to wait for), which is what the plan expects. The frontend
after an out-of-band resume (F-c) keeps the task URL until the user navigates. That is frontend routing, and it only
happens when the resume comes from outside the page.

## Bugs found and fixed

None in the runtime's failure handling: every row of the plan's table behaved as the design says, against the real
engine. Changes made on the way:

- `internal/api/unitofwork.go`: the replay branch of a callback's save logged nothing; it now logs at info level
  ("workflow callback save answered from an earlier attempt of the step, reading the instance again"), which F-f checks.
- Test harness only: after a restart the app has a new XSRF key, so the smoke script fetches the pair again.

## Not verified

- .NET against the same faults: nothing of .NET was run; the .NET lines below are read, not run.
- The failure-storm breaker (≥ 50 requeued workflows per namespace) and `POST throttle/trip`: not provoked.
- A deferral that exceeds the engine's wait budget, and a mailbox (`Held`): not provoked (Go never defers or uses
  mailboxes; O2).
- The pdf3 failure of part 2 (a real F-d cause): needs the full stack.
- A failure inside a confirmation-task (`Task_2`) transition, or of `CommonTaskInitialization`/`DeleteDataOnProcessEnd`:
  the cases fault `AcquireProcessingStatus`, `CommitProcessState` and `ExecuteServiceTask` only.
- A real PDP: the permit-all PDP of minimal mode answered every check.

## For docs/dotnet-oddities.md

Engine behaviour is shared between .NET and Go apps, so it counts. Paths as in `design/m4.md`.

| Area | What | Where | Go |
| --- | --- | --- | --- |
| Engine / Process (update P45) | P45 says a permanently failed acquire blocks the instance "for good". Measured: `process/resume` reruns it and recovers when the cause is gone (F-c, F-c2); it stays blocked only when the cause is fixed in the enqueue (token, state, payload). `cancel` refuses a `Failed` workflow; `abandon` releases its idempotency key, so the next `process/next` from the same version starts afresh | `NET/Core/Internal/Process/ProcessEngine.cs:242-330` (resume of the failed workflow, whatever it is); `WE/WorkflowEngine.Data/Repository/EngineRepository.Writes.cs:2268-2292` (abandon releases the key) | mirrors |
| Process | A `process/next` from the same version after a failed acquire answers 500 `stepFailed` (the failed workflow replayed), not 409 `resumeRequired` as after any other failure: the status gate reads Storage only, which is still `idle` | `NET/Core/Internal/Process/ProcessEngine.cs:420-430,1244-1269` | mirrors (`processIdle`) |
| Engine | The attempt that exhausts a step's retries is recorded with `wasRetryable: false`, although it failed with a retryable status (500): F-e shows `[(500,True)]*3 + [(500,False)]`. A reader cannot tell "the app said permanent" from "the retries ran out" from the entry alone | `WE/WorkflowEngine.Core/WorkflowHandler.cs:414-423` (no more retries), compare `:363-372` (critical error) | – |
| Engine | A resume resets `retryCount` (`requeue_count`) and `firstFailedAt` of the non-completed steps but keeps their `errorHistory`: after F-e's resume the step reads `retryCount 0` with four errors | `WE/WorkflowEngine.Data/Repository/EngineRepository.Writes.cs:2040-2052` | – |
| Engine | A step that runs past `maxExecutionTime` is recorded with `httpStatusCode: null` and the message "The operation was canceled." (F-g), the same text as any other cancellation | `WE/WorkflowEngine.Core/WorkflowExecutor.cs:61-67,306-315` | – |
| Process | For a failed acquire, `workflow.targetTask` in `enriched` is the transition's target (`Task_Pdf`) while the instance is still in `Task_1`: the frontend then correctly treats it as not owned by the current task, but the field reads as if the instance were there | `NET/Core/Internal/WorkflowEngine/WorkflowEngineService.cs:201,306-307,726-742` (`ResolveWorkflowTaskStatus`, the failed head's `processNextTargetTask` label) | mirrors (`resolveWorkflowStatus`) |

## For docs/to-discuss.md

Defaults taken:

| What | Default built | Where |
| --- | --- | --- |
| Test-only step retry settings (O3) | An app option, `app.WithTestStepOverride`, answered per instance and command, refused unless `ASPNETCORE_ENVIRONMENT=Development`; not the plan's two environment variables (one global setting cannot run F-d and F-e in one process) | this file, "What was built" |
| `APP_PROCESS_WAIT_TIMEOUT` | Go runtime variable, a Go duration; unset is 100 s. Not test-only (an operator may want it), but nothing sets it outside the smoke script | `internal/config/config.go` |
| The fault wrapper | In the example app only, behind `FORMAPP_TEST_FAULTS=1` and Development; the control route has no authentication | `examples/form-app/faults.go` |
| O1 | Nothing built: `process/resume` already resumes a failed acquire. Abandon-and-restart for a persistent cause proposed, not built | this file, "O1" |
| O2, O4 | Not in M4, as planned (the 202 path is covered by the wrapper's `defer`) | `design/m4.md` 1.4 |

Strange things:

- A persistent acquire failure has no way out short of `abandon` against the engine. The frontend offers none, and
  tells the user to contact support. Should `process/resume` abandon and restart an acquire whose transition never
  committed?
- `process/next` answers 500 the second time and 409 `resumeRequired` after a change, for the same stuck state.
- The front door answers 503 for an app that was killed, and 404 without the marker for an app that was unregistered;
  both are retried, so a restart or redeploy during a chain is harmless (F-i, F-j). The `process/next` that was waiting
  at that moment answered 503 to the user (its connection went with the app); the next `enriched` showed the ended
  instance.
- After F-e, the resumed step shows `retryCount 0` and four errors (the engine resets the count on resume).
