# A-13 GET /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961

Run A, step `A-99-download-pdf`, proxy seq 638, started 22:27:19.303, took 16 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961` (Host `local.altinn.cloud:8000`)

```
accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>
traceparent: 00-755fb94d674b87d3cb4cfbab50f986fe-a10e5c098c743547-01
user-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/158.0.0.0 Safari/537.36
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

(empty)


## Response: 200

```
cache-control: no-store,no-cache
content-disposition: attachment; filename=Kvittering.pdf; filename*=UTF-8''Kvittering.pdf
content-length: 602
content-type: application/pdf
date: Sat, 12 Dec 2026 21:27:19 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


## Calls while handling it (4)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 639 | 1 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 640 | 2 | 6 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 641 | 9 | 4 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 642 | 13 | 2 | App -> Storage | PUT | `/storage/api/v1/instances/{p}/{g}/readstatus?status=read` | user JWT | 200 |

## Call details

### seq 639: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.5 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |755fb94d674b87d3cb4cfbab50f986fe.72d9a482d2a57c7c.
traceparent: 00-755fb94d674b87d3cb4cfbab50f986fe-72d9a482d2a57c7c-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in A-02-post-instances.md)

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


### seq 640: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73

+2 ms, took 5.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |755fb94d674b87d3cb4cfbab50f986fe.9a2381cd32143ac3.
traceparent: 00-755fb94d674b87d3cb4cfbab50f986fe-9a2381cd32143ac3-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2330 bytes, JSON, same kind shown in full in A-02-post-instances.md)


### seq 641: App -> Storage: GET /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961

+9 ms, took 4.5 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |755fb94d674b87d3cb4cfbab50f986fe.d329f856bbb06342.
traceparent: 00-755fb94d674b87d3cb4cfbab50f986fe-d329f856bbb06342-01
```

Response **200**, content-type `application/pdf`:

```
etag: "AaJsJyeYc_yda76rBTLWhQ"
```

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 642: App -> Storage: PUT /storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/readstatus?status=read

+13 ms, took 2.1 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "b5a9034e-6c73-47a4-9430-237e357b1d64", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "b5a9034e-6c73-47a4-9430-237e357b1d64", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110824, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110824, "exp": 1797112624, "iat": 1797110824}
content-length: 0
content-type: text/plain; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |755fb94d674b87d3cb4cfbab50f986fe.8989925a69030d1d.
traceparent: 00-755fb94d674b87d3cb4cfbab50f986fe-8989925a69030d1d-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "id": "530001/36d311dc-e87e-40bf-be5d-04977d3edb73",
  "instanceOwner": {
    "partyId": "530001",
    "personNumber": "01019050188"
  },
  "appId": "ttd/dotnet-process-app",
  "org": "ttd",
  "selfLinks": {
    "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73"
  },
  "visibleAfter": "2026-12-12T21:27:04.4306314Z",
  "process": {
    "status": "idle",
    "started": "2026-12-12T21:27:04.426863Z",
    "startEvent": "StartEvent_1",
    "ended": "2026-12-12T21:27:15.05215Z",
    "endEvent": "EndEvent_1"
  },
  "status": {
    "isArchived": true,
    "archived": "2026-12-12T21:27:15.05215Z",
    "isSoftDeleted": false,
    "isHardDeleted": false,
    "readStatus": "Read"
  },
  "data": [
    {
      "id": "2c8eaf96-1cac-499f-80a4-42bbba315ed4",
      "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
      "dataType": "skjema",
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyGRekGYHyWTzx8RJQ",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/2c8eaf96-1cac-499f-80a4-42bbba315ed4"
      },
      "size": 165,
      "blobVersionId": "AaJsJyGRekGYHyWTzx8RJQ",
      "locked": false,
      "isRead": true,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:27:04.466502Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:13.553438Z",
      "lastChangedBy": "30001"
    },
    {
      "id": "b93b25c9-6060-438e-b01e-7bcb00af5961",
      "instanceGuid": "36d311dc-e87e-40bf-be5d-04977d3edb73",
      "dataType": "ref-data-as-pdf",
      "filename": "Kvittering.pdf",
      "contentType": "application/pdf",
      "blobStoragePath": "ttd/dotnet-process-app/36d311dc-e87e-40bf-be5d-04977d3edb73/data-elements/AaJsJyeYc_yda76rBTLWhQ",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/36d311dc-e87e-40bf-be5d-04977d3edb73/data/b93b25c9-6060-438e-b01e-7bcb00af5961"
      },
      "size": 602,
      "blobVersionId": "AaJsJyeYc_yda76rBTLWhQ",
      "locked": false,
      "isRead": true,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [
        {
          "value": "Task_Pdf",
          "relation": "GeneratedFrom",
          "valueType": "Task"
        }
      ],
      "created": "2026-12-12T21:27:15.096209Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:27:15.096209Z",
      "lastChangedBy": "991825827"
    }
  ],
  "created": "2026-12-12T21:27:04.4306314Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:27:15.136955Z",
  "lastChangedBy": "991825827"
}
```

