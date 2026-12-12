package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/validation"
)

// withAttachments adds attachment data types to the fixture app: vedlegg (Task_1, pdf/png, 1 MB, 1..3), fritt (no
// restrictions, no task), annen (bound to a task the instance is not in), and the ones a test passes.
func withAttachments(extra ...map[string]any) func(map[string]any) {
	return func(m map[string]any) {
		dts := m["dataTypes"].([]any)
		dts = append(dts,
			map[string]any{"id": "vedlegg", "taskIds": []any{"Task_1"}, "allowedContentTypes": []any{"application/pdf", "image/png"},
				"maxSize": 1, "minCount": 1, "maxCount": 3},
			map[string]any{"id": "fritt"},
			map[string]any{"id": "annen", "taskIds": []any{"Task_9"}},
			map[string]any{"id": "ref-data-as-pdf", "allowedContentTypes": []any{"application/pdf"}},
		)
		for _, e := range extra {
			dts = append(dts, e)
		}
		m["dataTypes"] = dts
	}
}

// upload is a request with a raw body and the headers given; the rest is a browser request as e.do makes it.
type upload struct {
	method, path string
	body         io.Reader
	headers      map[string]string
	length       int64 // -1 for chunked; 0 takes the length of the body
}

func (e *platformEnv) send(u upload) *httptest.ResponseRecorder {
	e.t.Helper()
	tok := e.token()
	r := httptest.NewRequest(u.method, base+u.path, u.body)
	r.Host = "local.altinn.cloud:8000"
	if u.length != 0 {
		r.ContentLength = u.length
	}
	for k, v := range u.headers {
		r.Header.Set(k, v)
	}
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: tok})
	cookies, header := e.xsrf()
	for _, ck := range cookies {
		r.AddCookie(ck)
	}
	r.Header.Set("X-XSRF-TOKEN", header)
	w := httptest.NewRecorder()
	before := len(e.store.Record())
	e.handler.ServeHTTP(w, r)
	e.assertStorageTokens(u.method+" "+u.path, before, tok)
	return w
}

const pdfBody = "%PDF-1.4 a small file"

// postFile uploads content as the frontend does: Content-Type of the file, Content-Disposition with the
// encodeURIComponent'd name, no quotes.
func (e *platformEnv) postFile(guid, dataType, encodedName, contentType, content string) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.send(upload{method: "POST", path: "/instances/530001/" + guid + "/data/" + dataType + "?language=nb",
		body: strings.NewReader(content), headers: map[string]string{"Content-Type": contentType, "Content-Disposition": "attachment; filename=" + encodedName}})
}

func (e *platformEnv) instanceData(guid string) []instance.DataElement {
	e.t.Helper()
	in, err := e.store.GetInstance(e.ctx(), "530001/"+guid)
	if err != nil {
		e.t.Fatal(err)
	}
	return in.Data
}

func countOps(e *platformEnv, op string) int {
	n := 0
	for _, c := range e.store.Record() {
		if c.Op == op {
			n++
		}
	}
	return n
}

func TestUploadLikeTheFrontend(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, _ := e.instantiate()
	w := e.postFile(guid, "vedlegg", "Mitt%20vedlegg%20%C3%A6%2B%25.pdf", "application/pdf", pdfBody)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	got := decode(t, w.Body.Bytes())
	for _, k := range []string{"newDataElementId", "instance", "validationIssues", "newDataModels"} {
		if _, ok := got[k]; !ok {
			t.Errorf("response has no %s: %v", k, got)
		}
	}
	id := got["newDataElementId"].(string)
	if !isGUID(id) {
		t.Fatalf("newDataElementId %q", id)
	}
	sameJSON(t, "validationIssues", got["validationIssues"], []any{})
	sameJSON(t, "newDataModels", got["newDataModels"], []any{})
	var found map[string]any
	for _, d := range got["instance"].(map[string]any)["data"].([]any) {
		if d.(map[string]any)["id"] == id {
			found = d.(map[string]any)
		}
	}
	if found == nil || found["filename"] != "Mitt vedlegg æ+%.pdf" || found["dataType"] != "vedlegg" || found["contentType"] != "application/pdf" {
		t.Errorf("element in the response: %v", found)
	}
	content, ct := e.stored(guid, id)
	if content != pdfBody || ct != "application/pdf" {
		t.Errorf("stored %q as %s", content, ct)
	}
	if els := e.instanceData(guid); !slices.ContainsFunc(els, func(d instance.DataElement) bool { return d.ID == id && d.Filename == "Mitt vedlegg æ+%.pdf" }) {
		t.Errorf("Storage has %+v", els)
	}
	// The hooks ran with the upload as an element change, not as changed form data.
	last := e.hooks.written[len(e.hooks.written)-1]
	if len(last.Changed) != 0 || len(last.Elements) != 1 || last.Elements[0].Kind != api.ElementCreated || last.Elements[0].DataElement.ID != id {
		t.Errorf("hooks got %+v", last)
	}

	// The alias route.
	w = e.send(upload{method: "POST", path: "/instances/530001/" + guid + "/data/type/vedlegg", body: strings.NewReader(pdfBody),
		headers: map[string]string{"Content-Type": "application/pdf", "Content-Disposition": `attachment; filename="b.pdf"`}})
	if w.Code != 200 {
		t.Fatalf("alias: %d %s", w.Code, w.Body)
	}
}

func TestUploadRefusals(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(e *platformEnv, guid string)
		u       func(guid string) upload
		status  int
		title   string
		code    string // uploadValidationIssues[0].code
	}{
		{name: "no Content-Disposition", u: func(g string) upload { return file(g, "vedlegg", "", "application/pdf", pdfBody) }, status: 400, title: "File validation failed", code: "ContentTypeNotAllowed"},
		{name: "Content-Length above maxSize", u: func(g string) upload {
			u := file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", pdfBody)
			u.length = 1024*1024 + 1
			return u
		}, status: 400, title: "File validation failed", code: "DataElementTooLarge"},
		{name: "no file name", u: func(g string) upload { return file(g, "vedlegg", "attachment", "application/pdf", pdfBody) }, status: 400, title: "File validation failed", code: "MissingFileName"},
		{name: "no dot", u: func(g string) upload {
			return file(g, "vedlegg", "attachment; filename=abc", "application/pdf", pdfBody)
		}, status: 400, title: "File validation failed", code: "InvalidFileNameFormat"},
		{name: "no Content-Type", u: func(g string) upload { return file(g, "vedlegg", "attachment; filename=a.pdf", "", pdfBody) }, status: 400, title: "File validation failed", code: "InvalidFileNameFormat"},
		{name: "type does not match the extension", u: func(g string) upload { return file(g, "vedlegg", "attachment; filename=a.pdf", "image/png", pdfBody) }, status: 400, title: "File validation failed", code: "InvalidFileNameFormat"},
		{name: "Content-Type with parameters never matches (A19)", u: func(g string) upload {
			return file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf; x=y", pdfBody)
		}, status: 400, title: "File validation failed", code: "InvalidFileNameFormat"},
		{name: "type not allowed", u: func(g string) upload { return file(g, "vedlegg", "attachment; filename=a.txt", "text/plain", "x") }, status: 400, title: "File validation failed", code: "ContentTypeNotAllowed"},
		{name: "octet-stream passes the match but not the allowed list", u: func(g string) upload {
			return file(g, "vedlegg", "attachment; filename=a.pdf", "application/octet-stream", pdfBody)
		}, status: 400, title: "File validation failed", code: "ContentTypeNotAllowed"},
		{name: "empty file", u: func(g string) upload { return file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", "") }, status: 400, title: "Invalid data"},
		{name: "chunked body above maxSize", u: func(g string) upload {
			u := file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", strings.Repeat("x", 1024*1024+10))
			u.length = -1
			return u
		}, status: 413, title: "Request too large"},
		{name: "unknown data type", u: func(g string) upload {
			return file(g, "nope", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 400, title: "Data Type Not Found"},
		{name: "form data type", u: func(g string) upload {
			return file(g, "skjema", "attachment; filename=a.json", "application/json", "{}")
		}, status: 501, title: "Not Implemented"},
		{name: "the generated PDF", u: func(g string) upload {
			return file(g, "ref-data-as-pdf", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 403, title: "Forbidden"},
		{name: "another task", u: func(g string) upload {
			return file(g, "annen", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 409, title: "Conflict with Current Task"},
		{name: "max count", prepare: func(e *platformEnv, g string) {
			for range 3 {
				if w := e.send(file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", pdfBody)); w.Code != 200 {
					e.t.Fatalf("%d %s", w.Code, w.Body)
				}
			}
		}, u: func(g string) upload {
			return file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 409, title: "Max Count Exceeded"},
		{name: "user create disallowed", u: func(g string) upload {
			return file(g, "kunorg", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 400, title: "User Create Disallowed"},
		{name: "not a contributor", u: func(g string) upload {
			return file(g, "bidrag", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 403, title: "Forbidden"},
		{name: "process is moving", prepare: func(e *platformEnv, g string) {
			in, _ := e.store.GetInstance(e.ctx(), "530001/"+g)
			st := *in.Process
			st.Status = instance.ProcessStatusProcessing
			if _, err := e.store.UpdateProcess(e.ctx(), "530001/"+g, st); err != nil {
				e.t.Fatal(err)
			}
		}, u: func(g string) upload {
			return file(g, "vedlegg", "attachment; filename=a.pdf", "application/pdf", pdfBody)
		}, status: 409, title: "Instance mutation blocked."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newPlatformEnv(t, platformOpts{metadata: withAttachments(
				map[string]any{"id": "kunorg", "appLogic": map[string]any{"disallowUserCreate": true}},
				map[string]any{"id": "bidrag", "allowedContributors": []any{"org:ttd"}},
			)})
			guid, _ := e.instantiate()
			if tc.prepare != nil {
				tc.prepare(e, guid)
			}
			before := countOps(e, "CreateData")
			w := e.send(tc.u(guid))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			p := problemOf(t, w)
			if p["title"] != tc.title {
				t.Errorf("title %v, want %q (%v)", p["title"], tc.title, p)
			}
			if tc.code != "" {
				issues, _ := p["uploadValidationIssues"].([]any)
				if len(issues) != 1 || issues[0].(map[string]any)["code"] != tc.code || issues[0].(map[string]any)["source"] != "DataRestrictionValidation" {
					t.Errorf("uploadValidationIssues %v, want one with code %s", p["uploadValidationIssues"], tc.code)
				}
			}
			if countOps(e, "CreateData") != before {
				t.Error("a refused upload was stored")
			}
		})
	}
}

func file(guid, dataType, disposition, contentType, content string) upload {
	h := map[string]string{}
	if disposition != "" {
		h["Content-Disposition"] = disposition
	}
	if contentType != "" {
		h["Content-Type"] = contentType
	}
	return upload{method: "POST", path: "/instances/530001/" + guid + "/data/" + dataType, body: bytes.NewReader([]byte(content)), headers: h}
}

// TestAttachmentRoutesReadStorageFirst: a caller Storage refuses gets Storage's answer before anything else is looked
// at, the body included.
func TestAttachmentRoutesReadStorageFirst(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	e.store.Fail = func(op string) error {
		return &httpx.Error{Method: "GET", URL: op, Status: http.StatusForbidden}
	}
	for _, u := range []upload{
		file(guid, "nope", "", "", ""),
		{method: "DELETE", path: "/instances/530001/" + guid + "/data/" + el},
		{method: "PUT", path: "/instances/530001/" + guid + "/data/" + el + "/tags", body: strings.NewReader("not json"),
			headers: map[string]string{"Content-Type": "application/json"}},
	} {
		before := len(e.store.Record())
		w := e.send(u)
		if w.Code != 403 {
			t.Errorf("%s %s: %d %s", u.method, u.path, w.Code, w.Body)
		}
		if calls := e.store.Record()[before:]; len(calls) != 1 || calls[0].Op != "GetInstance" {
			t.Errorf("%s: Storage calls %v", u.method, calls)
		}
	}
}

// fileHooks adds a file checker to the recording hooks.
type fileHooks struct {
	*recordingHooks
	check func(api.UploadedFile) ([]validation.Issue, error)
	got   []api.UploadedFile
}

func (h *fileHooks) CheckFile(_ context.Context, f api.UploadedFile) ([]validation.Issue, error) {
	h.got = append(h.got, f)
	return h.check(f)
}

func TestUploadFileValidators(t *testing.T) {
	h := &fileHooks{recordingHooks: &recordingHooks{}}
	e := newPlatformEnv(t, platformOpts{hooks: h, metadata: withAttachments(
		map[string]any{"id": "sjekket", "enabledFileAnalysers": []any{"mime"}, "enabledFileValidators": []any{"kun-pdf"}},
	), files: map[string]string{"config/texts/resource.nb.json": `{"language":"nb","resources":[{"id":"kun.pdf","value":"Bare PDF"}]}`}})
	guid, _ := e.instantiate()

	h.check = func(f api.UploadedFile) ([]validation.Issue, error) {
		i := validation.Error("", "kun.pdf").WithCode("NotPdf")
		i.Source = "kun-pdf"
		return []validation.Issue{i}, nil
	}
	w := e.postFile(guid, "sjekket", "a.png", "image/png", "png")
	if w.Code != 400 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	p := problemOf(t, w)
	issues := p["uploadValidationIssues"].([]any)
	if p["title"] != "File validation failed" || p["detail"] != "File validation failed" || len(issues) != 1 ||
		issues[0].(map[string]any)["description"] != "Bare PDF" || issues[0].(map[string]any)["source"] != "kun-pdf" || issues[0].(map[string]any)["code"] != "NotPdf" {
		t.Errorf("problem %v", p)
	}
	if len(h.got) != 1 || h.got[0].Filename != "a.png" || string(h.got[0].Content) != "png" || h.got[0].ContentType != "image/png" ||
		!slices.Equal(h.got[0].Analysers, []string{"mime"}) || !slices.Equal(h.got[0].Validators, []string{"kun-pdf"}) || h.got[0].Language != "nb" {
		t.Errorf("checker got %+v", h.got)
	}

	h.check = func(api.UploadedFile) ([]validation.Issue, error) { return nil, nil }
	if w := e.postFile(guid, "sjekket", "a.pdf", "application/pdf", pdfBody); w.Code != 200 {
		t.Errorf("accepted: %d %s", w.Code, w.Body)
	}
	h.check = func(api.UploadedFile) ([]validation.Issue, error) { return nil, errors.New("boom") }
	if w := e.postFile(guid, "sjekket", "a.pdf", "application/pdf", pdfBody); w.Code != 500 {
		t.Errorf("failing hook: %d %s", w.Code, w.Body)
	}
	// A data type without analysers and validators does not call the checker.
	n := len(h.got)
	if w := e.postFile(guid, "fritt", "a.pdf", "application/pdf", pdfBody); w.Code != 200 || len(h.got) != n {
		t.Errorf("fritt: %d, checker calls %d", w.Code, len(h.got)-n)
	}
}

func TestUploadValidatesOnlyWithIgnoredValidators(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, _ := e.instantiate()
	var runs []api.DataWork
	e.hooks.onValidate = func(_ context.Context, w api.DataWork, _ func(string) bool) (api.ValidatorRun, error) {
		runs = append(runs, w)
		return api.ValidatorRun{Sources: []string{"task-Task_1-1"}}, nil
	}
	if w := e.postFile(guid, "vedlegg", "a.pdf", "application/pdf", pdfBody); w.Code != 200 || len(runs) != 0 {
		t.Fatalf("without ignoredValidators: %d, %d runs", w.Code, len(runs))
	}
	w := e.send(upload{method: "POST", path: "/instances/530001/" + guid + "/data/vedlegg?ignoredValidators=Required", body: strings.NewReader(pdfBody),
		headers: map[string]string{"Content-Type": "application/pdf", "Content-Disposition": "attachment; filename=a.pdf"}})
	if w.Code != 200 || len(runs) != 1 {
		t.Fatalf("with ignoredValidators: %d, %d runs: %s", w.Code, len(runs), w.Body)
	}
	if !runs[0].Incremental() || len(runs[0].Elements) != 1 {
		t.Errorf("validation work %+v", runs[0])
	}
	got := decode(t, w.Body.Bytes())["validationIssues"].([]any)
	var sources []string
	for _, s := range got {
		sources = append(sources, s.(map[string]any)["source"].(string))
	}
	// Required is ignored; the data count validators are not incremental and do not run.
	if slices.Contains(sources, "Required") || slices.ContainsFunc(sources, func(s string) bool { return strings.Contains(s, "Default") }) ||
		!slices.Contains(sources, "task-Task_1-1") {
		t.Errorf("sources %v", sources)
	}
}

func TestDeleteData(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments(
		map[string]any{"id": "beholdes", "appLogic": map[string]any{"disallowUserDelete": true}},
	)})
	guid, resp := e.instantiate()
	skjema := dataElementID(t, resp)
	up := decode(t, e.postFile(guid, "vedlegg", "a.pdf", "application/pdf", pdfBody).Body.Bytes())
	id := up["newDataElementId"].(string)

	del := func(id string) *httptest.ResponseRecorder {
		return e.send(upload{method: "DELETE", path: "/instances/530001/" + guid + "/data/" + id + "?language=nb"})
	}
	w := del(id)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	got := decode(t, w.Body.Bytes())
	sameJSON(t, "validationIssues", got["validationIssues"], []any{})
	sameJSON(t, "newDataModels", got["newDataModels"], []any{})
	for _, d := range got["instance"].(map[string]any)["data"].([]any) {
		if d.(map[string]any)["id"] == id {
			t.Error("the deleted element is still in the response")
		}
	}
	if slices.ContainsFunc(e.instanceData(guid), func(d instance.DataElement) bool { return d.ID == id }) {
		t.Error("the element is still in Storage")
	}
	last := e.hooks.written[len(e.hooks.written)-1]
	if len(last.Elements) != 1 || last.Elements[0].Kind != api.ElementDeleted || last.Elements[0].DataElement.ID != id {
		t.Errorf("hooks got %+v", last.Elements)
	}

	if w := del(id); w.Code != 404 || problemOf(t, w)["title"] != "Data Element Not Found" {
		t.Errorf("again: %d %s", w.Code, w.Body)
	}
	if w := del("not-a-guid"); w.Code != 404 {
		t.Errorf("bad guid: %d", w.Code)
	}
	if w := del(skjema); w.Code != 400 || problemOf(t, w)["title"] != "Cannot Delete main data element" {
		t.Errorf("main element: %d %s", w.Code, w.Body)
	}
	el, err := e.store.CreateData(e.ctx(), "530001/"+guid, "beholdes", "application/pdf", []byte(pdfBody), storageOpts())
	if err != nil {
		t.Fatal(err)
	}
	if w := del(el.ID); w.Code != 400 || problemOf(t, w)["title"] != "User Delete Disallowed" {
		t.Errorf("disallowUserDelete: %d %s", w.Code, w.Body)
	}
	other, err := e.store.CreateData(e.ctx(), "530001/"+guid, "annen", "application/pdf", []byte(pdfBody), storageOpts())
	if err != nil {
		t.Fatal(err)
	}
	if w := del(other.ID); w.Code != 409 || problemOf(t, w)["title"] != "Conflict with Current Task" {
		t.Errorf("other task: %d %s", w.Code, w.Body)
	}
	if countOps(e, "DeleteData") != 1 {
		t.Errorf("DeleteData calls %d, want 1", countOps(e, "DeleteData"))
	}
}

// TestDeleteDataSavesWhatHooksChanged: a task hook that changes form data on a delete has the change saved and
// returned in newDataModels.
func TestDeleteDataSavesWhatHooksChanged(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, resp := e.instantiate()
	skjema := dataElementID(t, resp)
	id := decode(t, e.postFile(guid, "vedlegg", "a.pdf", "application/pdf", pdfBody).Body.Bytes())["newDataElementId"].(string)
	e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
		doc, err := w.Loader.FormData(ctx, skjema)
		if err != nil {
			return err
		}
		prev := doc.Clone()
		if err := doc.Set("navn", "slettet"); err != nil {
			return err
		}
		el, _ := instanceElementOf(w.Instance, skjema)
		e.hooks.outcome = api.DataOutcome{Changed: []api.ChangedData{{DataElement: el, DataType: "skjema", Previous: prev, Current: doc}}}
		return nil
	}
	w := e.send(upload{method: "DELETE", path: "/instances/530001/" + guid + "/data/" + id})
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	m := decode(t, w.Body.Bytes())["newDataModels"].([]any)
	if len(m) != 1 || m[0].(map[string]any)["data"].(map[string]any)["navn"] != "slettet" {
		t.Errorf("newDataModels %v", m)
	}
	if content, _ := e.stored(guid, skjema); !strings.Contains(content, `"navn":"slettet"`) {
		t.Errorf("stored %s", content)
	}
}

func instanceElementOf(in *instance.Instance, id string) (instance.DataElement, bool) {
	for _, el := range in.Data {
		if el.ID == id {
			return el, true
		}
	}
	return instance.DataElement{}, false
}

func TestSetTags(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, _ := e.instantiate()
	id := decode(t, e.postFile(guid, "vedlegg", "a.pdf", "application/pdf", pdfBody).Body.Bytes())["newDataElementId"].(string)
	put := func(id, query, body string) *httptest.ResponseRecorder {
		return e.send(upload{method: "PUT", path: "/instances/530001/" + guid + "/data/" + id + "/tags" + query, body: strings.NewReader(body),
			headers: map[string]string{"Content-Type": "application/json"}})
	}
	var seen []string
	e.hooks.onValidate = func(_ context.Context, w api.DataWork, _ func(string) bool) (api.ValidatorRun, error) {
		for _, el := range w.Instance.Data {
			if el.ID == id {
				seen = el.Tags
			}
		}
		if len(w.Elements) != 1 || w.Elements[0].Kind != api.ElementTagsChanged || len(w.Changed) != 0 {
			t.Errorf("validation work %+v", w)
		}
		return api.ValidatorRun{Sources: []string{"task-Task_1-1"}}, nil
	}

	w := put(id, "", `{"tags":["b","a","b"]}`)
	if w.Code != 200 || w.Body.String() != `{"tags":["b","a"]}` {
		t.Fatalf("without validation: %d %s", w.Code, w.Body)
	}
	if seen != nil {
		t.Error("validation ran without ignoredValidators")
	}
	if els := e.instanceData(guid); !slices.ContainsFunc(els, func(d instance.DataElement) bool { return d.ID == id && slices.Equal(d.Tags, []string{"b", "a"}) }) {
		t.Errorf("Storage has %+v", els)
	}
	w = put(id, "?ignoredValidators=DataAnnotations,Required,Expression", `{"tags":["Søknad-x_y"]}`)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	got := decode(t, w.Body.Bytes())
	sameJSON(t, "tags", got["tags"], []any{"Søknad-x_y"})
	sameJSON(t, "validationIssues", got["validationIssues"], []any{map[string]any{"source": "task-Task_1-1", "issues": []any{}}})
	if !slices.Equal(seen, []string{"Søknad-x_y"}) {
		t.Errorf("the validators saw the tags %v", seen)
	}
	if w := put(id, "", `{"tags":[]}`); w.Code != 200 || w.Body.String() != `{"tags":[]}` {
		t.Errorf("empty: %d %s", w.Code, w.Body)
	}

	for _, tc := range []struct{ name, id, body, title string }{
		{"space", id, `{"tags":["a b"]}`, "Invalid tag name"},
		{"digit", id, `{"tags":["a1"]}`, "Invalid tag name"},
		{"empty tag", id, `{"tags":[""]}`, "Invalid tag name"},
		{"no tags", id, `{}`, "One or more validation errors occurred."},
		{"not json", id, `x`, "One or more validation errors occurred."},
	} {
		if w := put(tc.id, "", tc.body); w.Code != 400 || problemOf(t, w)["title"] != tc.title {
			t.Errorf("%s: %d %s", tc.name, w.Code, w.Body)
		}
	}
	if w := put("5ace6c3b-e76c-4ccf-a6da-de1e9957fddb", "", `{"tags":[]}`); w.Code != 404 || problemOf(t, w)["title"] != "Data element not found" {
		t.Errorf("unknown element: %d %s", w.Code, w.Body)
	}
	other, err := e.store.CreateData(e.ctx(), "530001/"+guid, "annen", "application/pdf", []byte(pdfBody), storageOpts())
	if err != nil {
		t.Fatal(err)
	}
	if w := put(other.ID, "", `{"tags":[]}`); w.Code != 409 || problemOf(t, w)["title"] != "Conflict with Current Task" {
		t.Errorf("other task: %d %s", w.Code, w.Body)
	}
}

// TestDataCountValidation: the full validation of the task has TooFewDataElementsOfType for vedlegg (minCount 1),
// with the built-in text, and the issue goes away with an upload.
func TestDataCountValidation(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{metadata: withAttachments()})
	guid, _ := e.instantiate()
	codes := func() []string {
		w := e.do(call{path: "/instances/530001/" + guid + "/validate?language=en"})
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		var out []string
		var list []map[string]any
		decodeInto(t, w.Body.Bytes(), &list)
		for _, i := range list {
			if strings.Contains(i["source"].(string), "DefaultTaskValidator") {
				out = append(out, i["code"].(string))
				if i["description"] != "At least 1 items of type vedlegg must be added." {
					t.Errorf("description %v", i["description"])
				}
			}
		}
		return out
	}
	if got := codes(); !slices.Equal(got, []string{"TooFewDataElementsOfType"}) {
		t.Errorf("before upload: %v", got)
	}
	e.postFile(guid, "vedlegg", "a.pdf", "application/pdf", pdfBody)
	if got := codes(); len(got) != 0 {
		t.Errorf("after upload: %v", got)
	}
}

func decodeInto(t *testing.T, b []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, b)
	}
}
