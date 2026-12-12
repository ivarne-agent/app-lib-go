# C-24 PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb

Run C, step `C-34-next-action-confirm-on-task2`, proxy seq 1062, started 22:28:02.933, took 136 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 20
content-type: application/json
traceparent: 00-a56795f8898899a10261a746d26af515-d42846ecb2bada03-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "action": "confirm"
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
  "started": "2026-12-12T21:28:02.718327Z",
  "startEvent": "StartEvent_1",
  "ended": "2026-12-12T21:28:02.96443Z",
  "endEvent": "EndEvent_1"
}
```


## Calls while handling it (36)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 1063 | 1 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 1064 | 4 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1065 | 5 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 1066 | 6 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1067 | 8 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 1068 | 12 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 1069 | 12 | 5 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1070 | 18 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1071 | 19 | 16 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 1072 | 21 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1073 | 23 | 6 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1074 | 30 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1075 | 40 | 3 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 1076 | 48 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 1077 | 49 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1078 | 51 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1079 | 57 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 1080 | 60 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 1081 | 62 | 17 | Engine -> App | POST | `**ExecuteServiceTask**` | callback JWT | 200 |
| 1082 | 64 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1083 | 65 | 0 | &nbsp;&nbsp;&nbsp;&nbsp;App -> PDF | POST | `/pdf` | none | 200 |
| 1084 | 66 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1085 | 68 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1086 | 72 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1087 | 74 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1088 | 84 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 1089 | 87 | 9 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 1090 | 88 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1091 | 91 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1092 | 102 | 1 | Engine -> App | POST | `**DeleteDataOnProcessEnd**` | callback JWT | 200 |
| 1093 | 104 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 1094 | 105 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1095 | 106 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1096 | 128 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1097 | 130 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 1098 | 134 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 1063: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+1 ms, took 1.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.8fab9f6daed09edd.
traceparent: 00-a56795f8898899a10261a746d26af515-8fab9f6daed09edd-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1585 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 1064: App -> PDP: POST /authorization/api/v1/decision

+4 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2521
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.33bf08bf1e11370a.
traceparent: 00-a56795f8898899a10261a746d26af515-33bf08bf1e11370a-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2521 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 1065: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815

+5 ms, took 1.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
if-match: "AaJsJ-IGeX-j_C_8lTSN0w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.2971d3044184b5f7.
traceparent: 00-a56795f8898899a10261a746d26af515-2971d3044184b5f7-01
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


### seq 1066: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+6 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |a56795f8898899a10261a746d26af515.4bf79a8296c80861.
traceparent: 00-a56795f8898899a10261a746d26af515-4bf79a8296c80861-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5YjQwYTBlYTNlMTkzYTBkMmUwYWU3MmZlZDcyOTE3YiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZmIzOTc4NzctZjg3Mi00ZmU3LTlmYzYtOTE5NjQ2MmJlNjZhIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1067: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815

+8 ms, took 2.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9b40a0ea3e193a0d2e0ae72fed72917b", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "fb397877-f872-4fe7-9fc6-9196462be66a", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
if-match: "AaJsJ-IGeX-j_C_8lTSN0w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.5b40bcb29bf76529.
traceparent: 00-a56795f8898899a10261a746d26af515-5b40bcb29bf76529-01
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


### seq 1068: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+12 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.81daeeda9a0277af.
traceparent: 00-a56795f8898899a10261a746d26af515-81daeeda9a0277af-01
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


### seq 1069: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+12 ms, took 4.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-9
request-id: |a56795f8898899a10261a746d26af515.e1de8c508e6ad0fb.
traceparent: 00-a56795f8898899a10261a746d26af515-e1de8c508e6ad0fb-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "3",
    "processNextTargetTask": "Task_Pdf",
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
                  "newProcessState": {
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 4,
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
                          "flow": 4,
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
      "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=9, processStateVersion=7, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-e282-730f-9468-4d12e010119f",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1070: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+18 ms, took 3.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |a56795f8898899a10261a746d26af515.96693728662faef5.
traceparent: 00-a56795f8898899a10261a746d26af515-96693728662faef5-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e282-730f-9468-4d12e010119f",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:28:02.94632+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.9528536+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.948461+00:00"
}
```


### seq 1071: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/AcquireProcessingStatus

+19 ms, took 16.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e282-75d4-8764-14ae12c35c89
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-567c2497e5219d7302772bd8569653fd-4f10aac2d15f0e9f-01
workflow-id: 01a26c27-e282-730f-9468-4d12e010119f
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
  "workflowId": "01a26c27-e282-730f-9468-4d12e010119f",
  "mailbox": null,
  "stepId": "01a26c27-e282-75d4-8764-14ae12c35c89",
  "executionReferenceTime": "2026-12-12T21:28:02.94632+00:00",
  "state": "<signed state, 3650 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=9, processStateVersion=7, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.9517658+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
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
            "flow": 4,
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=10, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1072: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+21 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |567c2497e5219d7302772bd8569653fd.60cf21ef367d74c6.
traceparent: 00-567c2497e5219d7302772bd8569653fd-60cf21ef367d74c6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIwMjNjYjlhNTQ2Y2U2YThhZWUyNDkwMzY4ZDg1OThiMiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYTU3YWMwMTktZTc4Ni00YzY1LTliY2YtMWNmNjc5YWI1ZTU1IiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1073: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+23 ms, took 6.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "023cb9a546ce6a8aee2490368d8598b2", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "a57ac019-e786-4c65-9bcf-1cf679ab5e55", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e282-75d4-8764-14ae12c35c89
if-instance-version-match: 9
if-process-state-version-match: 7
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |567c2497e5219d7302772bd8569653fd.e26566ce50047378.
traceparent: 00-567c2497e5219d7302772bd8569653fd-e26566ce50047378-01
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
    "lastChanged": "2026-12-12T21:28:02.957819Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1074: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+30 ms, took 3.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27e282730f94684d12e010119f
request-id: |567c2497e5219d7302772bd8569653fd.8a95c6778c39d056.
traceparent: 00-567c2497e5219d7302772bd8569653fd-8a95c6778c39d056-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "3",
    "processNextTargetTask": "Task_Pdf",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4ODIsImp0aSI6IjU0Y2E4ZTVhLWQ0MTktNDBjMC1hMTU3LTZlZTQ4YzMwZTkwNiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiRXhlY3V0ZVNlcnZpY2VUYXNrIl0sIm5iZiI6MTc5NzExMDg4Mn0.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Task_2 -> Task_Pdf",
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
            "processNextElement": "Task_2"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 4,
                      "started": "2026-12-12T21:28:02.94632Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.94632Z",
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
                    },
                    {
                      "id": null,
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.94632Z",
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
                          "flow": 4,
                          "started": "2026-12-12T21:28:02.94632Z",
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
      "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=10, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-e282-730f-9468-4d12e010119f"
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
      "databaseId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1075: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskFinalization

+40 ms, took 3.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-7593-b6bb-fe4c0b5d9817
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-d75abff936cc1f51-01
workflow-id: 01a26c27-e294-7e21-a89f-cb4bf64726df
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
  "workflowId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
  "mailbox": null,
  "stepId": "01a26c27-e294-7593-b6bb-fe4c0b5d9817",
  "executionReferenceTime": "2026-12-12T21:28:02.96443+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=10, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.9729775+00:00",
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=10, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1076: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommitProcessState

+48 ms, took 7.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-7045-a9a0-16327a4bb0ff
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-3a448a58bc3760c9-01
workflow-id: 01a26c27-e294-7e21-a89f-cb4bf64726df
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
  "workflowId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
  "mailbox": null,
  "stepId": "01a26c27-e294-7045-a9a0-16327a4bb0ff",
  "executionReferenceTime": "2026-12-12T21:28:02.96443+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=10, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.9809571+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:28:02.94632Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.94632Z",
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
      },
      {
        "id": null,
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.94632Z",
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
            "flow": 4,
            "started": "2026-12-12T21:28:02.94632Z",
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
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1077: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+49 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e1a7729042a69a8575e4a3121dbeaa84.785d0c3b934468cc.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-785d0c3b934468cc-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhMTc2NzFlMDUyYWYwYTdmOWQwOGY5MzE2NGVkNTliMCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZDYyZTliY2UtY2FlMi00NTE3LTk0N2QtYWEyMDJkYjcwMDgyIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1078: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+51 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "a17671e052af0a7f9d08f93164ed59b0", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "d62e9bce-cae2-4517-947d-aa202db70082", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 1501
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-7045-a9a0-16327a4bb0ff
if-instance-version-match: 10
if-process-state-version-match: 8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e1a7729042a69a8575e4a3121dbeaa84.af8ecdac5a26c19c.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-af8ecdac5a26c19c-01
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
        "flow": 4,
        "started": "2026-12-12T21:28:02.94632Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.94632Z",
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
            "flow": 3,
            "started": "2026-12-12T21:28:02.846761Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.94632Z",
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
            "flow": 4,
            "started": "2026-12-12T21:28:02.94632Z",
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
        "flow": 4,
        "started": "2026-12-12T21:28:02.94632Z",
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
    "lastChanged": "2026-12-12T21:28:02.986093Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1079: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CleanupGeneratedFromTask

+57 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-7725-bfaa-c9b6d1b756d3
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-9ec200d49d4ac4a9-01
workflow-id: 01a26c27-e294-7e21-a89f-cb4bf64726df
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
  "workflowId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
  "mailbox": null,
  "stepId": "01a26c27-e294-7725-bfaa-c9b6d1b756d3",
  "executionReferenceTime": "2026-12-12T21:28:02.96443+00:00",
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.989963+00:00",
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
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1080: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskInitialization

+60 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-78c3-9097-911bf324947b
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-3a616dc61656f97b-01
workflow-id: 01a26c27-e294-7e21-a89f-cb4bf64726df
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
  "workflowId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
  "mailbox": null,
  "stepId": "01a26c27-e294-78c3-9097-911bf324947b",
  "executionReferenceTime": "2026-12-12T21:28:02.96443+00:00",
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.9928793+00:00",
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
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1081: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/ExecuteServiceTask

+62 ms, took 16.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e294-7fd1-8f97-4a799a26dab3
namespace: ttd/dotnet-process-app
operation-id: ExecuteServiceTask: 0
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-1073e9b09fff3bd6-01
workflow-id: 01a26c27-e294-7e21-a89f-cb4bf64726df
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
  "workflowId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
  "mailbox": null,
  "stepId": "01a26c27-e294-7fd1-8f97-4a799a26dab3",
  "executionReferenceTime": "2026-12-12T21:28:02.96443+00:00",
  "state": "<signed state, 3641 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:38:02.9952181+00:00",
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
  "state": "<signed state, 5025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=9, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1082: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+64 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e1a7729042a69a8575e4a3121dbeaa84.ffa60110564a8ab6.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-ffa60110564a8ab6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzOTI5YTY5NzQ3YTQ5YTExMjA3M2EyODE1NTBkZWUxYSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMjE3NDkzODItMzBjNS00MWRkLTkzOTYtNzZiMzE2ZTZjM2FhIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1083: App -> PDF: POST /pdf

+65 ms, took 0.2 ms, target `http://pdf.local.altinn.cloud:8000`, auth: none

Request headers:
```
content-length: 1929
content-type: application/json; charset=utf-8
request-id: |e1a7729042a69a8575e4a3121dbeaa84.39eb008924ef8b3a.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-39eb008924ef8b3a-01
```

Request body:
```json
{
  "url": "http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/Task_Pdf?pdf=1&lang=nb&task=Task_1",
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
      "value": "00-e1a7729042a69a8575e4a3121dbeaa84-be27b060ed6e0d76-01",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    },
    {
      "name": "AltinnStudioRuntime",
      "value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzOTI5YTY5NzQ3YTQ5YTExMjA3M2EyODE1NTBkZWUxYSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMjE3NDkzODItMzBjNS00MWRkLTkzOTYtNzZiMzE2ZTZjM2FhIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    }
  ]
}
```

Response **200**, content-type `application/pdf`:

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 1084: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+66 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e1a7729042a69a8575e4a3121dbeaa84.94cbea9305b2d14b.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-94cbea9305b2d14b-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2OTgyMmEwNTZlMWVjMmRmNjU2ZTQwYjBkZmYxMmJhNCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGY5MWI3M2QtOGU4OC00ZjY5LWFiMzYtMWZlNjFiMzg2ZjNmIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1085: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+68 ms, took 5.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "69822a056e1ec2df656e40b0dff12ba4", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0f91b73d-8e88-4f69-ab36-1fe61b386f3f", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 1402
content-type: multipart/form-data; boundary="6c6d3e77-7c7b-444e-bac4-d6661b96083d"
idempotency-key: 01a26c27-e294-7fd1-8f97-4a799a26dab3
if-instance-version-match: 11
if-process-state-version-match: 9
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e1a7729042a69a8575e4a3121dbeaa84.b40a67933bfe3d22.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-b40a67933bfe3d22-01
```

Request body:
```
--6c6d3e77-7c7b-444e-bac4-d6661b96083d
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","refs":null,"generatedFromTask":"Task_Pdf","metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--6c6d3e77-7c7b-444e-bac4-d6661b96083d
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

--6c6d3e77-7c7b-444e-bac4-d6661b96083d--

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
        "flow": 4,
        "started": "2026-12-12T21:28:02.94632Z",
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
      },
      {
        "id": "f085b414-68b4-4db6-b65e-7a6ecd3c1140",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-K7dHmMr7srrGv3ww",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/f085b414-68b4-4db6-b65e-7a6ecd3c1140"
        },
        "size": 602,
        "blobVersionId": "AaJsJ-K7dHmMr7srrGv3ww",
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
        "created": "2026-12-12T21:28:03.003587Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:03.003587Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:03.003587Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "f085b414-68b4-4db6-b65e-7a6ecd3c1140"
  ],
  "replayed": false
}
```


### seq 1086: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+72 ms, took 2.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |a56795f8898899a10261a746d26af515.3ea763d66cd609c1.
traceparent: 00-a56795f8898899a10261a746d26af515-3ea763d66cd609c1-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e294-7e21-a89f-cb4bf64726df",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 4,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:28:02.96443+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:03.0074983+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.966281+00:00"
}
```


### seq 1087: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+74 ms, took 4.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27e2947e21a89fcb4bf64726df
request-id: |e1a7729042a69a8575e4a3121dbeaa84.b07cdfb6f3939eb8.
traceparent: 00-e1a7729042a69a8575e4a3121dbeaa84-b07cdfb6f3939eb8-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_Pdf",
    "processNextSourceFlow": "4",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4ODMsImp0aSI6IjU0Y2E4ZTVhLWQ0MTktNDBjMC1hMTU3LTZlZTQ4YzMwZTkwNiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiRGVsZXRlRGF0YU9uUHJvY2Vzc0VuZCIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg4M30.<sig>"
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
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 4,
                      "started": "2026-12-12T21:28:02.94632Z",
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
                    "started": "2026-12-12T21:28:02.718327Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": null,
                    "ended": "2026-12-12T21:28:02.96443Z",
                    "endEvent": "EndEvent_1"
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.96443Z",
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
                          "flow": 4,
                          "started": "2026-12-12T21:28:02.94632Z",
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
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.96443Z",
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
                        "started": "2026-12-12T21:28:02.718327Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:28:02.96443Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.96443Z",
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
                        "started": "2026-12-12T21:28:02.718327Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:28:02.96443Z",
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
      "state": "<signed state, 5025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=9, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-e294-7e21-a89f-cb4bf64726df"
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
      "databaseId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1088: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskFinalization

+84 ms, took 1.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110883, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110883}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-78fc-a47d-a8a39f44c190
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-83e880d38d1943894e8752b6ca63e153-a9639c965d9f732a-01
workflow-id: 01a26c27-e2c0-7530-b6f4-65f8844d68e8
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
  "workflowId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
  "mailbox": null,
  "stepId": "01a26c27-e2c0-78fc-a47d-a8a39f44c190",
  "executionReferenceTime": "2026-12-12T21:28:03.00816+00:00",
  "state": "<signed state, 5025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=9, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:43.0170911+00:00",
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
  "state": "<signed state, 5025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=9, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1089: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommitProcessState

+87 ms, took 8.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110883, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110883}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-7cc7-a4cf-86a319ea57e2
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-83e880d38d1943894e8752b6ca63e153-51d20fcdb46f8144-01
workflow-id: 01a26c27-e2c0-7530-b6f4-65f8844d68e8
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
  "workflowId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
  "mailbox": null,
  "stepId": "01a26c27-e2c0-7cc7-a4cf-86a319ea57e2",
  "executionReferenceTime": "2026-12-12T21:28:03.00816+00:00",
  "state": "<signed state, 5025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=9, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:43.0201279+00:00",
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
        "flow": 4,
        "started": "2026-12-12T21:28:02.94632Z",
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
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": null,
      "ended": "2026-12-12T21:28:02.96443Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.96443Z",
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
            "flow": 4,
            "started": "2026-12-12T21:28:02.94632Z",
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
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.96443Z",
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
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:28:02.96443Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataId": null,
        "created": "2026-12-12T21:28:02.96443Z",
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
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:28:02.96443Z",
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
  "state": "<signed state, 4818 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:28:02.96443Z, instanceVersion=13, processStateVersion=10, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1090: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+88 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |83e880d38d1943894e8752b6ca63e153.1803d32d1371ab53.
traceparent: 00-83e880d38d1943894e8752b6ca63e153-1803d32d1371ab53-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIwNjkyOTJjZmEzNWE2NDk3MTA5Yjg2OGU1YmI2OTQ0ZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMmFmOWY5YTktMzk1OC00NzU1LTg1OTItNWNlMWU5NTE2NTAyIiwibmJmIjoxNzk3MTEwODgzLCJleHAiOjE3OTcxMTI2ODMsImlhdCI6MTc5NzExMDg4M30.<sig>
```


### seq 1091: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+91 ms, took 4.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "069292cfa35a6497109b868e5bb6944d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2af9f9a9-3958-4755-8592-5ce1e9516502", "nbf": 1797110883, "exp": 1797112683, "iat": 1797110883}
content-length: 1669
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-7cc7-a4cf-86a319ea57e2
if-instance-version-match: 12
if-process-state-version-match: 9
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |83e880d38d1943894e8752b6ca63e153.dcd62e7bb623b1d6.
traceparent: 00-83e880d38d1943894e8752b6ca63e153-dcd62e7bb623b1d6-01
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
      "ended": "2026-12-12T21:28:02.96443Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.96443Z",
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
            "flow": 4,
            "started": "2026-12-12T21:28:02.94632Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.96443Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:28:02.96443Z",
          "endEvent": "EndEvent_1"
        }
      },
      {
        "instanceId": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "created": "2026-12-12T21:28:02.96443Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.718327Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:28:02.96443Z",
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
      "ended": "2026-12-12T21:28:02.96443Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:28:02.96443Z",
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
      },
      {
        "id": "f085b414-68b4-4db6-b65e-7a6ecd3c1140",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-K7dHmMr7srrGv3ww",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/f085b414-68b4-4db6-b65e-7a6ecd3c1140"
        },
        "size": 602,
        "blobVersionId": "AaJsJ-K7dHmMr7srrGv3ww",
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
        "created": "2026-12-12T21:28:03.003587Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:03.003587Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:03.025566Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1092: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/DeleteDataOnProcessEnd

+102 ms, took 1.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110883, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110883}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-78e3-ab75-1af8e8c6e3f3
namespace: ttd/dotnet-process-app
operation-id: DeleteDataOnProcessEnd
traceparent: 00-83e880d38d1943894e8752b6ca63e153-1cb3504712d89fba-01
workflow-id: 01a26c27-e2c0-7530-b6f4-65f8844d68e8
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
  "workflowId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
  "mailbox": null,
  "stepId": "01a26c27-e2c0-78e3-ab75-1af8e8c6e3f3",
  "executionReferenceTime": "2026-12-12T21:28:03.00816+00:00",
  "state": "<signed state, 4818 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:28:02.96443Z, instanceVersion=13, processStateVersion=10, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:43.0343805+00:00",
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
  "state": "<signed state, 4818 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:28:02.96443Z, instanceVersion=13, processStateVersion=10, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1093: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/ReleaseProcessingStatus

+104 ms, took 6.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110883, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110883}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-7204-a55e-c1b7aeb32f5b
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-83e880d38d1943894e8752b6ca63e153-ece63f537efaeb8c-01
workflow-id: 01a26c27-e2c0-7530-b6f4-65f8844d68e8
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
  "workflowId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
  "mailbox": null,
  "stepId": "01a26c27-e2c0-7204-a55e-c1b7aeb32f5b",
  "executionReferenceTime": "2026-12-12T21:28:03.00816+00:00",
  "state": "<signed state, 4818 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:28:02.96443Z, instanceVersion=13, processStateVersion=10, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:43.0370674+00:00",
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
  "state": "<signed state, 4792 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=None, Ended=2026-12-12T21:28:02.96443Z, instanceVersion=14, processStateVersion=11, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1094: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+105 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |83e880d38d1943894e8752b6ca63e153.b621d67bdd8e40f8.
traceparent: 00-83e880d38d1943894e8752b6ca63e153-b621d67bdd8e40f8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5OTFjZjIwYTYxODdlOTZlYTYxNWIxYTMyMzNiNWQyYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNGFkMWNlZDYtMzNiYy00NjA4LTk1Y2MtODFjOWNmMWZjZDBkIiwibmJmIjoxNzk3MTEwODgzLCJleHAiOjE3OTcxMTI2ODMsImlhdCI6MTc5NzExMDg4M30.<sig>
```


### seq 1095: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+106 ms, took 3.6 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "991cf20a6187e96ea615b1a3233b5d2c", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "4ad1ced6-33bc-4608-95cc-81c9cf1fcd0d", "nbf": 1797110883, "exp": 1797112683, "iat": 1797110883}
content-length: 387
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e2c0-7204-a55e-c1b7aeb32f5b
if-instance-version-match: 13
if-process-state-version-match: 10
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |83e880d38d1943894e8752b6ca63e153.95915917c04e3482.
traceparent: 00-83e880d38d1943894e8752b6ca63e153-95915917c04e3482-01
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
      "ended": "2026-12-12T21:28:02.96443Z",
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
      "ended": "2026-12-12T21:28:02.96443Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:28:02.96443Z",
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
      },
      {
        "id": "f085b414-68b4-4db6-b65e-7a6ecd3c1140",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-K7dHmMr7srrGv3ww",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/f085b414-68b4-4db6-b65e-7a6ecd3c1140"
        },
        "size": 602,
        "blobVersionId": "AaJsJ-K7dHmMr7srrGv3ww",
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
        "created": "2026-12-12T21:28:03.003587Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:03.003587Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:03.041418Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1096: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+128 ms, took 1.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |a56795f8898899a10261a746d26af515.9e45999830c69a42.
traceparent: 00-a56795f8898899a10261a746d26af515-9e45999830c69a42-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e2c0-7530-b6f4-65f8844d68e8",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:28:03.00816+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:03.0623059+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:03.010306+00:00"
}
```


### seq 1097: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=54ca8e5a-d419-40c0-a157-6ee48c30e906

+130 ms, took 3.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |a56795f8898899a10261a746d26af515.d928fc8abb3786e2.
traceparent: 00-a56795f8898899a10261a746d26af515-d928fc8abb3786e2-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 117496 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c27-e2c0-75'`)


### seq 1098: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+134 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |a56795f8898899a10261a746d26af515.f2af21b00c583225.
traceparent: 00-a56795f8898899a10261a746d26af515-f2af21b00c583225-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2330 bytes, JSON, same kind shown in full in C-01-create.md)

