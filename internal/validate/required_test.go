package validate

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/validation"
)

// issueSummary is what the table tests compare: field, component, rows and binding name.
func issueSummary(issues []validation.Issue) []string {
	out := make([]string, 0, len(issues))
	for _, i := range issues {
		out = append(out, fmt.Sprintf("%s %s %v %s", i.Field, i.ComponentID, i.RowIndexes, i.CustomTextParameters["bindingName"]))
	}
	return out
}

func TestRequired(t *testing.T) {
	tests := []struct {
		name, layouts, data string
		want                []string
	}{
		{
			name: "hidden component",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "a", "type": "Input", "required": true, "hidden": true, "dataModelBindings": {"simpleBinding": "a"}},
				{"id": "b", "type": "Input", "required": true, "hidden": ["equals", ["dataModel", "c"], "hide"], "dataModelBindings": {"simpleBinding": "b"}},
				{"id": "c", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "c"}}
			]}}}`,
			data: `{"a": null, "b": null, "c": "show"}`,
			want: []string{"b b [] simpleBinding"},
		},
		{
			name: "hidden page",
			layouts: `{
				"Page1": {"data": {"hidden": true, "layout": [
					{"id": "a", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "a"}}]}},
				"Page2": {"data": {"layout": [
					{"id": "b", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "b"}}]}}
			}`,
			data: `{}`,
			want: []string{"b b [] simpleBinding"},
		},
		{
			name: "hidden group",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "g", "type": "Group", "hidden": true, "children": ["a"]},
				{"id": "a", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "a"}}
			]}}}`,
			data: `{}`,
			want: []string{},
		},
		{
			name: "repeating group rows",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "people", "type": "RepeatingGroup", "dataModelBindings": {"group": "people"}, "children": ["name", "pets"],
				 "hiddenRow": ["equals", ["dataModel", "people.skip"], true]},
				{"id": "name", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "people.name"}},
				{"id": "pets", "type": "RepeatingGroup", "dataModelBindings": {"group": "people.pets"}, "children": ["pet"]},
				{"id": "pet", "type": "Input", "required": ["equals", ["dataModel", "people.name"], "Kari"], "dataModelBindings": {"simpleBinding": "people.pets.name"}}
			]}}}`,
			data: `{"people": [
				{"name": null, "pets": [{"name": null}]},
				{"name": "Kari", "pets": [{"name": "Fido"}, {"name": ""}]},
				{"name": null, "skip": true},
				{"name": ""}
			]}`,
			want: []string{
				"people[0].name name [0] simpleBinding",
				"people[1].pets[1].name pet [1 1] simpleBinding",
				"people[3].name name [3] simpleBinding",
			},
		},
		{
			name: "whitespace string and other values",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "ws", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "ws"}},
				{"id": "nbsp", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "nbsp"}},
				{"id": "text", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "text"}},
				{"id": "zero", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "zero"}},
				{"id": "no", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "no"}},
				{"id": "obj", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "obj"}},
				{"id": "missing", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "missing"}},
				{"id": "optional", "type": "Input", "dataModelBindings": {"simpleBinding": "optional"}}
			]}}}`,
			data: `{"ws": " \t\n", "nbsp": " ", "text": " x ", "zero": 0, "no": false, "obj": {}, "optional": null}`,
			want: []string{"ws ws [] simpleBinding", "nbsp nbsp [] simpleBinding", "missing missing [] simpleBinding"},
		},
		{
			name: "empty list",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "empty", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "empty"}},
				{"id": "full", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "full"}}
			]}}}`,
			data: `{"empty": [], "full": ["a"]}`,
			want: []string{"empty empty [] simpleBinding"},
		},
		{
			name: "several bindings",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "addr", "type": "Address", "required": true, "dataModelBindings": {
					"address": "a.street", "zipCode": "a.zip", "postPlace": "a.place", "careOf": "a.co"}}
			]}}}`,
			data: `{"a": {"street": "Gata 1", "zip": null, "place": " "}}`,
			want: []string{"a.zip addr [] zipCode", "a.place addr [] postPlace", "a.co addr [] careOf"},
		},
		{
			name: "children before parent",
			layouts: `{"Page1": {"data": {"layout": [
				{"id": "parent", "type": "Group", "children": ["child"], "required": true, "dataModelBindings": {"simpleBinding": "p"}},
				{"id": "child", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": "c"}}
			]}}}`,
			data: `{}`,
			want: []string{"c child [] simpleBinding", "p parent [] simpleBinding"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues, err := Required(newState(t, tt.layouts, tt.data))
			if err != nil {
				t.Fatal(err)
			}
			if got := issueSummary(issues); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestRequiredIssue(t *testing.T) {
	layouts := `{"Side1": {"data": {"layout": [
		{"id": "people", "type": "RepeatingGroup", "dataModelBindings": {"group": "people"}, "children": ["name", "age"]},
		{"id": "name", "type": "Input", "required": true, "textResourceBindings": {"title": "name.title"},
		 "dataModelBindings": {"simpleBinding": "people.name"}},
		{"id": "age", "type": "Input", "required": true, "textResourceBindings": {"title": ["text", "age.title"]},
		 "dataModelBindings": {"simpleBinding": "people.age"}}
	]}}}`
	texts := []layout.TextResource{
		{ID: "Side1", Value: "Første side"},
		{ID: "name.title", Value: "Navn på {0}", Variables: []layout.TextVariable{{Key: "people.age", DataSource: "dataModel.default"}}},
	}
	state := newState(t, layouts, `{"people": [{"name": " ", "age": null}]}`, texts...)
	issues, err := Required(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 2 {
		t.Fatalf("%d issues: %+v", len(issues), issues)
	}
	issues[0].Source = SourceRequired
	b, err := json.Marshal(issues[0])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"severity":1,"dataElementId":"` + elementID + `","field":"people[0].name","componentId":"name",` +
		`"rowIndexes":[0],"code":"required","description":null,"source":"Required",` +
		`"customTextKey":"validation_errors.required","customTextParameters":{"bindingName":"simpleBinding",` +
		`"componentId":"name","componentTitle":"Navn på people.age","field":"people[0].name","layoutId":"form",` +
		`"pageId":"Side1","pageName":"Første side"}}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
	// A title that is an expression gives no componentTitle.
	if _, ok := issues[1].CustomTextParameters["componentTitle"]; ok {
		t.Errorf("componentTitle for an expression title: %v", issues[1].CustomTextParameters)
	}
	// The row indexes of an issue are its own.
	issues[0].RowIndexes[0] = 7
	again, err := Required(state)
	if err != nil || again[0].RowIndexes[0] != 0 {
		t.Errorf("row indexes are shared with the context: %v %v", again, err)
	}
}

func TestRequiredWithoutModel(t *testing.T) {
	issues, err := Required(layout.NewState(nil, &fakeData{}))
	if err != nil || issues != nil {
		t.Errorf("got %v, %v", issues, err)
	}
}

func TestRequiredErrors(t *testing.T) {
	tests := []struct{ name, layouts string }{
		{"required expression fails", `{"P": {"data": {"layout": [
			{"id": "a", "type": "Input", "required": ["nope"], "dataModelBindings": {"simpleBinding": "a"}}]}}}`},
		{"hidden expression fails", `{"P": {"data": {"layout": [
			{"id": "a", "type": "Input", "hidden": ["equals", 1], "dataModelBindings": {"simpleBinding": "a"}}]}}}`},
		{"unknown data type", `{"P": {"data": {"layout": [
			{"id": "a", "type": "Input", "required": true, "dataModelBindings": {"simpleBinding": {"field": "a", "dataType": "other"}}}]}}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Required(newState(t, tt.layouts, `{}`)); err == nil {
				t.Error("no error")
			}
		})
	}
}
