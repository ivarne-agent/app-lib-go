package layout

import (
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/expr"
)

func parseOne(t *testing.T, layout string) (*LayoutSet, error) {
	t.Helper()
	return ParseLayoutSet("set", "default", []Page{{Name: "Page1", JSON: []byte(layout)}})
}

func page(components string) string {
	return `{"data":{"layout":[` + components + `]}}`
}

func TestParseKinds(t *testing.T) {
	set, err := parseOne(t, page(`
		{"id":"g","type":"Group","children":["1:a","b"]},
		{"id":"a","type":"Input","dataModelBindings":{"simpleBinding":"x","other":{"field":"y","dataType":"t"}}},
		{"id":"b","type":"Input"},
		{"id":"rg","type":"group","maxCount":3,"dataModelBindings":{"group":"rows"},"children":["c"],"hiddenRow":true},
		{"id":"c","type":"Paragraph"},
		{"id":"acc","type":"Accordion","children":[]},
		{"id":"grid","type":"Grid","rows":[{"cells":[null,{"text":"x"},{"component":"d"}]}]},
		{"id":"d","type":"Input"},
		{"id":"tabs","type":"Tabs","tabs":[{"children":["e"]},{}]},
		{"id":"e","type":"Input"},
		{"id":"cards","type":"Cards","cards":[{"children":["f"]}]},
		{"id":"f","type":"Input"},
		{"id":"lik","type":"Likert","dataModelBindings":{"questions":"q"}},
		{"id":"map","type":"Map","dataModelBindings":{"geometries":"geo","geometryData":"geo.wkt"}},
		{"id":"cb","type":"Checkboxes","optionsId":"x","dataModelBindings":{"group":"opts","checked":"opts.on"}},
		{"id":"sub","type":"Subform","layoutSet":"other"},
		{"id":"rg2","type":"RepeatingGroup","dataModelBindings":{"group":{"field":"rows2"}},"children":[]},
		{"id":"g0","type":"group","maxCount":0,"dataModelBindings":{"group":"r0"},"children":[]}
	`))
	if err != nil {
		t.Fatal(err)
	}
	p := set.Pages()[0]
	if p.Kind() != KindPage || p.Type() != "page" || p.ID() != "Page1" || p.PageID() != "Page1" || p.LayoutSetID() != "set" {
		t.Errorf("page: %+v", p)
	}
	kinds := map[string]Kind{}
	for _, c := range p.Components() {
		kinds[c.ID()] = c.Kind()
	}
	want := map[string]Kind{
		"g": KindGroup, "a": KindUnknown, "b": KindUnknown, "rg": KindRepeatingGroup, "c": KindUnknown,
		"acc": KindGroup, "grid": KindGrid, "d": KindUnknown, "tabs": KindTabs, "e": KindUnknown, "cards": KindCards,
		"f": KindUnknown, "lik": KindLikert, "map": KindMap, "cb": KindOptions, "sub": KindSubform,
		"rg2": KindRepeatingGroup, "g0": KindRepeatingGroup,
	}
	for id, k := range want {
		if kinds[id] != k {
			t.Errorf("%s: kind %v, want %v", id, kinds[id], k)
		}
	}
	if got := strings.Join(p.ChildIDs(), ","); got != "g,rg,acc,grid,tabs,cards,lik,map,cb,sub,rg2,g0" {
		t.Errorf("page children %s", got)
	}
	byID := func(id string) *Component {
		for _, c := range p.Components() {
			if c.ID() == id {
				return c
			}
		}
		t.Fatalf("no %s", id)
		return nil
	}
	if got := strings.Join(byID("g").ChildIDs(), ","); got != "a,b" {
		t.Errorf("multipage prefix not stripped: %s", got)
	}
	a := byID("a")
	if b, ok := a.Binding("other"); !ok || b != (Binding{Field: "y", DataType: "t"}) {
		t.Errorf("binding other = %+v", b)
	}
	if bs := a.Bindings(); len(bs) != 2 || bs[0].Name != "simpleBinding" || bs[1].Name != "other" {
		t.Errorf("binding order %+v", bs)
	}
	if v := a.RemoveWhenHidden().Value(); v != expr.True {
		t.Errorf("removeWhenHidden default %v", v)
	}
	if v := a.Hidden().Value(); v != expr.False {
		t.Errorf("hidden default %v", v)
	}
	rg := byID("rg")
	if gb, ok := rg.GroupBinding(); !ok || gb.Field != "rows" || rg.MaxCount() != 3 {
		t.Errorf("group binding %+v", gb)
	}
	if rg.row == nil || rg.row.ID() != "rg__group_row" || rg.row.Type() != "repeatingGroupRow" || !rg.row.IsRow() {
		t.Errorf("row component %+v", rg.row)
	}
	if v := rg.row.Hidden().Value(); v != expr.True {
		t.Errorf("row hidden is hiddenRow: %v", v)
	}
	if got := strings.Join(byID("grid").ChildIDs(), ","); got != "d" {
		t.Errorf("grid children %s", got)
	}
	cb := byID("cb")
	if cb.optionsRow == nil || cb.optionsRow.ID() != "cb_row" || cb.optionsRow.Hidden().String() != `["not",["dataModel","opts.on"]]` {
		t.Errorf("options row %+v", cb.optionsRow)
	}
	m := byID("map").geometries
	if m == nil || m.list.Field != "geo" || m.rows[0].Field != "geo.label" || m.rows[1].Field != "geo.wkt" {
		t.Errorf("map geometries %+v", m)
	}
	if byID("sub").SubformLayoutSet() != "other" {
		t.Error("subform layout set")
	}
}

func TestParsePageHidden(t *testing.T) {
	set, err := parseOne(t, `{"data":{"hidden":["equals",1,1],"layout":[]}}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Pages()[0].Hidden().String(); got != `["equals",1,1]` {
		t.Errorf("page hidden %s", got)
	}
	if !set.Pages()[0].RemoveWhenHidden().Value().IsNull() {
		t.Error("page removeWhenHidden is undefined")
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, layout, want string
	}{
		{"not json", `{`, "not valid JSON"},
		{"not object", `[]`, "Layout file must be an object."},
		{"no data", `{}`, `must have a "data" property of type object`},
		{"no layout", `{"data":{}}`, `"layout" property of type array`},
		{"component not object", page(`1`), `must be an object`},
		{"no type", page(`{"id":"a"}`), "string 'type' property. Was Undefined"},
		{"type number", page(`{"id":"a","type":1}`), "string 'type' property. Was Number"},
		{"no id", page(`{"type":"Input"}`), "string 'id' property. Was Undefined"},
		{"duplicate id", page(`{"id":"a","type":"Input"},{"id":"a","type":"Input"}`), "Duplicate component id 'a' on page 'Page1' in layout 'set'."},
		{"missing child", page(`{"id":"g","type":"Group","children":["x"]}`), `"x" to component "g", but the componentId does not exist`},
		{"claimed twice", page(`{"id":"g","type":"Group","children":["x"]},{"id":"h","type":"Group","children":["x"]},{"id":"x","type":"Input"}`), `already been claimed by "g"`},
		{"group no children", page(`{"id":"g","type":"Group"}`), `must have a "children" property of type array`},
		{"child not string", page(`{"id":"g","type":"Group","children":[1]}`), `Each child in the "children" array must be a string.`},
		{"repeating no group binding", page(`{"id":"g","type":"RepeatingGroup","children":[]}`), "RepeatingGroup must have a 'group' data model binding."},
		{"repeating empty group", page(`{"id":"g","type":"RepeatingGroup","children":[],"dataModelBindings":{"group":" "}}`), "must have 'dataModelBindings.group'"},
		{"repeating no children", page(`{"id":"g","type":"Group","maxCount":2,"dataModelBindings":{"group":"x"}}`), `Group must have a "children" property that contains a list of strings.`},
		{"rowsBefore not array", page(`{"id":"g","type":"RepeatingGroup","children":[],"dataModelBindings":{"group":"x"},"rowsBefore":{}}`), `"rowsBefore" property must be an array`},
		{"negative maxCount", page(`{"id":"g","type":"Group","maxCount":-1}`), "invalid maxCount=-1"},
		{"fraction maxCount", page(`{"id":"g","type":"Group","maxCount":1.5}`), "maxCount"},
		{"bindings not object", page(`{"id":"a","type":"Input","dataModelBindings":[]}`), `Unexpected JSON token type 'Array' for "dataModelBindings"`},
		{"binding number", page(`{"id":"a","type":"Input","dataModelBindings":{"x":1}}`), "dataModelBindings must be a string or an object"},
		{"binding no field", page(`{"id":"a","type":"Input","dataModelBindings":{"x":{}}}`), "'field'"},
		{"text bindings not object", page(`{"id":"a","type":"Input","textResourceBindings":"x"}`), `"textResourceBindings", expected 'Object'`},
		{"bad expression", page(`{"id":"a","type":"Input","hidden":["equals",{}]}`), `Invalid type "object"`},
		{"grid no rows", page(`{"id":"a","type":"Grid"}`), `GridComponent must have a "rows" property.`},
		{"grid bad cells", page(`{"id":"a","type":"Grid","rows":[{"cells":[1]}]}`), "cells[0]"},
		{"grid row no cells", page(`{"id":"a","type":"Grid","rows":[{}]}`), `"cells"`},
		{"tabs missing", page(`{"id":"a","type":"Tabs"}`), `must have a "tabs" property`},
		{"cards missing", page(`{"id":"a","type":"Cards"}`), `must have a "cards" property`},
		{"subform no set", page(`{"id":"a","type":"Subform"}`), "SubFormComponent must have a string 'layoutSet' property."},
		{"likert no questions", page(`{"id":"a","type":"Likert"}`), "must have a 'questions' data model binding"},
		{"map unknown binding", page(`{"id":"a","type":"Map","dataModelBindings":{"x":"y"}}`), "has unknown 'dataModelBindings.x'"},
		{"map row without list", page(`{"id":"a","type":"Map","dataModelBindings":{"geometryData":"y"}}`), "requires 'dataModelBindings.geometries'"},
		{"options none", page(`{"id":"a","type":"Dropdown"}`), `"optionsId" or "options" or "source" is required`},
		{"options both", page(`{"id":"a","type":"Dropdown","optionsId":"x","options":[]}`), `"optionsId" and "options" can't both be specified`},
		{"options secure literal", page(`{"id":"a","type":"Dropdown","options":[],"secure":true}`), `"secure": true is invalid`},
		{"options source not object", page(`{"id":"a","type":"Dropdown","source":1}`), `"source" must be an object`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOne(t, tt.layout)
			if err == nil {
				t.Fatalf("no error, want %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestParseLayoutSetAndModelErrors(t *testing.T) {
	if _, err := ParseLayoutSet("s", "d", []Page{{"P", []byte(page(""))}, {"P", []byte(page(""))}}); err == nil {
		t.Error("duplicate page accepted")
	}
	set, err := ParseLayoutSet("s", "d", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewModel(nil, ""); err == nil {
		t.Error("empty model accepted")
	}
	if _, err := NewModel([]*LayoutSet{set, set}, ""); err == nil {
		t.Error("duplicate set accepted")
	}
	if _, err := NewModel([]*LayoutSet{set}, "x"); err == nil {
		t.Error("unknown default set accepted")
	}
	if _, err := NewModel([]*LayoutSet{nil}, ""); err == nil {
		t.Error("nil set accepted")
	}
}

// TestParseNoPanic feeds malformed JSON values into every place of a layout.
func TestParseNoPanic(t *testing.T) {
	values := []string{`null`, `1`, `"x"`, `true`, `[]`, `{}`, `[null]`, `[1]`, `[{}]`, `{"a":null}`, `[[]]`}
	types := []string{"Input", "Group", "RepeatingGroup", "Grid", "Tabs", "Cards", "Likert", "Map", "Dropdown", "Subform", "Accordion"}
	props := []string{"children", "rows", "rowsBefore", "rowsAfter", "tabs", "cards", "dataModelBindings", "textResourceBindings",
		"hidden", "maxCount", "optionsId", "options", "source", "secure", "layoutSet", "hiddenRow", "id"}
	for _, typ := range types {
		for _, prop := range props {
			for _, v := range values {
				layout := page(`{"id":"a","type":"` + typ + `","` + prop + `":` + v + `}`)
				set, err := parseOne(t, layout)
				if err != nil {
					continue
				}
				model, _ := NewModel([]*LayoutSet{set}, "")
				f := newFakeData()
				f.add(t, "d1", "default", `{}`)
				s := NewState(model, f)
				if _, err := s.Contexts(); err != nil {
					continue
				}
				_, _ = s.HiddenFieldsForRemoval(true)
			}
		}
	}
	for _, v := range values {
		_, _ = parseOne(t, v)
		_, _ = parseOne(t, `{"data":`+v+`}`)
		_, _ = parseOne(t, `{"data":{"layout":`+v+`}}`)
		_, _ = parseOne(t, `{"data":{"layout":[],"hidden":`+v+`}}`)
	}
}
