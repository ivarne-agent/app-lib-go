package layout

import "altinn.studio/app-lib-go/internal/expr"

// Kind is how the layout engine treats a component. The component type as written in the layout is Type; Kind
// is what the type switch of .NET PageComponent.Parse makes of it.
type Kind uint8

// The kinds of Component.
const (
	// KindUnknown is a component without children and without special handling, such as Input or Paragraph.
	// Every binding is a field in the data model.
	KindUnknown Kind = iota
	// KindPage is a page: a layout file.
	KindPage
	// KindGroup is a group that does not repeat: "group" without a maxCount above 1, and "accordion".
	KindGroup
	// KindRepeatingGroup is "repeatinggroup", or "group" with a maxCount other than 1.
	KindRepeatingGroup
	// KindRepeatingGroupRow is the synthetic component of one row of a repeating group, with the id
	// "<groupId>__group_row" and the type "repeatingGroupRow".
	KindRepeatingGroupRow
	// KindGrid is "grid".
	KindGrid
	// KindTabs is "tabs".
	KindTabs
	// KindCards is "cards".
	KindCards
	// KindLikert is "likert".
	KindLikert
	// KindMap is "map".
	KindMap
	// KindOptions is "checkboxes", "radiobuttons", "dropdown" or "multipleselect".
	KindOptions
	// KindOptionsRow is the synthetic component of one row of an options component backed by a group binding,
	// with the id "<componentId>_row" and the type "optionsrow".
	KindOptionsRow
	// KindSubform is "subform".
	KindSubform
)

var kindNames = [...]string{
	KindUnknown:           "unknown",
	KindPage:              "page",
	KindGroup:             "group",
	KindRepeatingGroup:    "repeatingGroup",
	KindRepeatingGroupRow: "repeatingGroupRow",
	KindGrid:              "grid",
	KindTabs:              "tabs",
	KindCards:             "cards",
	KindLikert:            "likert",
	KindMap:               "map",
	KindOptions:           "options",
	KindOptionsRow:        "optionsRow",
	KindSubform:           "subform",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "Kind(?)"
}

// NamedExpr is an expression with its name, such as a text resource binding "title".
type NamedExpr struct {
	Name string
	Expr expr.Expr
}

// Component is a page or a component of a layout, as parsed. It is immutable and shared by all contexts of the
// component.
type Component struct {
	id, typ, pageID, layoutSetID string
	kind                         Kind

	hidden, required, readOnly, removeWhenHidden expr.Expr

	bindings     []NamedBinding
	textBindings []NamedExpr

	// childRefs are the ids of the children, in the order their contexts are generated; claimed maps them to
	// the components once the page has been parsed.
	childRefs []string
	claimed   map[string]*Component

	// A page: the components that no other component claims, and all components.
	pageChildren []*Component
	all          []*Component

	// A repeating group.
	maxCount      int
	groupBinding  Binding
	hasGroup      bool
	hiddenRow     expr.Expr
	beforeRefs    []string
	repeatingRefs []string
	afterRefs     []string
	row           *Component

	// An options component, and the subform.
	optionsRow *Component
	subformSet string

	// A map.
	geometries *mapGeometries
}

// mapGeometries is the geometries binding of a map and the bindings inside the rows of the list.
type mapGeometries struct {
	list Binding
	rows []Binding // label, data, isEditable, isHidden, style
}

// ID is the id of the component, or the name of a page.
func (c *Component) ID() string { return c.id }

// Type is the component type as written in the layout, such as "Input"; "page" for a page, and
// "repeatingGroupRow" and "optionsrow" for the synthetic row components.
func (c *Component) Type() string { return c.typ }

// Kind is how the component is treated.
func (c *Component) Kind() Kind { return c.kind }

// IsRow reports whether the component is the synthetic row of a repeating group.
func (c *Component) IsRow() bool { return c.kind == KindRepeatingGroupRow }

// PageID is the name of the page the component is on.
func (c *Component) PageID() string { return c.pageID }

// LayoutSetID is the name of the layout set the component is in.
func (c *Component) LayoutSetID() string { return c.layoutSetID }

// Hidden is the hidden expression; false when the layout has none. For a row of a repeating group it is the
// hiddenRow of the group.
func (c *Component) Hidden() expr.Expr { return c.hidden }

// Required is the required expression; false when the layout has none.
func (c *Component) Required() expr.Expr { return c.required }

// ReadOnly is the readOnly expression; false when the layout has none.
func (c *Component) ReadOnly() expr.Expr { return c.readOnly }

// RemoveWhenHidden is the removeWhenHidden expression; true when the layout has none, and undefined for a page.
func (c *Component) RemoveWhenHidden() expr.Expr { return c.removeWhenHidden }

// Bindings are the data model bindings in the order of the layout. The slice must not be changed.
func (c *Component) Bindings() []NamedBinding { return c.bindings }

// Binding returns the data model binding with the name.
func (c *Component) Binding(name string) (Binding, bool) {
	for _, b := range c.bindings {
		if b.Name == name {
			return b.Binding, true
		}
	}
	return Binding{}, false
}

// TextResourceBindings are the text resource bindings in the order of the layout. The slice must not be changed.
func (c *Component) TextResourceBindings() []NamedExpr { return c.textBindings }

// TextResourceBinding returns the text resource binding with the name.
func (c *Component) TextResourceBinding(name string) (expr.Expr, bool) {
	for _, b := range c.textBindings {
		if b.Name == name {
			return b.Expr, true
		}
	}
	return expr.Expr{}, false
}

// ChildIDs are the ids of the components this component claims, in the order of their contexts: for a repeating
// group the rowsBefore components, the repeated children and the rowsAfter components; for a page the
// components no other component claims. The slice must not be changed.
func (c *Component) ChildIDs() []string {
	if c.kind == KindPage {
		ids := make([]string, len(c.pageChildren))
		for i, p := range c.pageChildren {
			ids[i] = p.id
		}
		return ids
	}
	return c.childRefs
}

// Components are all components of a page, claimed or not, in the order of the layout; nil for anything that
// is not a page. The slice must not be changed.
func (c *Component) Components() []*Component { return c.all }

// GroupBinding is the group binding of a repeating group and of its row component.
func (c *Component) GroupBinding() (Binding, bool) { return c.groupBinding, c.hasGroup }

// HiddenRow is the hiddenRow expression of a repeating group.
func (c *Component) HiddenRow() expr.Expr { return c.hiddenRow }

// MaxCount is the maxCount of a repeating group as written (1 when the layout has none).
func (c *Component) MaxCount() int { return c.maxCount }

// SubformLayoutSet is the layout set a subform shows; "" for other components.
func (c *Component) SubformLayoutSet() string { return c.subformSet }

// hasChildContexts reports whether a context of the component is made with a (possibly empty) list of child
// contexts, which is what makes the component function refuse it as a group.
func (c *Component) hasChildContexts() bool {
	switch c.kind {
	case KindPage, KindGroup, KindRepeatingGroup, KindRepeatingGroupRow, KindGrid, KindTabs, KindCards, KindSubform:
		return true
	case KindOptions:
		return c.optionsRow != nil
	}
	return false
}

// isReference reports whether the component claims children on its page.
func (c *Component) isReference() bool {
	switch c.kind {
	case KindGroup, KindRepeatingGroup, KindGrid, KindTabs, KindCards:
		return true
	}
	return false
}
