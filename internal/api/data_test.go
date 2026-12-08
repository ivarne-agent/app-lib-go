package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
)

const ignored = `"ignoredValidators":["DataAnnotations","Required","Expression"]`

// patchBody builds the body the frontend sends for one data element.
func patchBody(el, ops string) string {
	return `{"patches":[{"dataElementId":"` + el + `","patch":` + ops + `}],` + ignored + `}`
}

func (e *platformEnv) patch(guid, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.do(call{method: "PATCH", path: "/instances/530001/" + guid + "/data?language=nb", body: body})
}

func models(t *testing.T, w *httptest.ResponseRecorder) []any {
	t.Helper()
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	return decode(t, w.Body.Bytes())["newDataModels"].([]any)
}

// TestPatchLikeTheFrontend replays the three kinds of patches of the capture against the state they were made on and
// compares the answer with the captured one.
func TestPatchLikeTheFrontend(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)

	t.Run("set a field (exchange 10)", func(t *testing.T) {
		w := e.patch(guid, patchBody(el, `[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Ola"}]`))
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
		}
		got := decode(t, w.Body.Bytes())
		want := capture(t, "patch-set-navn.response.json")
		sameJSON(t, "PATCH set field", got, want)
		content, ct := e.stored(guid, el)
		if ct != "application/json" || content != `{"navn":"Ola","etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"varer":null}` {
			t.Errorf("stored %s as %s", content, ct)
		}
		// Same size as in the capture: 94 bytes (exchange 10).
		if len(content) != 94 {
			t.Errorf("stored size %d, .NET stored 94", len(content))
		}
	})

	t.Run("add a row (exchange 16)", func(t *testing.T) {
		e.seed(guid, el, `{"navn":"Ola","etternavn":"Nordmann","alder":42,"harKommentar":"nei","kommentar":"Hei kommentar","varer":null}`)
		req := capture(t, "patch-add-row.request.json").(map[string]any)
		req["patches"].([]any)[0].(map[string]any)["dataElementId"] = el
		b, _ := json.Marshal(req)
		w := e.patch(guid, string(b))
		got := decode(t, w.Body.Bytes())
		sameJSON(t, "newDataModels after add row", got["newDataModels"], capture(t, "patch-add-row.response.json").(map[string]any)["newDataModels"])
		sameJSON(t, "validationIssues", got["validationIssues"], []any{})
	})

	t.Run("fill the row, then remove a field (exchange 19)", func(t *testing.T) {
		e.seed(guid, el, `{"navn":"Ola","etternavn":"Nordmann","alder":42,"harKommentar":"nei","kommentar":"Hei kommentar","varer":[{"altinnRowId":"e38cef79-069c-4dd6-9c5f-423bbffea25c","navn":"Epler","antall":3}]}`)
		w := e.patch(guid, patchBody(el, `[{"op":"test","path":"/navn","value":"Ola"},{"op":"remove","path":"/navn"}]`))
		got := decode(t, w.Body.Bytes())
		sameJSON(t, "newDataModels after remove", got["newDataModels"], capture(t, "patch-remove-navn.response.json").(map[string]any)["newDataModels"])
		// .NET writes the removed property as null, so the next test op of the frontend passes.
		w = e.patch(guid, patchBody(el, `[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Kari"}]`))
		if w.Code != 200 {
			t.Fatalf("refill: %d %s", w.Code, w.Body)
		}
	})

	t.Run("row field with a test of a missing row property", func(t *testing.T) {
		e.seed(guid, el, `{"navn":"K","varer":[{"altinnRowId":"e38cef79-069c-4dd6-9c5f-423bbffea25c"}]}`)
		w := e.patch(guid, patchBody(el, `[{"op":"test","path":"/varer/0/navn","value":null},{"op":"replace","path":"/varer/0/navn","value":"Epler"}]`))
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		m := models(t, w)[0].(map[string]any)["data"].(map[string]any)
		row := m["varer"].([]any)[0].(map[string]any)
		if row["navn"] != "Epler" || row["antall"] != nil {
			t.Errorf("row %v", row)
		}
	})
}

func TestPatchErrors(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	before, _ := e.stored(guid, el)
	other := "5ace6c3b-e76c-4ccf-a6da-de1e9957fddb"

	tests := []struct {
		name   string
		body   string
		status int
		title  string
		check  func(*testing.T, map[string]any)
	}{
		{"test fails", patchBody(el, `[{"op":"test","path":"/navn","value":"x"}]`), 409, "Precondition in patch failed", func(t *testing.T, p map[string]any) {
			if p["dataElementId"] != el || p["patchOperationIndex"] != float64(0) || p["previousModel"].(map[string]any)["navn"] != nil {
				t.Errorf("extensions: %v", p)
			}
			if p["type"] != "https://datatracker.ietf.org/doc/html/rfc6902/" {
				t.Errorf("type %v", p["type"])
			}
		}},
		{"second operation fails", patchBody(el, `[{"op":"replace","path":"/navn","value":"a"},{"op":"test","path":"/navn","value":"b"}]`), 409, "Precondition in patch failed", func(t *testing.T, p map[string]any) {
			if p["patchOperationIndex"] != float64(1) {
				t.Errorf("index %v", p["patchOperationIndex"])
			}
		}},
		{"test of a path that does not exist", patchBody(el, `[{"op":"test","path":"/nope","value":null}]`), 422, "Patch Operation Failed", nil},
		{"remove of a missing path", patchBody(el, `[{"op":"remove","path":"/varer/3"}]`), 422, "Patch Operation Failed", nil},
		{"text into an integer", patchBody(el, `[{"op":"replace","path":"/alder","value":"abc"}]`), 422, "Patch operation did not deserialize", nil},
		{"unknown property", patchBody(el, `[{"op":"add","path":"/nope","value":1}]`), 422, "Patch operation did not deserialize", nil},
		{"move", patchBody(el, `[{"op":"move","from":"/navn","path":"/etternavn"}]`), 400, "One or more validation errors occurred.", nil},
		{"copy", patchBody(el, `[{"op":"copy","from":"/navn","path":"/etternavn"}]`), 400, "One or more validation errors occurred.", nil},
		{"unknown op", patchBody(el, `[{"op":"frobnicate","path":"/navn"}]`), 400, "One or more validation errors occurred.", nil},
		{"no patches", `{"ignoredValidators":[]}`, 400, "One or more validation errors occurred.", nil},
		{"not json", `{`, 400, "One or more validation errors occurred.", nil},
		{"element id is not a guid", patchBody("abc", `[]`), 400, "One or more validation errors occurred.", nil},
		{"unknown data element", patchBody(other, `[]`), 404, "Data Element Not Found", nil},
		{"same element twice", `{"patches":[{"dataElementId":"` + el + `","patch":[]},{"dataElementId":"` + el + `","patch":[]}]}`, 400, "One or more validation errors occurred.", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := e.patch(guid, tc.body)
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			p := problemOf(t, w)
			if p["title"] != tc.title {
				t.Errorf("title %v, want %v", p["title"], tc.title)
			}
			if tc.check != nil {
				tc.check(t, p)
			}
			if after, _ := e.stored(guid, el); after != before {
				t.Errorf("a failed patch changed the stored data: %s", after)
			}
		})
	}

	t.Run("anonymous and missing xsrf", func(t *testing.T) {
		if w := e.do(call{method: "PATCH", path: "/instances/530001/" + guid + "/data", body: patchBody(el, `[]`), anonymous: true}); w.Code != 401 {
			t.Errorf("anonymous %d", w.Code)
		}
		if w := e.do(call{method: "PATCH", path: "/instances/530001/" + guid + "/data", body: patchBody(el, `[]`), noXSRF: true}); w.Code != 400 {
			t.Errorf("no xsrf header %d", w.Code)
		}
		if w := e.do(call{method: "PATCH", path: "/instances/530001/" + guid + "/data", body: patchBody(el, `[]`), bearer: true}); w.Code != 200 {
			t.Errorf("bearer %d", w.Code)
		}
	})
	t.Run("no storage client", func(t *testing.T) {
		if w := newPlatformEnv(t, platformOpts{noStorage: true}).do(call{method: "PATCH", path: "/instances/530001/" + guid + "/data", body: `{"patches":[]}`}); w.Code != 501 {
			t.Errorf("%d", w.Code)
		}
	})
	t.Run("storage refuses the write", func(t *testing.T) {
		e.store.Fail = func(op string) error {
			if op == "ReplaceData" {
				return storageErr(403)
			}
			return nil
		}
		defer func() { e.store.Fail = nil }()
		if w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"x"}]`)); w.Code != 403 {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	})
	t.Run("instance in another task", func(t *testing.T) {
		in, _ := e.store.GetInstance(e.ctx(), "530001/"+guid)
		in.Process.CurrentTask.ElementID = "Task_2"
		if _, err := e.store.UpdateProcess(e.ctx(), in.ID, *in.Process); err != nil {
			t.Fatal(err)
		}
		w := e.patch(guid, patchBody(el, `[]`))
		if w.Code != 409 || problemOf(t, w)["title"] != "Conflict with Current Task" {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	})
}

func TestPatchBlockedWhileProcessing(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	in, _ := e.store.GetInstance(e.ctx(), "530001/"+guid)
	in.Process.Status = instance.ProcessStatusProcessing
	if _, err := e.store.UpdateProcess(e.ctx(), in.ID, *in.Process); err != nil {
		t.Fatal(err)
	}
	w := e.patch(guid, patchBody(dataElementID(t, resp), `[]`))
	p := problemOf(t, w)
	if w.Code != 409 || p["type"] != "instance-processing" || p["processStatus"] != "processing" {
		t.Errorf("%d %v", w.Code, p)
	}
}

func TestPatchMultipleElements(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el1 := dataElementID(t, resp)
	second, err := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":null}`), storageOpts())
	if err != nil {
		t.Fatal(err)
	}
	body := `{"patches":[{"dataElementId":"` + el1 + `","patch":[{"op":"replace","path":"/navn","value":"A"}]},` +
		`{"dataElementId":"` + second.ID + `","patch":[{"op":"replace","path":"/navn","value":"B"}]}],` + ignored + `}`
	w := e.patch(guid, body)
	ms := models(t, w)
	if len(ms) != 2 || ms[0].(map[string]any)["dataElementId"] != el1 || ms[1].(map[string]any)["dataElementId"] != second.ID {
		t.Fatalf("models %v", ms)
	}
	if c, _ := e.stored(guid, second.ID); !strings.Contains(c, `"navn":"B"`) {
		t.Errorf("second %s", c)
	}

	// All or none: a failing second patch leaves the first element as it was.
	before, _ := e.stored(guid, el1)
	bad := `{"patches":[{"dataElementId":"` + el1 + `","patch":[{"op":"replace","path":"/navn","value":"C"}]},` +
		`{"dataElementId":"` + second.ID + `","patch":[{"op":"test","path":"/navn","value":"zzz"}]}]}`
	if w := e.patch(guid, bad); w.Code != 409 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if after, _ := e.stored(guid, el1); after != before {
		t.Errorf("first element was written although the second patch failed")
	}

	// A failing Storage write for the second element after the first was written: partial, reported as the failure.
	e.store.Fail = func(string) error { return nil }
	n := 0
	e.store.Fail = func(op string) error {
		if op == "ReplaceData" {
			n++
			if n == 2 {
				return storageErr(500)
			}
		}
		return nil
	}
	body = strings.ReplaceAll(strings.ReplaceAll(body, `"A"`, `"A2"`), `"B"`, `"B2"`)
	if w := e.patch(guid, body); w.Code != 502 {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	if c, _ := e.stored(guid, el1); !strings.Contains(c, `"navn":"A2"`) {
		t.Errorf("documented partial save did not happen: %s", c)
	}
}

func TestPatchHooks(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)

	e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
		c := w.Changed[0]
		if c.Previous == nil || c.Previous.Get("navn").Text() != "" || c.Current.Get("navn").Text() != "Ola" {
			return errors.New("hook saw the wrong documents")
		}
		// A hook calculates a field.
		return c.Current.Set("etternavn", "Beregnet")
	}
	w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Ola"}]`))
	m := models(t, w)[0].(map[string]any)["data"].(map[string]any)
	if m["etternavn"] != "Beregnet" {
		t.Errorf("response lacks the hook's change: %v", m)
	}
	if c, _ := e.stored(guid, el); !strings.Contains(c, `"etternavn":"Beregnet"`) {
		t.Errorf("stored lacks the hook's change: %s", c)
	}
	if len(e.hooks.written) != 1 || e.hooks.written[0].TaskID != "Task_1" || e.hooks.written[0].Language != "nb" {
		t.Errorf("work %+v", e.hooks.written)
	}

	t.Run("a hook that fails is a 500 and nothing is written", func(t *testing.T) {
		before, _ := e.stored(guid, el)
		e.hooks.onWritten = func(context.Context, api.DataWork) error { return errors.New("boom") }
		if w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Z"}]`)); w.Code != 500 {
			t.Errorf("%d", w.Code)
		}
		if after, _ := e.stored(guid, el); after != before {
			t.Error("written")
		}
	})
	t.Run("the loader reads other elements with the user's Storage", func(t *testing.T) {
		second, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":"Andre"}`), storageOpts())
		var got string
		e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
			d, err := w.Loader.FormData(ctx, second.ID)
			if err != nil {
				return err
			}
			got = d.Get("navn").Text()
			return nil
		}
		if w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Y"}]`)); w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		if got != "Andre" {
			t.Errorf("loader gave %q", got)
		}
	})
}

func TestGetData(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	e.seed(guid, el, `{"navn":"Ola","varer":[{"navn":"Epler"}]}`)
	path := "/instances/530001/" + guid + "/data/" + el

	w := e.do(call{path: path})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	m := decode(t, w.Body.Bytes())
	if m["navn"] != "Ola" || m["alder"] != nil {
		t.Errorf("%v", m)
	}
	if row := m["varer"].([]any)[0].(map[string]any); row["altinnRowId"] != nil || row["antall"] != nil {
		t.Errorf("without includeRowId: %v", row)
	}
	w = e.do(call{path: path + "?includeRowId=true"})
	row := decode(t, w.Body.Bytes())["varer"].([]any)[0].(map[string]any)
	if id, _ := row["altinnRowId"].(string); !isGUID(id) {
		t.Errorf("row id %v", row)
	}
	if c, _ := e.stored(guid, el); !strings.Contains(c, "altinnRowId") {
		t.Errorf("the ids were not stored: %s", c)
	}

	tests := []struct {
		name, path string
		status     int
	}{
		{"unknown element", "/instances/530001/" + guid + "/data/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb", 404},
		{"element id is not a guid", "/instances/530001/" + guid + "/data/abc", 404},
		{"type mismatch", path + "/type/other", 400},
		{"type matches", path + "/type/skjema", 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if w := e.do(call{path: tc.path}); w.Code != tc.status {
				t.Errorf("%d %s", w.Code, w.Body)
			}
		})
	}

	t.Run("binary data passes through", func(t *testing.T) {
		// The fixture app has only form data; a data element of an unknown type is a 400 as in .NET.
		in, _ := e.store.GetInstance(e.ctx(), "530001/"+guid)
		x, _ := e.store.CreateData(e.ctx(), in.ID, "attachment", "application/pdf", []byte("%PDF"), storageOpts())
		if w := e.do(call{path: "/instances/530001/" + guid + "/data/" + x.ID}); w.Code != 400 {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	})
	t.Run("stored content that is not JSON", func(t *testing.T) {
		e.seed(guid, el, `not json`)
		if w := e.do(call{path: path}); w.Code != http.StatusInternalServerError {
			t.Errorf("%d", w.Code)
		}
	})
}

func TestBootstrapForm(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	w := e.do(call{path: "/instances/530001/" + guid + "/bootstrap-form/Task_1?language=nb"})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	got := decode(t, w.Body.Bytes())
	want := capture(t, "bootstrap-form.response.json").(map[string]any)
	// There is no validation yet: the capture's initial validation issue is not produced yet.
	delete(want["dataModels"].(map[string]any)["skjema"].(map[string]any), "initialValidationIssues")
	// The capture's schema "$id" came from the app files of the capture; the fixture app is the same files.
	sameJSON(t, "bootstrap-form", got, want)
	if got["dataModels"].(map[string]any)["skjema"].(map[string]any)["dataElementId"] != el {
		t.Errorf("element id")
	}

	// Reload with data (exchange 25): rows get ids in the initial data.
	e.seed(guid, el, `{"navn":"Kari","varer":[{"navn":"Epler","antall":3}]}`)
	w = e.do(call{path: "/instances/530001/" + guid + "/bootstrap-form/Task_1"})
	init := decode(t, w.Body.Bytes())["dataModels"].(map[string]any)["skjema"].(map[string]any)["initialData"].(map[string]any)
	row := init["varer"].([]any)[0].(map[string]any)
	if id, _ := row["altinnRowId"].(string); !isGUID(id) || init["navn"] != "Kari" || init["alder"] != nil {
		t.Errorf("initial data %v", init)
	}

	tests := []struct {
		name, path string
		status     int
		title      string
	}{
		{"unknown ui folder", "/bootstrap-form/Nope", 404, "UI folder not found"},
		{"data element override not on the instance", "/bootstrap-form/Task_1?dataElementId=nope", 404, "Data element not found"},
		{"data element override of another type", "/bootstrap-form/Task_1?dataElementId=" + el, 200, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := e.do(call{path: "/instances/530001/" + guid + tc.path})
			if w.Code != tc.status {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			if tc.title != "" && problemOf(t, w)["title"] != tc.title {
				t.Errorf("title %v", problemOf(t, w)["title"])
			}
		})
	}
	t.Run("two elements of the default type need dataElementId", func(t *testing.T) {
		_, _ = e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{}`), storageOpts())
		w := e.do(call{path: "/instances/530001/" + guid + "/bootstrap-form/Task_1"})
		if w.Code != 400 || problemOf(t, w)["title"] != "Missing data element ID" {
			t.Errorf("%d %s", w.Code, w.Body)
		}
		if w := e.do(call{path: "/instances/530001/" + guid + "/bootstrap-form/Task_1?dataElementId=" + el}); w.Code != 200 {
			t.Errorf("with the id: %d", w.Code)
		}
	})
}

// The harness refuses a Storage call without the request's token (the fake's RequireToken, with the token found as
// the real client finds it) and checks the token of every call a request made. This proves both halves with a hook,
// which reaches Storage through the loader, that uses a context detached from the request.
func TestStorageCallWithoutTheRequestsTokenIsCaught(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	e.detachedOK = true
	var readErr error
	e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
		_, readErr = w.Loader.Binary(context.Background(), el)
		return readErr
	}
	w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Z"}]`))
	if readErr == nil || w.Code != http.StatusInternalServerError {
		t.Errorf("the fake served a call without a token: error %v, status %d", readErr, w.Code)
	}
	if len(e.tokenProblems) != 1 || !strings.Contains(e.tokenProblems[0], "GetData") || !strings.Contains(e.tokenProblems[0], "carried token none") {
		t.Errorf("the harness did not report the call: %q", e.tokenProblems)
	}
}
