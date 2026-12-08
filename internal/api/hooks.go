package api

import (
	"context"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
)

// DataHooks is the seam between the handlers and the app's registered hooks (design/hooks.md). The handlers own the
// request and the Storage calls; the implementation in package app owns the registry, the order of hooks and the
// accessor and mutator the hooks receive.
type DataHooks interface {
	// Instantiated runs after the instance and its initial form data exist in memory and before they are saved.
	// The hooks may change the documents in place.
	Instantiated(ctx context.Context, w DataWork) error
	// DataWritten runs after a patch is applied to the documents in w and before they are saved. The hooks may
	// change the documents in place; the handlers save every document that differs from its previous state.
	DataWritten(ctx context.Context, w DataWork) error
}

// DataWork is the unit of work of one request: the instance, and the form data the request loaded or changed.
type DataWork struct {
	Instance *instance.Instance
	TaskID   string
	Language string
	// Loader fetches a data element that the request has not loaded yet, with the token of the request.
	Loader DataLoader
	// Changed are the data elements this request changed, with their state before and after.
	Changed []ChangedData
}

// ChangedData is one form data element before and after the change of the request.
type ChangedData struct {
	DataElement instance.DataElement
	DataType    string
	Previous    *formdata.Document // nil for a data element created by this request
	Current     *formdata.Document
}

// DataLoader reads data elements of the instance for hooks that reach beyond what the request changed.
type DataLoader interface {
	FormData(ctx context.Context, dataElementID string) (*formdata.Document, error)
	Binary(ctx context.Context, dataElementID string) ([]byte, error)
}

type noHooks struct{}

func (noHooks) Instantiated(context.Context, DataWork) error { return nil }
func (noHooks) DataWritten(context.Context, DataWork) error  { return nil }
