# 16 PATCH /ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data?language=nb

Step: `08-add-row`  |  Status: **200**

## Request headers (relevant)
```json
{
  "content-type": "application/json",
  "accept": "application/json, text/plain, */*",
  "x-xsrf-token": "<redacted XSRF token, copy of the XSRF-TOKEN cookie>",
  "cookie": "<redacted: AltinnPartyId, AltinnPartyUuid, altinnsession, AS-XSRF-TOKEN, XSRF-TOKEN, AltinnStudioRuntime>"
}
```
## Request body
```json
{
  "patches": [
    {
      "dataElementId": "f5352e79-7f5d-4375-9f47-3969a15ac31b",
      "patch": [
        {
          "op": "test",
          "path": "/varer",
          "value": null
        },
        {
          "op": "replace",
          "path": "/varer",
          "value": [
            {
              "altinnRowId": "e38cef79-069c-4dd6-9c5f-423bbffea25c"
            }
          ]
        }
      ]
    }
  ],
  "ignoredValidators": [
    "DataAnnotations",
    "Required",
    "Expression"
  ]
}
```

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
  "validationIssues": [],
  "newDataModels": [
    {
      "dataElementId": "f5352e79-7f5d-4375-9f47-3969a15ac31b",
      "data": {
        "navn": "Ola",
        "etternavn": "Nordmann",
        "alder": 42,
        "harKommentar": "nei",
        "kommentar": "Hei kommentar",
        "varer": [
          {
            "altinnRowId": "e38cef79-069c-4dd6-9c5f-423bbffea25c",
            "navn": null,
            "antall": null
          }
        ]
      }
    }
  ],
  "instance": {
    "id": "530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb",
    "instanceOwner": {
      "partyId": "530001",
      "personNumber": "01019050188",
      "organisationNumber": null,
      "username": null,
      "externalIdentifier": null
    },
    "appId": "ttd/dotnet-form-app",
    "org": "ttd",
    "selfLinks": {
      "apps": "https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb",
      "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb"
    },
    "dueBefore": null,
    "visibleAfter": "2026-12-08T14:50:26.1599333Z",
    "process": {
      "status": "idle",
      "started": "2026-12-08T14:50:26.099026Z",
      "startEvent": "StartEvent_1",
      "currentTask": {
        "flow": 2,
        "started": "2026-12-08T14:50:26.122601Z",
        "elementId": "Task_1",
        "name": "Utfylling",
        "altinnTaskType": "data",
        "ended": null,
        "validated": null,
        "flowType": "CompleteCurrentMoveToNext"
      },
      "ended": null,
      "endEvent": null
    },
    "status": {
      "isArchived": false,
      "archived": null,
      "isSoftDeleted": false,
      "softDeleted": null,
      "isHardDeleted": false,
      "hardDeleted": null,
      "readStatus": 1,
      "substatus": null
    },
    "completeConfirmations": null,
    "data": [
      {
        "id": "f5352e79-7f5d-4375-9f47-3969a15ac31b",
        "instanceGuid": "5ace6c3b-e76c-4ccf-a6da-de1e9957fddb",
        "dataType": "skjema",
        "filename": null,
        "contentType": "application/json",
        "blobStoragePath": "ttd/dotnet-form-app/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data-elements/AaJWIqy6cFCostgm2cTRaw",
        "selfLinks": {
          "apps": "https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data/f5352e79-7f5d-4375-9f47-3969a15ac31b",
          "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data/f5352e79-7f5d-4375-9f47-3969a15ac31b"
        },
        "size": 188,
        "contentHash": null,
        "blobVersionId": "AaJWIqy6cFCostgm2cTRaw",
        "locked": false,
        "refs": null,
        "isRead": true,
        "tags": [],
        "userDefinedMetadata": null,
        "metadata": null,
        "deleteStatus": null,
        "fileScanResult": "NotApplicable",
        "references": [],
        "created": "2026-12-08T14:50:26.411096Z",
        "createdBy": "991825827",
        "lastChanged": "2026-12-08T14:50:42.746629Z",
        "lastChangedBy": "30001"
      }
    ],
    "presentationTexts": null,
    "dataValues": null,
    "created": "2026-12-08T14:50:26.1599333Z",
    "createdBy": "30001",
    "lastChanged": "2026-12-08T14:50:42.746629Z",
    "lastChangedBy": "30001"
  }
}
```
