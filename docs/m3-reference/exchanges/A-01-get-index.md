# A-01 GET /ttd/dotnet-process-app/

Run A, step `A-01-login-testuser`, proxy seq 525, started 22:27:04.099, took 3 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/` (Host `local.altinn.cloud:8000`)

```
accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cache-control: max-age=0
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>
referer: http://local.altinn.cloud:8000/
traceparent: 00-04b6dd4c377eca4151c28d4ab55095ef-cf83296539ec2f4f-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

(empty)


## Response: 200

```
cache-control: no-store,no-cache
content-length: 5704
content-type: text/html; charset=utf-8
date: Sat, 12 Dec 2026 21:27:03 GMT
pragma: no-cache
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
set-cookie: AS-XSRF-TOKEN=<redacted>; path=/; samesite=strict; httponly
set-cookie: XSRF-TOKEN=<redacted>; path=/
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

(5704 bytes, first 3000 shown)
```
<!DOCTYPE html>
<html lang="no">
<head>
  <meta charset="utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="viewport" content="width=device-width, initial-scale=1, shrink-to-fit=no">
  <title>ttd - dotnet-process-app</title>
  <link rel="icon" href="https://altinncdn.no/favicon.ico">
  <link rel="stylesheet" type="text/css" href="http://localhost:8081/altinn-app-frontend.css">
</head>
<body>
  <div id="root"></div>
  <script>
    window.org = 'ttd';
    window.app = 'dotnet-process-app';
    window.featureToggles = {};
    window.altinnAppGlobalData = {"applicationMetadata":{"id":"ttd/dotnet-process-app","features":{},"onEntry":{"show":"new-instance"},"altinnNugetVersion":"9.0.0.0","externalApiIds":[],"org":"ttd","title":{"nb":"Dotnet prosessapp","en":"Dotnet process app"},"dataTypes":[{"id":"ref-data-as-pdf","allowedContentTypes":["application/pdf"],"maxCount":0,"minCount":0,"enableFileScan":false,"validationErrorOnPendingFileScan":false,"enabledFileAnalysers":[],"enabledFileValidators":[]},{"id":"skjema","allowedContentTypes":["application/json"],"appLogic":{"autoCreate":true,"classRef":"Altinn.App.Models.skjema.skjema","allowAnonymousOnStateless":false,"autoDeleteOnProcessEnd":false,"disallowUserCreate":false,"disallowUserDelete":false},"taskIds":["Task_1"],"maxCount":1,"minCount":1,"enableFileScan":false,"validationErrorOnPendingFileScan":false,"enabledFileAnalysers":[],"enabledFileValidators":[]}],"partyTypesAllowed":{"bankruptcyEstate":false,"organisation":true,"person":true,"subUnit":false},"autoDeleteOnProcessEnd":false,"disallowUserInstantiation":false,"$schema":"https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/application/application-metadata.schema.v1.json"},"footer":{"$schema":"https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/layout/footer.schema.v1.json","footer":[{"type":"Link","icon":"information","title":"general.accessibility","target":"general.accessibility_url"}]},"ui":{"folders":{"Task_1":{"$schema":"https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/layout/layoutSettings.schema.v1.json","defaultDataType":"skjema","pages":{"order":["Side1"]}},"Task_2":{"$schema":"https://altinn.studio/designer/app-dist/9.0.0-preview.10/schemas/json/layout/layoutSettings.schema.v1.json","defaultDataType":"skjema","pages":{"order":["Bekreft"]}}},"settings":{"hideCloseButton":false,"showLanguageSelector":false,"showExpandWidthButton":false,"expandedWidth":false,"showProgress":false,"hideOptionalIndicator":false,"autoSaveBehavior":"onChangeFormData"}},"frontendSettings":{},"availableLanguages":[{"language":"en"},{"language":"nb"}],"userProfile":{"userId":30001,"userUuid":"00000000-0000-0000-0000-000000530001","userName":"GunnarSkjema","externalIdentity":"","isReserved":false,"phoneNumber":"\u002B4799530001","email":"gunnar.skjema@example.com","partyId":530001,"party":{"partyId":530001,"partyUuid":"00000000-0000-0000-0000-000000530001","partyTypeName":1,"ssn":"0
```


## Calls while handling it (1)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 526 | 1 | 0 | App -> AccessMgmt | GET | `/accessmanagement/api/v1/enduser/authorizedparties?...` | user JWT | 200 |

## Call details

### seq 526: App -> AccessMgmt: GET /accessmanagement/api/v1/enduser/authorizedparties?includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true

+1 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |04b6dd4c377eca4151c28d4ab55095ef.d97840e7bfaf810c.
traceparent: 00-04b6dd4c377eca4151c28d4ab55095ef-d97840e7bfaf810c-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "data": [
    {
      "partyUuid": "00000000-0000-0000-0000-000000530001",
      "partyId": 530001,
      "name": "Gunnar Skjema",
      "organizationNumber": null,
      "personId": "01019050188",
      "type": "Person",
      "unitType": null,
      "isDeleted": false,
      "onlyHierarchyElementWithNoAccess": false,
      "authorizedAccessPackages": [],
      "authorizedResources": [],
      "authorizedRoles": [
        "priv"
      ],
      "authorizedInstances": [],
      "subunits": []
    }
  ]
}
```

