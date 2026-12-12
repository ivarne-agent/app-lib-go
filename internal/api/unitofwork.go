package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/workflow"
)

// unitOfWork is the staging area of one callback (InstanceDataUnitOfWork): the instance and the form data of the
// callback state, and what the command changes, saved with one Storage mutation fenced by the state's versions and
// keyed by the engine's step id. Documents are compared with the state, not with Storage.
type unitOfWork struct {
	s     *Server
	state workflow.State
	in    *instance.Instance // a copy of the state's instance that the commands change
	docs  map[string]*formdata.Document
	origs map[string][]byte // the documents' bytes as the state has them

	creates    []stagedCreate
	deletes    []string
	process    *instance.ProcessStateUpdate
	hardDelete bool
	confirm    bool
}

type stagedCreate struct {
	dataType, contentType, filename, generatedFromTask string
	doc                                                *formdata.Document // form data, nil for binary
	content                                            []byte
}

func newUnitOfWork(s *Server, st workflow.State) *unitOfWork {
	return &unitOfWork{s: s, state: st, in: cloneJSON(st.Instance), docs: map[string]*formdata.Document{}, origs: map[string][]byte{}}
}

// cloneJSON copies a value through its JSON form.
func cloneJSON[T any](v *T) *T {
	b, _ := json.Marshal(v)
	out := new(T)
	_ = json.Unmarshal(b, out)
	return out
}

// FormData is the document of a form data element: from the state, or from Storage (with the token of ctx) for an
// element the state does not carry. The unit of work keeps it, so a change to it is saved.
func (u *unitOfWork) FormData(ctx context.Context, id string) (*formdata.Document, error) {
	if d, ok := u.docs[id]; ok {
		return d, nil
	}
	el, dt, err := u.s.findElement(u.in, id)
	if err != nil {
		return nil, err
	}
	if !dt.IsFormData() {
		return nil, fmt.Errorf("data element %s of type %s holds no form data", id, dt.ID)
	}
	var doc *formdata.Document
	for _, fd := range u.state.FormData {
		if fd.ID == id {
			if doc, err = formdata.ParseDocument(fd.Data, u.s.docOptions(dt.ID)...); err != nil {
				return nil, fmt.Errorf("the state's form data of element %s: %w", id, err)
			}
		}
	}
	if doc == nil {
		if doc, err = u.s.readFormData(ctx, u.in, el, dt); err != nil {
			return nil, err
		}
	}
	u.docs[id], u.origs[id] = doc, doc.Bytes()
	return doc, nil
}

// AddFormData stages a new form data element.
func (u *unitOfWork) AddFormData(dataType string, doc *formdata.Document) {
	u.creates = append(u.creates, stagedCreate{dataType: dataType, contentType: jsonContentType, doc: doc})
}

// AddBinary stages a new binary element; generatedFromTask makes Storage reference the task it was made in.
func (u *unitOfWork) AddBinary(dataType, contentType, filename string, content []byte, generatedFromTask string) {
	u.creates = append(u.creates, stagedCreate{dataType: dataType, contentType: contentType, filename: filename,
		content: content, generatedFromTask: generatedFromTask})
}

// Remove stages the deletion of an element.
func (u *unitOfWork) Remove(id string) {
	u.deletes = append(u.deletes, id)
	delete(u.docs, id)
	for i, el := range u.in.Data {
		if el.ID == id {
			u.in.Data = append(u.in.Data[:i], u.in.Data[i+1:]...)
			break
		}
	}
}

// SetProcess stages the process state and its events. Storage refuses it together with data element changes.
func (u *unitOfWork) SetProcess(update instance.ProcessStateUpdate) { u.process = &update }

// HardDelete stages the hard deletion of the instance (only with the release at the process end).
func (u *unitOfWork) HardDelete() { u.hardDelete = true }

// Confirm stages the service owner's complete confirmation.
func (u *unitOfWork) Confirm() { u.confirm = true }

// errSaveRefused is a save Storage refused for good (400, 409, 412): the callback answers 422 with the marker.
type errSaveRefused struct {
	title string
	err   error
}

func (e errSaveRefused) Error() string { return e.err.Error() }
func (e errSaveRefused) Unwrap() error { return e.err }

// Save builds the one mutation of the callback, sends it with the step id as the Idempotency-Key and returns the
// new state. With nothing staged it calls nothing and returns the incoming state, saved false. On a replay (an
// earlier attempt of the step committed) the first attempt wins: the instance and its form data are read again.
func (u *unitOfWork) Save(ctx context.Context, stepID string) (workflow.State, bool, error) {
	var m storage.Mutation
	var parts []storage.MutationPart
	for i, c := range u.creates {
		name := fmt.Sprintf("create-%d", i)
		content := c.content
		if c.doc != nil {
			content = c.doc.Bytes()
		}
		m.CreateDataElements = append(m.CreateDataElements, storage.CreateDataElement{DataType: c.dataType, ContentPartName: name,
			ContentType: c.contentType, Filename: c.filename, GeneratedFromTask: c.generatedFromTask})
		parts = append(parts, storage.MutationPart{Name: name, ContentType: c.contentType, Filename: c.filename, Content: content})
	}
	for _, el := range u.in.Data {
		doc, ok := u.docs[el.ID]
		if !ok || string(doc.Bytes()) == string(u.origs[el.ID]) {
			continue
		}
		name := "update-" + strings.ReplaceAll(strings.ToLower(el.ID), "-", "")
		m.UpdateDataElements = append(m.UpdateDataElements, storage.UpdateDataElement{DataElementID: el.ID, ContentPartName: name,
			ExpectedCurrentBlobVersion: el.BlobVersionID, ContentType: jsonContentType, Refs: el.Refs,
			GeneratedFromTask: generatedFromTask(el)})
		parts = append(parts, storage.MutationPart{Name: name, ContentType: jsonContentType, Content: doc.Bytes()})
	}
	for _, id := range u.deletes {
		m.DeleteDataElements = append(m.DeleteDataElements, storage.DeleteDataElement{DataElementID: id})
	}
	dataOps := len(m.CreateDataElements)+len(m.UpdateDataElements)+len(m.DeleteDataElements) > 0
	if !dataOps && u.process == nil && !u.hardDelete && !u.confirm {
		return u.state, false, nil
	}
	if u.process != nil && dataOps {
		return workflow.State{}, false, errSaveRefused{"Instance Change Not Savable",
			errors.New("a process state change cannot be saved together with data element changes")}
	}
	m.ExpectedProcessStatus = instance.ProcessStatusProcessing
	m.ProcessState = u.process
	m.AddCompleteConfirmation = u.confirm
	if u.hardDelete {
		m.DeleteInstance = &storage.DeleteInstance{Hard: true}
	}
	res, err := u.s.storage.Mutate(ctx, u.in.ID, m, parts, storage.MutationOptions{IfInstanceVersion: u.state.InstanceVersion,
		IfProcessStateVersion: u.state.ProcessStateVersion, IdempotencyKey: stepID})
	if err != nil {
		if u.hardDelete && httpx.StatusOf(err) == http.StatusNotFound {
			// The instance is gone: a replay of the release that hard deleted it (its first answer was lost) is
			// done, as reread treats it (review PA-3). .NET fails it as retryable
			// (InstanceDataUnitOfWork.cs:880-884).
			return u.state, true, nil
		}
		return workflow.State{}, false, classifySave(err)
	}
	created := map[string]*formdata.Document{}
	for i, id := range res.CreatedDataElementIDs {
		if i < len(u.creates) && u.creates[i].doc != nil {
			created[id] = u.creates[i].doc
		}
	}
	if res.Replayed || res.Instance == nil || res.Versions.Instance == 0 {
		// The first attempt committed (or Storage sent no versions): continue from what Storage has.
		u.s.log.InfoContext(ctx, "workflow callback save answered from an earlier attempt of the step, reading the instance again",
			"instance", u.in.ID, "step", stepID, "replayed", res.Replayed)
		return u.reread(ctx)
	}
	st := workflow.State{Instance: res.Instance, InstanceVersion: res.Versions.Instance, ProcessStateVersion: res.Versions.ProcessState,
		FormData: []workflow.FormData{}}
	for _, el := range res.Instance.Data {
		dt := u.s.files.DataType(el.DataType)
		if dt == nil || !dt.IsFormData() {
			continue
		}
		var data []byte
		switch {
		case u.docs[el.ID] != nil:
			data = u.docs[el.ID].Bytes()
		case created[el.ID] != nil:
			data = created[el.ID].Bytes()
		default:
			for _, fd := range u.state.FormData {
				if fd.ID == el.ID {
					data = fd.Data
				}
			}
		}
		if data == nil {
			doc, err := u.s.readFormData(ctx, res.Instance, el, dt)
			if err != nil {
				return workflow.State{}, false, err
			}
			data = doc.Bytes()
		}
		st.FormData = append(st.FormData, workflow.FormData{ID: el.ID, DataType: el.DataType, Data: data})
	}
	return st, true, nil
}

// reread is the state as Storage has it: the instance with its versions and every form data element.
func (u *unitOfWork) reread(ctx context.Context) (workflow.State, bool, error) {
	in, v, err := u.s.storage.GetInstanceVersioned(ctx, u.in.ID)
	if err != nil {
		if httpx.StatusOf(err) == http.StatusNotFound && u.hardDelete {
			return u.state, true, nil
		}
		return workflow.State{}, false, err
	}
	loader := &dataLoader{s: u.s, in: in, docs: map[string]*formdata.Document{}}
	st, err := u.s.captureState(ctx, in, v, loader.FormData)
	return st, true, err
}

// classifySave maps a refused save (design/process.md 4.2): 400, 409, 412 and 422 are permanent, 403 and the rest
// are retried (Storage answers 403 also when Authorization cannot decide).
func classifySave(err error) error {
	switch st := httpx.StatusOf(err); st {
	case http.StatusPreconditionFailed:
		return errSaveRefused{"StoragePreconditionFailedException", fmt.Errorf(
			"Storage rejected workflow callback save with 412 Precondition Failed. The workflow callback state is stale: %w", err)}
	case http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity:
		return errSaveRefused{"Instance Change Not Savable", fmt.Errorf("Storage refused the workflow callback save (%d): %w", st, err)}
	}
	return err
}

// generatedFromTask is the task an element was generated from, as Storage keeps it in the references.
func generatedFromTask(el instance.DataElement) string {
	for _, r := range el.References {
		if r.Relation == instance.RelationGeneratedFrom && r.ValueType == instance.ReferenceTypeTask {
			return r.Value
		}
	}
	return ""
}
