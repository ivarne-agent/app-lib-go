# 02 POST /Home/LogInTestUser

Step: `01-login-testuser`  |  Status: **302**

## Request headers (relevant)
```json
{
  "content-type": "application/x-www-form-urlencoded",
  "accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
  "referer": "http://local.altinn.cloud:8000/"
}
```
## Request body
```json
action=start&RedirectUrl=&UserSelect=30001.530001&AuthenticationLevel=3&AppPathSelection=ttd%2Fdotnet-form-app
```

## Response headers (relevant)
```json
{
  "location": "/ttd/dotnet-form-app/",
  "set-cookie": "<names only: AltinnPartyId, AltinnPartyUuid, AltinnStudioRuntime, altinnsession>"
}
```
## Response body
```
<<unavailable>>
```
