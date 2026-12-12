# B-23 PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true

Run B, step `B-11-confirm`, proxy seq 478, started 22:26:52.999, took 152 ms, status **200**, auth: user cookie.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/process/next?language=nb&returnInstance=true` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 20
content-type: application/json
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
origin: http://local.altinn.cloud:8000
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-f0f669c1114e45a8-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
x-xsrf-token: <redacted>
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
date: Sat, 12 Dec 2026 21:26:52 GMT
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
    "started": "2026-12-12T21:26:25.131028Z",
    "startEvent": "StartEvent_1",
    "ended": "2026-12-12T21:26:53.039194Z",
    "endEvent": "EndEvent_1"
  },
  "status": {
    "isArchived": true,
    "archived": "2026-12-12T21:26:53.039194Z",
    "isSoftDeleted": false,
    "softDeleted": null,
    "isHardDeleted": false,
    "hardDeleted": null,
    "readStatus": 2,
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
    },
    {
      "id": "4b63a3e2-486e-46e3-94c0-76043b45d337",
      "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
      "dataType": "ref-data-as-pdf",
      "filename": "Kvittering.pdf",
      "contentType": "application/pdf",
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJtGUdVCIpIBE38oSbw",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337"
      },
      "size": 602,
      "contentHash": null,
      "blobVersionId": "AaJsJtGUdVCIpIBE38oSbw",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [
        {
          "value": "Task_Pdf",
          "relation": "GeneratedFrom",
          "valueType": "Task"
        }
      ],
      "created": "2026-12-12T21:26:53.076259Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:53.076259Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:53.118309Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (38)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 479 | 2 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 480 | 5 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 481 | 7 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 482 | 10 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 483 | 13 | 5 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 484 | 19 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 485 | 20 | 5 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 486 | 26 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 487 | 29 | 16 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 488 | 30 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 489 | 32 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 490 | 38 | 6 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 491 | 50 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 492 | 53 | 8 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 493 | 54 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 494 | 56 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 495 | 64 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 496 | 66 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 497 | 69 | 20 | Engine -> App | POST | `**ExecuteServiceTask**` | callback JWT | 200 |
| 498 | 70 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 499 | 72 | 0 | &nbsp;&nbsp;&nbsp;&nbsp;App -> PDF | POST | `/pdf` | none | 200 |
| 500 | 73 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 501 | 75 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 502 | 79 | 5 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 503 | 83 | 6 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 504 | 93 | 2 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 505 | 96 | 12 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 506 | 98 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 507 | 100 | 7 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 508 | 110 | 2 | Engine -> App | POST | `**DeleteDataOnProcessEnd**` | callback JWT | 200 |
| 509 | 114 | 8 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 510 | 114 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 511 | 116 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 512 | 136 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 513 | 140 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 514 | 147 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 515 | 149 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 516 | 151 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |

## Call details

### seq 479: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+2 ms, took 2.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.09938a55aadebbf3.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-09938a55aadebbf3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1567 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 480: App -> PDP: POST /authorization/api/v1/decision

+5 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2521
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.0c97acefe886c517.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-0c97acefe886c517-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2521 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 481: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+7 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJrlufd6Nxn_fzRn0cA"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.248fcb10154b476d.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-248fcb10154b476d-01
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


### seq 482: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+10 ms, took 2.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c4f0203a010a497ee156abd3eb212c05.d62303f894342ac3.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-d62303f894342ac3-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiNzA5YzIzZGYzZDg1Zjg2MjkwNWJjZjViZjVlYmQyNyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNGY5YTFjMTUtMzllMy00NDU2LWI1ZTEtMWUxOTBjZDM3OTg3IiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 483: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+13 ms, took 5.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "b709c23df3d85f862905bcf5bf5ebd27", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "4f9a1c15-39e3-4456-b5e1-1e190cd37987", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
if-match: "AaJsJrlufd6Nxn_fzRn0cA"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.446788ed3e469f5b.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-446788ed3e469f5b-01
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


### seq 484: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+19 ms, took 0.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.b05928bb0725f7df.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-b05928bb0725f7df-01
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


### seq 485: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+20 ms, took 5.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-52ed00fab7274a8987d0bd145e51113b-20
request-id: |c4f0203a010a497ee156abd3eb212c05.436080abcfa3881c.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-436080abcfa3881c-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "5",
    "processNextTargetTask": "Task_Pdf",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MTMsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4MTN9.<sig>"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:26:25.131028Z",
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
      "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=20, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c26-d15d-727a-9ce0-5f02e72eb186",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 486: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+26 ms, took 3.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c4f0203a010a497ee156abd3eb212c05.724b5f5f689708dd.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-724b5f5f689708dd-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-d15d-727a-9ce0-5f02e72eb186",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "5",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:26:53.020723+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:53.027399+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:53.023062+00:00"
}
```


### seq 487: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/AcquireProcessingStatus

+29 ms, took 15.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d15d-7d70-b471-3e4cc0c9e1c5
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-b2fb4e4e676d69d2d4ce46e36073f722-c0e37040c073561b-01
workflow-id: 01a26c26-d15d-727a-9ce0-5f02e72eb186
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
  "workflowId": "01a26c26-d15d-727a-9ce0-5f02e72eb186",
  "mailbox": null,
  "stepId": "01a26c26-d15d-7d70-b471-3e4cc0c9e1c5",
  "executionReferenceTime": "2026-12-12T21:26:53.020723+00:00",
  "state": "<signed state, 3700 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_2, Ended=None, instanceVersion=20, processStateVersion=13, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.0277057+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:26:25.131028Z",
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
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=21, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 488: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+30 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |b2fb4e4e676d69d2d4ce46e36073f722.85cc9d6b7691721a.
traceparent: 00-b2fb4e4e676d69d2d4ce46e36073f722-85cc9d6b7691721a-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJkMmVhNDZkM2Y3ZDAwNTAxYTAxZDQyNzVjMjA1M2JhZSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNTE4MmFhMDgtNzFlZS00MzE3LWFkYTUtYmYyZTRlY2JjNGM1IiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 489: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+32 ms, took 4.6 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "d2ea46d3f7d00501a01d4275c2053bae", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "5182aa08-71ee-4317-ada5-bf2e4ecbc4c5", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
content-length: 504
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d15d-7d70-b471-3e4cc0c9e1c5
if-instance-version-match: 20
if-process-state-version-match: 13
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b2fb4e4e676d69d2d4ce46e36073f722.d0800c809f51313b.
traceparent: 00-b2fb4e4e676d69d2d4ce46e36073f722-d0800c809f51313b-01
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
    "lastChanged": "2026-12-12T21:26:53.033943Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 490: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+38 ms, took 6.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c26d15d727a9ce05f02e72eb186
request-id: |b2fb4e4e676d69d2d4ce46e36073f722.e64fc157c0a91d7c.
traceparent: 00-b2fb4e4e676d69d2d4ce46e36073f722-e64fc157c0a91d7c-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_2",
    "processNextSourceFlow": "5",
    "processNextTargetTask": "Task_Pdf",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MTMsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiRXhlY3V0ZVNlcnZpY2VUYXNrIl0sIm5iZiI6MTc5NzExMDgxM30.<sig>"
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
                  "newProcessState": {
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 6,
                      "started": "2026-12-12T21:26:53.020723Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:53.020723Z",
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
                    },
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:53.020723Z",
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
                          "flow": 6,
                          "started": "2026-12-12T21:26:53.020723Z",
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
      "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=21, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c26-d15d-727a-9ce0-5f02e72eb186"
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
      "databaseId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 491: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskFinalization

+50 ms, took 1.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-7460-b795-0cf2de4d294f
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-2b051a33ba2fe59d-01
workflow-id: 01a26c26-d16f-7913-942d-2c1cb927aa77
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
  "workflowId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
  "mailbox": null,
  "stepId": "01a26c26-d16f-7460-b795-0cf2de4d294f",
  "executionReferenceTime": "2026-12-12T21:26:53.039194+00:00",
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=21, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.0492859+00:00",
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
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=21, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 492: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommitProcessState

+53 ms, took 8.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-709b-919a-46e1f8021780
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-ee9492b18a8b90c2-01
workflow-id: 01a26c26-d16f-7913-942d-2c1cb927aa77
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
  "workflowId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
  "mailbox": null,
  "stepId": "01a26c26-d16f-709b-919a-46e1f8021780",
  "executionReferenceTime": "2026-12-12T21:26:53.039194+00:00",
  "state": "<signed state, 3696 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_2, Ended=None, instanceVersion=21, processStateVersion=14, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.052236+00:00",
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
    "newProcessState": {
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 6,
        "started": "2026-12-12T21:26:53.020723Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:53.020723Z",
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
      },
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:53.020723Z",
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
            "flow": 6,
            "started": "2026-12-12T21:26:53.020723Z",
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
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 493: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+54 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e234fa9ffcf9f95c029f596272bcadd5.3c9e933bddab6b6a.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-3c9e933bddab6b6a-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiYWE3MjYyNDY5ODBiOTNjMGUzNTIzNTlmMjJjYmE2MSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGJmZDFiMGEtN2IzYS00NzFhLTliYjAtNTRiMmRjZTFhY2FiIiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 494: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+56 ms, took 4.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "baa726246980b93c0e352359f22cba61", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0bfd1b0a-7b3a-471a-9bb0-54b2dce1acab", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
content-length: 1505
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-709b-919a-46e1f8021780
if-instance-version-match: 21
if-process-state-version-match: 14
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e234fa9ffcf9f95c029f596272bcadd5.f74b725a179405ce.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-f74b725a179405ce-01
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
        "flow": 6,
        "started": "2026-12-12T21:26:53.020723Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:53.020723Z",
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
            "flow": 5,
            "started": "2026-12-12T21:26:48.750344Z",
            "elementId": "Task_2",
            "name": "Bekreftelse",
            "altinnTaskType": "confirmation",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:53.020723Z",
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
            "flow": 6,
            "started": "2026-12-12T21:26:53.020723Z",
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
        "flow": 6,
        "started": "2026-12-12T21:26:53.020723Z",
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
    "lastChanged": "2026-12-12T21:26:53.058233Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 495: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CleanupGeneratedFromTask

+64 ms, took 1.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-7997-829a-e36f09a5d925
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-8fd672c656f0de4e-01
workflow-id: 01a26c26-d16f-7913-942d-2c1cb927aa77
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
  "workflowId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
  "mailbox": null,
  "stepId": "01a26c26-d16f-7997-829a-e36f09a5d925",
  "executionReferenceTime": "2026-12-12T21:26:53.039194+00:00",
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.062628+00:00",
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
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 496: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskInitialization

+66 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-77a5-8594-99ce59ff7db3
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-934b777c25348413-01
workflow-id: 01a26c26-d16f-7913-942d-2c1cb927aa77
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
  "workflowId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
  "mailbox": null,
  "stepId": "01a26c26-d16f-77a5-8594-99ce59ff7db3",
  "executionReferenceTime": "2026-12-12T21:26:53.039194+00:00",
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.0652295+00:00",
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
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 497: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/ExecuteServiceTask

+69 ms, took 20.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d16f-7557-8294-fcfa98099812
namespace: ttd/dotnet-process-app
operation-id: ExecuteServiceTask: 0
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-2dd380fb8a90a21a-01
workflow-id: 01a26c26-d16f-7913-942d-2c1cb927aa77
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
  "workflowId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
  "mailbox": null,
  "stepId": "01a26c26-d16f-7557-8294-fcfa98099812",
  "executionReferenceTime": "2026-12-12T21:26:53.039194+00:00",
  "state": "<signed state, 3681 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=22, processStateVersion=15, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:36:53.0681152+00:00",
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
  "state": "<signed state, 5055 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=23, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 498: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+70 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e234fa9ffcf9f95c029f596272bcadd5.ccf879e5c009ef49.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-ccf879e5c009ef49-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI1MWVhYTE2YWM1ODU0OTFiZDU5MjI0ZWI5ZjQ3MTNhZiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNmNhMWI5MDMtZTg5ZS00ZDFmLTlkNmItZWM0NmJiNTM5OGIzIiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 499: App -> PDF: POST /pdf

+72 ms, took 0.4 ms, target `http://pdf.local.altinn.cloud:8000`, auth: none

Request headers:
```
content-length: 1929
content-type: application/json; charset=utf-8
request-id: |e234fa9ffcf9f95c029f596272bcadd5.186f52320140bf45.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-186f52320140bf45-01
```

Request body:
```json
{
  "url": "http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/Task_Pdf?pdf=1&lang=nb&task=Task_1",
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
      "value": "00-e234fa9ffcf9f95c029f596272bcadd5-886251dd99aecd40-01",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    },
    {
      "name": "AltinnStudioRuntime",
      "value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI1MWVhYTE2YWM1ODU0OTFiZDU5MjI0ZWI5ZjQ3MTNhZiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNmNhMWI5MDMtZTg5ZS00ZDFmLTlkNmItZWM0NmJiNTM5OGIzIiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    }
  ]
}
```

Response **200**, content-type `application/pdf`:

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 500: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+73 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e234fa9ffcf9f95c029f596272bcadd5.1d31ce09b130ad3b.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-1d31ce09b130ad3b-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiNmUyZjdmODZkY2MxNGYzZmYwOTdlODI5NTMwMDYyYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzRkOTRiNjktYzIzNS00OTNkLWExMmEtYzJjNTgyZjM1MDBjIiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 501: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+75 ms, took 4.7 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "b6e2f7f86dcc14f3ff097e829530062c", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "34d94b69-c235-493d-a12a-c2c582f3500c", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
content-length: 1402
content-type: multipart/form-data; boundary="90a0a440-3e09-4558-b074-1089fdd09ff5"
idempotency-key: 01a26c26-d16f-7557-8294-fcfa98099812
if-instance-version-match: 22
if-process-state-version-match: 15
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e234fa9ffcf9f95c029f596272bcadd5.01b37e237208a552.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-01b37e237208a552-01
```

Request body:
```
--90a0a440-3e09-4558-b074-1089fdd09ff5
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","refs":null,"generatedFromTask":"Task_Pdf","metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--90a0a440-3e09-4558-b074-1089fdd09ff5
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

--90a0a440-3e09-4558-b074-1089fdd09ff5--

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
        "flow": 6,
        "started": "2026-12-12T21:26:53.020723Z",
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
      },
      {
        "id": "4b63a3e2-486e-46e3-94c0-76043b45d337",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJtGUdVCIpIBE38oSbw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337"
        },
        "size": 602,
        "blobVersionId": "AaJsJtGUdVCIpIBE38oSbw",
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
        "created": "2026-12-12T21:26:53.076259Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:53.076259Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:53.076259Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "4b63a3e2-486e-46e3-94c0-76043b45d337"
  ],
  "replayed": false
}
```


### seq 502: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+79 ms, took 5.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c4f0203a010a497ee156abd3eb212c05.0291b40e170da1fd.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-0291b40e170da1fd-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-d16f-7913-942d-2c1cb927aa77",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "5",
        "processNextSourceTask": "Task_2",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 4,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:53.039194+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:53.0838844+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:53.042126+00:00"
}
```


### seq 503: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+83 ms, took 5.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c26d16f7913942d2c1cb927aa77
request-id: |e234fa9ffcf9f95c029f596272bcadd5.f7c5dea1cae6aa3a.
traceparent: 00-e234fa9ffcf9f95c029f596272bcadd5-f7c5dea1cae6aa3a-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_Pdf",
    "processNextSourceFlow": "6",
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
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MTMsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiRGVsZXRlRGF0YU9uUHJvY2Vzc0VuZCIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDgxM30.<sig>"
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 6,
                      "started": "2026-12-12T21:26:53.020723Z",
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
                    "started": "2026-12-12T21:26:25.131028Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": null,
                    "ended": "2026-12-12T21:26:53.039194Z",
                    "endEvent": "EndEvent_1"
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:53.039194Z",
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
                          "flow": 6,
                          "started": "2026-12-12T21:26:53.020723Z",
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
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:53.039194Z",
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
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:26:53.039194Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
                      "dataId": null,
                      "created": "2026-12-12T21:26:53.039194Z",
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
                        "started": "2026-12-12T21:26:25.131028Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:26:53.039194Z",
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
      "state": "<signed state, 5055 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=23, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c26-d16f-7913-942d-2c1cb927aa77"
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
      "databaseId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 504: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskFinalization

+93 ms, took 1.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-71eb-8628-f62f9aa8bd14
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-14a6e15cda53cd43-01
workflow-id: 01a26c26-d19c-712f-9bf7-e21f6d275d4c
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
  "workflowId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
  "mailbox": null,
  "stepId": "01a26c26-d19c-71eb-8628-f62f9aa8bd14",
  "executionReferenceTime": "2026-12-12T21:26:53.084081+00:00",
  "state": "<signed state, 5055 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=23, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.0918951+00:00",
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
  "state": "<signed state, 5055 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=23, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 505: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommitProcessState

+96 ms, took 11.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-72b1-9fef-9d3ec40efea9
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-cda149ba7b8e1f67-01
workflow-id: 01a26c26-d19c-712f-9bf7-e21f6d275d4c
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
  "workflowId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
  "mailbox": null,
  "stepId": "01a26c26-d19c-72b1-9fef-9d3ec40efea9",
  "executionReferenceTime": "2026-12-12T21:26:53.084081+00:00",
  "state": "<signed state, 5055 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=23, processStateVersion=15, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.0957429+00:00",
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
        "flow": 6,
        "started": "2026-12-12T21:26:53.020723Z",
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
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": null,
      "ended": "2026-12-12T21:26:53.039194Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:53.039194Z",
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
            "flow": 6,
            "started": "2026-12-12T21:26:53.020723Z",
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
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:53.039194Z",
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
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:26:53.039194Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataId": null,
        "created": "2026-12-12T21:26:53.039194Z",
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
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:26:53.039194Z",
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
  "state": "<signed state, 4838 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:26:53.039194Z, instanceVersion=24, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 506: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+98 ms, took 1.9 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9e1aac885f2b75f2a9a3a17019279412.d4c93476163094f9.
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-d4c93476163094f9-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIwODMzZmIzY2Q1MmQwYzU3MDA4MTY3ZjVjODJmZTk4NiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYzUyNjAyY2MtYTZkOS00YmE3LTk0YTgtMGUzMDA2NjM1YjRjIiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 507: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+100 ms, took 7.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "0833fb3cd52d0c57008167f5c82fe986", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "c52602cc-a6d9-4ba7-94a8-0e3006635b4c", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
content-length: 1676
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-72b1-9fef-9d3ec40efea9
if-instance-version-match: 23
if-process-state-version-match: 15
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9e1aac885f2b75f2a9a3a17019279412.9a9e43cd23cb8da7.
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-9a9e43cd23cb8da7-01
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
      "ended": "2026-12-12T21:26:53.039194Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:53.039194Z",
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
            "flow": 6,
            "started": "2026-12-12T21:26:53.020723Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:53.039194Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:26:53.039194Z",
          "endEvent": "EndEvent_1"
        }
      },
      {
        "instanceId": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
        "created": "2026-12-12T21:26:53.039194Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.131028Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:26:53.039194Z",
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
      "ended": "2026-12-12T21:26:53.039194Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:26:53.039194Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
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
      },
      {
        "id": "4b63a3e2-486e-46e3-94c0-76043b45d337",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJtGUdVCIpIBE38oSbw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337"
        },
        "size": 602,
        "blobVersionId": "AaJsJtGUdVCIpIBE38oSbw",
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
        "created": "2026-12-12T21:26:53.076259Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:53.076259Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:53.103657Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 508: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/DeleteDataOnProcessEnd

+110 ms, took 1.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-7ee4-b152-910a6dd8bed3
namespace: ttd/dotnet-process-app
operation-id: DeleteDataOnProcessEnd
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-4a860f5a3418cc6f-01
workflow-id: 01a26c26-d19c-712f-9bf7-e21f6d275d4c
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
  "workflowId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
  "mailbox": null,
  "stepId": "01a26c26-d19c-7ee4-b152-910a6dd8bed3",
  "executionReferenceTime": "2026-12-12T21:26:53.084081+00:00",
  "state": "<signed state, 4838 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:26:53.039194Z, instanceVersion=24, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.1092339+00:00",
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
  "state": "<signed state, 4838 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:26:53.039194Z, instanceVersion=24, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 509: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/ReleaseProcessingStatus

+114 ms, took 7.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110813, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110813}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-7920-b9d5-ffd960c15f7d
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-f6acc036583a11a6-01
workflow-id: 01a26c26-d19c-712f-9bf7-e21f6d275d4c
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
  "workflowId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
  "mailbox": null,
  "stepId": "01a26c26-d19c-7920-b9d5-ffd960c15f7d",
  "executionReferenceTime": "2026-12-12T21:26:53.084081+00:00",
  "state": "<signed state, 4838 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:26:53.039194Z, instanceVersion=24, processStateVersion=16, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:33.1128927+00:00",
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
  "state": "<signed state, 4837 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=None, Ended=2026-12-12T21:26:53.039194Z, instanceVersion=25, processStateVersion=17, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 510: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+114 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9e1aac885f2b75f2a9a3a17019279412.9bec49874127cc44.
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-9bec49874127cc44-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2YjNlYTIyMTViZWZmNmFlZDBkMTUwYTViNTQwNDgwMSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZGJmNDgyN2ItNjY1ZC00MjUzLWJlOGMtNWI0NDMxZGY5MWI1IiwibmJmIjoxNzk3MTEwODEzLCJleHAiOjE3OTcxMTI2MTMsImlhdCI6MTc5NzExMDgxM30.<sig>
```


### seq 511: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+116 ms, took 4.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "6b3ea2215beff6aed0d150a5b5404801", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "dbf4827b-665d-4253-be8c-5b4431df91b5", "nbf": 1797110813, "exp": 1797112613, "iat": 1797110813}
content-length: 388
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-d19c-7920-b9d5-ffd960c15f7d
if-instance-version-match: 24
if-process-state-version-match: 16
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9e1aac885f2b75f2a9a3a17019279412.44687b80c874854c.
traceparent: 00-9e1aac885f2b75f2a9a3a17019279412-44687b80c874854c-01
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
      "ended": "2026-12-12T21:26:53.039194Z",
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
      "ended": "2026-12-12T21:26:53.039194Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:26:53.039194Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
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
      },
      {
        "id": "4b63a3e2-486e-46e3-94c0-76043b45d337",
        "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJtGUdVCIpIBE38oSbw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337"
        },
        "size": 602,
        "blobVersionId": "AaJsJtGUdVCIpIBE38oSbw",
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
        "created": "2026-12-12T21:26:53.076259Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:26:53.076259Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:53.118309Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 512: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+136 ms, took 2.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c4f0203a010a497ee156abd3eb212c05.ca21acb0a7c1ed4c.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-ca21acb0a7c1ed4c-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-d19c-712f-9bf7-e21f6d275d4c",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "6",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:26:53.084081+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:53.1374239+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:53.08662+00:00"
}
```


### seq 513: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=52ed00fa-b727-4a89-87d0-bd145e51113b

+140 ms, took 5.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |c4f0203a010a497ee156abd3eb212c05.3aa6716fa721c12a.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-3aa6716fa721c12a-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 183992 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c26-d19c-71'`)


### seq 514: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+147 ms, took 2.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.91d3b623762c5830.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-91d3b623762c5830-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2332 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 515: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+149 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c4f0203a010a497ee156abd3eb212c05.661af99f116c9419.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-661af99f116c9419-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2332 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 516: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+151 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |c4f0203a010a497ee156abd3eb212c05.d602e733cf3a73f7.
traceparent: 00-c4f0203a010a497ee156abd3eb212c05-d602e733cf3a73f7-01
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

