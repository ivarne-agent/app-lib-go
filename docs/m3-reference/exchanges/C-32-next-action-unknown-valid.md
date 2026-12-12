# C-22 PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb

Run C, step `C-32-next-action-unknown-valid`, proxy seq 1028, started 22:28:02.834, took 79 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 16
content-type: application/json
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-8faaf3882e6a70bb-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "action": "foo"
}
```


## Response: 200

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:28:02 GMT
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
    "started": "2026-12-12T21:28:02.846761Z",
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
  "started": "2026-12-12T21:28:02.718327Z",
  "startEvent": "StartEvent_1",
  "ended": null,
  "endEvent": null
}
```


## Calls while handling it (26)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 1029 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 1030 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1031 | 3 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 1032 | 7 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1033 | 9 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 1034 | 11 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 1035 | 12 | 3 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1036 | 15 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1037 | 17 | 18 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 1038 | 18 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1039 | 20 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1040 | 25 | 9 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1041 | 39 | 2 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 1042 | 45 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 1043 | 46 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1044 | 48 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1045 | 54 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 1046 | 56 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 1047 | 58 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 1048 | 59 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1049 | 61 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1050 | 68 | 1 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1051 | 70 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 1052 | 74 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 1053 | 76 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1054 | 77 | 1 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 1029: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+1 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.dd19958c7913c664.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-dd19958c7913c664-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1570 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 1030: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2517
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.4a53ac4f0853a4ea.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-4a53ac4f0853a4ea-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2517 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 1031: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815

+3 ms, took 3.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
if-match: "AaJsJ-IGeX-j_C_8lTSN0w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.4a96e4ff8a549a36.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-4a96e4ff8a549a36-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ-IGeX-j_C_8lTSN0w"
```

```json
{
  "navn": "Nils",
  "etternavn": null,
  "alder": null,
  "harKommentar": "ja",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "N",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 1032: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+7 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |8e19ab358bdca63e8d8758872e1059f2.1d8218efb6fc852d.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-1d8218efb6fc852d-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzMzA0MTU4OWRiMzMzYWIyZTFjNmVlYzc3OGExYWUzOSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGNhM2MyNzktNTA3Yy00ZDlhLThmN2UtZjA2OWJlZGU3N2MxIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1033: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815

+9 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "33041589db333ab2e1c6eec778a1ae39", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0ca3c279-507c-4d9a-8f7e-f069bede77c1", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
if-match: "AaJsJ-IGeX-j_C_8lTSN0w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.cc9348750fcda5c0.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-cc9348750fcda5c0-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ-IGeX-j_C_8lTSN0w"
```

```json
{
  "navn": "Nils",
  "etternavn": null,
  "alder": null,
  "harKommentar": "ja",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "N",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 1034: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+11 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.e9042a846325c266.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-e9042a846325c266-01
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


### seq 1035: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+12 ms, took 3.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-6
request-id: |8e19ab358bdca63e8d8758872e1059f2.792245e733133f20.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-792245e733133f20-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_2",
    "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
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
    "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4ODIsImp0aSI6IjU0Y2E4ZTVhLWQ0MTktNDBjMC1hMTU3LTZlZTQ4YzMwZTkwNiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4ODJ9.<sig>"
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
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:28:02.71935Z",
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
                    "started": "2026-12-12T21:28:02.718327Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:28:02.718327Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:28:02.71935Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:28:02.718327Z",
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
      "state": "<signed state, 3635 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-e21e-7e7e-8b7d-b454366a9673",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1036: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+15 ms, took 1.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |8e19ab358bdca63e8d8758872e1059f2.7ad4ee2f2962a7c6.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-7ad4ee2f2962a7c6-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e21e-7e7e-8b7d-b454366a9673",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:28:02.846761+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.8509591+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.848269+00:00"
}
```


### seq 1037: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/AcquireProcessingStatus

+17 ms, took 18.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e21e-7450-853d-88d39652f790
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-0eae7a0121c64b89cb030c4a2e7ff2bc-e6bf747562b7487b-01
workflow-id: 01a26c27-e21e-7e7e-8b7d-b454366a9673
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
  "workflowId": "01a26c27-e21e-7e7e-8b7d-b454366a9673",
  "mailbox": null,
  "stepId": "01a26c27-e21e-7450-853d-88d39652f790",
  "executionReferenceTime": "2026-12-12T21:28:02.846761+00:00",
  "state": "<signed state, 3635 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=6, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.8513412+00:00",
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
      "started": "2026-12-12T21:28:02.718327Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": null,
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:28:02.71935Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": null,
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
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
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1038: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+18 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |0eae7a0121c64b89cb030c4a2e7ff2bc.0129a8bcc017099b.
traceparent: 00-0eae7a0121c64b89cb030c4a2e7ff2bc-0129a8bcc017099b-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI3M2E5ZTRmNmNjNDZhOTY0YmE1YWE2Y2M3Y2M0MGIzYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGIzZjhhOGMtMzJhOC00NjAyLTg2MjYtNjg5OGQxOWQyYTBlIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1039: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+20 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "73a9e4f6cc46a964ba5aa6cc7cc40b3c", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0b3f8a8c-32a8-4602-8626-6898d19d2a0e", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 493
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e21e-7450-853d-88d39652f790
if-instance-version-match: 6
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |0eae7a0121c64b89cb030c4a2e7ff2bc.35e006ffc1f0439d.
traceparent: 00-0eae7a0121c64b89cb030c4a2e7ff2bc-35e006ffc1f0439d-01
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
    "id": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906"
    },
    "visibleAfter": "2026-12-12T21:28:02.7237903Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
        "id": "a12dd384-2781-4b0f-8458-c51fe5c57815",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-IGeX-j_C_8lTSN0w",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 160,
        "blobVersionId": "AaJsJ-IGeX-j_C_8lTSN0w",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.822688Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.856193Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1040: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+25 ms, took 9.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27e21e7e7e8b7db454366a9673
request-id: |0eae7a0121c64b89cb030c4a2e7ff2bc.253de1c050a1d319.
traceparent: 00-0eae7a0121c64b89cb030c4a2e7ff2bc-253de1c050a1d319-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_2",
    "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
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
    "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4ODIsImp0aSI6IjU0Y2E4ZTVhLWQ0MTktNDBjMC1hMTU3LTZlZTQ4YzMwZTkwNiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiUmVsZWFzZVByb2Nlc3NpbmdTdGF0dXMiXSwibmJmIjoxNzk3MTEwODgyfQ.<sig>"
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
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:28:02.71935Z",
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
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:28:02.846761Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.846761Z",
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
                        "started": "2026-12-12T21:28:02.718327Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:28:02.71935Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.846761Z",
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
                        "started": "2026-12-12T21:28:02.718327Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:28:02.846761Z",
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
      "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-e21e-7e7e-8b7d-b454366a9673"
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
      "databaseId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1041: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskFinalization

+39 ms, took 2.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7310-93d5-f339acfe0a5c
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-1e9a22eb3c45298e-01
workflow-id: 01a26c27-e22c-7021-bacc-60348c4de2ec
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
  "workflowId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
  "mailbox": null,
  "stepId": "01a26c27-e22c-7310-93d5-f339acfe0a5c",
  "executionReferenceTime": "2026-12-12T21:28:02.860424+00:00",
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.87344+00:00",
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
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1042: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommitProcessState

+45 ms, took 7.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7618-b6e4-3243d796b987
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-57e6cb7a097040c1-01
workflow-id: 01a26c27-e22c-7021-bacc-60348c4de2ec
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
  "workflowId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
  "mailbox": null,
  "stepId": "01a26c27-e22c-7618-b6e4-3243d796b987",
  "executionReferenceTime": "2026-12-12T21:28:02.860424+00:00",
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=7, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.8791662+00:00",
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:28:02.846761Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.846761Z",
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
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:28:02.71935Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.846761Z",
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
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:28:02.846761Z",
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
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1043: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+46 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4ca62b8e88a6144bd346a5a823bf0f9b.3fcb7a047bad4596.
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-3fcb7a047bad4596-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJkY2E3NzM1ZTY0Nzg1ZWY0NzhjNTZhZWRhMjU5YTBkOCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiOGFjNmNkYWMtMzVjNy00M2I0LTgxM2UtYTQwYjhhZmQyNzEzIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1044: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+48 ms, took 3.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "dca7735e64785ef478c56aeda259a0d8", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "8ac6cdac-35c7-43b4-813e-a40b8afd2713", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 1524
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7618-b6e4-3243d796b987
if-instance-version-match: 7
if-process-state-version-match: 5
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4ca62b8e88a6144bd346a5a823bf0f9b.223864aa9c15012f.
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-223864aa9c15012f-01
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:28:02.846761Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.846761Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:28:02.71935Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.846761Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:28:02.846761Z",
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
    "id": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906"
    },
    "visibleAfter": "2026-12-12T21:28:02.7237903Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:28:02.846761Z",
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
        "id": "a12dd384-2781-4b0f-8458-c51fe5c57815",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-IGeX-j_C_8lTSN0w",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 160,
        "blobVersionId": "AaJsJ-IGeX-j_C_8lTSN0w",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.822688Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.884061Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1045: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CleanupGeneratedFromTask

+54 ms, took 1.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7d5f-a319-245becb93725
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-ea084b4bed4ba83f-01
workflow-id: 01a26c27-e22c-7021-bacc-60348c4de2ec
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
  "workflowId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
  "mailbox": null,
  "stepId": "01a26c27-e22c-7d5f-a319-245becb93725",
  "executionReferenceTime": "2026-12-12T21:28:02.860424+00:00",
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.888628+00:00",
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
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1046: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskInitialization

+56 ms, took 0.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7cf4-a684-1e80e6f88620
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-20b3c4c3f14f3fd1-01
workflow-id: 01a26c27-e22c-7021-bacc-60348c4de2ec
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
  "workflowId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
  "mailbox": null,
  "stepId": "01a26c27-e22c-7cf4-a684-1e80e6f88620",
  "executionReferenceTime": "2026-12-12T21:28:02.860424+00:00",
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.8908667+00:00",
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
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1047: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/ReleaseProcessingStatus

+58 ms, took 5.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7495-8f95-892b3d122bb3
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-faf6fe10cd63250d-01
workflow-id: 01a26c27-e22c-7021-bacc-60348c4de2ec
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
  "workflowId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
  "mailbox": null,
  "stepId": "01a26c27-e22c-7495-8f95-892b3d122bb3",
  "executionReferenceTime": "2026-12-12T21:28:02.860424+00:00",
  "state": "<signed state, 3666 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=8, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.8927857+00:00",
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


### seq 1048: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+59 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4ca62b8e88a6144bd346a5a823bf0f9b.bc5f62589ec5cd97.
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-bc5f62589ec5cd97-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI0NmZjMzJjNzkxNGIxMTY0ZDdiYWZjMmY1M2UxYzUwNSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZWE3MzQ0ZDMtMWMwOS00ZWE2LTg3OTctNTFiMjU5YzllYTkwIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1049: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+61 ms, took 2.9 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "46fc32c7914b1164d7bafc2f53e1c505", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "ea7344d3-1c09-4ea6-8797-51b259c9ea90", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e22c-7495-8f95-892b3d122bb3
if-instance-version-match: 8
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4ca62b8e88a6144bd346a5a823bf0f9b.d43a3fb47788679c.
traceparent: 00-4ca62b8e88a6144bd346a5a823bf0f9b-d43a3fb47788679c-01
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:28:02.846761Z",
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
    "id": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906"
    },
    "visibleAfter": "2026-12-12T21:28:02.7237903Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:28:02.846761Z",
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
        "id": "a12dd384-2781-4b0f-8458-c51fe5c57815",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-IGeX-j_C_8lTSN0w",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 160,
        "blobVersionId": "AaJsJ-IGeX-j_C_8lTSN0w",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.822688Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.896951Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1050: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+68 ms, took 1.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |8e19ab358bdca63e8d8758872e1059f2.3d0446c5bc1bf2a5.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-3d0446c5bc1bf2a5-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:28:02.860424+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.904176+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.863038+00:00"
}
```


### seq 1051: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=54ca8e5a-d419-40c0-a157-6ee48c30e906

+70 ms, took 3.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |8e19ab358bdca63e8d8758872e1059f2.d5a3b8e5fc9f2d82.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-d5a3b8e5fc9f2d82-01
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
      "idempotencyKey": "process-next-dependent-01a26c27e21e7e7e8b7db454366a9673",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:28:02.860424+00:00",
      "updatedAt": "2026-12-12T21:28:02.900501+00:00",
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
      "idempotencyKey": "process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-6",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:28:02.846761+00:00",
      "updatedAt": "2026-12-12T21:28:02.871276+00:00",
      "steps": [
        "0: AcquireProcessingStatus Completed retries=0 defers=0"
      ]
    },
    {
      "operationId": "Process next: StartEvent_1 -> Task_1",
      "overallStatus": "Completed",
      "role": "Primary",
      "idempotencyKey": "process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:28:02.729794+00:00",
      "updatedAt": "2026-12-12T21:28:02.777806+00:00",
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


### seq 1052: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+74 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.b61363e73b32f8c1.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-b61363e73b32f8c1-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1585 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 1053: App -> PDP: POST /authorization/api/v1/decision

+76 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 3269
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |8e19ab358bdca63e8d8758872e1059f2.542fa3b9c52a73fd.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-542fa3b9c52a73fd-01
x-forwarded-for: 10.89.1.1
```

Request body:
(3269 bytes, JSON, same kind shown in full in C-01-create.md)

Response **200**, content-type `application/json`:

(2460 bytes, JSON, same kind shown in full in C-02-get-process.md)


### seq 1054: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+77 ms, took 1.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |8e19ab358bdca63e8d8758872e1059f2.9d74adab832da224.
traceparent: 00-8e19ab358bdca63e8d8758872e1059f2-9d74adab832da224-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e22c-7021-bacc-60348c4de2ec",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:28:02.860424+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.9127253+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.863038+00:00"
}
```

