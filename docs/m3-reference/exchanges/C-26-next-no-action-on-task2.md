# C-18 PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb

Run C, step `C-26-next-no-action-on-task2`, proxy seq 954, started 22:27:47.623, took 128 ms, status **200**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-895b92146aa1ce20-01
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
  "started": "2026-12-12T21:27:47.273555Z",
  "startEvent": "StartEvent_1",
  "ended": "2026-12-12T21:27:47.647149Z",
  "endEvent": "EndEvent_1"
}
```


## Calls while handling it (36)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 955 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 956 | 3 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 957 | 4 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 958 | 5 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 959 | 7 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 960 | 9 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 961 | 10 | 4 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 962 | 14 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 963 | 16 | 11 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 964 | 17 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 965 | 19 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 966 | 23 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 967 | 32 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 968 | 35 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 969 | 35 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 970 | 37 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 971 | 44 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 972 | 46 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 973 | 48 | 18 | Engine -> App | POST | `**ExecuteServiceTask**` | callback JWT | 200 |
| 974 | 50 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 975 | 52 | 0 | &nbsp;&nbsp;&nbsp;&nbsp;App -> PDF | POST | `/pdf` | none | 200 |
| 976 | 52 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 977 | 54 | 7 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 978 | 62 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 979 | 67 | 1 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 980 | 71 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 981 | 74 | 9 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 982 | 75 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 983 | 77 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 984 | 84 | 1 | Engine -> App | POST | `**DeleteDataOnProcessEnd**` | callback JWT | 200 |
| 985 | 86 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 986 | 87 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 987 | 89 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 988 | 120 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 989 | 121 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 990 | 126 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 955: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+1 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.ffc79b23cc3a44cd.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-ffc79b23cc3a44cd-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1584 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 956: App -> PDP: POST /authorization/api/v1/decision

+3 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2521
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.e8669e9e639c2895.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-e8669e9e639c2895-01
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


### seq 957: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+4 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.d1816c824910639a.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-d1816c824910639a-01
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


### seq 958: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+5 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.13295ae0956265d6.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-13295ae0956265d6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI1NTYzZjMxZTQzODdmMDgyOGJkMjhmMjAzY2MwYTE0NCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNjI0ZjcwMjMtYjA2ZS00MWY1LWIwNmMtZDdiNjA4MDkxNzk5IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 959: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+7 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "5563f31e4387f0828bd28f203cc0a144", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "624f7023-b06e-41f5-b06c-d7b608091799", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
if-match: "AaJsJ6Whf6qf9PujLM6lQw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.3ae900c831d3bd8d.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-3ae900c831d3bd8d-01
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


### seq 960: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+9 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.4ca135796a3a6423.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-4ca135796a3a6423-01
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


### seq 961: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+10 ms, took 3.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-ab840711bca54e3094d1e3fbc862a34c-15
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.2ec33c06a7e5a9ef.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-2ec33c06a7e5a9ef-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "5",
    "processNextTargetTask": "Task_Pdf",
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
                  "newProcessState": {
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 6,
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
                          "flow": 6,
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
      "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=15, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-a6b2-7dd0-8560-f3f800346b31",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 962: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+14 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.56aa1fab3ce037f2.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-56aa1fab3ce037f2-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a6b2-7dd0-8560-f3f800346b31",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "5",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:27:47.633886+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.6389612+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.635595+00:00"
}
```


### seq 963: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/AcquireProcessingStatus

+16 ms, took 11.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6b2-7a57-8e5f-a953d3c69c63
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-0b70e886ceade71584ae9a21d75c13d8-f526c86dd1d6b110-01
workflow-id: 01a26c27-a6b2-7dd0-8560-f3f800346b31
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
  "workflowId": "01a26c27-a6b2-7dd0-8560-f3f800346b31",
  "mailbox": null,
  "stepId": "01a26c27-a6b2-7a57-8e5f-a953d3c69c63",
  "executionReferenceTime": "2026-12-12T21:27:47.633886+00:00",
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=15, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6390719+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 6,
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
            "flow": 6,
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=16, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 964: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+17 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |0b70e886ceade71584ae9a21d75c13d8.ad026ba7488aa8e6.
traceparent: 00-0b70e886ceade71584ae9a21d75c13d8-ad026ba7488aa8e6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzYTZjYjY3OTEzNTMzNDg3OWM3NzM2YjlmNTVjMzA4NiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiOTdmZDAwNjItNjBjYi00NDkxLWE4ODEtMzhlZjQ3MjVhZjRlIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 965: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+19 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "3a6cb679135334879c7736b9f55c3086", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "97fd0062-60cb-4491-a881-38ef4725af4e", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 503
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6b2-7a57-8e5f-a953d3c69c63
if-instance-version-match: 15
if-process-state-version-match: 13
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |0b70e886ceade71584ae9a21d75c13d8.7d1f754314e52836.
traceparent: 00-0b70e886ceade71584ae9a21d75c13d8-7d1f754314e52836-01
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
    "lastChanged": "2026-12-12T21:27:47.643895Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 966: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+23 ms, took 3.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a6b27dd08560f3f800346b31
request-id: |0b70e886ceade71584ae9a21d75c13d8.a89d0860a5eeec4d.
traceparent: 00-0b70e886ceade71584ae9a21d75c13d8-a89d0860a5eeec4d-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "5",
    "processNextTargetTask": "Task_Pdf",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6ImFiODQwNzExLWJjYTUtNGUzMC05NGQxLWUzZmJjODYyYTM0YyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiRXhlY3V0ZVNlcnZpY2VUYXNrIl0sIm5iZiI6MTc5NzExMDg2N30.<sig>"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 6,
                      "started": "2026-12-12T21:27:47.633886Z",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.633886Z",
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
                    },
                    {
                      "id": null,
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.633886Z",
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
                          "flow": 6,
                          "started": "2026-12-12T21:27:47.633886Z",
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
      "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=16, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a6b2-7dd0-8560-f3f800346b31"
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
      "databaseId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 967: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskFinalization

+32 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7063-99d6-bfa9a56b3b8e
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-e683da5ff3396f78-01
workflow-id: 01a26c27-a6bf-7a42-a9d7-1bed228d673a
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
  "workflowId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
  "mailbox": null,
  "stepId": "01a26c27-a6bf-7063-99d6-bfa9a56b3b8e",
  "executionReferenceTime": "2026-12-12T21:27:47.647149+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=16, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6548568+00:00",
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=16, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 968: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommitProcessState

+35 ms, took 7.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7137-b747-d0a75380e86f
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-bdbf37fc6e4b0419-01
workflow-id: 01a26c27-a6bf-7a42-a9d7-1bed228d673a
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
  "workflowId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
  "mailbox": null,
  "stepId": "01a26c27-a6bf-7137-b747-d0a75380e86f",
  "executionReferenceTime": "2026-12-12T21:27:47.647149+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=16, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6576247+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 6,
        "started": "2026-12-12T21:27:47.633886Z",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.633886Z",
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
      },
      {
        "id": null,
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.633886Z",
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
            "flow": 6,
            "started": "2026-12-12T21:27:47.633886Z",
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
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 969: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+35 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.8068908c703ff422.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-8068908c703ff422-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhMjgxMmNmYzY4MzkxMDhmNGIyM2M4Y2VkZjk4NDIyZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiN2YzM2I4N2EtZTRiNi00ZDQ1LWIyZTEtYzBiZDg0MjNiMmZhIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 970: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+37 ms, took 4.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "a2812cfc6839108f4b23c8cedf98422d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "7f33b87a-e4b6-4d45-b2e1-c0bd8423b2fa", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7137-b747-d0a75380e86f
if-instance-version-match: 16
if-process-state-version-match: 14
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.41e4f559240598c3.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-41e4f559240598c3-01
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
        "flow": 6,
        "started": "2026-12-12T21:27:47.633886Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.633886Z",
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
            "flow": 5,
            "started": "2026-12-12T21:27:47.55215Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.633886Z",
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
            "flow": 6,
            "started": "2026-12-12T21:27:47.633886Z",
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
        "flow": 6,
        "started": "2026-12-12T21:27:47.633886Z",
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
    "lastChanged": "2026-12-12T21:27:47.662251Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 971: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CleanupGeneratedFromTask

+44 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7b4c-bcb1-284bb8ed4c03
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-1086bf34ab87a863-01
workflow-id: 01a26c27-a6bf-7a42-a9d7-1bed228d673a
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
  "workflowId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
  "mailbox": null,
  "stepId": "01a26c27-a6bf-7b4c-bcb1-284bb8ed4c03",
  "executionReferenceTime": "2026-12-12T21:27:47.647149+00:00",
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6664048+00:00",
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
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 972: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskInitialization

+46 ms, took 0.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7e5f-bb2b-627822e68af2
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-9f9e99eded5b7b21-01
workflow-id: 01a26c27-a6bf-7a42-a9d7-1bed228d673a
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
  "workflowId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
  "mailbox": null,
  "stepId": "01a26c27-a6bf-7e5f-bb2b-627822e68af2",
  "executionReferenceTime": "2026-12-12T21:27:47.647149+00:00",
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6689894+00:00",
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
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 973: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/ExecuteServiceTask

+48 ms, took 18.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6bf-7a31-b66e-7e24f552dea8
namespace: ttd/dotnet-process-app
operation-id: ExecuteServiceTask: 0
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-e0709e21ff0eb78a-01
workflow-id: 01a26c27-a6bf-7a42-a9d7-1bed228d673a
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
  "workflowId": "01a26c27-a6bf-7a42-a9d7-1bed228d673a",
  "mailbox": null,
  "stepId": "01a26c27-a6bf-7a31-b66e-7e24f552dea8",
  "executionReferenceTime": "2026-12-12T21:27:47.647149+00:00",
  "state": "<signed state, 3643 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=17, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:37:47.671457+00:00",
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
  "state": "<signed state, 5012 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=18, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 974: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+50 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.6152183cf9c7b0f6.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-6152183cf9c7b0f6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJjM2VlMDFmNzYyNjRkNzQ1MjM3MTRiYTFhYTQ1YWI0NyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYjFlNWYzYjQtZmRiYi00MzlmLTg2YjctODE2ZDkzYjc5OTg1IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 975: App -> PDF: POST /pdf

+52 ms, took 0.2 ms, target `http://pdf.local.altinn.cloud:8000`, auth: none

Request headers:
```
content-length: 1929
content-type: application/json; charset=utf-8
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.aaf3dc1be3767a40.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-aaf3dc1be3767a40-01
```

Request body:
```json
{
  "url": "http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/Task_Pdf?pdf=1&lang=nb&task=Task_1",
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
      "value": "00-d804ad5eb7d5571dd2627a9d2eb1c242-894a6cba426761d6-01",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    },
    {
      "name": "AltinnStudioRuntime",
      "value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJjM2VlMDFmNzYyNjRkNzQ1MjM3MTRiYTFhYTQ1YWI0NyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYjFlNWYzYjQtZmRiYi00MzlmLTg2YjctODE2ZDkzYjc5OTg1IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    }
  ]
}
```

Response **200**, content-type `application/pdf`:

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 976: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+52 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.61c0340aa3154ce3.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-61c0340aa3154ce3-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5ZDY4YjE2NThkYWNhY2IyYzE1YzE0ZGU5NDJlMDhiZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNjJlZjJhYTAtOWZiMC00OTEwLTkzOGQtNDZkZTRkOGJmMDE0IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 977: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+54 ms, took 7.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9d68b1658dacacb2c15c14de942e08bd", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "62ef2aa0-9fb0-4910-938d-46de4d8bf014", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1402
content-type: multipart/form-data; boundary="c048352c-d249-4049-be87-f27bf50a1ba6"
idempotency-key: 01a26c27-a6bf-7a31-b66e-7e24f552dea8
if-instance-version-match: 17
if-process-state-version-match: 15
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.eb24f63635405240.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-eb24f63635405240-01
```

Request body:
```
--c048352c-d249-4049-be87-f27bf50a1ba6
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","refs":null,"generatedFromTask":"Task_Pdf","metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--c048352c-d249-4049-be87-f27bf50a1ba6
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

--c048352c-d249-4049-be87-f27bf50a1ba6--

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
        "flow": 6,
        "started": "2026-12-12T21:27:47.633886Z",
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
      },
      {
        "id": "eef28df1-dc03-4ff3-b719-dbc955973417",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6biecebvDTgn8gBkg",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/eef28df1-dc03-4ff3-b719-dbc955973417"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6biecebvDTgn8gBkg",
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
        "created": "2026-12-12T21:27:47.682531Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.682531Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.682531Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "eef28df1-dc03-4ff3-b719-dbc955973417"
  ],
  "replayed": false
}
```


### seq 978: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+62 ms, took 3.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27a6bf7a42a9d71bed228d673a
request-id: |d804ad5eb7d5571dd2627a9d2eb1c242.6a655f9d43204ab1.
traceparent: 00-d804ad5eb7d5571dd2627a9d2eb1c242-6a655f9d43204ab1-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_Pdf",
    "processNextSourceFlow": "6",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6ImFiODQwNzExLWJjYTUtNGUzMC05NGQxLWUzZmJjODYyYTM0YyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiRGVsZXRlRGF0YU9uUHJvY2Vzc0VuZCIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg2N30.<sig>"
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 6,
                      "started": "2026-12-12T21:27:47.633886Z",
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": null,
                    "ended": "2026-12-12T21:27:47.647149Z",
                    "endEvent": "EndEvent_1"
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.647149Z",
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
                          "flow": 6,
                          "started": "2026-12-12T21:27:47.633886Z",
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
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.647149Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:47.647149Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
                      "dataId": null,
                      "created": "2026-12-12T21:27:47.647149Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:47.647149Z",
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
      "state": "<signed state, 5012 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=18, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-a6bf-7a42-a9d7-1bed228d673a"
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
      "databaseId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 979: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+67 ms, took 1.5 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.e1cd2f04f46e47cc.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-e1cd2f04f46e47cc-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
      "status": "Enqueued",
      "labels": {
        "processNextSourceFlow": "6",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 0,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:27:47.686028+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.6910778+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.688484+00:00"
}
```


### seq 980: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskFinalization

+71 ms, took 1.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-7272-b23e-a56e351329b5
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-fdb9fb7c8da397ca-01
workflow-id: 01a26c27-a6e6-7b22-a70b-fc8cce1ca06a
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
  "workflowId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
  "mailbox": null,
  "stepId": "01a26c27-a6e6-7272-b23e-a56e351329b5",
  "executionReferenceTime": "2026-12-12T21:27:47.686028+00:00",
  "state": "<signed state, 5012 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=18, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6938439+00:00",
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
  "state": "<signed state, 5012 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=18, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 981: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommitProcessState

+74 ms, took 8.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-7b4d-aa04-5e56d12f209e
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-7a1e63481f80b4dc-01
workflow-id: 01a26c27-a6e6-7b22-a70b-fc8cce1ca06a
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
  "workflowId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
  "mailbox": null,
  "stepId": "01a26c27-a6e6-7b4d-aa04-5e56d12f209e",
  "executionReferenceTime": "2026-12-12T21:27:47.686028+00:00",
  "state": "<signed state, 5012 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=18, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.6968205+00:00",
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
        "flow": 6,
        "started": "2026-12-12T21:27:47.633886Z",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": null,
      "ended": "2026-12-12T21:27:47.647149Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.647149Z",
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
            "flow": 6,
            "started": "2026-12-12T21:27:47.633886Z",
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
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.647149Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:47.647149Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataId": null,
        "created": "2026-12-12T21:27:47.647149Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:47.647149Z",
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
  "state": "<signed state, 4800 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.647149Z, instanceVersion=19, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 982: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+75 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |65a4989f623008e0898ff9b6d9c71d89.c3568f5d8323b4d0.
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-c3568f5d8323b4d0-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJkNDMyMzJkYjFhMTY3MTA0NTk3Nzg1ZjlkMTRiM2VlNCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMTRlZTQ4Y2ItMTQ5Ni00OTI0LTg2NDAtMTQ4ZDg3YTM2YmQ4IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 983: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+77 ms, took 5.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "d43232db1a167104597785f9d14b3ee4", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "14ee48cb-1496-4924-8640-148d87a36bd8", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1676
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-7b4d-aa04-5e56d12f209e
if-instance-version-match: 18
if-process-state-version-match: 15
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |65a4989f623008e0898ff9b6d9c71d89.5641ef2e3f2a411f.
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-5641ef2e3f2a411f-01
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
      "ended": "2026-12-12T21:27:47.647149Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.647149Z",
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
            "flow": 6,
            "started": "2026-12-12T21:27:47.633886Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.647149Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:47.647149Z",
          "endEvent": "EndEvent_1"
        }
      },
      {
        "instanceId": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "created": "2026-12-12T21:27:47.647149Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:47.647149Z",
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
      "ended": "2026-12-12T21:27:47.647149Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:47.647149Z",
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
      },
      {
        "id": "eef28df1-dc03-4ff3-b719-dbc955973417",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6biecebvDTgn8gBkg",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/eef28df1-dc03-4ff3-b719-dbc955973417"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6biecebvDTgn8gBkg",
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
        "created": "2026-12-12T21:27:47.682531Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.682531Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.703061Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 984: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/DeleteDataOnProcessEnd

+84 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-75dc-b9a3-c98f02fa261a
namespace: ttd/dotnet-process-app
operation-id: DeleteDataOnProcessEnd
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-67cfe04bbdb2b144-01
workflow-id: 01a26c27-a6e6-7b22-a70b-fc8cce1ca06a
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
  "workflowId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
  "mailbox": null,
  "stepId": "01a26c27-a6e6-75dc-b9a3-c98f02fa261a",
  "executionReferenceTime": "2026-12-12T21:27:47.686028+00:00",
  "state": "<signed state, 4800 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.647149Z, instanceVersion=19, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.7072566+00:00",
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
  "state": "<signed state, 4800 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.647149Z, instanceVersion=19, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 985: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/ReleaseProcessingStatus

+86 ms, took 6.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-7bd2-bdfd-0553de8a3d2b
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-ffc000315c45c10a-01
workflow-id: 01a26c27-a6e6-7b22-a70b-fc8cce1ca06a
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
  "workflowId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
  "mailbox": null,
  "stepId": "01a26c27-a6e6-7bd2-bdfd-0553de8a3d2b",
  "executionReferenceTime": "2026-12-12T21:27:47.686028+00:00",
  "state": "<signed state, 4800 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:47.647149Z, instanceVersion=19, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.7094951+00:00",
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
  "state": "<signed state, 4789 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=None, Ended=2026-12-12T21:27:47.647149Z, instanceVersion=20, processStateVersion=17, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 986: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+87 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |65a4989f623008e0898ff9b6d9c71d89.b535d67a360a7267.
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-b535d67a360a7267-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI4OTRiY2RlZmMzOTE4OWE5MGJjZTNiMDhiNzA2NmQwZiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNDI5YzNhOWMtNWU2Zi00YzkzLTg3YzUtYzY4ZWNlMWY0ZjY4IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 987: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+89 ms, took 3.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "894bcdefc39189a90bce3b08b7066d0f", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "429c3a9c-5e6f-4c93-87c5-c68ece1f4f68", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 388
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a6e6-7bd2-bdfd-0553de8a3d2b
if-instance-version-match: 19
if-process-state-version-match: 16
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |65a4989f623008e0898ff9b6d9c71d89.c764667cd1863e5c.
traceparent: 00-65a4989f623008e0898ff9b6d9c71d89-c764667cd1863e5c-01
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
      "ended": "2026-12-12T21:27:47.647149Z",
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
      "ended": "2026-12-12T21:27:47.647149Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:47.647149Z",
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
      },
      {
        "id": "eef28df1-dc03-4ff3-b719-dbc955973417",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6biecebvDTgn8gBkg",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/eef28df1-dc03-4ff3-b719-dbc955973417"
        },
        "size": 602,
        "blobVersionId": "AaJsJ6biecebvDTgn8gBkg",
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
        "created": "2026-12-12T21:27:47.682531Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.682531Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.713985Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 988: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+120 ms, took 1.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.4ad894118cc3d864.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-4ad894118cc3d864-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a6e6-7b22-a70b-fc8cce1ca06a",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "6",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:27:47.686028+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.7442869+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.688484+00:00"
}
```


### seq 989: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=ab840711-bca5-4e30-94d1-e3fbc862a34c

+121 ms, took 3.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.1e4d03dbb925dec8.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-1e4d03dbb925dec8-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 182367 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c27-a6e6-7b'`)


### seq 990: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+126 ms, took 2.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |03a2cbfc9f893ded6ed868c5ece77db6.716257c2de22054e.
traceparent: 00-03a2cbfc9f893ded6ed868c5ece77db6-716257c2de22054e-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2332 bytes, JSON, same kind shown in full in C-01-create.md)

