# B-18 GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_1?language=nb

Run B, step `B-08-reject`, proxy seq 426, started 22:26:42.202, took 48 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_1?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cache-control: no-cache
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
pragma: no-cache
traceparent: 00-cb66a66a6a549bad052c3775121754c6-bd805de86e12e1ee-01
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
date: Sat, 12 Dec 2026 21:26:41 GMT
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
    "Side1": {
      "$schema": "https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/layout/layout.schema.v1.json",
      "data": {
        "hidden": false,
        "layout": [
          {
            "id": "header",
            "type": "Heading",
            "size": "L",
            "textResourceBindings": {
              "title": "page.title"
            }
          },
          {
            "id": "navn",
            "type": "Input",
            "dataModelBindings": {
              "simpleBinding": "navn"
            },
            "textResourceBindings": {
              "title": "navn.title"
            },
            "required": true
          },
          {
            "id": "etternavn",
            "type": "Input",
            "dataModelBindings": {
              "simpleBinding": "etternavn"
            },
            "textResourceBindings": {
              "title": "etternavn.title"
            }
          },
          {
            "id": "alder",
            "type": "Input",
            "dataModelBindings": {
              "simpleBinding": "alder"
            },
            "textResourceBindings": {
              "title": "alder.title"
            },
            "formatting": {
              "number": {
                "thousandSeparator": ""
              }
            }
          },
          {
            "id": "status",
            "type": "RadioButtons",
            "dataModelBindings": {
              "simpleBinding": "harKommentar"
            },
            "textResourceBindings": {
              "title": "status.title"
            },
            "options": [
              {
                "label": "Ja",
                "value": "ja"
              },
              {
                "label": "Nei",
                "value": "nei"
              }
            ]
          },
          {
            "id": "kommentar",
            "type": "TextArea",
            "dataModelBindings": {
              "simpleBinding": "kommentar"
            },
            "textResourceBindings": {
              "title": "kommentar.title",
              "description": "kommentar.description"
            },
            "hidden": [
              "notEquals",
              [
                "dataModel",
                "harKommentar"
              ],
              "ja"
            ]
          },
          {
            "id": "varer",
            "type": "RepeatingGroup",
            "dataModelBindings": {
              "group": "varer"
            },
            "maxCount": 5,
            "children": [
              "vare-navn",
              "vare-antall"
            ],
            "textResourceBindings": {
              "title": "varer.title",
              "addButtonFull": "varer.add"
            }
          },
          {
            "id": "vare-navn",
            "type": "Input",
            "dataModelBindings": {
              "simpleBinding": "varer.navn"
            },
            "textResourceBindings": {
              "title": "vare.navn"
            },
            "required": true
          },
          {
            "id": "vare-antall",
            "type": "Input",
            "dataModelBindings": {
              "simpleBinding": "varer.antall"
            },
            "textResourceBindings": {
              "title": "vare.antall"
            },
            "formatting": {
              "number": {
                "thousandSeparator": ""
              }
            }
          },
          {
            "id": "antallTotalt",
            "type": "Input",
            "readOnly": true,
            "dataModelBindings": {
              "simpleBinding": "antallTotalt"
            },
            "textResourceBindings": {
              "title": "antallTotalt.title"
            },
            "formatting": {
              "number": {
                "thousandSeparator": ""
              }
            }
          },
          {
            "id": "fulltNavn",
            "type": "Input",
            "readOnly": true,
            "dataModelBindings": {
              "simpleBinding": "fulltNavn"
            },
            "textResourceBindings": {
              "title": "fulltNavn.title"
            }
          },
          {
            "id": "initialer",
            "type": "Input",
            "readOnly": true,
            "dataModelBindings": {
              "simpleBinding": "initialer"
            },
            "textResourceBindings": {
              "title": "initialer.title",
              "description": "initialer.description"
            }
          },
          {
            "id": "eier",
            "type": "Input",
            "readOnly": true,
            "dataModelBindings": {
              "simpleBinding": "eier"
            },
            "textResourceBindings": {
              "title": "eier.title"
            }
          },
          {
            "id": "submit",
            "type": "Button",
            "textResourceBindings": {
              "title": "submit"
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
        "kommentar": "Første kommentar",
        "fulltNavn": null,
        "initialer": "KN",
        "eier": null,
        "antallTotalt": null,
        "varer": null
      },
      "dataElementId": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "writable": true,
      "expressionValidationConfig": {
        "$schema": "https://altinncdn.no/toolkits/altinn-app-frontend/4/schemas/json/validation/validation.schema.v1.json",
        "validations": {
          "etternavn": [
            {
              "message": "etternavn.likt",
              "severity": "warning",
              "condition": [
                "and",
                [
                  "notEquals",
                  [
                    "dataModel",
                    [
                      "argv",
                      0
                    ]
                  ],
                  null
                ],
                [
                  "equals",
                  [
                    "lowerCase",
                    [
                      "dataModel",
                      [
                        "argv",
                        0
                      ]
                    ]
                  ],
                  [
                    "lowerCase",
                    [
                      "dataModel",
                      "navn"
                    ]
                  ]
                ]
              ]
            }
          ],
          "varer.navn": [
            "ikke-sprit"
          ]
        },
        "definitions": {
          "ikke-sprit": {
            "message": "vare.forbudt",
            "severity": "error",
            "condition": [
              "equals",
              [
                "lowerCase",
                [
                  "dataModel",
                  [
                    "argv",
                    0
                  ]
                ]
              ],
              "sprit"
            ]
          }
        }
      },
      "calculationConfig": {
        "calculations": [
          {
            "field": "initialer",
            "expression": [
              "upperCase",
              [
                "concat",
                [
                  "stringSlice",
                  [
                    "dataModel",
                    "navn"
                  ],
                  0,
                  1
                ],
                [
                  "stringSlice",
                  [
                    "dataModel",
                    "etternavn"
                  ],
                  0,
                  1
                ]
              ]
            ]
          }
        ]
      }
    }
  },
  "staticOptions": {}
}
```


## Calls while handling it (3)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 427 | 36 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 428 | 38 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 429 | 44 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |

## Call details

### seq 427: App -> PDP: POST /authorization/api/v1/decision

+36 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cb66a66a6a549bad052c3775121754c6.f876cd3f283375d8.
traceparent: 00-cb66a66a6a549bad052c3775121754c6-f876cd3f283375d8-01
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


### seq 428: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+38 ms, took 4.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cb66a66a6a549bad052c3775121754c6.49087cc722f3b3d2.
traceparent: 00-cb66a66a6a549bad052c3775121754c6-49087cc722f3b3d2-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1554 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 429: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+44 ms, took 2.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
if-match: "AaJsJo1-cUSSp-TWrkR4JQ"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |cb66a66a6a549bad052c3775121754c6.bca1e3b6630091a8.
traceparent: 00-cb66a66a6a549bad052c3775121754c6-bca1e3b6630091a8-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJo1-cUSSp-TWrkR4JQ"
```

```json
{
  "navn": "Kari",
  "etternavn": "Nordmann",
  "alder": 42,
  "harKommentar": "ja",
  "kommentar": "Første kommentar",
  "fulltNavn": null,
  "initialer": "KN",
  "eier": null,
  "antallTotalt": null,
  "varer": null
}
```

