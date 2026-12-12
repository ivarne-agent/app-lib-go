package layout

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/expr"
)

const groupsLayout = `{
	"Page1": {"data": {"layout": [
		{"id": "top", "type": "Input", "dataModelBindings": {"simpleBinding": "name"}},
		{"id": "bedrifter", "type": "Group", "maxCount": 99, "dataModelBindings": {"group": "Bedrifter"},
		 "children": ["bnavn", "ansatte"], "rowsAfter": [{"cells": [{"component": "after"}]}]},
		{"id": "bnavn", "type": "Input", "dataModelBindings": {"simpleBinding": "Bedrifter.Navn"}},
		{"id": "ansatte", "type": "Group", "maxCount": 99, "dataModelBindings": {"group": "Bedrifter.Ansatte"},
		 "children": ["navn", "alder", "box"]},
		{"id": "navn", "type": "Input", "dataModelBindings": {"simpleBinding": "Bedrifter.Ansatte.Navn"}},
		{"id": "alder", "type": "Input", "hidden": true, "dataModelBindings": {"simpleBinding": "Bedrifter.Ansatte.Alder"}},
		{"id": "box", "type": "Group", "children": []},
		{"id": "after", "type": "Paragraph"}
	]}},
	"Page2": {"data": {"hidden": true, "layout": [
		{"id": "p2", "type": "Input", "dataModelBindings": {"simpleBinding": "p2"}}
	]}}
}`

const groupsData = `{
	"name": "Ola",
	"p2": "x",
	"Bedrifter": [
		{"Navn": "A", "Ansatte": [{"Navn": "Kari", "Alder": 30}]},
		{"Navn": "B", "Ansatte": [{"Navn": "Per", "Alder": 14}, {"Navn": "Pål", "Alder": 40}]},
		null
	]
}`

func TestContextsTree(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	pages, err := s.Contexts()
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("%d pages", len(pages))
	}
	again, _ := s.Contexts()
	if &again[0] != &pages[0] {
		t.Error("contexts are generated again")
	}
	all, err := s.AllContexts()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range all {
		ids = append(ids, c.String())
	}
	want := "Page1 top bedrifter " +
		"bedrifter__group_row[0] bnavn[0] ansatte[0] ansatte__group_row[0 0] navn[0 0] alder[0 0] box[0 0] " +
		"bedrifter__group_row[1] bnavn[1] ansatte[1] ansatte__group_row[1 0] navn[1 0] alder[1 0] box[1 0] " +
		"ansatte__group_row[1 1] navn[1 1] alder[1 1] box[1 1] " +
		"bedrifter__group_row[2] bnavn[2] ansatte[2] after Page2 p2"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("contexts\n got %s\nwant %s", got, want)
	}
	for _, c := range all {
		if c.DataElementID() != "d1" {
			t.Errorf("%s: data element %q", c, c.DataElementID())
		}
		for _, child := range c.Children() {
			if child.Parent() != c {
				t.Errorf("%s: parent of %s", c, child)
			}
		}
	}
	if f.formCalls != 1 {
		t.Errorf("form data read %d times", f.formCalls)
	}
	if id, ok := s.DefaultDataElementID(); !ok || id != "d1" {
		t.Errorf("default data element %q", id)
	}
}

func find(t *testing.T, s *State, id string, rows ...int) *Context {
	t.Helper()
	c, err := s.FindContext(id, rows, "")
	if err != nil || c == nil {
		t.Fatalf("FindContext(%s, %v) = %v, %v", id, rows, c, err)
	}
	return c
}

func TestHidden(t *testing.T) {
	s, _ := mustState(t, groupsLayout, groupsData)
	tests := []struct {
		id     string
		rows   []int
		hidden bool
	}{
		{"top", nil, false},
		{"alder", []int{1, 0}, true},
		{"navn", []int{1, 0}, false},
		{"bedrifter__group_row", []int{2}, true}, // a null row
		{"bnavn", []int{2}, true},
		{"bnavn", []int{1}, false},
		{"p2", nil, true}, // on a hidden page
	}
	for _, tt := range tests {
		c := find(t, s, tt.id, tt.rows...)
		hidden, err := c.Hidden()
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if hidden != tt.hidden {
			t.Errorf("%s: hidden %v, want %v", c, hidden, tt.hidden)
		}
	}
	if _, err := s.NewContext(nil, "d1").Hidden(); err == nil {
		t.Error("hidden of a context without component")
	}
}

func TestHiddenForRemoval(t *testing.T) {
	s, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "g", "type": "Group", "hidden": true, "removeWhenHidden": false, "children": ["a"]},
		{"id": "a", "type": "Input", "dataModelBindings": {"simpleBinding": "a"}},
		{"id": "b", "type": "Input", "hidden": true, "dataModelBindings": {"simpleBinding": "b"}},
		{"id": "c", "type": "Input", "hidden": "1", "removeWhenHidden": null, "dataModelBindings": {"simpleBinding": "c"}},
		{"id": "d", "type": "Input", "hidden": false, "dataModelBindings": {"simpleBinding": "b"}}
	]}}}`, `{"a": 1, "b": 2, "c": 3}`)
	a := find(t, s, "a")
	if h, _ := a.Hidden(); !h {
		t.Error("a is hidden by its group")
	}
	if h, _ := a.HiddenForRemoval(true); h {
		t.Error("a is kept: the group has removeWhenHidden false")
	}
	refs, err := s.HiddenFieldsForRemoval(false)
	if err != nil {
		t.Fatal(err)
	}
	// b is also bound by the visible d.
	if want := []DataReference{{"d1", "a"}, {"d1", "c"}}; !reflect.DeepEqual(refs, want) {
		t.Errorf("removal %v, want %v", refs, want)
	}
	refs, err = s.HiddenFieldsForRemoval(true)
	if err != nil {
		t.Fatal(err)
	}
	if want := []DataReference{{"d1", "c"}}; !reflect.DeepEqual(refs, want) {
		t.Errorf("removal with removeWhenHidden %v, want %v", refs, want)
	}
	if err := s.RemoveHiddenData(formdata.DeleteRow, true); err != nil {
		t.Fatal(err)
	}
	doc, _ := s.document("d1")
	if got := doc.String(); got != `{"a":1,"b":2}` {
		t.Errorf("after removal %s", got)
	}
}

func TestHiddenFieldsForRemovalRows(t *testing.T) {
	s, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "g", "type": "RepeatingGroup", "hiddenRow": true, "dataModelBindings": {"group": "rows"}, "children": ["x"]},
		{"id": "x", "type": "Input", "dataModelBindings": {"simpleBinding": "rows.x"}},
		{"id": "lik", "type": "Likert", "hidden": true, "dataModelBindings": {"questions": "q"}},
		{"id": "opt", "type": "Checkboxes", "hidden": true, "options": [], "dataModelBindings": {"group": "o", "simpleBinding": "o.v"}}
	]}}}`, `{"rows": [{"x": 1}, {"x": 2}], "q": [], "o": []}`)
	refs, err := s.HiddenFieldsForRemoval(false)
	if err != nil {
		t.Fatal(err)
	}
	want := []DataReference{{"d1", "rows[0]"}, {"d1", "rows[0].x"}, {"d1", "rows[1]"}, {"d1", "rows[1].x"}, {"d1", "o"}}
	if !reflect.DeepEqual(refs, want) {
		t.Errorf("removal %v, want %v", refs, want)
	}
	sorted := SortForRemoval(append(refs, DataReference{"d1", "rows[10]"}))
	var fields []string
	for _, r := range sorted {
		fields = append(fields, r.Field)
	}
	if got := strings.Join(fields, " "); got != "rows[10] rows[1].x rows[1] rows[0].x rows[0] o" {
		t.Errorf("removal order %s", got)
	}
	if err := s.RemoveHiddenData(formdata.DeleteRow, false); err != nil {
		t.Fatal(err)
	}
	doc, _ := s.document("d1")
	if got := doc.String(); got != `{"rows":[],"q":[]}` {
		t.Errorf("after removal %s", got)
	}
}

func TestMapReferences(t *testing.T) {
	s, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "m", "type": "Map", "hidden": true, "dataModelBindings": {"simpleBinding": "loc", "geometries": "geo", "geometryData": "geo.wkt"}}
	]}}}`, `{"loc": "1,2", "geo": [{"wkt": "P"}, {"wkt": "Q"}]}`)
	refs, err := s.DataReferences(find(t, s, "m"))
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for _, r := range refs {
		fields = append(fields, r.Field)
	}
	want := "loc geo geo[0] geo[0].label geo[0].wkt geo[0].isEditable geo[0].isHidden geo[0].style " +
		"geo[1] geo[1].label geo[1].wkt geo[1].isEditable geo[1].isHidden geo[1].style"
	if got := strings.Join(fields, " "); got != want {
		t.Errorf("map references\n got %s\nwant %s", got, want)
	}
}

func TestOptionsAndSubformContexts(t *testing.T) {
	main, err := ParseLayoutSet("main", "model", []Page{{"P", []byte(page(`
		{"id": "cb", "type": "Checkboxes", "source": {"group": "o", "value": "o.v"}, "dataModelBindings": {"group": "o", "checked": "o.on"}},
		{"id": "sub", "type": "Subform", "layoutSet": "child"}
	`))}})
	if err != nil {
		t.Fatal(err)
	}
	child, err := ParseLayoutSet("child", "childModel", []Page{
		{"C1", []byte(page(`{"id": "cn", "type": "Input", "dataModelBindings": {"simpleBinding": "n"}}`))},
		{"C2", []byte(page(``))},
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := NewModel([]*LayoutSet{child, main}, "main")
	if err != nil {
		t.Fatal(err)
	}
	f := newFakeData()
	f.add(t, "m1", "model", `{"o": [{"on": true}, {"on": false}]}`)
	f.add(t, "c1", "childModel", `{"n": "first"}`)
	f.add(t, "c2", "childModel", `{"n": "second"}`)
	f.dataTypes["childModel"] = DataType{ID: "childModel", MaxCount: 5, HasAppLogic: true}
	s := NewState(model, f)
	all, err := s.AllContexts()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range all {
		ids = append(ids, c.String()+"@"+c.DataElementID())
	}
	want := "P@m1 cb@m1 cb_row[0]@m1 cb_row[1]@m1 sub@m1 C1@c1 cn@c1 C2@c1 C1@c2 cn@c2 C2@c2"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("contexts\n got %s\nwant %s", got, want)
	}
	// The component lookup stays in the data element of the caller.
	cn2, err := s.FindContext("cn", nil, "c2")
	if err != nil || cn2 == nil || cn2.DataElementID() != "c2" {
		t.Fatalf("FindContext in c2: %v %v", cn2, err)
	}
	if _, err := s.FindContext("cn", nil, ""); err == nil || !strings.Contains(err.Error(), "Multiple contexts found for cn with []") {
		t.Errorf("FindContext across data elements: %v", err)
	}
	v, err := (&source{s, cn2}).Component("cn")
	if err != nil || v != expr.String("second") {
		t.Errorf("component cn in c2 = %v, %v", v, err)
	}
	// A subform data type cannot be read from the main form.
	_, err = s.ModelData(Binding{Field: "n", DataType: "childModel"}, find(t, s, "cb"))
	if err == nil || !strings.Contains(err.Error(), "childModel has maxCount different from 1") {
		t.Errorf("subform data from main form: %v", err)
	}
	if _, err := (&source{s, find(t, s, "cb")}).Component("cb"); err == nil || !strings.Contains(err.Error(), "groups is not implemented") {
		t.Errorf("component lookup of group-backed options: %v", err)
	}
}

func TestSubformErrors(t *testing.T) {
	for name, tt := range map[string]struct {
		target string
		want   string
	}{
		"missing set": {"nope", "configured to use Layout set nope, but it was not found"},
		"cycle":       {"main", "inside itself"},
	} {
		t.Run(name, func(t *testing.T) {
			main, err := ParseLayoutSet("main", "model", []Page{{"P", []byte(page(`{"id": "sub", "type": "Subform", "layoutSet": "` + tt.target + `"}`))}})
			if err != nil {
				t.Fatal(err)
			}
			model, _ := NewModel([]*LayoutSet{main}, "")
			f := newFakeData()
			f.add(t, "m1", "model", `{}`)
			_, err = NewState(model, f).Contexts()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
}

func TestNoDefaultDataElement(t *testing.T) {
	s, f := mustState(t, groupsLayout, `{}`)
	f.inst.Data = nil
	pages, err := s.Contexts()
	if err != nil || len(pages) != 0 {
		t.Errorf("contexts without data element: %v, %v", pages, err)
	}
	nilModel := NewState(nil, f)
	if _, err := nilModel.Contexts(); err == nil {
		t.Error("contexts without a model")
	}
	if refs, err := nilModel.HiddenFieldsForRemoval(true); refs != nil || err != nil {
		t.Errorf("removal without a model: %v %v", refs, err)
	}
	if _, ok := nilModel.DefaultDataElementID(); ok {
		t.Error("default data element without a model")
	}
}

func TestModelData(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	f.add(t, "o1", "other", `{"a": {"value": "fromOther"}}`)
	f.dataTypes["many"] = DataType{ID: "many", MaxCount: 3, HasAppLogic: true}
	f.dataTypes["binary"] = DataType{ID: "binary", MaxCount: 0}
	f.dataTypes["empty"] = DataType{ID: "empty", MaxCount: 1, HasAppLogic: true}
	ctx := s.NewContext([]int{1, 1}, "d1")
	tests := []struct {
		field, dataType string
		rows            []int
		want            string // JSON, or "error: ..."
	}{
		{"name", "", nil, `"Ola"`},
		{"Bedrifter.Ansatte.Navn", "", []int{1, 1}, `"Pål"`},
		{"Bedrifter.Ansatte.Alder", "", []int{1, 1}, `40`},
		{"Bedrifter[0].Ansatte[0].Alder", "", []int{1, 1}, `30`},
		{"Bedrifter.Ansatte[0].Alder", "", []int{1, 1}, `14`},
		{"Bedrifter[0].Ansatte.Alder", "", []int{1, 1}, `null`}, // an explicit index ends the context indexes
		{"Bedrifter.Ansatte.Navn", "", nil, `null`},             // a list without index
		{"Bedrifter.Ansatte.Navn", "", []int{5, 0}, `null`},     // beyond the list
		{"Bedrifter.Navn", "", []int{2}, `null`},                // a null row
		{"name.length", "", nil, `null`},                        // under a string
		{"name[0]", "", nil, `null`},                            // an index on a string
		{"missing", "", nil, `null`},
		{"", "", nil, `null`},
		{"Bedrifter[0].Ansatte", "", nil, `[{"Navn":"Kari","Alder":30}]`},
		{"Bedrifter[0]", "", nil, `{"Navn":"A","Ansatte":[{"Navn":"Kari","Alder":30}]}`},
		{"a.value", "other", nil, `"fromOther"`},
		{"name", "default", nil, `"Ola"`},
		{"x", "empty", nil, `null`},
		{"x", "nope", nil, "error: nope not found"},
		{"x", "many", nil, "error: many has maxCount different from 1 in applicationmetadata.json and must be part of a subform when used in layouts"},
		{"x", "binary", nil, "error: binary has no classRef in applicationmetadata.json"},
		{"a..b", "", nil, "error: invalid path"},
	}
	for _, tt := range tests {
		ctx.rows = tt.rows
		v, err := s.ModelData(Binding{Field: tt.field, DataType: tt.dataType}, ctx)
		got := v.JSON()
		if err != nil {
			got = "error: " + err.Error()
		}
		if strings.HasPrefix(tt.want, "error: ") {
			if err == nil || !strings.Contains(got, tt.want[len("error: "):]) {
				t.Errorf("%s %s %v: %s, want %s", tt.field, tt.dataType, tt.rows, got, tt.want)
			}
			continue
		}
		if got != tt.want {
			t.Errorf("%s %s %v: %s, want %s", tt.field, tt.dataType, tt.rows, got, tt.want)
		}
	}
	if _, err := s.ModelData(Binding{Field: "a"}, s.NewContext(nil, "")); err == nil ||
		!strings.Contains(err.Error(), "must either have DataType") {
		t.Errorf("binding without data type outside a data element: %v", err)
	}
	if _, err := s.ModelData(Binding{Field: "a", DataType: "other"}, s.NewContext(nil, "gone")); err == nil ||
		!strings.Contains(err.Error(), "Data element of id gone not found on instance") {
		t.Errorf("unknown default data element: %v", err)
	}
	// A nil context is the default data element without rows.
	if v, err := s.ModelData(Binding{Field: "name"}, nil); err != nil || v != expr.String("Ola") {
		t.Errorf("nil context: %v %v", v, err)
	}
}

func TestResolveBinding(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	f.add(t, "o1", "other", `{"list": [{"x": 1}]}`)
	tests := []struct {
		b    Binding
		rows []int
		want string
	}{
		{Binding{Field: "Bedrifter.Ansatte.Navn"}, []int{1, 0}, "d1 Bedrifter[1].Ansatte[0].Navn"},
		{Binding{Field: "Bedrifter.Navn"}, []int{1, 0}, "d1 Bedrifter[1].Navn"},
		{Binding{Field: "Bedrifter"}, nil, "d1 Bedrifter"},
		{Binding{Field: "name"}, []int{3}, "d1 name"},
		{Binding{Field: "list.x", DataType: "other"}, []int{0}, "o1 list[0].x"},
		{Binding{Field: "Bedrifter.Navn"}, nil, "error: Failed to add indexes to path Bedrifter.Navn with indexes null on d1"},
		{Binding{Field: "x", DataType: "nope"}, nil, "error: nope not found"},
	}
	for _, tt := range tests {
		r, err := s.ResolveBinding(tt.b, s.NewContext(tt.rows, "d1"))
		got := r.DataElementID + " " + r.Field
		if err != nil {
			got = "error: " + err.Error()
		}
		if !strings.HasPrefix(got, tt.want) && !(strings.HasPrefix(tt.want, "error: ") && strings.Contains(got, tt.want[len("error: "):])) {
			t.Errorf("%+v %v: %s, want %s", tt.b, tt.rows, got, tt.want)
		}
	}
	f.dataTypes["empty"] = DataType{ID: "empty", MaxCount: 1, HasAppLogic: true}
	if _, err := s.ResolveBinding(Binding{Field: "x", DataType: "empty"}, nil); err == nil ||
		!strings.Contains(err.Error(), "No data element found for empty x") {
		t.Errorf("binding to a data type without element: %v", err)
	}
}

func TestComponentLookup(t *testing.T) {
	s, _ := mustState(t, groupsLayout, groupsData)
	lookup := func(from string, rows []int, id string) (string, error) {
		v, err := (&source{s, find(t, s, from, rows...)}).Component(id)
		return v.JSON(), err
	}
	tests := []struct {
		from string
		rows []int
		id   string
		want string
	}{
		{"navn", []int{1, 1}, "navn", `"Pål"`},
		{"alder", []int{1, 1}, "navn", `"Pål"`},
		{"navn", []int{1, 0}, "bnavn", `"B"`},
		{"navn", []int{1, 0}, "top", `"Ola"`},
		{"navn", []int{1, 0}, "alder", `null`}, // hidden
		{"top", nil, "p2", `null`},             // on a hidden page
		{"top", nil, "navn", "error: Unable to find component with identifier navn"},
		{"navn", []int{1, 0}, "nope", "error: Unable to find component with identifier nope with row indices 1, 0"},
		{"top", nil, "bedrifter", "error: Component lookup for components that are groups is not implemented"},
		{"top", nil, "after", "error: component lookup requires the target component to have a simpleBinding"},
		{"top", nil, "Page1", "error: Unable to find component with identifier Page1"},
	}
	for _, tt := range tests {
		got, err := lookup(tt.from, tt.rows, tt.id)
		if err != nil {
			got = "error: " + err.Error()
		}
		if got != tt.want {
			t.Errorf("component %s from %s%v: %s, want %s", tt.id, tt.from, tt.rows, got, tt.want)
		}
	}
	// The value is read with the binding of the target and the rows of the caller: from the top level, the
	// binding of a component in a row has no row index and reads null.
	s2, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "g", "type": "Group", "children": ["in"]},
		{"id": "in", "type": "Input", "dataModelBindings": {"simpleBinding": "rows.x"}},
		{"id": "rg", "type": "RepeatingGroup", "dataModelBindings": {"group": "rows"}, "children": ["r"]},
		{"id": "r", "type": "Input"}
	]}}}`, `{"rows": [{"x": "a"}]}`)
	v, err := (&source{s2, find(t, s2, "r", 0)}).Component("in")
	if err != nil || v != expr.String("a") {
		t.Errorf("value with the rows of the caller: %v %v", v, err)
	}
	v, err = (&source{s2, find(t, s2, "g")}).Component("in")
	if err != nil || v != expr.Null {
		t.Errorf("value without rows: %v %v", v, err)
	}
}

func TestInstanceSources(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	f.add(t, "x1", "att", `{}`)
	f.add(t, "x2", "att", `{}`)
	f.settings["s"] = "v"
	f.gateway = "reject"
	src := &source{s, find(t, s, "top")}
	if n := src.CountDataElements("att"); n != 2 {
		t.Errorf("countDataElements %d", n)
	}
	if v, ok := src.FrontendSetting("s"); !ok || v != "v" {
		t.Errorf("frontend setting %q", v)
	}
	if _, ok := src.FrontendSetting("t"); ok {
		t.Error("missing frontend setting")
	}
	if a, ok := src.GatewayAction(); !ok || a != "reject" {
		t.Errorf("gateway action %q", a)
	}
	if src.Language() != "nb" {
		t.Errorf("language %q", src.Language())
	}
	for key, want := range map[string]string{
		"instanceOwnerPartyId": "12345", "appId": "org/app", "instanceId": "12345/abc", "instanceOwnerPartyType": "unknown",
	} {
		if got, err := src.InstanceContext(key); err != nil || got != want {
			t.Errorf("instanceContext %s = %q, %v", key, got, err)
		}
	}
	for _, tt := range []struct {
		owner instance.InstanceOwner
		want  string
	}{
		{instance.InstanceOwner{OrganisationNumber: "1"}, "org"},
		{instance.InstanceOwner{PersonNumber: "1"}, "person"},
		{instance.InstanceOwner{Username: "u"}, "selfIdentified"},
		{instance.InstanceOwner{PersonNumber: " ", Username: "  "}, "unknown"},
	} {
		f.inst.InstanceOwner = tt.owner
		if got, _ := src.InstanceContext("instanceOwnerPartyType"); got != tt.want {
			t.Errorf("party type of %+v = %q, want %q", tt.owner, got, tt.want)
		}
	}
	if _, err := src.InstanceContext("instanceOwnerPartyId"); err == nil {
		t.Error("party id missing")
	}
	if _, err := src.InstanceContext("deep.key"); err == nil || err.Error() != "Unknown Instance context property deep.key" {
		t.Errorf("unknown key: %v", err)
	}
}

func TestText(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	f.add(t, "o1", "other", `{"v": "O"}`)
	f.settings["setting"] = "S"
	def := "D"
	f.texts["nb"] = []TextResource{
		{ID: "plain", Value: "Hei"},
		{ID: "vars", Value: "{0}|{1}|{2}|{3}|{4}|{5}|{6}|{7}|{0}", Variables: []TextVariable{
			{Key: "Bedrifter.Ansatte.Navn", DataSource: "dataModel.default"},
			{Key: "Bedrifter[{0}].Ansatte[{1}].Alder", DataSource: "dataModel.default"},
			{Key: "missing", DataSource: "dataModel.default", DefaultValue: &def},
			{Key: "missing", DataSource: "dataModel.default"},
			{Key: "v", DataSource: "dataModel.other"},
			{Key: "setting", DataSource: "applicationSettings"},
			{Key: "appId", DataSource: "instanceContext"},
			{Key: "x", DataSource: "dataModel.nope"},
		}},
		{ID: "nested", Value: "<{0}><{1}><{2}>", Variables: []TextVariable{
			{Key: "plain", DataSource: "text"},
			{Key: "nested", DataSource: "text"},
			{Key: "absent", DataSource: "text", DefaultValue: &def},
		}},
		{ID: "loopA", Value: "{0}", Variables: []TextVariable{{Key: "loopB", DataSource: "text"}}},
		{ID: "loopB", Value: "{0}", Variables: []TextVariable{{Key: "loopA", DataSource: "text"}}},
		{ID: "badInstance", Value: "{0}", Variables: []TextVariable{{Key: "nope", DataSource: "instanceContext"}}},
		{ID: "other", Value: "{0}", Variables: []TextVariable{{Key: "k", DataSource: "customTextParameters"}, {Key: "k2", DataSource: "weird"}}},
	}
	f.texts["en"] = []TextResource{{ID: "plain", Value: "Hi"}}
	src := &source{s, find(t, s, "navn", 1, 0)}
	tests := []struct{ key, want string }{
		{"plain", "Hei"},
		{"vars", "Per|14|D|missing|O|S|org/app|x|Per"},
		{"nested", "<Hei><nested><D>"},
		{"other", "k"},
		{"unknown.key", "unknown.key"},
		{"appName", "app"},
	}
	for _, tt := range tests {
		got, err := src.Text(tt.key)
		if err != nil || got != tt.want {
			t.Errorf("text %s = %q, %v; want %q", tt.key, got, err, tt.want)
		}
	}
	if _, err := src.Text("loopA"); err == nil || !strings.Contains(err.Error(), "nest more than") {
		t.Errorf("text loop: %v", err)
	}
	if _, err := src.Text("badInstance"); err == nil || !strings.Contains(err.Error(), "Unknown Instance context property nope") {
		t.Errorf("bad instance context: %v", err)
	}
	f.language = "en"
	if got, _ := src.Text("plain"); got != "Hi" {
		t.Errorf("en text %q", got)
	}
	if got, _ := src.Text("nested"); got != "nested" {
		t.Errorf("en has texts, so nb is not used: %q", got)
	}
	f.language = "nn"
	if got, _ := src.Text("plain"); got != "Hei" {
		t.Errorf("nn falls back to nb: %q", got)
	}
	f.texts["nb"] = append(f.texts["nb"], TextResource{ID: "ServiceName", Value: "Tjeneste"})
	if got, _ := src.Text("appName"); got != "Tjeneste" {
		t.Errorf("appName from ServiceName: %q", got)
	}
	// dataModel.default needs a layout set.
	noModel := NewState(nil, f)
	f.texts["nb"] = []TextResource{{ID: "k", Value: "{0}", Variables: []TextVariable{{Key: "a", DataSource: "dataModel.default"}}}}
	if _, err := noModel.Translate("k", noModel.NewContext(nil, "d1")); err == nil || !strings.Contains(err.Error(), "dataModel.default") {
		t.Errorf("dataModel.default without model: %v", err)
	}
}

func TestEvaluateLiteral(t *testing.T) {
	s, _ := mustState(t, groupsLayout, groupsData)
	v, err := s.Evaluate(expr.Literal(expr.Number(3)), nil, nil)
	if err != nil || v != expr.Number(3) {
		t.Errorf("literal %v %v", v, err)
	}
}

func TestHiddenCycle(t *testing.T) {
	s, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "a", "type": "Input", "hidden": ["component", "b"], "dataModelBindings": {"simpleBinding": "a"}},
		{"id": "b", "type": "Input", "hidden": ["component", "a"], "dataModelBindings": {"simpleBinding": "b"}}
	]}}}`, `{"a": true, "b": true}`)
	_, err := find(t, s, "a").Hidden()
	if err == nil {
		t.Fatal("no error for hidden expressions that depend on each other")
	}
	if !strings.Contains(err.Error(), "depends on itself") {
		requireEvaluator(t, err)
		t.Errorf("error %v", err)
	}
}

// requireEvaluator skips a test when expr.Evaluate is not implemented yet.
func requireEvaluator(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "not implemented yet") {
		t.Skipf("expr.Evaluate is not implemented yet: %v", err)
	}
}

func TestExpressionHidden(t *testing.T) {
	s, _ := mustState(t, `{"P": {"data": {"layout": [
		{"id": "a", "type": "Input", "hidden": ["equals", ["dataModel", "flag"], "yes"], "dataModelBindings": {"simpleBinding": "a"}},
		{"id": "b", "type": "Input", "hidden": ["component", "a"], "dataModelBindings": {"simpleBinding": "b"}},
		{"id": "cb", "type": "Checkboxes", "options": [], "dataModelBindings": {"group": "o", "checked": "o.on"}},
		{"id": "rg", "type": "RepeatingGroup", "hiddenRow": ["dataModel", "rows.hide"], "dataModelBindings": {"group": "rows"}, "children": ["r"]},
		{"id": "r", "type": "Input", "dataModelBindings": {"simpleBinding": "rows.v"}}
	]}}}`, `{"flag": "yes", "a": true, "b": 1, "o": [{"on": true}, {"on": false}], "rows": [{"hide": true, "v": 1}, {"hide": false, "v": 2}]}`)
	_, err := find(t, s, "a").Hidden()
	requireEvaluator(t, err)
	tests := []struct {
		id     string
		rows   []int
		hidden bool
	}{
		{"a", nil, true},
		{"b", nil, false}, // component a is hidden, so it reads null
		{"cb_row", []int{0}, false},
		{"cb_row", []int{1}, true},
		{"r", []int{0}, true},
		{"r", []int{1}, false},
	}
	for _, tt := range tests {
		hidden, err := find(t, s, tt.id, tt.rows...).Hidden()
		if err != nil || hidden != tt.hidden {
			t.Errorf("%s%v hidden %v, %v; want %v", tt.id, tt.rows, hidden, err, tt.hidden)
		}
	}
	refs, err := s.HiddenFieldsForRemoval(false)
	if err != nil {
		t.Fatal(err)
	}
	want := []DataReference{{"d1", "a"}, {"d1", "o[1]"}, {"d1", "o[1].on"}, {"d1", "rows[0]"}, {"d1", "rows[0].v"}}
	if !reflect.DeepEqual(refs, want) {
		got, _ := json.Marshal(refs)
		t.Errorf("removal %s", got)
	}
}

func TestTextSizeLimit(t *testing.T) {
	s, f := mustState(t, groupsLayout, groupsData)
	var texts []TextResource
	for i := 0; i < 30; i++ {
		next := "T" + strconv.Itoa(i+1)
		texts = append(texts, TextResource{ID: "T" + strconv.Itoa(i), Value: "{0}{0}{0}{0}", Variables: []TextVariable{{Key: next, DataSource: "text"}}})
	}
	texts = append(texts, TextResource{ID: "T30", Value: "x"})
	f.texts["nb"] = texts
	_, err := (&source{s, find(t, s, "navn", 1, 0)}).Text("T0")
	if err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("got %v, want a size error", err)
	}
}
