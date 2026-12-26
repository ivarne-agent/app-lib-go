# M5: file validator `kun-a4` in `examples/form-app`

Done 2026-12-26. The planned example validator of A5 ([`design/m4.md`](../design/m4.md)), which
[`m4-attachments-result.md`](m4-attachments-result.md) left out because `examples/form-app` was owned by concurrent work.
No runtime package was changed; no runtime bug was found.

## What was built

- `examples/form-app/files.go`: the file validator `kun-a4`, registered by `registerFiles(a)` (one line in `main.go`)
  through the existing `a.FileValidator`. The plan only says "refuses a PNG not 595x842", so the check is the simplest one
  that name implies: a file the client sent as `image/png` must decode as a PNG of exactly 595 x 842 pixels (A4 at 72 dpi,
  portrait). Anything else sent as `image/png` (landscape, other size, not a PNG at all) is refused with one error issue,
  text key `vedlegg.ikke-a4`, parameters `filename`, `width`, `height`. Files of other content types (the PDFs the data type
  also allows) are not checked.
- `applicationmetadata.json`: new data type `vedlegg` (`taskIds [Task_1]`, `allowedContentTypes [application/pdf,
  image/png]`, `maxSize 1`, `maxCount 3`, `minCount 0`, `enabledFileValidators ["kun-a4"]`). The plan said `minCount 1`;
  it is 0 here so that the other smoke scripts of form-app, which submit with no attachment, keep passing.
- `Side1.json`: a `FileUpload` component `vedlegg` (id = data type id; `.pdf,.png`, 1 MB, 0 to 3 files, no data model
  binding). Texts `vedlegg.title`, `vedlegg.description`, `vedlegg.ikke-a4` in nb and en.
- `examples/form-app/files_test.go`: `TestKunA4` (A4 accepted; landscape, 10x10 and non-PNG refused; PDF not checked) and
  `TestFormAppRegistrationsMatchMetadata` (the real `App/` folder starts with the registration, and startup refuses
  `kun-a4` when it is not registered).
- `scripts/smoke-m5-file-validator.sh` (shellcheck clean): instantiates as user 30001 on 530001, uploads an A4 PNG and a
  PDF (200, element in the instance and in Storage), a landscape PNG and a text file called `image/png` (400, body checked,
  nothing stored), and hard deletes its instance.

## Results

`go build ./... && go vet ./... && go test ./...`: pass (32 packages with tests ok, none failing).

Smoke, minimal localtest stack, `scripts/run-example.sh` (form-app on 5005), `scripts/smoke-m5-file-validator.sh`: 10 PASS,
ALL PASS, instance hard deleted:

```
PASS 1: instantiate -> 201
PASS 2: upload an A4 PNG (595x842) -> 200
PASS 2: newDataElementId, element of vedlegg named a4.png in the instance
PASS 2: upload a PDF -> 200
PASS 2: Storage has a4.png and small.pdf
PASS 3: upload a landscape PNG (842x595) -> 400
PASS 3: title File validation failed, one issue: severity error, source kun-a4, text key vedlegg.ikke-a4, translated description
     issue: {'severity': 1, 'dataElementId': None, 'field': None, 'code': 'vedlegg.ikke-a4', 'description': 'Bildet må være en PNG på A4-størrelse, 595 x 842 piksler', 'source': 'kun-a4', 'customTextKey': 'vedlegg.ikke-a4', 'customTextParameters': {'filename': 'landscape.png', 'height': '595', 'width': '842'}}
PASS 4: upload text as image/png -> 400
PASS 4: one issue from kun-a4
PASS 5: Storage still has only a4.png and small.pdf
cleanup: instance b69852f6-3dd8-4d6e-b65c-bf243ba77d05 hard deleted
```

Regression runs on the same stack with the new metadata: `smoke-m1.sh` PASS, `smoke-m2.sh` PASS, `smoke-m3.sh` PASS,
`smoke-m4-attachments.sh` (expression-validation-test on 5006) PASS, 66 checks. `smoke-m0.sh` FAIL on 4 checks, all
`GET /altinn-app-frontend/altinn-app-frontend.{js,css}` 404 "This runtime has no frontend bundle": this machine has no
built `src/App/frontend/dist`, so it is environmental and unrelated to the change (not re-run against `origin/main`).

Everything started (stack, both app processes, registrations) was stopped; `docker ps` was empty afterwards.

## Not verified

- The browser (frontend upload component and how it shows the 400): not run, no frontend bundle on this machine.
- `smoke-m4-process.sh`, `smoke-m4-pdf.sh`, `smoke-m4-authz.sh`, `smoke-m4-token.sh`: not run (need fault injection or the
  full stack). `vedlegg` has `minCount 0`, so `process/next` is unaffected by design, but that is not tested.
- No handler level (HTTP) test of the upload through the example; the runtime's own refusal path is covered by
  `app/files_test.go` and `internal/api/attachments_test.go`, the example's by the unit test and the smoke script.
- The `vedlegg` data type is bound to `Task_1` only; PDF generation of the attachment list was not looked at.

## For docs/to-discuss.md

- The item "A file validator in `go-form-app`" of the Attachments section is done (`kun-a4`, with a smoke check on the
  minimal stack). What remains there: the browser check of the refusal message under the upload component.

## For docs/dotnet-oddities.md

Nothing new.
