# B-24 GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337

Run B, step `B-99-download-pdf`, proxy seq 518, started 22:26:57.290, took 13 ms, status **200**, auth: user cookie.

## Request

`GET /ttd/dotnet-process-app/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337` (Host `local.altinn.cloud:8000`)

```
accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7
accept-encoding: gzip, deflate
accept-language: en-US,en;q=0.9
cookie: AltinnPartyId=<redacted>; AltinnPartyUuid=<redacted>; altinnsession=<redacted>; AS-XSRF-TOKEN=<redacted>; XSRF-TOKEN=<redacted>; AltinnStudioRuntime=<user JWT, signature cut; claims in README>
traceparent: 00-b5703ad747037bc2659dc22116de0f10-1e1ace44f779c27a-01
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
date: Sat, 12 Dec 2026 21:26:57 GMT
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
| 519 | 1 | 1 | App -> PDP | POST | `/authorization/api/v1/decision` | none | 200 |
| 520 | 3 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |
| 521 | 7 | 3 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}/data/{d}` | user JWT | 200 |
| 522 | 10 | 2 | App -> Storage | PUT | `/storage/api/v1/instances/{p}/{g}/readstatus?status=read` | user JWT | 200 |

## Call details

### seq 519: App -> PDP: POST /authorization/api/v1/decision

+1 ms, took 0.6 ms, target `http://local.altinn.cloud:8000`, auth: none

Request headers:
```
accept: application/json
content-length: 2405
content-type: application/json; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b5703ad747037bc2659dc22116de0f10.0421f22ba6bb5015.
traceparent: 00-b5703ad747037bc2659dc22116de0f10-0421f22ba6bb5015-01
x-forwarded-for: 10.89.1.1
```

Request body:
(2405 bytes, JSON, same kind shown in full in B-02-post-instances.md)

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


### seq 520: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b

+3 ms, took 3.0 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b5703ad747037bc2659dc22116de0f10.b3867ea57b38e6d7.
traceparent: 00-b5703ad747037bc2659dc22116de0f10-b3867ea57b38e6d7-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2332 bytes, JSON, same kind shown in full in B-02-post-instances.md)


### seq 521: App -> Storage: GET /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337

+7 ms, took 2.7 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b5703ad747037bc2659dc22116de0f10.b8b55adbfa153f15.
traceparent: 00-b5703ad747037bc2659dc22116de0f10-b8b55adbfa153f15-01
```

Response **200**, content-type `application/pdf`:

```
etag: "AaJsJtGUdVCIpIBE38oSbw"
```

(binary, 602 bytes, md5 69a30df4d78f72d8455c33f0a93a263e, starts `'%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Page'`)


### seq 522: App -> Storage: PUT /storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/readstatus?status=read

+10 ms, took 2.3 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "e694d3af-27b2-48d1-9593-5465748b31bc", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "e694d3af-27b2-48d1-9593-5465748b31bc", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110784, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110785, "exp": 1797112585, "iat": 1797110785}
content-length: 0
content-type: text/plain; charset=utf-8
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |b5703ad747037bc2659dc22116de0f10.fc04ad9195776e7c.
traceparent: 00-b5703ad747037bc2659dc22116de0f10-fc04ad9195776e7c-01
```

Response **200**, content-type `application/json; charset=utf-8`:

```json
{
  "id": "530001/52ed00fa-b727-4a89-87d0-bd145e51113b",
  "instanceOwner": {
    "partyId": "530001",
    "personNumber": "01019050188"
  },
  "appId": "ttd/dotnet-process-app",
  "org": "ttd",
  "selfLinks": {
    "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b"
  },
  "visibleAfter": "2026-12-12T21:26:25.1381742Z",
  "process": {
    "status": "idle",
    "started": "2026-12-12T21:26:25.131028Z",
    "startEvent": "StartEvent_1",
    "ended": "2026-12-12T21:26:53.039194Z",
    "endEvent": "EndEvent_1"
  },
  "status": {
    "isArchived": true,
    "archived": "2026-12-12T21:26:53.039194Z",
    "isSoftDeleted": false,
    "isHardDeleted": false,
    "readStatus": "Read"
  },
  "data": [
    {
      "id": "9881e18d-7c5a-4974-bfe5-2cbdb0a47d90",
      "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
      "dataType": "skjema",
      "contentType": "application/json",
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJrlufd6Nxn_fzRn0cA",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/9881e18d-7c5a-4974-bfe5-2cbdb0a47d90"
      },
      "size": 178,
      "blobVersionId": "AaJsJrlufd6Nxn_fzRn0cA",
      "locked": false,
      "isRead": true,
      "tags": [],
      "fileScanResult": "NotApplicable",
      "references": [],
      "created": "2026-12-12T21:26:25.227069Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:46.894135Z",
      "lastChangedBy": "30001"
    },
    {
      "id": "4b63a3e2-486e-46e3-94c0-76043b45d337",
      "instanceGuid": "52ed00fa-b727-4a89-87d0-bd145e51113b",
      "dataType": "ref-data-as-pdf",
      "filename": "Kvittering.pdf",
      "contentType": "application/pdf",
      "blobStoragePath": "ttd/dotnet-process-app/52ed00fa-b727-4a89-87d0-bd145e51113b/data-elements/AaJsJtGUdVCIpIBE38oSbw",
      "selfLinks": {
        "platform": "https://platform.local.altinn.cloud/storage/api/v1/instances/530001/52ed00fa-b727-4a89-87d0-bd145e51113b/data/4b63a3e2-486e-46e3-94c0-76043b45d337"
      },
      "size": 602,
      "blobVersionId": "AaJsJtGUdVCIpIBE38oSbw",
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
      "created": "2026-12-12T21:26:53.076259Z",
      "createdBy": "991825827",
      "lastChanged": "2026-12-12T21:26:53.076259Z",
      "lastChangedBy": "991825827"
    }
  ],
  "created": "2026-12-12T21:26:25.1381742Z",
  "createdBy": "30001",
  "lastChanged": "2026-12-12T21:26:53.118309Z",
  "lastChangedBy": "991825827"
}
```

