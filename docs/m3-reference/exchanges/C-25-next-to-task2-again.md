# C-17 PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb

Run C, step `C-25-next-to-task2-again`, proxy seq 926, started 22:27:47.542, took 73 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-434c6ae7a17a4543-01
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
    "flow": 5,
    "started": "2026-12-12T21:27:47.55215Z",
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
| 927 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 928 | 3 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 929 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 930 | 5 | 1 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 931 | 7 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 932 | 9 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 933 | 9 | 3 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 934 | 13 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 935 | 15 | 11 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 936 | 16 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 937 | 18 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 938 | 23 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 939 | 30 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 940 | 33 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 941 | 34 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 942 | 35 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 943 | 42 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 944 | 44 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 945 | 47 | 7 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 946 | 47 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 947 | 49 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 948 | 62 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 949 | 64 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 950 | 68 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 951 | 70 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 952 | 70 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 927: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+1 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.21d49b5603f2c014.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-21d49b5603f2c014-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1574 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 928: App -> PDP: POST /authorization/api/v1/decision

+3 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2519
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.030562a499ced77e.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-030562a499ced77e-01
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


### seq 929: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+3 ms, took 1.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.028a37910653fb3b.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-028a37910653fb3b-01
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


### seq 930: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+5 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.49f814b5fa48a3dd.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-49f814b5fa48a3dd-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2OTRjOWRjMzllZTNhYjgzMzY0ODU5MGU0MzczMDE3ZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYzYwNWE2YzgtMWNiNS00ZTkxLWFmY2ItZDUyNWQ2ZTZhZWI5IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 931: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+7 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "694c9dc39ee3ab833648590e4373017d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "c605a6c8-1cb5-4e91-afcb-d525d6e6aeb9", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.1f7c359a77468e82.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-1f7c359a77468e82-01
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


### seq 932: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+9 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.c62083e27d72c1ac.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-c62083e27d72c1ac-01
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


### seq 933: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+9 ms, took 3.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-ab840711bca54e3094d1e3fbc862a34c-12
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.e7818f134360702e.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-e7818f134360702e-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "4",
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
                      "flow": 4,
                      "started": "2026-12-12T21:27:47.469413Z",
                      "elementId": "Task_1",
                      "name": "Utfylling",
                      "altinnTaskType": "data",
                      "ended": null,
                      "validated": null,
                      "flowType": "AbandonCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "newProcessState": {
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 5,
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
                          "flow": 4,
                          "started": "2026-12-12T21:27:47.469413Z",
                          "elementId": "Task_1",
                          "name": "Utfylling",
                          "altinnTaskType": "data",
                          "ended": null,
                          "validated": null,
                          "flowType": "AbandonCurrentMoveToNext"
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
                          "flow": 5,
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
      "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=12, processStateVersion=10, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-a660-72b6-b66e-fa6625685d75",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 934: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+13 ms, took 2.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.9dde8c1a90746c3f.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-9dde8c1a90746c3f-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a660-72b6-b66e-fa6625685d75",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:27:47.55215+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.5568483+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.553544+00:00"
}
```


### seq 935: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/AcquireProcessingStatus

+15 ms, took 11.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a660-72cf-907e-eac9e54c0266
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-3d920561182b191fe47ab16e77284ef6-a61ff62d0f01b974-01
workflow-id: 01a26c27-a660-72b6-b66e-fa6625685d75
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
  "workflowId": "01a26c27-a660-72b6-b66e-fa6625685d75",
  "mailbox": null,
  "stepId": "01a26c27-a660-72cf-907e-eac9e54c0266",
  "executionReferenceTime": "2026-12-12T21:27:47.55215+00:00",
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=12, processStateVersion=10, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5569333+00:00",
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
        "flow": 4,
        "started": "2026-12-12T21:27:47.469413Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "ended": null,
        "validated": null,
        "flowType": "AbandonCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "newProcessState": {
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 5,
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
            "flow": 4,
            "started": "2026-12-12T21:27:47.469413Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "ended": null,
            "validated": null,
            "flowType": "AbandonCurrentMoveToNext"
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
            "flow": 5,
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
  "state": "<signed state, 3652 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=13, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 936: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+16 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |3d920561182b191fe47ab16e77284ef6.f7ee52799675bc07.
traceparent: 00-3d920561182b191fe47ab16e77284ef6-f7ee52799675bc07-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIyOWNjMzRiODMxMGFiZmI0NzVmYmVhZmY0NTgxNGY1MSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMWE0ZWM0YTctMDVkOS00ZmIxLWFlZWMtNjkwNTdhOTM4MzA4IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 937: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+18 ms, took 3.9 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "29cc34b8310abfb475fbeaff45814f51", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "1a4ec4a7-05d9-4fb1-aeec-69057a938308", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 493
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a660-72cf-907e-eac9e54c0266
if-instance-version-match: 12
if-process-state-version-match: 10
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |3d920561182b191fe47ab16e77284ef6.0f89864c795b1906.
traceparent: 00-3d920561182b191fe47ab16e77284ef6-0f89864c795b1906-01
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
        "flow": 4,
        "started": "2026-12-12T21:27:47.469413Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "AbandonCurrentMoveToNext"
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
        "flow": 4,
        "started": "2026-12-12T21:27:47.469413Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "AbandonCurrentMoveToNext"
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
    "lastChanged": "2026-12-12T21:27:47.562201Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 938: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+23 ms, took 3.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a66072b6b66efa6625685d75
request-id: |3d920561182b191fe47ab16e77284ef6.c136361102f822d8.
traceparent: 00-3d920561182b191fe47ab16e77284ef6-c136361102f822d8-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "4",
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
                      "flow": 4,
                      "started": "2026-12-12T21:27:47.469413Z",
                      "elementId": "Task_1",
                      "name": "Utfylling",
                      "altinnTaskType": "data",
                      "ended": null,
                      "validated": null,
                      "flowType": "AbandonCurrentMoveToNext"
                    },
                    "ended": null,
                    "endEvent": null
                  },
                  "newProcessState": {
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 5,
                      "started": "2026-12-12T21:27:47.55215Z",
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
                      "created": "2026-12-12T21:27:47.55215Z",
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
                          "flow": 4,
                          "started": "2026-12-12T21:27:47.469413Z",
                          "elementId": "Task_1",
                          "name": "Utfylling",
                          "altinnTaskType": "data",
                          "ended": null,
                          "validated": null,
                          "flowType": "AbandonCurrentMoveToNext"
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
                      "created": "2026-12-12T21:27:47.55215Z",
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
                          "flow": 5,
                          "started": "2026-12-12T21:27:47.55215Z",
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
      "state": "<signed state, 3652 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=13, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a660-72b6-b66e-fa6625685d75"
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
      "databaseId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 939: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskFinalization

+30 ms, took 1.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-73ed-aa49-c780bb1ad128
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-86cd60ab750f0ff2-01
workflow-id: 01a26c27-a66d-765f-aa6a-896f3ffc5390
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
  "workflowId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
  "mailbox": null,
  "stepId": "01a26c27-a66d-73ed-aa49-c780bb1ad128",
  "executionReferenceTime": "2026-12-12T21:27:47.565455+00:00",
  "state": "<signed state, 3652 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=13, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5719728+00:00",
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
  "state": "<signed state, 3652 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=13, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 940: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommitProcessState

+33 ms, took 7.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-7ff3-a49d-403b208d6005
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-f9bc919980dd3314-01
workflow-id: 01a26c27-a66d-765f-aa6a-896f3ffc5390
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
  "workflowId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
  "mailbox": null,
  "stepId": "01a26c27-a66d-7ff3-a49d-403b208d6005",
  "executionReferenceTime": "2026-12-12T21:27:47.565455+00:00",
  "state": "<signed state, 3652 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=13, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5748302+00:00",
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
        "flow": 4,
        "started": "2026-12-12T21:27:47.469413Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "ended": null,
        "validated": null,
        "flowType": "AbandonCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "newProcessState": {
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 5,
        "started": "2026-12-12T21:27:47.55215Z",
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
        "created": "2026-12-12T21:27:47.55215Z",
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
            "flow": 4,
            "started": "2026-12-12T21:27:47.469413Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "ended": null,
            "validated": null,
            "flowType": "AbandonCurrentMoveToNext"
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
        "created": "2026-12-12T21:27:47.55215Z",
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
            "flow": 5,
            "started": "2026-12-12T21:27:47.55215Z",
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
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 941: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+34 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |ef9f835bf8dcccc94524e74e8b4c8766.dd9c8577f33eb950.
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-dd9c8577f33eb950-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxM2Y1NzBkMzQ4ZDNlNTU3NWViM2ZlNGU5OTI5ODU5YSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZDM3MzEzMTktYjVjYy00ZDdmLTg3MjMtNTc3MWVlYjZhZTllIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 942: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+35 ms, took 4.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "13f570d348d3e5575eb3fe4e9929859a", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "d3731319-b5cc-4d7f-8723-5771eeb6ae9e", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1520
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-7ff3-a49d-403b208d6005
if-instance-version-match: 13
if-process-state-version-match: 11
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ef9f835bf8dcccc94524e74e8b4c8766.531bdcec4b041231.
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-531bdcec4b041231-01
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
        "flow": 5,
        "started": "2026-12-12T21:27:47.55215Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.55215Z",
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
            "flow": 4,
            "started": "2026-12-12T21:27:47.469413Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "AbandonCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.55215Z",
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
            "flow": 5,
            "started": "2026-12-12T21:27:47.55215Z",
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
        "flow": 5,
        "started": "2026-12-12T21:27:47.55215Z",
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
    "lastChanged": "2026-12-12T21:27:47.579766Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 943: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CleanupGeneratedFromTask

+42 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-7220-9dc1-61731e94f5f9
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-0ee71e81eaf7bd1a-01
workflow-id: 01a26c27-a66d-765f-aa6a-896f3ffc5390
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
  "workflowId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
  "mailbox": null,
  "stepId": "01a26c27-a66d-7220-9dc1-61731e94f5f9",
  "executionReferenceTime": "2026-12-12T21:27:47.565455+00:00",
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5839144+00:00",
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
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 944: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskInitialization

+44 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-7b72-906a-a91553423437
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-2b11c393932f0e5f-01
workflow-id: 01a26c27-a66d-765f-aa6a-896f3ffc5390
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
  "workflowId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
  "mailbox": null,
  "stepId": "01a26c27-a66d-7b72-906a-a91553423437",
  "executionReferenceTime": "2026-12-12T21:27:47.565455+00:00",
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5863346+00:00",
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
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 945: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/ReleaseProcessingStatus

+47 ms, took 6.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-78fe-8e6e-801a4b8c9585
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-4367b16d439ac19c-01
workflow-id: 01a26c27-a66d-765f-aa6a-896f3ffc5390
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
  "workflowId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
  "mailbox": null,
  "stepId": "01a26c27-a66d-78fe-8e6e-801a4b8c9585",
  "executionReferenceTime": "2026-12-12T21:27:47.565455+00:00",
  "state": "<signed state, 3667 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.5886306+00:00",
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
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=15, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 946: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+47 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |ef9f835bf8dcccc94524e74e8b4c8766.e8105d0a6f0129cf.
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-e8105d0a6f0129cf-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5ZjdkYTM0OTNlNGFiNDQ4YTBlMTQ5NTM0Yjk1YThkOSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzc2MDZlNGMtNGU3My00NTBkLThmZjQtY2NhZjBiZDNiN2NjIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 947: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+49 ms, took 3.6 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9f7da3493e4ab448a0e149534b95a8d9", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "37606e4c-4e73-450d-8ff4-ccaf0bd3b7cc", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 503
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a66d-78fe-8e6e-801a4b8c9585
if-instance-version-match: 14
if-process-state-version-match: 12
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ef9f835bf8dcccc94524e74e8b4c8766.93c5d56d0092bb1e.
traceparent: 00-ef9f835bf8dcccc94524e74e8b4c8766-93c5d56d0092bb1e-01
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
        "flow": 5,
        "started": "2026-12-12T21:27:47.55215Z",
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
        "flow": 5,
        "started": "2026-12-12T21:27:47.55215Z",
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
    "lastChanged": "2026-12-12T21:27:47.593497Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 948: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+62 ms, took 1.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.c4a82fd60350563d.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-c4a82fd60350563d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.565455+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.6055133+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.567596+00:00"
}
```


### seq 949: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=ab840711-bca5-4e30-94d1-e3fbc862a34c

+64 ms, took 3.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.fe9a653fde6db66b.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-fe9a653fde6db66b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 118307 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c27-a66d-76'`)


### seq 950: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+68 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.aa89a4628dbafead.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-aa89a4628dbafead-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1584 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 951: App -> PDP: POST /authorization/api/v1/decision

+70 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 3269
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.336b3943f898e6f5.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-336b3943f898e6f5-01
x-forwarded-for: 10.89.1.1
```

Request body:
(3269 bytes, JSON, same kind shown in full in C-01-create.md)

Response **200**, content-type `application/json`:

(2460 bytes, JSON, same kind shown in full in C-02-get-process.md)


### seq 952: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+70 ms, took 1.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2d6ef555d3af84df2e1dc5fb834a77a.2aae6556dc2965ad.
traceparent: 00-b2d6ef555d3af84df2e1dc5fb834a77a-2aae6556dc2965ad-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a66d-765f-aa6a-896f3ffc5390",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.565455+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.6141037+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.567596+00:00"
}
```

