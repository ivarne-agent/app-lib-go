# 09 GET /ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/bootstrap-form/Task_1?language=nb

Step: `01-login-testuser`  |  Status: **200**

## Request headers (relevant)
```json
{
  "accept": "application/json, text/plain, */*",
  "x-xsrf-token": "<redacted XSRF token, copy of the XSRF-TOKEN cookie>",
  "cookie": "<redacted: AltinnPartyId, AltinnPartyUuid, AltinnStudioRuntime, altinnsession, AS-XSRF-TOKEN, XSRF-TOKEN>"
}
```
## Request body
(none)

## Response headers (relevant)
```json
{
  "content-type": "application/json; charset=utf-8",
  "cache-control": "no-store,no-cache"
}
```
## Response body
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
        "varer": null
      },
      "dataElementId": "f5352e79-7f5d-4375-9f47-3969a15ac31b",
      "writable": true,
      "initialValidationIssues": [
        {
          "severity": 1,
          "dataElementId": "f5352e79-7f5d-4375-9f47-3969a15ac31b",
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
