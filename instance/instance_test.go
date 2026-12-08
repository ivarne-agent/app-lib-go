package instance_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
)

// Captured from the localtest-v2 Storage (see docs/m1-storage-notes.md).
const realInstance = `{"id":"530001/7f594f26-e3c7-4334-8683-902b338a9dcd","instanceOwner":{"partyId":"530001"},"appId":"ttd/go-form-app","org":"ttd","selfLinks":{"platform":"https://platform.local.altinn.cloud/storage/api/v1/instances/530001/7f594f26-e3c7-4334-8683-902b338a9dcd"},"visibleAfter":"2026-12-08T14:46:04.8794209Z","process":{"started":"2026-12-08T10:00:00Z","startEvent":"StartEvent_1","currentTask":{"flow":2,"started":"2026-12-08T10:00:00Z","elementId":"Task_1","name":"Skjema","altinnTaskType":"data","flowType":"CompleteCurrentMoveToNext"}},"status":{"isArchived":false,"isSoftDeleted":false,"isHardDeleted":false,"readStatus":"Unread"},"data":[{"id":"de09c372-b082-4aab-8d78-de26239e9c4c","instanceGuid":"7f594f26-e3c7-4334-8683-902b338a9dcd","dataType":"skjema","contentType":"application/json","blobStoragePath":"ttd/go-form-app/7f594f26/data-elements/AaJWH1","size":14,"blobVersionId":"AaJWH1","locked":false,"isRead":true,"tags":[],"fileScanResult":"NotApplicable","references":[],"created":"2026-12-08T14:47:06.3901262Z","createdBy":"30001","lastChanged":"2026-12-08T14:47:06.390126Z","lastChangedBy":"30001"}],"created":"2026-12-08T14:46:04.8794209Z","createdBy":"30001","lastChanged":"2026-12-08T14:47:06.52917Z","lastChangedBy":"30001"}`

func TestDecodeRealInstance(t *testing.T) {
	var in instance.Instance
	if err := json.Unmarshal([]byte(realInstance), &in); err != nil {
		t.Fatal(err)
	}
	if in.ID != "530001/7f594f26-e3c7-4334-8683-902b338a9dcd" || in.InstanceOwner.PartyID != "530001" || in.Org != "ttd" {
		t.Errorf("instance = %+v", in)
	}
	if in.GUID() != "7f594f26-e3c7-4334-8683-902b338a9dcd" || in.AppName() != "go-form-app" {
		t.Errorf("GUID/AppName = %q %q", in.GUID(), in.AppName())
	}
	task := in.Process.CurrentTask
	if task.ElementID != "Task_1" || task.AltinnTaskType != "data" || task.Flow == nil || *task.Flow != 2 || task.FlowType != "CompleteCurrentMoveToNext" {
		t.Errorf("task = %+v", task)
	}
	if in.Process.StartEvent != "StartEvent_1" || in.Process.Started == nil || !in.Process.Started.Equal(time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("process = %+v", in.Process)
	}
	if in.Status.ReadStatus != instance.ReadStatusUnread || in.Status.IsArchived {
		t.Errorf("status = %+v", in.Status)
	}
	d := in.DataElementsOfType("skjema")
	if len(d) != 1 || d[0].Size != 14 || !d[0].IsRead || d[0].ContentType != "application/json" || d[0].FileScanResult != instance.FileScanNotApplicable {
		t.Errorf("data = %+v", d)
	}
	if len(in.DataElementsOfType("other")) != 0 {
		t.Error("DataElementsOfType should filter")
	}
	if in.Extra != nil {
		t.Errorf("Extra = %v, want none: every property of the real response has a field", in.Extra)
	}
}

// A real response must come back unchanged (same properties and values) when marshalled again.
func TestRealInstanceRoundTrips(t *testing.T) {
	var in instance.Instance
	if err := json.Unmarshal([]byte(realInstance), &in); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var want, got map[string]any
	_ = json.Unmarshal([]byte(realInstance), &want)
	_ = json.Unmarshal(out, &got)
	// empty arrays Storage writes ("tags":[], "references":[]) are dropped by omitempty; everything else stays.
	for _, d := range want["data"].([]any) {
		delete(d.(map[string]any), "tags")
		delete(d.(map[string]any), "references")
	}
	if !jsonEqual(want, got) {
		t.Errorf("round trip differs:\nwant %v\ngot  %v", want, got)
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestUnknownPropertiesSurviveReadModifyWrite(t *testing.T) {
	const src = `{"id":"1/g","futureTop":{"a":[1,2]},"instanceOwner":{"partyId":"1","futureOwner":true},
	 "process":{"startEvent":"S","futureProc":"x","currentTask":{"elementId":"Task_1","futureTask":42}},
	 "status":{"isArchived":false,"futureStatus":null},
	 "data":[{"id":"d","dataType":"t","size":3,"locked":false,"isRead":true,"futureData":"y","deleteStatus":{"isHardDeleted":false,"futureDel":1}}],
	 "completeConfirmations":[{"stakeholderId":"ttd","confirmedOn":"2026-01-01T00:00:00Z","futureCC":1}]}`
	var in instance.Instance
	if err := json.Unmarshal([]byte(src), &in); err != nil {
		t.Fatal(err)
	}
	if string(in.Extra["futureTop"]) != `{"a":[1,2]}` {
		t.Errorf("Extra = %v", in.Extra)
	}
	in.Process.CurrentTask.Name = "changed" // modify
	out, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	_ = json.Unmarshal(out, &got)
	checks := map[string]any{
		"futureTop":                        map[string]any{"a": []any{1.0, 2.0}},
		"instanceOwner.futureOwner":        true,
		"process.futureProc":               "x",
		"process.currentTask.futureTask":   42.0,
		"process.currentTask.name":         "changed",
		"status.futureStatus":              nil,
		"data.0.futureData":                "y",
		"data.0.deleteStatus.futureDel":    1.0,
		"completeConfirmations.0.futureCC": 1.0,
	}
	for path, want := range checks {
		if v, ok := lookup(got, path); !ok || !jsonEqual(v, want) {
			t.Errorf("%s = %v (present %v), want %v", path, v, ok, want)
		}
	}
	// Known fields are not duplicated in Extra, and Extra is not emitted as a property.
	if _, ok := got["Extra"]; ok {
		t.Error("Extra leaked into JSON")
	}
}

func lookup(v any, path string) (any, bool) {
	for _, part := range strings.Split(path, ".") {
		switch x := v.(type) {
		case map[string]any:
			var ok bool
			if v, ok = x[part]; !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}

func TestKnownFieldsMatchCaseInsensitivelyAndAreNotExtra(t *testing.T) {
	var o instance.InstanceOwner
	if err := json.Unmarshal([]byte(`{"PartyId":"5"}`), &o); err != nil {
		t.Fatal(err)
	}
	if o.PartyID != "5" || o.Extra != nil {
		t.Errorf("owner = %+v", o)
	}
}

func TestDataElementDefaultsAndExplicitFalse(t *testing.T) {
	var d instance.DataElement
	if err := json.Unmarshal([]byte(`{"id":"x"}`), &d); err != nil {
		t.Fatal(err)
	}
	if !d.IsRead {
		t.Error("missing isRead must default to true like the .NET model")
	}
	if err := json.Unmarshal([]byte(`{"id":"x","isRead":false}`), &d); err != nil || d.IsRead {
		t.Errorf("explicit false lost: %+v %v", d, err)
	}
	out, _ := json.Marshal(instance.DataElement{ID: "x"})
	for _, want := range []string{`"isRead":false`, `"locked":false`, `"size":0`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s lacks %s: the always-written fields must not use omitempty", out, want)
		}
	}
}

func TestTemplateMarshalling(t *testing.T) {
	flow := 2
	started := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	tmpl := instance.Instance{
		InstanceOwner: instance.InstanceOwner{PartyID: "530001"},
		Process: &instance.ProcessState{
			Started: &started, StartEvent: "StartEvent_1",
			CurrentTask: &instance.ProcessElementInfo{Flow: &flow, ElementID: "Task_1", Name: "Skjema", AltinnTaskType: "data", Started: &started},
		},
	}
	got, err := json.Marshal(tmpl)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"instanceOwner":{"partyId":"530001"},"process":{"started":"2026-12-08T10:00:00Z","currentTask":{"flow":2,"started":"2026-12-08T10:00:00Z","elementId":"Task_1","name":"Skjema","altinnTaskType":"data"},"startEvent":"StartEvent_1"}}`
	if !jsonEqual(mustMap(t, want), mustMap(t, string(got))) {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func mustMap(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestQueryResponseNullNext(t *testing.T) {
	const src = `{"count":1,"self":"http://x/instances?a=b","next":null,"instances":[` + realInstance + `]}`
	var q instance.QueryResponse
	if err := json.Unmarshal([]byte(src), &q); err != nil {
		t.Fatal(err)
	}
	if q.Count != 1 || q.Next != "" || len(q.Instances) != 1 || q.Instances[0].Org != "ttd" {
		t.Errorf("q = %+v", q)
	}
}

func TestProcessStateUpdateAndEventMarshal(t *testing.T) {
	uid := 30001
	u := instance.ProcessStateUpdate{
		State:  &instance.ProcessState{StartEvent: "StartEvent_1"},
		Events: []instance.InstanceEvent{{InstanceID: "1/g", EventType: "process_StartEvent", User: &instance.PlatformUser{UserID: &uid, AuthenticationLevel: 3}}},
	}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"state":{"startEvent":"StartEvent_1"},"events":[{"instanceId":"1/g","eventType":"process_StartEvent","user":{"userId":30001,"authenticationLevel":3}}]}`
	if !jsonEqual(mustMap(t, want), mustMap(t, string(b))) {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}

func TestSplitID(t *testing.T) {
	tests := []struct {
		id      string
		party   int
		guid    string
		wantErr bool
	}{
		{"530001/abc", 530001, "abc", false},
		{"abc", 0, "", true},
		{"x/abc", 0, "", true},
		{"1/", 0, "", true},
	}
	for _, tc := range tests {
		p, g, err := instance.SplitID(tc.id)
		if (err != nil) != tc.wantErr || p != tc.party || g != tc.guid {
			t.Errorf("SplitID(%q) = %d %q %v", tc.id, p, g, err)
		}
	}
}

func TestNullAndEmptyObjects(t *testing.T) {
	var in instance.Instance
	if err := json.Unmarshal([]byte(`{}`), &in); err != nil || in.Extra != nil {
		t.Errorf("empty object: %+v %v", in, err)
	}
	var p *instance.ProcessState
	if err := json.Unmarshal([]byte(`{"process":null}`), &struct{ P **instance.ProcessState }{&p}); err != nil {
		t.Error(err)
	}
	if err := json.Unmarshal([]byte(`[1]`), &in); err == nil {
		t.Error("array must not decode into Instance")
	}
}

// Known properties are written in the order of the model, whatever the order of the input, and unknown
// properties are kept after them.
func TestUnknownPropertiesAreKeptAfterKnownOnesInModelOrder(t *testing.T) {
	in := `{"zzNew":{"k":[1,2]},"id":"1/a","aaNew":true,"appId":"o/a","org":"o","instanceOwner":{"partyId":"1","ownerNew":1},"data":[{"id":"d","size":1,"locked":false,"isRead":false,"dataNew":"x"}]}`
	var i instance.Instance
	if err := json.Unmarshal([]byte(in), &i); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(i)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"1/a","appId":"o/a","org":"o","instanceOwner":{"partyId":"1","ownerNew":1},"data":[{"id":"d","size":1,"locked":false,"isRead":false,"dataNew":"x"}],"aaNew":true,"zzNew":{"k":[1,2]}}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestSplitAppID(t *testing.T) {
	for _, tc := range []struct {
		in       string
		org, app string
		ok       bool
	}{
		{"ttd/go-form-app", "ttd", "go-form-app", true},
		{"", "", "", false},
		{"ttd", "", "", false},
		{"/app", "", "", false},
		{"ttd/", "", "", false},
		{"ttd/a/b", "", "", false},
	} {
		org, app, ok := instance.SplitAppID(tc.in)
		if org != tc.org || app != tc.app || ok != tc.ok {
			t.Errorf("SplitAppID(%q) = %q, %q, %v", tc.in, org, app, ok)
		}
	}
}
