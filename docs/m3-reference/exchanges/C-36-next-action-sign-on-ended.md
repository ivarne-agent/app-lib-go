# C-26 PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb

Run C, step `C-36-next-action-sign-on-ended`, proxy seq 1104, started 22:28:03.088, took 3 ms, status **409**, auth: user JWT.

## Request

`PUT /ttd/dotnet-process-app/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906/process/next?language=nb` (Host `local.altinn.cloud:8000`)

```
accept: */*
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
content-length: 17
content-type: application/json
traceparent: 00-f0fa50a194c17b811796171ffd745435-b2f71a5ed57b72a3-01
user-agent: curl/8.18.0
x-forwarded-for: 10.89.1.1
x-forwarded-host: local.altinn.cloud:8000
x-forwarded-proto: http
```

```json
{
  "action": "sign"
}
```


## Response: 409

```
cache-control: no-store,no-cache
content-type: application/problem+json; charset=utf-8
date: Sat, 12 Dec 2026 21:28:02 GMT
referrer-policy: no-referrer
request-context: appId=
server: Kestrel
x-content-type-options: nosniff
x-frame-options: deny
x-xss-protection: 0
```

```json
{
  "status": 409,
  "detail": "Process is ended.",
  "validationIssues": null
}
```


## Calls while handling it (1)

Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the start of the incoming request.

| seq | +ms | ms | from -> to | method | URL | auth | status |
|---|---|---|---|---|---|---|---|
| 1105 | 1 | 1 | App -> Storage | GET | `/storage/api/v1/instances/{p}/{g}` | user JWT | 200 |

## Call details

### seq 1105: App -> Storage: GET /storage/api/v1/instances/530001/54ca8e5a-d419-40c0-a157-6ee48c30e906

+1 ms, took 1.4 ms, target `http://local.altinn.cloud:8000`, auth: user JWT

Request headers:
```
accept: application/json, application/xml
authorization: Bearer <JWT header.payload.<sig>> claims {"sub": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001", "sid": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "iss": "http://local.altinn.cloud:8000/authentication/api/v1/openid/", "urn:altinn:party:uuid": "00000000-0000-0000-0000-000000530001", "jti": "f43aed79-f0cd-4bd1-bd52-1a73bbad2a6d", "urn:altinn:partyid": 530001, "urn:altinn:userid": "30001", "urn:altinn:username": "GunnarSkjema", "originaliss": "idporten", "acr": "idporten-loa-substantial", "actual_iss": "localtest", "urn:altinn:authlevel": 3, "amr": ["TestID"], "urn:altinn:authenticatemethod": "IdportenTestId", "auth_time": 1797110882, "scope": "openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read", "nbf": 1797110882, "exp": 1797112682, "iat": 1797110882}
ocp-apim-subscription-key: retrieved from environment at runtime
request-id: |f0fa50a194c17b811796171ffd745435.0dd36899981ad218.
traceparent: 00-f0fa50a194c17b811796171ffd745435-0dd36899981ad218-01
```

Response **200**, content-type `application/json; charset=utf-8`:

(2330 bytes, JSON, same kind shown in full in C-01-create.md)

