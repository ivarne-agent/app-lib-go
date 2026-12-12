# C-15 GET /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process

Run C, step `C-23-get-process-task2`, proxy seq 894, started 22:27:47.451, took 5 ms, status **200**, auth: user JWT.

## Request

`GET /ttd/dotnet-process-app/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c/process` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
traceparent: 00-7f9eb9c29432247014a68639fbf7ece1-829f3e169be057a4-01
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
date: Sat, 12 Dec 2026 21:27:47 GMT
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
      "write": true,
      "confirm": true,
      "reject": true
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
      },
      {
        "id": "confirm",
        "authorized": true,
        "type": "ProcessAction"
      },
      {
        "id": "reject",
        "authorized": true,
        "type": "ProcessAction"
      }
    ],
    "read": true,
    "write": true,
    "elementType": "Task",
    "flow": 3,
    "started": "2026-12-12T21:27:47.380892Z",
    "elementId": "Task_2",
    "name": "Bekreftelse",
    "altinnTaskType": "confirmation",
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
  "started": "2026-12-12T21:27:47.273555Z",
  "startEvent": "StartEvent_1",
  "ended": null,
  "endEvent": null
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 895 | 0 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 896 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 897 | 3 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 898 | 3 | 1 | App -> Engine | GET | `/api/v1/ttd%2Fdotnet-process-app/collections/{g}` | none | 200 |

## Call details

### seq 895: App -> PDP: POST /authorization/api/v1/decision

+0 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7f9eb9c29432247014a68639fbf7ece1.22253c0b1317f889.
traceparent: 00-7f9eb9c29432247014a68639fbf7ece1-22253c0b1317f889-01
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


### seq 896: App -> Storage: GET /storage/api/v1/instances/530001/ab840711-bca5-4e30-94d1-e3fbc862a34c

+1 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7f9eb9c29432247014a68639fbf7ece1.b708dcaf18c5e16e.
traceparent: 00-7f9eb9c29432247014a68639fbf7ece1-b708dcaf18c5e16e-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1585 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 897: App -> PDP: POST /authorization/api/v1/decision

+3 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 3269
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |7f9eb9c29432247014a68639fbf7ece1.299fdf207cfe9119.
traceparent: 00-7f9eb9c29432247014a68639fbf7ece1-299fdf207cfe9119-01
x-forwarded-for: 10.89.1.1
```

Request body:
(3269 bytes, JSON, same kind shown in full in C-01-create.md)

Response **200**, content-type `application/json`:

(2460 bytes, JSON, same kind shown in full in C-02-get-process.md)


### seq 898: App -> Engine: GET /api/v1/ttd%2Fdotnet-process-app/collections/ab840711-bca5-4e30-94d1-e3fbc862a34c

+3 ms, took 1.4 ms, target `http://workflow-engine.local.altinn.cloud:8000`, auth: none

Request headers:
```
request-id: |7f9eb9c29432247014a68639fbf7ece1.a345848b2322a84b.
traceparent: 00-7f9eb9c29432247014a68639fbf7ece1-a345848b2322a84b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "key": "ab840711-bca5-4e30-94d1-e3fbc862a34c",
  "namespace": "ttd/dotnet-process-app",
  "heads": [
    {
      "databaseId": "01a26c27-a5c0-7780-859b-d0bae686912e",
      "status": "Completed",
      "labels": {
        "processNextSourceFlow": "2",
        "processNextSourceTask": "Task_1",
        "processNextTargetTask": "Task_2",
        "processNextInstanceGuid": "ab840711bca54e3094d1e3fbc862a34c"
      },
      "stepsCompleted": 5,
      "stepsTotal": 5,
      "createdAt": "2026-12-12T21:27:47.392502+00:00",
      "failedAttempts": 0
    }
  ],
  "currentTime": "2026-12-12T21:27:47.4556673+00:00",
  "createdAt": "2026-12-12T21:27:47.280831+00:00",
  "updatedAt": "2026-12-12T21:27:47.394493+00:00"
}
```

