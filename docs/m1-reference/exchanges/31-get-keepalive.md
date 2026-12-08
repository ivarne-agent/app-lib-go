# 31 GET /ttd/dotnet-form-app/api/authentication/keepAlive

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
  "cache-control": "no-store,no-cache",
  "set-cookie": "<names only: AltinnStudioRuntime>"
}
```
## Response body
```
(empty)
```
