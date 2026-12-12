package sharedtests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/layout"
)

// evaluationDir is the shared test data, relative to this package.
var evaluationDir = filepath.Join("..", "..", "testdata", "expression-tests", "evaluation")

const (
	layoutSetName = "layout"
	defaultType   = "default"
	dummyLayout   = `{"$schema":"https://altinncdn.no/toolkits/altinn-app-frontend/4/schemas/json/layout/layout.schema.v1.json",` +
		`"data":{"layout":[{"id":"myParagraph","type":"paragraph"}]}}`
)

// contextSpec is the "context" of a test file.
type contextSpec struct {
	Component     string `json:"component"`
	RowIndices    []int  `json:"rowIndices"`
	CurrentLayout string `json:"currentLayout"`
}

type dataModelEntry struct {
	DataElement struct {
		ID       string `json:"id"`
		DataType string `json:"dataType"`
	} `json:"dataElement"`
	Data json.RawMessage `json:"data"`
}

// scenario is the setup shared by the file formats. Fields that can be malformed stay raw, so that a bad value
// becomes a setup error of the file instead of a failure to read it.
type scenario struct {
	Layouts          json.RawMessage            `json:"layouts"`
	DataModel        json.RawMessage            `json:"dataModel"`
	DataModels       json.RawMessage            `json:"dataModels"`
	Instance         json.RawMessage            `json:"instance"`
	FrontendSettings json.RawMessage            `json:"frontendSettings"`
	TextResources    json.RawMessage            `json:"textResources"`
	GatewayAction    string                     `json:"gatewayAction"`
	ProfileSettings  *struct{ Language string } `json:"profileSettings"`
	Context          *contextSpec               `json:"context"`
	Positional       []json.RawMessage          `json:"positionalArguments"`
}

// contextMode says which context build selects when the scenario has no "context".
type contextMode int

const (
	// contextNone selects no context at all; the caller reads state.Contexts itself.
	contextNone contextMode = iota
	// contextFirstPage selects the first page context, as the functions tests do.
	contextFirstPage
	// contextNoComponent selects a context without component, as .NET does with a null context.
	contextNoComponent
)

// built is a scenario that is ready to evaluate expressions.
type built struct {
	state      *layout.State
	context    *layout.Context
	positional []expr.Value
}

// fakeData implements layout.Data.
type fakeData struct {
	inst     *instance.Instance
	docs     map[string]*formdata.Document
	types    map[string]layout.DataType
	texts    []layout.TextResource
	settings map[string]string
	language string
	gateway  string
}

func (f *fakeData) Instance() *instance.Instance { return f.inst }

func (f *fakeData) FormData(id string) (*formdata.Document, error) {
	if d, ok := f.docs[id]; ok {
		return d, nil
	}
	return nil, fmt.Errorf("no form data for data element %q", id)
}

func (f *fakeData) DataType(id string) (layout.DataType, bool) {
	dt, ok := f.types[id]
	return dt, ok
}

func (f *fakeData) TextResources(language string) ([]layout.TextResource, error) {
	if language != f.language {
		return nil, nil
	}
	return f.texts, nil
}

func (f *fakeData) FrontendSettings() map[string]string { return f.settings }
func (f *fakeData) Language() string                    { return f.language }
func (f *fakeData) GatewayAction() string               { return f.gateway }
func (f *fakeData) TimeZone() *time.Location            { return time.UTC }

// panicError is a panic recovered while running code under test. It never matches an expected failure.
type panicError struct{ value any }

func (p panicError) Error() string { return fmt.Sprintf("panic: %v", p.value) }

// safely runs f and turns a panic into a panicError.
func safely[T any](f func() (T, error)) (v T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = panicError{r}
		}
	}()
	return f()
}

// build sets up state, context and positional arguments.
func (sc *scenario) build(mode contextMode) (*built, error) {
	return safely(func() (*built, error) { return sc.buildUnsafe(mode) })
}

func (sc *scenario) buildUnsafe(mode contextMode) (*built, error) {
	language := "nb"
	if sc.ProfileSettings != nil && sc.ProfileSettings.Language != "" {
		language = sc.ProfileSettings.Language
	}
	data := &fakeData{
		docs:     map[string]*formdata.Document{},
		types:    map[string]layout.DataType{},
		language: language,
		gateway:  sc.GatewayAction,
		settings: map[string]string{},
	}

	inst := &instance.Instance{}
	if isPresent(sc.Instance) {
		if err := json.Unmarshal(sc.Instance, inst); err != nil {
			return nil, fmt.Errorf("instance: %w", err)
		}
	}
	data.inst = inst

	var dataTypes []string
	addElement := func(id, dataType string, raw json.RawMessage) error {
		if dataType == "" {
			dataType = defaultType
		}
		if id == "" {
			id = fmt.Sprintf("00000000-0000-4000-8000-%012d", len(inst.Data)+1)
		}
		doc, err := formdata.ParseDocument(raw)
		if err != nil {
			return fmt.Errorf("data model of %s: %w", id, err)
		}
		inst.Data = append(inst.Data, instance.DataElement{ID: id, DataType: dataType})
		data.docs[id] = doc
		if _, ok := data.types[dataType]; !ok {
			data.types[dataType] = layout.DataType{ID: dataType, MaxCount: 1, HasAppLogic: true}
			dataTypes = append(dataTypes, dataType)
		}
		return nil
	}

	if isPresent(sc.DataModels) {
		var entries []dataModelEntry
		if err := json.Unmarshal(sc.DataModels, &entries); err != nil {
			return nil, fmt.Errorf("dataModels: %w", err)
		}
		for _, e := range entries {
			if err := addElement(e.DataElement.ID, e.DataElement.DataType, e.Data); err != nil {
				return nil, err
			}
		}
	} else {
		raw := sc.DataModel
		if !isPresent(raw) {
			raw = json.RawMessage(`{}`)
		}
		if err := addElement("", defaultType, raw); err != nil {
			return nil, err
		}
	}
	if len(dataTypes) == 0 {
		dataTypes = append(dataTypes, defaultType)
	}

	if isPresent(sc.FrontendSettings) {
		if err := json.Unmarshal(sc.FrontendSettings, &data.settings); err != nil {
			return nil, fmt.Errorf("frontendSettings: %w", err)
		}
	}
	if isPresent(sc.TextResources) {
		if err := json.Unmarshal(sc.TextResources, &data.texts); err != nil {
			return nil, fmt.Errorf("textResources: %w", err)
		}
	}

	var positional []expr.Value
	if sc.Positional != nil {
		positional = make([]expr.Value, 0, len(sc.Positional))
		for _, raw := range sc.Positional {
			v, err := positionalValue(raw)
			if err != nil {
				return nil, err
			}
			positional = append(positional, v)
		}
	}

	model, err := buildModel(sc.Layouts, dataTypes[0])
	if err != nil {
		return nil, err
	}
	state := layout.NewState(model, data)
	b := &built{state: state, positional: positional}

	if mode == contextNone {
		return b, nil
	}
	if sc.Context != nil {
		ctx, err := state.FindContext(sc.Context.Component, sc.Context.RowIndices, "")
		if err != nil {
			return nil, err
		}
		if ctx == nil {
			return nil, fmt.Errorf("context: component %q not found", sc.Context.Component)
		}
		b.context = ctx
	} else if mode == contextFirstPage {
		ctxs, err := state.Contexts()
		if err != nil {
			return nil, err
		}
		if len(ctxs) > 0 {
			b.context = ctxs[0]
		}
	}
	if b.context == nil {
		// .NET passes a null context here; use one without a component.
		id, _ := state.DefaultDataElementID()
		b.context = state.NewContext(nil, id)
	}
	return b, nil
}

func isPresent(raw json.RawMessage) bool {
	return len(raw) > 0 && !bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func positionalValue(raw json.RawMessage) (expr.Value, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return expr.Undefined, err
	}
	switch x := v.(type) {
	case string:
		return expr.String(x), nil
	case float64:
		return expr.Number(x), nil
	case bool:
		return expr.Bool(x), nil
	case nil:
		return expr.Null, nil
	}
	return expr.Undefined, fmt.Errorf("positional argument %s: only scalars are supported", raw)
}

// buildModel makes the layout set "layout" from layouts, an object of page name to layout file in file order.
// Without layouts it is a dummy layout, so that data model lookups work.
func buildModel(layouts json.RawMessage, defaultDataType string) (*layout.Model, error) {
	pages := []layout.Page{{Name: "page", JSON: []byte(dummyLayout)}}
	if isPresent(layouts) {
		var err error
		if pages, err = orderedPages(layouts); err != nil {
			return nil, fmt.Errorf("layouts: %w", err)
		}
	}
	set, err := layout.ParseLayoutSet(layoutSetName, defaultDataType, pages)
	if err != nil {
		return nil, err
	}
	return layout.NewModel([]*layout.LayoutSet{set}, layoutSetName)
}

// orderedPages reads a JSON object into pages, keeping the order of its properties.
func orderedPages(raw json.RawMessage) ([]layout.Page, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("expected an object")
	}
	var pages []layout.Page
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, _ := keyTok.(string)
		var page json.RawMessage
		if err := dec.Decode(&page); err != nil {
			return nil, err
		}
		pages = append(pages, layout.Page{Name: name, JSON: page})
	}
	return pages, nil
}
