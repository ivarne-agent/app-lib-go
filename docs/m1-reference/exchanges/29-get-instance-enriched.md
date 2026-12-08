# 29 GET /ttd/dotnet-form-app/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5/enriched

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
  "id": "530001/f31e63f6-0c65-47a1-b535-5e2e766405c5",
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
    "apps": "https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5",
    "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5"
  },
  "dueBefore": null,
  "visibleAfter": "2026-12-08T14:50:57.3632109Z",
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
      "started": "2026-12-08T14:50:57.323573Z",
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
    "started": "2026-12-08T14:50:57.322198Z",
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
    "readStatus": 1,
    "substatus": null
  },
  "completeConfirmations": null,
  "data": [
    {
      "id": "70abb120-6eb9-4ba9-8497-89ca5cdc638d",
      "instanceGuid": "f31e63f6-0c65-47a1-b535-5e2e766405c5",
      "dataType": "skjema",
      "filename": null,
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-form-app/f31e63f6-0c65-47a1-b535-5e2e766405c5/data-elements/AaJWIuY9dVyF2SbzZpDvCA",
      "selfLinks": {
        "apps": "https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5/data/70abb120-6eb9-4ba9-8497-89ca5cdc638d",
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/f31e63f6-0c65-47a1-b535-5e2e766405c5/data/70abb120-6eb9-4ba9-8497-89ca5cdc638d"
      },
      "size": 93,
      "contentHash": null,
      "blobVersionId": "AaJWIuY9dVyF2SbzZpDvCA",
      "locked": false,
      "refs": null,
      "isRead": false,
      "tags": [],
      "userDefinedMetadata": null,
      "metadata": null,
      "deleteStatus": null,
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-08T14:50:57.469807Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-08T14:50:57.469807Z",
      "lastChangedBy": "991825827"
    }
  ],
  "presentationTexts": null,
  "dataValues": null,
  "created": "2026-12-08T14:50:57.3632109Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-08T14:50:57.483146Z",
  "lastChangedBy": "991825827"
}
```
