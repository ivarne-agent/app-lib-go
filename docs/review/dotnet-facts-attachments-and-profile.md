# .NET facts: serving data elements, and whose profile the app fetches

Sources: altinn-studio `c2519eb667` (`src/App/backend/src/...`, abbreviated `Api/` = `Altinn.App.Api`, `Core/` = `Altinn.App.Core`),
altinn-storage `614192ce`, the Go module in this worktree (read only). Q1 was also run against the real .NET v9 reference app
(`docs/m1-reference/run-dotnet-reference.sh`, library 9.0.0-preview.15, localtest platform at `http://local.altinn.cloud:8000`),
with two extra data types added to the scratch copy of the reference app's `applicationmetadata.json` only. The app was
stopped and deregistered afterwards.

## Question 1: how does .NET serve a data element?

### Answer

The owner's "everything is forced as attachment" is **not** right; the review's B6 is right. .NET sends
`Content-Disposition: attachment` **only when the data element has a filename**. Without a filename there is no
`Content-Disposition` header at all, and the browser decides (`text/html` and `image/svg+xml` render inline). The
`Content-Type` is always the content type stored in the element metadata, never sniffed and never forced to
`application/octet-stream`. `X-Content-Type-Options: nosniff` and `Cache-Control: no-store,no-cache` are on every response
(global middleware); there is no CSP on this route. Neither the app nor Storage sets `inline` for a normal element.

An element **without** a filename can be created through the app: the multipart instantiation (`POST /instances` with a
binary part that has no `filename=`) stores it with no allowed-content-type check. The ordinary upload (`POST /data`)
refuses a missing filename. So "text/html without filename, served inline" is reachable in .NET too (shown by running, below).

### Evidence from source

`Api/Controllers/DataController.cs` `Get` (442-497): form data (`dataTypeObject.AppLogic?.ClassRef is not null`) goes to
`GetFormData`, everything else to `GetBinaryData`.

Binary path, `DataController.cs:877-907`: the app streams from Storage but builds its own response from the **element
metadata** it read from the instance, not from Storage's response headers:

```csharp
Stream dataStream = await _dataClient.GetBinaryData(...);
...
return File(dataStream, dataElement.ContentType, dataElement.Filename);   // line 907
```

ASP.NET Core's `File(stream, contentType, fileDownloadName)` sets `Content-Disposition: attachment; filename=...;
filename*=UTF-8''...` when `fileDownloadName` is non-empty and sets none when it is null or empty (framework behaviour;
confirmed by runs G1 and G3 below).

Form-data path, `DataController.cs:922-965`: `return Ok(appModel);` (line 964): JSON/XML through the output formatter,
`application/json; charset=utf-8`, no `Content-Disposition` (run G5).

Global headers, `Api/Infrastructure/Middleware/SecurityHeadersMiddleware.cs:33-38`, installed by
`Api/Extensions/WebApplicationBuilderExtensions.cs:24` (`app.UseDefaultSecurityHeaders()`, reached from the template's
`Program.cs` through `UseAltinnAppCommonConfiguration`):

```csharp
context.Response.Headers.Append("X-Frame-Options", "deny");
context.Response.Headers.Append("X-Content-Type-Options", "nosniff");
context.Response.Headers.Append("X-XSS-Protection", "0");
context.Response.Headers.Append("Referrer-Policy", "no-referrer");
context.Response.Headers.Append("Cache-Control", "no-store,no-cache");
```

A CSP is set only by `HomeController.cs:243` (index page). Nothing else in `Api/` or `Core/` sets `Content-Disposition` on a
response (the other grep hits parse request headers or build outgoing multipart/eFormidling requests).

Storage's own GET, altinn-storage `src/Storage/Controllers/DataController.cs:391-443`:

```csharp
if (dataElement.BlobStoragePath.StartsWith("ondemand")) {                    // 391-406
    var contentDispositionHeader = new ContentDispositionHeaderValue("inline");
    ...  return File(onDemandStream, dataElement.ContentType);
}
...
// Migrated Altinn 2 Websa main forms should be shown inline in the browser    // 427-441
if (instance.AppId.Contains(@"/a2-") && dataElement.DataType == "ref-data-as-pdf" && dataElement.ContentType == "text/html") { "inline" ... }
return File(dataStream, dataElement.ContentType, dataElement.Filename);       // 443
```

Storage also sends `attachment` when there is a filename and nothing when there is none; `inline` only for on-demand
(app-generated PDF) blobs and migrated Altinn 2 HTML. Storage sets no `nosniff` (grep over `src`). The app does **not** copy
any Storage response header: `DataClient.GetBinaryData` (`Core/Infrastructure/Clients/Storage/DataClient.cs:215-247`) returns
only the body stream, and `GetBinaryData` above uses `dataElement.ContentType`/`Filename` from the instance. An on-demand
element is therefore served by the app as `attachment` when it has a filename (Storage's `inline` is lost).

### What can be stored

- `POST .../data` with a binary type (`DataController.PostImpl`, ~330-350) goes through
  `DataRestrictionValidation.CompliesWithDataRestrictions` (`Api/Helpers/RequestHandling/DataRestrictionValidation.cs`). It
  requires a `Content-Disposition` header (29-39), a valid filename (58), a filename with an extension (71-82) and a size within
  `maxSize`. Then, **only if the data type lists `allowedContentTypes`** (line 89: `AllowedContentTypes == null || Count == 0`
  returns success), it checks that the MIME type derived from the file extension (`MimeTypeMap`: `.html` = `text/html`,
  `.svg` = `image/svg+xml`) equals the request `Content-Type`, unless that is `application/octet-stream` (112), and that the
  content type is in the list or the list contains `application/octet-stream` (129-130). There is **no content sniffing**; the
  body is not looked at. The element is stored with the request's `Content-Type` and the header's filename.
- File analysis/validation: `Core/Internal/Files/FileService.cs:19-45` runs analysers and validators only if the data type has
  `enabledFileAnalysers` / `enabledFileValidators`. The library registers **no** analyser or validator itself
  (`ServiceCollectionExtensions.cs:397-401` registers only the validation service and the factories); apps add their own. Default: none.
- Multipart instantiation, `Api/Controllers/InstancesController.cs:2054-2105`: for a part without `appLogic` only
  `RunFileAnalysisAndValidation` runs (nothing by default), then
  `AddBinaryDataElement(dataType.Id, part.ContentType, part.FileName, part.Bytes)`. `MultipartRequestReader.cs:74-100` leaves
  `FileName` null when the part has no `filename`. No `allowedContentTypes` check, no filename check.
- Storage accepts anything: `DataType.AllowedContentTypes` is only a model property (`Storage.Interface/Models/DataType.cs:37`),
  no Storage controller reads it (grep). Storage's POST takes content type and filename from the request as given.
- Template default (`src/App/template/v9/src/App/config/applicationmetadata.json:7-33`): `ref-data-as-pdf` with
  `allowedContentTypes: ["application/pdf"]`, and `model` with `application/xml` plus `appLogic`. `POST /data` refuses
  `text/html` for a type like `ref-data-as-pdf` (U4). A custom attachment type without `allowedContentTypes` accepts
  `text/html`, `image/svg+xml` and anything else with any extension (U1, U2). The list is checked against the declared content
  type and the extension only, so `x.pdf` sent as `application/pdf` can hold HTML (U6); it is served as `application/pdf`,
  which `nosniff` keeps from rendering as HTML.

### Empirical output (running .NET reference app, tokens redacted)

Setup: user 30001 bearer token from `/Home/GetTestUserToken/30001`; app
`http://local.altinn.cloud:8000/ttd/dotnet-form-app`; two data types added in the scratch `applicationmetadata.json` only:
`attachment` (no `allowedContentTypes`) and `pdfonly` (`["application/pdf"]`). Instance A `530001/0b4bddc0-...`, instance B
`530001/761f0554-...`. Raw output of every call is at the end of this file.

| # | Request | Result |
|---|---|---|
| U1 | `POST /data?dataType=attachment`, `Content-Type: text/html`, `Content-Disposition: attachment; filename=t.html` | 201, element `"filename":"t.html","contentType":"text/html"` |
| U2 | same, `image/svg+xml`, `t.svg` | 201 |
| U3 | same as U1 without `Content-Disposition` | 400 `The request must include a Content-Disposition header` |
| U4 | `dataType=pdfonly`, `text/html`, `t.html` | 400 `Invalid content type: text/html ... Permitted content types include: application/pdf` |
| U5 | `dataType=pdfonly`, `application/octet-stream`, `t.pdf` | 400 |
| U6 | `dataType=pdfonly`, `application/pdf`, `t.pdf`, HTML body | 201 (stored body is HTML) |
| M1 | `POST /instances` multipart: part `instance` (JSON) plus part `attachment` sent as `curl -F 'attachment=<t.html;type=text/html'` (no `filename=`) | 201, element `"dataType":"attachment","filename":null,"contentType":"text/html"` |

Downloads (`curl -i -H 'Authorization: Bearer <TOKEN>'`; bodies are the 54-byte test HTML/SVG):

```
G1  GET {app}/instances/530001/0b4bddc0-.../data/fa4363d4-...   (text/html, filename t.html)
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Cache-Control: no-store,no-cache
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer
Content-Disposition: attachment; filename=t.html; filename*=UTF-8''t.html

G2  (image/svg+xml, filename t.svg)
Content-Type: image/svg+xml
Content-Disposition: attachment; filename=t.svg; filename*=UTF-8''t.svg      (other headers as G1)

G3  GET {app}/instances/530001/761f0554-.../data/b3f719cf-...   (text/html, filename null)
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Cache-Control: no-store,no-cache
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer
                                  <-- no Content-Disposition: the browser renders it inline

G4  (application/pdf, filename t.pdf, HTML body)
Content-Type: application/pdf
Content-Disposition: attachment; filename=t.pdf; filename*=UTF-8''t.pdf

G5  GET {app}/.../data/bb81e0a5-...   (form data "skjema")
Content-Type: application/json; charset=utf-8        (no Content-Disposition; the five security headers; chunked)

G6  Storage directly: GET http://local.altinn.cloud:8000/storage/api/v1/instances/530001/761f0554-.../data/b3f719cf-...   (filename null)
Content-Type: text/html
ETag: "AaJXGYERfEqYaBjteQ1tAw"
Instance-Version: 6
Process-State-Version: 4
                                  <-- no Content-Disposition, no nosniff, no Cache-Control

G7  Storage directly, filename t.html
Content-Type: text/html
Content-Disposition: attachment; filename=t.html; filename*=UTF-8''t.html
```

The app response carries none of Storage's `ETag`, `Instance-Version`, `Process-State-Version` (G3 vs G6): the app builds its own response.

Verified by running: U1-U6, M1, G1-G7. Read from source only: the ASP.NET `File(...)` rule for an empty name (consistent
with G1 vs G3), Storage's `inline` cases (on-demand and Altinn 2 HTML: not exercised), the `PUT /data` path.

### What Go does today (`internal/api/data.go:338-352`, read only)

```go
ct := c.ContentType
if ct == "" { ct = el.ContentType }
if el.Filename != "" {
    w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": el.Filename}))
}
writeBytes(w, http.StatusOK, ct, c.Bytes)
```

plus `securityHeaders` (`internal/api/api.go:166-174`: `X-Frame-Options`, `X-Content-Type-Options: nosniff`, `X-XSS-Protection`,
`Referrer-Policy`, `Cache-Control: no-store,no-cache`, `Request-Context`) on every response.

Differences to .NET for a binary data element GET:

1. **None in the case that matters for B6**: attachment with a filename, no `Content-Disposition` without one, `nosniff` and
   `no-store` always. Go is exactly as exposed as .NET to an element without filename.
2. `Content-Type`: Go uses the content type Storage returned and falls back to the element's; .NET always uses the element's.
   Same in practice (Storage answers with the element's type), but Go echoes a Storage header .NET ignores.
3. `Content-Disposition` format: .NET always sends both `filename=` and `filename*=UTF-8''...`. Go's `mime.FormatMediaType` gives
   `attachment; filename=t.html`; with a space `filename="a b.pdf"`; with non-ASCII only `filename*=utf-8''bl%C3%A5.html` (checked by
   running Go in the scratch directory). Browsers handle all of them; a client that parses only `filename=` would miss a non-ASCII name.
4. Go reads the whole blob into memory (`c.Bytes`) before writing; .NET streams it.
5. .NET calls `UpdateReadStatus(..., "read")` for callers who are not the service owner (`DataController.cs:891-903`); the Go GET
   handler does not (no read-status update anywhere in `internal/api`). Separate from this question.
6. Upload restrictions were not compared here (not asked).

### Recommendation for Go

Do not copy the .NET gap, and do not "force attachment" for everything either (that would break inline PDF and image viewing that
.NET users never had to give up). Send `Content-Disposition: attachment` for every binary element whose stored content type is not on a small
inline allowlist (`application/pdf`, `image/png`, `image/jpeg`, `image/gif`, `image/webp`, `text/plain`), with a fallback name when the
element has none, so `text/html`, `image/svg+xml` and unknown types can never run on the app origin; keep `nosniff`, keep the stored
`Content-Type`, and emit both `filename=` and `filename*=` like .NET. If the owner wants strict parity instead, B6 already is parity and only point 3 differs.

## Question 2: whose profile does the app fetch?

### Answer

Not only the caller's own. In both .NET and Go there is one call site that fetches **another user's** profile by user id with the
caller's token: the active-instances list resolves `lastChangedBy` (the user id of whoever last changed each instance) to a display
name. The other .NET sites fetch the caller's own profile, or other people's profiles by **SSN** or **UUID** (separate cache keys; features
Go does not have). So in Go today the profile of user X, fetched with caller A's token, can be served to caller B for up to 540 s. Only
`Party.Name` leaves the app on that path. Whether that matters depends on whether Profile gives different callers different answers for the same user id
(or refuses some callers); nothing in the app suggests so, but the real Profile's authorization for `GET users/{id}` is not in the available
sources and localtest is permissive. **Source only; nothing run for Q2.**

Because the condition for the doc comment ("only the caller's own profile") is not met, **no doc comment was added** to
`internal/platform/profile/profile.go`. Its `Cached` type already has a comment that states the key (user id alone) and calls it an open owner decision.

### .NET: every call site

`Core/Internal/Profile/IProfileClient.cs` has three overloads (user id, SSN, user UUID). All go through `ProfileClientCachingDecorator`,
keys `"User_UserId_"+id`, `"User_SSN_"+ssn`, `"User_UserUuid_"+uuid` (`Core/Infrastructure/Clients/Profile/ProfileClientCachingDecorator.cs:45,69,89`);
none contains the caller. The token is the caller's (`StorageAuthenticationMethod.CurrentUser()`, `ProfileClient.cs:48`, used at `94-95`, `136-137`, `175`).

| Site | Id fetched | Caller's own? | Trigger |
|---|---|---|---|
| `Core/Features/Auth/AuthenticationContext.cs:130,149` via `Authenticated.User.LoadDetails` / `LookupProfile` (`Authenticated.cs:310,325`) | `userId` claim of the token | **own** | any request needing user details (parties, bootstrap, home, authorization controllers) |
| `AuthenticationContext.cs:111` (`Authenticated.FromApp`, workflow-engine callback) | handed to the `App` auth type, which has no `LoadDetails` | unused | workflow callback |
| `Core/Features/Bootstrap/BootstrapGlobalService.cs:94-103` | user id of `HttpContext.User` | **own** | bootstrap-global / index |
| `Core/Helpers/UserHelper.cs:87` | `userContext.UserId` from claims | **own** | legacy `GetUserContext` |
| `Api/Controllers/InstancesController.cs:1483` (`GET instances/{party}/active`) | `int.TryParse(lastChangedBy)` per instance | **another user** (whoever last changed an instance the caller can list) | the caller's request, caller's token; only `Party.Name` goes into the response |
| `Core/Features/Signing/Services/SigningCallToActionService.cs:73` | SSN of the signee | **another person**, by SSN | a process step that sends a signing call to action, triggered by whoever advances the process; only the language is used |
| `Core/Features/Notifications/NotificationService.cs:427` (SSN of the instance owner) and `:446` (UUID) | instance owner | another person, or the caller when the caller is the owner; by SSN / UUID | instantiation notification; only the language is used |

### Go: every call site

`grep GetUserProfile` over non-test Go: three callers of `profile.Client`, all through `profile.NewCached` (`app/app.go:260`):

| Site | Id fetched | Caller's own? |
|---|---|---|
| `internal/platform/accessmanagement/details.go:95` (`LoadUserDetails` = `Authenticated.User.LoadDetails`) | `in.UserID`, the principal's | **own** |
| `internal/api/instances.go:128` (instantiate for a self-identified party: `ExternalIdentity`) | `p.UserID` | **own** |
| `internal/api/instances.go:414` (`displayName`, used by the active-instances list `instances.go:386-399`) | `lastChangedBy`, digits only | **another user**, with `p.Token` |

Go has no signing, notification or user-action code that fetches a profile.

### Conclusion

- "One cached profile per user id" does not leak a caller's own data to someone else, since every entry is the profile of the user whose id is the key, whichever token
  fetched it. It is **not** "caller's own profile only": `displayName` fetches other users' profiles with the caller's token, identical to .NET `InstancesController.cs:1483`.
  It is a problem only if Profile answers differently per caller, or refuses some callers who could then read the cached copy (they would see `Party.Name`).
  Untested.
- Features that would require keying by caller (or no caching): using profile fields that Profile may mask or filter per caller (phone, email, SSN in `Party`);
  returning another user's profile object itself (not just a name) to the browser; a signing, user-action or notification feature that fetches a signee's profile with the
  initiating user's token and shows more than a language; lookups by SSN or UUID (a different key space; .NET has them, Go does not).
  For `displayName` a separate name-only cache would avoid the question.

## Raw output: uploads (tokens redacted)

```
### U1 attachment html with filename
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Location: https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/fa4363d4-82f6-49bc-96da-7ce5e38ef7c5
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

{"id":"fa4363d4-82f6-49bc-96da-7ce5e38ef7c5","instanceGuid":"0b4bddc0-27c6-4a0a-979a-199f02620df6","dataType":"attachment","filename":"t.html","contentType":"text/html","blobStoragePath":"ttd/dotnet-form-app/0b4bddc0-27c6-4a0a-979a-199f02620df6/data-elements/AaJXGW2vds26OI0_LnB57w","selfLinks":{"apps":"https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/fa436
### U2 attachment svg with filename
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Location: https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/df784c06-e287-4650-82f9-1dc53280e894
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

{"id":"df784c06-e287-4650-82f9-1dc53280e894","instanceGuid":"0b4bddc0-27c6-4a0a-979a-199f02620df6","dataType":"attachment","filename":"t.svg","contentType":"image/svg+xml","blobStoragePath":"ttd/dotnet-form-app/0b4bddc0-27c6-4a0a-979a-199f02620df6/data-elements/AaJXGW3HcC24DMQ7FCIY7w","selfLinks":{"apps":"https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/df
### U3 attachment html NO Content-Disposition
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

[{"severity":1,"dataElementId":null,"field":null,"code":"ContentTypeNotAllowed","description":"Invalid data provided. Error: The request must include a Content-Disposition header","source":"DataRestrictionValidation"}]
### U4 pdfonly html
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

[{"severity":1,"dataElementId":null,"field":null,"code":"ContentTypeNotAllowed","description":"Invalid data provided. Error: Invalid content type: text/html. Please try another file. Permitted content types include: application/pdf","source":"DataRestrictionValidation"}]
### U5 pdfonly html as pdf name, ct octet
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

[{"severity":1,"dataElementId":null,"field":null,"code":"ContentTypeNotAllowed","description":"Invalid data provided. Error: Invalid content type: application/pdf. Please try another file. Permitted content types include: application/pdf","source":"DataRestrictionValidation"}]
### U6 pdfonly ct pdf filename t.pdf html body
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:13 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Location: https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/a7c3d435-b778-49a6-9d4d-929339a17951
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

{"id":"a7c3d435-b778-49a6-9d4d-929339a17951","instanceGuid":"0b4bddc0-27c6-4a0a-979a-199f02620df6","dataType":"pdfonly","filename":"t.pdf","contentType":"application/pdf","blobStoragePath":"ttd/dotnet-form-app/0b4bddc0-27c6-4a0a-979a-199f02620df6/data-elements/AaJXGW4QfOSIH1uO5JLH9w","selfLinks":{"apps":"https://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/a7c
```

## Raw output: downloads (tokens redacted)

```
### G1 APP html with filename
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/fa4363d4-82f6-49bc-96da-7ce5e38ef7c5
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Date: Tue, 08 Dec 2026 19:20:23 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer
Content-Disposition: attachment; filename=t.html; filename*=UTF-8''t.html

<html><body><script>alert(1)</script>hi</body></html>

### G2 APP svg with filename
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/df784c06-e287-4650-82f9-1dc53280e894
HTTP/1.1 200 OK
Content-Length: 72
Content-Type: image/svg+xml
Date: Tue, 08 Dec 2026 19:20:23 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer
Content-Disposition: attachment; filename=t.svg; filename*=UTF-8''t.svg

<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>

### G3 APP html, filename null (multipart instantiation)
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/761f0554-a128-4b72-beda-11f24aea48ba/data/b3f719cf-da70-4dd8-996c-cf8d135d63e4
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Date: Tue, 08 Dec 2026 19:20:23 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

<html><body><script>alert(1)</script>hi</body></html>

### G4 APP pdf-typed element holding html bytes
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/a7c3d435-b778-49a6-9d4d-929339a17951
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: application/pdf
Date: Tue, 08 Dec 2026 19:20:23 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer
Content-Disposition: attachment; filename=t.pdf; filename*=UTF-8''t.pdf

<html><body><script>alert(1)</script>hi</body></html>

### G5 APP form data element
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/ttd/dotnet-form-app/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/bb81e0a5-fccc-4baa-b231-7b840759fc9b
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Tue, 08 Dec 2026 19:20:23 GMT
Server: Kestrel
Cache-Control: no-store,no-cache
Transfer-Encoding: chunked
Request-Context: appId=
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: no-referrer

{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"varer":null}

### G6 STORAGE html filename null
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/storage/api/v1/instances/530001/761f0554-a128-4b72-beda-11f24aea48ba/data/b3f719cf-da70-4dd8-996c-cf8d135d63e4
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Date: Tue, 08 Dec 2026 19:20:24 GMT
Server: Kestrel
ETag: "AaJXGYERfEqYaBjteQ1tAw"
Instance-Version: 6
Process-State-Version: 4

<html><body><script>alert(1)</script>hi</body></html>

### G7 STORAGE html with filename
$ curl -i -H 'Authorization: Bearer <TOKEN>' http://local.altinn.cloud:8000/storage/api/v1/instances/530001/0b4bddc0-27c6-4a0a-979a-199f02620df6/data/fa4363d4-82f6-49bc-96da-7ce5e38ef7c5
HTTP/1.1 200 OK
Content-Length: 54
Content-Type: text/html
Date: Tue, 08 Dec 2026 19:20:24 GMT
Server: Kestrel
ETag: "AaJXGW2vds26OI0_LnB57w"
Instance-Version: 8
Process-State-Version: 4
Content-Disposition: attachment; filename=t.html; filename*=UTF-8''t.html

<html><body><script>alert(1)</script>hi</body></html>

```
