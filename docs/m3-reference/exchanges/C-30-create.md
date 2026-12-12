# C-20 POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb

Run C, step `C-30-create`, proxy seq 997, started 22:28:02.715, took 82 ms, status **201**, auth: user JWT.

## Request

`POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 0
traceparent: 00-824cbe19350765e5fb33385928100a46-93816135cfe18346-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

(empty)


## Response: 201

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:28:02 GMT
location: https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/54ca8e5a-d419-40c0-a157-6ee48c30e906",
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
      "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-HMeZ-Pp2eG-Dbkeg",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
      },
      "size": 157,
      "contentHash": null,
      "blobVersionId": "AaJsJ-HMeZ-Pp2eG-Dbkeg",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:28:02.764646Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:28:02.764646Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:28:02.7237903Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:28:02.773938Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (23)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 998 | 1 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 999 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1000 | 3 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 1001 | 4 | 6 | App -> Storage | POST | `/storage/api/v1/instances?appId=ttd/dotnet-process-app` | user JWT | 201 |
| 1002 | 11 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 1003 | 14 | 4 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 1004 | 18 | 7 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1005 | 26 | 8 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 1006 | 27 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1007 | 29 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1008 | 35 | 6 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 1009 | 36 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1010 | 38 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1011 | 43 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 1012 | 45 | 7 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 1013 | 46 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1014 | 48 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1015 | 54 | 7 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 1016 | 55 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 1017 | 57 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 1018 | 76 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 1019 | 78 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 1020 | 81 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 998: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+1 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |824cbe19350765e5fb33385928100a46.5a49312dd731689a.
traceparent: 00-824cbe19350765e5fb33385928100a46-5a49312dd731689a-01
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


### seq 999: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2255
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |824cbe19350765e5fb33385928100a46.a93c3c5071654bac.
traceparent: 00-824cbe19350765e5fb33385928100a46-a93c3c5071654bac-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2255 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 1000: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+3 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |824cbe19350765e5fb33385928100a46.5014ed9b1ad3ef43.
traceparent: 00-824cbe19350765e5fb33385928100a46-5014ed9b1ad3ef43-01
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


### seq 1001: App -> Storage: POST /storage/api/v1/instances?appId=ttd/dotnet-process-app

+4 ms, took 6.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 423
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |824cbe19350765e5fb33385928100a46.a51b45ba2ad43e20.
traceparent: 00-824cbe19350765e5fb33385928100a46-a51b45ba2ad43e20-01
```

Request body:
```json
{
  "instanceOwner": {
    "partyId": "530001",
    "personNumber": "01019050188"
  },
  "org": "ttd",
  "process": {
    "started": "2026-12-12T21:28:02.7183279Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:28:02.7193504Z",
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
  }
}
```

Response **201**, content-type `application/json; charset=utf-8`:

```
location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906
```

```json
{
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
    "started": "2026-12-12T21:28:02.7183279Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:28:02.7193504Z",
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
  "data": [],
  "created": "2026-12-12T21:28:02.7237903Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:28:02.72379Z",
  "lastChangedBy": "30001"
}
```


### seq 1002: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+11 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |824cbe19350765e5fb33385928100a46.47edd60257770255.
traceparent: 00-824cbe19350765e5fb33385928100a46-47edd60257770255-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
    "started": "2026-12-12T21:28:02.7183279Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:28:02.7193504Z",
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
  "data": [],
  "created": "2026-12-12T21:28:02.7237903Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:28:02.72379Z",
  "lastChangedBy": "30001"
}
```


### seq 1003: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+14 ms, took 4.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-1
request-id: |824cbe19350765e5fb33385928100a46.5050ef6c77138816.
traceparent: 00-824cbe19350765e5fb33385928100a46-5050ef6c77138816-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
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
    "instanceGuid": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4ODIsImp0aSI6IjU0Y2E4ZTVhLWQ0MTktNDBjMC1hMTU3LTZlZTQ4YzMwZTkwNiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyIsIkNsZWFudXBHZW5lcmF0ZWRGcm9tVGFzayIsIkNvbW1pdFByb2Nlc3NTdGF0ZSIsIkNvbW1vblRhc2tJbml0aWFsaXphdGlvbiIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg4Mn0.<sig>"
  },
  "workflows": [
    {
      "ref": null,
      "operationId": "Process next: StartEvent_1 -> Task_1",
      "steps": [
        {
          "operationId": "AcquireProcessingStatus",
          "command": {
            "type": "app",
            "maxExecutionTime": null,
            "waitBudget": null,
            "data": {
              "commandKey": "AcquireProcessingStatus",
              "payload": null
            }
          },
          "retryStrategy": null,
          "labels": null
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
                  "oldProcessState": null,
                  "newProcessState": {
                    "started": "2026-12-12T21:28:02.7183279Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:28:02.7193504Z",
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
                  "events": [
                    {
                      "id": null,
                      "instanceId": null,
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.7183279Z",
                      "eventType": "process_StartEvent",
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
                        "started": "2026-12-12T21:28:02.7183279Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 1,
                          "started": null,
                          "elementId": "StartEvent_1",
                          "name": null,
                          "altinnTaskType": null,
                          "ended": null,
                          "validated": {
                            "timestamp": null,
                            "canCompleteTask": false
                          },
                          "flowType": null
                        },
                        "ended": null,
                        "endEvent": null
                      },
                      "additionalInfo": null
                    },
                    {
                      "id": null,
                      "instanceId": null,
                      "dataId": null,
                      "created": "2026-12-12T21:28:02.7193504Z",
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
                        "started": "2026-12-12T21:28:02.7183279Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:28:02.7193504Z",
                          "elementId": "Task_1",
                          "name": "Utfylling",
                          "altinnTaskType": "data",
                          "ended": null,
                          "validated": {
                            "timestamp": null,
                            "canCompleteTask": false
                          },
                          "flowType": null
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
            "processNextElement": "Task_1"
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
            "processNextElement": "Task_1"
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
      "state": "<signed state, 1986 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 1004: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+18 ms, took 7.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |824cbe19350765e5fb33385928100a46.1ab8f84f8555c550.
traceparent: 00-824cbe19350765e5fb33385928100a46-1ab8f84f8555c550-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 0,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:28:02.729794+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.7402685+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.732072+00:00"
}
```


### seq 1005: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/AcquireProcessingStatus

+26 ms, took 7.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-794b-ba28-9ed15a9d76e0
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-dfb4697550443d45-01
workflow-id: 01a26c27-e1aa-7f3e-945b-54ad4f274763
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
  "payload": null,
  "workflowId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
  "mailbox": null,
  "stepId": "01a26c27-e1aa-794b-ba28-9ed15a9d76e0",
  "executionReferenceTime": "2026-12-12T21:28:02.729794+00:00",
  "state": "<signed state, 1986 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.7402331+00:00",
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
  "state": "<signed state, 2025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1006: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+27 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f39c89740d4e9fe408153d023cd5e327.91406b7743177cbb.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-91406b7743177cbb-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzMGJkZGRlYWU2OGZiNDc5ZWNkMTYwZTdhZGViZDdlYSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNGQwNTE4ZGUtZDQxOS00NTg2LTk0ZGItOGMwODhhMGE1OTBmIiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1007: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+29 ms, took 4.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "30bdddeae68fb479ecd160e7adebd7ea", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "4d0518de-d419-4586-94db-8c088a0a590f", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 496
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-794b-ba28-9ed15a9d76e0
if-instance-version-match: 1
if-process-state-version-match: 1
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f39c89740d4e9fe408153d023cd5e327.36e6abadaf514234.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-36e6abadaf514234-01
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
      "started": "2026-12-12T21:28:02.7183279Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.7193504Z",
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.745913Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1008: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommitProcessState

+35 ms, took 6.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-7f88-9bd6-3347b5a4efc0
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-b2cc081df34578e4-01
workflow-id: 01a26c27-e1aa-7f3e-945b-54ad4f274763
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
  "workflowId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
  "mailbox": null,
  "stepId": "01a26c27-e1aa-7f88-9bd6-3347b5a4efc0",
  "executionReferenceTime": "2026-12-12T21:28:02.729794+00:00",
  "state": "<signed state, 2025 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.7501529+00:00",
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
    "oldProcessState": null,
    "newProcessState": {
      "started": "2026-12-12T21:28:02.7183279Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.7193504Z",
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
    "events": [
      {
        "id": null,
        "instanceId": null,
        "dataId": null,
        "created": "2026-12-12T21:28:02.7183279Z",
        "eventType": "process_StartEvent",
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
          "started": "2026-12-12T21:28:02.7183279Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 1,
            "started": null,
            "elementId": "StartEvent_1",
            "name": null,
            "altinnTaskType": null,
            "ended": null,
            "validated": {
              "timestamp": null,
              "canCompleteTask": false
            },
            "flowType": null
          },
          "ended": null,
          "endEvent": null
        },
        "additionalInfo": null
      },
      {
        "id": null,
        "instanceId": null,
        "dataId": null,
        "created": "2026-12-12T21:28:02.7193504Z",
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
          "started": "2026-12-12T21:28:02.7183279Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:28:02.7193504Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "ended": null,
            "validated": {
              "timestamp": null,
              "canCompleteTask": false
            },
            "flowType": null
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
  "state": "<signed state, 2030 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1009: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+36 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f39c89740d4e9fe408153d023cd5e327.642ad187020e17fd.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-642ad187020e17fd-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI0ODk3ZWQ3YzViZmVmNjg4ZmY0ZGJhMDViZjJjMjRmYSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzRmODNjMzEtMmI0Ni00MWJmLWE1OWItYjkwNTZlZWU1Yzc2IiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1010: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+38 ms, took 3.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "4897ed7c5bfef688ff4dba05bf2c24fa", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "34f83c31-2b46-41bf-a59b-b9056eee5c76", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 1318
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-7f88-9bd6-3347b5a4efc0
if-instance-version-match: 2
if-process-state-version-match: 2
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f39c89740d4e9fe408153d023cd5e327.5b48416e1c6cf9de.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-5b48416e1c6cf9de-01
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
      "started": "2026-12-12T21:28:02.7183279Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:28:02.7193504Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "created": "2026-12-12T21:28:02.7183279Z",
        "eventType": "process_StartEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.7183279Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 1,
            "elementId": "StartEvent_1",
            "validated": {
              "canCompleteTask": false
            }
          }
        }
      },
      {
        "created": "2026-12-12T21:28:02.7193504Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:28:02.7183279Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:28:02.7193504Z",
            "elementId": "Task_1",
            "name": "Utfylling",
            "altinnTaskType": "data",
            "validated": {
              "canCompleteTask": false
            }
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.754668Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1011: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CleanupGeneratedFromTask

+43 ms, took 0.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-7288-9466-29ff954a943b
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-9f50ef20f1c5c09d-01
workflow-id: 01a26c27-e1aa-7f3e-945b-54ad4f274763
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
  "workflowId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
  "mailbox": null,
  "stepId": "01a26c27-e1aa-7288-9466-29ff954a943b",
  "executionReferenceTime": "2026-12-12T21:28:02.729794+00:00",
  "state": "<signed state, 2030 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.7579259+00:00",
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
  "state": "<signed state, 2030 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1012: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/CommonTaskInitialization

+45 ms, took 7.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-7728-8b89-97c9368393f4
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-f84e9c9633d5d24d-01
workflow-id: 01a26c27-e1aa-7f3e-945b-54ad4f274763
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
  "workflowId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
  "mailbox": null,
  "stepId": "01a26c27-e1aa-7728-8b89-97c9368393f4",
  "executionReferenceTime": "2026-12-12T21:28:02.729794+00:00",
  "state": "<signed state, 2030 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.7597442+00:00",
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
  "state": "<signed state, 3627 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1013: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+46 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f39c89740d4e9fe408153d023cd5e327.29376e10a1dfe75e.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-29376e10a1dfe75e-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI4MWJkMmQ4ZmQxZTVmYjRlYjcyM2I5NzcwZTM3M2E5NSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzQyZjNkMDYtYTg1ZC00MDAxLWE5YzgtYjdkMmJiYjc2ZWM3IiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1014: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+48 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "81bd2d8fd1e5fb4eb723b9770e373a95", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "342f3d06-a85d-4001-a9c8-b7d2bbb76ec7", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 874
content-type: multipart/form-data; boundary="c7ba52d7-cbc2-43ed-bd69-c20e924b668b"
idempotency-key: 01a26c27-e1aa-7728-8b89-97c9368393f4
if-instance-version-match: 3
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f39c89740d4e9fe408153d023cd5e327.ee183a6fcf55658c.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-ee183a6fcf55658c-01
```

Request body:
```
--c7ba52d7-cbc2-43ed-bd69-c20e924b668b
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"skjema","contentPartName":"create-0","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--c7ba52d7-cbc2-43ed-bd69-c20e924b668b
Content-Type: application/json
Content-Disposition: form-data; name=create-0

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"","eier":null,"antallTotalt":null,"varer":null}
--c7ba52d7-cbc2-43ed-bd69-c20e924b668b--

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
      "status": "processing",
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
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-HMeZ-Pp2eG-Dbkeg",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 157,
        "blobVersionId": "AaJsJ-HMeZ-Pp2eG-Dbkeg",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.764646Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.764646Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "a12dd384-2781-4b0f-8458-c51fe5c57815"
  ],
  "replayed": false
}
```


### seq 1015: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/workflow-engine-callbacks/ReleaseProcessingStatus

+54 ms, took 6.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110882, "jti": "54ca8e5a-d419-40c0-a157-6ee48c30e906", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110882}
collection-key: 54ca8e5a-d419-40c0-a157-6ee48c30e906
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-752b-b8ee-b4de05658474
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-a94dd75b53ff16ec-01
workflow-id: 01a26c27-e1aa-7f3e-945b-54ad4f274763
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
  "workflowId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
  "mailbox": null,
  "stepId": "01a26c27-e1aa-752b-b8ee-b4de05658474",
  "executionReferenceTime": "2026-12-12T21:28:02.729794+00:00",
  "state": "<signed state, 3627 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:42.7689128+00:00",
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
  "state": "<signed state, 3626 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=5, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 1016: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+55 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f39c89740d4e9fe408153d023cd5e327.68ea579ee790bac7.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-68ea579ee790bac7-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5YTg2YjdjMjc2MzNkNjAwYjUwZjJkMjdiNGY1ZGRkYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiN2ZiMjQ2M2YtZGU0OS00NDBkLWJkZDAtMDRmNjRiNTYyOTY4IiwibmJmIjoxNzk3MTEwODgyLCJleHAiOjE3OTcxMTI2ODIsImlhdCI6MTc5NzExMDg4Mn0.<sig>
```


### seq 1017: App -> Storage: POST /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/mutations

+57 ms, took 3.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9a86b7c27633d600b50f2d27b4f5dddc", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "7fb2463f-de49-440d-bdd0-04f64b562968", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 493
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-e1aa-752b-b8ee-b4de05658474
if-instance-version-match: 4
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f39c89740d4e9fe408153d023cd5e327.bd944046a442041d.
traceparent: 00-f39c89740d4e9fe408153d023cd5e327-bd944046a442041d-01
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
    "events": []
  }
}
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
        "blobStoragePath": "ttd/dotnet-process-app/54ca8e5a-d419-40c0-a157-6ee48c30e906/data-elements/AaJsJ-HMeZ-Pp2eG-Dbkeg",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/data/a12dd384-2781-4b0f-8458-c51fe5c57815"
        },
        "size": 157,
        "blobVersionId": "AaJsJ-HMeZ-Pp2eG-Dbkeg",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:28:02.764646Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:28:02.764646Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:28:02.7237903Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:28:02.773938Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 1018: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/54ca8e5a-d419-40c0-a157-6ee48c30e906

+76 ms, took 1.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |824cbe19350765e5fb33385928100a46.844ed9e773f905ae.
traceparent: 00-824cbe19350765e5fb33385928100a46-844ed9e773f905ae-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "54ca8e5a-d419-40c0-a157-6ee48c30e906",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-e1aa-7f3e-945b-54ad4f274763",
      "status": "Completed",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:28:02.729794+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:28:02.7930969+00:00",
  "createdAt": "2026-12-12T21:28:02.732072+00:00",
  "updatedAt": "2026-12-12T21:28:02.732072+00:00"
}
```


### seq 1019: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=54ca8e5a-d419-40c0-a157-6ee48c30e906

+78 ms, took 2.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |824cbe19350765e5fb33385928100a46.ac2c3252dfdfd85b.
traceparent: 00-824cbe19350765e5fb33385928100a46-ac2c3252dfdfd85b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(summarised)
```json
{
  "summary_of": "1 workflow(s); full record in engine-records/",
  "workflowKeys": [
    "collectionKey",
    "createdAt",
    "databaseId",
    "executionStartedAt",
    "idempotencyKey",
    "initialState",
    "labels",
    "namespace",
    "operationId",
    "overallStatus",
    "role",
    "steps",
    "updatedAt"
  ],
  "workflows": [
    {
      "operationId": "Process next: StartEvent_1 -> Task_1",
      "overallStatus": "Completed",
      "role": "Primary",
      "idempotencyKey": "process-next-operation-54ca8e5ad41940c0a1576ee48c30e906-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "54ca8e5ad41940c0a1576ee48c30e906"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:28:02.729794+00:00",
      "updatedAt": "2026-12-12T21:28:02.777806+00:00",
      "steps": [
        "0: AcquireProcessingStatus Completed retries=0 defers=0",
        "1: CommitProcessState Completed retries=0 defers=0",
        "2: CleanupGeneratedFromTask Completed retries=0 defers=0",
        "3: CommonTaskInitialization Completed retries=0 defers=0",
        "4: ReleaseProcessingStatus Completed retries=0 defers=0"
      ]
    }
  ],
  "pageSize": 25,
  "totalCount": 1,
  "nextCursor": null
}
```


### seq 1020: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+81 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |824cbe19350765e5fb33385928100a46.48081fe416284dde.
traceparent: 00-824cbe19350765e5fb33385928100a46-48081fe416284dde-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1579 bytes, JSON, same kind shown in full in C-01-create.md)

