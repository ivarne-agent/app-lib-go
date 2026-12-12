package validate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/layout"
)

const elementID = "00000000-0000-4000-8000-000000000001"

// fakeData is a layout.Data with one data element of the type "default".
type fakeData struct {
	inst  *instance.Instance
	doc   *formdata.Document
	texts []layout.TextResource
}

func (f *fakeData) Instance() *instance.Instance { return f.inst }
func (f *fakeData) FormData(id string) (*formdata.Document, error) {
	if id != elementID {
		return nil, fmt.Errorf("no form data for %s", id)
	}
	return f.doc, nil
}
func (f *fakeData) DataType(id string) (layout.DataType, bool) {
	return layout.DataType{ID: id, MaxCount: 1, HasAppLogic: true}, id == "default"
}
func (f *fakeData) TextResources(language string) ([]layout.TextResource, error) {
	if language != "nb" {
		return nil, nil
	}
	return f.texts, nil
}
func (f *fakeData) FrontendSettings() map[string]string { return nil }
func (f *fakeData) Language() string                    { return "nb" }
func (f *fakeData) GatewayAction() string               { return "" }
func (f *fakeData) TimeZone() *time.Location            { return nil }

// newState parses layouts (an object of page name to layout, in file order) as the layout set "form" of the data
// type "default" and binds it to data. texts are the nb texts.
func newState(t *testing.T, layouts, data string, texts ...layout.TextResource) *layout.State {
	t.Helper()
	pages, err := orderedPages([]byte(layouts))
	if err != nil {
		t.Fatalf("layouts: %v", err)
	}
	set, err := layout.ParseLayoutSet("form", "default", pages)
	if err != nil {
		t.Fatalf("ParseLayoutSet: %v", err)
	}
	model, err := layout.NewModel([]*layout.LayoutSet{set}, "")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := formdata.ParseDocument([]byte(data))
	if err != nil {
		t.Fatalf("data: %v", err)
	}
	f := &fakeData{
		inst: &instance.Instance{ID: "1337/fa0678ad-960d-4307-aba2-ba29c9804c9d", AppID: "org/app",
			Data: []instance.DataElement{{ID: elementID, DataType: "default"}}},
		doc:   doc,
		texts: texts,
	}
	return layout.NewState(model, f)
}

func orderedPages(raw []byte) ([]layout.Page, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var pages []layout.Page
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var page json.RawMessage
		if err := dec.Decode(&page); err != nil {
			return nil, err
		}
		pages = append(pages, layout.Page{Name: tok.(string), JSON: page})
	}
	return pages, nil
}
