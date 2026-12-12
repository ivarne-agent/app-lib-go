# C-13 PATCH /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data?language=nb

Run C, step `C-21-patch`, proxy seq 860, started 22:27:47.354, took 11 ms, status **200**, auth: user JWT.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 295
content-type: application/json
traceparent: 00-63d9013fc25f05d0082399d35c2bee0b-b928f36eecf94bb7-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "patches": [
    {
      "dataElementId": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
      "patch": [
        {
          "op": "test",
          "path": "/navn",
          "value": null
        },
        {
          "op": "replace",
          "path": "/navn",
          "value": "Lise"
        },
        {
          "op": "test",
          "path": "/harKommentar",
          "value": null
        },
        {
          "op": "replace",
          "path": "/harKommentar",
          "value": "ja"
        }
      ]
    }
  ],
  "ignoredValidators": []
}
```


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
  "validationIssues": [
    {
      "source": "Required",
      "issues": []
    },
    {
      "source": "Expression",
      "issues": []
    },
    {
      "source": "DataAnnotations",
      "issues": []
    }
  ],
  "newDataModels": [
    {
      "dataElementId": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
      "data": {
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
    }
  ],
  "instance": {
    "id": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188",
      "organisationNumber": null,
      "username": null,
      "externalIdentifier": null
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-12T21:27:47.2754124Z",
    "process": {
      "status": "idle",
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
    "status": {
      "isArchived": false,
      "archived": null,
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
        "id": "4e6a2264-0190-4777-bfcb-7d2bc43991f6",
        "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
        "dataType": "skjema",
        "filename": null,
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6Whf6qf9PujLM6lQw",
        "selfLinks": {
          "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6",
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 160,
        "contentHash": null,
        "blobVersionId": "AaJsJ6Whf6qf9PujLM6lQw",
        "locked": false,
        "refs": null,
        "isRead": true,
        "tags": [],
        "userDefinedMetadata": null,
        "metadata": null,
        "deleteStatus": null,
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.361754Z",
        "lastChangedBy": "30001"
      }
    ],
    "presentationTexts": null,
    "dataValues": null,
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.361754Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 861 | 0 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 862 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 863 | 3 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 864 | 6 | 4 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 861: App -> PDP: POST /authorization/api/v1/decision

+0 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |63d9013fc25f05d0082399d35c2bee0b.d599ca31cc15288c.
traceparent: 00-63d9013fc25f05d0082399d35c2bee0b-d599ca31cc15288c-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2406 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 862: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+1 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |63d9013fc25f05d0082399d35c2bee0b.b9a87a45f20c21a0.
traceparent: 00-63d9013fc25f05d0082399d35c2bee0b-b9a87a45f20c21a0-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1580 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 863: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6

+3 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6VqfdqMj2AYbsiTkw"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |63d9013fc25f05d0082399d35c2bee0b.d1422e60a0f92270.
traceparent: 00-63d9013fc25f05d0082399d35c2bee0b-d1422e60a0f92270-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6VqfdqMj2AYbsiTkw"
```

```json
{
  "navn": null,
  "etternavn": null,
  "alder": null,
  "harKommentar": null,
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 864: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+6 ms, took 3.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 1011
content-type: multipart/form-data; boundary="a7193185-a902-4183-a5b5-76b2039bb22d"
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |63d9013fc25f05d0082399d35c2bee0b.bcab2faac7dd45ca.
traceparent: 00-63d9013fc25f05d0082399d35c2bee0b-bcab2faac7dd45ca-01
```

Request body:
```
--a7193185-a902-4183-a5b5-76b2039bb22d
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"4e6a2264-0190-4777-bfcb-7d2bc43991f6","contentPartName":"update-4e6a226401904777bfcb7d2bc43991f6","expectedCurrentBlobVersion":"AaJsJ6VqfdqMj2AYbsiTkw","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--a7193185-a902-4183-a5b5-76b2039bb22d
Content-Type: application/json
Content-Disposition: form-data; name=update-4e6a226401904777bfcb7d2bc43991f6

{"navn":"Lise","etternavn":null,"alder":null,"harKommentar":"ja","kommentar":null,"fulltNavn":null,"initialer":"L","eier":null,"antallTotalt":null,"varer":null}
--a7193185-a902-4183-a5b5-76b2039bb22d--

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
    "lastChanged": "2026-12-12T21:27:47.361754Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

