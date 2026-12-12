# C-12 POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb

Run C, step `C-20-create`, proxy seq 835, started 22:27:47.271, took 67 ms, status **201**, auth: user JWT.

## Request

`POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-4c3d89d137926384df0139920afc1feb-faf434862db1fb82-01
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
date: Sat, 12 Dec 2026 21:27:47 GMT
location: https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/ab840711-bca5-4e30-94d1-e3fbc862a34c",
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
      "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6VqfdqMj2AYbsiTkw",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
      },
      "size": 157,
      "contentHash": null,
      "blobVersionId": "AaJsJ6VqfdqMj2AYbsiTkw",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:47.306661Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:47.306661Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:27:47.2754124Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:47.314768Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (23)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 836 | 1 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 837 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 838 | 2 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 839 | 2 | 2 | App -> Storage | POST | `/storage/api/v1/instances?appId=ttd/dotnet-process-app` | user JWT | 201 |
| 840 | 5 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 841 | 7 | 3 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 842 | 11 | 1 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 843 | 12 | 6 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 844 | 13 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 845 | 15 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 846 | 20 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 847 | 21 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 848 | 22 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 849 | 28 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 850 | 31 | 6 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 851 | 32 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 852 | 33 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 853 | 38 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 854 | 39 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 855 | 41 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 856 | 61 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 857 | 63 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 858 | 66 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 836: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+1 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |4c3d89d137926384df0139920afc1feb.de1896ca92b5f247.
traceparent: 00-4c3d89d137926384df0139920afc1feb-de1896ca92b5f247-01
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


### seq 837: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2255
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4c3d89d137926384df0139920afc1feb.463e72b089c7be77.
traceparent: 00-4c3d89d137926384df0139920afc1feb-463e72b089c7be77-01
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


### seq 838: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+2 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4c3d89d137926384df0139920afc1feb.5bf47f1dc706e589.
traceparent: 00-4c3d89d137926384df0139920afc1feb-5bf47f1dc706e589-01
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


### seq 839: App -> Storage: POST /storage/api/v1/instances?appId=ttd/dotnet-process-app

+2 ms, took 2.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 422
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4c3d89d137926384df0139920afc1feb.08ca1662289ec6a2.
traceparent: 00-4c3d89d137926384df0139920afc1feb-08ca1662289ec6a2-01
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
    "started": "2026-12-12T21:27:47.273555Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:47.2742727Z",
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
location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c
```

```json
{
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
    "started": "2026-12-12T21:27:47.273555Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:47.2742727Z",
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
  "created": "2026-12-12T21:27:47.2754124Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:47.275412Z",
  "lastChangedBy": "30001"
}
```


### seq 840: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+5 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4c3d89d137926384df0139920afc1feb.96d8227a35efe788.
traceparent: 00-4c3d89d137926384df0139920afc1feb-96d8227a35efe788-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
    "started": "2026-12-12T21:27:47.273555Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:47.2742727Z",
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
  "created": "2026-12-12T21:27:47.2754124Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:47.275412Z",
  "lastChangedBy": "30001"
}
```


### seq 841: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+7 ms, took 3.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-ab840711bca54e3094d1e3fbc862a34c-1
request-id: |4c3d89d137926384df0139920afc1feb.40b901507bbe4871.
traceparent: 00-4c3d89d137926384df0139920afc1feb-40b901507bbe4871-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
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
    "instanceGuid": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjcsImp0aSI6ImFiODQwNzExLWJjYTUtNGUzMC05NGQxLWUzZmJjODYyYTM0YyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyIsIkNsZWFudXBHZW5lcmF0ZWRGcm9tVGFzayIsIkNvbW1pdFByb2Nlc3NTdGF0ZSIsIkNvbW1vblRhc2tJbml0aWFsaXphdGlvbiIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg2N30.<sig>"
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
                    "started": "2026-12-12T21:27:47.273555Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:47.2742727Z",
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
                      "created": "2026-12-12T21:27:47.273555Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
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
                      "created": "2026-12-12T21:27:47.2742727Z",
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
                        "started": "2026-12-12T21:27:47.273555Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:47.2742727Z",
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
      "databaseId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 842: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+11 ms, took 1.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4c3d89d137926384df0139920afc1feb.b26e653febe70a6b.
traceparent: 00-4c3d89d137926384df0139920afc1feb-b26e653febe70a6b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 0,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.279461+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.2838705+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.280831+00:00"
}
```


### seq 843: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/AcquireProcessingStatus

+12 ms, took 6.1 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-700d-bb83-beb03d379428
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-90f73e8edc3c1e34-01
workflow-id: 01a26c27-a54f-7c0f-bd21-b57441be3b56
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
  "workflowId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
  "mailbox": null,
  "stepId": "01a26c27-a54f-700d-bb83-beb03d379428",
  "executionReferenceTime": "2026-12-12T21:27:47.279461+00:00",
  "state": "<signed state, 1986 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.2836058+00:00",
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
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 844: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+13 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.1caa385bc87d0757.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-1caa385bc87d0757-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI0MDdiMjU3ZGExMzZkMTlkZTRhZjdiMzNlYjA3M2Y1YSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZTI0NDc3N2ItYzE2Ny00M2JiLWE4MjctY2IyZDE0MmYzZTNkIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 845: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+15 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "407b257da136d19de4af7b33eb073f5a", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "e244777b-c167-43bb-a827-cb2d142f3e3d", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 495
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-700d-bb83-beb03d379428
if-instance-version-match: 1
if-process-state-version-match: 1
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.748e844531b3a12e.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-748e844531b3a12e-01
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.2742727Z",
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.287961Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 846: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommitProcessState

+20 ms, took 6.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-78c5-9698-d0c00ac645d8
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-310a28b16d9b7afc-01
workflow-id: 01a26c27-a54f-7c0f-bd21-b57441be3b56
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
  "workflowId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
  "mailbox": null,
  "stepId": "01a26c27-a54f-78c5-9698-d0c00ac645d8",
  "executionReferenceTime": "2026-12-12T21:27:47.279461+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.2913743+00:00",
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.2742727Z",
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
        "created": "2026-12-12T21:27:47.273555Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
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
        "created": "2026-12-12T21:27:47.2742727Z",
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
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:47.2742727Z",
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
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 847: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+21 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.af497bac9c100aee.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-af497bac9c100aee-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI3ZWE2MmJkOTE2Y2EzODkzNGUyMGUxNjRlZDM0ZWRlYyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMmUwOGExMzAtZDRiNC00MWY0LWEzOTMtZDZhZWY4MWMzOTdhIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 848: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+22 ms, took 3.3 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "7ea62bd916ca38934e20e164ed34edec", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2e08a130-d4b4-41f4-a393-d6aef81c397a", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 1314
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-78c5-9698-d0c00ac645d8
if-instance-version-match: 2
if-process-state-version-match: 2
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.193576b54a91c157.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-193576b54a91c157-01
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
      "started": "2026-12-12T21:27:47.273555Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:47.2742727Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "created": "2026-12-12T21:27:47.273555Z",
        "eventType": "process_StartEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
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
        "created": "2026-12-12T21:27:47.2742727Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:47.273555Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:47.2742727Z",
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.295712Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 849: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CleanupGeneratedFromTask

+28 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-751f-94cf-61ba1fa4aeb7
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-7da4324d3e5ded70-01
workflow-id: 01a26c27-a54f-7c0f-bd21-b57441be3b56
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
  "workflowId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
  "mailbox": null,
  "stepId": "01a26c27-a54f-751f-94cf-61ba1fa4aeb7",
  "executionReferenceTime": "2026-12-12T21:27:47.279461+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.2996158+00:00",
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
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 850: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/CommonTaskInitialization

+31 ms, took 6.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-74ab-b68c-a494863618e3
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-351d9d42b27402d2-01
workflow-id: 01a26c27-a54f-7c0f-bd21-b57441be3b56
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
  "workflowId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
  "mailbox": null,
  "stepId": "01a26c27-a54f-74ab-b68c-a494863618e3",
  "executionReferenceTime": "2026-12-12T21:27:47.279461+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.3025172+00:00",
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
  "state": "<signed state, 3633 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 851: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+32 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.06152a134909c42d.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-06152a134909c42d-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJkZmRmYTM4NmI3MGM5NmJkNjRmODA3NTY4Yjc5YWViMCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiNTUwZjYzMWUtZWNjNy00MzdkLThlNzgtMTg4MmE0NzhmMDE0IiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 852: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+33 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "dfdfa386b70c96bd64f807568b79aeb0", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "550f631e-ecc7-437d-8e78-1882a478f014", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 874
content-type: multipart/form-data; boundary="71a0fc53-04cf-4cbe-a253-c0a526df06f8"
idempotency-key: 01a26c27-a54f-74ab-b68c-a494863618e3
if-instance-version-match: 3
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.d5ca89daee205795.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-d5ca89daee205795-01
```

Request body:
```
--71a0fc53-04cf-4cbe-a253-c0a526df06f8
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"skjema","contentPartName":"create-0","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--71a0fc53-04cf-4cbe-a253-c0a526df06f8
Content-Type: application/json
Content-Disposition: form-data; name=create-0

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"","eier":null,"antallTotalt":null,"varer":null}
--71a0fc53-04cf-4cbe-a253-c0a526df06f8--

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
      "status": "processing",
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
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6VqfdqMj2AYbsiTkw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 157,
        "blobVersionId": "AaJsJ6VqfdqMj2AYbsiTkw",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.306661Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.306661Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "4e6a2264-0190-4777-bfcb-7d2bc43991f6"
  ],
  "replayed": false
}
```


### seq 853: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/workflow-engine-callbacks/ReleaseProcessingStatus

+38 ms, took 6.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110867, "jti": "ab840711-bca5-4e30-94d1-e3fbc862a34c", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110867}
collection-key: ab840711-bca5-4e30-94d1-e3fbc862a34c
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-7501-89a9-170300e22b6a
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-cd5a476d90eaef96-01
workflow-id: 01a26c27-a54f-7c0f-bd21-b57441be3b56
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
  "workflowId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
  "mailbox": null,
  "stepId": "01a26c27-a54f-7501-89a9-170300e22b6a",
  "executionReferenceTime": "2026-12-12T21:27:47.279461+00:00",
  "state": "<signed state, 3633 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:27.3099696+00:00",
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
  "state": "<signed state, 3622 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=5, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 854: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+39 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.d0f7b6e3a64eda59.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-d0f7b6e3a64eda59-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI4NTZjZTg1OTFiNTA2YTM0ZmVjNTdhYzhkY2Y0ZmYxMSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMGYzMmE0YzQtNjVlNS00ZmUzLTgzOGEtYzAwOWM1MjY5MjgxIiwibmJmIjoxNzk3MTEwODY3LCJleHAiOjE3OTcxMTI2NjcsImlhdCI6MTc5NzExMDg2N30.<sig>
```


### seq 855: App -> Storage: POST /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/mutations

+41 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "856ce8591b506a34fec57ac8dcf4ff11", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "0f32a4c4-65e5-4fe3-838a-c009c5269281", "nbf": 1797110867, "exp": 1797112667, "iat": 1797110867}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a54f-7501-89a9-170300e22b6a
if-instance-version-match: 4
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |3e7ec67b8f82a6e5b2a0aa300f982cda.cf13eab766043eb8.
traceparent: 00-3e7ec67b8f82a6e5b2a0aa300f982cda-cf13eab766043eb8-01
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
    "events": []
  }
}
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
        "blobStoragePath": "ttd/dotnet-process-app/ab840711-bca5-4e30-94d1-e3fbc862a34c/data-elements/AaJsJ6VqfdqMj2AYbsiTkw",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/data/4e6a2264-0190-4777-bfcb-7d2bc43991f6"
        },
        "size": 157,
        "blobVersionId": "AaJsJ6VqfdqMj2AYbsiTkw",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:47.306661Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:47.306661Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:47.2754124Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:47.314768Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 856: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+61 ms, took 1.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4c3d89d137926384df0139920afc1feb.a0ca7318680a4dbc.
traceparent: 00-4c3d89d137926384df0139920afc1feb-a0ca7318680a4dbc-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a54f-7c0f-bd21-b57441be3b56",
      "status": "Completed",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.279461+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.3348136+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.280831+00:00"
}
```


### seq 857: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=ab840711-bca5-4e30-94d1-e3fbc862a34c

+63 ms, took 1.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |4c3d89d137926384df0139920afc1feb.b56b44d38b63aed8.
traceparent: 00-4c3d89d137926384df0139920afc1feb-b56b44d38b63aed8-01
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
      "idempotencyKey": "process-next-operation-ab840711bca54e3094d1e3fbc862a34c-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:47.279461+00:00",
      "updatedAt": "2026-12-12T21:27:47.317873+00:00",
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


### seq 858: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+66 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4c3d89d137926384df0139920afc1feb.13110864185b2e9b.
traceparent: 00-4c3d89d137926384df0139920afc1feb-13110864185b2e9b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1580 bytes, JSON, same kind shown in full in C-01-create.md)

