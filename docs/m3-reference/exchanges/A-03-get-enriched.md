# A-03 GET /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/enriched

Run A, step `A-01-login-testuser`, proxy seq 551, started 22:27:04.504, took 7 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/enriched` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-f600949c8535efcf-01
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
date: Sat, 12 Dec 2026 21:27:04 GMT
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
      "started": "2026-12-12T21:27:04.427955Z",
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
    "started": "2026-12-12T21:27:04.426863Z",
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


## Calls while handling it (6)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 552 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 553 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 554 | 3 | 2 | App -> Storage | PUT | `/storage/api/v1/instances/{p}/{g}/readstatus?status=read` | user JWT | 200 |
| 555 | 5 | 0 | App -> Register | POST | `/register/api/v1/parties/partylist?fetchSubUnits=true` | user JWT + platform access token | 200 |
| 556 | 5 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 557 | 5 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 552: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cae06c9144f45b32fd126f868f24e08e.4c6b3ea6b02d0d46.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-4c6b3ea6b02d0d46-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in A-02-post-instances.md)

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


### seq 553: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+1 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cae06c9144f45b32fd126f868f24e08e.bf56723f2a72e366.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-bf56723f2a72e366-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1580 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 554: App -> Storage: PUT /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/readstatus?status=read

+3 ms, took 1.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 0
content-type: text/plain; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cae06c9144f45b32fd126f868f24e08e.ab29b48e33026f6c.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-ab29b48e33026f6c-01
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
    "readStatus": "Read"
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


### seq 555: App -> Register: POST /register/api/v1/parties/partylist?fetchSubUnits=true

+5 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT + platform access token

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 8
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
platformaccesstoken: <JWT header.payload.<sig>> claims {"urn:altinn:app": "dotnet-process-app", "nbf": 1797110734, "exp": 1797111039, "iat": 1797110739, "iss": "ttd", "aud": "platform.altinn.no"}
request-id: |cae06c9144f45b32fd126f868f24e08e.d030a6bd4de31b8a.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-d030a6bd4de31b8a-01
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


### seq 556: App -> PDP: POST /authorization/api/v1/decision

+5 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2800
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cae06c9144f45b32fd126f868f24e08e.8a914fbfff8d9584.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-8a914fbfff8d9584-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2800 bytes, JSON, same kind shown in full in A-02-post-instances.md)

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
      "category": [
        {
          "categoryId": "urn:oasis:names:tc:xacml:3.0:attribute-category:action",
          "attribute": [
            {
              "attributeId": "urn:oasis:names:tc:xacml:1.0:action:action-id",
              "value": "read",
              "dataType": "http://www.w3.org/2001/XMLSchema#string",
              "includeInResult": true
            }
          ]
        },
        {
          "categoryId": "urn:oasis:names:tc:xacml:3.0:attribute-category:resource",
          "attribute": [
            {
              "attributeId": "urn:altinn:instance-id",
              "value": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
              "dataType": "http://www.w3.org/2001/XMLSchema#string",
              "includeInResult": true
            }
          ]
        }
      ]
    },
    {
      "decision": "Permit",
      "status": {
        "statusCode": {
          "value": "urn:oasis:names:tc:xacml:1.0:status:ok"
        }
      },
      "category": [
        {
          "categoryId": "urn:oasis:names:tc:xacml:3.0:attribute-category:action",
          "attribute": [
            {
              "attributeId": "urn:oasis:names:tc:xacml:1.0:action:action-id",
              "value": "write",
              "dataType": "http://www.w3.org/2001/XMLSchema#string",
              "includeInResult": true
            }
          ]
        },
        {
          "categoryId": "urn:oasis:names:tc:xacml:3.0:attribute-category:resource",
          "attribute": [
            {
              "attributeId": "urn:altinn:instance-id",
              "value": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
              "dataType": "http://www.w3.org/2001/XMLSchema#string",
              "includeInResult": true
            }
          ]
        }
      ]
    }
  ]
}
```


### seq 557: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/36d311dc-e87e-40bf-be5d-04977d3edb73

+5 ms, took 1.6 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |cae06c9144f45b32fd126f868f24e08e.0a54b985c8905073.
traceparent: 00-cae06c9144f45b32fd126f868f24e08e-0a54b985c8905073-01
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
  "currentTime": "2026-12-12T21:27:04.5114129+00:00",
  "createdAt": "2026-12-12T21:27:04.439336+00:00",
  "updatedAt": "2026-12-12T21:27:04.439336+00:00"
}
```

