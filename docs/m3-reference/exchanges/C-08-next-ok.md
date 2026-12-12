# C-08 PUT /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/next?language=nb

Run C, step `C-08-next-ok`, proxy seq 786, started 22:27:47.109, took 126 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-f35a6761e1da44b73533a748af15b465-6e0d562630647812-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

(empty)


## Response: 200

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:27:46 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "currentTask": null,
  "processTasks": [
    {
      "altinnTaskType": "data",
      "elementId": "Task_1",
      "elementType": "Task"
    },
    {
      "altinnTaskType": "confirmation",
      "elementId": "Task_2",
      "elementType": "Task"
    },
    {
      "altinnTaskType": "pdf",
      "elementId": "Task_Pdf",
      "elementType": "ServiceTask"
    }
  ],
  "workflow": {
    "status": "idle"
  },
  "status": "idle",
  "started": "2026-12-12T21:27:46.909399Z",
  "startEvent": "StartEvent_1",
  "ended": "2026-12-12T21:27:47.130869Z",
  "endEvent": "EndEvent_1"
}
```


## Calls while handling it (36)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 787 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 788 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 789 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 790 | 4 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 791 | 6 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 792 | 8 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 793 | 9 | 3 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 794 | 12 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 795 | 14 | 11 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 796 | 15 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 797 | 17 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 798 | 21 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 799 | 29 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 800 | 32 | 6 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 801 | 33 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 802 | 35 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 803 | 40 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 804 | 42 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 805 | 45 | 12 | Engine -> App | POST | `**ExecuteServiceTask**` | callback JWT | 200 |
| 806 | 45 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 807 | 47 | 0 | &nbsp;&nbsp;&nbsp;&nbsp;App -> PDF | POST | `/pdf` | none | 200 |
| 808 | 48 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 809 | 49 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 810 | 53 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 811 | 60 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 812 | 62 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 813 | 62 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 814 | 64 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 815 | 64 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 816 | 70 | 1 | Engine -> App | POST | `**DeleteDataOnProcessEnd**` | callback JWT | 200 |
| 817 | 73 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 818 | 73 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 819 | 75 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 820 | 115 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 821 | 117 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 822 | 124 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 787: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+1 ms, took 1.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.ee605ec716b2e8b2.
traceparent: 00-f35a6761e1da44b73533a748af15b465-ee605ec716b2e8b2-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1570 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 788: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2519
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.d02998b26e7008c3.
traceparent: 00-f35a6761e1da44b73533a748af15b465-d02998b26e7008c3-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2519 bytes, JSON, same kind shown in full in C-01-create.md)

Response **200**, content-type `application/json`:

```json
{
  "response": [
    {
      "decision": "Permit",
      "status": {
        "statusCode": {
          "value": "urn:oasis:names:tc:xacml:1.0:status:ok"
        }
      },
      "category": []
    }
  ]
}
```


### seq 789: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828

+3 ms, took 1.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6SXelKk5xC5lji2HQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.642ffcac37625676.
traceparent: 00-f35a6761e1da44b73533a748af15b465-642ffcac37625676-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6SXelKk5xC5lji2HQ"
```

```json
{
  "navn": "Per",
  "etternavn": null,
  "alder": null,
  "harKommentar": null,
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "P",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 790: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+4 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f35a6761e1da44b73533a748af15b465.7dcf38f70a9903a2.
traceparent: 00-f35a6761e1da44b73533a748af15b465-7dcf38f70a9903a2-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhZjgxY2JkZjlkMWY0NGE1N2VlNjcxYmFiNGM2ZTE3NCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZWEwMTQxNTQtYmVhZC00NzAzLTllZWUtY2U0MjZkN2ZiYzVjIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 791: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828

+6 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "af81cbdf9d1f44a57ee671bab4c6e174", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "ea014154-bead-4703-9eee-ce426d7fbc5c", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
if-match: "AaJsJ6SXelKk5xC5lji2HQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.5084dfb1b3e9b23a.
traceparent: 00-f35a6761e1da44b73533a748af15b465-5084dfb1b3e9b23a-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6SXelKk5xC5lji2HQ"
```

```json
{
  "navn": "Per",
  "etternavn": null,
  "alder": null,
  "harKommentar": null,
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "P",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 792: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+8 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.8181f02cd8d4c638.
traceparent: 00-f35a6761e1da44b73533a748af15b465-8181f02cd8d4c638-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "data": [
    {
      "partyUuid": "00000000-0000-0000-0000-000000530001",
      "partyId": 530001,
      "name": "Gunnar Skjema",
      "organizationNumber": null,
      "personId": "01019050188",
      "type": "Person",
      "unitType": null,
      "isDeleted": false,
      "onlyHierarchyElementWithNoAccess": false,
      "authorizedAccessPackages": [],
      "authorizedResources": [],
      "authorizedRoles": [
        "priv"
      ],
      "authorizedInstances": [],
      "subunits": []
    }
  ]
}
```


### seq 793: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+9 ms, took 3.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-10b7d2294ee041e2a824bcd0de231282-6
request-id: |f35a6761e1da44b73533a748af15b465.3344db82b221bbdd.
traceparent: 00-f35a6761e1da44b73533a748af15b465-3344db82b221bbdd-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_Pdf",
    "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
  },
  "context": {
    "actor": {
      "userId": 30001,
      "authenticationLevel": 3,
      "nationalIdentityNumber": "01019050188",
      "language": "nb"
    },
    "org": "ttd",
    "app": "dotnet-process-app",
    "instanceOwnerPartyId": 530001,
    "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6IjEwYjdkMjI5LTRlZTAtNDFlMi1hODI0LWJjZDBkZTIzMTI4MiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4Njd9.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Mark instance as processing",
      "steps": [
        {
          "operationId": "AcquireProcessingStatus",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "AcquireProcessingStatus",
              "payload": {
                "$type": "acquireProcessingStatus",
                "processStateChange": {
                  "oldProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:46.912651Z",
                      "elementId": "Task_1",
                      "name": "Utfylling",
                      "altinnTaskType": "data",
                      "ended": null,
                      "validated": null,
                      "flowType": "CompleteCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "newProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": null,
                      "elementId": "Task_Pdf",
                      "name": "PDF",
                      "altinnTaskType": "pdf",
                      "ended": null,
                      "validated": null,
                      "flowType": "CompleteCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:46.912651Z",
                          "elementId": "Task_1",
                          "name": "Utfylling",
                          "altinnTaskType": "data",
                          "ended": null,
                          "validated": null,
                          "flowType": "CompleteCurrentMoveToNext"
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": null,
                          "elementId": "Task_Pdf",
                          "name": "PDF",
                          "altinnTaskType": "pdf",
                          "ended": null,
                          "validated": null,
                          "flowType": "CompleteCurrentMoveToNext"
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    }
                  ]
                }
              }
            }
          },
          "retryStrategy": null,
          "labels": null
        }
      ],
      "startAt": null,
      "state": "<signed state, 3629 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": null,
      "links": null,
      "dependsOnHeads": true,
      "isHead": null,
      "mailbox": null
    }
  ]
}
```

Response **201**, content-type `application/json; charset=utf-8`:

```json
{
  "workflows": [
    {
      "ref": null,
      "databaseId": "01a26c27-a4ae-727b-b674-b7d9293110be",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 794: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+12 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f35a6761e1da44b73533a748af15b465.d548561367becb42.
traceparent: 00-f35a6761e1da44b73533a748af15b465-d548561367becb42-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "10b7d229-4ee0-41e2-a824-bcd0de231282",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a4ae-727b-b674-b7d9293110be",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:27:47.118603+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.122952+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:47.120244+00:00"
}
```


### seq 795: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/AcquireProcessingStatus

+14 ms, took 11.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4ae-7e6a-a690-a71f132802f2
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-fb3cf77cfd6966103fb40c42fc08f032-fdc1b239d4df7e85-01
workflow-id: 01a26c27-a4ae-727b-b674-b7d9293110be
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "AcquireProcessingStatus",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": "<JSON string, decoded below>",
  "workflowId": "01a26c27-a4ae-727b-b674-b7d9293110be",
  "mailbox": null,
  "stepId": "01a26c27-a4ae-7e6a-a690-a71f132802f2",
  "executionReferenceTime": "2026-12-12T21:27:47.118603+00:00",
  "state": "<signed state, 3629 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.123309+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`payload` decoded (on the wire a JSON string):

```json
{
  "$type": "acquireProcessingStatus",
  "processStateChange": {
    "oldProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "newProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": null,
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": null,
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:46.912651Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "ended": null,
            "validated": null,
            "flowType": "CompleteCurrentMoveToNext"
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": null,
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": null,
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "ended": null,
            "validated": null,
            "flowType": "CompleteCurrentMoveToNext"
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3639 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 796: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+15 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |fb3cf77cfd6966103fb40c42fc08f032.541c6d72cc10f565.
traceparent: 00-fb3cf77cfd6966103fb40c42fc08f032-541c6d72cc10f565-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiYTcyOTYzNDExYjMxMTFlZGYzYjhiOTlhNTk4NTlkYSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiOTAzMjNiZWEtYTI4MC00MGFkLWIzZDktZDAwNGQ5M2U4YzA5IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 797: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+17 ms, took 3.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "ba72963411b3111edf3b8b99a59859da", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "90323bea-a280-40ad-b3d9-d004d93e8c09", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4ae-7e6a-a690-a71f132802f2
if-instance-version-match: 6
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |fb3cf77cfd6966103fb40c42fc08f032.6eaf7313a2925315.
traceparent: 00-fb3cf77cfd6966103fb40c42fc08f032-6eaf7313a2925315-01
```

Request body:
```json
{
  "expectedProcessStatus": "idle",
  "createDataElements": [],
  "updateDataElements": [],
  "deleteDataElements": [],
  "deleteInstance": null,
  "dataValues": {},
  "presentationTexts": {},
  "addCompleteConfirmation": false,
  "processState": {
    "state": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": []
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "status": {
      "isArchived": false,
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.127763Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 798: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+21 ms, took 3.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a4ae727bb674b7d9293110be
request-id: |fb3cf77cfd6966103fb40c42fc08f032.c71b745c961e42c1.
traceparent: 00-fb3cf77cfd6966103fb40c42fc08f032-c71b745c961e42c1-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_Pdf",
    "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
  },
  "context": {
    "actor": {
      "userId": 30001,
      "authenticationLevel": 3,
      "nationalIdentityNumber": "01019050188",
      "language": "nb"
    },
    "org": "ttd",
    "app": "dotnet-process-app",
    "instanceOwnerPartyId": 530001,
    "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6IjEwYjdkMjI5LTRlZTAtNDFlMi1hODI0LWJjZDBkZTIzMTI4MiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiRXhlY3V0ZVNlcnZpY2VUYXNrIl0sIm5iZiI6MTc5NzExMDg2N30.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Task_1 -> Task_Pdf",
      "steps": [
        {
          "operationId": "CommonTaskFinalization",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CommonTaskFinalization",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": {
            "processNextElement": "Task_1"
          }
        },
        {
          "operationId": "CommitProcessState",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CommitProcessState",
              "payload": {
                "$type": "processStateChange",
                "processStateChange": {
                  "oldProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:46.912651Z",
                      "elementId": "Task_1",
                      "name": "Utfylling",
                      "altinnTaskType": "data",
                      "ended": null,
                      "validated": null,
                      "flowType": "CompleteCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "newProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:27:47.118603Z",
                      "elementId": "Task_Pdf",
                      "name": "PDF",
                      "altinnTaskType": "pdf",
                      "ended": null,
                      "validated": null,
                      "flowType": "CompleteCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.118603Z",
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": {
                        "userId": 30001,
                        "orgId": null,
                        "authenticationLevel": 3,
                        "endUserSystemId": null,
                        "nationalIdentityNumber": "01019050188",
                        "systemUserId": null,
                        "systemUserOwnerOrgNo": null,
                        "systemUserName": null
                      },
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:46.912651Z",
                          "elementId": "Task_1",
                          "name": "Utfylling",
                          "altinnTaskType": "data",
                          "ended": null,
                          "validated": null,
                          "flowType": "CompleteCurrentMoveToNext"
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.118603Z",
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": {
                        "userId": 30001,
                        "orgId": null,
                        "authenticationLevel": 3,
                        "endUserSystemId": null,
                        "nationalIdentityNumber": "01019050188",
                        "systemUserId": null,
                        "systemUserOwnerOrgNo": null,
                        "systemUserName": null
                      },
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:27:47.118603Z",
                          "elementId": "Task_Pdf",
                          "name": "PDF",
                          "altinnTaskType": "pdf",
                          "ended": null,
                          "validated": null,
                          "flowType": "CompleteCurrentMoveToNext"
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    }
                  ]
                }
              }
            }
          },
          "retryStrategy": null,
          "labels": null
        },
        {
          "operationId": "CleanupGeneratedFromTask",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CleanupGeneratedFromTask",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": {
            "processNextElement": "Task_Pdf"
          }
        },
        {
          "operationId": "CommonTaskInitialization",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CommonTaskInitialization",
              "payload": {
                "$type": "commonTaskInitialization",
                "prefill": null
              }
            }
          },
          "retryStrategy": null,
          "labels": {
            "processNextElement": "Task_Pdf"
          }
        },
        {
          "operationId": "ExecuteServiceTask: 0",
          "command": {
            "type": "app",
            "maxExecutionTime": "00:10:00",
            "waitBudget": null,
            "data": {
              "commandKey": "ExecuteServiceTask",
              "payload": {
                "$type": "executeServiceTask",
                "serviceTaskType": "pdf",
                "itemIndex": 0
              }
            }
          },
          "retryStrategy": null,
          "labels": null
        }
      ],
      "startAt": null,
      "state": "<signed state, 3639 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a4ae-727b-b674-b7d9293110be"
      ],
      "links": null,
      "dependsOnHeads": true,
      "isHead": null,
      "mailbox": null
    }
  ]
}
```

Response **201**, content-type `application/json; charset=utf-8`:

```json
{
  "workflows": [
    {
      "ref": null,
      "databaseId": "01a26c27-a4bb-7548-9625-79b99c962dab",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 799: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommonTaskFinalization

+29 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-7518-a792-8d2712ffcec8
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-5d5436e801ed0b17-01
workflow-id: 01a26c27-a4bb-7548-9625-79b99c962dab
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CommonTaskFinalization",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": null,
  "workflowId": "01a26c27-a4bb-7548-9625-79b99c962dab",
  "mailbox": null,
  "stepId": "01a26c27-a4bb-7518-a792-8d2712ffcec8",
  "executionReferenceTime": "2026-12-12T21:27:47.130869+00:00",
  "state": "<signed state, 3639 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1386294+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3639 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 800: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommitProcessState

+32 ms, took 6.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-75c8-ae92-f20b16afeec5
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-b17020e7ba9c1975-01
workflow-id: 01a26c27-a4bb-7548-9625-79b99c962dab
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CommitProcessState",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": "<JSON string, decoded below>",
  "workflowId": "01a26c27-a4bb-7548-9625-79b99c962dab",
  "mailbox": null,
  "stepId": "01a26c27-a4bb-75c8-ae92-f20b16afeec5",
  "executionReferenceTime": "2026-12-12T21:27:47.130869+00:00",
  "state": "<signed state, 3639 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1412477+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`payload` decoded (on the wire a JSON string):

```json
{
  "$type": "processStateChange",
  "processStateChange": {
    "oldProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "newProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.118603Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": "2026-12-12T21:27:47.118603Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "orgId": null,
          "authenticationLevel": 3,
          "endUserSystemId": null,
          "nationalIdentityNumber": "01019050188",
          "systemUserId": null,
          "systemUserOwnerOrgNo": null,
          "systemUserName": null
        },
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:46.912651Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "ended": null,
            "validated": null,
            "flowType": "CompleteCurrentMoveToNext"
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": "2026-12-12T21:27:47.118603Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "orgId": null,
          "authenticationLevel": 3,
          "endUserSystemId": null,
          "nationalIdentityNumber": "01019050188",
          "systemUserId": null,
          "systemUserOwnerOrgNo": null,
          "systemUserName": null
        },
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.118603Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "ended": null,
            "validated": null,
            "flowType": "CompleteCurrentMoveToNext"
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 801: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+33 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.27430275c28537ac.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-27430275c28537ac-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJkOWViZjEzNTkyNDFlNTMzNmQyMDg2MjI5YTQyNjU5OSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYjhjYWNmYTQtN2U1Zi00YzA1LTk2YTYtMjViMzI1M2E2YTZhIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 802: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+35 ms, took 3.6 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "d9ebf1359241e5336d2086229a426599", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "b8cacfa4-7e5f-4c05-96a6-25b3253a6a6a", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1495
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-75c8-ae92-f20b16afeec5
if-instance-version-match: 7
if-process-state-version-match: 5
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.55a1253beda9dc2c.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-55a1253beda9dc2c-01
```

Request body:
```json
{
  "expectedProcessStatus": "processing",
  "createDataElements": [],
  "updateDataElements": [],
  "deleteDataElements": [],
  "deleteInstance": null,
  "dataValues": {},
  "presentationTexts": {},
  "addCompleteConfirmation": false,
  "processState": {
    "state": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.118603Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "created": "2026-12-12T21:27:47.118603Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:46.912651Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "created": "2026-12-12T21:27:47.118603Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.118603Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.118603Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "status": {
      "isArchived": false,
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.145854Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 803: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CleanupGeneratedFromTask

+40 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-773c-a0f4-496728a15931
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-fda6114b87b8d516-01
workflow-id: 01a26c27-a4bb-7548-9625-79b99c962dab
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CleanupGeneratedFromTask",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": null,
  "workflowId": "01a26c27-a4bb-7548-9625-79b99c962dab",
  "mailbox": null,
  "stepId": "01a26c27-a4bb-773c-a0f4-496728a15931",
  "executionReferenceTime": "2026-12-12T21:27:47.130869+00:00",
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1492203+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 804: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommonTaskInitialization

+42 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-7cfb-ac86-085a472b72cb
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-a033193908884174-01
workflow-id: 01a26c27-a4bb-7548-9625-79b99c962dab
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CommonTaskInitialization",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": "<JSON string, decoded below>",
  "workflowId": "01a26c27-a4bb-7548-9625-79b99c962dab",
  "mailbox": null,
  "stepId": "01a26c27-a4bb-7cfb-ac86-085a472b72cb",
  "executionReferenceTime": "2026-12-12T21:27:47.130869+00:00",
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1513496+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`payload` decoded (on the wire a JSON string):

```json
{
  "$type": "commonTaskInitialization",
  "prefill": null
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 805: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/ExecuteServiceTask

+45 ms, took 11.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4bb-7827-b509-04c1e8101998
namespace: ttd/dotnet-process-app
operation-id: ExecuteServiceTask: 0
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-75e92b6e82f0b715-01
workflow-id: 01a26c27-a4bb-7548-9625-79b99c962dab
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "ExecuteServiceTask",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": "<JSON string, decoded below>",
  "workflowId": "01a26c27-a4bb-7548-9625-79b99c962dab",
  "mailbox": null,
  "stepId": "01a26c27-a4bb-7827-b509-04c1e8101998",
  "executionReferenceTime": "2026-12-12T21:27:47.130869+00:00",
  "state": "<signed state, 3634 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:37:47.1538828+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`payload` decoded (on the wire a JSON string):

```json
{
  "$type": "executeServiceTask",
  "serviceTaskType": "pdf",
  "itemIndex": 0
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 4998 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=9, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 806: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+45 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.03fb7ab455d8e1cb.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-03fb7ab455d8e1cb-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhMDUwY2E3NTM0ZDU2NDg2NTQyMmQwY2E3NTQ1OWM1ZSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNzNkMDNjMjMtZDNhZC00MWUzLWI0MTQtYjAxNzI1MDJlNWEwIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 807: App -> PDF: POST /pdf

+47 ms, took 0.2 ms, target `http://pdf.local.altinn.cloud:8000`, auth: none

Request headers:
```
content-length: 1929
content-type: application/json; charset=utf-8
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.1ec1950a5d23e534.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-1ec1950a5d23e534-01
```

Request body:
```json
{
  "url": "http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/Task_Pdf?pdf=1&lang=nb&task=Task_1",
  "options": {
    "displayHeaderFooter": false,
    "headerTemplate": "<div/>",
    "footerTemplate": "<div/>",
    "printBackground": true,
    "format": "A4",
    "margin": {
      "top": "0.75in",
      "left": "0.75in",
      "bottom": "0.75in",
      "right": "0.75in"
    }
  },
  "setJavaScriptEnabled": true,
  "waitFor": "#readyForPrint",
  "cookies": [
    {
      "name": "altinn-telemetry-traceparent",
      "value": "00-7aca89b6449ba996c04fd0eeb2db4e1a-22f3089e432d3f22-01",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    },
    {
      "name": "AltinnStudioRuntime",
      "value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhMDUwY2E3NTM0ZDU2NDg2NTQyMmQwY2E3NTQ1OWM1ZSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNzNkMDNjMjMtZDNhZC00MWUzLWI0MTQtYjAxNzI1MDJlNWEwIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    }
  ]
}
```

Response **200**, content-type `application/pdf`:

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 808: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+48 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.1ca24c842faebf48.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-1ca24c842faebf48-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI1YzNjNGQ5ZDAzYjliNGFjOTRlZTBmMjc3NWI2MzUwOCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZGRjZTBkNGEtZDcyNS00MGE2LWJkNTgtMjc1NzNlYTFkZWU2IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 809: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+49 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "5c3c4d9d03b9b4ac94ee0f2775b63508", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "ddce0d4a-d725-40a6-bd58-27573ea1dee6", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1402
content-type: multipart/form-data; boundary="7259504a-8a13-4c35-a6c4-80641693ad3d"
idempotency-key: 01a26c27-a4bb-7827-b509-04c1e8101998
if-instance-version-match: 8
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.473a921a8fd3efde.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-473a921a8fd3efde-01
```

Request body:
```
--7259504a-8a13-4c35-a6c4-80641693ad3d
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","refs":null,"generatedFromTask":"Task_Pdf","metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--7259504a-8a13-4c35-a6c4-80641693ad3d
Content-Type: application/pdf
Content-Disposition: form-data; name=create-0; filename=Kvittering.pdf; filename*=utf-8''Kvittering.pdf

%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>
endobj
4 0 obj
<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>
endobj
5 0 obj
<< /Length 58 >>
stream
BT /F1 24 Tf 72 769 Td (Minimal PDF without content) Tj ET
endstream
endobj
xref
0 6
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000241 00000 n 
0000000311 00000 n 
trailer
<< /Size 6 /Root 1 0 R >>
startxref
419
%%EOF

--7259504a-8a13-4c35-a6c4-80641693ad3d--

```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.118603Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "status": {
      "isArchived": false,
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "8d993945-6d65-479a-b032-8bc542d4aec8",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6TXd26NgbBiQ_5ZTQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/8d993945-6d65-479a-b032-8bc542d4aec8"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6TXd26NgbBiQ_5ZTQ",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [
          {
            "value": "Task_Pdf",
            "relation": "GeneratedFrom",
            "valueType": "Task"
          }
        ],
        "created": "2026-12-12T21:27:47.159938Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.159938Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.159938Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "8d993945-6d65-479a-b032-8bc542d4aec8"
  ],
  "replayed": false
}
```


### seq 810: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+53 ms, took 3.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a4bb7548962579b99c962dab
request-id: |7aca89b6449ba996c04fd0eeb2db4e1a.87fdc7557a5a4886.
traceparent: 00-7aca89b6449ba996c04fd0eeb2db4e1a-87fdc7557a5a4886-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_Pdf",
    "processNextSourceFlow": "3",
    "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
  },
  "context": {
    "actor": {
      "userId": 30001,
      "authenticationLevel": 3,
      "nationalIdentityNumber": "01019050188",
      "language": "nb"
    },
    "org": "ttd",
    "app": "dotnet-process-app",
    "instanceOwnerPartyId": 530001,
    "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6IjEwYjdkMjI5LTRlZTAtNDFlMi1hODI0LWJjZDBkZTIzMTI4MiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiRGVsZXRlRGF0YU9uUHJvY2Vzc0VuZCIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg2N30.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Task_Pdf -> EndEvent_1",
      "steps": [
        {
          "operationId": "CommonTaskFinalization",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CommonTaskFinalization",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": {
            "processNextElement": "Task_Pdf"
          }
        },
        {
          "operationId": "CommitProcessState",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "CommitProcessState",
              "payload": {
                "$type": "processStateChange",
                "processStateChange": {
                  "oldProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:27:47.118603Z",
                      "elementId": "Task_Pdf",
                      "name": "PDF",
                      "altinnTaskType": "pdf",
                      "ended": null,
                      "validated": null,
                      "flowType": "CompleteCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "newProcessState": {
                    "started": "2026-12-12T21:27:46.909399Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": null,
                    "ended": "2026-12-12T21:27:47.130869Z",
                    "endEvent": "EndEvent_1"
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.130869Z",
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": {
                        "userId": 30001,
                        "orgId": null,
                        "authenticationLevel": 3,
                        "endUserSystemId": null,
                        "nationalIdentityNumber": "01019050188",
                        "systemUserId": null,
                        "systemUserOwnerOrgNo": null,
                        "systemUserName": null
                      },
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:27:47.118603Z",
                          "elementId": "Task_Pdf",
                          "name": "PDF",
                          "altinnTaskType": "pdf",
                          "ended": null,
                          "validated": null,
                          "flowType": "CompleteCurrentMoveToNext"
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.130869Z",
                      "eventType": "process_EndEvent",
                      "instanceOwnerPartyId": "530001",
                      "user": {
                        "userId": 30001,
                        "orgId": null,
                        "authenticationLevel": 3,
                        "endUserSystemId": null,
                        "nationalIdentityNumber": "01019050188",
                        "systemUserId": null,
                        "systemUserOwnerOrgNo": null,
                        "systemUserName": null
                      },
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:47.130869Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.130869Z",
                      "eventType": "Submited",
                      "instanceOwnerPartyId": "530001",
                      "user": {
                        "userId": 30001,
                        "orgId": null,
                        "authenticationLevel": 3,
                        "endUserSystemId": null,
                        "nationalIdentityNumber": "01019050188",
                        "systemUserId": null,
                        "systemUserOwnerOrgNo": null,
                        "systemUserName": null
                      },
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:46.909399Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:47.130869Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    }
                  ]
                }
              }
            }
          },
          "retryStrategy": null,
          "labels": null
        },
        {
          "operationId": "DeleteDataOnProcessEnd",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "DeleteDataOnProcessEnd",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": null
        },
        {
          "operationId": "ReleaseProcessingStatus",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "ReleaseProcessingStatus",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": null
        }
      ],
      "startAt": null,
      "state": "<signed state, 4998 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=9, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a4bb-7548-9625-79b99c962dab"
      ],
      "links": null,
      "dependsOnHeads": true,
      "isHead": null,
      "mailbox": null
    }
  ]
}
```

Response **201**, content-type `application/json; charset=utf-8`:

```json
{
  "workflows": [
    {
      "ref": null,
      "databaseId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 811: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommonTaskFinalization

+60 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-7bb1-a7dc-43c277b0f750
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-316d313564e0901629237a83ad1b3647-aa2dea9fb18a0356-01
workflow-id: 01a26c27-a4da-7098-aef0-50996cb8a7da
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CommonTaskFinalization",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": null,
  "workflowId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
  "mailbox": null,
  "stepId": "01a26c27-a4da-7bb1-a7dc-43c277b0f750",
  "executionReferenceTime": "2026-12-12T21:27:47.162795+00:00",
  "state": "<signed state, 4998 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=9, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.16875+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 4998 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=9, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 812: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommitProcessState

+62 ms, took 6.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-74f0-b72f-cf05a05afc56
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-316d313564e0901629237a83ad1b3647-5c72ea487989adb1-01
workflow-id: 01a26c27-a4da-7098-aef0-50996cb8a7da
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "CommitProcessState",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": "<JSON string, decoded below>",
  "workflowId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
  "mailbox": null,
  "stepId": "01a26c27-a4da-74f0-b72f-cf05a05afc56",
  "executionReferenceTime": "2026-12-12T21:27:47.162795+00:00",
  "state": "<signed state, 4998 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=9, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1709168+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`payload` decoded (on the wire a JSON string):

```json
{
  "$type": "processStateChange",
  "processStateChange": {
    "oldProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.118603Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "newProcessState": {
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": null,
      "ended": "2026-12-12T21:27:47.130869Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "orgId": null,
          "authenticationLevel": 3,
          "endUserSystemId": null,
          "nationalIdentityNumber": "01019050188",
          "systemUserId": null,
          "systemUserOwnerOrgNo": null,
          "systemUserName": null
        },
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.118603Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "ended": null,
            "validated": null,
            "flowType": "CompleteCurrentMoveToNext"
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "orgId": null,
          "authenticationLevel": 3,
          "endUserSystemId": null,
          "nationalIdentityNumber": "01019050188",
          "systemUserId": null,
          "systemUserOwnerOrgNo": null,
          "systemUserName": null
        },
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:47.130869Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataId": null,
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "orgId": null,
          "authenticationLevel": 3,
          "endUserSystemId": null,
          "nationalIdentityNumber": "01019050188",
          "systemUserId": null,
          "systemUserOwnerOrgNo": null,
          "systemUserName": null
        },
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:47.130869Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 4782 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.130869Z, instanceVersion=10, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 813: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+62 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |316d313564e0901629237a83ad1b3647.bb5cf91b60258ce2.
traceparent: 00-316d313564e0901629237a83ad1b3647-bb5cf91b60258ce2-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5OTEwYmU4YmJhNmE2NzNmNDNjZWYyNzZkYjA5YmExMiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMmIyNTk1MzctYzhkYi00Mjg2LWEyMDItOGJmMzQ1ODdiMDBlIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 814: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+64 ms, took 4.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9910be8bba6a673f43cef276db09ba12", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2b259537-c8db-4286-a202-8bf34587b00e", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1676
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-74f0-b72f-cf05a05afc56
if-instance-version-match: 9
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |316d313564e0901629237a83ad1b3647.1b5a763dbf6e065a.
traceparent: 00-316d313564e0901629237a83ad1b3647-1b5a763dbf6e065a-01
```

Request body:
```json
{
  "expectedProcessStatus": "processing",
  "createDataElements": [],
  "updateDataElements": [],
  "deleteDataElements": [],
  "deleteInstance": null,
  "dataValues": {},
  "presentationTexts": {},
  "addCompleteConfirmation": false,
  "processState": {
    "state": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:47.130869Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.118603Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:47.130869Z",
          "endEvent": "EndEvent_1"
        }
      },
      {
        "instanceId": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
        "created": "2026-12-12T21:27:47.130869Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.909399Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:47.130869Z",
          "endEvent": "EndEvent_1"
        }
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:47.130869Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:47.130869Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "8d993945-6d65-479a-b032-8bc542d4aec8",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6TXd26NgbBiQ_5ZTQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/8d993945-6d65-479a-b032-8bc542d4aec8"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6TXd26NgbBiQ_5ZTQ",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [
          {
            "value": "Task_Pdf",
            "relation": "GeneratedFrom",
            "valueType": "Task"
          }
        ],
        "created": "2026-12-12T21:27:47.159938Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.159938Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.174921Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 815: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+64 ms, took 1.5 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f35a6761e1da44b73533a748af15b465.961081739421c0b4.
traceparent: 00-f35a6761e1da44b73533a748af15b465-961081739421c0b4-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "10b7d229-4ee0-41e2-a824-bcd0de231282",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "stepsCompleted": 1,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:27:47.162795+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.1747885+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:47.164606+00:00"
}
```


### seq 816: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/DeleteDataOnProcessEnd

+70 ms, took 0.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-7d81-a68d-7b5b1a801b07
namespace: ttd/dotnet-process-app
operation-id: DeleteDataOnProcessEnd
traceparent: 00-316d313564e0901629237a83ad1b3647-a40adfd78993f89e-01
workflow-id: 01a26c27-a4da-7098-aef0-50996cb8a7da
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "DeleteDataOnProcessEnd",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": null,
  "workflowId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
  "mailbox": null,
  "stepId": "01a26c27-a4da-7d81-a68d-7b5b1a801b07",
  "executionReferenceTime": "2026-12-12T21:27:47.162795+00:00",
  "state": "<signed state, 4782 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.130869Z, instanceVersion=10, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1791516+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 4782 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.130869Z, instanceVersion=10, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 817: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/ReleaseProcessingStatus

+73 ms, took 5.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-7fc3-a6d7-19dbab1ac287
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-316d313564e0901629237a83ad1b3647-18c76397e915678e-01
workflow-id: 01a26c27-a4da-7098-aef0-50996cb8a7da
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

Request body:
```json
{
  "commandKey": "ReleaseProcessingStatus",
  "actor": {
    "userId": 30001,
    "authenticationLevel": 3,
    "nationalIdentityNumber": "01019050188",
    "language": "nb"
  },
  "payload": null,
  "workflowId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
  "mailbox": null,
  "stepId": "01a26c27-a4da-7fc3-a6d7-19dbab1ac287",
  "executionReferenceTime": "2026-12-12T21:27:47.162795+00:00",
  "state": "<signed state, 4782 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.130869Z, instanceVersion=10, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.1818008+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 4786 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=None, Ended=2026-12-12T21:27:47.130869Z, instanceVersion=11, processStateVersion=8, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 818: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+73 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |316d313564e0901629237a83ad1b3647.7646169a01673fcb.
traceparent: 00-316d313564e0901629237a83ad1b3647-7646169a01673fcb-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxYTA5NmM5YTNiOWIyZGUwZmE1OWI0MWYzZWNkOTcwNCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMDUzZjU2OTUtMzk2OC00Zjc5LTkzZWEtODY1M2RkMGMyYWMwIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 819: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+75 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "1a096c9a3b9b2de0fa59b41f3ecd9704", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "053f5695-3968-4f79-93ea-8653dd0c2ac0", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 388
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a4da-7fc3-a6d7-19dbab1ac287
if-instance-version-match: 10
if-process-state-version-match: 7
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |316d313564e0901629237a83ad1b3647.1a4f0f39de470829.
traceparent: 00-316d313564e0901629237a83ad1b3647-1a4f0f39de470829-01
```

Request body:
```json
{
  "expectedProcessStatus": "processing",
  "createDataElements": [],
  "updateDataElements": [],
  "deleteDataElements": [],
  "deleteInstance": null,
  "dataValues": {},
  "presentationTexts": {},
  "addCompleteConfirmation": false,
  "processState": {
    "state": {
      "status": "idle",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:47.130869Z",
      "endEvent": "EndEvent_1"
    },
    "events": []
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:47.130869Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:47.130869Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "8d993945-6d65-479a-b032-8bc542d4aec8",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6TXd26NgbBiQ_5ZTQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/8d993945-6d65-479a-b032-8bc542d4aec8"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6TXd26NgbBiQ_5ZTQ",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [
          {
            "value": "Task_Pdf",
            "relation": "GeneratedFrom",
            "valueType": "Task"
          }
        ],
        "created": "2026-12-12T21:27:47.159938Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.159938Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.185795Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 820: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+115 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f35a6761e1da44b73533a748af15b465.3fa05b3e908e65de.
traceparent: 00-f35a6761e1da44b73533a748af15b465-3fa05b3e908e65de-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "10b7d229-4ee0-41e2-a824-bcd0de231282",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a4da-7098-aef0-50996cb8a7da",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:27:47.162795+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.2259692+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:47.164606+00:00"
}
```


### seq 821: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=10b7d229-4ee0-41e2-a824-bcd0de231282

+117 ms, took 5.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f35a6761e1da44b73533a748af15b465.f7d4008c63d7e764.
traceparent: 00-f35a6761e1da44b73533a748af15b465-f7d4008c63d7e764-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 82562 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c27-a4da-70'`)


### seq 822: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+124 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f35a6761e1da44b73533a748af15b465.627da6ec5ef217e0.
traceparent: 00-f35a6761e1da44b73533a748af15b465-627da6ec5ef217e0-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2331 bytes, JSON, same kind shown in full in C-01-create.md)

