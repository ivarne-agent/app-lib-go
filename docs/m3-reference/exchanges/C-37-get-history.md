# C-27 GET /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/history

Run C, step `C-37-get-history`, proxy seq 1107, started 22:28:03.097, took 3 ms, status **200**, auth: user JWT.

## Request

`GET /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/history` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
traceparent: 00-4f54e0a85003b38cd20a5f60e57dd685-164a0673ed2d755e-01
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
date: Sat, 12 Dec 2026 21:28:02 GMT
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
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": null,
      "ended": null,
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_1",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.846761Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_2",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.94632Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_Pdf",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.96443Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_EndEvent",
      "elementId": "EndEvent_1",
      "occured": "2026-12-12T21:28:02.96443Z",
      "started": null,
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
| 1108 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 1109 | 1 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/process/history` | user JWT | 200 |

## Call details

### seq 1108: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.2 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4f54e0a85003b38cd20a5f60e57dd685.f1a3f08f8ebec943.
traceparent: 00-4f54e0a85003b38cd20a5f60e57dd685-f1a3f08f8ebec943-01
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


### seq 1109: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/history

+1 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |4f54e0a85003b38cd20a5f60e57dd685.efaa9ff4a53de1e8.
traceparent: 00-4f54e0a85003b38cd20a5f60e57dd685-efaa9ff4a53de1e8-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "processHistory": [
    {
      "eventType": "process_StartEvent",
      "elementId": "StartEvent_1",
      "occured": "2026-12-12T21:28:02.718327Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_1",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.846761Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_2",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.94632Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_StartTask",
      "elementId": "Task_Pdf",
      "occured": "2026-12-12T21:28:02.718327Z",
      "started": "2026-12-12T21:28:02.718327Z",
      "ended": "2026-12-12T21:28:02.96443Z",
      "performedBy": "01019050188"
    },
    {
      "eventType": "process_EndEvent",
      "elementId": "EndEvent_1",
      "occured": "2026-12-12T21:28:02.96443Z",
      "performedBy": "01019050188"
    }
  ]
}
```

