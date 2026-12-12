# B-22 GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_2?language=nb

Run B, step `B-10-submit-2`, proxy seq 473, started 22:26:48.864, took 11 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_2?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cache-control: no-cache
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
pragma: no-cache
traceparent: 00-53fddfe5afdcc51f4e59f5486961c85a-2c3db3eb4ce517df-01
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
date: Sat, 12 Dec 2026 21:26:48 GMT
pragma: no-cache
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "layouts": {
    "Bekreft": {
      "$schema": "https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/layout/layout.schema.v1.json",
      "data": {
        "layout": [
          {
            "id": "task2-header",
            "type": "Heading",
            "size": "L",
            "textResourceBindings": {
              "title": "task2.title"
            }
          },
          {
            "id": "task2-body",
            "type": "Paragraph",
            "textResourceBindings": {
              "title": "task2.body"
            }
          },
          {
            "id": "reject-button",
            "type": "ActionButton",
            "action": "reject",
            "buttonStyle": "secondary",
            "textResourceBindings": {
              "title": "task2.reject"
            }
          },
          {
            "id": "confirm-button",
            "type": "ActionButton",
            "action": "confirm",
            "buttonStyle": "primary",
            "textResourceBindings": {
              "title": "task2.confirm"
            }
          }
        ]
      }
    }
  },
  "dataModels": {
    "skjema": {
      "schema": {
        "$schema": "https://json-schema.org/draft/2020-12/schema",
        "$id": "http://localhost/ttd/go-form-app/App/models/model.schema.json",
        "info": {
          "rootNode": ""
        },
        "@xsdRootElement": "skjema",
        "type": "object",
        "required": [
          "navn"
        ],
        "properties": {
          "navn": {
            "type": "string",
            "maxLength": 50
          },
          "etternavn": {
            "type": "string"
          },
          "alder": {
            "type": "integer",
            "minimum": 0,
            "maximum": 150
          },
          "harKommentar": {
            "type": "string",
            "enum": [
              "ja",
              "nei"
            ]
          },
          "kommentar": {
            "type": "string",
            "maxLength": 500
          },
          "fulltNavn": {
            "type": "string"
          },
          "initialer": {
            "type": "string"
          },
          "eier": {
            "type": "string"
          },
          "antallTotalt": {
            "type": "integer"
          },
          "varer": {
            "type": "array",
            "maxItems": 5,
            "items": {
              "type": "object",
              "required": [
                "navn"
              ],
              "properties": {
                "navn": {
                  "type": "string"
                },
                "antall": {
                  "type": "integer",
                  "minimum": 1
                }
              }
            }
          }
        }
      },
      "initialData": {
        "navn": "Kari",
        "etternavn": "Nordmann",
        "alder": 42,
        "harKommentar": "ja",
        "kommentar": "Andre kommentar",
        "fulltNavn": null,
        "initialer": "KN",
        "eier": null,
        "antallTotalt": null,
        "varer": null
      },
      "dataElementId": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "writable": false
    }
  },
  "staticOptions": {}
}
```


## Calls while handling it (3)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 474 | 1 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 475 | 1 | 6 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 476 | 8 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |

## Call details

### seq 474: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.4 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |53fddfe5afdcc51f4e59f5486961c85a.8c7f2ce289047c66.
traceparent: 00-53fddfe5afdcc51f4e59f5486961c85a-8c7f2ce289047c66-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 475: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+1 ms, took 6.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |53fddfe5afdcc51f4e59f5486961c85a.4082becfcdcc9eb0.
traceparent: 00-53fddfe5afdcc51f4e59f5486961c85a-4082becfcdcc9eb0-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1567 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 476: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+8 ms, took 1.8 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJrlufd6Nxn_fzRn0cA"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |53fddfe5afdcc51f4e59f5486961c85a.b1f0a52e5700061d.
traceparent: 00-53fddfe5afdcc51f4e59f5486961c85a-b1f0a52e5700061d-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJrlufd6Nxn_fzRn0cA"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": "Andre kommentar",
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```

