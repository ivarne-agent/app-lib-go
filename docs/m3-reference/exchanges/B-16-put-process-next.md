# B-16 PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true

Run B, step `B-08-reject`, proxy seq 391, started 22:26:41.969, took 206 ms, status **200**, auth: user cookie.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 19
content-type: application/json
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
origin: http://local.altinn.cloud:8000
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-7ae534f8664ea7ef-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
x-xsrf-token: <redacted>
```

```json
{
  "action": "reject"
}
```


## Response: 200

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:26:41 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
  "instanceOwner": {
    "partyId": "530001",
    "personNumber": "01019050188",
    "organisationNumber": null,
    "username": null,
    "externalIdentifier": null,
    "party": {
      "partyId": 530001,
      "partyUuid": "00000000-0000-0000-0000-000000530001",
      "partyTypeName": 1,
      "ssn": "01019050188",
      "orgNumber": null,
      "unitType": null,
      "name": "Gunnar Skjema",
      "isDeleted": false
    }
  },
  "appId": "ttd/dotnet-process-app",
  "org": "ttd",
  "selfLinks": {
    "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
    "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
  },
  "dueBefore": null,
  "visibleAfter": "2026-12-12T21:26:25.1381742Z",
  "process": {
    "currentTask": {
      "actions": {
        "read": true,
        "write": true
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
        }
      ],
      "read": true,
      "write": true,
      "elementType": "Task",
      "flow": 4,
      "started": "2026-12-12T21:26:41.991097Z",
      "elementId": "Task_1",
      "name": "Utfylling",
      "altinnTaskType": "data",
      "ended": null,
      "validated": null,
      "flowType": "AbandonCurrentMoveToNext"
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
    "started": "2026-12-12T21:26:25.131028Z",
    "startEvent": "StartEvent_1",
    "ended": null,
    "endEvent": null
  },
  "status": {
    "isArchived": false,
    "archived": null,
    "isSoftDeleted": false,
    "softDeleted": null,
    "isHardDeleted": false,
    "hardDeleted": null,
    "readStatus": 1,
    "substatus": null
  },
  "completeConfirmations": null,
  "data": [
    {
      "id": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
      "dataType": "skjema",
      "filename": null,
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJo1-cUSSp-TWrkR4JQ",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
      },
      "size": 184,
      "contentHash": null,
      "blobVersionId": "AaJsJo1-cUSSp-TWrkR4JQ",
      "locked": false,
      "refs": null,
      "isRead": true,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:26:25.227069Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:35.6463Z",
      "lastChangedBy": "30001"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:42.104559Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (27)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 392 | 4 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 393 | 10 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 394 | 12 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 395 | 14 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 396 | 19 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 397 | 20 | 5 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 398 | 27 | 53 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 399 | 81 | 20 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 400 | 83 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 401 | 85 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 402 | 91 | 6 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 403 | 106 | 9 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 404 | 107 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 405 | 109 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 406 | 117 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 407 | 120 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 408 | 122 | 16 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 409 | 123 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 410 | 125 | 12 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 411 | 130 | 5 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 412 | 192 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 413 | 195 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 414 | 199 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 415 | 201 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 416 | 203 | 1 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 417 | 203 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 418 | 204 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 392: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+4 ms, took 4.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.c8f3c31b14cf59ec.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-c8f3c31b14cf59ec-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1565 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 393: App -> PDP: POST /authorization/api/v1/decision

+10 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2520
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.5f064232c117d7dd.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-5f064232c117d7dd-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2520 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 394: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+12 ms, took 2.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.31080ad63d210132.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-31080ad63d210132-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIwMGM2MTlkOWFjYTY0NjY3NWVhOWU5ZmRkZjNiZWJiYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMDMwNGEyZTAtZDcwNC00MGJmLWI1OWUtMmJhNTg1YjcyNmMzIiwibmJmIjoxNzk3MTEwODAxLCJleHAiOjE3OTcxMTI2MDEsImlhdCI6MTc5NzExMDgwMX0.<sig>
```


### seq 395: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+14 ms, took 3.7 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "00c619d9aca646675ea9e9fddf3bebbc", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0304a2e0-d704-40bf-b59e-2ba585b726c3", "nbf": 1797110801, "exp": 1797112601, "iat": 1797110801}
if-match: "AaJsJo1-cUSSp-TWrkR4JQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.29783270bb63db8f.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-29783270bb63db8f-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJo1-cUSSp-TWrkR4JQ"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": "Første kommentar",
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 396: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+19 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.d72ef8f8db600f5c.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-d72ef8f8db600f5c-01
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


### seq 397: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+20 ms, took 5.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-52ed00fab7274a8987d0bd145e51113b-13
request-id: |b8b8f037384e67c857b6f1563d41e8c2.0ab65a5ecb690127.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-0ab65a5ecb690127-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "3",
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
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
    "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MDEsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4MDF9.<sig>"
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:26:37.599647Z",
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 4,
                      "started": null,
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
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_AbandonTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:26:37.599647Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 4,
                          "started": null,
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
      "state": "<signed state, 3694 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c26-a647-713a-bca3-d721ec54b383",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 398: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+27 ms, took 52.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.06bd29d1f920d98c.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-06bd29d1f920d98c-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-a647-713a-bca3-d721ec54b383",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:26:41.991097+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:42.047329+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:41.993593+00:00"
}
```


### seq 399: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/AcquireProcessingStatus

+81 ms, took 20.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110801, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110801}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a647-7f30-b1c4-1ddb9e09216b
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-1806b04042cb9f413252b43aa5c31310-64c86b83f2ceecf6-01
workflow-id: 01a26c26-a647-713a-bca3-d721ec54b383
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
  "workflowId": "01a26c26-a647-713a-bca3-d721ec54b383",
  "mailbox": null,
  "stepId": "01a26c26-a647-7f30-b1c4-1ddb9e09216b",
  "executionReferenceTime": "2026-12-12T21:26:41.991097+00:00",
  "state": "<signed state, 3694 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:22.0495663+00:00",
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:26:37.599647Z",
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": null,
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
    "events": [
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": null,
        "eventType": "process_AbandonTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:26:37.599647Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": null,
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 4,
            "started": null,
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
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 400: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+83 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |1806b04042cb9f413252b43aa5c31310.04204304af803609.
traceparent: 00-1806b04042cb9f413252b43aa5c31310-04204304af803609-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIwZmVlZmQ3ODVjYzYwMGU1NGU3ZjMzMTgwNzYwMzI5ZiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzk1OTU5ZTMtODI4Yy00NjkwLWIzMjAtMjk0N2MxNjUxNmI4IiwibmJmIjoxNzk3MTEwODAyLCJleHAiOjE3OTcxMTI2MDIsImlhdCI6MTc5NzExMDgwMn0.<sig>
```


### seq 401: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+85 ms, took 5.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "0feefd785cc600e54e7f33180760329f", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "395959e3-828c-4690-b320-2947c16516b8", "nbf": 1797110802, "exp": 1797112602, "iat": 1797110802}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a647-7f30-b1c4-1ddb9e09216b
if-instance-version-match: 13
if-process-state-version-match: 7
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |1806b04042cb9f413252b43aa5c31310.1a9e138a700c3b9e.
traceparent: 00-1806b04042cb9f413252b43aa5c31310-1a9e138a700c3b9e-01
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:26:37.599647Z",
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
    "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
    },
    "visibleAfter": "2026-12-12T21:26:25.1381742Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:26:37.599647Z",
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
      "readStatus": "Read"
    },
    "data": [
      {
        "id": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJo1-cUSSp-TWrkR4JQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 184,
        "blobVersionId": "AaJsJo1-cUSSp-TWrkR4JQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:35.6463Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:42.057102Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 402: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+91 ms, took 6.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c26a647713abca3d721ec54b383
request-id: |1806b04042cb9f413252b43aa5c31310.9a4f37f3f97ec5b3.
traceparent: 00-1806b04042cb9f413252b43aa5c31310-9a4f37f3f97ec5b3-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "3",
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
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
    "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MDIsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrSW5pdGlhbGl6YXRpb24iLCJSZWxlYXNlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4MDJ9.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: Task_2 -> Task_1",
      "steps": [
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:26:37.599647Z",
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 4,
                      "started": "2026-12-12T21:26:41.991097Z",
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
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:41.991097Z",
                      "eventType": "process_AbandonTask",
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
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:26:37.599647Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:41.991097Z",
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
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 4,
                          "started": "2026-12-12T21:26:41.991097Z",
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
            "processNextElement": "Task_1"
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
            "processNextElement": "Task_1"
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
      "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c26-a647-713a-bca3-d721ec54b383"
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
      "databaseId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 403: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommitProcessState

+106 ms, took 8.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110802, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110802}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-73c6-b750-e559b17c95f0
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-72a05dce95c9f161-01
workflow-id: 01a26c26-a68e-7fd8-bc68-eedc1b70ab18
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
  "workflowId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
  "mailbox": null,
  "stepId": "01a26c26-a68e-73c6-b750-e559b17c95f0",
  "executionReferenceTime": "2026-12-12T21:26:42.062361+00:00",
  "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=14, processStateVersion=8, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:22.0754166+00:00",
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:26:37.599647Z",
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:26:41.991097Z",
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
    "events": [
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:41.991097Z",
        "eventType": "process_AbandonTask",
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
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:26:37.599647Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:41.991097Z",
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
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 4,
            "started": "2026-12-12T21:26:41.991097Z",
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
      }
    ]
  }
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 404: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+107 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9da1b66c2e8ab50cf3517b037c7afc67.8d8e1ab8da4ae9ab.
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-8d8e1ab8da4ae9ab-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJlNTZkZTFmN2FiZjMwMjVhZmQ2NmM4MzA1ZmE3YmY5OSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZTdkYTExNWEtMTMyMi00MjAyLWJjMTYtZGViYjgwN2FkMTczIiwibmJmIjoxNzk3MTEwODAyLCJleHAiOjE3OTcxMTI2MDIsImlhdCI6MTc5NzExMDgwMn0.<sig>
```


### seq 405: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+109 ms, took 4.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "e56de1f7abf3025afd66c8305fa7bf99", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "e7da115a-1322-4202-bc16-debb807ad173", "nbf": 1797110802, "exp": 1797112602, "iat": 1797110802}
content-length: 1517
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-73c6-b750-e559b17c95f0
if-instance-version-match: 14
if-process-state-version-match: 8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9da1b66c2e8ab50cf3517b037c7afc67.538c5925d01299ae.
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-538c5925d01299ae-01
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:26:41.991097Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "AbandonCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:41.991097Z",
        "eventType": "process_AbandonTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:26:37.599647Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:41.991097Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 4,
            "started": "2026-12-12T21:26:41.991097Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "AbandonCurrentMoveToNext"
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
    "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
    },
    "visibleAfter": "2026-12-12T21:26:25.1381742Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:26:41.991097Z",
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
      "readStatus": "Read"
    },
    "data": [
      {
        "id": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJo1-cUSSp-TWrkR4JQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 184,
        "blobVersionId": "AaJsJo1-cUSSp-TWrkR4JQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:35.6463Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:42.081437Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 406: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CleanupGeneratedFromTask

+117 ms, took 1.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110802, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110802}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-7094-bd72-375cf9bedabf
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-defbfe00cc031e49-01
workflow-id: 01a26c26-a68e-7fd8-bc68-eedc1b70ab18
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
  "workflowId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
  "mailbox": null,
  "stepId": "01a26c26-a68e-7094-bd72-375cf9bedabf",
  "executionReferenceTime": "2026-12-12T21:26:42.062361+00:00",
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:22.0861371+00:00",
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
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 407: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskInitialization

+120 ms, took 1.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110802, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110802}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-7f89-8079-49e655de1d37
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-8bfceef58b87bcf9-01
workflow-id: 01a26c26-a68e-7fd8-bc68-eedc1b70ab18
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
  "workflowId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
  "mailbox": null,
  "stepId": "01a26c26-a68e-7f89-8079-49e655de1d37",
  "executionReferenceTime": "2026-12-12T21:26:42.062361+00:00",
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:22.0892024+00:00",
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
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 408: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/ReleaseProcessingStatus

+122 ms, took 15.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110802, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110802}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-70fe-8723-3b2b4d57db9e
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-6c532314c0b60e7d-01
workflow-id: 01a26c26-a68e-7fd8-bc68-eedc1b70ab18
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
  "workflowId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
  "mailbox": null,
  "stepId": "01a26c26-a68e-70fe-8723-3b2b4d57db9e",
  "executionReferenceTime": "2026-12-12T21:26:42.062361+00:00",
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=15, processStateVersion=9, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:22.0916203+00:00",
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
  "state": "<signed state, 3689 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=16, processStateVersion=10, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 409: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+123 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9da1b66c2e8ab50cf3517b037c7afc67.c4db33a106d8c757.
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-c4db33a106d8c757-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJmMGZkZTAyZTUxZTQyNmM3YWY5M2NhMGUzYWYzZjY0MCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNjRkYzNlMzgtZDhhMS00MGU0LThlZTgtZDU3YTVmNWY4MjhiIiwibmJmIjoxNzk3MTEwODAyLCJleHAiOjE3OTcxMTI2MDIsImlhdCI6MTc5NzExMDgwMn0.<sig>
```


### seq 410: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+125 ms, took 12.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "f0fde02e51e426c7af93ca0e3af3f640", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "64dc3e38-d8a1-40e4-8ee8-d57a5f5f828b", "nbf": 1797110802, "exp": 1797112602, "iat": 1797110802}
content-length: 493
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-a68e-70fe-8723-3b2b4d57db9e
if-instance-version-match: 15
if-process-state-version-match: 9
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9da1b66c2e8ab50cf3517b037c7afc67.63bd545c47d9a47d.
traceparent: 00-9da1b66c2e8ab50cf3517b037c7afc67-63bd545c47d9a47d-01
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:26:41.991097Z",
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
    "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
    },
    "visibleAfter": "2026-12-12T21:26:25.1381742Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 4,
        "started": "2026-12-12T21:26:41.991097Z",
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
      "readStatus": "Read"
    },
    "data": [
      {
        "id": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJo1-cUSSp-TWrkR4JQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 184,
        "blobVersionId": "AaJsJo1-cUSSp-TWrkR4JQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:35.6463Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:42.104559Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 411: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+130 ms, took 5.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.ae23f748bd44a954.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-ae23f748bd44a954-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 3,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:26:42.062361+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:42.1047948+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:42.066038+00:00"
}
```


### seq 412: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+192 ms, took 2.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.29dd7e8dbe0ef996.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-29dd7e8dbe0ef996-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:26:42.062361+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:42.1640763+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:42.066038+00:00"
}
```


### seq 413: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=52ed00fa-b727-4a89-87d0-bd145e51113b

+195 ms, took 3.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.3aa757e2765b0f9d.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-3aa757e2765b0f9d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 84385 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c26-a68e-7f'`)


### seq 414: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+199 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.394239243417dae0.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-394239243417dae0-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1554 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 415: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+201 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.f0ee01249404c955.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-f0ee01249404c955-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1554 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 416: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+203 ms, took 0.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |b8b8f037384e67c857b6f1563d41e8c2.4ba56bb5f78b356d.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-4ba56bb5f78b356d-01
```

Request body:
```json
[
  530001
]
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
[
  {
    "partyId": 530001,
    "partyUuid": "00000000-0000-0000-0000-000000530001",
    "partyTypeName": 1,
    "orgNumber": null,
    "ssn": "01019050188",
    "unitType": null,
    "name": "Gunnar Skjema",
    "isDeleted": false,
    "onlyHierarchyElementWithNoAccess": false,
    "person": {
      "ssn": "01019050188",
      "name": "Gunnar Skjema",
      "firstName": "Gunnar",
      "middleName": null,
      "lastName": "Skjema",
      "telephoneNumber": null,
      "mobileNumber": "+4799530001",
      "mailingAddress": null,
      "mailingPostalCode": null,
      "mailingPostalCity": null,
      "addressMunicipalNumber": null,
      "addressMunicipalName": null,
      "addressStreetName": null,
      "addressHouseNumber": null,
      "addressHouseLetter": null,
      "addressPostalCode": null,
      "addressCity": null,
      "dateOfDeath": null
    },
    "organization": null,
    "childParties": null
  }
]
```


### seq 417: App -> PDP: POST /authorization/api/v1/decision

+203 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2800
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b8b8f037384e67c857b6f1563d41e8c2.237c1b09b14b27b6.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-237c1b09b14b27b6-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2800 bytes, JSON, same kind shown in full in B-02-post-instances.md)

Response **200**, content-type `application/json`:

(1235 bytes, JSON, same kind shown in full in B-03-get-enriched.md)


### seq 418: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+204 ms, took 1.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b8b8f037384e67c857b6f1563d41e8c2.670491a49784fbd4.
traceparent: 00-b8b8f037384e67c857b6f1563d41e8c2-670491a49784fbd4-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-a68e-7fd8-bc68-eedc1b70ab18",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:26:42.062361+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:42.1752804+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:42.066038+00:00"
}
```

