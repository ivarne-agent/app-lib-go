# Authorization: rely on Storage, not on the PDP

Status: direction chosen by the decision maker on 2026-12-08. A deliberate change from the .NET library.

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
- The app has no XACML request builder, PDP client or policy knowledge on its request path.

| Operation | Who authorizes | With what |
| --- | --- | --- |
| Read instance, read data | Storage, on `GET instances/{id}` and `GET …/data/{guid}` | `read` |
| Instantiate | Storage, on `POST instances` | `instantiate` |
| Write form data, add or delete data elements | Storage, on the data and mutation endpoints | `write`, or the data type's `actionRequiredToWrite` |
| Move the process | Storage, on the process endpoints | The task type's action |
| List a party's instances | Storage | `read` per instance |

The table is from `docs/m1-storage-notes.md` and from reading Storage's controllers. It was run only against the
localtest stack's PDP, which permits everything.

## What .NET uses the PDP for that needs another answer

| .NET behaviour | Source in `Altinn.App.Core` / `Altinn.App.Api` | Answer for Go |
| --- | --- | --- |
| The frontend's process state carries `read`, `write` and `actions` for the current task, computed with a multi-decision request | `Internal/Process/ProcessStateEnricher.cs`, `Internal/Auth/AuthorizationService.cs` | **Answered 2026-12-08:** Storage is getting this as part of the call that fetches an instance: the app sends the set of actions to authorize and gets the answer with the instance. The work is in progress in Storage, and the request and response shape are not known here yet. Until it exists the handlers assume the flags (see below) |
| A 403 that tells the frontend which authentication level is required (`RequiredAuthenticationLevel`) so it can offer step-up | The controllers' own `Forbidden` helper | Whether Storage's 403 carries the required level. If not, the frontend cannot offer step-up for a Go app |
| Authorizing a user action (`sign`, `pay`, `reject`, custom) before running app code | `ProcessController`, `ActionsController` | The app code runs before any Storage write. Either the first step is a Storage call that checks the action, or the action is checked when the process moves |
| Work done inside workflow engine callbacks, where there is no user | Storage calls with a service owner token | Not a PDP question. The user was authorized when the request that queued the work came in |

## State of the code

`internal/authorization` was built before this decision: a XACML request builder and PDP client that match the .NET
output for 84 requests. It is not wired into any handler. The decision maker wants it kept for now.

Until Storage can authorize a set of actions on the instance read, the M1 handlers assume the flags of the current
task from the successful read: `read` and `write` true, and the actions of a data task. That is wrong for a user who
may read but not write, and it is the one place to change when Storage's call exists. The plan for the Storage
client is an option on the read, for example `GetInstance(ctx, id, storage.AuthorizeActions("read", "write",
"confirm"))`, returning the instance and the permitted actions.

## Risks

1. Storage must check everything the app relied on the PDP for. One known gap from the M1 work: Storage accepts a
   `process` object in the instance template on `POST instances` and checks only `instantiate`
   (`docs/m1-storage-notes.md`, item 5), so the app, not Storage, decides which task a new instance starts in.
2. An app endpoint that returns data without a Storage read in the request has no authorization at all. Cached
   instance data must never be served across users.
3. Stateless apps have no instance in Storage. They are out of scope for now, and need their own answer.
