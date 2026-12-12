// Package storagetest provides an in-memory storage.API for handler tests, and a contract test that checks the
// fake and the real client behave the same for the flows the handlers use.
//
// The fake is deliberately simple. It does what Storage does visibly (ids, owner and app from the template,
// created and last-changed times, status defaults, data element metadata, versioned blobs, soft/hard delete of
// instances, instance and process state versions, the mutation endpoint's rules, process events and history,
// the refusal of other writes while the process is "processing") and none of what needs the platform: no
// authorization, no application metadata, so no data type, content type or task binding checks.
package storagetest

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// Fake is an in-memory storage.API. The zero value is not usable; use New. It is safe for concurrent use.
type Fake struct {
	now       func() time.Time
	instances map[string]*instance.Instance // by instance id
	blobs     map[string]*blob              // by instance id + "/" + data id
	versions  map[string]*storage.Versions  // by instance key
	events    map[string][]instance.InstanceEvent
	replays   map[string]replayRecord // by lower-case idempotency key
	// Fail, when set, is asked before every call with the operation name ("CreateInstance", "GetData", ...)
	// and its error is returned instead of performing the call. Use httpx.Error values to mimic Storage.
	Fail func(op string) error
	// TokenFromContext finds the user token when storage.WithUserToken was not used, like
	// storage.Options.TokenFromContext of the real client.
	TokenFromContext func(ctx context.Context) (string, bool)
	// Calls lists the operation names in call order. Record has the same calls with their tokens.
	Calls []string
	// RequireToken makes every call fail with 401 unless the context carries a user token, as the real
	// Storage does and the real client enforces. Off by default.
	RequireToken bool
	// PageSize, when above zero, makes QueryInstances behave as if Storage returned PageSize instances per
	// page: one recorded call per page, and the MaxPages limit applies. Zero returns everything at once.
	PageSize int
	// MaxPages is the page limit with PageSize; zero means storage.DefaultMaxPages.
	MaxPages int
	// TaskBindings, when non-nil, makes the fake check task bindings like Storage's
	// DataTypeExtensions.GetTaskBindingConflict: it maps a data type id to DataType.taskIds from the app
	// metadata. CreateData, ReplaceData, DeleteData and UpdateDataElement of a data type with task ids fail
	// with 409 (problem type task_binding_conflict) unless the instance's current task is one of them. Data
	// types missing from the map, or with no task ids, are unbound. Nil checks nothing.
	TaskBindings map[string][]string
	// AutoDeleteOnProcessEnd lists the data types with appLogic.autoDeleteOnProcessEnd, which only matters
	// with TaskBindings: DeleteData of such a type is allowed once the process has ended, as in Storage.
	AutoDeleteOnProcessEnd map[string]bool
	record                 []Call
	mu                     sync.Mutex
}

// Call is one recorded Storage call.
type Call struct {
	// Op is the operation name, such as "GetInstance".
	Op string
	// Token is the user token the call carried, empty if none.
	Token string
	// InstanceID is the instance id argument as given, empty for operations without one.
	InstanceID string
}

// Record returns the calls made so far, with the token each carried, so a test can assert that every Storage call
// carried the token of the request that caused it.
func (f *Fake) Record() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.record)
}

type blob struct {
	contentType string
	version     int
	bytes       []byte
}

var _ storage.API = (*Fake)(nil)

// New returns an empty fake.
func New() *Fake {
	return &Fake{
		now: time.Now, instances: map[string]*instance.Instance{}, blobs: map[string]*blob{},
		versions: map[string]*storage.Versions{}, events: map[string][]instance.InstanceEvent{}, replays: map[string]replayRecord{},
	}
}

// enter records the call and applies the token rule and Fail. The caller holds f.mu.
func (f *Fake) enter(ctx context.Context, op, instanceID string) error {
	tok, ok := storage.ContextToken(ctx)
	if !ok && f.TokenFromContext != nil {
		tok, ok = f.TokenFromContext(ctx)
	}
	if !ok {
		tok = ""
	}
	f.Calls = append(f.Calls, op)
	f.record = append(f.record, Call{Op: op, Token: tok, InstanceID: instanceID})
	if f.RequireToken && tok == "" {
		return &httpx.Error{Method: "GET", URL: "instances", Status: http.StatusUnauthorized}
	}
	if f.Fail != nil {
		return f.Fail(op)
	}
	return nil
}

func notFound(what string) error {
	return &httpx.Error{Method: "GET", URL: what, Status: http.StatusNotFound}
}

func clone[T any](v T) T {
	b, _ := json.Marshal(v)
	var out T
	_ = json.Unmarshal(b, &out)
	return out
}

// CreateInstance implements storage.API.
func (f *Fake) CreateInstance(ctx context.Context, org, app string, tmpl instance.Instance) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "CreateInstance", ""); err != nil {
		return nil, err
	}
	if tmpl.InstanceOwner.PartyID == "" {
		return nil, &httpx.Error{Method: "POST", URL: "instances", Status: http.StatusBadRequest,
			BodyExcerpt: "Cannot create an instance without an instanceOwner.PartyId."}
	}
	now := f.now().UTC()
	in := clone(tmpl)
	in.ID = tmpl.InstanceOwner.PartyID + "/" + guid.New()
	in.AppID, in.Org = org+"/"+app, org
	in.Created, in.LastChanged = &now, &now
	in.CreatedBy, in.LastChangedBy = "fake", "fake"
	in.Data = []instance.DataElement{}
	if in.VisibleAfter == nil {
		in.VisibleAfter = &now
	}
	if in.Status == nil {
		in.Status = &instance.InstanceStatus{}
	}
	if in.Status.ReadStatus == "" {
		in.Status.ReadStatus = instance.ReadStatusUnread
	}
	in.SelfLinks = &instance.ResourceLinks{Platform: "http://fake/storage/api/v1/instances/" + in.ID}
	f.instances[strings.ToLower(in.GUID())] = &in
	f.versions[strings.ToLower(in.GUID())] = &storage.Versions{Instance: 1, ProcessState: 1}
	out := clone(in)
	return &out, nil
}

// key checks that id is "{partyId}/{guid}", as the real client does before it sends anything, and returns the
// key of the instance. Like Storage, the fake finds an instance by its guid only: the party in the id is not
// compared with the instance owner.
func key(id string) (string, error) {
	_, g, err := instance.SplitID(id)
	if err != nil {
		return "", fmt.Errorf("storage: %w", err)
	}
	if !guid.Valid(g) {
		return "", fmt.Errorf("storage: instance id %q does not end in a guid", id)
	}
	return strings.ToLower(g), nil
}

func (f *Fake) get(id string) (*instance.Instance, error) {
	k, err := key(id)
	if err != nil {
		return nil, err
	}
	in, ok := f.instances[k]
	if !ok {
		return nil, notFound("instances/" + id)
	}
	return in, nil
}

// GetInstance implements storage.API.
func (f *Fake) GetInstance(ctx context.Context, id string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "GetInstance", id); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	out := clone(*in)
	out.Data = visibleData(out.Data)
	return &out, nil
}

// visibleData drops elements marked hard deleted, as Storage does for end users.
func visibleData(data []instance.DataElement) []instance.DataElement {
	out := []instance.DataElement{}
	for _, d := range data {
		if d.DeleteStatus == nil || !d.DeleteStatus.IsHardDeleted {
			out = append(out, d)
		}
	}
	return out
}

// QueryInstances implements storage.API. It understands appId, org, instanceOwner.partyId, status.isArchived
// and status.isSoftDeleted, which is what the handlers use.
func (f *Fake) QueryInstances(ctx context.Context, q url.Values) ([]instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "QueryInstances", ""); err != nil {
		return nil, err
	}
	var out []instance.Instance
	for _, in := range f.instances {
		if matches(in, q) {
			c := clone(*in)
			c.Data = visibleData(c.Data)
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b instance.Instance) int { return a.Created.Compare(*b.Created) })
	if f.PageSize > 0 {
		pages := max(1, (len(out)+f.PageSize-1)/f.PageSize)
		limit := cmp.Or(f.MaxPages, storage.DefaultMaxPages)
		for p := 1; p < min(pages, limit); p++ {
			f.Calls = append(f.Calls, "QueryInstances")
			f.record = append(f.record, f.record[len(f.record)-1])
		}
		if pages > limit {
			return nil, &storage.PageLimitError{Limit: limit}
		}
	}
	return out, nil
}

func matches(in *instance.Instance, q url.Values) bool {
	for key, vals := range q {
		v := vals[0]
		var ok bool
		switch key {
		case "appId":
			ok = in.AppID == v
		case "org":
			ok = in.Org == v
		case "instanceOwner.partyId":
			ok = in.InstanceOwner.PartyID == v
		case "status.isArchived":
			ok = strconv.FormatBool(in.Status.IsArchived) == v
		case "status.isSoftDeleted":
			ok = strconv.FormatBool(in.Status.IsSoftDeleted) == v
		default:
			ok = true // not modelled
		}
		if !ok {
			return false
		}
	}
	return true
}

// ActiveInstances implements storage.API.
func (f *Fake) ActiveInstances(ctx context.Context, org, app string, partyID int) ([]instance.Instance, error) {
	return f.QueryInstances(ctx, url.Values{
		"appId": {org + "/" + app}, "instanceOwner.partyId": {strconv.Itoa(partyID)},
		"status.isArchived": {"false"}, "status.isSoftDeleted": {"false"},
	})
}

// DeleteInstance implements storage.API.
func (f *Fake) DeleteInstance(ctx context.Context, id string, hard bool) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "DeleteInstance", id); err != nil {
		return nil, err
	}
	in, err := f.writable(id)
	if err != nil {
		return nil, err
	}
	now := f.now().UTC()
	in.Status.IsSoftDeleted, in.Status.SoftDeleted = true, &now
	f.bump(in, false)
	if hard {
		in.Status.IsHardDeleted, in.Status.HardDeleted = true, &now
		f.remove(in)
	}
	out := clone(*in)
	return &out, nil
}

func (f *Fake) touch(in *instance.Instance) {
	now := f.now().UTC()
	in.LastChanged = &now
	f.bump(in, false)
}

// bump counts a write in the instance's versions; process is true for a write of the process state.
func (f *Fake) bump(in *instance.Instance, process bool) {
	v := f.versions[strings.ToLower(in.GUID())]
	if v == nil {
		v = &storage.Versions{Instance: 1, ProcessState: 1}
		f.versions[strings.ToLower(in.GUID())] = v
	}
	v.Instance++
	if process {
		v.ProcessState++
	}
}

// remove forgets a hard deleted instance. Its idempotency records stay, as in Storage.
func (f *Fake) remove(in *instance.Instance) {
	k := strings.ToLower(in.GUID())
	delete(f.instances, k)
	delete(f.versions, k)
	delete(f.events, k)
}

// processStatus is the stored process status; absent counts as idle.
func processStatus(in *instance.Instance) instance.ProcessStatus {
	if in.Process == nil || in.Process.Status == "" {
		return instance.ProcessStatusIdle
	}
	return in.Process.Status
}

// writable returns the instance for a write outside the mutation endpoint, which Storage refuses with 409 while
// the process is not idle (ProcessStatusHelper.EnsureExpectedStatus).
func (f *Fake) writable(id string) (*instance.Instance, error) {
	return f.writableChecked(id, nil)
}

// writableChecked is writable with checks that Storage's controller makes before the write that finds the
// process busy, such as the task binding.
func (f *Fake) writableChecked(id string, check func(in *instance.Instance) error) (*instance.Instance, error) {
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	if check != nil {
		if err := check(in); err != nil {
			return nil, err
		}
	}
	if s := processStatus(in); s != instance.ProcessStatusIdle {
		return nil, &httpx.Error{Method: "PUT", URL: "instances/" + id, Status: http.StatusConflict,
			BodyExcerpt: "Process status did not match expected status. Current status: '" + string(s) + "'."}
	}
	return in, nil
}

// UpdateProcess implements storage.API.
func (f *Fake) UpdateProcess(ctx context.Context, id string, state instance.ProcessState) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "UpdateProcess", id); err != nil {
		return nil, err
	}
	in, err := f.writable(id)
	if err != nil {
		return nil, err
	}
	f.setProcess(in, clone(state))
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

// UpdateProcessAndEvents implements storage.API. The events are kept for ProcessHistory.
func (f *Fake) UpdateProcessAndEvents(ctx context.Context, id string, u instance.ProcessStateUpdate) (*instance.Instance, error) {
	if u.State == nil {
		return nil, &httpx.Error{Method: "PUT", URL: id, Status: http.StatusBadRequest, BodyExcerpt: "Invalid instance state"}
	}
	if err := storage.CheckProcessEvents(u.Events); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "UpdateProcessAndEvents", id); err != nil {
		return nil, err
	}
	in, err := f.writable(id)
	if err != nil {
		return nil, err
	}
	f.setProcess(in, clone(*u.State))
	f.addEvents(in, id, u.Events)
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

func merge(dst map[string]string, src map[string]string) map[string]string {
	if dst == nil {
		dst = map[string]string{}
	}
	for k, v := range src {
		if v == "" {
			delete(dst, k)
		} else {
			dst[k] = v
		}
	}
	if len(dst) == 0 {
		return nil
	}
	return dst
}

// UpdateDataValues implements storage.API. Unlike the other writes it is accepted while processing and moves no
// version, as in Storage (InstancesController.UpdateDataValues).
func (f *Fake) UpdateDataValues(ctx context.Context, id string, values map[string]string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "UpdateDataValues", id); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	// Storage takes data values while the process is processing and counts no version for them.
	in.DataValues = merge(in.DataValues, values)
	in.LastChanged = ptr(f.now().UTC())
	out := clone(*in)
	return &out, nil
}

// UpdatePresentationTexts implements storage.API.
func (f *Fake) UpdatePresentationTexts(ctx context.Context, id string, texts map[string]string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "UpdatePresentationTexts", id); err != nil {
		return nil, err
	}
	in, err := f.writable(id)
	if err != nil {
		return nil, err
	}
	in.PresentationTexts = merge(in.PresentationTexts, texts)
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

func (f *Fake) element(in *instance.Instance, dataID string) (int, error) {
	if !guid.Valid(dataID) {
		return 0, fmt.Errorf("storage: data id %q is not a guid", dataID)
	}
	for i, d := range in.Data {
		if strings.EqualFold(d.ID, dataID) && (d.DeleteStatus == nil || !d.DeleteStatus.IsHardDeleted) {
			return i, nil
		}
	}
	return 0, notFound("data/" + dataID)
}

// blobKey is by instance guid, like the instances.
func blobKey(instanceID, dataID string) string {
	k, _ := key(instanceID)
	return k + "/" + strings.ToLower(dataID)
}

// taskBindingConflict is DataTypeExtensions.GetTaskBindingConflict. The caller holds f.mu.
func (f *Fake) taskBindingConflict(in *instance.Instance, dataType string, isDelete bool) error {
	tasks := f.TaskBindings[dataType]
	if len(tasks) == 0 {
		return nil
	}
	current := ""
	if in.Process != nil && in.Process.CurrentTask != nil {
		current = in.Process.CurrentTask.ElementID
	}
	if current != "" && slices.Contains(tasks, current) {
		return nil
	}
	if isDelete && f.AutoDeleteOnProcessEnd[dataType] && in.Process != nil && in.Process.Ended != nil {
		return nil
	}
	detail := "Data element of type " + dataType + " can only be modified in " + strings.Join(tasks, ", ")
	if current == "" {
		detail += " (no current task)"
	} else {
		detail += " (current task " + current + ")"
	}
	return &httpx.Error{
		Method: "POST", URL: "instances/" + in.ID + "/data", Status: http.StatusConflict, BodyExcerpt: detail,
		Problem: &httpx.ProblemDetails{Type: "task_binding_conflict", Title: "Task binding conflict", Status: http.StatusConflict, Detail: detail},
	}
}

// checkElementBinding is the task binding check for an existing element; an unknown element is left to the
// caller's 404.
func (f *Fake) checkElementBinding(in *instance.Instance, dataID string, isDelete bool) error {
	i, err := f.element(in, dataID)
	if err != nil {
		return nil
	}
	return f.taskBindingConflict(in, in.Data[i].DataType, isDelete)
}

// storedFilename is what Storage stores for the file name that the client sends in Content-Disposition: it reads
// the header, then URL-decodes the name (HttpUtility.UrlDecode: '+' is a space, a bad %-sequence stays).
func storedFilename(name string) string {
	if name == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(storage.ContentDisposition(name))
	if err != nil {
		return name
	}
	raw := params["filename"]
	if dec, err := url.QueryUnescape(raw); err == nil {
		return dec
	}
	return raw
}

// UpdateDataElement implements storage.API with DataController.Update: 400 when the element's instanceGuid or
// id differ from the path or its dataType from the stored one, 404 for an unknown or hard deleted element,
// the task binding conflict, 409 while the process is not idle (updatedataelement.sql), and the lock ignored.
// Only locked, refs, references, tags, userDefinedMetadata, metadata, deleteStatus, lastChanged and
// lastChangedBy are taken from el, like Storage; lastChanged is set to now when el has none. Not modelled:
// authorization.
func (f *Fake) UpdateDataElement(ctx context.Context, id string, el instance.DataElement) (*instance.DataElement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "UpdateDataElement", id); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(el.InstanceGUID, in.GUID()) || el.InstanceGUID != strings.ToLower(el.InstanceGUID) || el.ID != strings.ToLower(el.ID) || !guid.Valid(el.ID) {
		return nil, &httpx.Error{Method: "PUT", URL: "dataelements", Status: http.StatusBadRequest, BodyExcerpt: "Mismatch between path and dataElement content"}
	}
	i, err := f.element(in, el.ID)
	if err != nil {
		return nil, err
	}
	d := &in.Data[i]
	if el.DataType != d.DataType {
		return nil, &httpx.Error{Method: "PUT", URL: "dataelements", Status: http.StatusBadRequest, BodyExcerpt: "You can't change dataElement.DataType in an update request"}
	}
	if err := f.taskBindingConflict(in, d.DataType, false); err != nil {
		return nil, err
	}
	if s := processStatus(in); s != instance.ProcessStatusIdle {
		return nil, &httpx.Error{Method: "PUT", URL: "instances/" + id, Status: http.StatusConflict,
			BodyExcerpt: "Process status did not match expected status. Current status: '" + string(s) + "'."}
	}
	c := clone(el)
	d.Locked, d.Refs, d.References, d.Tags = c.Locked, c.Refs, c.References, c.Tags
	d.UserDefinedMetadata, d.Metadata, d.DeleteStatus, d.LastChangedBy = c.UserDefinedMetadata, c.Metadata, c.DeleteStatus, c.LastChangedBy
	if c.LastChanged != nil {
		d.LastChanged = c.LastChanged
	} else {
		now := f.now().UTC()
		d.LastChanged = &now
	}
	f.touch(in)
	out := clone(*d)
	return &out, nil
}

// CreateData implements storage.API.
func (f *Fake) CreateData(ctx context.Context, id, dataType, contentType string, body []byte, opts storage.DataOptions) (*instance.DataElement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "CreateData", id); err != nil {
		return nil, err
	}
	in, err := f.writableChecked(id, func(in *instance.Instance) error { return f.taskBindingConflict(in, dataType, false) })
	if err != nil {
		return nil, err
	}
	now := f.now().UTC()
	d := instance.DataElement{
		ID: guid.New(), InstanceGUID: in.GUID(), DataType: dataType, ContentType: contentType, Filename: storedFilename(opts.Filename),
		Size: int64(len(body)), IsRead: true, FileScanResult: instance.FileScanNotApplicable,
		Created: &now, LastChanged: &now, CreatedBy: "fake", LastChangedBy: "fake",
		BlobVersionID: newBlobVersionID(), Tags: []string{},
	}
	if opts.GeneratedFromTask != "" {
		d.References = []instance.Reference{{Value: opts.GeneratedFromTask, Relation: instance.RelationGeneratedFrom, ValueType: instance.ReferenceTypeTask}}
	}
	in.Data = append(in.Data, d)
	f.blobs[blobKey(id, d.ID)] = &blob{contentType: contentType, version: 1, bytes: slices.Clone(body)}
	f.touch(in)
	out := clone(d)
	return &out, nil
}

// GetData implements storage.API.
func (f *Fake) GetData(ctx context.Context, id, dataID string) (*storage.DataContent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "GetData", id); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	i, err := f.element(in, dataID)
	if err != nil {
		return nil, err
	}
	b := f.blobs[blobKey(id, dataID)]
	return &storage.DataContent{Bytes: slices.Clone(b.bytes), ContentType: b.contentType, BlobVersionID: in.Data[i].BlobVersionID}, nil
}

// ReplaceData implements storage.API.
func (f *Fake) ReplaceData(ctx context.Context, id, dataID, contentType string, body []byte, opts storage.DataOptions) (*instance.DataElement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "ReplaceData", id); err != nil {
		return nil, err
	}
	in, err := f.writableChecked(id, func(in *instance.Instance) error { return f.checkElementBinding(in, dataID, false) })
	if err != nil {
		return nil, err
	}
	i, err := f.element(in, dataID)
	if err != nil {
		return nil, err
	}
	b := f.blobs[blobKey(id, dataID)]
	b.version++
	b.contentType, b.bytes = contentType, slices.Clone(body)
	now := f.now().UTC()
	d := &in.Data[i]
	d.ContentType, d.Size, d.LastChanged = contentType, int64(len(body)), &now
	d.BlobVersionID = newBlobVersionID()
	if opts.Filename != "" {
		d.Filename = storedFilename(opts.Filename)
	}
	f.touch(in)
	out := clone(*d)
	return &out, nil
}

// DeleteData implements storage.API. The element is marked hard deleted and no longer listed or readable.
func (f *Fake) DeleteData(ctx context.Context, id, dataID string, _ bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter(ctx, "DeleteData", id); err != nil {
		return err
	}
	in, err := f.writableChecked(id, func(in *instance.Instance) error { return f.checkElementBinding(in, dataID, true) })
	if err != nil {
		return err
	}
	i, err := f.element(in, dataID)
	if err != nil {
		return err
	}
	now := f.now().UTC()
	in.Data[i].DeleteStatus = &instance.DeleteStatus{IsHardDeleted: true, HardDeleted: &now}
	delete(f.blobs, blobKey(id, dataID))
	f.touch(in)
	return nil
}

// newBlobVersionID is a blob version id of Storage's form (ST/Models/BlobVersionId.cs): a GUID's 16 bytes,
// base64url without padding, 22 characters.
func newBlobVersionID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// validBlobVersionID is BlobVersionId.TryDecode.
func validBlobVersionID(s string) bool {
	if len(s) != 22 {
		return false
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(b) == 16
}
