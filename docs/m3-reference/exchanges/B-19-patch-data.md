# B-19 PATCH /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data?language=nb

Run B, step `B-09-type-kommentar-2`, proxy seq 431, started 22:26:46.883, took 20 ms, status **200**, auth: user cookie.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 269
content-type: application/json
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
origin: http://local.altinn.cloud:8000
traceparent: 00-858d3ecd6f4108bda186008c4d421890-d9e9ed358bfe90cd-01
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
          "value": "Første kommentar"
        },
        {
          "op": "replace",
          "path": "/kommentar",
          "value": "Andre kommentar"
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
date: Sat, 12 Dec 2026 21:26:46 GMT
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
        "kommentar": "Andre kommentar",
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
    "lastChanged": "2026-12-12T21:26:46.894135Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 432 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 433 | 3 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 434 | 6 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 435 | 10 | 6 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 432: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |858d3ecd6f4108bda186008c4d421890.6ad75153b9fae142.
traceparent: 00-858d3ecd6f4108bda186008c4d421890-6ad75153b9fae142-01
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


### seq 433: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+3 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |858d3ecd6f4108bda186008c4d421890.ccca58624cb9e9ba.
traceparent: 00-858d3ecd6f4108bda186008c4d421890-ccca58624cb9e9ba-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1554 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 434: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+6 ms, took 2.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJo1-cUSSp-TWrkR4JQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |858d3ecd6f4108bda186008c4d421890.4f9c36b84a22faba.
traceparent: 00-858d3ecd6f4108bda186008c4d421890-4f9c36b84a22faba-01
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


### seq 435: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+10 ms, took 5.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 1029
content-type: multipart/form-data; boundary="c71f102b-d558-4a44-872a-be235a2e0bc8"
if-process-state-version-match: 10
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |858d3ecd6f4108bda186008c4d421890.3eda449fabc8f0aa.
traceparent: 00-858d3ecd6f4108bda186008c4d421890-3eda449fabc8f0aa-01
```

Request body:
```
--c71f102b-d558-4a44-872a-be235a2e0bc8
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"9881e18d-7c5a-4974-bfe5-2cbdb0a47d90","contentPartName":"update-9881e18d7c5a4974bfe52cbdb0a47d90","expectedCurrentBlobVersion":"AaJsJo1-cUSSp-TWrkR4JQ","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--c71f102b-d558-4a44-872a-be235a2e0bc8
Content-Type: application/json
Content-Disposition: form-data; name=update-9881e18d7c5a4974bfe52cbdb0a47d90

{"navn":"Kari","etternavn":"Nordmann","alder":42,"harKommentar":"ja","kommentar":"Andre kommentar","fulltNavn":null,"initialer":"KN","eier":null,"antallTotalt":null,"varer":null}
--c71f102b-d558-4a44-872a-be235a2e0bc8--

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
    "lastChanged": "2026-12-12T21:26:46.894135Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

