package storagetest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// replayRecord is Storage's instance_mutation_idempotency row.
type replayRecord struct {
	instanceKey      string
	previousVersion  int
	producedVersion  int
	createdElementID []string
}

func versionHeader(v storage.Versions) http.Header {
	h := http.Header{}
	h.Set(storage.HeaderInstanceVersion, strconv.Itoa(v.Instance))
	h.Set(storage.HeaderProcessStateVersion, strconv.Itoa(v.ProcessState))
	return h
}

func mutationURL(id string) string { return "instances/" + id + "/mutations" }

// badRequest is a 400 with a plain-text body, as most of Storage's request checks answer.
func badRequest(id, msg string) error {
	return &httpx.Error{Method: "POST", URL: mutationURL(id), Status: http.StatusBadRequest, BodyExcerpt: msg}
}

func problem(id string, status int, typ, title, detail string, h http.Header) error {
	return &httpx.Error{Method: "POST", URL: mutationURL(id), Status: status, Header: h,
		Problem: &httpx.ProblemDetails{Type: typ, Title: title, Detail: detail, Status: status}}
}

func versionMismatch(id string, typ string, v storage.Versions) error {
	title := "Instance version mismatch."
	if typ == storage.ProblemProcessStateVersionMismatch {
		title = "Process state version mismatch."
	}
	return problem(id, http.StatusPreconditionFailed, typ, title, "", versionHeader(v))
}

// setProcess replaces the process state, counts it in the process state version, and archives the instance when
// the state first has an end, as Storage does on every process write.
func (f *Fake) setProcess(in *instance.Instance, s instance.ProcessState) {
	if (in.Process == nil || in.Process.Ended == nil) && s.Ended != nil {
		if in.Status == nil {
			in.Status = &instance.InstanceStatus{}
		}
		ended := *s.Ended
		in.Status.IsArchived, in.Status.Archived = true, &ended
	}
	in.Process = &s
	if v := f.versions[strings.ToLower(in.GUID())]; v != nil {
		v.ProcessState++
	}
}

// addEvents keeps events for ProcessHistory, with the creation time Storage would give them.
func (f *Fake) addEvents(in *instance.Instance, id string, events []instance.InstanceEvent) {
	k := strings.ToLower(in.GUID())
	for _, e := range events {
		e = clone(e)
		if e.Created == nil {
			now := f.now().UTC()
			e.Created = &now
		}
		e.InstanceID = id // as the client sets it
		f.events[k] = append(f.events[k], e)
	}
}

// Events returns the instance events kept for an instance, in the order they were saved.
func (f *Fake) Events(id string) []instance.InstanceEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	k, err := key(id)
	if err != nil {
		return nil
	}
	return clone(f.events[k])
}

// GetInstanceVersioned implements storage.API.
func (f *Fake) GetInstanceVersioned(ctx context.Context, id string) (*instance.Instance, storage.Versions, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "GetInstanceVersioned", id); err != nil {
		return nil, storage.Versions{}, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, storage.Versions{}, err
	}
	out := clone(*in)
	out.Data = visibleData(out.Data)
	return &out, *f.versions[strings.ToLower(in.GUID())], nil
}

// Mutate implements storage.API with Storage's rules, in Storage's order (ST InstanceMutationsController,
// applyinstancemutation.sql): request checks (400), the instance (404), idempotent replay, version fences (412
// instance_version_mismatch, process_state_version_mismatch), expectedProcessStatus (409
// process_status_conflict), the data element plan and the multipart parts (400, 404), blob version (412), then
// the change. Not modelled: authorization, data types and their task bindings, file scan, locks.
func (f *Fake) Mutate(ctx context.Context, id string, m storage.Mutation, parts []storage.MutationPart, o storage.MutationOptions) (*storage.MutationResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "Mutate", id); err != nil {
		return nil, err
	}
	if err := storage.CheckMutation(o, parts); err != nil {
		return nil, err
	}
	// Storage reads expectedProcessStatus with Newtonsoft's StringEnumConverter, which ignores case.
	m.ExpectedProcessStatus = instance.ProcessStatus(strings.ToLower(string(m.ExpectedProcessStatus)))
	if err := checkMutationRequest(id, m, o); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	k := strings.ToLower(in.GUID())
	cur := *f.versions[k]

	if o.IdempotencyKey != "" {
		rec, found := f.replays[strings.ToLower(o.IdempotencyKey)]
		switch {
		case found && rec.instanceKey != k:
			return nil, &httpx.Error{Method: "POST", URL: mutationURL(id), Status: http.StatusConflict,
				BodyExcerpt: "Idempotency key was already used for another instance."}
		case found && (rec.previousVersion != o.IfInstanceVersion || cur.Instance > rec.producedVersion):
			return nil, versionMismatch(id, storage.ProblemInstanceVersionMismatch, cur)
		case found:
			out := clone(*in)
			out.Data = visibleData(out.Data)
			return &storage.MutationResult{Instance: &out, CreatedDataElementIDs: slices.Clone(rec.createdElementID), Replayed: true, Versions: cur}, nil
		}
	}
	if o.IfInstanceVersion > 0 && o.IfInstanceVersion != cur.Instance {
		return nil, versionMismatch(id, storage.ProblemInstanceVersionMismatch, cur)
	}
	if o.IfProcessStateVersion > 0 && o.IfProcessStateVersion != cur.ProcessState {
		return nil, versionMismatch(id, storage.ProblemProcessStateVersionMismatch, cur)
	}
	expected := m.ExpectedProcessStatus
	if expected == "" {
		expected = instance.ProcessStatusIdle
	}
	if s := processStatus(in); s != expected {
		return nil, problem(id, http.StatusConflict, storage.ProblemProcessStatusConflict, "Process status conflict",
			"Process status did not match expected status. Current status: '"+string(s)+"'.", nil)
	}

	plan, err := f.planElements(id, in, m, parts)
	if err != nil {
		return nil, err
	}
	for _, u := range m.UpdateDataElements {
		if v := strings.TrimSpace(u.ExpectedCurrentBlobVersion); v != "" && v != in.Data[plan.updates[u.DataElementID]].BlobVersionID {
			return nil, &httpx.Error{Method: "POST", URL: mutationURL(id), Status: http.StatusPreconditionFailed, Header: versionHeader(cur),
				BodyExcerpt: "Data element " + u.DataElementID + " current blob version did not match expected version."}
		}
	}

	created := f.apply(in, id, m, plan)
	if changesInstance(m) {
		f.versions[k].Instance++
		in.LastChanged = ptr(f.now().UTC())
	}
	now := *f.versions[k]
	if o.IdempotencyKey != "" {
		f.replays[strings.ToLower(o.IdempotencyKey)] = replayRecord{instanceKey: k, previousVersion: o.IfInstanceVersion, producedVersion: now.Instance, createdElementID: slices.Clone(created)}
	}
	out := clone(*in)
	out.Data = visibleData(out.Data)
	if m.DeleteInstance != nil {
		f.remove(in)
	}
	return &storage.MutationResult{Instance: &out, CreatedDataElementIDs: created, Versions: now}, nil
}

func ptr[T any](v T) *T { return &v }

// changesInstance is Storage's "any operation" that moves the instance version; events alone do not.
func changesInstance(m storage.Mutation) bool {
	return len(m.CreateDataElements) > 0 || len(m.UpdateDataElements) > 0 || len(m.DeleteDataElements) > 0 ||
		m.DeleteInstance != nil || hasValues(m.DataValues) || hasValues(m.PresentationTexts) ||
		m.AddCompleteConfirmation || (m.ProcessState != nil && m.ProcessState.State != nil)
}

func hasValues(m map[string]*string) bool { return len(m) > 0 }

// checkMutationRequest is what Storage checks before it loads the instance.
func checkMutationRequest(id string, m storage.Mutation, o storage.MutationOptions) error {
	hasState := m.ProcessState != nil && m.ProcessState.State != nil
	hasEvents := m.ProcessState != nil && len(m.ProcessState.Events) > 0
	dataOps := len(m.CreateDataElements) > 0 || len(m.UpdateDataElements) > 0 || len(m.DeleteDataElements) > 0
	if !dataOps && m.DeleteInstance == nil && !hasValues(m.DataValues) && !hasValues(m.PresentationTexts) &&
		!m.AddCompleteConfirmation && !hasState && !hasEvents {
		return badRequest(id, "The mutation request must contain at least one operation.")
	}
	if d := m.DeleteInstance; d != nil {
		if !d.Hard {
			return badRequest(id, "deleteInstance.hard must be true.")
		}
		unrelated := len(m.CreateDataElements) > 0 || len(m.UpdateDataElements) > 0 || hasValues(m.DataValues) ||
			hasValues(m.PresentationTexts) || m.AddCompleteConfirmation
		standalone := !unrelated && len(m.DeleteDataElements) == 0 && !hasState && !hasEvents &&
			(m.ExpectedProcessStatus == "" || m.ExpectedProcessStatus == instance.ProcessStatusIdle)
		var terminal bool
		if s := m.ProcessState; !unrelated && s != nil && s.State != nil {
			terminal = s.State.Ended != nil && s.State.CurrentTask == nil && strings.TrimSpace(s.State.EndEvent) != "" &&
				s.State.Status == instance.ProcessStatusIdle && m.ExpectedProcessStatus == instance.ProcessStatusProcessing &&
				o.IfInstanceVersion > 0 && o.IfProcessStateVersion > 0 && o.IdempotencyKey != ""
		}
		if !standalone && !terminal {
			return badRequest(id, "deleteInstance cannot be combined with other aggregate mutation operations.")
		}
	}
	if hasState && dataOps {
		return problem(id, http.StatusBadRequest, "", "Bad Request",
			"processState.state cannot be combined with data element creates, updates or deletes.", nil)
	}
	if m.ProcessState != nil {
		// Storage accepts these and then fails every process history read (P40); the client refuses them.
		if err := storage.CheckProcessEvents(m.ProcessState.Events); err != nil {
			return err
		}
		for _, e := range m.ProcessState.Events {
			u := e.User
			if u == nil || (u.UserID == nil && strings.TrimSpace(u.OrgID) == "" && u.SystemUserID == "" && u.EndUserSystemID == nil) ||
				(u.SystemUserID != "" && strings.TrimSpace(u.SystemUserOwnerOrgNo) == "") {
				return badRequest(id, "Invalid user object in User")
			}
		}
	}
	return nil
}

type elementPlan struct {
	updates map[string]int // data id -> index in in.Data
	deletes map[string]int
	parts   map[string]storage.MutationPart
}

// planElements is Storage's plan validation and multipart reading.
func (f *Fake) planElements(id string, in *instance.Instance, m storage.Mutation, parts []storage.MutationPart) (*elementPlan, error) {
	p := &elementPlan{updates: map[string]int{}, deletes: map[string]int{}, parts: map[string]storage.MutationPart{}}
	referenced := map[string]bool{}
	ids := []string{}
	for _, u := range m.UpdateDataElements {
		ids = append(ids, strings.ToLower(u.DataElementID))
	}
	for _, d := range m.DeleteDataElements {
		ids = append(ids, strings.ToLower(d.DataElementID))
	}
	for _, d := range ids {
		if d == "" {
			continue
		}
		if referenced[d] {
			return nil, badRequest(id, fmt.Sprintf("dataElementId '%s' is referenced by more than one operation.", d))
		}
		referenced[d] = true
	}
	expected := map[string]bool{}
	expect := func(name string) error {
		if expected[name] {
			return badRequest(id, fmt.Sprintf("contentPartName '%s' is referenced by more than one operation.", name))
		}
		expected[name] = true
		return nil
	}
	for _, c := range m.CreateDataElements {
		if strings.TrimSpace(c.DataType) == "" {
			return nil, badRequest(id, "createDataElements[].dataType is required.")
		}
		if strings.TrimSpace(c.ContentPartName) == "" {
			return nil, badRequest(id, "createDataElements[].contentPartName is required.")
		}
		if err := expect(c.ContentPartName); err != nil {
			return nil, err
		}
	}
	for _, u := range m.UpdateDataElements {
		if u.DataElementID == "" {
			return nil, badRequest(id, "updateDataElements[].dataElementId is required.")
		}
		i, err := f.elementIndex(in, u.DataElementID)
		if err != nil {
			return nil, err
		}
		p.updates[u.DataElementID] = i
		if v := strings.TrimSpace(u.ExpectedCurrentBlobVersion); v != "" && !validBlobVersionID(v) {
			return nil, problem(id, http.StatusBadRequest, "", "Bad Request", "expectedCurrentBlobVersion must identify a blob version id.", nil)
		}
		content := strings.TrimSpace(u.ContentPartName) != ""
		if content {
			if err := expect(u.ContentPartName); err != nil {
				return nil, err
			}
		}
		if !content && u.ContentType == "" && u.Filename == "" && u.Refs == nil && u.GeneratedFromTask == "" {
			return nil, badRequest(id, "No metadata or content changes were supplied for data element "+u.DataElementID+".")
		}
	}
	if len(parts) == 0 && len(expected) > 0 {
		return nil, badRequest(id, "File parts require a multipart/form-data request.")
	}
	for _, d := range m.DeleteDataElements {
		if d.DataElementID == "" {
			return nil, badRequest(id, "deleteDataElements[].dataElementId is required.")
		}
		i, err := f.elementIndex(in, d.DataElementID)
		if err != nil {
			return nil, err
		}
		p.deletes[d.DataElementID] = i
	}
	for _, part := range parts {
		if !expected[part.Name] {
			return nil, badRequest(id, "Unexpected multipart part '"+part.Name+"'.")
		}
		p.parts[part.Name] = part
	}
	for name := range expected {
		if _, ok := p.parts[name]; !ok {
			return nil, badRequest(id, "No multipart file part named '"+name+"' was supplied.")
		}
	}
	return p, nil
}

// elementIndex finds a data element that is not deleted; Storage answers 404 with a plain-text body otherwise.
func (f *Fake) elementIndex(in *instance.Instance, dataID string) (int, error) {
	if guid.Valid(dataID) {
		for i, d := range in.Data {
			if strings.EqualFold(d.ID, dataID) && (d.DeleteStatus == nil || !d.DeleteStatus.IsHardDeleted) {
				return i, nil
			}
		}
	}
	return 0, &httpx.Error{Method: "POST", URL: mutationURL(in.ID), Status: http.StatusNotFound,
		BodyExcerpt: "Unable to find any data element with id: " + dataID + "."}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func generatedFrom(task string) []instance.Reference {
	if task == "" {
		return []instance.Reference{}
	}
	return []instance.Reference{{Value: task, Relation: instance.RelationGeneratedFrom, ValueType: instance.ReferenceTypeTask}}
}

// apply makes the change and returns the ids of the created elements.
func (f *Fake) apply(in *instance.Instance, id string, m storage.Mutation, p *elementPlan) []string {
	now := f.now().UTC()
	created := []string{}
	for _, c := range m.CreateDataElements {
		part := p.parts[c.ContentPartName]
		d := instance.DataElement{
			ID: guid.New(), InstanceGUID: in.GUID(), DataType: c.DataType,
			ContentType: firstNonEmpty(c.ContentType, part.ContentType), Filename: firstNonEmpty(c.Filename, part.Filename),
			Size: int64(len(part.Content)), Refs: slices.Clone(c.Refs), References: generatedFrom(c.GeneratedFromTask),
			IsRead: true, FileScanResult: instance.FileScanNotApplicable, Created: &now, LastChanged: &now,
			CreatedBy: "fake", LastChangedBy: "fake", BlobVersionID: newBlobVersionID(), Tags: []string{},
		}
		in.Data = append(in.Data, d)
		f.blobs[blobKey(id, d.ID)] = &blob{contentType: d.ContentType, version: 1, bytes: slices.Clone(part.Content)}
		created = append(created, d.ID)
	}
	for _, u := range m.UpdateDataElements {
		d := &in.Data[p.updates[u.DataElementID]]
		if u.ContentType != "" {
			d.ContentType = u.ContentType
		}
		if u.Filename != "" {
			d.Filename = u.Filename
		}
		if u.Refs != nil {
			d.Refs = slices.Clone(u.Refs)
		}
		if u.GeneratedFromTask != "" {
			d.References = generatedFrom(u.GeneratedFromTask)
		}
		if part, ok := p.parts[u.ContentPartName]; ok && u.ContentPartName != "" {
			// A content update sets refs and references from the update, whatever it holds.
			d.ContentType = firstNonEmpty(u.ContentType, part.ContentType)
			d.Filename = firstNonEmpty(u.Filename, part.Filename)
			d.Refs = slices.Clone(u.Refs)
			d.References = generatedFrom(u.GeneratedFromTask)
			d.Size = int64(len(part.Content))
			b := f.blobs[blobKey(id, d.ID)]
			if b == nil {
				b = &blob{}
				f.blobs[blobKey(id, d.ID)] = b
			}
			b.version++
			b.contentType, b.bytes = d.ContentType, slices.Clone(part.Content)
			d.BlobVersionID = newBlobVersionID()
		}
		d.LastChanged = &now
	}
	for _, del := range m.DeleteDataElements {
		in.Data[p.deletes[del.DataElementID]].DeleteStatus = &instance.DeleteStatus{IsHardDeleted: true, HardDeleted: &now}
		delete(f.blobs, blobKey(id, del.DataElementID))
	}
	if hasValues(m.DataValues) {
		in.DataValues = mergeNullable(in.DataValues, m.DataValues)
	}
	if hasValues(m.PresentationTexts) {
		in.PresentationTexts = mergeNullable(in.PresentationTexts, m.PresentationTexts)
	}
	if m.ProcessState != nil {
		if m.ProcessState.State != nil {
			f.setProcess(in, clone(*m.ProcessState.State))
		}
		f.addEvents(in, id, m.ProcessState.Events)
	}
	if m.AddCompleteConfirmation && !slices.ContainsFunc(in.CompleteConfirmations, func(c instance.CompleteConfirmation) bool { return c.StakeholderID == in.Org }) {
		in.CompleteConfirmations = append(in.CompleteConfirmations, instance.CompleteConfirmation{StakeholderID: in.Org, ConfirmedOn: now})
	}
	if m.DeleteInstance != nil {
		if in.Status == nil {
			in.Status = &instance.InstanceStatus{}
		}
		in.Status.IsSoftDeleted, in.Status.IsHardDeleted, in.Status.HardDeleted = true, true, &now
		if in.Status.SoftDeleted == nil {
			in.Status.SoftDeleted = &now
		}
	}
	return created
}

func mergeNullable(dst map[string]string, src map[string]*string) map[string]string {
	plain := map[string]string{}
	for k, v := range src {
		if v != nil {
			plain[k] = *v
		} else {
			plain[k] = ""
		}
	}
	return merge(dst, plain)
}

// historyItem is Storage's ProcessHistoryItem.
type historyItem struct {
	Occured     *time.Time `json:"occured,omitempty"`
	Started     *time.Time `json:"started,omitempty"`
	Ended       *time.Time `json:"ended,omitempty"`
	EventType   string     `json:"eventType,omitempty"`
	ElementID   string     `json:"elementId,omitempty"`
	PerformedBy string     `json:"performedBy"`
}

// ProcessHistory implements storage.API with Storage's mapping of the process events
// (ST/Helpers/ProcessHelper.cs MapInstanceEventsToProcessHistory), quirks included: a task visited twice is
// listed once (P27).
func (f *Fake) ProcessHistory(ctx context.Context, id string) (json.RawMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "ProcessHistory", id); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	history := []*historyItem{}
	find := func(el string) *historyItem {
		for _, h := range history {
			if h.ElementID == el {
				return h
			}
		}
		return nil
	}
	for _, e := range f.events[strings.ToLower(in.GUID())] {
		pi := e.ProcessInfo
		if pi == nil {
			pi = &instance.ProcessState{}
		}
		task := ""
		if pi.CurrentTask != nil {
			task = pi.CurrentTask.ElementID
		}
		by := performedBy(e.User)
		switch e.EventType {
		case "process_StartEvent":
			history = append(history, &historyItem{Occured: orTime(pi.Started, e.Created), EventType: e.EventType, ElementID: pi.StartEvent, PerformedBy: by})
		case "process_EndEvent":
			history = append(history, &historyItem{Occured: pi.Ended, EventType: e.EventType, ElementID: pi.EndEvent, PerformedBy: by})
		case "process_StartTask":
			if h := find(task); h != nil {
				h.Started = e.Created
			} else {
				t := orTime(pi.Started, e.Created)
				history = append(history, &historyItem{EventType: e.EventType, ElementID: task, Started: t, Occured: t, PerformedBy: by})
			}
		case "process_EndTask":
			if h := find(task); h != nil {
				h.Ended = e.Created
			} else {
				t := orTime(pi.Ended, e.Created)
				history = append(history, &historyItem{EventType: e.EventType, ElementID: task, Ended: t, Occured: t, PerformedBy: by})
			}
		}
	}
	b, err := json.Marshal(map[string]any{"processHistory": history})
	return b, err
}

func orTime(a, b *time.Time) *time.Time {
	if a != nil {
		return a
	}
	return b
}

func performedBy(u *instance.PlatformUser) string {
	switch {
	case u == nil:
		return ""
	case u.NationalIdentityNumber != "":
		return u.NationalIdentityNumber
	case u.OrgID != "":
		return u.OrgID
	default:
		return u.SystemUserOwnerOrgNo
	}
}
