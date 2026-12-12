package workflowengine

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The captured .NET run (docs/m3-reference): every engine call and callback with its wire body.

const referenceDir = "../../../docs/m3-reference"

type capturedBody struct {
	Size    int    `json:"size"`
	Text    string `json:"text"`
	Omitted any    `json:"omitted"` // set when the log kept only the head of a large body
}

type captured struct {
	Seq        int                 `json:"seq"`
	Proxy      string              `json:"proxy"`
	Method     string              `json:"method"`
	URL        string              `json:"url"`
	Status     int                 `json:"status"`
	ReqHeaders map[string][]string `json:"reqHeaders"`
	ReqBody    capturedBody        `json:"reqBody"`
	ResBody    capturedBody        `json:"resBody"`
}

var (
	captureOnce sync.Once
	captureLog  []captured
	captureErr  error
)

func capturedLog(t *testing.T) []captured {
	t.Helper()
	captureOnce.Do(func() {
		f, err := os.Open(filepath.Join(referenceDir, "raw/proxy-logs.jsonl.gz"))
		if err != nil {
			captureErr = err
			return
		}
		defer f.Close()
		zr, err := gzip.NewReader(f)
		if err != nil {
			captureErr = err
			return
		}
		sc := bufio.NewScanner(zr)
		sc.Buffer(nil, 64<<20)
		for sc.Scan() {
			var e captured
			if captureErr = json.Unmarshal(sc.Bytes(), &e); captureErr != nil {
				return
			}
			captureLog = append(captureLog, e)
		}
		captureErr = sc.Err()
	})
	if captureErr != nil {
		t.Fatal(captureErr)
	}
	return captureLog
}

func capturedWhere(t *testing.T, keep func(captured) bool) []captured {
	t.Helper()
	var out []captured
	for _, e := range capturedLog(t) {
		if keep(e) {
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		t.Fatal("no captured entries match")
	}
	return out
}

func isEnqueue(e captured) bool {
	return e.Proxy == "engine" && e.Method == "POST" && strings.HasSuffix(e.URL, "/workflows")
}

func isCallback(e captured) bool {
	return strings.Contains(e.URL, "/workflow-engine-callbacks/") && e.ReqBody.Text != ""
}

// decodeStrict decodes data into v and fails on fields v has no place for.
func decodeStrict(t *testing.T, data []byte, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decode %T: %v", v, err)
	}
}

// sameJSON reports whether a and b are the same JSON value, ignoring member order.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}

// TestCapturedEnqueueRoundTrips decodes every captured enqueue body with the Go types, refusing unknown fields,
// and checks that marshalling it again gives the same JSON value: the field set and every value match .NET's.
func TestCapturedEnqueueRoundTrips(t *testing.T) {
	for _, e := range capturedWhere(t, isEnqueue) {
		var r EnqueueRequest
		decodeStrict(t, []byte(e.ReqBody.Text), &r)
		out, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if !sameJSON(t, out, []byte(e.ReqBody.Text)) {
			t.Errorf("seq %d: re-marshalled enqueue differs\n got %s\nwant %s", e.Seq, out, e.ReqBody.Text)
		}
		if got := e.ReqHeaders["idempotency-key"]; len(got) != 1 || got[0] == "" {
			t.Errorf("seq %d: idempotency-key %v", e.Seq, got)
		}

		var res Enqueued
		decodeStrict(t, []byte(e.ResBody.Text), &res)
		if e.Status != 201 || len(res.Workflows) != len(r.Workflows) || res.Workflows[0].Namespace != "ttd/dotnet-process-app" {
			t.Errorf("seq %d: response %d %+v", e.Seq, e.Status, res)
		}
	}
}

// TestCapturedCommandsClaim checks CommandKeys against the commands claim .NET put in each enqueue's token.
func TestCapturedCommandsClaim(t *testing.T) {
	for _, e := range capturedWhere(t, isEnqueue) {
		var r EnqueueRequest
		if err := json.Unmarshal([]byte(e.ReqBody.Text), &r); err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(r.Context.CallbackToken, ".")
		claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		var claims struct {
			Commands []string `json:"commands"`
		}
		if err := json.Unmarshal(claimsJSON, &claims); err != nil {
			t.Fatal(err)
		}
		if got := r.CommandKeys(); !slices.Equal(got, claims.Commands) {
			t.Errorf("seq %d: CommandKeys = %v, token has %v", e.Seq, got, claims.Commands)
		}
	}
}

// TestAcquireEnqueueMatchesCapture builds the acquire enqueue of A-12 (seq 605) field by field, as the process
// code will, and compares it with the captured body. Token and state are per-run values and are taken over.
func TestAcquireEnqueueMatchesCapture(t *testing.T) {
	e := capturedWhere(t, func(e captured) bool { return e.Seq == 605 })[0]
	var want EnqueueRequest
	if err := json.Unmarshal([]byte(e.ReqBody.Text), &want); err != nil {
		t.Fatal(err)
	}
	payload := *want.Workflows[0].Steps[0].Command.Data.Payload
	state := *want.Workflows[0].State

	got := EnqueueRequest{
		Labels: map[string]string{
			"processNextSourceTask":   "Task_1",
			"processNextSourceFlow":   "2",
			"processNextTargetTask":   "Task_Pdf",
			"processNextInstanceGuid": "36d311dce87e40bfbe5d04977d3edb73",
		},
		Context: AppContext{
			Actor:                json.RawMessage(`{"userId":30001,"authenticationLevel":3,"nationalIdentityNumber":"01019050188","language":"nb"}`),
			Org:                  "ttd",
			App:                  "dotnet-process-app",
			InstanceOwnerPartyID: 530001,
			InstanceGUID:         "36d311dc-e87e-40bf-be5d-04977d3edb73",
			CallbackToken:        want.Context.CallbackToken,
		},
		Workflows: []Workflow{{
			OperationID: "Process next: Mark instance as processing",
			Steps: []Step{{
				OperationID: "AcquireProcessingStatus",
				Command:     AppCommand("AcquireProcessingStatus", &payload),
			}},
			State:          &state,
			DependsOnHeads: true,
		}},
	}
	out, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, out, []byte(e.ReqBody.Text)) {
		t.Errorf("acquire enqueue differs from the capture\n got %s\nwant %s", out, e.ReqBody.Text)
	}
	if h := e.ReqHeaders["idempotency-key"][0]; h != "process-next-operation-36d311dce87e40bfbe5d04977d3edb73-9" {
		t.Errorf("captured key %q", h)
	}
}

// TestCapturedCollectionsDecode decodes every captured GET collections answer and the engine records.
func TestCapturedCollectionsDecode(t *testing.T) {
	entries := capturedWhere(t, func(e captured) bool {
		return e.Proxy == "engine" && e.Method == "GET" && strings.Contains(e.URL, "/collections/") && e.Status == 200
	})
	bodies := [][]byte{}
	for _, e := range entries {
		bodies = append(bodies, []byte(e.ResBody.Text))
	}
	records, _ := filepath.Glob(filepath.Join(referenceDir, "engine-records/*-collection.json"))
	for _, f := range records {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, b)
	}
	statuses := map[string]bool{}
	for _, b := range bodies {
		var c Collection
		decodeStrict(t, b, &c)
		if c.Key == "" || c.Namespace != "ttd/dotnet-process-app" || len(c.Heads) == 0 || c.CurrentTime == nil || c.CreatedAt == nil {
			t.Errorf("collection %+v", c)
		}
		for _, h := range c.Heads {
			statuses[h.Status] = true
			if h.DatabaseID == "" || h.StepsTotal == nil || h.CreatedAt == nil || h.Labels["processNextInstanceGuid"] == "" {
				t.Errorf("head %+v", h)
			}
		}
	}
	if !statuses[StatusProcessing] || !statuses[StatusCompleted] {
		t.Errorf("statuses seen: %v", statuses)
	}
}

// TestCapturedWorkflowListsDecode decodes the engine records (GET workflows?collectionKey=, states included)
// and the captured list answers that were kept whole.
func TestCapturedWorkflowListsDecode(t *testing.T) {
	var bodies [][]byte
	records, _ := filepath.Glob(filepath.Join(referenceDir, "engine-records/*-workflows.json"))
	for _, f := range records {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, b)
	}
	for _, e := range capturedLog(t) {
		if e.Proxy == "engine" && strings.Contains(e.URL, "/workflows?") && e.ResBody.Omitted == nil && e.Status == 200 {
			bodies = append(bodies, []byte(e.ResBody.Text))
		}
	}
	if len(bodies) < 6 {
		t.Fatalf("only %d list bodies", len(bodies))
	}
	for _, b := range bodies {
		var page struct {
			Data       []WorkflowStatus `json:"data"`
			PageSize   int              `json:"pageSize"`
			TotalCount int              `json:"totalCount"`
			NextCursor *string          `json:"nextCursor"`
		}
		decodeStrict(t, b, &page)
		if len(page.Data) == 0 || page.TotalCount != len(page.Data) {
			t.Errorf("page of %d, total %d", len(page.Data), page.TotalCount)
		}
		for _, w := range page.Data {
			if w.OverallStatus != StatusCompleted || w.Role != "Primary" || len(w.Steps) == 0 ||
				!strings.HasPrefix(w.OperationID, "Process next: ") || w.InitialState == nil {
				t.Errorf("workflow %s %q %s %s steps %d", w.DatabaseID, w.OperationID, w.OverallStatus, w.Role, len(w.Steps))
			}
			for _, s := range w.Steps {
				if s.Command.Type != CommandTypeApp || s.Status != StatusCompleted || s.RetryCount != 0 {
					t.Errorf("step %+v", s)
				}
			}
		}
	}
}

// TestCapturedCallbacksDecode decodes every captured callback body and the app's answer. The running engine
// sends earlierAttemptUnsettled, which the source model does not have; it is the only field left out.
func TestCapturedCallbacksDecode(t *testing.T) {
	for _, e := range capturedWhere(t, isCallback) {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(e.ReqBody.Text), &raw); err != nil {
			t.Fatal(err)
		}
		delete(raw, "earlierAttemptUnsettled")
		trimmed, _ := json.Marshal(raw)
		var cb CallbackRequest
		decodeStrict(t, trimmed, &cb)
		key := e.URL[strings.LastIndex(e.URL, "/")+1:]
		if cb.CommandKey != key || cb.State == nil || cb.StepID != e.ReqHeaders["idempotency-key"][0] ||
			cb.WorkflowID != e.ReqHeaders["workflow-id"][0] || cb.ExecutionReferenceTime.IsZero() {
			t.Errorf("seq %d: callback %+v", e.Seq, cb)
		}

		var res CallbackResponse
		decodeStrict(t, []byte(e.ResBody.Text), &res)
		if res.State == nil || res.Defer != nil {
			t.Errorf("seq %d: answer %+v", e.Seq, res)
		}
		out, _ := json.Marshal(res)
		if !sameJSON(t, out, []byte(e.ResBody.Text)) {
			t.Errorf("seq %d: answer does not round-trip", e.Seq)
		}
	}
}
