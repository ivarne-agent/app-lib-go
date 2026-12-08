# 05 GET /ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/enriched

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
  "id": "530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb",
  "instanceOwner": {
    "partyId": "530001",
    "personNumber": "01019050188",
    "organisationNumber": null,
    "username": null,
    "externalIdentifier": null,
    "party": {
      "partyId": 530001,
      "partyUuid": "00000000-0000-0000-0000-000000530001",
      "partyTypeName": 1,
      "ssn": "01019050188",
      "orgNumber": null,
      "unitType": null,
      "name": "Gunnar Skjema",
      "isDeleted": false
    }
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
    "currentTask": {
      "actions": {
        "read": true,
        "write": true
      },
      "userActions": [
        {
          "id": "read",
          "authorized": true,
          "type": "ProcessAction"
        },
        {
          "id": "write",
          "authorized": true,
          "type": "ProcessAction"
        }
      ],
      "read": true,
      "write": true,
      "elementType": "Task",
      "flow": 2,
      "started": "2026-12-08T14:50:26.122601Z",
      "elementId": "Task_1",
      "name": "Utfylling",
      "altinnTaskType": "data",
      "ended": null,
      "validated": null,
      "flowType": "CompleteCurrentMoveToNext"
    },
    "processTasks": [
      {
        "altinnTaskType": "data",
        "elementId": "Task_1",
        "elementType": "Task"
      }
    ],
    "workflow": {
      "status": "idle"
    },
    "status": "idle",
    "started": "2026-12-08T14:50:26.099026Z",
    "startEvent": "StartEvent_1",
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
    "readStatus": 2,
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
      "blobStoragePath": "ttd/dotnet-form-app/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data-elements/AaJWImzrc6K6D3ZBn1EAJw",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data/f5352e79-7f5d-4375-9f47-3969a15ac31b",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/data/f5352e79-7f5d-4375-9f47-3969a15ac31b"
      },
      "size": 93,
      "contentHash": null,
      "blobVersionId": "AaJWImzrc6K6D3ZBn1EAJw",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-08T14:50:26.411096Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-08T14:50:26.411096Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-08T14:50:26.1599333Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-08T14:50:26.434221Z",
  "lastChangedBy": "991825827"
}
```
