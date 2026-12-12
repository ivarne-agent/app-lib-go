# B-12 PATCH /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data?language=nb

Run B, step `B-06-type-kommentar`, proxy seq 343, started 22:26:35.632, took 26 ms, status **200**, auth: user cookie.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 256
content-type: application/json
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
origin: http://local.altinn.cloud:8000
traceparent: 00-1de872def7f55fd8e68d4a6111e3c800-a6e6ca737654bd30-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
x-xsrf-token: <redacted>
```

```json
{
  "patches": [
    {
      "dataElementId": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "patch": [
        {
          "op": "test",
          "path": "/kommentar",
          "value": null
        },
        {
          "op": "replace",
          "path": "/kommentar",
          "value": "Første kommentar"
        }
      ]
    }
  ],
  "ignoredValidators": [
    "DataAnnotations",
    "Required",
    "Expression"
  ]
}
```


## Response: 200

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:26:35 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "validationIssues": [],
  "newDataModels": [
    {
      "dataElementId": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "data": {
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
    }
  ],
  "instance": {
    "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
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
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-12T21:26:25.1381742Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:26:25.131028Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:26:25.132728Z",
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
    "lastChanged": "2026-12-12T21:26:35.6463Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 344 | 2 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 345 | 4 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 346 | 9 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 347 | 12 | 7 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 344: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |1de872def7f55fd8e68d4a6111e3c800.6b7fe666bb248bae.
traceparent: 00-1de872def7f55fd8e68d4a6111e3c800-6b7fe666bb248bae-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2406 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 345: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+4 ms, took 4.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |1de872def7f55fd8e68d4a6111e3c800.6a6e7ecce4c3d8c3.
traceparent: 00-1de872def7f55fd8e68d4a6111e3c800-6a6e7ecce4c3d8c3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1551 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 346: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+9 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJof1eC6aNE9w0nRyqQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |1de872def7f55fd8e68d4a6111e3c800.2c4f1b06b1bd5aea.
traceparent: 00-1de872def7f55fd8e68d4a6111e3c800-2c4f1b06b1bd5aea-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJof1eC6aNE9w0nRyqQ"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 347: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+12 ms, took 6.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 1035
content-type: multipart/form-data; boundary="2cd4e922-82ce-4e77-b02b-f88a908fb6c6"
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |1de872def7f55fd8e68d4a6111e3c800.44bf963f57869213.
traceparent: 00-1de872def7f55fd8e68d4a6111e3c800-44bf963f57869213-01
```

Request body:
```
--2cd4e922-82ce-4e77-b02b-f88a908fb6c6
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"9881e18d-7c5a-4974-bfe5-2cbdb0a47d90","contentPartName":"update-9881e18d7c5a4974bfe52cbdb0a47d90","expectedCurrentBlobVersion":"AaJsJof1eC6aNE9w0nRyqQ","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--2cd4e922-82ce-4e77-b02b-f88a908fb6c6
Content-Type: application/json
Content-Disposition: form-data; name=update-9881e18d7c5a4974bfe52cbdb0a47d90

{"navn":"Kari","etternavn":"Nordmann","alder":42,"harKommentar":"ja","kommentar":"F\u00F8rste kommentar","fulltNavn":null,"initialer":"KN","eier":null,"antallTotalt":null,"varer":null}
--2cd4e922-82ce-4e77-b02b-f88a908fb6c6--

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
        "flow": 2,
        "started": "2026-12-12T21:26:25.132728Z",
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
    "lastChanged": "2026-12-12T21:26:35.6463Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

