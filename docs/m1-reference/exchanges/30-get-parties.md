# 30 GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true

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
[
  {
    "partyId": 530001,
    "partyUuid": "00000000-0000-0000-0000-000000530001",
    "partyTypeName": 1,
    "orgNumber": null,
    "ssn": "010190*****",
    "unitType": null,
    "name": "Gunnar Skjema",
    "isDeleted": false,
    "onlyHierarchyElementWithNoAccess": false,
    "person": null,
    "organization": null,
    "childParties": []
  }
]
```
