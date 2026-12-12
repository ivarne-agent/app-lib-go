# C-04 GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/history

Run C, step `C-04-get-history`, proxy seq 766, started 22:27:47.035, took 23 ms, status **200**, auth: user JWT.

## Request

`GET /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/history` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
traceparent: 00-651433390e996f6bda0ae96e6492046b-df41c94396b7b3e8-01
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
  "processHistory": [
    {
      "eventType": "process_StartEvent",
      "elementId": "StartEvent_1",
      "occured": "2026-12-12T21:27:46.909399Z",
      "started": null,
      "ended": null,
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_1",
      "occured": "2026-12-12T21:27:46.909399Z",
      "started": "2026-12-12T21:27:46.909399Z",
      "ended": null,
      "performedBy": "01019050188"
    }
  ]
}
```


## Calls while handling it (2)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 767 | 0 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 768 | 4 | 16 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/process/history` | user JWT | 200 |

## Call details

### seq 767: App -> PDP: POST /authorization/api/v1/decision

+0 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |651433390e996f6bda0ae96e6492046b.7f44a2084f2ee7e0.
traceparent: 00-651433390e996f6bda0ae96e6492046b-7f44a2084f2ee7e0-01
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


### seq 768: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/history

+4 ms, took 15.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |651433390e996f6bda0ae96e6492046b.71c97bc7b6c2983f.
traceparent: 00-651433390e996f6bda0ae96e6492046b-71c97bc7b6c2983f-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "processHistory": [
    {
      "eventType": "process_StartEvent",
      "elementId": "StartEvent_1",
      "occured": "2026-12-12T21:27:46.909399Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_1",
      "occured": "2026-12-12T21:27:46.909399Z",
      "started": "2026-12-12T21:27:46.909399Z",
      "performedBy": "01019050188"
    }
  ]
}
```

