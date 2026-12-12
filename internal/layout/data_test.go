package layout

import (
	"encoding/json"
	"fmt"
	"sort"
	"testing"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
)

// fakeData is a Data for tests: an instance, the form data of its data elements and the app's data types.
type fakeData struct {
	inst      *instance.Instance
	docs      map[string]*formdata.Document
	dataTypes map[string]DataType
	texts     map[string][]TextResource
	settings  map[string]string
	language  string
	gateway   string
	formCalls int
}

func newFakeData() *fakeData {
	return &fakeData{
		inst:      &instance.Instance{ID: "12345/abc", AppID: "org/app", InstanceOwner: instance.InstanceOwner{PartyID: "12345"}},
		docs:      map[string]*formdata.Document{},
		dataTypes: map[string]DataType{},
		texts:     map[string][]TextResource{},
		settings:  map[string]string{},
	}
}

// add adds a data element with form data; maxCount 1 and a form data type unless the type is already known.
func (f *fakeData) add(t testing.TB, id, dataType, data string) {
	t.Helper()
	doc, err := formdata.ParseDocument([]byte(data))
	if err != nil {
		t.Fatalf("form data of %s: %v", id, err)
	}
	f.inst.Data = append(f.inst.Data, instance.DataElement{ID: id, DataType: dataType})
	f.docs[id] = doc
	if _, ok := f.dataTypes[dataType]; !ok {
		f.dataTypes[dataType] = DataType{ID: dataType, MaxCount: 1, HasAppLogic: true}
	}
}

func (f *fakeData) Instance() *instance.Instance { return f.inst }

func (f *fakeData) FormData(id string) (*formdata.Document, error) {
	f.formCalls++
	doc, ok := f.docs[id]
	if !ok {
		return nil, fmt.Errorf("no form data for %s", id)
	}
	return doc, nil
}

func (f *fakeData) DataType(id string) (DataType, bool) {
	dt, ok := f.dataTypes[id]
	return dt, ok
}

func (f *fakeData) TextResources(language string) ([]TextResource, error) {
	return f.texts[language], nil
}

func (f *fakeData) FrontendSettings() map[string]string { return f.settings }
func (f *fakeData) Language() string                    { return f.language }
func (f *fakeData) GatewayAction() string               { return f.gateway }
func (f *fakeData) TimeZone() *time.Location            { return nil }

// pagesFromJSON turns a "layouts" object of a shared test (page name → layout) into pages, in file order.
func pagesFromJSON(t testing.TB, raw json.RawMessage) []Page {
	t.Helper()
	ms, err := members(raw)
	if err != nil {
		t.Fatalf("layouts: %v", err)
	}
	pages := make([]Page, 0, len(ms))
	for _, m := range ms {
		pages = append(pages, Page{Name: m.name, JSON: m.value})
	}
	return pages
}

// mustState parses one layout set "layout" with the data type "default" from the layouts object and binds it to
// a data element "d1" with the data.
func mustState(t testing.TB, layouts, data string) (*State, *fakeData) {
	t.Helper()
	set, err := ParseLayoutSet("layout", "default", pagesFromJSON(t, json.RawMessage(layouts)))
	if err != nil {
		t.Fatalf("ParseLayoutSet: %v", err)
	}
	model, err := NewModel([]*LayoutSet{set}, "")
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	f := newFakeData()
	f.add(t, "d1", "default", data)
	return NewState(model, f), f
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
