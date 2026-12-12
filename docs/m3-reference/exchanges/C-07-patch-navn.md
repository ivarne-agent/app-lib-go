# C-07 PATCH /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data?language=nb

Run C, step `C-07-patch-navn`, proxy seq 780, started 22:27:47.089, took 13 ms, status **200**, auth: user JWT.

## Request

`PATCH /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 191
content-type: application/json
traceparent: 00-ee46a5c0e91c58a752be341bece02f3f-32d9ab7604ec8275-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "patches": [
    {
      "dataElementId": "537cb878-856a-47f5-8073-c37ed9c64828",
      "patch": [
        {
          "op": "test",
          "path": "/navn",
          "value": null
        },
        {
          "op": "replace",
          "path": "/navn",
          "value": "Per"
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
date: Sat, 12 Dec 2026 21:27:46 GMT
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
      "dataElementId": "537cb878-856a-47f5-8073-c37ed9c64828",
      "data": {
        "navn": "Per",
        "etternavn": null,
        "alder": null,
        "harKommentar": null,
        "kommentar": null,
        "fulltNavn": null,
        "initialer": "P",
        "eier": null,
        "antallTotalt": null,
        "varer": null
      }
    }
  ],
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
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
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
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
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "filename": null,
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828",
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "contentHash": null,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "refs": null,
        "isRead": true,
        "tags": [],
        "userDefinedMetadata": null,
        "metadata": null,
        "deleteStatus": null,
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      }
    ],
    "presentationTexts": null,
    "dataValues": null,
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.095134Z",
    "lastChangedBy": "30001"
  }
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 781 | 0 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 782 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 783 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 784 | 4 | 4 | App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | user JWT | 200 |

## Call details

### seq 781: App -> PDP: POST /authorization/api/v1/decision

+0 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2406
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ee46a5c0e91c58a752be341bece02f3f.54f73d419a3e7144.
traceparent: 00-ee46a5c0e91c58a752be341bece02f3f-54f73d419a3e7144-01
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


### seq 782: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+1 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ee46a5c0e91c58a752be341bece02f3f.a6596d8feaa16a9c.
traceparent: 00-ee46a5c0e91c58a752be341bece02f3f-a6596d8feaa16a9c-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1577 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 783: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828

+3 ms, took 1.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6QHe-uT_FwESIrp8w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ee46a5c0e91c58a752be341bece02f3f.786fc0e338fa7ac6.
traceparent: 00-ee46a5c0e91c58a752be341bece02f3f-786fc0e338fa7ac6-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6QHe-uT_FwESIrp8w"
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


### seq 784: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+4 ms, took 4.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 1010
content-type: multipart/form-data; boundary="29f3bb54-4d06-49d9-9c15-bf671589a93e"
if-process-state-version-match: 4
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ee46a5c0e91c58a752be341bece02f3f.16ec6afdd37c5bbc.
traceparent: 00-ee46a5c0e91c58a752be341bece02f3f-16ec6afdd37c5bbc-01
```

Request body:
```
--29f3bb54-4d06-49d9-9c15-bf671589a93e
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"createDataElements":[],"updateDataElements":[{"dataElementId":"537cb878-856a-47f5-8073-c37ed9c64828","contentPartName":"update-537cb878856a47f58073c37ed9c64828","expectedCurrentBlobVersion":"AaJsJ6QHe-uT_FwESIrp8w","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null,"deleteStatus":null}],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--29f3bb54-4d06-49d9-9c15-bf671589a93e
Content-Type: application/json
Content-Disposition: form-data; name=update-537cb878856a47f58073c37ed9c64828

{"navn":"Per","etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"P","eier":null,"antallTotalt":null,"varer":null}
--29f3bb54-4d06-49d9-9c15-bf671589a93e--

```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "instance": {
    "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188"
    },
    "appId": "ttd/dotnet-process-app",
    "org": "ttd",
    "selfLinks": {
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282"
    },
    "visibleAfter": "2026-12-12T21:27:46.9143828Z",
    "process": {
      "status": "idle",
      "started": "2026-12-12T21:27:46.909399Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.912651Z",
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
        "id": "537cb878-856a-47f5-8073-c37ed9c64828",
        "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6SXelKk5xC5lji2HQ",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 159,
        "blobVersionId": "AaJsJ6SXelKk5xC5lji2HQ",
        "locked": false,
        "isRead": true,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.095134Z",
        "lastChangedBy": "30001"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.095134Z",
    "lastChangedBy": "30001"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```

