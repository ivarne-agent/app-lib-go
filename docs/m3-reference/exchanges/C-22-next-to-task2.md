# C-14 PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb

Run C, step `C-22-next-to-task2`, proxy seq 866, started 22:27:47.371, took 72 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-efbceecb736d9130-01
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
date: Sat, 12 Dec 2026 21:27:47 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "currentTask": {
    "actions": {
      "read": true,
      "write": true,
      "confirm": true,
      "reject": true
    },
    "userActions": [
      {
        "id": "read",
        "authorized": true,
        "type": "ProcessAction"
      },
      {
        "id": "write",
        "authorized": true,
        "type": "ProcessAction"
      },
      {
        "id": "confirm",
        "authorized": true,
        "type": "ProcessAction"
      },
      {
        "id": "reject",
        "authorized": true,
        "type": "ProcessAction"
      }
    ],
    "read": true,
    "write": true,
    "elementType": "Task",
    "flow": 3,
    "started": "2026-12-12T21:27:47.380892Z",
    "elementId": "Task_2",
    "name": "Bekreftelse",
    "altinnTaskType": "confirmation",
    "ended": null,
    "validated": null,
    "flowType": "CompleteCurrentMoveToNext"
  },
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
  "started": "2026-12-12T21:27:47.273555Z",
  "startEvent": "StartEvent_1",
  "ended": null,
  "endEvent": null
}
```


## Calls while handling it (26)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 867 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 868 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 869 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 870 | 4 | 1 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 871 | 6 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 872 | 8 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 873 | 9 | 3 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 874 | 12 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 875 | 14 | 10 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 876 | 15 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 877 | 16 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 878 | 20 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 879 | 28 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 880 | 30 | 6 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 881 | 31 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 882 | 32 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 883 | 38 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 884 | 40 | 8 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 885 | 50 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 886 | 50 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 887 | 52 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 888 | 62 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 889 | 64 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 890 | 67 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 891 | 68 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 892 | 69 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 867: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+1 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.9d9996463f49344d.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-9d9996463f49344d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1571 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 868: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2519
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.b7f25bc0889c182b.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-b7f25bc0889c182b-01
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


### seq 869: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+3 ms, took 1.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.94972b9bab564d23.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-94972b9bab564d23-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6Whf6qf9PujLM6lQw"
```

```json
{
  "navn": "Lise",
  "etternavn": null,
  "alder": null,
  "harKommentar": "ja",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "L",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 870: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+4 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.3f7efeab93be4bd4.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-3f7efeab93be4bd4-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI3ZmNlMTkxOWEyMjRkZDkxZWQ4YjdiZjc5ODI1M2RkYiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMjIxNmM2M2YtZjkxNi00ZjgzLTgwZWUtNzhjOTc4ODcwYWNkIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 871: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+6 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "7fce1919a224dd91ed8b7bf798253ddb", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2216c63f-f916-4f83-80ee-78c978870acd", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.d0461b2c67978ce6.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-d0461b2c67978ce6-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6Whf6qf9PujLM6lQw"
```

```json
{
  "navn": "Lise",
  "etternavn": null,
  "alder": null,
  "harKommentar": "ja",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "L",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 872: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+8 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.17c31b9927355ab3.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-17c31b9927355ab3-01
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


### seq 873: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+9 ms, took 3.5 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-ab840711bca54e3094d1e3fbc862a34c-6
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.bf9abc0d833b3e05.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-bf9abc0d833b3e05-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_2",
    "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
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
    "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6ImFiODQwNzExLWJjYTUtNGUzMC05NGQxLWUzZmJjODYyYTM0YyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4Njd9.<sig>"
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:47.274272Z",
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": null,
                      "elementId": "Task_2",
                      "name": "Bekreftelse",
                      "altinnTaskType": "confirmation",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:47.274272Z",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": null,
                          "elementId": "Task_2",
                          "name": "Bekreftelse",
                          "altinnTaskType": "confirmation",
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
      "state": "<signed state, 3636 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-a5b5-72ed-993a-b404a2e8f1a2",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 874: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+12 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.7e0d36ea7fb4bd81.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-7e0d36ea7fb4bd81-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a5b5-72ed-993a-b404a2e8f1a2",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:27:47.380892+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.3851138+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.38231+00:00"
}
```


### seq 875: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/AcquireProcessingStatus

+14 ms, took 10.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5b5-73f8-b02d-e6c6d4f54df8
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-c93d0505f4b424735497abeaee6d18f2-af96cb0d4d828013-01
workflow-id: 01a26c27-a5b5-72ed-993a-b404a2e8f1a2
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
  "workflowId": "01a26c27-a5b5-72ed-993a-b404a2e8f1a2",
  "mailbox": null,
  "stepId": "01a26c27-a5b5-73f8-b02d-e6c6d4f54df8",
  "executionReferenceTime": "2026-12-12T21:27:47.380892+00:00",
  "state": "<signed state, 3636 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.3852933+00:00",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.274272Z",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": null,
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": null,
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:47.274272Z",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": null,
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": null,
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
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
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 876: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+15 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c93d0505f4b424735497abeaee6d18f2.70e66de848c10603.
traceparent: 00-c93d0505f4b424735497abeaee6d18f2-70e66de848c10603-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiNDgxNjIyOTBkZDc4MTQzNGJjYjg1NzIxYmE5NjRkOSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNTlkMjU1OTctZTcwZi00ODg0LWE5M2QtZjZmYzI4NjliNzVkIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 877: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+16 ms, took 3.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "b48162290dd781434bcb85721ba964d9", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "59d25597-e70f-4884-a93d-f6fc2869b75d", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5b5-73f8-b02d-e6c6d4f54df8
if-instance-version-match: 6
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c93d0505f4b424735497abeaee6d18f2.7038a79d6e0cccda.
traceparent: 00-c93d0505f4b424735497abeaee6d18f2-7038a79d6e0cccda-01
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.274272Z",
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
    "id": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c"
    },
    "visibleAfter": "2026-12-12T21:27:47.2754124Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.274272Z",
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
        "id": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6Whf6qf9PujLM6lQw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 160,
        "blobVersionId": "AaJsJ6Whf6qf9PujLM6lQw",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.361754Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.389772Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 878: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+20 ms, took 3.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a5b572ed993ab404a2e8f1a2
request-id: |c93d0505f4b424735497abeaee6d18f2.f6b3886eb14cfbfc.
traceparent: 00-c93d0505f4b424735497abeaee6d18f2-f6b3886eb14cfbfc-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_2",
    "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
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
    "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6ImFiODQwNzExLWJjYTUtNGUzMC05NGQxLWUzZmJjODYyYTM0YyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiUmVsZWFzZVByb2Nlc3NpbmdTdGF0dXMiXSwibmJmIjoxNzk3MTEwODY3fQ.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Task_1 -> Task_2",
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:47.274272Z",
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:27:47.380892Z",
                      "elementId": "Task_2",
                      "name": "Bekreftelse",
                      "altinnTaskType": "confirmation",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.380892Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:47.274272Z",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.380892Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:27:47.380892Z",
                          "elementId": "Task_2",
                          "name": "Bekreftelse",
                          "altinnTaskType": "confirmation",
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
            "processNextElement": "Task_2"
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
            "processNextElement": "Task_2"
          }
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
      "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a5b5-72ed-993a-b404a2e8f1a2"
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
      "databaseId": "01a26c27-a5c0-7780-859b-d0bae686912e",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 879: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskFinalization

+28 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-7f23-a8c9-c6be4a4350e6
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-398c104b4872e5ea-01
workflow-id: 01a26c27-a5c0-7780-859b-d0bae686912e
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
  "workflowId": "01a26c27-a5c0-7780-859b-d0bae686912e",
  "mailbox": null,
  "stepId": "01a26c27-a5c0-7f23-a8c9-c6be4a4350e6",
  "executionReferenceTime": "2026-12-12T21:27:47.392502+00:00",
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.3990976+00:00",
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
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 880: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommitProcessState

+30 ms, took 6.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-737b-91a5-ef5f359d2af5
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-b8ce41fce66307b0-01
workflow-id: 01a26c27-a5c0-7780-859b-d0bae686912e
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
  "workflowId": "01a26c27-a5c0-7780-859b-d0bae686912e",
  "mailbox": null,
  "stepId": "01a26c27-a5c0-737b-91a5-ef5f359d2af5",
  "executionReferenceTime": "2026-12-12T21:27:47.392502+00:00",
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.401522+00:00",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.274272Z",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.380892Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.380892Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:47.274272Z",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.380892Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.380892Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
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
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 881: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+31 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |2ee467b49ffedfc2fa918e994efde8ea.32b420671cb38a90.
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-32b420671cb38a90-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJmZGVhYTY2MzFiNDQ4NGRlZGU0MzFhM2ZhYzkxNDA5MSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZjlkYjAxNWQtMmNkOS00N2NlLTgzZmItMTU3Yzk2MmU1Nzg1IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 882: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+32 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "fdeaa6631b4484dede431a3fac914091", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "f9db015d-2cd9-47ce-83fb-157c962e5785", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1525
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-737b-91a5-ef5f359d2af5
if-instance-version-match: 7
if-process-state-version-match: 5
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |2ee467b49ffedfc2fa918e994efde8ea.5b7b6bc82e9340b3.
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-5b7b6bc82e9340b3-01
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.380892Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.380892Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:47.274272Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.380892Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:47.380892Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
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
    "id": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c"
    },
    "visibleAfter": "2026-12-12T21:27:47.2754124Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.380892Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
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
        "id": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6Whf6qf9PujLM6lQw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 160,
        "blobVersionId": "AaJsJ6Whf6qf9PujLM6lQw",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.361754Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.405712Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 883: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CleanupGeneratedFromTask

+38 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-753f-b4a9-ff3876fb7599
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-6b1a754a4896f3cb-01
workflow-id: 01a26c27-a5c0-7780-859b-d0bae686912e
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
  "workflowId": "01a26c27-a5c0-7780-859b-d0bae686912e",
  "mailbox": null,
  "stepId": "01a26c27-a5c0-753f-b4a9-ff3876fb7599",
  "executionReferenceTime": "2026-12-12T21:27:47.392502+00:00",
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.4091466+00:00",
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
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 884: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskInitialization

+40 ms, took 8.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-7f02-9736-fa908a8eb9b7
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-0f65a46f888ee0e4-01
workflow-id: 01a26c27-a5c0-7780-859b-d0bae686912e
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
  "workflowId": "01a26c27-a5c0-7780-859b-d0bae686912e",
  "mailbox": null,
  "stepId": "01a26c27-a5c0-7f02-9736-fa908a8eb9b7",
  "executionReferenceTime": "2026-12-12T21:27:47.392502+00:00",
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.411389+00:00",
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
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 885: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/ReleaseProcessingStatus

+50 ms, took 5.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-7db8-89b1-677ca57e73e4
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-12b9db7fe045452c-01
workflow-id: 01a26c27-a5c0-7780-859b-d0bae686912e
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
  "workflowId": "01a26c27-a5c0-7780-859b-d0bae686912e",
  "mailbox": null,
  "stepId": "01a26c27-a5c0-7db8-89b1-677ca57e73e4",
  "executionReferenceTime": "2026-12-12T21:27:47.392502+00:00",
  "state": "<signed state, 3656 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.4211436+00:00",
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
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=9, processStateVersion=7, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 886: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+50 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |2ee467b49ffedfc2fa918e994efde8ea.e1f368d18ce0e135.
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-e1f368d18ce0e135-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzYzI3OWQ4YjRkMWFlMzU0MzEyZjc2YTU3NGQ4YjY1NCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZWE0ZmI3YzUtNzZkOC00NmY3LWEwMDQtYmU5MjE3NTIzNjU1IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 887: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+52 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "3c279d8b4d1ae354312f76a574d8b654", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "ea4fb7c5-76d8-46f7-a004-be9217523655", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a5c0-7db8-89b1-677ca57e73e4
if-instance-version-match: 8
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |2ee467b49ffedfc2fa918e994efde8ea.ebfb293c8b8f4802.
traceparent: 00-2ee467b49ffedfc2fa918e994efde8ea-ebfb293c8b8f4802-01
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.380892Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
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
    "id": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c"
    },
    "visibleAfter": "2026-12-12T21:27:47.2754124Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:47.380892Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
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
        "id": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6Whf6qf9PujLM6lQw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 160,
        "blobVersionId": "AaJsJ6Whf6qf9PujLM6lQw",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.361754Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.425272Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 888: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+62 ms, took 1.5 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.808d7191a60ba2f5.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-808d7191a60ba2f5-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a5c0-7780-859b-d0bae686912e",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.392502+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.4351988+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.394493+00:00"
}
```


### seq 889: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=ab840711-bca5-4e30-94d1-e3fbc862a34c

+64 ms, took 2.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.d961b56a5b0d78a1.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-d961b56a5b0d78a1-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(summarised)
```json
{
  "summary_of": "3 workflow(s); full record in engine-records/",
  "workflowKeys": [
    "collectionKey",
    "createdAt",
    "databaseId",
    "executionStartedAt",
    "idempotencyKey",
    "initialState",
    "labels",
    "namespace",
    "operationId",
    "overallStatus",
    "role",
    "steps",
    "updatedAt"
  ],
  "workflows": [
    {
      "operationId": "Process next: Task_1 -> Task_2",
      "overallStatus": "Completed",
      "role": "Primary",
      "idempotencyKey": "process-next-dependent-01a26c27a5b572ed993ab404a2e8f1a2",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:47.392502+00:00",
      "updatedAt": "2026-12-12T21:27:47.428382+00:00",
      "steps": [
        "0: CommonTaskFinalization Completed retries=0 defers=0",
        "1: CommitProcessState Completed retries=0 defers=0",
        "2: CleanupGeneratedFromTask Completed retries=0 defers=0",
        "3: CommonTaskInitialization Completed retries=0 defers=0",
        "4: ReleaseProcessingStatus Completed retries=0 defers=0"
      ]
    },
    {
      "operationId": "Process next: Mark instance as processing",
      "overallStatus": "Completed",
      "role": "Primary",
      "idempotencyKey": "process-next-operation-ab840711bca54e3094d1e3fbc862a34c-6",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:47.380892+00:00",
      "updatedAt": "2026-12-12T21:27:47.396914+00:00",
      "steps": [
        "0: AcquireProcessingStatus Completed retries=0 defers=0"
      ]
    },
    {
      "operationId": "Process next: StartEvent_1 -> Task_1",
      "overallStatus": "Completed",
      "role": "Primary",
      "idempotencyKey": "process-next-operation-ab840711bca54e3094d1e3fbc862a34c-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:47.279461+00:00",
      "updatedAt": "2026-12-12T21:27:47.317873+00:00",
      "steps": [
        "0: AcquireProcessingStatus Completed retries=0 defers=0",
        "1: CommitProcessState Completed retries=0 defers=0",
        "2: CleanupGeneratedFromTask Completed retries=0 defers=0",
        "3: CommonTaskInitialization Completed retries=0 defers=0",
        "4: ReleaseProcessingStatus Completed retries=0 defers=0"
      ]
    }
  ],
  "pageSize": 25,
  "totalCount": 3,
  "nextCursor": null
}
```


### seq 890: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+67 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.01273566fe61fb2a.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-01273566fe61fb2a-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1585 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 891: App -> PDP: POST /authorization/api/v1/decision

+68 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 3269
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.54f065cf23d5355f.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-54f065cf23d5355f-01
x-forwarded-for: 10.89.1.1
```

Request body:
(3269 bytes, JSON, same kind shown in full in C-01-create.md)

Response **200**, content-type `application/json`:

(2460 bytes, JSON, same kind shown in full in C-02-get-process.md)


### seq 892: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+69 ms, took 3.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c187171b6c1f7542ab1f7cc23d9b63ec.ccdee2f1e01f39a7.
traceparent: 00-c187171b6c1f7542ab1f7cc23d9b63ec-ccdee2f1e01f39a7-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a5c0-7780-859b-d0bae686912e",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.392502+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.443646+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.394493+00:00"
}
```

