# B-07 GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_1?language=nb

Run B, step `B-01-login-testuser`, proxy seq 313, started 22:26:25.413, took 15 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/bootstrap-form/Task_1?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: application/json, text/plain, */*
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cache-control: no-cache
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
pragma: no-cache
traceparent: 00-bab81df6c3877ba81d58c0ea2f78c5cc-0eeb9868b24bfd9d-01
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
date: Sat, 12 Dec 2026 21:26:25 GMT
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
      },
      "initialValidationIssues": [
        {
          "severity": 1,
          "dataElementId": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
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
  },
  "staticOptions": {}
}
```


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 314 | 1 | 4 | App -> Authentication | GET | `/authentication/api/v1/refresh` | user JWT | 200 |
| 315 | 5 | 0 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 316 | 7 | 2 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 317 | 10 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |

## Call details

### seq 314: App -> Authentication: GET /authentication/api/v1/refresh

+1 ms, took 3.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |c5d4e67008fad0542e83aa83df9f0dad.41fb74f6babd6167.
traceparent: 00-c5d4e67008fad0542e83aa83df9f0dad-41fb74f6babd6167-01
```

Response **200**, content-type `text/plain; charset=utf-8`:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjMwNjJFOEI0MDA3QTEwMjJBMTk5MDU5MkZDM0U1RjRGQzBERUJFNTMiLCJ4NXQiOiJNR0xvdEFCNkVDS2htUVdTX0Q1ZlQ4RGV2bE0ifQ.eyJzdWIiOiJ1cm46YWx0aW5uOnBhcnR5OnV1aWQ6MDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwNTMwMDAxIiwic2lkIjoiZTY5NGQzYWYtMjdiMi00OGQxLTk1OTMtNTQ2NTc0OGIzMWJjIiwiaXNzIjoiaHR0cDovL2xvY2FsLmFsdGlubi5jbG91ZDo4MDAwL2F1dGhlbnRpY2F0aW9uL2FwaS92MS9vcGVuaWQvIiwidXJuOmFsdGlubjpwYXJ0eTp1dWlkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwNTMwMDAxIiwianRpIjoiZTY5NGQzYWYtMjdiMi00OGQxLTk1OTMtNTQ2NTc0OGIzMWJjIiwidXJuOmFsdGlubjpwYXJ0eWlkIjo1MzAwMDEsInVybjphbHRpbm46dXNlcmlkIjoiMzAwMDEiLCJ1cm46YWx0aW5uOnVzZXJuYW1lIjoiR3VubmFyU2tqZW1hIiwib3JpZ2luYWxpc3MiOiJpZHBvcnRlbiIsImFjciI6ImlkcG9ydGVuLWxvYS1zdWJzdGFudGlhbCIsImFjdHVhbF9pc3MiOiJsb2NhbHRlc3QiLCJ1cm46YWx0aW5uOmF1dGhsZXZlbCI6MywiYW1yIjpbIlRlc3RJRCJdLCJ1cm46YWx0aW5uOmF1dGhlbnRpY2F0ZW1ldGhvZCI6IklkcG9ydGVuVGVzdElkIiwiYXV0aF90aW1lIjoxNzk3MTEwNzg0LCJzY29wZSI6Im9wZW5pZCBkaWdkaXI6ZGlhbG9ncG9ydGVuLm5vY29uc2VudCBhbHRpbm46cG9ydGFsL2VuZHVzZXIgYWx0aW5uOmluc3RhbmNlcy5yZWFkIiwibmJmIjoxNzk3MTEwNzg1LCJleHAiOjE3OTcxMTI1ODUsImlhdCI6MTc5NzExMDc4NX0.<sig>
```


### seq 315: App -> PDP: POST /authorization/api/v1/decision

+5 ms, took 0.3 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bab81df6c3877ba81d58c0ea2f78c5cc.f0433834e24db986.
traceparent: 00-bab81df6c3877ba81d58c0ea2f78c5cc-f0433834e24db986-01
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


### seq 316: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+7 ms, took 2.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bab81df6c3877ba81d58c0ea2f78c5cc.42bd6af807a39487.
traceparent: 00-bab81df6c3877ba81d58c0ea2f78c5cc-42bd6af807a39487-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(1562 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 317: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90

+10 ms, took 2.6 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110784, "exp": 1797112584, "iat": 1797110784}
if-match: "AaJsJmTLdiyM7X5HVe0KDg"
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |bab81df6c3877ba81d58c0ea2f78c5cc.561847afa9ea1d82.
traceparent: 00-bab81df6c3877ba81d58c0ea2f78c5cc-561847afa9ea1d82-01
```

Response **200**, content-type `application/json`:

```
etag: "AaJsJmTLdiyM7X5HVe0KDg"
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

