# C-06 PUT /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/next?language=nb

Run C, step `C-06-next-action-unknown`, proxy seq 775, started 22:27:47.078, took 5 ms, status **409**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
content-length: 16
content-type: application/json
traceparent: 00-2e65c8461c7db949f761821a43537f69-0584db2b2c58ea03-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "action": "foo"
}
```


## Response: 409

```
cache-control: no-store,no-cache
content-type: application/problem+json; charset=utf-8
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
  "title": "Validation failed for task",
  "status": 409,
  "detail": "1 validation errors found for task Task_1",
  "validationIssues": [
    {
      "severity": 1,
      "dataElementId": "537cb878-856a-47f5-8073-c37ed9c64828",
      "field": "navn",
      "componentId": "navn",
      "code": "required",
      "description": "Feltet er påkrevd",
      "source": "Required",
      "customTextKey": "validation_errors.required",
      "customTextParameters": {
        "field": "navn",
        "layoutId": "Task_1",
        "pageId": "Side1",
        "componentId": "navn",
        "bindingName": "simpleBinding",
        "pageName": "Side1",
        "componentTitle": "Fornavn"
      }
    }
  ]
}
```


## Calls while handling it (3)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 776 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 777 | 2 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 778 | 3 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |

## Call details

### seq 776: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282

+1 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |2e65c8461c7db949f761821a43537f69.21ffbfdad55f0f1b.
traceparent: 00-2e65c8461c7db949f761821a43537f69-21ffbfdad55f0f1b-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1577 bytes, JSON, same kind shown in full in C-01-create.md)


### seq 777: App -> PDP: POST /authorization/api/v1/decision

+2 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2517
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |2e65c8461c7db949f761821a43537f69.85afa407ba4f2938.
traceparent: 00-2e65c8461c7db949f761821a43537f69-85afa407ba4f2938-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2517 bytes, JSON, same kind shown in full in C-01-create.md)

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


### seq 778: App -> Storage: GET /storage/api/v1/instances/530001/10b7d229-4ee0-41e2-a824-bcd0de231282/data/537cb878-856a-47f5-8073-c37ed9c64828

+3 ms, took 1.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "3004ce58-6417-44f9-853a-b7bc26ef84e3", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110866, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110866, "exp": 1797112666, "iat": 1797110866}
if-match: "AaJsJ6QHe-uT_FwESIrp8w"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |2e65c8461c7db949f761821a43537f69.e49c0b912097dea7.
traceparent: 00-2e65c8461c7db949f761821a43537f69-e49c0b912097dea7-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJ6QHe-uT_FwESIrp8w"
```

```json
{
  "navn": null,
  "etternavn": null,
  "alder": null,
  "harKommentar": null,
  "kommentar": null,
  "fulltNavn": null,
  "initialer": "",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```

