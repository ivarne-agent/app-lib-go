package storagetest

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
)

// MutationContractConfig names the app and party a mutation contract run uses. With a real Storage the app needs
// PDFDataType (application/pdf, no taskIds) in its application metadata.
type MutationContractConfig struct {
	Org, App    string
	PartyID     string
	TaskID      string
	PDFDataType string
}

// ContractMutations runs the saves of one process transition through the mutation endpoint, the way the workflow
// callbacks make them, and the refusals they rely on: acquire (idle to processing) with both fences and a key,
// its replay, a stale instance and process state version (412), a wrong expected status (409), a legacy write
// while processing (409) and data values (taken, no version), a create without its part (400), a multipart create of a PDF with generatedFromTask and its
// replay, a commit to the end event with events (archives), the release, the process history and the versions
// read back. ctx must carry a service owner token. The instance is hard deleted at the end.
func ContractMutations(t *testing.T, ctx context.Context, api storage.API, cfg MutationContractConfig) {
	t.Helper()
	flow := 2
	started := time.Now().UTC().Truncate(time.Millisecond)
	task := &instance.ProcessElementInfo{Flow: &flow, Started: &started, ElementID: cfg.TaskID, Name: "Skjema", AltinnTaskType: "data", FlowType: "CompleteCurrentMoveToNext"}
	created, err := api.CreateInstance(ctx, cfg.Org, cfg.App, instance.Instance{
		InstanceOwner: instance.InstanceOwner{PartyID: cfg.PartyID},
		Process:       &instance.ProcessState{Started: &started, StartEvent: "StartEvent_1", CurrentTask: task},
	})
	if err != nil {
		t.Fatalf("CreateInstance: %v", err)
	}
	id := created.ID
	t.Cleanup(func() { cleanupProcessing(t, ctx, api, id) })

	_, v0, err := api.GetInstanceVersioned(ctx, id)
	if err != nil || v0.Instance < 1 || v0.ProcessState < 1 {
		t.Fatalf("GetInstanceVersioned = %+v, %v", v0, err)
	}
	processing := instance.ProcessState{Status: instance.ProcessStatusProcessing, Started: &started, StartEvent: "StartEvent_1", CurrentTask: task}
	acquire := storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusIdle,
		ProcessState:          &instance.ProcessStateUpdate{State: &processing},
	}
	key1 := guid.New()
	o1 := storage.MutationOptions{IfInstanceVersion: v0.Instance, IfProcessStateVersion: v0.ProcessState, IdempotencyKey: key1}
	r1, err := api.Mutate(ctx, id, acquire, nil, o1)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	v1 := storage.Versions{Instance: v0.Instance + 1, ProcessState: v0.ProcessState + 1}
	if r1.Replayed || r1.Versions != v1 || r1.Instance.Process == nil || r1.Instance.Process.Status != instance.ProcessStatusProcessing ||
		len(r1.CreatedDataElementIDs) != 0 {
		t.Errorf("acquire = %+v, versions %+v (want %+v)", r1, r1.Versions, v1)
	}

	r1b, err := api.Mutate(ctx, id, acquire, nil, o1)
	if err != nil || !r1b.Replayed || r1b.Versions != v1 || r1b.Instance.Process.Status != instance.ProcessStatusProcessing {
		t.Errorf("acquire replay = %+v, %v", r1b, err)
	}

	_, err = api.Mutate(ctx, id, acquire, nil, storage.MutationOptions{IfInstanceVersion: v0.Instance, IfProcessStateVersion: v0.ProcessState, IdempotencyKey: guid.New()})
	if !httpx.IsStatus(err, 412) || storage.ProblemType(err) != storage.ProblemInstanceVersionMismatch {
		t.Errorf("stale instance version: %v (type %q), want 412 instance_version_mismatch", err, storage.ProblemType(err))
	} else if v, ok := storage.ErrorVersions(err); !ok || v != v1 {
		t.Errorf("versions with the 412 = %+v, %v, want %+v", v, ok, v1)
	}
	_, err = api.Mutate(ctx, id, storage.Mutation{ProcessState: &instance.ProcessStateUpdate{State: &processing}}, nil,
		storage.MutationOptions{IfInstanceVersion: v1.Instance, IfProcessStateVersion: v0.ProcessState})
	if !httpx.IsStatus(err, 412) || storage.ProblemType(err) != storage.ProblemProcessStateVersionMismatch {
		t.Errorf("stale process state version: %v (type %q), want 412 process_state_version_mismatch", err, storage.ProblemType(err))
	}
	_, err = api.Mutate(ctx, id, acquire, nil, storage.MutationOptions{IfInstanceVersion: v1.Instance, IfProcessStateVersion: v1.ProcessState, IdempotencyKey: guid.New()})
	if !httpx.IsStatus(err, 409) || storage.ProblemType(err) != storage.ProblemProcessStatusConflict {
		t.Errorf("expected idle while processing: %v (type %q), want 409 process_status_conflict", err, storage.ProblemType(err))
	}
	if _, err := api.UpdatePresentationTexts(ctx, id, map[string]string{"a": "b"}); !httpx.IsStatus(err, 409) {
		t.Errorf("PUT presentationtexts while processing: %v, want 409", err)
	}
	// Data values are the exception: taken while processing, and no version moves.
	if in, err := api.UpdateDataValues(ctx, id, map[string]string{"a": "b"}); err != nil || in.DataValues["a"] != "b" {
		t.Errorf("PUT datavalues while processing: %v", err)
	} else if _, v, err := api.GetInstanceVersioned(ctx, id); err != nil || v != v1 {
		t.Errorf("versions after PUT datavalues = %+v, %v, want %+v", v, err, v1)
	}

	pdfBytes := []byte("%PDF-1.4\n% contract\n")
	createPDF := storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusProcessing,
		CreateDataElements: []storage.CreateDataElement{{
			DataType: cfg.PDFDataType, ContentPartName: "create-0", ContentType: "application/pdf", Filename: "Kvittering.pdf", GeneratedFromTask: cfg.TaskID,
		}},
	}
	pdfPart := []storage.MutationPart{{Name: "create-0", ContentType: "application/pdf", Filename: "Kvittering.pdf", Content: pdfBytes}}
	// Not asserted here: processState together with a create. Storage refuses it from altinn-storage 2db1d2d on
	// (and the fake does), the stack's Storage (9e72a9f) takes it.
	if _, err := api.Mutate(ctx, id, createPDF, nil, storage.MutationOptions{IfInstanceVersion: v1.Instance}); !httpx.IsStatus(err, 400) {
		t.Errorf("create without its part: %v, want 400", err)
	}

	key2 := guid.New()
	o2 := storage.MutationOptions{IfInstanceVersion: v1.Instance, IfProcessStateVersion: v1.ProcessState, IdempotencyKey: key2}
	r2, err := api.Mutate(ctx, id, createPDF, pdfPart, o2)
	if err != nil {
		t.Fatalf("create PDF: %v", err)
	}
	v2 := storage.Versions{Instance: v1.Instance + 1, ProcessState: v1.ProcessState}
	if r2.Versions != v2 || len(r2.CreatedDataElementIDs) != 1 {
		t.Fatalf("create PDF = %+v, versions %+v (want %+v)", r2, r2.Versions, v2)
	}
	pdfID := r2.CreatedDataElementIDs[0]
	var el *instance.DataElement
	for i := range r2.Instance.Data {
		if strings.EqualFold(r2.Instance.Data[i].ID, pdfID) {
			el = &r2.Instance.Data[i]
		}
	}
	if el == nil || el.DataType != cfg.PDFDataType || el.Filename != "Kvittering.pdf" || el.Size != int64(len(pdfBytes)) ||
		len(el.References) != 1 || el.References[0].Value != cfg.TaskID || el.References[0].Relation != instance.RelationGeneratedFrom ||
		el.References[0].ValueType != instance.ReferenceTypeTask {
		t.Errorf("created PDF element = %+v", el)
	}
	r2b, err := api.Mutate(ctx, id, createPDF, pdfPart, o2)
	if err != nil || !r2b.Replayed || r2b.Versions != v2 || len(r2b.CreatedDataElementIDs) != 1 || r2b.CreatedDataElementIDs[0] != pdfID {
		t.Errorf("create PDF replay = %+v, %v", r2b, err)
	} else if n := countType(r2b.Instance, cfg.PDFDataType); n != 1 {
		t.Errorf("%d PDF elements after the replay, want 1", n)
	}
	if content, err := api.GetData(ctx, id, pdfID); err != nil || string(content.Bytes) != string(pdfBytes) {
		t.Errorf("GetData of the PDF = %+v, %v", content, err)
	}

	ended := time.Now().UTC().Truncate(time.Millisecond)
	user := &instance.PlatformUser{OrgID: cfg.Org, AuthenticationLevel: 3}
	endState := instance.ProcessState{Status: instance.ProcessStatusProcessing, Started: &started, StartEvent: "StartEvent_1", Ended: &ended, EndEvent: "EndEvent_1"}
	commit := storage.Mutation{
		ExpectedProcessStatus: instance.ProcessStatusProcessing,
		ProcessState: &instance.ProcessStateUpdate{State: &endState, Events: []instance.InstanceEvent{
			{EventType: "process_EndTask", InstanceOwnerPartyID: cfg.PartyID, Created: &ended, User: user,
				ProcessInfo: &instance.ProcessState{Started: &started, StartEvent: "StartEvent_1", CurrentTask: task}},
			{EventType: "process_EndEvent", InstanceOwnerPartyID: cfg.PartyID, Created: &ended, User: user,
				ProcessInfo: &instance.ProcessState{Started: &started, StartEvent: "StartEvent_1", Ended: &ended, EndEvent: "EndEvent_1"}},
		}},
	}
	r3, err := api.Mutate(ctx, id, commit, nil, storage.MutationOptions{IfInstanceVersion: v2.Instance, IfProcessStateVersion: v2.ProcessState, IdempotencyKey: guid.New()})
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	v3 := storage.Versions{Instance: v2.Instance + 1, ProcessState: v2.ProcessState + 1}
	if r3.Versions != v3 || r3.Instance.Status == nil || !r3.Instance.Status.IsArchived || r3.Instance.Status.Archived == nil ||
		r3.Instance.Process.EndEvent != "EndEvent_1" || r3.Instance.Process.CurrentTask != nil {
		t.Errorf("commit = %+v (versions %+v, want %+v)", r3.Instance, r3.Versions, v3)
	}

	release := storage.Mutation{ExpectedProcessStatus: instance.ProcessStatusProcessing, ProcessState: &instance.ProcessStateUpdate{State: ptrTo(endState)}}
	release.ProcessState.State.Status = instance.ProcessStatusIdle
	r4, err := api.Mutate(ctx, id, release, nil, storage.MutationOptions{IfInstanceVersion: v3.Instance, IfProcessStateVersion: v3.ProcessState, IdempotencyKey: guid.New()})
	v4 := storage.Versions{Instance: v3.Instance + 1, ProcessState: v3.ProcessState + 1}
	if err != nil || r4.Versions != v4 || r4.Instance.Process.Status != instance.ProcessStatusIdle {
		t.Fatalf("release = %+v, %v", r4, err)
	}
	if _, v, err := api.GetInstanceVersioned(ctx, id); err != nil || v != v4 {
		t.Errorf("versions read back = %+v, %v, want %+v", v, err, v4)
	}

	raw, err := api.ProcessHistory(ctx, id)
	if err != nil {
		t.Fatalf("ProcessHistory: %v", err)
	}
	var history struct {
		ProcessHistory []struct {
			EventType   string `json:"eventType"`
			ElementID   string `json:"elementId"`
			PerformedBy string `json:"performedBy"`
		} `json:"processHistory"`
	}
	if err := json.Unmarshal(raw, &history); err != nil {
		t.Fatalf("history %s: %v", raw, err)
	}
	var sawTask, sawEnd bool
	for _, h := range history.ProcessHistory {
		sawTask = sawTask || h.EventType == "process_EndTask" && h.ElementID == cfg.TaskID && h.PerformedBy == cfg.Org
		sawEnd = sawEnd || h.EventType == "process_EndEvent" && h.ElementID == "EndEvent_1"
	}
	if !sawTask || !sawEnd {
		t.Errorf("history = %s", raw)
	}
}

func ptrTo[T any](v T) *T { return &v }

func countType(in *instance.Instance, dataType string) int {
	n := 0
	for _, d := range in.Data {
		if d.DataType == dataType {
			n++
		}
	}
	return n
}

// cleanupProcessing hard deletes an instance, releasing it first when a failed run left it processing.
func cleanupProcessing(t *testing.T, ctx context.Context, api storage.API, id string) {
	t.Helper()
	in, v, err := api.GetInstanceVersioned(ctx, id)
	if err != nil {
		t.Logf("cleanup: read %s: %v", id, err)
		return
	}
	if in.Process != nil && in.Process.Status != "" && in.Process.Status != instance.ProcessStatusIdle {
		state := *in.Process
		state.Status = instance.ProcessStatusIdle
		if _, err := api.Mutate(ctx, id, storage.Mutation{ExpectedProcessStatus: in.Process.Status, ProcessState: &instance.ProcessStateUpdate{State: &state}}, nil,
			storage.MutationOptions{IfInstanceVersion: v.Instance}); err != nil {
			t.Logf("cleanup: release %s: %v", id, err)
		}
	}
	if _, err := api.DeleteInstance(ctx, id, true); err != nil {
		t.Logf("cleanup: delete instance %s: %v", id, err)
	}
}
