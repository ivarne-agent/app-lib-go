# C-21 PATCH /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data?language=nb

Run C, step `C-31-patch-navn`, proxy seq 1022, started 22:28:02.815, took 12 ms, status **200**, auth: user JWT.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 295
content-type: application/json
traceparent: 00-bcfb22eb00cf1d155d3d43efa8cc8319-fcd71dd9a0dab0ff-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "patches": [
    {
      "dataElementId": "a12dd384-2781-4b0f-8458-c51fe5c57815",
      "patch": [
        {
          "op": "test",
          "path": "/navn",
          "value": null
        },
        {
          "op": "replace",
          "path": "/navn",
          "value": "Nils"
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
      "dataElementId": "a12dd384-2781-4b0f-8458-c51fe5c57815",
      "data": {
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
    }
  ],
  "instance": {
    "id": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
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
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-12T21:28:02.7237903Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:28:02.718327Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
        "id": "a12dd384-2781-4b0f-8458-c51fe5c57815",
        "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
        "dataType": "skjema",
        "filename": null,
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-IGeX-j_C_8lTSN0w",
        "selfLinks": {
          "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815",
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 160,
        "contentHash": null,
        "blobVersionId": "AaJsJ-IGeX-j_C_8lTSN0w",
        "locked": false,
        "refs": null,
        "isRead": true,
        "tags": [],
        "userDefinedMetadata": null,
        "metadata": null,
        "deleteStatus": null,
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.822688Z",
        "lastChangedBy": "30001"
      }
    ],
    "presentationTexts": null,
    "dataValues": null,
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.822688Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 1023 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1024 | 2 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 1025 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 1026 | 6 | 5 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 1023: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bcfb22eb00cf1d155d3d43efa8cc8319.7a4893fb2b9efed2.
traceparent: 00-bcfb22eb00cf1d155d3d43efa8cc8319-7a4893fb2b9efed2-01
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


### seq 1024: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+2 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bcfb22eb00cf1d155d3d43efa8cc8319.4c4af55162a8d462.
traceparent: 00-bcfb22eb00cf1d155d3d43efa8cc8319-4c4af55162a8d462-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1579 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 1025: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815

+3 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
if-match: "AaJsJ-HMeZ-Pp2eG-Dbkeg"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bcfb22eb00cf1d155d3d43efa8cc8319.29406f76d2580b4e.
traceparent: 00-bcfb22eb00cf1d155d3d43efa8cc8319-29406f76d2580b4e-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ-HMeZ-Pp2eG-Dbkeg"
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


### seq 1026: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+6 ms, took 4.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 1011
content-type: multipart/form-data; boundary="5f0a2fc3-a5b5-408f-99a1-88df50f9c32b"
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bcfb22eb00cf1d155d3d43efa8cc8319.d4dbbf1ef08eda8b.
traceparent: 00-bcfb22eb00cf1d155d3d43efa8cc8319-d4dbbf1ef08eda8b-01
```

Request body:
```
--5f0a2fc3-a5b5-408f-99a1-88df50f9c32b
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"a12dd384-2781-4b0f-8458-c51fe5c57815","contentPartName":"update-a12dd38427814b0f8458c51fe5c57815","expectedCurrentBlobVersion":"AaJsJ-HMeZ-Pp2eG-Dbkeg","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--5f0a2fc3-a5b5-408f-99a1-88df50f9c32b
Content-Type: application/json
Content-Disposition: form-data; name=update-a12dd38427814b0f8458c51fe5c57815

{"navn":"Nils","etternavn":null,"alder":null,"harKommentar":"ja","kommentar":null,"fulltNavn":null,"initialer":"N","eier":null,"antallTotalt":null,"varer":null}
--5f0a2fc3-a5b5-408f-99a1-88df50f9c32b--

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
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.71935Z",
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
    "lastChanged": "2026-12-12T21:28:02.822688Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

