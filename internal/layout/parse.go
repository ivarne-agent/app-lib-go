package layout

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/expr"
)

// Page is one layout file of a layout set: its name without ".json" and its JSON. Pages are kept in the order
// given.
type Page struct {
	Name string
	JSON []byte
}

// LayoutSet is the pages of one layout set (a ui folder) and the data type its data bindings default to.
type LayoutSet struct {
	name            string
	defaultDataType string
	pages           []*Component
}

// Name is the name of the layout set.
func (s *LayoutSet) Name() string { return s.name }

// DefaultDataType is the data type a binding without dataType refers to.
func (s *LayoutSet) DefaultDataType() string { return s.defaultDataType }

// Pages are the pages in the order given to ParseLayoutSet. The slice must not be changed.
func (s *LayoutSet) Pages() []*Component { return s.pages }

// Page returns the page with the name.
func (s *LayoutSet) Page(name string) (*Component, bool) {
	for _, p := range s.pages {
		if p.id == name {
			return p, true
		}
	}
	return nil, false
}

// ParseLayoutSet reads the pages of a layout set (a ui folder). defaultDataType is the data type of the set.
// The errors are those of .NET: a duplicate component id on a page, a child that is claimed twice or does not
// exist, a repeating group without a group binding, a property of the wrong type, and so on, prefixed with the
// layout set and page.
func ParseLayoutSet(name, defaultDataType string, pages []Page) (*LayoutSet, error) {
	set := &LayoutSet{name: name, defaultDataType: defaultDataType}
	seen := make(map[string]bool, len(pages))
	for _, p := range pages {
		if seen[p.Name] {
			return nil, fmt.Errorf("layout set %q: duplicate page name %q", name, p.Name)
		}
		seen[p.Name] = true
		page, err := parsePage(name, p.Name, p.JSON)
		if err != nil {
			return nil, fmt.Errorf("layout set %q, page %q: %w", name, p.Name, err)
		}
		set.pages = append(set.pages, page)
	}
	return set, nil
}

// Model is the layouts of an app: its layout sets, one of which is the set contexts are generated for.
type Model struct {
	sets       []*LayoutSet
	byName     map[string]*LayoutSet
	defaultSet *LayoutSet
}

// NewModel collects layout sets; defaultSet names the one contexts are generated for ("" = the first). The
// other sets are there for subforms.
func NewModel(sets []*LayoutSet, defaultSet string) (*Model, error) {
	if len(sets) == 0 {
		return nil, fmt.Errorf("a layout model needs at least one layout set")
	}
	m := &Model{byName: make(map[string]*LayoutSet, len(sets))}
	for _, s := range sets {
		if s == nil {
			return nil, fmt.Errorf("layout set is nil")
		}
		if _, dup := m.byName[s.name]; dup {
			return nil, fmt.Errorf("duplicate layout set %q", s.name)
		}
		m.byName[s.name] = s
		m.sets = append(m.sets, s)
	}
	m.defaultSet = sets[0]
	if defaultSet != "" {
		s, ok := m.byName[defaultSet]
		if !ok {
			return nil, fmt.Errorf("layout set %q not found", defaultSet)
		}
		m.defaultSet = s
	}
	return m, nil
}

// Sets are the layout sets in the order given. The slice must not be changed.
func (m *Model) Sets() []*LayoutSet { return m.sets }

// Set returns the layout set with the name.
func (m *Model) Set(name string) (*LayoutSet, bool) {
	s, ok := m.byName[name]
	return s, ok
}

// DefaultSet is the layout set contexts are generated for.
func (m *Model) DefaultSet() *LayoutSet { return m.defaultSet }

// DefaultDataType is the data type of the default layout set.
func (m *Model) DefaultDataType() string { return m.defaultSet.defaultDataType }

var (
	exprFalse = expr.Literal(expr.False)
	exprTrue  = expr.Literal(expr.True)
)

func parsePage(setID, pageID string, data []byte) (*Component, error) {
	if !json.Valid(data) {
		return nil, fmt.Errorf("layout file is not valid JSON")
	}
	outer, ok := parseObject(data)
	if !ok {
		return nil, fmt.Errorf("Layout file must be an object.")
	}
	dataEl, ok := parseObject(outer["data"])
	if !ok {
		return nil, fmt.Errorf("Layout file must have a \"data\" property of type object.")
	}
	items, ok := parseArray(dataEl["layout"])
	if !ok {
		return nil, fmt.Errorf("PageComponent must have a \"layout\" property of type array.")
	}
	hidden, err := parseExpr(dataEl, "hidden", exprFalse)
	if err != nil {
		return nil, err
	}
	page := &Component{
		id:          pageID,
		typ:         "page",
		kind:        KindPage,
		pageID:      pageID,
		layoutSetID: setID,
		hidden:      hidden,
		required:    exprFalse,
		readOnly:    exprFalse,
		// removeWhenHidden is undefined for a page, which counts as true.
	}
	for _, item := range items {
		o, ok := parseObject(item)
		if !ok {
			return nil, fmt.Errorf("Each component in the \"layout\" array must be an object.")
		}
		c, err := parseComponent(o, setID, pageID)
		if err != nil {
			if id, _, ok := o.str("id"); ok {
				return nil, fmt.Errorf("component %q: %w", id, err)
			}
			return nil, err
		}
		page.all = append(page.all, c)
	}

	unclaimed := make(map[string]*Component, len(page.all))
	for _, c := range page.all {
		if _, dup := unclaimed[c.id]; dup {
			return nil, fmt.Errorf("Duplicate component id '%s' on page '%s' in layout '%s'.", c.id, pageID, setID)
		}
		unclaimed[c.id] = c
	}
	claimedBy := map[string]string{}
	for _, c := range page.all {
		if !c.isReference() {
			continue
		}
		c.claimed = make(map[string]*Component, len(c.childRefs))
		for _, ref := range c.childRefs {
			child, ok := unclaimed[ref]
			if !ok {
				if by, claimed := claimedBy[ref]; claimed {
					return nil, fmt.Errorf("Attempted to claim child with id %q to component %q, but it has already been claimed by %q.", ref, c.id, by)
				}
				return nil, fmt.Errorf("Attempted to claim child with id %q to component %q, but the componentId does not exist", ref, c.id)
			}
			delete(unclaimed, ref)
			claimedBy[ref] = c.id
			c.claimed[ref] = child
		}
	}
	for _, c := range page.all {
		if _, claimed := claimedBy[c.id]; !claimed {
			page.pageChildren = append(page.pageChildren, c)
		}
	}
	return page, nil
}

func parseComponent(o object, setID, pageID string) (*Component, error) {
	typ, err := parseType(o)
	if err != nil {
		return nil, err
	}
	maxCount := 1
	if raw, ok := o["maxCount"]; ok && valueKind(raw, true) == "Number" {
		n, err := strconv.ParseFloat(string(raw), 64)
		if err != nil || n != math.Trunc(n) || n < math.MinInt32 || n > math.MaxInt32 {
			return nil, fmt.Errorf("maxCount %s is not a 32-bit integer", raw)
		}
		maxCount = int(n)
	}
	if maxCount < 0 {
		id, err := parseID(o)
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("Component %s.%s.%s has invalid maxCount=%d, must be positive.", setID, pageID, id, maxCount)
	}
	c, err := parseBase(o, typ, setID, pageID)
	if err != nil {
		return nil, err
	}
	c.maxCount = maxCount
	switch strings.ToLower(typ) {
	case "group":
		if maxCount == 1 {
			c.kind = KindGroup
			c.childRefs, err = parseChildReferences(o, setID, pageID)
			return c, err
		}
		return parseRepeatingGroup(o, c)
	case "repeatinggroup":
		return parseRepeatingGroup(o, c)
	case "accordion":
		c.kind = KindGroup
		c.childRefs, err = parseChildReferences(o, setID, pageID)
		return c, err
	case "grid":
		c.kind = KindGrid
		raw, ok := o["rows"]
		if !ok {
			return nil, fmt.Errorf("GridComponent must have a \"rows\" property.")
		}
		if isNull(raw) {
			return nil, fmt.Errorf("Failed to deserialize rows in GridComponent.")
		}
		c.childRefs, err = gridChildren(raw, "rows")
		return c, err
	case "subform":
		c.kind = KindSubform
		set, _, ok := o.str("layoutSet")
		if !ok {
			return nil, fmt.Errorf("SubFormComponent must have a string 'layoutSet' property.")
		}
		c.subformSet = set
		return c, nil
	case "tabs":
		c.kind = KindTabs
		raw, ok := o["tabs"]
		if !ok {
			return nil, fmt.Errorf("%s component on %s.%s must have a \"tabs\" property.", typ, setID, pageID)
		}
		c.childRefs, err = sectionChildren(raw, "tabs", "TabsComponent")
		return c, err
	case "cards":
		c.kind = KindCards
		raw, ok := o["cards"]
		if !ok {
			return nil, fmt.Errorf("Component %s.%s.%s of type %s component must have a \"cards\" property.", setID, pageID, c.id, typ)
		}
		c.childRefs, err = sectionChildren(raw, "cards", "CardsComponent")
		return c, err
	case "likert":
		c.kind = KindLikert
		q, ok := c.Binding("questions")
		if !ok {
			return nil, fmt.Errorf("%s must have a 'questions' data model binding.", typ)
		}
		if strings.TrimSpace(q.Field) == "" {
			return nil, fmt.Errorf("Component %s.%s.%s must have 'dataModelBindings.questions' which is a non-empty string or object with a non-empty 'field'.", setID, pageID, c.id)
		}
		return c, nil
	case "map":
		c.kind = KindMap
		return parseMap(c)
	case "checkboxes", "radiobuttons", "dropdown", "multipleselect":
		c.kind = KindOptions
		return parseOptions(o, c)
	}
	c.kind = KindUnknown
	return c, nil
}

func parseType(o object) (string, error) {
	raw, present := o["type"]
	s, _, ok := o.str("type")
	if !ok {
		return "", fmt.Errorf("Component must have a string 'type' property. Was %s", valueKind(raw, present))
	}
	return s, nil
}

func parseID(o object) (string, error) {
	raw, present := o["id"]
	s, _, ok := o.str("id")
	if !ok {
		return "", fmt.Errorf("Component must have a string 'id' property. Was %s", valueKind(raw, present))
	}
	return s, nil
}

// parseBase reads what every component has: id, type, the four expressions and the bindings.
func parseBase(o object, typ, setID, pageID string) (*Component, error) {
	id, err := parseID(o)
	if err != nil {
		return nil, err
	}
	c := &Component{id: id, typ: typ, pageID: pageID, layoutSetID: setID}
	if c.required, err = parseExpr(o, "required", exprFalse); err != nil {
		return nil, err
	}
	if c.readOnly, err = parseExpr(o, "readOnly", exprFalse); err != nil {
		return nil, err
	}
	if c.hidden, err = parseExpr(o, "hidden", exprFalse); err != nil {
		return nil, err
	}
	if c.removeWhenHidden, err = parseExpr(o, "removeWhenHidden", exprTrue); err != nil {
		return nil, err
	}
	if c.bindings, err = parseBindings(o); err != nil {
		return nil, err
	}
	if c.textBindings, err = parseTextBindings(o); err != nil {
		return nil, err
	}
	return c, nil
}

func parseExpr(o object, name string, def expr.Expr) (expr.Expr, error) {
	raw, ok := o[name]
	if !ok {
		return def, nil
	}
	e, err := expr.Parse(raw)
	if err != nil {
		return expr.Expr{}, fmt.Errorf("%s: %w", name, err)
	}
	return e, nil
}

func parseBindings(o object) ([]NamedBinding, error) {
	raw, ok := o["dataModelBindings"]
	if !ok || isNull(raw) {
		return nil, nil
	}
	if kind := valueKind(raw, true); kind != "Object" {
		return nil, fmt.Errorf("Unexpected JSON token type '%s' for \"dataModelBindings\", expected 'Object'", kind)
	}
	ms, err := members(raw)
	if err != nil {
		return nil, fmt.Errorf("dataModelBindings: %w", err)
	}
	out := make([]NamedBinding, 0, len(ms))
	for _, m := range ms {
		var b Binding
		switch valueKind(m.value, true) {
		case "String":
			if err := json.Unmarshal(m.value, &b.Field); err != nil {
				return nil, fmt.Errorf("dataModelBindings.%s: %w", m.name, err)
			}
		case "Object":
			bo, _ := parseObject(m.value)
			field, present, ok := bo.str("field")
			if !present {
				return nil, fmt.Errorf("JSON deserialization for type 'ModelBinding' was missing required properties including: 'field'.")
			}
			if !ok {
				return nil, fmt.Errorf("dataModelBindings.%s: 'field' must be a string", m.name)
			}
			b.Field = field
			if raw, ok := bo["dataType"]; ok && !isNull(raw) {
				dt, _, ok := bo.str("dataType")
				if !ok {
					return nil, fmt.Errorf("dataModelBindings.%s: 'dataType' must be a string", m.name)
				}
				b.DataType = dt
			}
		default:
			return nil, fmt.Errorf("dataModelBindings must be a string or an object")
		}
		out = append(out, NamedBinding{Name: m.name, Binding: b})
	}
	return out, nil
}

func parseTextBindings(o object) ([]NamedExpr, error) {
	raw, ok := o["textResourceBindings"]
	if !ok || isNull(raw) {
		return nil, nil
	}
	if kind := valueKind(raw, true); kind != "Object" {
		return nil, fmt.Errorf("Unexpected JSON token type '%s' for \"textResourceBindings\", expected 'Object'", kind)
	}
	ms, err := members(raw)
	if err != nil {
		return nil, fmt.Errorf("textResourceBindings: %w", err)
	}
	out := make([]NamedExpr, 0, len(ms))
	for _, m := range ms {
		e, err := expr.Parse(m.value)
		if err != nil {
			return nil, fmt.Errorf("textResourceBindings.%s: %w", m.name, err)
		}
		out = append(out, NamedExpr{Name: m.name, Expr: e})
	}
	return out, nil
}

// parseChildReferences reads "children", without the page prefix of the children of a multipage group ("1:child"
// is "child").
func parseChildReferences(o object, setID, pageID string) ([]string, error) {
	raw, ok := o["children"]
	items, isArray := parseArray(raw)
	if !ok || !isArray {
		return nil, fmt.Errorf("Component %s.%s must have a \"children\" property of type array.", setID, pageID)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		var id string
		if firstByte(item) != '"' || json.Unmarshal(item, &id) != nil {
			return nil, fmt.Errorf("Each child in the \"children\" array must be a string.")
		}
		if i := strings.IndexByte(id, ':'); i >= 0 && strings.Trim(id[:i], "0123456789") == "" {
			id = id[i+1:]
		}
		out = append(out, id)
	}
	return out, nil
}

// gridChildren reads the component ids of the cells of grid rows ("rows", "rowsBefore", "rowsAfter").
func gridChildren(raw json.RawMessage, name string) ([]string, error) {
	rows, ok := parseArray(raw)
	if !ok {
		return nil, fmt.Errorf("%q must be a list of rows, found %s", name, valueKind(raw, true))
	}
	var out []string
	for i, rowRaw := range rows {
		row, ok := parseObject(rowRaw)
		if !ok {
			return nil, fmt.Errorf("%s[%d] must be an object with \"cells\", found %s", name, i, valueKind(rowRaw, true))
		}
		cells, ok := parseArray(row["cells"])
		if !ok {
			return nil, fmt.Errorf("%s[%d] must have \"cells\" of type array", name, i)
		}
		for j, cellRaw := range cells {
			if isNull(cellRaw) {
				continue
			}
			cell, ok := parseObject(cellRaw)
			if !ok {
				return nil, fmt.Errorf("%s[%d].cells[%d] must be an object or null, found %s", name, i, j, valueKind(cellRaw, true))
			}
			id, present, ok := cell.str("component")
			if present && !ok && !isNull(cell["component"]) {
				return nil, fmt.Errorf("%s[%d].cells[%d].component must be a string", name, i, j)
			}
			if ok {
				out = append(out, id)
			}
		}
	}
	return out, nil
}

// sectionChildren reads the children of the tabs of Tabs and the cards of Cards.
func sectionChildren(raw json.RawMessage, name, class string) ([]string, error) {
	if isNull(raw) {
		return nil, fmt.Errorf("Failed to deserialize %s in %s.", name, class)
	}
	items, ok := parseArray(raw)
	if !ok {
		return nil, fmt.Errorf("%q must be a list, found %s", name, valueKind(raw, true))
	}
	var out []string
	for i, itemRaw := range items {
		if isNull(itemRaw) {
			return nil, fmt.Errorf("%s[%d] is null", name, i)
		}
		item, ok := parseObject(itemRaw)
		if !ok {
			return nil, fmt.Errorf("%s[%d] must be an object, found %s", name, i, valueKind(itemRaw, true))
		}
		children, ok := item["children"]
		if !ok {
			continue
		}
		ids, err := stringList(children)
		if err != nil {
			return nil, fmt.Errorf("%s[%d].children: %w", name, i, err)
		}
		out = append(out, ids...)
	}
	return out, nil
}

func parseRepeatingGroup(o object, c *Component) (*Component, error) {
	c.kind = KindRepeatingGroup
	if _, ok := parseArray(o["children"]); !ok {
		return nil, fmt.Errorf("%s must have a \"children\" property that contains a list of strings.", c.typ)
	}
	group, ok := c.Binding("group")
	if !ok {
		return nil, fmt.Errorf("%s must have a 'group' data model binding.", c.typ)
	}
	if strings.TrimSpace(group.Field) == "" {
		return nil, fmt.Errorf("Component %s.%s.%s must have 'dataModelBindings.group' which is a non-empty string or object with a non-empty 'field'.", c.layoutSetID, c.pageID, c.id)
	}
	c.groupBinding, c.hasGroup = group, true
	var err error
	if c.repeatingRefs, err = parseChildReferences(o, c.layoutSetID, c.pageID); err != nil {
		return nil, err
	}
	for _, name := range [...]string{"rowsBefore", "rowsAfter"} {
		raw, ok := o[name]
		if !ok || isNull(raw) {
			continue
		}
		if valueKind(raw, true) != "Array" {
			return nil, fmt.Errorf("If present, RepeatingGroupComponent \"%s\" property must be an array.", name)
		}
		ids, err := gridChildren(raw, name)
		if err != nil {
			return nil, err
		}
		if name == "rowsBefore" {
			c.beforeRefs = ids
		} else {
			c.afterRefs = ids
		}
	}
	if c.hiddenRow, err = parseExpr(o, "hiddenRow", exprFalse); err != nil {
		return nil, err
	}
	c.childRefs = make([]string, 0, len(c.beforeRefs)+len(c.repeatingRefs)+len(c.afterRefs))
	c.childRefs = append(c.childRefs, c.beforeRefs...)
	c.childRefs = append(c.childRefs, c.repeatingRefs...)
	c.childRefs = append(c.childRefs, c.afterRefs...)
	c.row = &Component{
		id:               c.id + "__group_row",
		typ:              "repeatingGroupRow",
		kind:             KindRepeatingGroupRow,
		pageID:           c.pageID,
		layoutSetID:      c.layoutSetID,
		hidden:           c.hiddenRow,
		required:         exprFalse,
		readOnly:         exprFalse,
		removeWhenHidden: c.removeWhenHidden,
		bindings:         c.bindings,
		textBindings:     c.textBindings,
		groupBinding:     group,
		hasGroup:         true,
		maxCount:         c.maxCount,
	}
	return c, nil
}

func parseOptions(o object, c *Component) (*Component, error) {
	hasID := false
	if raw, ok := o["optionsId"]; ok && !isNull(raw) {
		if _, _, ok := o.str("optionsId"); !ok {
			return nil, fmt.Errorf("\"optionsId\" must be a string")
		}
		hasID = true
	}
	hasOptions := false
	if raw, ok := o["options"]; ok && !isNull(raw) {
		if _, ok := parseArray(raw); !ok {
			return nil, fmt.Errorf("\"options\" must be a list")
		}
		hasOptions = true
	}
	hasSource := false
	if raw, ok := o["source"]; ok && !isNull(raw) {
		src, ok := parseObject(raw)
		if !ok {
			return nil, fmt.Errorf("\"source\" must be an object")
		}
		for _, name := range [...]string{"group", "value"} {
			if _, _, ok := src.str(name); !ok {
				return nil, fmt.Errorf("\"source\" must have a string %q", name)
			}
		}
		hasSource = true
	}
	secure := false
	if raw, ok := o["secure"]; ok {
		switch valueKind(raw, true) {
		case "True":
			secure = true
		case "False":
		default:
			return nil, fmt.Errorf("\"secure\" must be a boolean")
		}
	}
	switch {
	case !hasID && !hasOptions && !hasSource:
		return nil, fmt.Errorf("\"optionsId\" or \"options\" or \"source\" is required on checkboxes, radiobuttons and dropdowns in component %s.%s.%s", c.layoutSetID, c.pageID, c.id)
	case hasID && hasOptions:
		return nil, fmt.Errorf("\"optionsId\" and \"options\" can't both be specified")
	case hasID && hasSource:
		return nil, fmt.Errorf("\"optionsId\" and \"source\" can't both be specified")
	case hasSource && hasOptions:
		return nil, fmt.Errorf("\"source\" and \"options\" can't both be specified")
	case hasOptions && secure:
		return nil, fmt.Errorf("\"secure\": true is invalid for components with literal \"options\"")
	case hasSource && secure:
		return nil, fmt.Errorf("\"secure\": true is invalid for components that reference a repeating group \"source\"")
	}
	if _, ok := c.Binding("group"); ok {
		hidden := exprFalse
		if checked, ok := c.Binding("checked"); ok {
			args := []expr.Expr{expr.Literal(expr.String(checked.Field))}
			if checked.DataType != "" {
				args = append(args, expr.Literal(expr.String(checked.DataType)))
			}
			hidden = expr.Call("not", expr.Call("dataModel", args...))
		}
		c.optionsRow = &Component{
			id:               c.id + "_row",
			typ:              "optionsrow",
			kind:             KindOptionsRow,
			pageID:           c.pageID,
			layoutSetID:      c.layoutSetID,
			hidden:           hidden,
			required:         exprFalse,
			readOnly:         c.readOnly,
			removeWhenHidden: c.removeWhenHidden,
			bindings:         c.bindings,
			textBindings:     c.textBindings,
		}
	}
	return c, nil
}

// The row bindings of a map, with the property of the row the frontend reads when the binding is not set.
var mapRowBindings = [...]struct{ name, property string }{
	{"geometryLabel", "label"},
	{"geometryData", "data"},
	{"geometryIsEditable", "isEditable"},
	{"geometryIsHidden", "isHidden"},
	{"geometryStyle", "style"},
}

func parseMap(c *Component) (*Component, error) {
	path := c.layoutSetID + "." + c.pageID + "." + c.id
	isRowBinding := func(name string) bool {
		for _, rb := range mapRowBindings {
			if rb.name == name {
				return true
			}
		}
		return false
	}
	for _, b := range c.bindings {
		if b.Name != "simpleBinding" && b.Name != "geometries" && !isRowBinding(b.Name) {
			return nil, fmt.Errorf("Component %s has unknown 'dataModelBindings.%s'.", path, b.Name)
		}
	}
	list, ok := c.Binding("geometries")
	if !ok {
		for _, rb := range mapRowBindings {
			if _, ok := c.Binding(rb.name); ok {
				return nil, fmt.Errorf("Component %s has 'dataModelBindings.%s', which requires 'dataModelBindings.geometries'.", path, rb.name)
			}
		}
		return c, nil
	}
	g := &mapGeometries{list: list}
	for _, rb := range mapRowBindings {
		b, ok := c.Binding(rb.name)
		if !ok {
			b = Binding{Field: list.Field + "." + rb.property, DataType: list.DataType}
		}
		g.rows = append(g.rows, b)
	}
	c.geometries = g
	return c, nil
}
