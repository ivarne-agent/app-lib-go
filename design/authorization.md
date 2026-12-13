# Authorization: rely on Storage, not on the PDP

Status: direction chosen by the decision maker on 2026-12-08. A deliberate change from the .NET library. Updated
2026-12-13 to match the code: three exceptions ask the PDP from the app (see "Where the app asks the PDP today").

## Decision

The Go runtime does not call the PDP directly. Storage calls the PDP when the app fetches or changes an instance
with the user's token, and the app mainly relies on that.

## What it means

- Every Storage call that acts for a user carries that user's token, unchanged. The app never swaps in a token with
  wider rights for a user's request.
- An instance the user may not read is one the app cannot fetch. The first step of every instance endpoint is the
  Storage read, and its 403 or 404 is what the app answers.
- The app keeps the checks that are not PDP decisions: a valid token, the XSRF check, that the instance belongs to
  this app, that the data type exists and may be written in the current task.
- The app has no policy knowledge on its request path. It asks the PDP only in the three exceptions below, each
  where Storage cannot see what has to be decided.

| Operation | Who authorizes | With what |
| --- | --- | --- |
| Read instance, read data | Storage, on `GET instances/{id}` and `GET …/data/{guid}` | `read` |
| Instantiate | Storage, on `POST instances`; the app asks the PDP first only to learn a level shortfall | `instantiate` |
| Write form data, add or delete data elements | Storage, on the data and mutation endpoints | `write`, or the data type's `actionRequiredToWrite` |
| Move the process | The app, with the PDP (the transition's writes are the service owner's, so Storage cannot) | The task type's action, or the requested one |
| List a party's instances | Storage | `read` per instance |

The table is from `docs/m1-storage-notes.md` and from reading Storage's controllers, with the process row changed in M2. It was run only against the
localtest stack's PDP, which permits everything.

## Where the app asks the PDP today

The PDP client is `internal/authorization` (`authorization.Authorizer`: `Authorize` for one action, `AuthorizeActions`
for a multi decision request), configured by `PlatformSettings__ApiAuthorizationEndpoint`. Every call carries the
caller's principal (user or service owner) and the instance's party, guid and current task. Tests:
`internal/api/deny_matrix_test.go` (design/m4.md 4.2) and `TestProcessNextForbidden` in `process_test.go`.

| Route | What is asked | Deny | PDP down (error wrapping `ErrPDPUnavailable`) | No PDP configured | Why the exception exists |
| --- | --- | --- | --- | --- | --- |
| `PUT process/next`, `PUT process/resume` (`internal/api/process.go`, `authorizeProcessNext`, `permits`) | With an action: that action on the current task. Without: each action of the task type's allowed set until one is permitted (`ProcessEngineAuthorizer.AuthorizeProcessNext`). An action that is neither in that set nor declared on the task is refused before the PDP is asked (design/process.md Q10) | 403 `Unauthorized` "User is not authorized to perform process next…" (resume: "…to resume the current task…"), without a level body, as .NET | the same 403, as .NET. Another error (a context deadline) is the controller's 500 | 501: the route refuses to run (`processReady`) | After the acquire step every write of the transition is made with the service owner's token, so Storage never sees the user's `write`, `confirm` or `reject` (design/process.md D4, Q1, review PA-2). The service owner principal is asked like a user, so org `ttd` cannot `confirm` with the example policy; an organisation that is not a service owner is refused afterwards by the actor check (`workflow.ActorFrom`) |
| The task flags: `enriched`, `GET process`, the answer of `process/next` (`taskPermissions` in `internal/api/instances_permissions.go`, via `enrichedProcess`) | One multi decision request for `read`, `write` and the actions the current task declares | that flag is false (`currentTask.read`, `.write`, `.actions`, `.userActions[].authorized`); the answer is still 200, because Storage permitted the read | 500 (O14). .NET's `enriched` answers 403 here, because its own `read` check comes first and a PDP failure is a deny (`InstancesController.cs:245-257,1895-1903`); its 500 (A1) arises only past that check | every flag true, assumed from the successful Storage read | The frontend needs to know what the user may do in the task (`ProcessStateEnricher`). Storage's planned "authorize these actions on the instance read" would replace it; until then the app asks |
| `POST instances` (`internal/api/instances_stepup.go`, `instantiateStepUp`) | `instantiate` on the owner party, after the party lookup (unchecked, `POST parties/partylist` as .NET, so someone else's party reaches the PDP and Storage; dotnet-oddities A40, A42) and before Storage is called | a failed level obligation: 403 `{"RequiredAuthenticationLevel":"3"}`, Storage not called (as .NET). A plain deny: nothing; Storage's `POST instances` decides (its 403 is `instance_forbidden`, no level) | nothing; Storage decides (logged) | nothing; Storage decides | Storage's 403 has no required level (`ST/Authorization/AuthorizationProblems.cs` `Forbidden`), so without it the frontend cannot start the step-up login (design/m4.md O13). It is the smallest exception that gives the frontend the level: the app never denies on its own here |

Differences from .NET that follow from this:

- .NET's `enriched` asks the PDP for `read` first and answers 403 on a deny; Go answers 200 with `read` false when
  Storage permitted the read, so Storage's `read` decides access and the PDP only the flag.
- .NET's instantiate answers a plain deny with an empty 403 and a PDP failure with 403 itself; Go passes both to
  Storage, whose 403 the client gets. A PDP outage therefore does not stop instantiation when Storage's own PDP call
  succeeds.
- Every other route (data reads and writes, attachments, validation, `bootstrap-form`, the instance list) asks no PDP:
  the Storage call with the caller's token is the check.

## What .NET uses the PDP for that needs another answer

| .NET behaviour | Source in `Altinn.App.Core` / `Altinn.App.Api` | Answer for Go |
| --- | --- | --- |
| The frontend's process state carries `read`, `write` and `actions` for the current task, computed with a multi-decision request | `Internal/Process/ProcessStateEnricher.cs`, `Internal/Auth/AuthorizationService.cs` | **Answered 2026-12-08:** Storage is getting this as part of the call that fetches an instance: the app sends the set of actions to authorize and gets the answer with the instance. The work is in progress in Storage, and the request and response shape are not known here yet. Until it exists the app asks the PDP itself (the task flags row above) |
| A 403 that tells the frontend which authentication level is required (`RequiredAuthenticationLevel`) so it can offer step-up | The controllers' own `Forbidden` helper | Storage's 403 on `POST instances` has no level (by the source; the full-stack measurement is pending). Go asks the PDP for `instantiate` to learn the shortfall (the instantiate row above). Other routes do not answer the level, as in .NET's process/next |
| Authorizing a user action (`sign`, `pay`, `reject`, custom) before running app code | `ProcessController`, `ActionsController` | `process/next` asks the PDP for the action (the first row above). `ActionsController` (user actions without a process move) is not ported |
| Work done inside workflow engine callbacks, where there is no user | Storage calls with a service owner token | Not a PDP question. The user was authorized when the request that queued the work came in |

## State of the code

`internal/authorization` was built before this decision: a XACML request builder and PDP client that match the .NET
output for 84 requests. Since M2 it is wired into the three places above, and nowhere else.

`taskPermissions` (`internal/api/instances_permissions.go`) is the one place that decides the task flags. Without a
PDP it assumes them from the successful read (all true), which is wrong for a user who may read but not write. When
Storage can authorize a set of actions on the instance read, that function is the one to change. The plan for the
Storage client is an option on the read, for example `GetInstance(ctx, id, storage.AuthorizeActions("read", "write",
"confirm"))`, returning the instance and the permitted actions.

None of this has run against a PDP that denies. The localtest minimal stack's PDP permits everything; the deny matrix
is in handler tests with `authorization.Fake`, and `scripts/smoke-m4-authz.sh` checks it on the full stack.

## Risks

1. Storage must check everything the app relied on the PDP for. One known gap from the M1 work: Storage accepts a
   `process` object in the instance template on `POST instances` and checks only `instantiate`
   (`docs/m1-storage-notes.md`, item 5), so the app, not Storage, decides which task a new instance starts in.
2. An app endpoint that returns data without a Storage read in the request has no authorization at all. Cached
   instance data must never be served across users.
3. Stateless apps have no instance in Storage. They are out of scope for now, and need their own answer.
