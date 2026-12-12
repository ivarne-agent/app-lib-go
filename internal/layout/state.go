package layout

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/expr"
)

// State binds a model to the data of one instance: it generates the contexts and evaluates expressions in them.
// It is the counterpart of LayoutEvaluatorState in .NET. Contexts, hidden states and form data are read once and
// kept, so a State is meant for one request or one task step. It is not safe for concurrent use.
type State struct {
	model    *Model
	data     Data
	contexts []*Context
	// below are the contexts under the pages, depth first, for FindContext.
	below []*Context
	docs  map[string]*formdata.Document
}

// NewState binds a model (may be nil: a task without layouts) to the data of one instance.
func NewState(model *Model, data Data) *State {
	return &State{model: model, data: data, docs: map[string]*formdata.Document{}}
}

// Model is the model of the state, nil for a task without layouts.
func (s *State) Model() *Model { return s.model }

// Data is what the state reads from.
func (s *State) Data() Data { return s.data }

// FormData is the document of a data element as the state reads it: read once through Data and kept, so a write to
// it is seen by every later evaluation in the state.
func (s *State) FormData(dataElementID string) (*formdata.Document, error) {
	return s.document(dataElementID)
}

var errNoModel = errors.New("component model not loaded")

// Contexts returns the page contexts of the default layout set, generated once. There are none when the instance
// has no data element of the set's data type.
func (s *State) Contexts() ([]*Context, error) {
	if s.contexts != nil {
		return s.contexts, nil
	}
	if s.model == nil {
		return nil, errNoModel
	}
	elementID, ok := s.DefaultDataElementID()
	if !ok {
		s.contexts = []*Context{}
		return s.contexts, nil
	}
	set := s.model.defaultSet
	contexts := make([]*Context, 0, len(set.pages))
	for _, page := range set.pages {
		ctx, err := s.pageContext(page, elementID, []string{set.name})
		if err != nil {
			return nil, err
		}
		contexts = append(contexts, ctx)
	}
	s.contexts = contexts
	for _, p := range contexts {
		s.below = append(s.below, p.Descendants()...)
	}
	return contexts, nil
}

// AllContexts returns every context, depth first in layout order, pages and rows included.
func (s *State) AllContexts() ([]*Context, error) {
	pages, err := s.Contexts()
	if err != nil {
		return nil, err
	}
	var out []*Context
	for _, p := range pages {
		out = append(out, p)
		out = append(out, p.Descendants()...)
	}
	return out, nil
}

// DefaultDataElementID is the id of the first data element of the default layout set's data type.
func (s *State) DefaultDataElementID() (string, bool) {
	if s.model == nil {
		return "", false
	}
	return s.firstElementOfType(s.model.defaultSet.defaultDataType)
}

func (s *State) instance() *instance.Instance {
	if s.data == nil {
		return nil
	}
	return s.data.Instance()
}

func (s *State) firstElementOfType(dataType string) (string, bool) {
	inst := s.instance()
	if inst == nil {
		return "", false
	}
	for _, d := range inst.Data {
		if d.DataType == dataType {
			return d.ID, true
		}
	}
	return "", false
}

// NewContext returns a context without a component, for evaluating expressions that belong to no component,
// such as gateway conditions. It is not part of the generated contexts.
func (s *State) NewContext(rowIndices []int, dataElementID string) *Context {
	return s.newContext(nil, rowIndices, dataElementID, nil, false)
}

// subRows returns rows with index appended, in a new slice.
func subRows(rows []int, index int) []int {
	out := make([]int, len(rows)+1)
	copy(out, rows)
	out[len(rows)] = index
	return out
}

func (s *State) pageContext(page *Component, elementID string, sets []string) (*Context, error) {
	children := make([]*Context, 0, len(page.pageChildren))
	for _, c := range page.pageChildren {
		ctx, err := s.componentContext(c, elementID, nil, sets)
		if err != nil {
			return nil, err
		}
		children = append(children, ctx)
	}
	return s.newContext(page, nil, elementID, children, true), nil
}

func (s *State) componentContext(c *Component, elementID string, rows []int, sets []string) (*Context, error) {
	claimedContexts := func(refs []string, rows []int) ([]*Context, error) {
		out := make([]*Context, 0, len(refs))
		for _, ref := range refs {
			child, ok := c.claimed[ref]
			if !ok {
				return nil, fmt.Errorf("Child component with ID '%s' is not claimed.", ref)
			}
			ctx, err := s.componentContext(child, elementID, rows, sets)
			if err != nil {
				return nil, err
			}
			out = append(out, ctx)
		}
		return out, nil
	}

	switch c.kind {
	case KindGroup, KindGrid, KindTabs, KindCards:
		children, err := claimedContexts(c.childRefs, rows)
		if err != nil {
			return nil, err
		}
		return s.newContext(c, rows, elementID, children, true), nil

	case KindRepeatingGroup:
		children, err := claimedContexts(c.beforeRefs, rows)
		if err != nil {
			return nil, err
		}
		count, err := s.rowCount(c.groupBinding, elementID, rows)
		if err != nil {
			return nil, err
		}
		for i := 0; i < count; i++ {
			r := subRows(rows, i)
			rowChildren, err := claimedContexts(c.repeatingRefs, r)
			if err != nil {
				return nil, err
			}
			children = append(children, s.newContext(c.row, r, elementID, rowChildren, true))
		}
		after, err := claimedContexts(c.afterRefs, rows)
		if err != nil {
			return nil, err
		}
		children = append(children, after...)
		return s.newContext(c, rows, elementID, children, true), nil

	case KindOptions:
		if c.optionsRow == nil {
			break
		}
		group, _ := c.Binding("group")
		count, err := s.rowCount(group, elementID, rows)
		if err != nil {
			return nil, err
		}
		children := make([]*Context, 0, count)
		for i := 0; i < count; i++ {
			children = append(children, s.newContext(c.optionsRow, subRows(rows, i), elementID, nil, false))
		}
		return s.newContext(c, rows, elementID, children, true), nil

	case KindSubform:
		set, ok := s.model.byName[c.subformSet]
		if !ok {
			return nil, fmt.Errorf("SubFormComponent %s is configured to use Layout set %s, but it was not found.", c.id, c.subformSet)
		}
		for _, name := range sets {
			if name == set.name {
				return nil, fmt.Errorf("SubFormComponent %s shows layout set %s inside itself", c.id, set.name)
			}
		}
		inner := append(sets[:len(sets):len(sets)], set.name)
		var children []*Context
		if inst := s.instance(); inst != nil {
			for _, d := range inst.Data {
				if d.DataType != set.defaultDataType {
					continue
				}
				for _, page := range set.pages {
					ctx, err := s.pageContext(page, d.ID, inner)
					if err != nil {
						return nil, err
					}
					children = append(children, ctx)
				}
			}
		}
		if children == nil {
			children = []*Context{}
		}
		return s.newContext(c, rows, elementID, children, true), nil
	}
	return s.newContext(c, rows, elementID, nil, false), nil
}

// FindContext returns the context of a component whose row indexes are a prefix of rowIndices, among the
// contexts of the data element (dataElementID "" = any). Pages are not searched. It returns nil, nil when there
// is none and an error when there are several. This is the lookup of the component function (.NET
// GetComponentContext with RowIndexMatch).
func (s *State) FindContext(componentID string, rowIndices []int, dataElementID string) (*Context, error) {
	if _, err := s.Contexts(); err != nil {
		return nil, err
	}
	var found *Context
	count := 0
	for _, c := range s.below {
		if c.component == nil || c.component.id != componentID {
			continue
		}
		if dataElementID != "" && c.dataElement != dataElementID {
			continue
		}
		if !rowIndexMatch(rowIndices, c.rows) {
			continue
		}
		found = c
		count++
	}
	if count > 1 {
		return nil, fmt.Errorf("Multiple contexts found for %s with [%s]", componentID, joinInts(rowIndices))
	}
	return found, nil
}

// rowIndexMatch reports whether the row indexes of a component are a prefix of the ones searched with.
func rowIndexMatch(search, component []int) bool {
	if len(component) > len(search) {
		return false
	}
	for i, r := range component {
		if search[i] != r {
			return false
		}
	}
	return true
}

func joinInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}

// formData returns the document a binding reads, and the id of its data element, as .NET GetFormDataWrapper
// does: a binding without a data type, or with the data type of the default data element, reads the default
// data element; any other data type must have maxCount 1 and reads its first data element. A nil document
// without an error is a data type of maxCount 1 that has no data element on the instance.
func (s *State) formData(b Binding, defaultElementID string) (*formdata.Document, string, error) {
	if b.DataType == "" {
		if defaultElementID == "" {
			return nil, "", errors.New("DataModelBindings must either have DataType, or be in a context with a defaultDataElementIdentifier")
		}
		doc, err := s.document(defaultElementID)
		return doc, defaultElementID, err
	}
	if defaultElementID != "" {
		el, ok := s.dataElement(defaultElementID)
		if !ok {
			return nil, "", fmt.Errorf("Data element of id %s not found on instance", defaultElementID)
		}
		if el.DataType == b.DataType {
			doc, err := s.document(defaultElementID)
			return doc, defaultElementID, err
		}
	}
	var dt DataType
	ok := false
	if s.data != nil {
		dt, ok = s.data.DataType(b.DataType)
	}
	if !ok {
		return nil, "", fmt.Errorf("Data type %s not found in applicationmetadata.json", b.DataType)
	}
	if dt.MaxCount == 1 {
		id, ok := s.firstElementOfType(dt.ID)
		if !ok {
			return nil, "", nil
		}
		doc, err := s.document(id)
		return doc, id, err
	}
	if !dt.HasAppLogic {
		return nil, "", fmt.Errorf("%s has no classRef in applicationmetadata.json and can't be used as a data model in layouts", dt.ID)
	}
	return nil, "", fmt.Errorf("%s has maxCount different from 1 in applicationmetadata.json and must be part of a subform when used in layouts", dt.ID)
}

func (s *State) dataElement(id string) (instance.DataElement, bool) {
	if inst := s.instance(); inst != nil {
		for _, d := range inst.Data {
			if d.ID == id {
				return d, true
			}
		}
	}
	return instance.DataElement{}, false
}

func (s *State) document(id string) (*formdata.Document, error) {
	if doc, ok := s.docs[id]; ok {
		return doc, nil
	}
	if s.data == nil {
		return nil, fmt.Errorf("no data for data element %s", id)
	}
	doc, err := s.data.FormData(id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("data element %s has no form data", id)
	}
	s.docs[id] = doc
	return doc, nil
}

// softReadError reports whether a failed read is a path that addresses nothing in this data, which .NET reads
// as null: a list without a row index, a row index on something that is not a list or beyond the list, a
// property under something that is not an object.
func softReadError(err error) bool {
	return errors.Is(err, formdata.ErrNoRowIndex) || errors.Is(err, formdata.ErrNotList) ||
		errors.Is(err, formdata.ErrOutOfRange) || errors.Is(err, formdata.ErrNotContainer) ||
		errors.Is(err, formdata.ErrAmbiguous)
}

func (s *State) rowCount(b Binding, elementID string, rows []int) (int, error) {
	doc, _, err := s.formData(b, elementID)
	if err != nil || doc == nil {
		return 0, err
	}
	n, err := doc.RowCount(b.Field, rows...)
	if err != nil {
		if softReadError(err) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

// ModelData reads the value of a binding in a context, with the row indexes of the context completing the path
// (.NET GetModelData). A path with nothing at it is expr.Null, and so is a path that cannot address anything in
// this data, such as a list without a row index; an object or list is returned as JSON. A nil context is a
// context without rows on the default data element.
func (s *State) ModelData(b Binding, c *Context) (expr.Value, error) {
	c = s.orDefault(c)
	doc, _, err := s.formData(b, c.dataElement)
	if err != nil {
		return expr.Undefined, err
	}
	if doc == nil || b.Field == "" {
		return expr.Null, nil
	}
	v := doc.Get(b.Field, c.rows...)
	if err := v.Err(); err != nil {
		if softReadError(err) {
			return expr.Null, nil
		}
		return expr.Undefined, err
	}
	if !v.Exists() {
		return expr.Null, nil
	}
	return expr.FromJSON(v.JSON())
}

// ResolveBinding returns the field of a binding with the row indexes of the context written out, and the data
// element it is in (.NET AddInidicies).
func (s *State) ResolveBinding(b Binding, c *Context) (DataReference, error) {
	c = s.orDefault(c)
	doc, elementID, err := s.formData(b, c.dataElement)
	if err != nil {
		return DataReference{}, err
	}
	if doc == nil {
		return DataReference{}, fmt.Errorf("No data element found for %s %s", b.DataType, b.Field)
	}
	p, err := doc.Resolve(b.Field, c.rows...)
	if err != nil {
		return DataReference{}, fmt.Errorf("Failed to add indexes to path %s with indexes %s on %s: %w", b.Field, rowsText(c.rows), elementID, err)
	}
	field, err := p.Dotted()
	if err != nil {
		return DataReference{}, fmt.Errorf("Failed to add indexes to path %s with indexes %s on %s: %w", b.Field, rowsText(c.rows), elementID, err)
	}
	return DataReference{DataElementID: elementID, Field: field}, nil
}

func rowsText(rows []int) string {
	if rows == nil {
		return "null"
	}
	return joinInts(rows)
}

func (s *State) orDefault(c *Context) *Context {
	if c != nil {
		return c
	}
	id, _ := s.DefaultDataElementID()
	return s.NewContext(nil, id)
}

// Evaluate evaluates an expression in a context. A literal is returned as it is; anything else goes to
// expr.Evaluate with the state as the source. A nil context is a context without component and rows on the
// default data element.
func (s *State) Evaluate(e expr.Expr, c *Context, positional []expr.Value) (expr.Value, error) {
	if e.IsLiteral() {
		return e.Value(), nil
	}
	return expr.Evaluate(e, &source{state: s, ctx: s.orDefault(c)}, positional)
}
