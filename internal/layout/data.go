package layout

import (
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
)

// Binding is a data model binding of a component. DataType is "" when the binding names none, which means the
// data element of the context.
type Binding struct {
	Field    string `json:"field"`
	DataType string `json:"dataType,omitempty"`
}

// NamedBinding is a binding with its name in dataModelBindings, such as "simpleBinding" or "group".
type NamedBinding struct {
	Name    string
	Binding Binding
}

// DataReference is a field of one data element, with all row indexes written out.
type DataReference struct {
	DataElementID string
	Field         string
}

// DataType is what the layout engine needs to know about a data type of the app.
type DataType struct {
	ID       string
	MaxCount int
	// HasAppLogic is true for a form data type (appLogic.classRef in .NET terms).
	HasAppLogic bool
}

// TextResource is one text of a text resource file, in the language it was read for.
type TextResource struct {
	ID        string         `json:"id"`
	Value     string         `json:"value"`
	Variables []TextVariable `json:"variables,omitempty"`
}

// TextVariable fills the placeholder {n} of a text, n being its position in Variables. DataSource is
// "dataModel.<dataType>" ("dataModel.default" for the data type of the layout set), "instanceContext",
// "applicationSettings", "text" or "customTextParameters". DefaultValue is nil when the variable has none.
type TextVariable struct {
	Key          string  `json:"key"`
	DataSource   string  `json:"dataSource"`
	DefaultValue *string `json:"defaultValue,omitempty"`
}

// Data is what the layout engine reads from the surroundings; the HTTP layer and tests both implement it.
type Data interface {
	// Instance is the instance the contexts are generated for. It is not changed.
	Instance() *instance.Instance
	// FormData is the form data of one data element.
	FormData(dataElementID string) (*formdata.Document, error)
	// DataType describes a data type of the app; ok is false for a type the app does not have.
	DataType(id string) (DataType, bool)
	// TextResources are the texts of a language, nil when the language has none.
	TextResources(language string) ([]TextResource, error)
	// FrontendSettings are the frontend settings of the app.
	FrontendSettings() map[string]string
	// Language is the language of the user; "" means "nb".
	Language() string
	// GatewayAction is the action a gateway is evaluated for; "" means none.
	GatewayAction() string
	// TimeZone is the time zone of the user. It may be nil.
	TimeZone() *time.Location
}
