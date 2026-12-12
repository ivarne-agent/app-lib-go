# C-10 GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process

Run C, step `C-10-get-process-ended`, proxy seq 827, started 22:27:47.253, took 3 ms, status **200**, auth: user JWT.

## Request

`GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
traceparent: 00-054915e84e2f08d7b8e265706c920c7a-c2549ab713de9af4-01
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
  "currentTask": null,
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
  "ended": "2026-12-12T21:27:47.130869Z",
  "endEvent": "EndEvent_1"
}
```


## Calls while handling it (2)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 828 | 0 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 829 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 828: App -> PDP: POST /authorization/api/v1/decision

+0 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |054915e84e2f08d7b8e265706c920c7a.d2dd58d5646fe96c.
traceparent: 00-054915e84e2f08d7b8e265706c920c7a-d2dd58d5646fe96c-01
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


### seq 829: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+1 ms, took 1.2 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |054915e84e2f08d7b8e265706c920c7a.dc02218feec5ccfe.
traceparent: 00-054915e84e2f08d7b8e265706c920c7a-dc02218feec5ccfe-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2331 bytes, JSON, same kind shown in full in C-01-create.md)

