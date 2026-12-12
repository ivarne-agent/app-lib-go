# A-12 PUT /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/process/next?language=nb&returnInstance=true

Run A, step `A-06-submit`, proxy seq 598, started 22:27:15.019, took 141 ms, status **200**, auth: user cookie.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/process/next?language=nb&returnInstance=true` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 0
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
origin: http://local.altinn.cloud:8000
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-45c25e4341b1ceac-01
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
date: Sat, 12 Dec 2026 21:27:14 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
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
    "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
  },
  "dueBefore": null,
  "visibleAfter": "2026-12-12T21:27:04.4306314Z",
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
    "started": "2026-12-12T21:27:04.426863Z",
    "startEvent": "StartEvent_1",
    "ended": "2026-12-12T21:27:15.05215Z",
    "endEvent": "EndEvent_1"
  },
  "status": {
    "isArchived": true,
    "archived": "2026-12-12T21:27:15.05215Z",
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
      "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
      "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
      "dataType": "skjema",
      "filename": null,
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
      },
      "size": 165,
      "contentHash": null,
      "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
      "locked": false,
      "refs": null,
      "isRead": true,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:04.466502Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:13.553438Z",
      "lastChangedBy": "30001"
    },
    {
      "id": "b93b25c9-6060-438e-b01e-7bcb00af5961",
      "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
      "dataType": "ref-data-as-pdf",
      "filename": "Kvittering.pdf",
      "contentType": "application/pdf",
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyeYc_yda76rBTLWhQ",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961"
      },
      "size": 602,
      "contentHash": null,
      "blobVersionId": "AaJsJyeYc_yda76rBTLWhQ",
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
      "created": "2026-12-12T21:27:15.096209Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:15.096209Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:15.136955Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (38)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 599 | 1 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 600 | 4 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 601 | 5 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 602 | 7 | 2 | App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 603 | 9 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | org token | 200 |
| 604 | 12 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 605 | 14 | 5 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 606 | 19 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 607 | 21 | 19 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 608 | 22 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 609 | 25 | 6 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 610 | 32 | 7 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 611 | 46 | 3 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 612 | 51 | 8 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 613 | 52 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 614 | 54 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 615 | 62 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 616 | 65 | 1 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 617 | 68 | 19 | Engine -> App | POST | `**ExecuteServiceTask**` | callback JWT | 200 |
| 618 | 68 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 619 | 70 | 0 | &nbsp;&nbsp;&nbsp;&nbsp;App -> PDF | POST | `/pdf` | none | 200 |
| 620 | 72 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 621 | 73 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 622 | 74 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 623 | 80 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 624 | 92 | 1 | Engine -> App | POST | `**CommonTaskFinalization**` | callback JWT | 200 |
| 625 | 95 | 11 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 626 | 96 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 627 | 98 | 7 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 628 | 108 | 2 | Engine -> App | POST | `**DeleteDataOnProcessEnd**` | callback JWT | 200 |
| 629 | 112 | 8 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 630 | 113 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 631 | 115 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 632 | 126 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 633 | 129 | 4 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 634 | 134 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 635 | 136 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 636 | 139 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |

## Call details

### seq 599: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+1 ms, took 2.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.6856acabffb69aca.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-6856acabffb69aca-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1553 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 600: App -> PDP: POST /authorization/api/v1/decision

+4 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2519
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.7dbb4b39ed916539.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-7dbb4b39ed916539-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2519 bytes, JSON, same kind shown in full in A-02-post-instances.md)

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


### seq 601: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4

+5 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
if-match: "AaJsJyGRekGYHyWTzx8RJQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.72bf2c0bceb281bf.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-72bf2c0bceb281bf-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJyGRekGYHyWTzx8RJQ"
```

```json
{
  "navn": "Ola",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "nei",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "ON",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 602: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+7 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7cfc30e2750989cd9de63b130393dcae.450f8d58dcccd61e.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-450f8d58dcccd61e-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJhZWIxOTg3NDM1ODgxMjM0M2JjODRiNzUxODRjYmQ1YiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMjI2NzgzNTktNDk5MS00ODI3LTk2ODctNDlmM2FjNGE0MzRhIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 603: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4

+9 ms, took 2.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "aeb19874358812343bc84b75184cbd5b", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "22678359-4991-4827-9687-49f3ac4a434a", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
if-match: "AaJsJyGRekGYHyWTzx8RJQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.1dbab398e48aa871.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-1dbab398e48aa871-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJyGRekGYHyWTzx8RJQ"
```

```json
{
  "navn": "Ola",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "nei",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "ON",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 604: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+12 ms, took 0.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.d0de983de35c29ae.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-d0de983de35c29ae-01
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


### seq 605: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+14 ms, took 5.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-36d311dce87e40bfbe5d04977d3edb73-9
request-id: |7cfc30e2750989cd9de63b130393dcae.fd408a229257d59d.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-fd408a229257d59d-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_Pdf",
    "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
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
    "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MzUsImp0aSI6IjM2ZDMxMWRjLWU4N2UtNDBiZi1iZTVkLTA0OTc3ZDNlZGI3MyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyJdLCJuYmYiOjE3OTcxMTA4MzV9.<sig>"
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:04.427955Z",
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
                    "started": "2026-12-12T21:27:04.426863Z",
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
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_EndTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:04.427955Z",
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
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": null,
                      "eventType": "process_StartTask",
                      "instanceOwnerPartyId": "530001",
                      "user": null,
                      "relatedUser": null,
                      "processInfo": {
                        "started": "2026-12-12T21:27:04.426863Z",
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
      "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=9, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-275a-7ced-a403-5f6c9ba8f245",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 606: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+19 ms, took 3.3 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7cfc30e2750989cd9de63b130393dcae.37d0ea1bb780cf29.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-37d0ea1bb780cf29-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "36d311dc-e87e-40bf-be5d-04977d3edb73",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-275a-7ced-a403-5f6c9ba8f245",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "stepsCompleted": 0,
      "stepsTotal": 1,
      "createdAt": "2026-12-12T21:27:15.033906+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:15.0405549+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:15.036168+00:00"
}
```


### seq 607: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/AcquireProcessingStatus

+21 ms, took 18.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-275a-7a60-af4a-4695e92d7e58
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-59ffdc8346b959286bfe00ac2b14dcc5-6ad4fae475298d04-01
workflow-id: 01a26c27-275a-7ced-a403-5f6c9ba8f245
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
  "workflowId": "01a26c27-275a-7ced-a403-5f6c9ba8f245",
  "mailbox": null,
  "stepId": "01a26c27-275a-7a60-af4a-4695e92d7e58",
  "executionReferenceTime": "2026-12-12T21:27:15.033906+00:00",
  "state": "<signed state, 3651 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=9, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.0397272+00:00",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.427955Z",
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
      "started": "2026-12-12T21:27:04.426863Z",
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
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": null,
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:04.427955Z",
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
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": null,
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": null,
        "relatedUser": null,
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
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
  "state": "<signed state, 3672 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=10, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 608: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+22 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |59ffdc8346b959286bfe00ac2b14dcc5.89d78960ebcacb2f.
traceparent: 00-59ffdc8346b959286bfe00ac2b14dcc5-89d78960ebcacb2f-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIyNTJmZGMwNDY3OGNmYjM5ZGRkZDhhOTMxMjY4ZjlkMiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMDIxMGJhZTAtMWM2ZC00YmNkLTg5ZWQtN2ZkY2MyNDc2OWFjIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 609: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+25 ms, took 6.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "252fdc04678cfb39dddd8a931268f9d2", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0210bae0-1c6d-4bcd-89ed-7fdcc24769ac", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-275a-7a60-af4a-4695e92d7e58
if-instance-version-match: 9
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |59ffdc8346b959286bfe00ac2b14dcc5.0443ae6694e3013f.
traceparent: 00-59ffdc8346b959286bfe00ac2b14dcc5-0443ae6694e3013f-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.427955Z",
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
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.427955Z",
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
      "readStatus": "Read"
    },
    "data": [
      {
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 165,
        "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:13.553438Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:15.047155Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 610: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+32 ms, took 6.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27275a7ceda4035f6c9ba8f245
request-id: |59ffdc8346b959286bfe00ac2b14dcc5.721139dfbed99bb3.
traceparent: 00-59ffdc8346b959286bfe00ac2b14dcc5-721139dfbed99bb3-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_1",
    "processNextSourceFlow": "2",
    "processNextTargetTask": "Task_Pdf",
    "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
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
    "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MzUsImp0aSI6IjM2ZDMxMWRjLWU4N2UtNDBiZi1iZTVkLTA0OTc3ZDNlZGI3MyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDbGVhbnVwR2VuZXJhdGVkRnJvbVRhc2siLCJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiQ29tbW9uVGFza0luaXRpYWxpemF0aW9uIiwiRXhlY3V0ZVNlcnZpY2VUYXNrIl0sIm5iZiI6MTc5NzExMDgzNX0.<sig>"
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:04.427955Z",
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:27:15.033906Z",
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
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": "2026-12-12T21:27:15.033906Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:04.427955Z",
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
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": "2026-12-12T21:27:15.033906Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:27:15.033906Z",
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
      "state": "<signed state, 3672 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=10, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-275a-7ced-a403-5f6c9ba8f245"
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
      "databaseId": "01a26c27-276c-7f29-8569-c6042471189e",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 611: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommonTaskFinalization

+46 ms, took 3.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-7dec-8c51-ab59bbcb6614
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-6688825acce97c7e332492d7ba56239a-9228518615ebb267-01
workflow-id: 01a26c27-276c-7f29-8569-c6042471189e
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
  "workflowId": "01a26c27-276c-7f29-8569-c6042471189e",
  "mailbox": null,
  "stepId": "01a26c27-276c-7dec-8c51-ab59bbcb6614",
  "executionReferenceTime": "2026-12-12T21:27:15.05215+00:00",
  "state": "<signed state, 3672 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=10, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.0651416+00:00",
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
  "state": "<signed state, 3672 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=10, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 612: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommitProcessState

+51 ms, took 8.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-7475-bfff-c31ec93a2395
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-6688825acce97c7e332492d7ba56239a-8b615902722026c5-01
workflow-id: 01a26c27-276c-7f29-8569-c6042471189e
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
  "workflowId": "01a26c27-276c-7f29-8569-c6042471189e",
  "mailbox": null,
  "stepId": "01a26c27-276c-7475-bfff-c31ec93a2395",
  "executionReferenceTime": "2026-12-12T21:27:15.05215+00:00",
  "state": "<signed state, 3672 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=10, processStateVersion=5, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.0700982+00:00",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.427955Z",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:15.033906Z",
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
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": "2026-12-12T21:27:15.033906Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:04.427955Z",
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
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": "2026-12-12T21:27:15.033906Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:15.033906Z",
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 613: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+52 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6688825acce97c7e332492d7ba56239a.d3f289f820536859.
traceparent: 00-6688825acce97c7e332492d7ba56239a-d3f289f820536859-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIyMmIzNGM5YTk0ZTE2NzIzODcwMDNiYjQxNzFjNTAyOSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZDhjMzEzN2QtZTM2My00OThhLTg2NmItOWM2NWI0ODZiZTM4IiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 614: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+54 ms, took 4.9 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "22b34c9a94e1672387003bb4171c5029", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "d8c3137d-e363-498a-866b-9c65b486be38", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
content-length: 1495
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-7475-bfff-c31ec93a2395
if-instance-version-match: 10
if-process-state-version-match: 5
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6688825acce97c7e332492d7ba56239a.58551221df40e24a.
traceparent: 00-6688825acce97c7e332492d7ba56239a-58551221df40e24a-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:15.033906Z",
        "elementId": "Task_Pdf",
        "name": "PDF",
        "altinnTaskType": "pdf",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "created": "2026-12-12T21:27:15.033906Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:04.427955Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "created": "2026-12-12T21:27:15.033906Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:15.033906Z",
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
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:15.033906Z",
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
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 165,
        "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:13.553438Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:15.075856Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 615: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CleanupGeneratedFromTask

+62 ms, took 1.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-7f88-9fe5-7601bb265a96
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-6688825acce97c7e332492d7ba56239a-3d1bfff6def534b1-01
workflow-id: 01a26c27-276c-7f29-8569-c6042471189e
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
  "workflowId": "01a26c27-276c-7f29-8569-c6042471189e",
  "mailbox": null,
  "stepId": "01a26c27-276c-7f88-9fe5-7601bb265a96",
  "executionReferenceTime": "2026-12-12T21:27:15.05215+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.0804049+00:00",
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 616: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommonTaskInitialization

+65 ms, took 1.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-71d1-a399-c825d5b14978
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-6688825acce97c7e332492d7ba56239a-60ba2b6df059b5c1-01
workflow-id: 01a26c27-276c-7f29-8569-c6042471189e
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
  "workflowId": "01a26c27-276c-7f29-8569-c6042471189e",
  "mailbox": null,
  "stepId": "01a26c27-276c-71d1-a399-c825d5b14978",
  "executionReferenceTime": "2026-12-12T21:27:15.05215+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.0837006+00:00",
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
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 617: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/ExecuteServiceTask

+68 ms, took 18.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-276c-74b2-b243-dd8836b65cff
namespace: ttd/dotnet-process-app
operation-id: ExecuteServiceTask: 0
traceparent: 00-6688825acce97c7e332492d7ba56239a-eb2089fb604be2a6-01
workflow-id: 01a26c27-276c-7f29-8569-c6042471189e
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
  "workflowId": "01a26c27-276c-7f29-8569-c6042471189e",
  "mailbox": null,
  "stepId": "01a26c27-276c-74b2-b243-dd8836b65cff",
  "executionReferenceTime": "2026-12-12T21:27:15.05215+00:00",
  "state": "<signed state, 3662 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=11, processStateVersion=6, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:37:15.0863721+00:00",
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
  "state": "<signed state, 5026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 618: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+68 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6688825acce97c7e332492d7ba56239a.648192b9624599e8.
traceparent: 00-6688825acce97c7e332492d7ba56239a-648192b9624599e8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxYWRhNmJkODBiMjI4ZmZmZjNkZGI4MTYxYmIzNGU3MCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNzhhOTk0YzktN2RiOC00YTFmLWJkMzAtMGFjM2U2MzExYmRlIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 619: App -> PDF: POST /pdf

+70 ms, took 0.3 ms, target `http://pdf.local.altinn.cloud:8000`, auth: none

Request headers:
```
content-length: 1929
content-type: application/json; charset=utf-8
request-id: |6688825acce97c7e332492d7ba56239a.e0c3637c5c4aa51a.
traceparent: 00-6688825acce97c7e332492d7ba56239a-e0c3637c5c4aa51a-01
```

Request body:
```json
{
  "url": "http://local.altinn.cloud:8000/ttd/dotnet-process-app/instance/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/Task_Pdf?pdf=1&lang=nb&task=Task_1",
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
      "value": "00-6688825acce97c7e332492d7ba56239a-7eeb5ae0ec560b86-01",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    },
    {
      "name": "AltinnStudioRuntime",
      "value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxYWRhNmJkODBiMjI4ZmZmZjNkZGI4MTYxYmIzNGU3MCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNzhhOTk0YzktN2RiOC00YTFmLWJkMzAtMGFjM2U2MzExYmRlIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>",
      "domain": "local.altinn.cloud",
      "sameSite": "Lax"
    }
  ]
}
```

Response **200**, content-type `application/pdf`:

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 620: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+72 ms, took 1.9 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6688825acce97c7e332492d7ba56239a.1ff7bec04bfa3ab0.
traceparent: 00-6688825acce97c7e332492d7ba56239a-1ff7bec04bfa3ab0-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJjMGRmMmExYjdiM2FhOGVjMTlmYzAyZGU0Y2ZhYWViMyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZTRhMzA1MzEtOTdjZC00MDZhLTk0MWMtNmUwYmE5OGNmMTI2IiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 621: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+73 ms, took 2.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7cfc30e2750989cd9de63b130393dcae.febefb94f6c78002.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-febefb94f6c78002-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "36d311dc-e87e-40bf-be5d-04977d3edb73",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-276c-7f29-8569-c6042471189e",
      "status": "Processing",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_Pdf",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "stepsCompleted": 4,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:15.05215+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:15.0946816+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:15.056918+00:00"
}
```


### seq 622: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+74 ms, took 5.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "c0df2a1b7b3aa8ec19fc02de4cfaaeb3", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "e4a30531-97cd-406a-941c-6e0ba98cf126", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
content-length: 1402
content-type: multipart/form-data; boundary="a8942ce4-dccb-4d7d-8ddb-0aeffef62722"
idempotency-key: 01a26c27-276c-74b2-b243-dd8836b65cff
if-instance-version-match: 11
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6688825acce97c7e332492d7ba56239a.e5a70474289b59bd.
traceparent: 00-6688825acce97c7e332492d7ba56239a-e5a70474289b59bd-01
```

Request body:
```
--a8942ce4-dccb-4d7d-8ddb-0aeffef62722
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"ref-data-as-pdf","contentPartName":"create-0","contentType":"application/pdf","filename":"Kvittering.pdf","refs":null,"generatedFromTask":"Task_Pdf","metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--a8942ce4-dccb-4d7d-8ddb-0aeffef62722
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

--a8942ce4-dccb-4d7d-8ddb-0aeffef62722--

```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:15.033906Z",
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
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 165,
        "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:13.553438Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "b93b25c9-6060-438e-b01e-7bcb00af5961",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyeYc_yda76rBTLWhQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961"
        },
        "size": 602,
        "blobVersionId": "AaJsJyeYc_yda76rBTLWhQ",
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
        "created": "2026-12-12T21:27:15.096209Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:15.096209Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:15.096209Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "b93b25c9-6060-438e-b01e-7bcb00af5961"
  ],
  "replayed": false
}
```


### seq 623: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+80 ms, took 5.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: process-next-dependent-01a26c27276c7f298569c6042471189e
request-id: |6688825acce97c7e332492d7ba56239a.1717ed1e3a67bff6.
traceparent: 00-6688825acce97c7e332492d7ba56239a-1717ed1e3a67bff6-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextSourceTask": "Task_Pdf",
    "processNextSourceFlow": "3",
    "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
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
    "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MzUsImp0aSI6IjM2ZDMxMWRjLWU4N2UtNDBiZi1iZTVkLTA0OTc3ZDNlZGI3MyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJDb21taXRQcm9jZXNzU3RhdGUiLCJDb21tb25UYXNrRmluYWxpemF0aW9uIiwiRGVsZXRlRGF0YU9uUHJvY2Vzc0VuZCIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDgzNX0.<sig>"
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 3,
                      "started": "2026-12-12T21:27:15.033906Z",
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": null,
                    "ended": "2026-12-12T21:27:15.05215Z",
                    "endEvent": "EndEvent_1"
                  },
                  "events": [
                    {
                      "id": null,
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": "2026-12-12T21:27:15.05215Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 3,
                          "started": "2026-12-12T21:27:15.033906Z",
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
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": "2026-12-12T21:27:15.05215Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:15.05215Z",
                        "endEvent": "EndEvent_1"
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
                      "dataId": null,
                      "created": "2026-12-12T21:27:15.05215Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": null,
                        "ended": "2026-12-12T21:27:15.05215Z",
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
      "state": "<signed state, 5026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
      "dependsOn": [
        "01a26c27-276c-7f29-8569-c6042471189e"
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
      "databaseId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 624: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommonTaskFinalization

+92 ms, took 1.3 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-7e8e-95ea-b14c9bc84959
namespace: ttd/dotnet-process-app
operation-id: CommonTaskFinalization
traceparent: 00-9212d22af851b9b3108f4ac396684596-b4df23eba4df6abc-01
workflow-id: 01a26c27-279c-77f0-993e-d9fc5cbdf031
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
  "workflowId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
  "mailbox": null,
  "stepId": "01a26c27-279c-7e8e-95ea-b14c9bc84959",
  "executionReferenceTime": "2026-12-12T21:27:15.100279+00:00",
  "state": "<signed state, 5026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.1101212+00:00",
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
  "state": "<signed state, 5026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 625: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommitProcessState

+95 ms, took 11.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-7a6a-8552-049385d24380
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-9212d22af851b9b3108f4ac396684596-54cd5bcf17f20075-01
workflow-id: 01a26c27-279c-77f0-993e-d9fc5cbdf031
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
  "workflowId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
  "mailbox": null,
  "stepId": "01a26c27-279c-7a6a-8552-049385d24380",
  "executionReferenceTime": "2026-12-12T21:27:15.100279+00:00",
  "state": "<signed state, 5026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_Pdf, Ended=None, instanceVersion=12, processStateVersion=6, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.1138256+00:00",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 3,
        "started": "2026-12-12T21:27:15.033906Z",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": null,
      "ended": "2026-12-12T21:27:15.05215Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "id": null,
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": "2026-12-12T21:27:15.05215Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:15.033906Z",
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
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": "2026-12-12T21:27:15.05215Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:15.05215Z",
          "endEvent": "EndEvent_1"
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataId": null,
        "created": "2026-12-12T21:27:15.05215Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": null,
          "ended": "2026-12-12T21:27:15.05215Z",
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
  "state": "<signed state, 4812 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:15.05215Z, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 626: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+96 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9212d22af851b9b3108f4ac396684596.39bcf9c3400d9fd7.
traceparent: 00-9212d22af851b9b3108f4ac396684596-39bcf9c3400d9fd7-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI2NDIwMDRiMTY5YjQyNTY5NGMxMDU3NmJiNTg0YmE2YSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYTYxNGNmMTAtMjI0Ny00NzA2LWFmNzQtZTBlY2I3MjA5NzNlIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 627: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+98 ms, took 6.7 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "642004b169b425694c10576bb584ba6a", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "a614cf10-2247-4706-af74-e0ecb720973e", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
content-length: 1670
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-7a6a-8552-049385d24380
if-instance-version-match: 12
if-process-state-version-match: 6
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9212d22af851b9b3108f4ac396684596.31b3a85daf4adb41.
traceparent: 00-9212d22af851b9b3108f4ac396684596-31b3a85daf4adb41-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:15.05215Z",
      "endEvent": "EndEvent_1"
    },
    "events": [
      {
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "created": "2026-12-12T21:27:15.05215Z",
        "eventType": "process_EndTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 3,
            "started": "2026-12-12T21:27:15.033906Z",
            "elementId": "Task_Pdf",
            "name": "PDF",
            "altinnTaskType": "pdf",
            "flowType": "CompleteCurrentMoveToNext"
          }
        }
      },
      {
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "created": "2026-12-12T21:27:15.05215Z",
        "eventType": "process_EndEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:15.05215Z",
          "endEvent": "EndEvent_1"
        }
      },
      {
        "instanceId": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
        "created": "2026-12-12T21:27:15.05215Z",
        "eventType": "Submited",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "ended": "2026-12-12T21:27:15.05215Z",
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
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "processing",
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:15.05215Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:15.05215Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 165,
        "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:13.553438Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "b93b25c9-6060-438e-b01e-7bcb00af5961",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyeYc_yda76rBTLWhQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961"
        },
        "size": 602,
        "blobVersionId": "AaJsJyeYc_yda76rBTLWhQ",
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
        "created": "2026-12-12T21:27:15.096209Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:15.096209Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:15.119927Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 628: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/DeleteDataOnProcessEnd

+108 ms, took 2.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-711d-bf6c-1dfe641c52a1
namespace: ttd/dotnet-process-app
operation-id: DeleteDataOnProcessEnd
traceparent: 00-9212d22af851b9b3108f4ac396684596-2fd8a987528d490e-01
workflow-id: 01a26c27-279c-77f0-993e-d9fc5cbdf031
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
  "workflowId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
  "mailbox": null,
  "stepId": "01a26c27-279c-711d-bf6c-1dfe641c52a1",
  "executionReferenceTime": "2026-12-12T21:27:15.100279+00:00",
  "state": "<signed state, 4812 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:15.05215Z, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.1268984+00:00",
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
  "state": "<signed state, 4812 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:15.05215Z, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 629: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/ReleaseProcessingStatus

+112 ms, took 8.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110835, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"], "nbf": 1797110835}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-74a2-a542-7bafd41c3c8e
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-9212d22af851b9b3108f4ac396684596-2406c58603138927-01
workflow-id: 01a26c27-279c-77f0-993e-d9fc5cbdf031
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
  "workflowId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
  "mailbox": null,
  "stepId": "01a26c27-279c-74a2-a542-7bafd41c3c8e",
  "executionReferenceTime": "2026-12-12T21:27:15.100279+00:00",
  "state": "<signed state, 4812 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=None, Ended=2026-12-12T21:27:15.05215Z, instanceVersion=13, processStateVersion=7, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:55.131281+00:00",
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
  "state": "<signed state, 4811 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=None, Ended=2026-12-12T21:27:15.05215Z, instanceVersion=14, processStateVersion=8, formData=1 element(s), Data=2 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 630: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+113 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |9212d22af851b9b3108f4ac396684596.447df99293ee5258.
traceparent: 00-9212d22af851b9b3108f4ac396684596-447df99293ee5258-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxYjU1MTUyNjIxMmEzNDYzYjQxNjc3MGIzMGRkZmIyNyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNDllNzFiNmYtZmIwNC00YmFmLWFlYjgtZjAyYmZhM2I4MWYxIiwibmJmIjoxNzk3MTEwODM1LCJleHAiOjE3OTcxMTI2MzUsImlhdCI6MTc5NzExMDgzNX0.<sig>
```


### seq 631: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+115 ms, took 4.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "1b551526212a3463b416770b30ddfb27", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "49e71b6f-fb04-4baf-aeb8-f02bfa3b81f1", "nbf": 1797110835, "exp": 1797112635, "iat": 1797110835}
content-length: 387
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-279c-74a2-a542-7bafd41c3c8e
if-instance-version-match: 13
if-process-state-version-match: 7
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |9212d22af851b9b3108f4ac396684596.e035469664a56269.
traceparent: 00-9212d22af851b9b3108f4ac396684596-e035469664a56269-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:15.05215Z",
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
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "ended": "2026-12-12T21:27:15.05215Z",
      "endEvent": "EndEvent_1"
    },
    "status": {
      "isArchived": true,
      "archived": "2026-12-12T21:27:15.05215Z",
      "isSoftDeleted": false,
      "isHardDeleted": false,
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 165,
        "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:13.553438Z",
        "lastChangedBy": "30001"
      },
      {
        "id": "b93b25c9-6060-438e-b01e-7bcb00af5961",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "ref-data-as-pdf",
        "filename": "Kvittering.pdf",
        "contentType": "application/pdf",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyeYc_yda76rBTLWhQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961"
        },
        "size": 602,
        "blobVersionId": "AaJsJyeYc_yda76rBTLWhQ",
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
        "created": "2026-12-12T21:27:15.096209Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:15.096209Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:15.136955Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 632: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+126 ms, took 2.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7cfc30e2750989cd9de63b130393dcae.1667cded1e7e1a8e.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-1667cded1e7e1a8e-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "36d311dc-e87e-40bf-be5d-04977d3edb73",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-279c-77f0-993e-d9fc5cbdf031",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "3",
        "processNextSourceTask": "Task_Pdf",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "stepsCompleted": 4,
      "stepsTotal": 4,
      "createdAt": "2026-12-12T21:27:15.100279+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:15.1475964+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:15.103352+00:00"
}
```


### seq 633: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=36d311dc-e87e-40bf-be5d-04977d3edb73

+129 ms, took 3.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7cfc30e2750989cd9de63b130393dcae.40d8de38af9d14a3.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-40d8de38af9d14a3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(too large, 82987 bytes, md5 ?, starts `'{"data":[{"databaseId":"01a26c27-279c-77'`)


### seq 634: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+134 ms, took 2.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.ded13223e8c1da1d.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-ded13223e8c1da1d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2330 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 635: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+136 ms, took 2.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7cfc30e2750989cd9de63b130393dcae.9c5b7d96a7747db9.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-9c5b7d96a7747db9-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2330 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 636: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+139 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |7cfc30e2750989cd9de63b130393dcae.3c3f0467b851ab69.
traceparent: 00-7cfc30e2750989cd9de63b130393dcae-3c3f0467b851ab69-01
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

