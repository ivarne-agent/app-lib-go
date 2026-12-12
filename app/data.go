package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
)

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
	FormData(ctx context.Context, id string) (*formdata.Document, error)
	// FormDataOfType returns the document of the one data element of a data type. It fails with
	// [ErrDataElementNotFound] or [ErrMultipleDataElements] when there is not exactly one.
	FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error)
	// Binary returns the content of a data element, such as an attachment.
	Binary(ctx context.Context, id string) ([]byte, error)
	// Previous is the state before the changes of this request. Its documents are copies, and a data
	// element that this request created or added is not found there.
	Previous() DataAccessor
}

// DataMutator is the write side, for data write hooks and instantiation hooks. Documents are changed in place
// and the runtime saves every document that differs from its previous state after the last hook; nothing needs
// to be handed back. Adding, replacing and removing data elements is recorded and executed after the hooks.
type DataMutator interface {
	DataAccessor
	// NewFormData returns a new empty document of the form data type, with the schema of the data type attached
	// and every property null, so that coercion, completion, CheckShape and path checking apply to it from the
	// start. Fill it with Set and AddRow and give it to AddFormData. It fails for a data type that is not in
	// applicationmetadata.json or has no appLogic.
	NewFormData(dataType string) (*formdata.Document, error)
	// AddFormData adds a form data element of the data type. The runtime attaches the schema of the data type to the
	// document here, so it is checked, coerced and completed like a loaded one; it fails with an error naming the
	// data type and the first problem when the document already has another schema or its content does not fit.
	// Use NewFormData to avoid a document without a schema. The document is saved as it is after the last hook, so
	// it can be changed after adding.
	AddFormData(dataType string, doc *formdata.Document) (string, error)
	// AddBinary adds a data element with binary content, such as an attachment or a generated file.
	AddBinary(dataType, contentType, filename string, content []byte) (string, error)
	// UpdateBinary replaces the content of a binary data element.
	UpdateBinary(id string, contentType string, content []byte) error
	// Remove deletes a data element.
	Remove(id string) error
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
	deleting bool // deleted by the request itself (DataWork.Elements), not by a hook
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

// newUnit makes the unit of work of w. The unit keeps its own copy of w.Changed, in which a created element has the
// id the unit assigned, so the caller's list is not written to.
func newUnit(w api.DataWork, ro bool) *unit {
	w.Changed = slices.Clone(w.Changed)
	u := &unit{w: w, ro: ro, byID: map[string]*state{}}
	if w.Instance != nil {
		for _, el := range w.Instance.Data {
			u.put(&state{el: el})
		}
	}
	for i, c := range w.Changed {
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
		w.Changed[i].DataElement = st.el
	}
	for _, e := range w.Elements {
		// A deleted element is gone for the hooks: not listed, not readable, but in Previous.
		if st := u.byID[e.DataElement.ID]; st != nil && e.Kind == api.ElementDeleted {
			st.removed, st.deleting = true, true
		}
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

func (u *unit) DataElements() []instance.DataElement { return u.elements(notRemoved) }

func notRemoved(st *state) bool { return !st.removed }

// elements lists the data elements that keep accepts, in the order they were first seen.
func (u *unit) elements(keep func(*state) bool) []instance.DataElement {
	var out []instance.DataElement
	for _, st := range u.order {
		if keep(st) {
			out = append(out, st.el)
		}
	}
	return out
}

// only finds the one data element of dataType that keep accepts. where names the state, for the error text.
func (u *unit) only(dataType string, keep func(*state) bool, where string) (*state, error) {
	var found *state
	for _, st := range u.order {
		if !keep(st) || st.el.DataType != dataType {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("%w: %q", ErrMultipleDataElements, dataType)
		}
		found = st
	}
	if found == nil {
		return nil, fmt.Errorf("%w%s: data type %q", ErrDataElementNotFound, where, dataType)
	}
	return found, nil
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

func (u *unit) FormData(ctx context.Context, id string) (*formdata.Document, error) {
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
	st, err := u.only(dataType, notRemoved, "")
	if err != nil {
		return nil, err
	}
	return u.FormData(ctx, st.el.ID)
}

func (u *unit) Binary(ctx context.Context, id string) ([]byte, error) {
	st, err := u.find(id)
	if err != nil {
		return nil, err
	}
	return u.binary(ctx, st)
}

// binary returns the content of st, loading it on first use; st may be a removed element.
func (u *unit) binary(ctx context.Context, st *state) ([]byte, error) {
	id := st.el.ID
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

// previous is the accessor of the state before the request. Documents are private copies. It shares the instance,
// task and language of the unit and answers the rest for the elements that existed before the request.
type previous struct{ *unit }

func (p previous) Previous() DataAccessor { return p }

func (p previous) DataElements() []instance.DataElement { return p.elements(existed) }

func existed(st *state) bool { return !st.created && !st.added }

func (p previous) FormData(ctx context.Context, id string) (*formdata.Document, error) {
	st := p.byID[id]
	if st == nil || !existed(st) {
		return nil, fmt.Errorf("%w in the previous state: %q", ErrDataElementNotFound, id)
	}
	if err := p.load(ctx, st); err != nil {
		return nil, err
	}
	if st.prevView == nil {
		st.prevView = st.prev.Clone()
	}
	return st.prevView, nil
}

func (p previous) FormDataOfType(ctx context.Context, dataType string) (*formdata.Document, error) {
	st, err := p.only(dataType, existed, " in the previous state")
	if err != nil {
		return nil, err
	}
	return p.FormData(ctx, st.el.ID)
}

func (p previous) Binary(ctx context.Context, id string) ([]byte, error) {
	st := p.byID[id]
	if st == nil || !existed(st) {
		return nil, fmt.Errorf("%w in the previous state: %q", ErrDataElementNotFound, id)
	}
	if st.binSet { // replaced by a hook: the original is not kept
		return nil, fmt.Errorf("previous content of %q is not available after UpdateBinary", id)
	}
	return p.binary(ctx, st)
}

// mutator adds the write side to a unit.
type mutator struct{ *unit }

func (m mutator) NewFormData(dataType string) (*formdata.Document, error) {
	if dataType == "" {
		return nil, errors.New("NewFormData: data type is required")
	}
	if m.w.Docs == nil {
		return formdata.New(), nil
	}
	doc, err := m.w.Docs.New(dataType)
	if err != nil {
		return nil, fmt.Errorf("NewFormData(%q): %w", dataType, err)
	}
	return doc, nil
}

func (m mutator) AddFormData(dataType string, doc *formdata.Document) (string, error) {
	if dataType == "" || doc == nil {
		return "", errors.New("AddFormData: data type and document are required")
	}
	if m.w.Docs != nil {
		if err := m.w.Docs.Adopt(dataType, doc); err != nil {
			return "", fmt.Errorf("AddFormData(%q): %w", dataType, err)
		}
	}
	st := &state{el: instance.DataElement{ID: m.tempID(), DataType: dataType, ContentType: "application/json"},
		doc: doc, loaded: true, added: true}
	m.put(st)
	return st.el.ID, nil
}

func (m mutator) AddBinary(dataType, contentType, filename string, content []byte) (string, error) {
	if dataType == "" {
		return "", errors.New("AddBinary: data type is required")
	}
	st := &state{el: instance.DataElement{ID: m.tempID(), DataType: dataType, ContentType: contentType, Filename: filename},
		added: true, binSet: true, binary: content}
	m.put(st)
	return st.el.ID, nil
}

func (m mutator) UpdateBinary(id string, contentType string, content []byte) error {
	st, err := m.find(id)
	if err != nil {
		return err
	}
	st.binary, st.binSet, st.el.ContentType = content, true, contentType
	return nil
}

func (m mutator) Remove(id string) error {
	st, err := m.find(id)
	if err != nil {
		return err
	}
	st.removed = true
	return nil
}

// outcome collects what the hooks did, in the order the data elements were first seen.
func (u *unit) outcome() api.DataOutcome {
	var o api.DataOutcome
	for _, st := range u.order {
		switch {
		case st.added && st.removed:
			// added and removed again: nothing to do
		case st.added:
			a := api.AddedData{TempID: st.el.ID, DataType: st.el.DataType, ContentType: st.el.ContentType, Filename: st.el.Filename}
			if st.doc != nil {
				a.Document = st.doc
			} else {
				a.Content = st.binary
			}
			o.Added = append(o.Added, a)
		case st.removed && st.deleting:
			// the handler deletes it
		case st.removed:
			o.Removed = append(o.Removed, st.el.ID)
		default:
			if st.binSet {
				o.Updated = append(o.Updated, api.UpdatedBinary{ID: st.el.ID, ContentType: st.el.ContentType, Content: st.binary})
			}
			if st.loaded && !st.inWork && !st.doc.Equal(st.prev) {
				o.Changed = append(o.Changed, api.ChangedData{DataElement: st.el, DataType: st.el.DataType, Previous: st.prev, Current: st.doc})
			}
		}
	}
	return o
}
