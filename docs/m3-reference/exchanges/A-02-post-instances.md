# A-02 POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb

Run A, step `A-01-login-testuser`, proxy seq 527, started 22:27:04.423, took 77 ms, status **201**, auth: user cookie.

## Request

`POST /ttd/dotnet-process-app/instances?instanceOwnerPartyId=530001&language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
content-length: 0
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
origin: http://local.altinn.cloud:8000
traceparent: 00-ad38e379c6e610871f8893d154622398-fe6c7a038511414a-01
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
date: Sat, 12 Dec 2026 21:27:04 GMT
location: https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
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
    "readStatus": 2,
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
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJv4SdvaWwySo00NL8Q",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
      },
      "size": 157,
      "contentHash": null,
      "blobVersionId": "AaJsJv4SdvaWwySo00NL8Q",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:04.466502Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:04.466502Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:04.474094Z",
  "lastChangedBy": "991825827"
}
```


## Calls while handling it (23)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 528 | 2 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 529 | 3 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 530 | 4 | 1 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |
| 531 | 5 | 4 | App -> Storage | POST | `/storage/api/v1/instances?appId=ttd/dotnet-process-app` | user JWT | 201 |
| 532 | 10 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 533 | 13 | 4 | App -> Engine | POST | `/api/v1/ttd%2Fdotnet-process-app/workflows` | none | 201 |
| 534 | 18 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 535 | 20 | 7 | Engine -> App | POST | `**AcquireProcessingStatus**` | callback JWT | 200 |
| 536 | 21 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 537 | 22 | 4 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 538 | 28 | 6 | Engine -> App | POST | `**CommitProcessState**` | callback JWT | 200 |
| 539 | 29 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 540 | 31 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 541 | 36 | 1 | Engine -> App | POST | `**CleanupGeneratedFromTask**` | callback JWT | 200 |
| 542 | 38 | 7 | Engine -> App | POST | `**CommonTaskInitialization**` | callback JWT | 200 |
| 543 | 40 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 544 | 42 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 545 | 47 | 6 | Engine -> App | POST | `**ReleaseProcessingStatus**` | callback JWT | 200 |
| 546 | 48 | 1 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Localtest token | GET | `/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=...` | none | 200 |
| 547 | 49 | 3 | &nbsp;&nbsp;&nbsp;&nbsp;App -> Storage | POST | `/storage/api/v1/instances/{p}/{g}/mutations` | org token | 200 |
| 548 | 71 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |
| 549 | 73 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey={g}` | none | 200 |
| 550 | 75 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 528: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+2 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |ad38e379c6e610871f8893d154622398.2c96964eb02a5155.
traceparent: 00-ad38e379c6e610871f8893d154622398-2c96964eb02a5155-01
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


### seq 529: App -> PDP: POST /authorization/api/v1/decision

+3 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2255
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ad38e379c6e610871f8893d154622398.71f2ab8b7bff3e6a.
traceparent: 00-ad38e379c6e610871f8893d154622398-71f2ab8b7bff3e6a-01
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
            "value": "b5a9034e-6c73-47a4-9430-237e357b1d64",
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


### seq 530: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+4 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ad38e379c6e610871f8893d154622398.ff2d0e06dd121edb.
traceparent: 00-ad38e379c6e610871f8893d154622398-ff2d0e06dd121edb-01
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


### seq 531: App -> Storage: POST /storage/api/v1/instances?appId=ttd/dotnet-process-app

+5 ms, took 3.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 422
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ad38e379c6e610871f8893d154622398.7bcc80c57d318bad.
traceparent: 00-ad38e379c6e610871f8893d154622398-7bcc80c57d318bad-01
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
    "started": "2026-12-12T21:27:04.426863Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:04.4279559Z",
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
location: https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73
```

```json
{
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
    "started": "2026-12-12T21:27:04.426863Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:04.4279559Z",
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
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:04.430631Z",
  "lastChangedBy": "30001"
}
```


### seq 532: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+10 ms, took 2.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ad38e379c6e610871f8893d154622398.87cf0a4910740507.
traceparent: 00-ad38e379c6e610871f8893d154622398-87cf0a4910740507-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
    "started": "2026-12-12T21:27:04.426863Z",
    "startEvent": "StartEvent_1",
    "currentTask": {
      "flow": 2,
      "started": "2026-12-12T21:27:04.4279559Z",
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
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:04.430631Z",
  "lastChangedBy": "30001"
}
```


### seq 533: App -> Engine: POST /api/v1/ttd%2Fdotnet-process-app/workflows

+13 ms, took 4.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: process-next-operation-36d311dce87e40bfbe5d04977d3edb73-1
request-id: |ad38e379c6e610871f8893d154622398.fa1a6dff83869d66.
traceparent: 00-ad38e379c6e610871f8893d154622398-fa1a6dff83869d66-01
```

Request body:
(JSON strings decoded in place for reading: each step's `payload`, and the workflow `state`, the signed state the first time; on the wire they are JSON strings)
```json
{
  "labels": {
    "processNextTargetTask": "Task_1",
    "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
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
    "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
    "callbackToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjMyNDcyMTQ0MDAwLCJpYXQiOjE3OTcxMTA4MjQsImp0aSI6IjM2ZDMxMWRjLWU4N2UtNDBiZi1iZTVkLTA0OTc3ZDNlZGI3MyIsInNlY3JldF9pZCI6ImxvY2FsLWRldiIsImFjdG9yX3NoYTI1NiI6Imo0Vm5rVkduclB3Z0JQRjAtYTRlN2gyOEhvOFZuMW1wT2VIbDZPZWRVZmsiLCJjb21tYW5kcyI6WyJBY3F1aXJlUHJvY2Vzc2luZ1N0YXR1cyIsIkNsZWFudXBHZW5lcmF0ZWRGcm9tVGFzayIsIkNvbW1pdFByb2Nlc3NTdGF0ZSIsIkNvbW1vblRhc2tJbml0aWFsaXphdGlvbiIsIlJlbGVhc2VQcm9jZXNzaW5nU3RhdHVzIl0sIm5iZiI6MTc5NzExMDgyNH0.<sig>"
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
                    "started": "2026-12-12T21:27:04.426863Z",
                    "startEvent": "StartEvent_1",
                    "currentTask": {
                      "flow": 2,
                      "started": "2026-12-12T21:27:04.4279559Z",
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
                      "created": "2026-12-12T21:27:04.426863Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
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
                      "created": "2026-12-12T21:27:04.4279559Z",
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
                        "started": "2026-12-12T21:27:04.426863Z",
                        "startEvent": "StartEvent_1",
                        "currentTask": {
                          "flow": 2,
                          "started": "2026-12-12T21:27:04.4279559Z",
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
      "state": {
        "payload": {
          "instance": {
            "Id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
            "InstanceOwner": {
              "PartyId": "530001",
              "PersonNumber": "01019050188",
              "OrganisationNumber": null,
              "Username": null,
              "ExternalIdentifier": null
            },
            "AppId": "ttd/dotnet-process-app",
            "Org": "ttd",
            "SelfLinks": {
              "Apps": null,
              "Platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
            },
            "DueBefore": null,
            "VisibleAfter": "2026-12-12T21:27:04.4306314Z",
            "Process": {
              "Started": "2026-12-12T21:27:04.426863Z",
              "StartEvent": "StartEvent_1",
              "CurrentTask": {
                "Flow": 2,
                "Started": "2026-12-12T21:27:04.4279559Z",
                "ElementId": "Task_1",
                "Name": "Utfylling",
                "AltinnTaskType": "data",
                "Ended": null,
                "Validated": null,
                "FlowType": "CompleteCurrentMoveToNext"
              },
              "Ended": null,
              "EndEvent": null
            },
            "Status": {
              "IsArchived": false,
              "Archived": null,
              "IsSoftDeleted": false,
              "SoftDeleted": null,
              "IsHardDeleted": false,
              "HardDeleted": null,
              "ReadStatus": 1,
              "Substatus": null
            },
            "CompleteConfirmations": null,
            "Data": [],
            "PresentationTexts": null,
            "DataValues": null,
            "Created": "2026-12-12T21:27:04.4306314Z",
            "CreatedBy": "30001",
            "LastChanged": "2026-12-12T21:27:04.430631Z",
            "LastChangedBy": "30001"
          },
          "instanceVersion": 1,
          "processStateVersion": 1,
          "formData": [],
          "mailboxes": null
        },
        "signature": "<hmac, 44 chars base64>",
        "secretId": "local-dev"
      },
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
      "databaseId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
      "namespace": "ttd/dotnet-process-app"
    }
  ]
}
```


### seq 534: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+18 ms, took 1.7 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |ad38e379c6e610871f8893d154622398.a95702383e3b0cfe.
traceparent: 00-ad38e379c6e610871f8893d154622398-a95702383e3b0cfe-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "36d311dc-e87e-40bf-be5d-04977d3edb73",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
      "status": "Processing",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "stepsCompleted": 0,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:04.437494+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:04.4426772+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:04.439336+00:00"
}
```


### seq 535: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/AcquireProcessingStatus

+20 ms, took 6.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110824, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110824}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-75a3-9670-9e6fc30c6240
namespace: ttd/dotnet-process-app
operation-id: AcquireProcessingStatus
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-313ec7b33fb3bebe-01
workflow-id: 01a26c26-fdf5-700f-a9ef-6417dc27cf3b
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
  "workflowId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
  "mailbox": null,
  "stepId": "01a26c26-fdf5-75a3-9670-9e6fc30c6240",
  "executionReferenceTime": "2026-12-12T21:27:04.437494+00:00",
  "state": "<signed state, decoded below>",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:44.4426454+00:00",
  "deferCount": 0,
  "firstDeferredAt": null,
  "waitDeadline": null,
  "isFinalWaitCheck": false,
  "earlierAttemptUnsettled": false
}
```

`state` (request) decoded once in full (on the wire it is a JSON string holding `{"payload": "<JSON string>", "signature": "<base64 HMAC>", "secretId": "local-dev"}`; later files only summarise it):

```json
{
  "payload": {
    "instance": {
      "Id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
      "InstanceOwner": {
        "PartyId": "530001",
        "PersonNumber": "01019050188",
        "OrganisationNumber": null,
        "Username": null,
        "ExternalIdentifier": null
      },
      "AppId": "ttd/dotnet-process-app",
      "Org": "ttd",
      "SelfLinks": {
        "Apps": null,
        "Platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
      },
      "DueBefore": null,
      "VisibleAfter": "2026-12-12T21:27:04.4306314Z",
      "Process": {
        "Started": "2026-12-12T21:27:04.426863Z",
        "StartEvent": "StartEvent_1",
        "CurrentTask": {
          "Flow": 2,
          "Started": "2026-12-12T21:27:04.4279559Z",
          "ElementId": "Task_1",
          "Name": "Utfylling",
          "AltinnTaskType": "data",
          "Ended": null,
          "Validated": null,
          "FlowType": "CompleteCurrentMoveToNext"
        },
        "Ended": null,
        "EndEvent": null
      },
      "Status": {
        "IsArchived": false,
        "Archived": null,
        "IsSoftDeleted": false,
        "SoftDeleted": null,
        "IsHardDeleted": false,
        "HardDeleted": null,
        "ReadStatus": 1,
        "Substatus": null
      },
      "CompleteConfirmations": null,
      "Data": [],
      "PresentationTexts": null,
      "DataValues": null,
      "Created": "2026-12-12T21:27:04.4306314Z",
      "CreatedBy": "30001",
      "LastChanged": "2026-12-12T21:27:04.430631Z",
      "LastChangedBy": "30001"
    },
    "instanceVersion": 1,
    "processStateVersion": 1,
    "formData": [],
    "mailboxes": null
  },
  "signature": "<hmac, 44 chars base64>",
  "secretId": "local-dev"
}
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "defer": null
}
```


### seq 536: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+21 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.43128ea2f54101a1.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-43128ea2f54101a1-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiI0NmMzMDRjMTVlYmNhNmI0NWMwYTg0NGEyY2QyNjc2MiIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMzg0ZGQ4OTMtZmY3My00MmVjLWJjNTQtYmQ1N2ZiMGU5ZGJlIiwibmJmIjoxNzk3MTEwODI0LCJleHAiOjE3OTcxMTI2MjQsImlhdCI6MTc5NzExMDgyNH0.<sig>
```


### seq 537: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+22 ms, took 3.8 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "46c304c15ebca6b45c0a844a2cd26762", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "384dd893-ff73-42ec-bc54-bd57fb0e9dbe", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 495
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-75a3-9670-9e6fc30c6240
if-instance-version-match: 1
if-process-state-version-match: 1
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.940768a089162a6c.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-940768a089162a6c-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.4279559Z",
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
      "status": "processing",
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
    "data": [],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:04.447453Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 538: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommitProcessState

+28 ms, took 6.2 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110824, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110824}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-79cb-a42b-b935f1d2d008
namespace: ttd/dotnet-process-app
operation-id: CommitProcessState
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-697d4b371d20e92c-01
workflow-id: 01a26c26-fdf5-700f-a9ef-6417dc27cf3b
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
  "workflowId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
  "mailbox": null,
  "stepId": "01a26c26-fdf5-79cb-a42b-b935f1d2d008",
  "executionReferenceTime": "2026-12-12T21:27:04.437494+00:00",
  "state": "<signed state, 2026 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=2, processStateVersion=2, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:44.4513295+00:00",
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.4279559Z",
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
        "created": "2026-12-12T21:27:04.426863Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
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
        "created": "2026-12-12T21:27:04.4279559Z",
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
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:04.4279559Z",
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


### seq 539: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+29 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.f972e10a7a5ecac8.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-f972e10a7a5ecac8-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiIzNmFlZDM2YWRiYTEwYWIyYmJjOTdjYTkxMGViYTBkNyIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiMmQ0MTdiZDgtY2I0OS00YTQ0LWE5ZmEtNTM5NDU4YTA2OTAwIiwibmJmIjoxNzk3MTEwODI0LCJleHAiOjE3OTcxMTI2MjQsImlhdCI6MTc5NzExMDgyNH0.<sig>
```


### seq 540: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+31 ms, took 3.1 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "36aed36adba10ab2bbc97ca910eba0d7", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "2d417bd8-cb49-4a44-a9fa-539458a06900", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 1314
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-79cb-a42b-b935f1d2d008
if-instance-version-match: 2
if-process-state-version-match: 2
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.d1758f9f4e3ee4ea.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-d1758f9f4e3ee4ea-01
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
      "started": "2026-12-12T21:27:04.426863Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-12T21:27:04.4279559Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "flowType": "CompleteCurrentMoveToNext"
      }
    },
    "events": [
      {
        "created": "2026-12-12T21:27:04.426863Z",
        "eventType": "process_StartEvent",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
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
        "created": "2026-12-12T21:27:04.4279559Z",
        "eventType": "process_StartTask",
        "instanceOwnerPartyId": "530001",
        "user": {
          "userId": 30001,
          "authenticationLevel": 3,
          "nationalIdentityNumber": "01019050188"
        },
        "processInfo": {
          "started": "2026-12-12T21:27:04.426863Z",
          "startEvent": "StartEvent_1",
          "currentTask": {
            "flow": 2,
            "started": "2026-12-12T21:27:04.4279559Z",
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
      "status": "processing",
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
    "data": [],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:04.455663Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 541: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CleanupGeneratedFromTask

+36 ms, took 0.7 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110824, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110824}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-7afc-803c-104488d11b7b
namespace: ttd/dotnet-process-app
operation-id: CleanupGeneratedFromTask
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-3abc5d23bc9dbc53-01
workflow-id: 01a26c26-fdf5-700f-a9ef-6417dc27cf3b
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
  "workflowId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
  "mailbox": null,
  "stepId": "01a26c26-fdf5-7afc-803c-104488d11b7b",
  "executionReferenceTime": "2026-12-12T21:27:04.437494+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:44.4590861+00:00",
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


### seq 542: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/CommonTaskInitialization

+38 ms, took 7.5 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110824, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110824}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-7c31-9fc8-39a22664bb18
namespace: ttd/dotnet-process-app
operation-id: CommonTaskInitialization
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-4b5fa4a0c589cfe9-01
workflow-id: 01a26c26-fdf5-700f-a9ef-6417dc27cf3b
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
  "workflowId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
  "mailbox": null,
  "stepId": "01a26c26-fdf5-7c31-9fc8-39a22664bb18",
  "executionReferenceTime": "2026-12-12T21:27:04.437494+00:00",
  "state": "<signed state, 2031 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=3, processStateVersion=3, formData=0 element(s), Data=0 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:44.4611657+00:00",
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


### seq 543: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+40 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.7adabc8394f2b84d.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-7adabc8394f2b84d-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJmMTgxMzY2ZTE0NGZiMDY0ZTE0ZTZmNzM2ZWQxZTAwZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiZjM5OTM2MTQtMzkzYS00NDU2LTgxYmMtOWExOThjMDA2OGYzIiwibmJmIjoxNzk3MTEwODI0LCJleHAiOjE3OTcxMTI2MjQsImlhdCI6MTc5NzExMDgyNH0.<sig>
```


### seq 544: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+42 ms, took 3.5 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "f181366e144fb064e14e6f736ed1e00d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "f3993614-393a-4456-81bc-9a198c0068f3", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 874
content-type: multipart/form-data; boundary="f9d9f4c5-1ab9-4d1f-a611-85ce170ec3d8"
idempotency-key: 01a26c26-fdf5-7c31-9fc8-39a22664bb18
if-instance-version-match: 3
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.48fbac26be9ff4ec.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-48fbac26be9ff4ec-01
```

Request body:
```
--f9d9f4c5-1ab9-4d1f-a611-85ce170ec3d8
Content-Type: application/json; charset=utf-8
Content-Disposition: form-data; name=mutation

{"expectedProcessStatus":"processing","createDataElements":[{"dataType":"skjema","contentPartName":"create-0","contentType":"application/json","filename":null,"refs":null,"generatedFromTask":null,"metadata":null,"userDefinedMetadata":null,"tags":null}],"updateDataElements":[],"deleteDataElements":[],"deleteInstance":null,"dataValues":{},"presentationTexts":{},"addCompleteConfirmation":false,"processState":null}
--f9d9f4c5-1ab9-4d1f-a611-85ce170ec3d8
Content-Type: application/json
Content-Disposition: form-data; name=create-0

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"fulltNavn":null,"initialer":"","eier":null,"antallTotalt":null,"varer":null}
--f9d9f4c5-1ab9-4d1f-a611-85ce170ec3d8--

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
      "status": "processing",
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
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJv4SdvaWwySo00NL8Q",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 157,
        "blobVersionId": "AaJsJv4SdvaWwySo00NL8Q",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:04.466502Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:04.466502Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [
    "2c8eaf96-1cac-499f-80a4-42bbba315ed4"
  ],
  "replayed": false
}
```


### seq 545: Engine -> App callback: POST /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/workflow-engine-callbacks/ReleaseProcessingStatus

+47 ms, took 5.8 ms, target `http://127.0.0.1:5006`, auth: callback JWT

Request headers:
```
authorization: Bearer <JWT header.payload.<sig>> claims {"exp": 32472144000, "iat": 1797110824, "jti": "36d311dc-e87e-40bf-be5d-04977d3edb73", "secret_id": "local-dev", "actor_sha256": "j4VnkVGnrPwgBPF0-a4e7h28Ho8Vn1mpOeHl6OedUfk", "commands": ["AcquireProcessingStatus", "CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskInitialization", "ReleaseProcessingStatus"], "nbf": 1797110824}
collection-key: 36d311dc-e87e-40bf-be5d-04977d3edb73
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-74e7-93f2-6543307f1fdf
namespace: ttd/dotnet-process-app
operation-id: ReleaseProcessingStatus
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-30fbd1dec61d0ca5-01
workflow-id: 01a26c26-fdf5-700f-a9ef-6417dc27cf3b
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
  "workflowId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
  "mailbox": null,
  "stepId": "01a26c26-fdf5-74e7-93f2-6543307f1fdf",
  "executionReferenceTime": "2026-12-12T21:27:04.437494+00:00",
  "state": "<signed state, 3628 chars: payload keys ['formData', 'instance', 'instanceVersion', 'mailboxes', 'processStateVersion'], instance.Process.Status=processing, CurrentTask=Task_1, Ended=None, instanceVersion=4, processStateVersion=3, formData=1 element(s), Data=1 element(s); signature <hmac>, secretId local-dev> (structure in A-02-post-instances.md)",
  "retryCount": 0,
  "executionDeadline": "2026-12-12T21:28:44.4699884+00:00",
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


### seq 546: App -> Localtest token: GET /Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write

+48 ms, took 1.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.c4d7073b3e235b69.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-c4d7073b3e235b69-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzY29wZSI6ImFsdGlubjpzZXJ2aWNlb3duZXIgYWx0aW5uOnNlcnZpY2Vvd25lci9pbnN0YW5jZXMucmVhZCBhbHRpbm46c2VydmljZW93bmVyL2luc3RhbmNlcy53cml0ZSIsImNsaWVudF9pZCI6ImxvY2FsdGVzdCIsInRva2VuX3R5cGUiOiJCZWFyZXIiLCJqdGkiOiJlMWE0NmM1YzUxY2U5Y2NjMjBhNTg3MzlhNDg0MjA0ZCIsImNvbnN1bWVyIjp7ImF1dGhvcml0eSI6ImlzbzY1MjMtYWN0b3JpZC11cGlzIiwiSUQiOiIwMTkyOjk5MTgyNTgyNyJ9LCJ1cm46YWx0aW5uOm9yZ051bWJlciI6Ijk5MTgyNTgyNyIsInVybjphbHRpbm46YXV0aGVudGljYXRlbWV0aG9kIjoibWFza2lucG9ydGVuIiwidXJuOmFsdGlubjphdXRobGV2ZWwiOjMsInVybjphbHRpbm46b3JnIjoidHRkIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwic2lkIjoiOGRlYTE2NmMtZjMyOS00YzMzLWFmYTctYmVjNjdjMGYyODlkIiwibmJmIjoxNzk3MTEwODI0LCJleHAiOjE3OTcxMTI2MjQsImlhdCI6MTc5NzExMDgyNH0.<sig>
```


### seq 547: App -> Storage: POST /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/mutations

+49 ms, took 2.9 ms, target `http://local.altinn.cloud:8000`, auth: org token

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write", "client_id": "localtest", "token_type": "Bearer", "jti": "e1a46c5c51ce9ccc20a58739a484204d", "consumer": {"authority": "iso6523-actorid-upis", "ID": "0192:991825827"}, "urn:altinn:orgNumber": "991825827", "urn:altinn:authenticatemethod": "maskinporten", "urn:altinn:authlevel": 3, "urn:altinn:org": "ttd", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "sid": "8dea166c-f329-4c33-afa7-bec67c0f289d", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 494
content-type: application/json; charset=utf-8
idempotency-key: 01a26c26-fdf5-74e7-93f2-6543307f1fdf
if-instance-version-match: 4
if-process-state-version-match: 3
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f4ed4c6878cecacd86a2bcce234c3fa1.a4bc66786d171503.
traceparent: 00-f4ed4c6878cecacd86a2bcce234c3fa1-a4bc66786d171503-01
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
    "events": []
  }
}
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
      "readStatus": "UpdatedSinceLastReview"
    },
    "data": [
      {
        "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
        "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
        "dataType": "skjema",
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJv4SdvaWwySo00NL8Q",
        "selfLinks": {
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
        },
        "size": 157,
        "blobVersionId": "AaJsJv4SdvaWwySo00NL8Q",
        "locked": false,
        "isRead": false,
        "tags": [],
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-12T21:27:04.466502Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-12T21:27:04.466502Z",
        "lastChangedBy": "991825827"
      }
    ],
    "created": "2026-12-12T21:27:04.4306314Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-12T21:27:04.474094Z",
    "lastChangedBy": "991825827"
  },
  "createdDataElementIds": [],
  "replayed": false
}
```


### seq 548: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+71 ms, took 2.2 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |ad38e379c6e610871f8893d154622398.7c62f42da7133b7d.
traceparent: 00-ad38e379c6e610871f8893d154622398-7c62f42da7133b7d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "36d311dc-e87e-40bf-be5d-04977d3edb73",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c26-fdf5-700f-a9ef-6417dc27cf3b",
      "status": "Completed",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:04.437494+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:04.4959583+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:04.439336+00:00"
}
```


### seq 549: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/workflows?collectionKey=36d311dc-e87e-40bf-be5d-04977d3edb73

+73 ms, took 2.0 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |ad38e379c6e610871f8893d154622398.dcf9a3d4e5b7cbb2.
traceparent: 00-ad38e379c6e610871f8893d154622398-dcf9a3d4e5b7cbb2-01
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
      "idempotencyKey": "process-next-operation-36d311dce87e40bfbe5d04977d3edb73-1",
      "labels": {
        "processNextTargetTask": "Task_1",
        "processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73"
      },
      "dependencies": null,
      "createdAt": "2026-12-12T21:27:04.437494+00:00",
      "updatedAt": "2026-12-12T21:27:04.477375+00:00",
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


### seq 550: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+75 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |ad38e379c6e610871f8893d154622398.5ce3b04f41dccac9.
traceparent: 00-ad38e379c6e610871f8893d154622398-5ce3b04f41dccac9-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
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
    "readStatus": "UpdatedSinceLastReview"
  },
  "data": [
    {
      "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
      "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
      "dataType": "skjema",
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJv4SdvaWwySo00NL8Q",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
      },
      "size": 157,
      "blobVersionId": "AaJsJv4SdvaWwySo00NL8Q",
      "locked": false,
      "isRead": false,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:04.466502Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:04.466502Z",
      "lastChangedBy": "991825827"
    }
  ],
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:04.474094Z",
  "lastChangedBy": "991825827"
}
```

