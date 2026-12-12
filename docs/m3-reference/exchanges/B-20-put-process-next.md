# B-20 PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true

Run B, step `B-10-submit-2`, proxy seq 437, started 22:26:48.721, took 115 ms, status **200**, auth: user cookie.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 0
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
origin: http://local.altinn.cloud:8000
traceparent: 00-187196e4fe82107628c1c5f00d900186-34737a8084eddf4b-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
x-xsrf-token: <redacted>
```

(empty)


## Response: 200

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:26:48 GMT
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
      "started": "2026-12-12T21:26:48.750344Z",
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
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJrlufd6Nxn_fzRn0cA",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
      },
      "size": 178,
      "contentHash": null,
      "blobVersionId": "AaJsJrlufd6Nxn_fzRn0cA",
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
      "lastChanged": "2026-12-12T21:26:46.894135Z",
      "lastChangedBy": "30001"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:48.806185Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (28)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 438 | 2 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 439 | 7 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 440 | 9 | 5 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 441 | 15 | 4 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 442 | 19 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 443 | 26 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 444 | 27 | 8 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 445 | 36 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 446 | 39 | 21 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 447 | 42 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 448 | 44 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 449 | 49 | 10 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 450 | 64 | 2 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 451 | 67 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 452 | 68 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 453 | 70 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 454 | 76 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 455 | 78 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 456 | 80 | 7 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 457 | 81 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 458 | 82 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 459 | 95 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 460 | 98 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 461 | 105 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 462 | 109 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 463 | 111 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 464 | 111 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 465 | 111 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 438: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+2 ms, took 3.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.7823cd87b136ed02.
traceparent: 00-187196e4fe82107628c1c5f00d900186-7823cd87b136ed02-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1552 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 439: App -> PDP: POST /authorization/api/v1/decision

+7 ms, took 0.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2519
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.5c4fa612917533e9.
traceparent: 00-187196e4fe82107628c1c5f00d900186-5c4fa612917533e9-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2519 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 440: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+9 ms, took 5.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJrlufd6Nxn_fzRn0cA"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.37c1d4133a8b74c3.
traceparent: 00-187196e4fe82107628c1c5f00d900186-37c1d4133a8b74c3-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJrlufd6Nxn_fzRn0cA"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": "Andre kommentar",
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 441: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+15 ms, took 3.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |187196e4fe82107628c1c5f00d900186.c90013f2452eb755.
traceparent: 00-187196e4fe82107628c1c5f00d900186-c90013f2452eb755-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2N2FiMTdkYTI4NGM4ZjhiYzNmMzYzNGIyNjU4OTdlNCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGM5MTUzYWYtNWNkYy00ZTkzLWI2OWQtMzQ0NDRkMzhmMDQ0IiwibmJmIjoxNzk3MTEwODA4LCJleHAiOjE3OTcxMTI2MDgsImlhdCI6MTc5NzExMDgwOH0.<sig>
```


### seq 442: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+19 ms, took 4.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "67ab17da284c8f8bc3f3634b265897e4", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0c9153af-5cdc-4e93-b69d-34444d38f044", "nbf": 1797110808, "exp": 1797112608, "iat": 1797110808}
if-match: "AaJsJrlufd6Nxn_fzRn0cA"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.49ac724f34275043.
traceparent: 00-187196e4fe82107628c1c5f00d900186-49ac724f34275043-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJrlufd6Nxn_fzRn0cA"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": "Andre kommentar",
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 443: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+26 ms, took 0.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.4c5a9154bc5ccbda.
traceparent: 00-187196e4fe82107628c1c5f00d900186-4c5a9154bc5ccbda-01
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


### seq 444: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+27 ms, took 7.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-52ed00fab7274a8987d0bd145e51113b-17
request-id: |187196e4fe82107628c1c5f00d900186.d69098c5957f0e88.
traceparent: 00-187196e4fe82107628c1c5f00d900186-d69098c5957f0e88-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "4",
    "processNextTargetTask": "Task_2",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MDgsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4MDh9.<sig>"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:26:25.131028Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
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
      "state": "<signed state, 3675 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=17, processStateVersion=10, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c26-c0b0-730e-98ca-d1e4a4f77006",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 445: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+36 ms, took 5.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |187196e4fe82107628c1c5f00d900186.cdfabd0be8b24dca.
traceparent: 00-187196e4fe82107628c1c5f00d900186-cdfabd0be8b24dca-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-c0b0-730e-98ca-d1e4a4f77006",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:26:48.750344+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:48.7603195+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:48.754682+00:00"
}
```


### seq 446: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/AcquireProcessingStatus

+39 ms, took 20.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0b0-78b0-82ee-f6c7e280838e
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-f0d44525876bdc83b87b2b5c8623f06e-08b181022234d53e-01
workflow-id: 01a26c26-c0b0-730e-98ca-d1e4a4f77006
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
  "workflowId": "01a26c26-c0b0-730e-98ca-d1e4a4f77006",
  "mailbox": null,
  "stepId": "01a26c26-c0b0-78b0-82ee-f6c7e280838e",
  "executionReferenceTime": "2026-12-12T21:26:48.750344+00:00",
  "state": "<signed state, 3675 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=17, processStateVersion=10, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.7600357+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:26:25.131028Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": null,
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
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
  "state": "<signed state, 3695 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=18, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 447: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+42 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f0d44525876bdc83b87b2b5c8623f06e.578714cb31b3d1c6.
traceparent: 00-f0d44525876bdc83b87b2b5c8623f06e-578714cb31b3d1c6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI4YzdkOTc1ZmIxNWYyNmEzNzcxNmE1NGU5MjVmODY0YSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMmExODFiMWYtYzliOS00Y2I3LTgwOTUtMjE5MDVjNDc3ZWZlIiwibmJmIjoxNzk3MTEwODA4LCJleHAiOjE3OTcxMTI2MDgsImlhdCI6MTc5NzExMDgwOH0.<sig>
```


### seq 448: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+44 ms, took 4.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "8c7d975fb15f26a37716a54e925f864a", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2a181b1f-c9b9-4cb7-8095-21905c477efe", "nbf": 1797110808, "exp": 1797112608, "iat": 1797110808}
content-length: 493
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0b0-78b0-82ee-f6c7e280838e
if-instance-version-match: 17
if-process-state-version-match: 10
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f0d44525876bdc83b87b2b5c8623f06e.ca62b7cf932d4797.
traceparent: 00-f0d44525876bdc83b87b2b5c8623f06e-ca62b7cf932d4797-01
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
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJrlufd6Nxn_fzRn0cA",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 178,
        "blobVersionId": "AaJsJrlufd6Nxn_fzRn0cA",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:46.894135Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:48.767899Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 449: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+49 ms, took 10.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c26c0b0730e98cad1e4a4f77006
request-id: |f0d44525876bdc83b87b2b5c8623f06e.5298a9df119d0d88.
traceparent: 00-f0d44525876bdc83b87b2b5c8623f06e-5298a9df119d0d88-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "4",
    "processNextTargetTask": "Task_2",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MDgsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiUmVsZWFzZVByb2Nlc3NpbmdTdGF0dXMiXSwibmJmIjoxNzk3MTEwODA4fQ.<sig>"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 5,
                      "started": "2026-12-12T21:26:48.750344Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:48.750344Z",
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
                    },
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:48.750344Z",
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
                          "flow": 5,
                          "started": "2026-12-12T21:26:48.750344Z",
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
      "state": "<signed state, 3695 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=18, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c26-c0b0-730e-98ca-d1e4a4f77006"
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
      "databaseId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 450: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskFinalization

+64 ms, took 1.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-769f-834c-f078875fe2da
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-4429679f6b4e9c764fd68c767b267495-8e794d12f84c4a2f-01
workflow-id: 01a26c26-c0c4-7563-a2bc-432f6b8148be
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
  "workflowId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
  "mailbox": null,
  "stepId": "01a26c26-c0c4-769f-834c-f078875fe2da",
  "executionReferenceTime": "2026-12-12T21:26:48.771958+00:00",
  "state": "<signed state, 3695 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=18, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.7858189+00:00",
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
  "state": "<signed state, 3695 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=18, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 451: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommitProcessState

+67 ms, took 7.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-7c96-8c15-8830f9ea1e3e
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-4429679f6b4e9c764fd68c767b267495-a73b1c9794a30901-01
workflow-id: 01a26c26-c0c4-7563-a2bc-432f6b8148be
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
  "workflowId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
  "mailbox": null,
  "stepId": "01a26c26-c0c4-7c96-8c15-8830f9ea1e3e",
  "executionReferenceTime": "2026-12-12T21:26:48.771958+00:00",
  "state": "<signed state, 3695 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=18, processStateVersion=11, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.7888476+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 5,
        "started": "2026-12-12T21:26:48.750344Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:48.750344Z",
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
      },
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:48.750344Z",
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
            "flow": 5,
            "started": "2026-12-12T21:26:48.750344Z",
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
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 452: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+68 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4429679f6b4e9c764fd68c767b267495.b8acd77e21c7d022.
traceparent: 00-4429679f6b4e9c764fd68c767b267495-b8acd77e21c7d022-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiYjMxNTQyYjhhYmM0MmRmNGNiM2M0OGM2MzUwMzM1MiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYThiMDAxN2MtZWMwMy00NjE1LWE4YjctODYwYjcwMTk5YTE4IiwibmJmIjoxNzk3MTEwODA4LCJleHAiOjE3OTcxMTI2MDgsImlhdCI6MTc5NzExMDgwOH0.<sig>
```


### seq 453: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+70 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "bb31542b8abc42df4cb3c48c63503352", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "a8b0017c-ec03-4615-a8b7-860b70199a18", "nbf": 1797110808, "exp": 1797112608, "iat": 1797110808}
content-length: 1524
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-7c96-8c15-8830f9ea1e3e
if-instance-version-match: 18
if-process-state-version-match: 11
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4429679f6b4e9c764fd68c767b267495.a59ed54bf8876a4a.
traceparent: 00-4429679f6b4e9c764fd68c767b267495-a59ed54bf8876a4a-01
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
        "flow": 5,
        "started": "2026-12-12T21:26:48.750344Z",
        "elementId": "Task_2",
        "name": "Bekreftelse",
        "altinnTaskType": "confirmation",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:48.750344Z",
        "eventType": "process_EndTask",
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
      },
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:48.750344Z",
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
            "flow": 5,
            "started": "2026-12-12T21:26:48.750344Z",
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
        "flow": 5,
        "started": "2026-12-12T21:26:48.750344Z",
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
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJrlufd6Nxn_fzRn0cA",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 178,
        "blobVersionId": "AaJsJrlufd6Nxn_fzRn0cA",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:46.894135Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:48.793712Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 454: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CleanupGeneratedFromTask

+76 ms, took 0.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-78a5-babd-1cb046a1a085
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-4429679f6b4e9c764fd68c767b267495-a5c6a62f68e6e10c-01
workflow-id: 01a26c26-c0c4-7563-a2bc-432f6b8148be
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
  "workflowId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
  "mailbox": null,
  "stepId": "01a26c26-c0c4-78a5-babd-1cb046a1a085",
  "executionReferenceTime": "2026-12-12T21:26:48.771958+00:00",
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.7975062+00:00",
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
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 455: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskInitialization

+78 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-7ff4-9fd5-e74e2759353d
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-4429679f6b4e9c764fd68c767b267495-cd10507991682003-01
workflow-id: 01a26c26-c0c4-7563-a2bc-432f6b8148be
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
  "workflowId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
  "mailbox": null,
  "stepId": "01a26c26-c0c4-7ff4-9fd5-e74e2759353d",
  "executionReferenceTime": "2026-12-12T21:26:48.771958+00:00",
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.7997266+00:00",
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
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 456: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/ReleaseProcessingStatus

+80 ms, took 6.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110808, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110808}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-7106-b32f-4eea452f7a79
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-4429679f6b4e9c764fd68c767b267495-c31e74c3de29257e-01
workflow-id: 01a26c26-c0c4-7563-a2bc-432f6b8148be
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
  "workflowId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
  "mailbox": null,
  "stepId": "01a26c26-c0c4-7106-b32f-4eea452f7a79",
  "executionReferenceTime": "2026-12-12T21:26:48.771958+00:00",
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=19, processStateVersion=12, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:28.8015852+00:00",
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
  "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=20, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 457: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+81 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4429679f6b4e9c764fd68c767b267495.d64d76e0c5d5e84d.
traceparent: 00-4429679f6b4e9c764fd68c767b267495-d64d76e0c5d5e84d-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2OWZiYzJjNTI4MmU1YzgyZDdlZTVmMDM1YWM1ZDUwNyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMTBhZTYxNWEtZjhmYi00NmQ5LWIwNDQtYTAxY2NkNjIzMDhhIiwibmJmIjoxNzk3MTEwODA4LCJleHAiOjE3OTcxMTI2MDgsImlhdCI6MTc5NzExMDgwOH0.<sig>
```


### seq 458: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+82 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "69fbc2c5282e5c82d7ee5f035ac5d507", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "10ae615a-f8fb-46d9-b044-a01ccd62308a", "nbf": 1797110808, "exp": 1797112608, "iat": 1797110808}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-c0c4-7106-b32f-4eea452f7a79
if-instance-version-match: 19
if-process-state-version-match: 12
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4429679f6b4e9c764fd68c767b267495.92e9068fa7dbed89.
traceparent: 00-4429679f6b4e9c764fd68c767b267495-92e9068fa7dbed89-01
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
        "flow": 5,
        "started": "2026-12-12T21:26:48.750344Z",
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
      "status": "idle",
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 5,
        "started": "2026-12-12T21:26:48.750344Z",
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
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJrlufd6Nxn_fzRn0cA",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
        },
        "size": 178,
        "blobVersionId": "AaJsJrlufd6Nxn_fzRn0cA",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:26:25.227069Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:46.894135Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:48.806185Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 459: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+95 ms, took 2.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |187196e4fe82107628c1c5f00d900186.97a39fbe26d92f83.
traceparent: 00-187196e4fe82107628c1c5f00d900186-97a39fbe26d92f83-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:48.771958+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:48.819492+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:48.774484+00:00"
}
```


### seq 460: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=52ed00fa-b727-4a89-87d0-bd145e51113b

+98 ms, took 5.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |187196e4fe82107628c1c5f00d900186.63f93ce321abf4e2.
traceparent: 00-187196e4fe82107628c1c5f00d900186-63f93ce321abf4e2-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 119357 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c26-c0c4-75'`)


### seq 461: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+105 ms, took 4.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.6f8220a0135a7be3.
traceparent: 00-187196e4fe82107628c1c5f00d900186-6f8220a0135a7be3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1567 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 462: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+109 ms, took 1.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.82efe38fc16d1042.
traceparent: 00-187196e4fe82107628c1c5f00d900186-82efe38fc16d1042-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1567 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 463: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+111 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |187196e4fe82107628c1c5f00d900186.c21db3710a1b290f.
traceparent: 00-187196e4fe82107628c1c5f00d900186-c21db3710a1b290f-01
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


### seq 464: App -> PDP: POST /authorization/api/v1/decision

+111 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 3269
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |187196e4fe82107628c1c5f00d900186.d4a9735d8397ac0b.
traceparent: 00-187196e4fe82107628c1c5f00d900186-d4a9735d8397ac0b-01
x-forwarded-for: 10.89.1.1
```

Request body:
(3269 bytes, JSON, same kind shown in full in B-02-post-instances.md)

Response **200**, content-type `application/json`:

(2460 bytes, JSON, same kind shown in full in B-03-get-enriched.md)


### seq 465: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+111 ms, took 3.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |187196e4fe82107628c1c5f00d900186.3d7b8f988ecaacd3.
traceparent: 00-187196e4fe82107628c1c5f00d900186-3d7b8f988ecaacd3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-c0c4-7563-a2bc-432f6b8148be",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "4",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:48.771958+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:48.8359231+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:48.774484+00:00"
}
```

