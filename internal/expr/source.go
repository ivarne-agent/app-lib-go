package expr

import "time"

// Source supplies what expression functions read from outside the expression. An implementation is bound to one
// component context (row indexes and default data element), so the lookups take no context argument. An error
// from a Source method ends the evaluation and is returned from Evaluate unchanged.
type Source interface {
	// DataModel reads a field for the dataModel function. dataType is "" when the expression names none, which
	// means the data element of the context. A field with nothing at it is Null.
	DataModel(field, dataType string) (Value, error)
	// Component reads the value of the simpleBinding of the component with the id, closest to the context, for
	// the component function. A hidden component gives Null.
	Component(id string) (Value, error)
	// CountDataElements is the number of data elements of the data type on the instance.
	CountDataElements(dataType string) int
	// InstanceContext reads instanceOwnerPartyId, appId, instanceId or instanceOwnerPartyType. Any other key is
	// an error.
	InstanceContext(key string) (string, error)
	// FrontendSetting reads a key of the app's frontend settings; ok is false when the key is not set.
	FrontendSetting(key string) (value string, ok bool)
	// Text translates a text resource key in the language of the user, with its variables replaced. A key
	// without a text resource is returned as it is.
	Text(key string) (string, error)
	// Language is the language of the user, such as "nb".
	Language() string
	// GatewayAction is the action a gateway is evaluated for; ok is false outside a gateway.
	GatewayAction() (action string, ok bool)
	// TimeZone is the zone formatDate shows a timestamp that has an offset in. Nil keeps the offset of the
	// timestamp.
	TimeZone() *time.Location
}
