// Package storagetest provides an in-memory storage.API for handler tests, and a contract test that checks the
// fake and the real client behave the same for the flows the handlers use.
//
// The fake is deliberately simple. It does what Storage does visibly (ids, owner and app from the template,
// created and last-changed times, status defaults, data element metadata, versioned blobs, soft/hard delete of
// instances) and none of what needs the platform: no authorization, no application metadata, so no data
// type, content type or task checks.
package storagetest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// Fake is an in-memory storage.API. The zero value is not usable; use New. It is safe for concurrent use.
type Fake struct {
	now       func() time.Time
	instances map[string]*instance.Instance // by instance id
	blobs     map[string]*blob              // by instance id + "/" + data id
	// Fail, when set, is asked before every call with the operation name ("CreateInstance", "GetData", ...)
	// and its error is returned instead of performing the call. Use httpx.Error values to mimic Storage.
	Fail  func(op string) error
	Calls []string
	mu    sync.Mutex
}

type blob struct {
	contentType string
	version     int
	bytes       []byte
}

var _ storage.API = (*Fake)(nil)

// New returns an empty fake.
func New() *Fake {
	return &Fake{now: time.Now, instances: map[string]*instance.Instance{}, blobs: map[string]*blob{}}
}

func (f *Fake) enter(op string) error {
	f.Calls = append(f.Calls, op)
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

func newGUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CreateInstance implements storage.API.
func (f *Fake) CreateInstance(_ context.Context, org, app string, tmpl instance.Instance) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("CreateInstance"); err != nil {
		return nil, err
	}
	if tmpl.InstanceOwner.PartyID == "" {
		return nil, &httpx.Error{Method: "POST", URL: "instances", Status: http.StatusBadRequest,
			BodyExcerpt: "Cannot create an instance without an instanceOwner.PartyId."}
	}
	now := f.now().UTC()
	in := clone(tmpl)
	in.ID = tmpl.InstanceOwner.PartyID + "/" + newGUID()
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
	f.instances[in.ID] = &in
	out := clone(in)
	return &out, nil
}

func (f *Fake) get(id string) (*instance.Instance, error) {
	in, ok := f.instances[id]
	if !ok {
		return nil, notFound("instances/" + id)
	}
	return in, nil
}

// GetInstance implements storage.API.
func (f *Fake) GetInstance(_ context.Context, id string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("GetInstance"); err != nil {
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
func (f *Fake) QueryInstances(_ context.Context, q url.Values) ([]instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("QueryInstances"); err != nil {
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
func (f *Fake) DeleteInstance(_ context.Context, id string, hard bool) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("DeleteInstance"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	now := f.now().UTC()
	in.Status.IsSoftDeleted, in.Status.SoftDeleted = true, &now
	if hard {
		in.Status.IsHardDeleted, in.Status.HardDeleted = true, &now
		delete(f.instances, id)
	}
	out := clone(*in)
	return &out, nil
}

func (f *Fake) touch(in *instance.Instance) {
	now := f.now().UTC()
	in.LastChanged = &now
}

// UpdateProcess implements storage.API.
func (f *Fake) UpdateProcess(_ context.Context, id string, state instance.ProcessState) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("UpdateProcess"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	s := clone(state)
	in.Process = &s
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

// UpdateProcessAndEvents implements storage.API. The events are not kept.
func (f *Fake) UpdateProcessAndEvents(_ context.Context, id string, u instance.ProcessStateUpdate) (*instance.Instance, error) {
	if u.State == nil {
		return nil, &httpx.Error{Method: "PUT", URL: id, Status: http.StatusBadRequest, BodyExcerpt: "Invalid instance state"}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("UpdateProcessAndEvents"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	s := clone(*u.State)
	in.Process = &s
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

// UpdateDataValues implements storage.API.
func (f *Fake) UpdateDataValues(_ context.Context, id string, values map[string]string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("UpdateDataValues"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	in.DataValues = merge(in.DataValues, values)
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

// UpdatePresentationTexts implements storage.API.
func (f *Fake) UpdatePresentationTexts(_ context.Context, id string, texts map[string]string) (*instance.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("UpdatePresentationTexts"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	in.PresentationTexts = merge(in.PresentationTexts, texts)
	f.touch(in)
	out := clone(*in)
	return &out, nil
}

func (f *Fake) element(in *instance.Instance, dataID string) (int, error) {
	for i, d := range in.Data {
		if d.ID == dataID && (d.DeleteStatus == nil || !d.DeleteStatus.IsHardDeleted) {
			return i, nil
		}
	}
	return 0, notFound("data/" + dataID)
}

func blobKey(instanceID, dataID string) string { return instanceID + "/" + dataID }

// CreateData implements storage.API.
func (f *Fake) CreateData(_ context.Context, id, dataType, contentType string, body []byte, opts storage.DataOptions) (*instance.DataElement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("CreateData"); err != nil {
		return nil, err
	}
	in, err := f.get(id)
	if err != nil {
		return nil, err
	}
	now := f.now().UTC()
	d := instance.DataElement{
		ID: newGUID(), InstanceGUID: in.GUID(), DataType: dataType, ContentType: contentType, Filename: opts.Filename,
		Size: int64(len(body)), IsRead: true, FileScanResult: instance.FileScanNotApplicable,
		Created: &now, LastChanged: &now, CreatedBy: "fake", LastChangedBy: "fake",
		BlobVersionID: "v1", Tags: []string{},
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
func (f *Fake) GetData(_ context.Context, id, dataID string) (*storage.DataContent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("GetData"); err != nil {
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
func (f *Fake) ReplaceData(_ context.Context, id, dataID, contentType string, body []byte, opts storage.DataOptions) (*instance.DataElement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("ReplaceData"); err != nil {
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
	b.version++
	b.contentType, b.bytes = contentType, slices.Clone(body)
	now := f.now().UTC()
	d := &in.Data[i]
	d.ContentType, d.Size, d.LastChanged = contentType, int64(len(body)), &now
	d.BlobVersionID = "v" + strconv.Itoa(b.version)
	if opts.Filename != "" {
		d.Filename = opts.Filename
	}
	f.touch(in)
	out := clone(*d)
	return &out, nil
}

// DeleteData implements storage.API. The element is marked hard deleted and no longer listed or readable.
func (f *Fake) DeleteData(_ context.Context, id, dataID string, _ bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.enter("DeleteData"); err != nil {
		return err
	}
	in, err := f.get(id)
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
