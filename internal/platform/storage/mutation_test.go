package storage_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// exchange is one call of the captured .NET run (testdata/m3-capture, cut from docs/m3-reference/raw).
type exchange struct {
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	ReqHeaders map[string]string `json:"reqHeaders"`
	ReqBody    string            `json:"reqBody"`
	Status     int               `json:"status"`
	ResHeaders map[string]string `json:"resHeaders"`
	ResBody    string            `json:"resBody"`
}

func loadExchange(t *testing.T, name string) exchange {
	t.Helper()
	b, err := os.ReadFile("testdata/m3-capture/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var e exchange
	if err := json.Unmarshal(b, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// replay serves the captured response to every request and records the requests.
func replay(t *testing.T, e exchange) (*storage.Client, *[]recorded) {
	t.Helper()
	var got []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, recorded{r.Method, r.URL.Path, r.URL.RawQuery, string(b), r.Header.Clone()})
		for k, v := range e.ResHeaders {
			w.Header().Set(k, v)
		}
		w.WriteHeader(e.Status)
		_, _ = io.WriteString(w, e.ResBody)
	}))
	t.Cleanup(srv.Close)
	c, err := storage.New(storage.Options{BaseURL: srv.URL + "/storage/api/v1/", SubscriptionKey: "subkey"})
	if err != nil {
		t.Fatal(err)
	}
	return c, &got
}

// prune drops what Storage reads the same as absent (null, [], {}) and addCompleteConfirmation false, so that
// .NET's every-key-present body and Go's omitempty body compare equal.
func prune(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			val = prune(val)
			if val == nil || k == "addCompleteConfirmation" && val == false {
				continue
			}
			if m, ok := val.(map[string]any); ok && len(m) == 0 {
				continue
			}
			if a, ok := val.([]any); ok && len(a) == 0 {
				continue
			}
			out[k] = val
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = prune(val)
		}
		return out
	}
	return v
}

func pruned(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("%v in %s", err, s)
	}
	return prune(v)
}

type part struct {
	name, contentType, filename string
	content                     []byte
}

func readParts(t *testing.T, contentType, body string) []part {
	t.Helper()
	mt, params, err := mime.ParseMediaType(contentType)
	if err != nil || mt != "multipart/form-data" {
		t.Fatalf("content type %q: %v", contentType, err)
	}
	r := multipart.NewReader(strings.NewReader(body), params["boundary"])
	var out []part
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		out = append(out, part{p.FormName(), p.Header.Get("Content-Type"), p.FileName(), b})
	}
}

func atoiHeader(t *testing.T, h map[string]string, k string) int {
	t.Helper()
	if h[k] == "" {
		return 0
	}
	n, err := strconv.Atoi(h[k])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// The four saves of A-12 (acquire, commit with events, the PDF as multipart, release), sent through Mutate
// against Storage's captured answers: the request must say what .NET's said, and the answer must be read.
func TestMutateReplaysCapturedSaves(t *testing.T) {
	for _, name := range []string{"mutation-acquire.json", "mutation-commit.json", "mutation-pdf-multipart.json", "mutation-release.json"} {
		t.Run(name, func(t *testing.T) {
			e := loadExchange(t, name)
			mutationJSON := e.ReqBody
			var parts []storage.MutationPart
			var capturedParts []part
			if strings.HasPrefix(e.ReqHeaders["content-type"], "multipart/") {
				capturedParts = readParts(t, e.ReqHeaders["content-type"], e.ReqBody)
				mutationJSON = string(capturedParts[0].content)
				for _, p := range capturedParts[1:] {
					parts = append(parts, storage.MutationPart{Name: p.name, ContentType: p.contentType, Filename: p.filename, Content: p.content})
				}
			}
			var m storage.Mutation
			if err := json.Unmarshal([]byte(mutationJSON), &m); err != nil {
				t.Fatal(err)
			}
			o := storage.MutationOptions{
				IfInstanceVersion:     atoiHeader(t, e.ReqHeaders, "if-instance-version-match"),
				IfProcessStateVersion: atoiHeader(t, e.ReqHeaders, "if-process-state-version-match"),
				IdempotencyKey:        e.ReqHeaders["idempotency-key"],
			}
			c, got := replay(t, e)
			res, err := c.Mutate(ctxWithToken(), "530001/36d311dc-e87e-40bf-be5d-04977d3edb73", m, parts, o)
			if err != nil {
				t.Fatal(err)
			}
			if len(*got) != 1 {
				t.Fatalf("%d requests", len(*got))
			}
			r := (*got)[0]
			assertCommonHeaders(t, r)
			if r.method != e.Method || r.path != e.URL {
				t.Errorf("request %s %s, captured %s %s", r.method, r.path, e.Method, e.URL)
			}
			for _, h := range []string{"Idempotency-Key", "If-Instance-Version-Match", "If-Process-State-Version-Match"} {
				if r.header.Get(h) != e.ReqHeaders[strings.ToLower(h)] {
					t.Errorf("%s = %q, captured %q", h, r.header.Get(h), e.ReqHeaders[strings.ToLower(h)])
				}
			}
			body := r.body
			if capturedParts != nil {
				sent := readParts(t, r.header.Get("Content-Type"), r.body)
				if len(sent) != len(capturedParts) {
					t.Fatalf("%d parts, captured %d", len(sent), len(capturedParts))
				}
				for i := range sent {
					s, c := sent[i], capturedParts[i]
					if s.name != c.name || s.filename != c.filename || !strings.HasPrefix(s.contentType, strings.Split(c.contentType, ";")[0]) {
						t.Errorf("part %d = %q %q %q, captured %q %q %q", i, s.name, s.contentType, s.filename, c.name, c.contentType, c.filename)
					}
					if i > 0 && !bytes.Equal(s.content, c.content) {
						t.Errorf("part %d content differs", i)
					}
				}
				body = string(sent[0].content)
			} else if ct := r.header.Get("Content-Type"); ct != e.ReqHeaders["content-type"] {
				t.Errorf("Content-Type = %q, captured %q", ct, e.ReqHeaders["content-type"])
			}
			if g, w := pruned(t, body), pruned(t, mutationJSON); !reflect.DeepEqual(g, w) {
				gb, _ := json.Marshal(g)
				wb, _ := json.Marshal(w)
				t.Errorf("mutation body\n got %s\nwant %s", gb, wb)
			}

			want := storage.Versions{Instance: atoiHeader(t, e.ResHeaders, "instance-version"), ProcessState: atoiHeader(t, e.ResHeaders, "process-state-version")}
			if res.Versions != want || res.Replayed || res.Instance == nil || res.Instance.ID != "530001/36d311dc-e87e-40bf-be5d-04977d3edb73" {
				t.Errorf("result = %+v", res)
			}
			var captured struct {
				CreatedDataElementIDs []string `json:"createdDataElementIds"`
			}
			_ = json.Unmarshal([]byte(e.ResBody), &captured)
			if !reflect.DeepEqual(res.CreatedDataElementIDs, captured.CreatedDataElementIDs) {
				t.Errorf("created = %v, captured %v", res.CreatedDataElementIDs, captured.CreatedDataElementIDs)
			}
		})
	}
}

func TestGetInstanceVersionedReadsCapturedHeaders(t *testing.T) {
	e := loadExchange(t, "get-instance-versioned.json")
	c, got := replay(t, e)
	in, v, err := c.GetInstanceVersioned(ctxWithToken(), "530001/36d311dc-e87e-40bf-be5d-04977d3edb73")
	if err != nil {
		t.Fatal(err)
	}
	if v != (storage.Versions{Instance: 9, ProcessState: 4}) || in.Process == nil || in.Process.Status != instance.ProcessStatusIdle {
		t.Errorf("versions %+v, process %+v", v, in.Process)
	}
	r := (*got)[0]
	assertCommonHeaders(t, r)
	if r.method != "GET" || r.path != e.URL {
		t.Errorf("request %s %s", r.method, r.path)
	}

	delete(e.ResHeaders, "process-state-version")
	c, _ = replay(t, e)
	if _, _, err := c.GetInstanceVersioned(ctxWithToken(), "530001/36d311dc-e87e-40bf-be5d-04977d3edb73"); err == nil {
		t.Error("no error without the version headers")
	}
}

func TestProcessHistoryPassesCapturedBodyOn(t *testing.T) {
	e := loadExchange(t, "process-history.json")
	c, got := replay(t, e)
	h, err := c.ProcessHistory(ctxWithToken(), "530001/10b7d229-4ee0-41e2-a824-bcd0de231282")
	if err != nil {
		t.Fatal(err)
	}
	if string(h) != e.ResBody {
		t.Errorf("history = %s", h)
	}
	if r := (*got)[0]; r.method != "GET" || r.path != e.URL {
		t.Errorf("request %s %s", r.method, r.path)
	}
}

func TestMutateErrors(t *testing.T) {
	tests := []struct {
		name         string
		resp         stub
		wantStatus   int
		wantType     string
		wantVersions *storage.Versions
	}{
		{
			name: "process status conflict",
			resp: stub{status: 409, contentType: "application/problem+json",
				body: `{"type":"process_status_conflict","title":"Process status conflict","status":409,"detail":"Process status did not match expected status. Current status: 'processing'."}`},
			wantStatus: 409, wantType: storage.ProblemProcessStatusConflict,
		},
		{
			name: "stale instance version",
			resp: stub{status: 412, contentType: "application/problem+json; charset=utf-8",
				respHeader: http.Header{"Instance-Version": {"12"}, "Process-State-Version": {"6"}},
				body:       `{"type":"instance_version_mismatch","title":"x","status":412}`},
			wantStatus: 412, wantType: storage.ProblemInstanceVersionMismatch, wantVersions: &storage.Versions{Instance: 12, ProcessState: 6},
		},
		{
			name:       "plain text conflict",
			resp:       stub{status: 409, contentType: "text/plain", body: "Idempotency key was already used for another instance."},
			wantStatus: 409,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := serve(t, tt.resp)
			_, err := c.Mutate(ctxWithToken(), iid, storage.Mutation{DataValues: map[string]*string{"a": nil}}, nil, storage.MutationOptions{})
			if !httpx.IsStatus(err, tt.wantStatus) || storage.ProblemType(err) != tt.wantType {
				t.Errorf("err = %v, type %q", err, storage.ProblemType(err))
			}
			v, ok := storage.ErrorVersions(err)
			if tt.wantVersions == nil && ok || tt.wantVersions != nil && (!ok || v != *tt.wantVersions) {
				t.Errorf("ErrorVersions = %+v, %v", v, ok)
			}
		})
	}
}

// A mutation is never repeated by the client, even for a gateway error: the engine retries the step.
func TestMutateIsNotRetried(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(503)
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL, HTTP: []httpx.Option{httpx.WithRetries(3), httpx.WithBackoff(0)}})
	_, err := c.Mutate(ctxWithToken(), iid, storage.Mutation{DataValues: map[string]*string{"a": nil}}, nil,
		storage.MutationOptions{IfInstanceVersion: 3, IdempotencyKey: did})
	if !httpx.IsStatus(err, 503) || n.Load() != 1 {
		t.Errorf("err = %v after %d requests", err, n.Load())
	}
}

func TestCheckMutation(t *testing.T) {
	pdf := storage.MutationPart{Name: "create-0", ContentType: "application/pdf"}
	tests := []struct {
		name  string
		o     storage.MutationOptions
		parts []storage.MutationPart
		ok    bool
	}{
		{"nothing", storage.MutationOptions{}, nil, true},
		{"key with version", storage.MutationOptions{IfInstanceVersion: 1, IdempotencyKey: did}, []storage.MutationPart{pdf}, true},
		{"key without version", storage.MutationOptions{IdempotencyKey: did}, nil, false},
		{"key not a guid", storage.MutationOptions{IfInstanceVersion: 1, IdempotencyKey: "step-1"}, nil, false},
		{"negative version", storage.MutationOptions{IfProcessStateVersion: -1}, nil, false},
		{"part named mutation", storage.MutationOptions{}, []storage.MutationPart{{Name: "mutation", ContentType: "a/b"}}, false},
		{"part without name", storage.MutationOptions{}, []storage.MutationPart{{ContentType: "a/b"}}, false},
		{"part twice", storage.MutationOptions{}, []storage.MutationPart{pdf, pdf}, false},
		{"part without content type", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0"}}, false},
		// PP-2: no header injection through the content type or the name.
		{"content type with CRLF", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0", ContentType: "application/pdf\r\nX-Injected: yes"}}, false},
		{"content type with LF", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0", ContentType: "application/pdf\nX-Injected: yes"}}, false},
		{"content type with parameters", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0", ContentType: "application/json; charset=utf-8"}}, true},
		{"name with CRLF", storage.MutationOptions{}, []storage.MutationPart{{Name: "a\r\nX-Injected: yes", ContentType: "a/b"}}, false},
		// PP-3: Storage does not unescape a quoted name, so only names that need no escaping are sent.
		{"name with quote", storage.MutationOptions{}, []storage.MutationPart{{Name: `a"b`, ContentType: "a/b"}}, false},
		{"name with backslash", storage.MutationOptions{}, []storage.MutationPart{{Name: `a\b`, ContentType: "a/b"}}, false},
		{"name with space", storage.MutationOptions{}, []storage.MutationPart{{Name: "a b", ContentType: "a/b"}}, false},
		{"generated names", storage.MutationOptions{}, []storage.MutationPart{{Name: "update-0b2ad3c05c4f4b8e9a396c4f2b8e9a39", ContentType: "a/b"}}, true},
		// PP-4: Storage refuses part headers over 16 KiB.
		{"long non-ASCII file name", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0", ContentType: "a/b", Filename: strings.Repeat("ø", 3000)}}, false},
		{"long-ish file name", storage.MutationOptions{}, []storage.MutationPart{{Name: "create-0", ContentType: "a/b", Filename: strings.Repeat("ø", 500) + ".pdf"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := storage.CheckMutation(tt.o, tt.parts)
			if (err == nil) != tt.ok {
				t.Errorf("err = %v", err)
			}
			c, got := serve(t, stub{status: 200, contentType: "application/json", body: `{"instance":` + instJSON + `}`})
			_, err = c.Mutate(ctxWithToken(), iid, storage.Mutation{DataValues: map[string]*string{"a": nil}}, tt.parts, tt.o)
			if !tt.ok && (err == nil || len(*got) != 0) {
				t.Errorf("Mutate sent a request it should have refused: %v", err)
			}
		})
	}
}

// A file name is sent quoted (non-ASCII replaced) and as RFC 5987 filename*, which ASP.NET prefers; events get
// the instance id.
func TestMutateMultipartFileNameAndEventInstanceID(t *testing.T) {
	c, got := serve(t, stub{status: 200, contentType: "application/json", body: `{"instance":` + instJSON + `}`})
	m := storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusProcessing,
		CreateDataElements:    []storage.CreateDataElement{{DataType: "ref-data-as-pdf", ContentPartName: "create-0", GeneratedFromTask: "Task_Pdf"}},
	}
	_, err := c.Mutate(ctxWithToken(), iid, m, []storage.MutationPart{{Name: "create-0", ContentType: "application/pdf", Filename: `Søknad "1".pdf`, Content: []byte("%PDF")}}, storage.MutationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if !strings.Contains(r.body, `filename="S_knad \"1\".pdf"; filename*=utf-8''S%C3%B8knad%20%221%22.pdf`) {
		t.Errorf("body = %s", r.body)
	}
	parts := readParts(t, r.header.Get("Content-Type"), r.body)
	if parts[0].name != "mutation" || parts[1].filename != `Søknad "1".pdf` {
		t.Errorf("parts = %q %q", parts[0].name, parts[1].filename)
	}

	c, got = serve(t, stub{status: 200, contentType: "application/json", body: `{"instance":` + instJSON + `}`})
	ps := &instance.ProcessStateUpdate{State: &instance.ProcessState{}, Events: []instance.InstanceEvent{{EventType: "process_EndTask",
		ProcessInfo: &instance.ProcessState{CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}}}}}
	if _, err := c.Mutate(ctxWithToken(), iid, storage.Mutation{ProcessState: ps}, nil, storage.MutationOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains((*got)[0].body, `"instanceId":"`+iid+`"`) || ps.Events[0].InstanceID != "" {
		t.Errorf("body = %s; caller's event changed: %q", (*got)[0].body, ps.Events[0].InstanceID)
	}
}

// PP-1: a process event without processInfo is refused before anything is sent, on both write paths; Storage
// would store it and then answer 500 to every process/history read of the instance.
func TestProcessEventsWithoutProcessInfoAreNotSent(t *testing.T) {
	for _, e := range []instance.InstanceEvent{
		{EventType: "process_StartEvent"},
		{EventType: "process_StartTask", ProcessInfo: &instance.ProcessState{}},
		{EventType: "process_EndTask"},
		{EventType: "process_EndEvent", ProcessInfo: &instance.ProcessState{StartEvent: "S"}},
	} {
		c, got := serve(t, stub{status: 200, contentType: "application/json", body: `{"instance":` + instJSON + `}`})
		ps := &instance.ProcessStateUpdate{State: &instance.ProcessState{}, Events: []instance.InstanceEvent{e}}
		if _, err := c.Mutate(ctxWithToken(), iid, storage.Mutation{ProcessState: ps}, nil, storage.MutationOptions{}); err == nil {
			t.Errorf("Mutate with %s accepted", e.EventType)
		}
		if _, err := c.UpdateProcessAndEvents(ctxWithToken(), iid, *ps); err == nil {
			t.Errorf("UpdateProcessAndEvents with %s accepted", e.EventType)
		}
		if len(*got) != 0 {
			t.Errorf("%s: %d requests sent", e.EventType, len(*got))
		}
	}
}

// PP-5: nil Refs leaves the refs alone (null), and an empty Refs clears them ([]).
func TestUpdateDataElementRefsOnTheWire(t *testing.T) {
	for _, tt := range []struct {
		refs []string
		want string
	}{{nil, `"refs":null`}, {[]string{}, `"refs":[]`}, {[]string{"a"}, `"refs":["a"]`}} {
		b, err := json.Marshal(storage.UpdateDataElement{DataElementID: did, Refs: tt.refs})
		if err != nil || !strings.Contains(string(b), tt.want) {
			t.Errorf("refs %#v: %s, %v, want %s", tt.refs, b, err, tt.want)
		}
	}
}
