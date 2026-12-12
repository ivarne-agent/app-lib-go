# B-02 POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb

Run B, step `B-01-login-testuser`, proxy seq 271, started 22:26:25.125, took 200 ms, status **201**, auth: user cookie.

## Request

`POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 0
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
origin: http://local.altinn.cloud:8000
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-54d95e5c99e0d92f-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
x-xsrf-token: <redacted>
```

(empty)


## Response: 201

```
cache-control: no-store,no-cache
content-type: application/json; charset=utf-8
date: Sat, 12 Dec 2026 21:26:25 GMT
location: https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b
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
    "readStatus": 2,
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


## Calls while handling it (24)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 272 | 2 | 1 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 273 | 4 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 274 | 6 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 275 | 7 | 10 | App -> Storage | POST | `/storage/api/v1/instances?appId=ttd/dotnet-process-app` | user JWT | 201 |
| 276 | 19 | 6 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 277 | 28 | 30 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 278 | 59 | 4 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 279 | 63 | 13 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 280 | 65 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 281 | 67 | 8 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 282 | 79 | 9 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 283 | 80 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 284 | 82 | 5 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 285 | 90 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 286 | 93 | 16 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 287 | 96 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 288 | 98 | 10 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 289 | 108 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 290 | 116 | 23 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 291 | 119 | 2 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 292 | 121 | 15 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 293 | 167 | 16 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 294 | 183 | 6 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 295 | 196 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 272: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+2 ms, took 0.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |5fde1b6275cabb70ee68656bb01e54ba.4679e1d8d0ffd31c.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-4679e1d8d0ffd31c-01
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


### seq 273: App -> PDP: POST /authorization/api/v1/decision

+4 ms, took 0.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2255
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |5fde1b6275cabb70ee68656bb01e54ba.bc2e67b84e504ab6.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-bc2e67b84e504ab6-01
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
            "value": "e694d3af-27b2-48d1-9593-5465748b31bc",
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


### seq 274: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+6 ms, took 0.9 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |5fde1b6275cabb70ee68656bb01e54ba.47f10e2ca4837374.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-47f10e2ca4837374-01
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


### seq 275: App -> Storage: POST /storage/api/v1/instances?appId=ttd/dotnet-process-app

+7 ms, took 10.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
content-length: 423
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |5fde1b6275cabb70ee68656bb01e54ba.50ee4f2549741480.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-50ee4f2549741480-01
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
    "started": "2026-12-12T21:26:25.1310288Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:26:25.1327289Z",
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
location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b
```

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
    "started": "2026-12-12T21:26:25.1310288Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:26:25.1327289Z",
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
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:25.138174Z",
  "lastChangedBy": "30001"
}
```


### seq 276: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+19 ms, took 6.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |5fde1b6275cabb70ee68656bb01e54ba.ad5a4a9b39426dfd.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-ad5a4a9b39426dfd-01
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
    "started": "2026-12-12T21:26:25.1310288Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:26:25.1327289Z",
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
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:25.138174Z",
  "lastChangedBy": "30001"
}
```


### seq 277: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+28 ms, took 30.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-52ed00fab7274a8987d0bd145e51113b-1
request-id: |5fde1b6275cabb70ee68656bb01e54ba.233c82d6f6e1fc2a.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-233c82d6f6e1fc2a-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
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
    "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA3ODUsImp0aSI6IjUyZWQwMGZhLWI3MjctNGE4OS04N2QwLWJkMTQ1ZTUxMTEzYiIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyIsIkNsZWFudXBHZW5lcmF0ZWRGcm9tVGFzayIsIkNvbW1pdFByb2Nlc3NTdGF0ZSIsIkNvbW1vblRhc2tJbml0aWFsaXphdGlvbiIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDc4NX0.<sig>"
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
                    "started": "2026-12-12T21:26:25.1310288Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:26:25.1327289Z",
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
                      "created": "2026-12-12T21:26:25.1310288Z",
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
                        "started": "2026-12-12T21:26:25.1310288Z",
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
                      "created": "2026-12-12T21:26:25.1327289Z",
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
                        "started": "2026-12-12T21:26:25.1310288Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:26:25.1327289Z",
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
      "databaseId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 278: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+59 ms, took 4.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |5fde1b6275cabb70ee68656bb01e54ba.24a3920e88bec083.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-24a3920e88bec083-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 0,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:25.16985+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:25.1887856+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:25.18058+00:00"
}
```


### seq 279: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/AcquireProcessingStatus

+63 ms, took 12.9 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110785, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110785}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7857-82ae-cce37ab1f614
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-e706b2c0c567f2b3-01
workflow-id: 01a26c26-6493-76d5-aafe-1ed8871f2591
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
  "workflowId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
  "mailbox": null,
  "stepId": "01a26c26-6493-7857-82ae-cce37ab1f614",
  "executionReferenceTime": "2026-12-12T21:26:25.16985+00:00",
  "state": "<signed state, 1992 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=None, CurrentTask=Task_1, Ended=None, instanceVersion=1, processStateVersion=1, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:05.1879123+00:00",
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


### seq 280: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+65 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |abbd61e56c6c136276ddf3926576e5a8.0cf1afb607d08076.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-0cf1afb607d08076-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJlYTYyOGYwOGJmOTEwZWZmNWE0OWRiMzgwN2VkYWQ0ZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiODQ1NTM5ZDEtMjMyZi00NzU4LWI1NDQtYzUzYTU5NjIzNDExIiwibmJmIjoxNzk3MTEwNzg1LCJleHAiOjE3OTcxMTI1ODUsImlhdCI6MTc5NzExMDc4NX0.<sig>
```


### seq 281: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+67 ms, took 8.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "ea628f08bf910eff5a49db3807edad4d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "845539d1-232f-4758-b544-c53a59623411", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 496
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7857-82ae-cce37ab1f614
if-instance-version-match: 1
if-process-state-version-match: 1
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |abbd61e56c6c136276ddf3926576e5a8.f9592b54cfe43cf5.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-f9592b54cfe43cf5-01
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
      "started": "2026-12-12T21:26:25.1310288Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:26:25.1327289Z",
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
      "status": "processing",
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
    "data": [],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:25.195718Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 282: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommitProcessState

+79 ms, took 9.4 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110785, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110785}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7a7a-8db9-4b8a925e3320
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-35d541eb4ad56d17-01
workflow-id: 01a26c26-6493-76d5-aafe-1ed8871f2591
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
  "workflowId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
  "mailbox": null,
  "stepId": "01a26c26-6493-7a7a-8db9-4b8a925e3320",
  "executionReferenceTime": "2026-12-12T21:26:25.16985+00:00",
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:05.203913+00:00",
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
      "started": "2026-12-12T21:26:25.1310288Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:26:25.1327289Z",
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
        "created": "2026-12-12T21:26:25.1310288Z",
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
          "started": "2026-12-12T21:26:25.1310288Z",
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
        "created": "2026-12-12T21:26:25.1327289Z",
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
          "started": "2026-12-12T21:26:25.1310288Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:26:25.1327289Z",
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
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 283: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+80 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |abbd61e56c6c136276ddf3926576e5a8.84819773cf6f7dc6.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-84819773cf6f7dc6-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI0ZGY5ODMwYzgxMTI0YmNiYmIzZWMwMzc0ZGJlNDU5MiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZTAxZmU5ZDUtMGUwNS00OThmLWFmNmYtMmJlMjIxNmFkNWU1IiwibmJmIjoxNzk3MTEwNzg1LCJleHAiOjE3OTcxMTI1ODUsImlhdCI6MTc5NzExMDc4NX0.<sig>
```


### seq 284: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+82 ms, took 5.2 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "4df9830c81124bcbbb3ec0374dbe4592", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "e01fe9d5-0e05-498f-af6f-2be2216ad5e5", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 1318
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7a7a-8db9-4b8a925e3320
if-instance-version-match: 2
if-process-state-version-match: 2
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |abbd61e56c6c136276ddf3926576e5a8.2980f70fcc5e9c5b.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-2980f70fcc5e9c5b-01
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
      "started": "2026-12-12T21:26:25.1310288Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:26:25.1327289Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "created": "2026-12-12T21:26:25.1310288Z",
        "eventType": "process_StartEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.1310288Z",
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
        "created": "2026-12-12T21:26:25.1327289Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:26:25.1310288Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:26:25.1327289Z",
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
      "status": "processing",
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
    "data": [],
    "created": "2026-12-12T21:26:25.1381742Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:26:25.210518Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 285: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CleanupGeneratedFromTask

+90 ms, took 1.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110785, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110785}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7cfe-8359-63eef5df0d5b
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-cdea24371263eb70-01
workflow-id: 01a26c26-6493-76d5-aafe-1ed8871f2591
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
  "workflowId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
  "mailbox": null,
  "stepId": "01a26c26-6493-7cfe-8359-63eef5df0d5b",
  "executionReferenceTime": "2026-12-12T21:26:25.16985+00:00",
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:05.2155287+00:00",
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
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 286: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/CommonTaskInitialization

+93 ms, took 16.0 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110785, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110785}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-7ea3-9748-799af3616318
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-599c2e541c725288-01
workflow-id: 01a26c26-6493-76d5-aafe-1ed8871f2591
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
  "workflowId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
  "mailbox": null,
  "stepId": "01a26c26-6493-7ea3-9748-799af3616318",
  "executionReferenceTime": "2026-12-12T21:26:25.16985+00:00",
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:05.2182298+00:00",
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
  "state": "<signed state, 3628 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 287: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+96 ms, took 1.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |abbd61e56c6c136276ddf3926576e5a8.9e2f02bd23bc8cf8.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-9e2f02bd23bc8cf8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzZTk4YTc5NmI5MjEyYzA0OWFiYmQyY2Q3NjVlMmQ1YSIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYzgzMTE4ZTItM2NkOS00Y2IxLTliNDctODZhZjc0MGJjZGVkIiwibmJmIjoxNzk3MTEwNzg1LCJleHAiOjE3OTcxMTI1ODUsImlhdCI6MTc5NzExMDc4NX0.<sig>
```


### seq 288: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+98 ms, took 9.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "3e98a796b9212c049abbd2cd765e2d5a", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "c83118e2-3cd9-4cb1-9b47-86af740bcded", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 874
content-type: multipart/form-data; boundary="c9a3855e-ba09-4866-8604-fe28fc44c327"
idempotency-key: 01a26c26-6493-7ea3-9748-799af3616318
if-instance-version-match: 3
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |abbd61e56c6c136276ddf3926576e5a8.de09945ca22b170e.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-de09945ca22b170e-01
```

Request body:
```
--c9a3855e-ba09-4866-8604-fe28fc44c327
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"skjema","contentPartName":"create-0","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--c9a3855e-ba09-4866-8604-fe28fc44c327
Content-Type: application/json
Content-Disposition: form-data; name=create-0

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"","eier":null,"antallTotalt":null,"varer":null}
--c9a3855e-ba09-4866-8604-fe28fc44c327--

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
      "status": "processing",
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
      "readStatus": "UpdatedSinceLastReview"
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
    "lastChanged": "2026-12-12T21:26:25.227069Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
  ],
  "replayed": false
}
```


### seq 289: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+108 ms, took 5.9 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |5fde1b6275cabb70ee68656bb01e54ba.fb03cefce4e528b6.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-fb03cefce4e528b6-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "52ed00fa-b727-4a89-87d0-bd145e51113b",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "stepsCompleted": 3,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:26:25.16985+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:26:25.2390426+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:25.18058+00:00"
}
```


### seq 290: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/workflow-engine-callbacks/ReleaseProcessingStatus

+116 ms, took 22.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110785, "jti": "52ed00fa-b727-4a89-87d0-bd145e51113b", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110785}
collection-key: 52ed00fa-b727-4a89-87d0-bd145e51113b
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-74fe-8be4-06a5db4e85f7
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-206577922fccb803-01
workflow-id: 01a26c26-6493-76d5-aafe-1ed8871f2591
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
  "workflowId": "01a26c26-6493-76d5-aafe-1ed8871f2591",
  "mailbox": null,
  "stepId": "01a26c26-6493-74fe-8be4-06a5db4e85f7",
  "executionReferenceTime": "2026-12-12T21:26:25.16985+00:00",
  "state": "<signed state, 3628 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:05.2395138+00:00",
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


### seq 291: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+119 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |abbd61e56c6c136276ddf3926576e5a8.a7b78f902a310257.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-a7b78f902a310257-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI5ZGY5OGQzMzQxNTEzYTgzYWY5OWNkNmUxZjdiOGIwZiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiYTJjNmE3ZDAtNWUxZC00NjEwLWFmNDMtYjI5OTdmYWNlMTZiIiwibmJmIjoxNzk3MTEwNzg1LCJleHAiOjE3OTcxMTI1ODUsImlhdCI6MTc5NzExMDc4NX0.<sig>
```


### seq 292: App -> Storage: POST /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/mutations

+121 ms, took 14.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "9df98d3341513a83af99cd6e1f7b8b0f", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "a2c6a7d0-5e1d-4610-af43-b2997face16b", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-6493-74fe-8be4-06a5db4e85f7
if-instance-version-match: 4
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |abbd61e56c6c136276ddf3926576e5a8.8b8038f6e010fc7e.
traceparent: 00-abbd61e56c6c136276ddf3926576e5a8-8b8038f6e010fc7e-01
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
    "events": []
  }
}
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
      "readStatus": "UpdatedSinceLastReview"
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
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 293: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/52ed00fa-b727-4a89-87d0-bd145e51113b

+167 ms, took 15.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |5fde1b6275cabb70ee68656bb01e54ba.8fade1cbb163b915.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-8fade1cbb163b915-01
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
  "currentTime": "2026-12-12T21:26:25.307059+00:00",
  "createdAt": "2026-12-12T21:26:25.18058+00:00",
  "updatedAt": "2026-12-12T21:26:25.18058+00:00"
}
```


### seq 294: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=52ed00fa-b727-4a89-87d0-bd145e51113b

+183 ms, took 6.1 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |5fde1b6275cabb70ee68656bb01e54ba.070de634104d7b05.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-070de634104d7b05-01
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
      "idempotencyKey": "process-next-operation-52ed00fab7274a8987d0bd145e51113b-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "52ed00fab7274a8987d0bd145e51113b"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:26:25.16985+00:00",
      "updatedAt": "2026-12-12T21:26:25.275592+00:00",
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


### seq 295: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+196 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |5fde1b6275cabb70ee68656bb01e54ba.d12690b643a5038f.
traceparent: 00-5fde1b6275cabb70ee68656bb01e54ba-d12690b643a5038f-01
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
    "readStatus": "UpdatedSinceLastReview"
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

