# C-02 GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process

Run C, step `C-02-get-process`, proxy seq 755, started 22:27:47.004, took 10 ms, status **200**, auth: user JWT.

## Request

`GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
traceparent: 00-994ce917c94563da21916010a0bfaeeb-8d615251b095666d-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

(empty)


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
    "started": "2026-12-12T21:27:46.912651Z",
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
  "started": "2026-12-12T21:27:46.909399Z",
  "startEvent": "StartEvent_1",
  "ended": null,
  "endEvent": null
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 756 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 757 | 5 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 758 | 7 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 759 | 7 | 2 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 756: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |994ce917c94563da21916010a0bfaeeb.45c941dd8a22e81b.
traceparent: 00-994ce917c94563da21916010a0bfaeeb-45c941dd8a22e81b-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 757: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+5 ms, took 1.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |994ce917c94563da21916010a0bfaeeb.f5f623644555bad5.
traceparent: 00-994ce917c94563da21916010a0bfaeeb-f5f623644555bad5-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1578 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 758: App -> PDP: POST /authorization/api/v1/decision

+7 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2800
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |994ce917c94563da21916010a0bfaeeb.3467a1b5febff32f.
traceparent: 00-994ce917c94563da21916010a0bfaeeb-3467a1b5febff32f-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2800 bytes, JSON, same kind shown in full in C-01-create.md)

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
              "value": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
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
              "value": "530001/10b7d229-4ee0-41e2-a824-bcd0de231282",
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


### seq 759: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/10b7d229-4ee0-41e2-a824-bcd0de231282

+7 ms, took 1.8 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |994ce917c94563da21916010a0bfaeeb.27c1885202f445d7.
traceparent: 00-994ce917c94563da21916010a0bfaeeb-27c1885202f445d7-01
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
  "currentTime": "2026-12-12T21:27:47.0131598+00:00",
  "createdAt": "2026-12-12T21:27:46.922174+00:00",
  "updatedAt": "2026-12-12T21:27:46.922174+00:00"
}
```

