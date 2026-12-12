package storagetest_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

func TestFakeSatisfiesMutationContract(t *testing.T) {
	storagetest.ContractMutations(t, context.Background(), storagetest.New(), storagetest.MutationContractConfig{
		Org: "ttd", App: "go-form-app", PartyID: "530001", TaskID: "Task_1", PDFDataType: "ref-data-as-pdf",
	})
}

// newInTask returns a fake with an instance in Task_1, idle, with one form data element.
func newInTask(t *testing.T) (*storagetest.Fake, string, string) {
	t.Helper()
	f := storagetest.New()
	flow := 2
	in, err := f.CreateInstance(context.Background(), "ttd", "app", instance.Instance{
		InstanceOwner: instance.InstanceOwner{PartyID: "530001"},
		Process:       &instance.ProcessState{StartEvent: "StartEvent_1", CurrentTask: &instance.ProcessElementInfo{Flow: &flow, ElementID: "Task_1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	el, err := f.CreateData(context.Background(), in.ID, "skjema", "application/json", []byte(`{}`), storage.DataOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return f, in.ID, el.ID
}

func processing() *instance.ProcessStateUpdate {
	return &instance.ProcessStateUpdate{State: &instance.ProcessState{Status: instance.ProcessStatusProcessing, StartEvent: "StartEvent_1"}}
}

func strp(s string) *string { return &s }

// Each rule of Storage that the fake keeps, as a refusal: status and problem type, or plain-text body.
func TestFakeMutationRefusals(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		setup      func(f *storagetest.Fake, id string) // before the call, after the instance exists
		m          func(dataID string) storage.Mutation
		parts      []storage.MutationPart
		o          func(v storage.Versions) storage.MutationOptions
		wantStatus int
		wantType   string
		wantBody   string
	}{
		{
			name: "no operation", m: func(string) storage.Mutation { return storage.Mutation{DataValues: map[string]*string{}} },
			wantStatus: 400, wantBody: "at least one operation",
		},
		{
			name: "processState with a data operation",
			m: func(d string) storage.Mutation {
				return storage.Mutation{ProcessState: processing(), DeleteDataElements: []storage.DeleteDataElement{{DataElementID: d}}}
			},
			wantStatus: 400, wantBody: "cannot be combined",
		},
		{
			name: "create without a part",
			m: func(string) storage.Mutation {
				return storage.Mutation{CreateDataElements: []storage.CreateDataElement{{DataType: "x", ContentPartName: "create-0"}}}
			},
			wantStatus: 400, wantBody: "require a multipart",
		},
		{
			name: "create without contentPartName",
			m: func(string) storage.Mutation {
				return storage.Mutation{CreateDataElements: []storage.CreateDataElement{{DataType: "x"}}}
			},
			parts:      []storage.MutationPart{{Name: "create-0", ContentType: "a/b"}},
			wantStatus: 400, wantBody: "contentPartName is required",
		},
		{
			name: "part nobody names",
			m: func(string) storage.Mutation {
				return storage.Mutation{CreateDataElements: []storage.CreateDataElement{{DataType: "x", ContentPartName: "create-0"}}}
			},
			parts:      []storage.MutationPart{{Name: "create-0", ContentType: "a/b"}, {Name: "create-1", ContentType: "a/b"}},
			wantStatus: 400, wantBody: "Unexpected multipart part 'create-1'",
		},
		{
			name: "same element twice",
			m: func(d string) storage.Mutation {
				return storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: d, Filename: "a"}}, DeleteDataElements: []storage.DeleteDataElement{{DataElementID: d}}}
			},
			wantStatus: 400, wantBody: "more than one operation",
		},
		{
			name: "update without changes",
			m: func(d string) storage.Mutation {
				return storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: d}}}
			},
			wantStatus: 400, wantBody: "No metadata or content changes",
		},
		{
			name: "unknown element",
			m: func(string) storage.Mutation {
				return storage.Mutation{DeleteDataElements: []storage.DeleteDataElement{{DataElementID: guid.New()}}}
			},
			wantStatus: 404, wantBody: "Unable to find any data element",
		},
		{
			name:       "soft delete of the instance",
			m:          func(string) storage.Mutation { return storage.Mutation{DeleteInstance: &storage.DeleteInstance{}} },
			wantStatus: 400, wantBody: "hard must be true",
		},
		{
			name: "delete of the instance with other operations",
			m: func(string) storage.Mutation {
				return storage.Mutation{DeleteInstance: &storage.DeleteInstance{Hard: true}, DataValues: map[string]*string{"a": strp("b")}}
			},
			wantStatus: 400, wantBody: "cannot be combined",
		},
		{
			name: "event without a user",
			m: func(string) storage.Mutation {
				return storage.Mutation{ProcessState: &instance.ProcessStateUpdate{Events: []instance.InstanceEvent{{EventType: "process_EndTask",
					ProcessInfo: &instance.ProcessState{CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}}}}}}
			},
			wantStatus: 400, wantBody: "Invalid user object",
		},
		{
			name: "stale instance version",
			m:    func(string) storage.Mutation { return storage.Mutation{ProcessState: processing()} },
			o: func(v storage.Versions) storage.MutationOptions {
				return storage.MutationOptions{IfInstanceVersion: v.Instance - 1}
			},
			wantStatus: 412, wantType: storage.ProblemInstanceVersionMismatch,
		},
		{
			name: "stale process state version",
			m:    func(string) storage.Mutation { return storage.Mutation{ProcessState: processing()} },
			o: func(v storage.Versions) storage.MutationOptions {
				return storage.MutationOptions{IfInstanceVersion: v.Instance, IfProcessStateVersion: v.ProcessState + 1}
			},
			wantStatus: 412, wantType: storage.ProblemProcessStateVersionMismatch,
		},
		{
			name: "expected processing while idle",
			m: func(string) storage.Mutation {
				return storage.Mutation{ExpectedProcessStatus: instance.ProcessStatusProcessing, DataValues: map[string]*string{"a": strp("b")}}
			},
			wantStatus: 409, wantType: storage.ProblemProcessStatusConflict,
		},
		{
			name: "unfenced write while processing",
			setup: func(f *storagetest.Fake, id string) {
				_, v, _ := f.GetInstanceVersioned(ctx, id)
				if _, err := f.Mutate(ctx, id, storage.Mutation{ProcessState: processing()}, nil, storage.MutationOptions{IfInstanceVersion: v.Instance}); err != nil {
					panic(err)
				}
			},
			m:          func(string) storage.Mutation { return storage.Mutation{DataValues: map[string]*string{"a": strp("b")}} },
			wantStatus: 409, wantType: storage.ProblemProcessStatusConflict,
		},
		{
			name: "stale blob version",
			m: func(d string) storage.Mutation {
				return storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: d, ContentPartName: "u", ExpectedCurrentBlobVersion: "AAAAAAAAAAAAAAAAAAAAAA"}}}
			},
			parts:      []storage.MutationPart{{Name: "u", ContentType: "application/json", Content: []byte(`{}`)}},
			wantStatus: 412, wantBody: "blob version did not match",
		},
		{
			// Storage refuses a version that is not of its form before comparing it (TryNormalizeExpectedCurrentBlobVersion).
			name: "malformed blob version",
			m: func(d string) storage.Mutation {
				return storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: d, ContentPartName: "u", ExpectedCurrentBlobVersion: "v7"}}}
			},
			parts:      []storage.MutationPart{{Name: "u", ContentType: "application/json", Content: []byte(`{}`)}},
			wantStatus: 400, wantBody: "must identify a blob version id",
		},
		{
			name: "key used on another instance",
			setup: func(f *storagetest.Fake, id string) {
				other, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
				if _, err := f.Mutate(ctx, other.ID, storage.Mutation{DataValues: map[string]*string{"a": strp("b")}}, nil,
					storage.MutationOptions{IfInstanceVersion: 1, IdempotencyKey: "0b2ad3c0-5c4f-4b8e-9a39-6c4f2b8e9a39"}); err != nil {
					panic(err)
				}
			},
			m: func(string) storage.Mutation { return storage.Mutation{DataValues: map[string]*string{"a": strp("b")}} },
			o: func(v storage.Versions) storage.MutationOptions {
				return storage.MutationOptions{IfInstanceVersion: v.Instance, IdempotencyKey: "0b2ad3c0-5c4f-4b8e-9a39-6c4f2b8e9a39"}
			},
			wantStatus: 409, wantBody: "another instance",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, id, dataID := newInTask(t)
			if tt.setup != nil {
				tt.setup(f, id)
			}
			before, v, _ := f.GetInstanceVersioned(ctx, id)
			var o storage.MutationOptions
			if tt.o != nil {
				o = tt.o(v)
			}
			_, err := f.Mutate(ctx, id, tt.m(dataID), tt.parts, o)
			var he *httpx.Error
			if !httpx.IsStatus(err, tt.wantStatus) || storage.ProblemType(err) != tt.wantType {
				t.Fatalf("err = %v (type %q), want %d %q", err, storage.ProblemType(err), tt.wantStatus, tt.wantType)
			}
			if tt.wantBody != "" && (!asError(err, &he) || !strings.Contains(he.BodyExcerpt+detail(he), tt.wantBody)) {
				t.Errorf("err = %v, want body with %q", err, tt.wantBody)
			}
			if tt.wantStatus == 412 {
				if got, ok := storage.ErrorVersions(err); !ok || got != v {
					t.Errorf("ErrorVersions = %+v, %v, want %+v", got, ok, v)
				}
			}
			after, v2, _ := f.GetInstanceVersioned(ctx, id)
			if v2 != v || !sameJSON(before, after) {
				t.Errorf("a refused mutation changed the instance: %+v -> %+v", v, v2)
			}
		})
	}
}

func asError(err error, target **httpx.Error) bool {
	e, ok := err.(*httpx.Error)
	*target = e
	return ok
}

func detail(e *httpx.Error) string {
	if e.Problem == nil {
		return ""
	}
	return e.Problem.Detail
}

func sameJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// Replay: the same key and IfInstanceVersion answer Replayed with the current instance and the ids created the
// first time; once the instance has moved past what that save produced, the repeat is a 412 (Storage's
// instance_already_advanced).
func TestFakeMutationReplay(t *testing.T) {
	ctx := context.Background()
	f, id, _ := newInTask(t)
	_, v, _ := f.GetInstanceVersioned(ctx, id)
	m := storage.Mutation{CreateDataElements: []storage.CreateDataElement{{DataType: "vedlegg", ContentPartName: "create-0", Filename: "a.txt"}}}
	parts := []storage.MutationPart{{Name: "create-0", ContentType: "text/plain", Content: []byte("a")}}
	o := storage.MutationOptions{IfInstanceVersion: v.Instance, IdempotencyKey: guid.New()}
	first, err := f.Mutate(ctx, id, m, parts, o)
	if err != nil || first.Replayed || len(first.CreatedDataElementIDs) != 1 || first.Versions.Instance != v.Instance+1 {
		t.Fatalf("first = %+v, %v", first, err)
	}
	// The body is not compared (P21): another body under the same key is a replay too.
	again, err := f.Mutate(ctx, id, storage.Mutation{DataValues: map[string]*string{"x": strp("y")}}, nil, o)
	if err != nil || !again.Replayed || again.CreatedDataElementIDs[0] != first.CreatedDataElementIDs[0] || again.Versions != first.Versions ||
		len(again.Instance.Data) != 2 || again.Instance.DataValues != nil {
		t.Fatalf("replay = %+v, %v", again, err)
	}
	if _, err := f.Mutate(ctx, id, storage.Mutation{DataValues: map[string]*string{"x": strp("y")}}, nil, storage.MutationOptions{IfInstanceVersion: first.Versions.Instance}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Mutate(ctx, id, m, parts, o); !httpx.IsStatus(err, 412) || storage.ProblemType(err) != storage.ProblemInstanceVersionMismatch {
		t.Errorf("replay after the instance moved on: %v", err)
	}
	other := o
	other.IfInstanceVersion = first.Versions.Instance + 1
	if _, err := f.Mutate(ctx, id, m, parts, other); !httpx.IsStatus(err, 412) {
		t.Errorf("same key, other version: %v", err)
	}
}

// What a save does: versions, archive on the first end, events for the history, content and references of
// updates, data values, complete confirmation, and the refusal of other writes while processing.
func TestFakeMutationEffects(t *testing.T) {
	ctx := context.Background()
	f, id, dataID := newInTask(t)
	_, v0, _ := f.GetInstanceVersioned(ctx, id)

	r, err := f.Mutate(ctx, id, storage.Mutation{ProcessState: processing()}, nil, storage.MutationOptions{IfInstanceVersion: v0.Instance, IfProcessStateVersion: v0.ProcessState})
	if err != nil || r.Versions != (storage.Versions{Instance: v0.Instance + 1, ProcessState: v0.ProcessState + 1}) {
		t.Fatalf("acquire = %+v, %v", r, err)
	}
	for name, call := range map[string]func() error{
		"UpdatePresentationTexts": func() error {
			_, err := f.UpdatePresentationTexts(ctx, id, map[string]string{"a": "b"})
			return err
		},
		"CreateData": func() error {
			_, err := f.CreateData(ctx, id, "x", "text/plain", nil, storage.DataOptions{})
			return err
		},
		"DeleteData":    func() error { return f.DeleteData(ctx, id, dataID, false) },
		"UpdateProcess": func() error { _, err := f.UpdateProcess(ctx, id, instance.ProcessState{}); return err },
		"DeleteInstance": func() error {
			_, err := f.DeleteInstance(ctx, id, true)
			return err
		},
	} {
		if err := call(); !httpx.IsStatus(err, 409) {
			t.Errorf("%s while processing: %v, want 409", name, err)
		}
	}

	cur, _ := f.GetInstance(ctx, id)
	v1 := cur.Data[0].BlobVersionID
	upd, err := f.Mutate(ctx, id, storage.Mutation{
		ExpectedProcessStatus:   instance.ProcessStatusProcessing,
		UpdateDataElements:      []storage.UpdateDataElement{{DataElementID: dataID, ContentPartName: "update-1", ExpectedCurrentBlobVersion: v1, GeneratedFromTask: "Task_1"}},
		DataValues:              map[string]*string{"navn": strp("Kari")},
		AddCompleteConfirmation: true,
	}, []storage.MutationPart{{Name: "update-1", ContentType: "application/json", Content: []byte(`{"navn":"Kari"}`)}}, storage.MutationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	d := upd.Instance.Data[0]
	if d.BlobVersionID == v1 || len(d.BlobVersionID) != 22 || d.Size != 15 || len(d.References) != 1 || d.References[0].Value != "Task_1" ||
		upd.Instance.DataValues["navn"] != "Kari" || len(upd.Instance.CompleteConfirmations) != 1 || upd.Versions.ProcessState != v0.ProcessState+1 {
		t.Errorf("update = %+v %+v", upd.Instance, upd.Versions)
	}
	if c, _ := f.GetData(ctx, id, dataID); string(c.Bytes) != `{"navn":"Kari"}` {
		t.Errorf("content = %s", c.Bytes)
	}

	ended := time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC)
	user := &instance.PlatformUser{OrgID: "ttd"}
	end, err := f.Mutate(ctx, id, storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusProcessing,
		ProcessState: &instance.ProcessStateUpdate{
			State: &instance.ProcessState{Status: instance.ProcessStatusIdle, Ended: &ended, EndEvent: "EndEvent_1"},
			Events: []instance.InstanceEvent{
				{EventType: "process_EndTask", User: user, ProcessInfo: &instance.ProcessState{CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}}},
				{EventType: "process_EndEvent", User: user, ProcessInfo: &instance.ProcessState{Ended: &ended, EndEvent: "EndEvent_1"}},
			},
		},
	}, nil, storage.MutationOptions{})
	if err != nil || !end.Instance.Status.IsArchived || !end.Instance.Status.Archived.Equal(ended) {
		t.Fatalf("end = %+v, %v", end, err)
	}
	if ev := f.Events(id); len(ev) != 2 || ev[0].InstanceID != id || ev[0].Created == nil {
		t.Errorf("events = %+v", ev)
	}
	h, _ := f.ProcessHistory(ctx, id)
	if !strings.Contains(string(h), `"eventType":"process_EndTask","elementId":"Task_1","performedBy":"ttd"`) ||
		!strings.Contains(string(h), `"occured":"2026-12-12T21:00:00Z","eventType":"process_EndEvent","elementId":"EndEvent_1"`) {
		t.Errorf("history = %s", h)
	}

	// The process-ending release may hard delete the instance in the same save.
	_, v, _ := f.GetInstanceVersioned(ctx, id)
	if _, err := f.Mutate(ctx, id, storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusIdle,
		DeleteInstance:        &storage.DeleteInstance{Hard: true},
	}, nil, storage.MutationOptions{IfInstanceVersion: v.Instance, IdempotencyKey: guid.New()}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.GetInstance(ctx, id); !httpx.IsStatus(err, 404) {
		t.Errorf("after delete: %v", err)
	}
}

func TestFakeMutationTokenAndFailures(t *testing.T) {
	f, id, _ := newInTask(t)
	f.RequireToken = true
	m := storage.Mutation{DataValues: map[string]*string{"a": strp("b")}}
	if _, err := f.Mutate(context.Background(), id, m, nil, storage.MutationOptions{}); !httpx.IsStatus(err, 401) {
		t.Errorf("without token: %v", err)
	}
	ctx := storage.WithUserToken(context.Background(), "ORG-JWT")
	if _, _, err := f.GetInstanceVersioned(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Mutate(ctx, id, m, nil, storage.MutationOptions{IdempotencyKey: guid.New()}); err == nil {
		t.Error("key without version accepted")
	}
	rec := f.Record()
	last := rec[len(rec)-1]
	if last.Op != "Mutate" || last.Token != "ORG-JWT" || last.InstanceID != id {
		t.Errorf("record = %+v", last)
	}
	f.Fail = func(op string) error {
		if op == "ProcessHistory" {
			return &httpx.Error{Status: 503}
		}
		return nil
	}
	if _, err := f.ProcessHistory(ctx, id); !httpx.IsStatus(err, 503) {
		t.Errorf("Fail: %v", err)
	}
}

// Versions start at 1 and every write but data values counts, a process write in both.
func TestFakeVersionsCountWrites(t *testing.T) {
	ctx := context.Background()
	f := storagetest.New()
	in, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	_, v, _ := f.GetInstanceVersioned(ctx, in.ID)
	if v != (storage.Versions{Instance: 1, ProcessState: 1}) {
		t.Errorf("new = %+v", v)
	}
	_, _ = f.UpdatePresentationTexts(ctx, in.ID, map[string]string{"a": "b"})
	_, _ = f.UpdateProcess(ctx, in.ID, instance.ProcessState{StartEvent: "StartEvent_1"})
	if _, v, _ = f.GetInstanceVersioned(ctx, in.ID); v != (storage.Versions{Instance: 3, ProcessState: 2}) {
		t.Errorf("after two writes = %+v", v)
	}
	// Data values count no version, as in Storage.
	_, _ = f.UpdateDataValues(ctx, in.ID, map[string]string{"a": "b"})
	if _, v, _ = f.GetInstanceVersioned(ctx, in.ID); v != (storage.Versions{Instance: 3, ProcessState: 2}) {
		t.Errorf("after data values = %+v", v)
	}
}

// PP-1: Storage stores a process event without processInfo and then answers 500 to every process/history read
// of the instance (ProcessHelper.cs). The fake refuses such events, on both write paths, as the client does.
func TestFakeRefusesProcessEventsWithoutProcessInfo(t *testing.T) {
	ctx := context.Background()
	user := &instance.PlatformUser{OrgID: "ttd"}
	for _, e := range []instance.InstanceEvent{
		{EventType: "process_StartTask", User: user},
		{EventType: "process_StartTask", User: user, ProcessInfo: &instance.ProcessState{}},
		{EventType: "process_EndTask", User: user},
		{EventType: "process_EndEvent", User: user, ProcessInfo: &instance.ProcessState{}},
		{EventType: "process_StartEvent", User: user},
	} {
		f, id, _ := newInTask(t)
		m := storage.Mutation{ProcessState: &instance.ProcessStateUpdate{Events: []instance.InstanceEvent{e}}}
		if _, err := f.Mutate(ctx, id, m, nil, storage.MutationOptions{}); err == nil || !strings.Contains(err.Error(), "processInfo") {
			t.Errorf("Mutate with %s %+v: %v, want refused", e.EventType, e.ProcessInfo, err)
		}
		u := instance.ProcessStateUpdate{State: &instance.ProcessState{StartEvent: "StartEvent_1"}, Events: []instance.InstanceEvent{e}}
		if _, err := f.UpdateProcessAndEvents(ctx, id, u); err == nil {
			t.Errorf("UpdateProcessAndEvents with %s: accepted", e.EventType)
		}
		if h, err := f.ProcessHistory(ctx, id); err != nil || string(h) != `{"processHistory":[]}` {
			t.Errorf("history = %s, %v", h, err)
		}
	}
	// Events that history does not map need no processInfo.
	f, id, _ := newInTask(t)
	m := storage.Mutation{ProcessState: &instance.ProcessStateUpdate{Events: []instance.InstanceEvent{{EventType: "Submited", User: user}}}}
	if _, err := f.Mutate(ctx, id, m, nil, storage.MutationOptions{}); err != nil {
		t.Errorf("Submited: %v", err)
	}
}

// Storage reads expectedProcessStatus case-insensitively (Newtonsoft StringEnumConverter).
func TestFakeExpectedProcessStatusIgnoresCase(t *testing.T) {
	ctx := context.Background()
	f, id, _ := newInTask(t)
	if _, err := f.Mutate(ctx, id, storage.Mutation{ExpectedProcessStatus: "Idle", DataValues: map[string]*string{"a": strp("b")}}, nil, storage.MutationOptions{}); err != nil {
		t.Errorf("Idle: %v", err)
	}
	if _, err := f.Mutate(ctx, id, storage.Mutation{ExpectedProcessStatus: "PROCESSING", DataValues: map[string]*string{"a": strp("c")}}, nil, storage.MutationOptions{}); !httpx.IsStatus(err, 409) {
		t.Errorf("PROCESSING while idle: %v, want 409", err)
	}
}

// PP-5: an empty Refs clears the refs, as "refs":[] does in Storage; nil leaves them.
func TestFakeUpdateRefs(t *testing.T) {
	ctx := context.Background()
	f, id, dataID := newInTask(t)
	set := storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: dataID, Refs: []string{guid.New()}}}}
	if _, err := f.Mutate(ctx, id, set, nil, storage.MutationOptions{}); err != nil {
		t.Fatal(err)
	}
	keep := storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: dataID, Filename: "a.json"}}}
	r, err := f.Mutate(ctx, id, keep, nil, storage.MutationOptions{})
	if err != nil || len(r.Instance.Data[0].Refs) != 1 {
		t.Fatalf("nil refs: %+v, %v", r, err)
	}
	clear := storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{DataElementID: dataID, Refs: []string{}}}}
	r, err = f.Mutate(ctx, id, clear, nil, storage.MutationOptions{})
	if err != nil || len(r.Instance.Data[0].Refs) != 0 {
		t.Fatalf("empty refs: %+v, %v", r, err)
	}
}

// PP-12: changing the created ids a caller got does not change what a replay returns.
func TestFakeReplayCreatedIDsAreCopies(t *testing.T) {
	ctx := context.Background()
	f, id, _ := newInTask(t)
	_, v, _ := f.GetInstanceVersioned(ctx, id)
	m := storage.Mutation{CreateDataElements: []storage.CreateDataElement{{DataType: "x", ContentPartName: "create-0"}}}
	parts := []storage.MutationPart{{Name: "create-0", ContentType: "text/plain", Content: []byte("a")}}
	o := storage.MutationOptions{IfInstanceVersion: v.Instance, IdempotencyKey: guid.New()}
	first, err := f.Mutate(ctx, id, m, parts, o)
	if err != nil {
		t.Fatal(err)
	}
	want := first.CreatedDataElementIDs[0]
	first.CreatedDataElementIDs[0] = "tampered"
	again, err := f.Mutate(ctx, id, m, parts, o)
	if err != nil || !again.Replayed || again.CreatedDataElementIDs[0] != want {
		t.Errorf("replay = %+v, %v, want created %s", again, err, want)
	}
}
