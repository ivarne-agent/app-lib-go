# A-09 PATCH /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data?language=nb

Run A, step `A-03-type-etternavn`, proxy seq 580, started 22:27:09.422, took 16 ms, status **200**, auth: user cookie.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 343
content-type: application/json
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
origin: http://local.altinn.cloud:8000
traceparent: 00-af68aa5db8b2d886af600e82e0c94fad-c22ce41963579dea-01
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
      "dataElementId": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
      "patch": [
        {
          "op": "test",
          "path": "/etternavn",
          "value": null
        },
        {
          "op": "replace",
          "path": "/etternavn",
          "value": "Nordmann"
        },
        {
          "op": "test",
          "path": "/initialer",
          "value": "O"
        },
        {
          "op": "replace",
          "path": "/initialer",
          "value": "ON"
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
date: Sat, 12 Dec 2026 21:27:09 GMT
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
      "dataElementId": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
      "data": {
        "navn": "Ola",
        "etternavn": "Nordmann",
        "alder": null,
        "harKommentar": null,
        "kommentar": null,
        "fulltNavn": null,
        "initialer": "ON",
        "eier": null,
        "antallTotalt": null,
        "varer": null
      }
    }
  ],
  "instance": {
    "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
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
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-12T21:27:04.4306314Z",
    "process": {
      "status": "idle",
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
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "filename": null,
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJxF4c_OmJwRZsoFicw",
        "selfLinks": {
          "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4",
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 166,
        "contentHash": null,
        "blobVersionId": "AaJsJxF4c_OmJwRZsoFicw",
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
        "lastChanged": "2026-12-12T21:27:09.432772Z",
        "lastChangedBy": "30001"
      }
    ],
    "presentationTexts": null,
    "dataValues": null,
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:09.432772Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 581 | 1 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 582 | 3 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 583 | 6 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 584 | 8 | 7 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 581: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |af68aa5db8b2d886af600e82e0c94fad.d57b1fa02845e1e4.
traceparent: 00-af68aa5db8b2d886af600e82e0c94fad-d57b1fa02845e1e4-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2406 bytes, JSON, same kind shown in full in A-02-post-instances.md)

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


### seq 582: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+3 ms, took 2.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |af68aa5db8b2d886af600e82e0c94fad.5e5d2e3478aa31bb.
traceparent: 00-af68aa5db8b2d886af600e82e0c94fad-5e5d2e3478aa31bb-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1553 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 583: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4

+6 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
if-match: "AaJsJwpWcFmB6WKm-T_8Zg"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |af68aa5db8b2d886af600e82e0c94fad.791bdacad65a1dab.
traceparent: 00-af68aa5db8b2d886af600e82e0c94fad-791bdacad65a1dab-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJwpWcFmB6WKm-T_8Zg"
```

```json
{
  "navn": "Ola",
  "etternavn": null,
  "alder": null,
  "harKommentar": null,
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "O",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```


### seq 584: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+8 ms, took 6.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 1017
content-type: multipart/form-data; boundary="1b585b27-1b9d-40b5-9ed5-f13493ea774a"
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |af68aa5db8b2d886af600e82e0c94fad.df9100b198ce6087.
traceparent: 00-af68aa5db8b2d886af600e82e0c94fad-df9100b198ce6087-01
```

Request body:
```
--1b585b27-1b9d-40b5-9ed5-f13493ea774a
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"2c8eaf96-1cac-499f-80a4-42bbba315ed4","contentPartName":"update-2c8eaf961cac499f80a442bbba315ed4","expectedCurrentBlobVersion":"AaJsJwpWcFmB6WKm-T_8Zg","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--1b585b27-1b9d-40b5-9ed5-f13493ea774a
Content-Type: application/json
Content-Disposition: form-data; name=update-2c8eaf961cac499f80a442bbba315ed4

{"navn":"Ola","etternavn":"Nordmann","alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"ON","eier":null,"antallTotalt":null,"varer":null}
--1b585b27-1b9d-40b5-9ed5-f13493ea774a--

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
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJxF4c_OmJwRZsoFicw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 166,
        "blobVersionId": "AaJsJxF4c_OmJwRZsoFicw",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:09.432772Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:09.432772Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

