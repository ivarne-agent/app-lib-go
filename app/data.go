package app

import (
	"context"
	"errors"
	"fmt"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
)

// DataElementID is the id of a data element of the instance. A data element that a hook adds gets a temporary id
// from [DataMutator.AddFormData] and [DataMutator.AddBinary] that is valid for the rest of the request only.
type DataElementID = string

// Errors returned by [DataAccessor] and [DataMutator]; test them with errors.Is.
var (
	// ErrDataElementNotFound is returned for an id or data type that has no data element in the instance, for
	// a removed data element, and by Previous for a data element that did not exist before the request.
	ErrDataElementNotFound = errors.New("data element not found")
	// ErrMultipleDataElements is returned by FormDataOfType when the data type has more than one element.
	ErrMultipleDataElements = errors.New("more than one data element of the data type")
)

// DataAccessor is the read side of the data of an instance, for the hooks of one task. Data is loaded on first use
// and kept for the rest of the request, so asking twice costs nothing.
//
// The accessor that a validator receives is read-only in effect: it hands out private copies of the documents, so
// a Set in a validator changes the copy and never reaches the stored data.
type DataAccessor interface {
	// Instance is the instance of the request. Do not change it.
	Instance() *instance.Instance
	// TaskID is the id of the current task.
	TaskID() string
	// Language is the language of the user, or empty.
	Language() string
	// DataElements lists the data elements of the instance as this request sees them: elements added by hooks
	// are included, removed ones are not.
	DataElements() []instance.DataElement
	// FormData returns the document of a form data element.
	FormData(ctx context.Context, id DataElementID) (*formdata.Document, error)
	// FormDataOfType returns the document of the one data element of a data type. It fails with
	// [ErrDataElementNotFound] or [ErrMultipleDataElements] when there is not exactly one.
	FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error)
	// Binary returns the content of a data element, such as an attachment.
	Binary(ctx context.Context, id DataElementID) ([]byte, error)
	// Previous is the state before the changes of this request. Its documents are copies, and a data
	// element that this request created or added is not found there.
	Previous() DataAccessor
}

// DataMutator is the write side, for data write hooks and instantiation hooks. Documents are changed in place
// and the runtime saves every document that differs from its previous state after the last hook; nothing needs
// to be handed back. Adding, replacing and removing data elements is recorded and executed after the hooks.
type DataMutator interface {
	DataAccessor
	// AddFormData adds a form data element of the data type. The document is saved as it is after the last
	// hook, so it can be changed after adding.
	AddFormData(dataType string, doc *formdata.Document) (DataElementID, error)
	// AddBinary adds a data element with binary content, such as an attachment or a generated file.
	AddBinary(dataType, contentType, filename string, content []byte) (DataElementID, error)
	// UpdateBinary replaces the content of a binary data element.
	UpdateBinary(id DataElementID, contentType string, content []byte) error
	// Remove deletes a data element.
	Remove(id DataElementID) error
}

// DataOutcome is what the hooks of a request did to the instance besides changing the documents of
// api.DataWork.Changed in place, and what the handler must do afterwards. Order is the order of the hooks.
type DataOutcome struct {
	// Changed are documents of data elements outside api.DataWork.Changed that a hook loaded and changed. The
	// handler saves them like the changed ones, from Previous to Current.
	Changed []api.ChangedData
	// Added are data elements to create. Document is set for form data, Content for binary data.
	Added []AddedData
	// Updated are new contents for existing binary data elements.
	Updated []UpdatedBinary
	// Removed are the ids of existing data elements to delete. The handler does not save a removed element
	// that is in Changed or api.DataWork.Changed.
	Removed []DataElementID
}

// Empty reports whether the hooks did nothing beyond changing documents in place.
func (o DataOutcome) Empty() bool {
	return len(o.Changed) == 0 && len(o.Added) == 0 && len(o.Updated) == 0 && len(o.Removed) == 0
}

// AddedData is a data element a hook asked for.
type AddedData struct {
	// TempID is the id the hook was given. Other pending operations and documents refer to it.
	TempID      DataElementID
	DataType    string
	ContentType string
	Filename    string
	Document    *formdata.Document // form data, nil for binary
	Content     []byte             // binary, nil for form data
}

// UpdatedBinary is new content for an existing data element.
type UpdatedBinary struct {
	ID          DataElementID
	ContentType string
	Content     []byte
}

// state is what the unit of work knows about one data element.
type state struct {
	el       instance.DataElement // ID is the key; a temporary id for created and added elements
	doc      *formdata.Document
	prev     *formdata.Document // nil: did not exist before the request
	loaded   bool
	inWork   bool // listed in DataWork.Changed
	created  bool // in DataWork.Changed without Previous
	added    bool // added by a hook
	removed  bool
	binary   []byte
	binLoad  bool
	binSet   bool // content replaced or added by a hook
	view     *formdata.Document
	prevView *formdata.Document
}

// unit is the unit of work of one request, over an api.DataWork. It is the DataAccessor; with ro it hands out
// private copies of documents. It is not safe for concurrent use.
type unit struct {
	w      api.DataWork
	ro     bool
	byID   map[string]*state
	order  []*state
	staged int
}

func newUnit(w api.DataWork, ro bool) *unit {
	u := &unit{w: w, ro: ro, byID: map[string]*state{}}
	if w.Instance != nil {
		for _, el := range w.Instance.Data {
			u.put(&state{el: el})
		}
	}
	for _, c := range w.Changed {
		st := u.byID[c.DataElement.ID]
		if st == nil || c.DataElement.ID == "" {
			el := c.DataElement
			if el.ID == "" {
				el.ID = u.tempID()
			}
			st = &state{el: el}
			u.put(st)
		}
		if st.el.DataType == "" {
			st.el.DataType = c.DataType
		}
		st.doc, st.prev, st.loaded, st.inWork, st.created = c.Current, c.Previous, true, true, c.Previous == nil
	}
	return u
}

func (u *unit) put(st *state) { u.byID[st.el.ID] = st; u.order = append(u.order, st) }

func (u *unit) tempID() string {
	u.staged++
	return fmt.Sprintf("pending-%d", u.staged)
}

func (u *unit) find(id string) (*state, error) {
	st := u.byID[id]
	if st == nil || st.removed {
		return nil, fmt.Errorf("%w: %q", ErrDataElementNotFound, id)
	}
	return st, nil
}

func (u *unit) Instance() *instance.Instance { return u.w.Instance }
func (u *unit) TaskID() string               { return u.w.TaskID }
func (u *unit) Language() string             { return u.w.Language }

func (u *unit) DataElements() []instance.DataElement {
	var out []instance.DataElement
	for _, st := range u.order {
		if !st.removed {
			out = append(out, st.el)
		}
	}
	return out
}

// load makes sure the document of st is in memory.
func (u *unit) load(ctx context.Context, st *state) error {
	if st.loaded {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if u.w.Loader == nil {
		return fmt.Errorf("loading data element %q: no data loader", st.el.ID)
	}
	doc, err := u.w.Loader.FormData(ctx, st.el.ID)
	if err != nil {
		return fmt.Errorf("loading data element %q: %w", st.el.ID, err)
	}
	st.doc, st.loaded = doc, true
	if u.ro {
		st.prev = doc
	} else {
		st.prev = doc.Clone()
	}
	return nil
}

func (u *unit) FormData(ctx context.Context, id DataElementID) (*formdata.Document, error) {
	st, err := u.find(id)
	if err != nil {
		return nil, err
	}
	if err := u.load(ctx, st); err != nil {
		return nil, err
	}
	if !u.ro {
		return st.doc, nil
	}
	if st.view == nil {
		st.view = st.doc.Clone()
	}
	return st.view, nil
}

func (u *unit) FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error) {
	var found *state
	for _, st := range u.order {
		if st.removed || st.el.DataType != dataType {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("%w: %q", ErrMultipleDataElements, dataType)
		}
		found = st
	}
	if found == nil {
		return nil, fmt.Errorf("%w: data type %q", ErrDataElementNotFound, dataType)
	}
	return u.FormData(ctx, found.el.ID)
}

func (u *unit) Binary(ctx context.Context, id DataElementID) ([]byte, error) {
	st, err := u.find(id)
	if err != nil {
		return nil, err
	}
	if !st.binLoad && !st.binSet {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if u.w.Loader == nil {
			return nil, fmt.Errorf("loading data element %q: no data loader", id)
		}
		b, err := u.w.Loader.Binary(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("loading data element %q: %w", id, err)
		}
		st.binary, st.binLoad = b, true
	}
	if u.ro {
		return append([]byte(nil), st.binary...), nil
	}
	return st.binary, nil
}

func (u *unit) Previous() DataAccessor { return previous{u} }

// previous is the accessor of the state before the request. Documents are private copies.
type previous struct{ u *unit }

func (p previous) Instance() *instance.Instance { return p.u.w.Instance }
func (p previous) TaskID() string               { return p.u.w.TaskID }
func (p previous) Language() string             { return p.u.w.Language }
func (p previous) Previous() DataAccessor       { return p }

func (p previous) existed(st *state) bool { return !st.created && !st.added }

func (p previous) DataElements() []instance.DataElement {
	var out []instance.DataElement
	for _, st := range p.u.order {
		if p.existed(st) {
			out = append(out, st.el)
		}
	}
	return out
}

func (p previous) FormData(ctx context.Context, id DataElementID) (*formdata.Document, error) {
	st := p.u.byID[id]
	if st == nil || !p.existed(st) {
		return nil, fmt.Errorf("%w in the previous state: %q", ErrDataElementNotFound, id)
	}
	if err := p.u.load(ctx, st); err != nil {
		return nil, err
	}
	if st.prevView == nil {
		st.prevView = st.prev.Clone()
	}
	return st.prevView, nil
}

func (p previous) FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error) {
	var found *state
	for _, st := range p.u.order {
		if !p.existed(st) || st.el.DataType != dataType {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("%w: %q", ErrMultipleDataElements, dataType)
		}
		found = st
	}
	if found == nil {
		return nil, fmt.Errorf("%w in the previous state: data type %q", ErrDataElementNotFound, dataType)
	}
	return p.FormData(ctx, found.el.ID)
}

func (p previous) Binary(ctx context.Context, id DataElementID) ([]byte, error) {
	st := p.u.byID[id]
	if st == nil || !p.existed(st) {
		return nil, fmt.Errorf("%w in the previous state: %q", ErrDataElementNotFound, id)
	}
	if st.binSet { // replaced by a hook: the original is not kept
		return nil, fmt.Errorf("previous content of %q is not available after UpdateBinary", id)
	}
	return p.u.Binary(ctx, id)
}

// mutator adds the write side to a unit.
type mutator struct{ *unit }

func (m mutator) AddFormData(dataType string, doc *formdata.Document) (DataElementID, error) {
	if dataType == "" || doc == nil {
		return "", errors.New("AddFormData: data type and document are required")
	}
	st := &state{el: instance.DataElement{ID: m.tempID(), DataType: dataType, ContentType: "application/json"},
		doc: doc, loaded: true, added: true}
	m.put(st)
	return st.el.ID, nil
}

func (m mutator) AddBinary(dataType, contentType, filename string, content []byte) (DataElementID, error) {
	if dataType == "" {
		return "", errors.New("AddBinary: data type is required")
	}
	st := &state{el: instance.DataElement{ID: m.tempID(), DataType: dataType, ContentType: contentType, Filename: filename},
		added: true, binSet: true, binary: content}
	m.put(st)
	return st.el.ID, nil
}

func (m mutator) UpdateBinary(id DataElementID, contentType string, content []byte) error {
	st, err := m.find(id)
	if err != nil {
		return err
	}
	st.binary, st.binSet, st.el.ContentType = content, true, contentType
	return nil
}

func (m mutator) Remove(id DataElementID) error {
	st, err := m.find(id)
	if err != nil {
		return err
	}
	st.removed = true
	return nil
}

// outcome collects what the hooks did, in the order the data elements were first seen.
func (u *unit) outcome() DataOutcome {
	var o DataOutcome
	for _, st := range u.order {
		switch {
		case st.added && st.removed:
			// added and removed again: nothing to do
		case st.added:
			a := AddedData{TempID: st.el.ID, DataType: st.el.DataType, ContentType: st.el.ContentType, Filename: st.el.Filename}
			if st.doc != nil {
				a.Document = st.doc
			} else {
				a.Content = st.binary
			}
			o.Added = append(o.Added, a)
		case st.removed:
			o.Removed = append(o.Removed, st.el.ID)
		default:
			if st.binSet {
				o.Updated = append(o.Updated, UpdatedBinary{ID: st.el.ID, ContentType: st.el.ContentType, Content: st.binary})
			}
			if st.loaded && !st.inWork && !st.doc.Equal(st.prev) {
				o.Changed = append(o.Changed, api.ChangedData{DataElement: st.el, DataType: st.el.DataType, Previous: st.prev, Current: st.doc})
			}
		}
	}
	return o
}
