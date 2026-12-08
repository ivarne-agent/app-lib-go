# 32 GET /ttd/dotnet-form-app/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5/bootstrap-form/Task_1?language=nb

Step: `14-open-app-root-again`  |  Status: **200**

## Request headers (relevant)
```json
{
  "accept": "application/json, text/plain, */*",
  "x-xsrf-token": "<redacted XSRF token, copy of the XSRF-TOKEN cookie>",
  "cookie": "<redacted: AltinnPartyId, AltinnPartyUuid, altinnsession, AS-XSRF-TOKEN, AltinnStudioRuntime, XSRF-TOKEN>"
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
      "dataElementId": "70abb120-6eb9-4ba9-8497-89ca5cdc638d",
      "writable": true,
      "initialValidationIssues": [
        {
          "severity": 1,
          "dataElementId": "70abb120-6eb9-4ba9-8497-89ca5cdc638d",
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
