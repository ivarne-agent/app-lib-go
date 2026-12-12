# C-01 POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb

Run C, step `C-01-create`, proxy seq 730, started 22:27:46.907, took 82 ms, status **201**, auth: user JWT.

## Request

`POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 0
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-c97ad63a070a50e0-01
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
date: Sat, 12 Dec 2026 21:27:46 GMT
location: https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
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
      "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6QHe-uT_FwESIrp8w",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
      },
      "size": 157,
      "contentHash": null,
      "blobVersionId": "AaJsJ6QHe-uT_FwESIrp8w",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:46.95103Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:46.95103Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:27:46.9143828Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:46.958612Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (23)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 731 | 1 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 732 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 733 | 2 | 3 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 734 | 6 | 3 | App -> Storage | POST | `/storage/api/v1/instances?appId=ttd/dotnet-process-app` | user JWT | 201 |
| 735 | 10 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 736 | 13 | 6 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 737 | 19 | 9 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 738 | 21 | 3 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 739 | 22 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 740 | 24 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 741 | 30 | 7 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 742 | 31 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 743 | 32 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 744 | 38 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 745 | 40 | 7 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 746 | 41 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 747 | 42 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 748 | 48 | 5 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 749 | 49 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 750 | 50 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 751 | 76 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 752 | 77 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 753 | 80 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 731: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+1 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |6322e2a6547e795419670d9ebfd4e377.05074a55d4096e2d.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-05074a55d4096e2d-01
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


### seq 732: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2255
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6322e2a6547e795419670d9ebfd4e377.e0e80a9fc973f9e7.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-e0e80a9fc973f9e7-01
x-forwarded-for: 10.89.1.1
```

Request body:
```json
{
  "request": {
    "returnPolicyIdList": false,
    "combinedDecision": false,
    "xPathVersion": null,
    "category": null,
    "resource": [
      {
        "categoryId": null,
        "id": null,
        "content": null,
        "attribute": [
          {
            "attributeId": "urn:altinn:partyid",
            "value": "530001",
            "issuer": "Altinn",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:org",
            "value": "ttd",
            "issuer": "Altinn",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:app",
            "value": "dotnet-process-app",
            "issuer": "Altinn",
            "dataType": "string",
            "includeInResult": false
          }
        ]
      }
    ],
    "action": [
      {
        "categoryId": null,
        "id": null,
        "content": null,
        "attribute": [
          {
            "attributeId": "urn:oasis:names:tc:xacml:1.0:action:action-id",
            "value": "instantiate",
            "issuer": "Altinn",
            "dataType": "string",
            "includeInResult": false
          }
        ]
      }
    ],
    "accessSubject": [
      {
        "categoryId": null,
        "id": null,
        "content": null,
        "attribute": [
          {
            "attributeId": "urn:altinn:sessionid",
            "value": "3004ce58-6417-44f9-853a-b7bc26ef84e3",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:party:uuid",
            "value": "00000000-0000-0000-0000-000000530001",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:username",
            "value": "GunnarSkjema",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:authlevel",
            "value": "3",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:authenticatemethod",
            "value": "IdportenTestId",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:scope",
            "value": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          },
          {
            "attributeId": "urn:altinn:userid",
            "value": "30001",
            "issuer": "http://local.altinn.cloud:8000/authentication/api/v1/openid/",
            "dataType": "string",
            "includeInResult": false
          }
        ]
      }
    ],
    "recipientSubject": null,
    "intermediarySubject": null,
    "requestingMachine": null,
    "multiRequests": null
  }
}
```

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


### seq 733: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+2 ms, took 2.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6322e2a6547e795419670d9ebfd4e377.3eda3a3fa21b2c5d.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-3eda3a3fa21b2c5d-01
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


### seq 734: App -> Storage: POST /storage/api/v1/instances?appId=ttd/dotnet-process-app

+6 ms, took 3.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 423
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6322e2a6547e795419670d9ebfd4e377.3fc93849251a7b25.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-3fc93849251a7b25-01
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
    "started": "2026-12-12T21:27:46.9093996Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:46.9126515Z",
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
location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282
```

```json
{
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
    "started": "2026-12-12T21:27:46.9093996Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:46.9126515Z",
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
  "created": "2026-12-12T21:27:46.9143828Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:46.914382Z",
  "lastChangedBy": "30001"
}
```


### seq 735: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+10 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6322e2a6547e795419670d9ebfd4e377.2f6d5f6901090138.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-2f6d5f6901090138-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
    "started": "2026-12-12T21:27:46.9093996Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:46.9126515Z",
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
  "created": "2026-12-12T21:27:46.9143828Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:46.914382Z",
  "lastChangedBy": "30001"
}
```


### seq 736: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+13 ms, took 5.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-10b7d2294ee041e2a824bcd0de231282-1
request-id: |6322e2a6547e795419670d9ebfd4e377.0a5b0be67c32dd2e.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-0a5b0be67c32dd2e-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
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
    "instanceGuid": "10b7d229-4ee0-41e2-a824-bcd0de231282",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4NjYsImp0aSI6IjEwYjdkMjI5LTRlZTAtNDFlMi1hODI0LWJjZDBkZTIzMTI4MiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyIsIkNsZWFudXBHZW5lcmF0ZWRGcm9tVGFzayIsIkNvbW1pdFByb2Nlc3NTdGF0ZSIsIkNvbW1vblRhc2tJbml0aWFsaXphdGlvbiIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDg2Nn0.<sig>"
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
                    "started": "2026-12-12T21:27:46.9093996Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:46.9126515Z",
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
                      "created": "2026-12-12T21:27:46.9093996Z",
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
                        "started": "2026-12-12T21:27:46.9093996Z",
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
                      "created": "2026-12-12T21:27:46.9126515Z",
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
                        "started": "2026-12-12T21:27:46.9093996Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:46.9126515Z",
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
      "state": "<signed state, 1992 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (shown decoded in A-02-post-instances.md)",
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
      "databaseId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 737: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/AcquireProcessingStatus

+19 ms, took 9.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110866, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110866}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7d1f-a89d-bbe039a0f18a
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-d12b6e238f75daf83dcba87944f75365-bd4b5825e78e2d4c-01
workflow-id: 01a26c27-a3e8-78d3-81f3-4f315d957e0b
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
  "workflowId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
  "mailbox": null,
  "stepId": "01a26c27-a3e8-7d1f-a89d-bbe039a0f18a",
  "executionReferenceTime": "2026-12-12T21:27:46.920484+00:00",
  "state": "<signed state, 1992 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:26.9249579+00:00",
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
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 738: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+21 ms, took 2.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6322e2a6547e795419670d9ebfd4e377.2af6a4a69526f3ed.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-2af6a4a69526f3ed-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "10b7d229-4ee0-41e2-a824-bcd0de231282",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "stepsCompleted": 0,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:46.920484+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:46.9309924+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:46.922174+00:00"
}
```


### seq 739: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+22 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d12b6e238f75daf83dcba87944f75365.a47d229776a03aa8.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-a47d229776a03aa8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIxNTM1OWE4MmUwODZjNmNjYzY4ZWFhODgzNGMwYzNlZSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYzAyOWYzMGMtMDBmMi00NjkzLTkxNTktMDY0N2IyOTgyOWM3IiwibmJmIjoxNzk3MTEwODY2LCJleHAiOjE3OTcxMTI2NjYsImlhdCI6MTc5NzExMDg2Nn0.<sig>
```


### seq 740: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+24 ms, took 3.7 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "15359a82e086c6ccc68eaa8834c0c3ee", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "c029f30c-00f2-4693-9159-0647b29829c7", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 496
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7d1f-a89d-bbe039a0f18a
if-instance-version-match: 1
if-process-state-version-match: 1
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d12b6e238f75daf83dcba87944f75365.f1a38a2062a0044d.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-f1a38a2062a0044d-01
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
      "started": "2026-12-12T21:27:46.9093996Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.9126515Z",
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:46.932499Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 741: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommitProcessState

+30 ms, took 6.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110866, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110866}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-737c-aab3-248ddb953ebc
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-d12b6e238f75daf83dcba87944f75365-1bad9765c319af65-01
workflow-id: 01a26c27-a3e8-78d3-81f3-4f315d957e0b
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
  "workflowId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
  "mailbox": null,
  "stepId": "01a26c27-a3e8-737c-aab3-248ddb953ebc",
  "executionReferenceTime": "2026-12-12T21:27:46.920484+00:00",
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:26.936369+00:00",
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
      "started": "2026-12-12T21:27:46.9093996Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.9126515Z",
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
        "created": "2026-12-12T21:27:46.9093996Z",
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
          "started": "2026-12-12T21:27:46.9093996Z",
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
        "created": "2026-12-12T21:27:46.9126515Z",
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
          "started": "2026-12-12T21:27:46.9093996Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:46.9126515Z",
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


### seq 742: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+31 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d12b6e238f75daf83dcba87944f75365.c05fa67c7ee21ce8.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-c05fa67c7ee21ce8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJlODAzYWUzN2U2ODg2ZGEwMDE1OTQ3ZjE2MzdjNDc5ZSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiN2YyZTcxOTAtODRmMy00NDIwLThjODEtZjQ5MDdmMTdiYWZiIiwibmJmIjoxNzk3MTEwODY2LCJleHAiOjE3OTcxMTI2NjYsImlhdCI6MTc5NzExMDg2Nn0.<sig>
```


### seq 743: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+32 ms, took 3.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "e803ae37e6886da0015947f1637c479e", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "7f2e7190-84f3-4420-8c81-f4907f17bafb", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 1318
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-737c-aab3-248ddb953ebc
if-instance-version-match: 2
if-process-state-version-match: 2
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d12b6e238f75daf83dcba87944f75365.54b03a763f906915.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-54b03a763f906915-01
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
      "started": "2026-12-12T21:27:46.9093996Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:46.9126515Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "created": "2026-12-12T21:27:46.9093996Z",
        "eventType": "process_StartEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.9093996Z",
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
        "created": "2026-12-12T21:27:46.9126515Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:46.9093996Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:46.9126515Z",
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
      "status": "processing",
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
      "readStatus": "Read"
    },
    "data": [],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:46.941012Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 744: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CleanupGeneratedFromTask

+38 ms, took 0.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110866, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110866}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7dfd-a1ec-28ee552ba66b
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-d12b6e238f75daf83dcba87944f75365-157b9b270df1bc12-01
workflow-id: 01a26c27-a3e8-78d3-81f3-4f315d957e0b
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
  "workflowId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
  "mailbox": null,
  "stepId": "01a26c27-a3e8-7dfd-a1ec-28ee552ba66b",
  "executionReferenceTime": "2026-12-12T21:27:46.920484+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:26.9445941+00:00",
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


### seq 745: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/CommonTaskInitialization

+40 ms, took 6.6 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110866, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110866}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7587-ad6b-fa7eae1a9740
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-d12b6e238f75daf83dcba87944f75365-29cd2faaf9051efc-01
workflow-id: 01a26c27-a3e8-78d3-81f3-4f315d957e0b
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
  "workflowId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
  "mailbox": null,
  "stepId": "01a26c27-a3e8-7587-ad6b-fa7eae1a9740",
  "executionReferenceTime": "2026-12-12T21:27:46.920484+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:26.9465177+00:00",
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
  "state": "<signed state, 3625 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 746: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+41 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d12b6e238f75daf83dcba87944f75365.10e3c59abed79276.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-10e3c59abed79276-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJiNmNhZTExNGJjZDZjNzgzODJjYTJhZDczZTRhZDVjNiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYmYyZjYyNWUtNWFjZC00MjdkLWE4MDEtNzJlMTA3YmQxY2U3IiwibmJmIjoxNzk3MTEwODY2LCJleHAiOjE3OTcxMTI2NjYsImlhdCI6MTc5NzExMDg2Nn0.<sig>
```


### seq 747: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+42 ms, took 3.4 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "b6cae114bcd6c78382ca2ad73e4ad5c6", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "bf2f625e-5acd-427d-a801-72e107bd1ce7", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 874
content-type: multipart/form-data; boundary="336eba89-4843-4b6b-8dae-caf961d44b3d"
idempotency-key: 01a26c27-a3e8-7587-ad6b-fa7eae1a9740
if-instance-version-match: 3
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d12b6e238f75daf83dcba87944f75365.c5f78bffa478ba03.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-c5f78bffa478ba03-01
```

Request body:
```
--336eba89-4843-4b6b-8dae-caf961d44b3d
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"skjema","contentPartName":"create-0","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--336eba89-4843-4b6b-8dae-caf961d44b3d
Content-Type: application/json
Content-Disposition: form-data; name=create-0

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"","eier":null,"antallTotalt":null,"varer":null}
--336eba89-4843-4b6b-8dae-caf961d44b3d--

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
      "status": "processing",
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
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6QHe-uT_FwESIrp8w",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 157,
        "blobVersionId": "AaJsJ6QHe-uT_FwESIrp8w",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:46.95103Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:46.95103Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "537cb878-856a-47f5-8073-c37ed9c64828"
  ],
  "replayed": false
}
```


### seq 748: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/workflow-engine-callbacks/ReleaseProcessingStatus

+48 ms, took 5.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110866, "jti": "10b7d229-4ee0-41e2-a824-bcd0de231282", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110866}
collection-key: 10b7d229-4ee0-41e2-a824-bcd0de231282
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7fcb-8f43-190b828f95d2
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-d12b6e238f75daf83dcba87944f75365-f3580bc4ce636ad4-01
workflow-id: 01a26c27-a3e8-78d3-81f3-4f315d957e0b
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
  "workflowId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
  "mailbox": null,
  "stepId": "01a26c27-a3e8-7fcb-8f43-190b828f95d2",
  "executionReferenceTime": "2026-12-12T21:27:46.920484+00:00",
  "state": "<signed state, 3625 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:29:26.9546396+00:00",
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
  "state": "<signed state, 3620 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=idle, CurrentTask=Task_1, Ended=None, instanceVersion=5, processStateVersion=4, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 749: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+49 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |d12b6e238f75daf83dcba87944f75365.2bf94701876e6e95.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-2bf94701876e6e95-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJjYTY4MjhmM2M4NzE1OGQzODM0ZjcxMjgxNjJjZTJlMCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiM2ZhYjFjMjUtNDA3OS00NDRmLThlYjItZmVhM2FlZTExZTVlIiwibmJmIjoxNzk3MTEwODY2LCJleHAiOjE3OTcxMTI2NjYsImlhdCI6MTc5NzExMDg2Nn0.<sig>
```


### seq 750: App -> Storage: POST /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/mutations

+50 ms, took 2.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "ca6828f3c87158d3834f7128162ce2e0", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "3fab1c25-4079-444f-8eb2-fea3aee11e5e", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c27-a3e8-7fcb-8f43-190b828f95d2
if-instance-version-match: 4
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |d12b6e238f75daf83dcba87944f75365.11d2086a10357875.
traceparent: 00-d12b6e238f75daf83dcba87944f75365-11d2086a10357875-01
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
    "events": []
  }
}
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
        "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6QHe-uT_FwESIrp8w",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
        },
        "size": 157,
        "blobVersionId": "AaJsJ6QHe-uT_FwESIrp8w",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:46.95103Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:46.95103Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:46.9143828Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:46.958612Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 751: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+76 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6322e2a6547e795419670d9ebfd4e377.edfbc4f803fc6b84.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-edfbc4f803fc6b84-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "10b7d229-4ee0-41e2-a824-bcd0de231282",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a3e8-78d3-81f3-4f315d957e0b",
      "status": "Completed",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:46.920484+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:46.984085+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:46.922174+00:00"
}
```


### seq 752: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=10b7d229-4ee0-41e2-a824-bcd0de231282

+77 ms, took 2.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |6322e2a6547e795419670d9ebfd4e377.db235cfff4bb2e5b.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-db235cfff4bb2e5b-01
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
      "idempotencyKey": "process-next-operation-10b7d2294ee041e2a824bcd0de231282-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "10b7d2294ee041e2a824bcd0de231282"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:46.920484+00:00",
      "updatedAt": "2026-12-12T21:27:46.961541+00:00",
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


### seq 753: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+80 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |6322e2a6547e795419670d9ebfd4e377.85909dda0cff955e.
traceparent: 00-6322e2a6547e795419670d9ebfd4e377-85909dda0cff955e-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
      "blobStoragePath": "ttd/dotnet-process-app/10b7d229-4ee0-41e2-a824-bcd0de231282/data-elements/AaJsJ6QHe-uT_FwESIrp8w",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828"
      },
      "size": 157,
      "blobVersionId": "AaJsJ6QHe-uT_FwESIrp8w",
      "locked": false,
      "isRead": false,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:46.95103Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:46.95103Z",
      "lastChangedBy": "991825827"
    }
  ],
  "created": "2026-12-12T21:27:46.9143828Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:46.958612Z",
  "lastChangedBy": "991825827"
}
```

