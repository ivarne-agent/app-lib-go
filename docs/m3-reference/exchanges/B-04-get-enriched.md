# B-04 GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/enriched

Run B, step `B-01-login-testuser`, proxy seq 303, started 22:26:25.348, took 11 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/enriched` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-f81feb4265258923-01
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
date: Sat, 12 Dec 2026 21:26:25 GMT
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
      "flow": 2,
      "started": "2026-12-12T21:26:25.132728Z",
      "elementId": "Task_1",
      "name": "Utfylling",
      "altinnTaskType": "data",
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
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJmTLdiyM7X5HVe0KDg",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
      },
      "size": 157,
      "contentHash": null,
      "blobVersionId": "AaJsJmTLdiyM7X5HVe0KDg",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:26:25.227069Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:25.227069Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:25.252421Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (6)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 304 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 305 | 2 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 306 | 5 | 2 | App -> Storage | PUT | `/storage/api/v1/instances/{p}/{g}/readstatus?status=read` | user JWT | 200 |
| 307 | 7 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 308 | 7 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 309 | 8 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 304: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e58ba73ba091ad93bbecab65cb1243fc.27722d1b3edd025c.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-27722d1b3edd025c-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 305: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+2 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e58ba73ba091ad93bbecab65cb1243fc.e3246823014953cd.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-e3246823014953cd-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1562 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 306: App -> Storage: PUT /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/readstatus?status=read

+5 ms, took 2.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
content-length: 0
content-type: text/plain; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e58ba73ba091ad93bbecab65cb1243fc.4fe91b5d02482f6d.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-4fe91b5d02482f6d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJmTLdiyM7X5HVe0KDg",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
      },
      "size": 157,
      "blobVersionId": "AaJsJmTLdiyM7X5HVe0KDg",
      "locked": false,
      "isRead": false,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:26:25.227069Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:25.227069Z",
      "lastChangedBy": "991825827"
    }
  ],
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:25.252421Z",
  "lastChangedBy": "991825827"
}
```


### seq 307: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+7 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |e58ba73ba091ad93bbecab65cb1243fc.a1480b43cf1dd006.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-a1480b43cf1dd006-01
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


### seq 308: App -> PDP: POST /authorization/api/v1/decision

+7 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2800
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |e58ba73ba091ad93bbecab65cb1243fc.70e54373425831d8.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-70e54373425831d8-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2800 bytes, JSON, same kind shown in full in B-02-post-instances.md)

Response **200**, content-type `application/json`:

(1235 bytes, JSON, same kind shown in full in B-03-get-enriched.md)


### seq 309: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+8 ms, took 2.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |e58ba73ba091ad93bbecab65cb1243fc.d3b06f2b3051bc56.
traceparent: 00-e58ba73ba091ad93bbecab65cb1243fc-d3b06f2b3051bc56-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
      "status": "Completed",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:25.16985+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:25.3593096+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:25.18058+00:00"
}
```

