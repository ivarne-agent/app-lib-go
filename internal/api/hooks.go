package api

import (
	"context"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/validation"
)

// DataHooks is the seam between the handlers and the app's registered hooks (design/hooks.md). The handlers own the
// request and the Storage calls; the implementation in package app owns the registry, the order of hooks and the
// accessor and mutator the hooks receive.
type DataHooks interface {
	// Instantiated runs after the instance and its initial form data are created and before the hooks' changes are
	// saved. The hooks may change the documents of w.Changed in place; the rest of what they did is the outcome.
	Instantiated(ctx context.Context, w DataWork) (DataOutcome, error)
	// DataWritten runs after a patch is applied to the documents in w and before they are saved. The hooks may
	// change the documents in place; the handlers save every document that differs from its previous state, then
	// carry out the outcome.
	DataWritten(ctx context.Context, w DataWork) (DataOutcome, error)
	// Validate runs the app's validators. With no w.Changed it runs all of them for the task, otherwise those
	// the changes concern. A validator whose source wants rejects does not run; a nil wants accepts every source.
	Validate(ctx context.Context, w DataWork, wants func(source string) bool) (ValidatorRun, error)
}

// ValidatorRun is what the app's validators found: the sources of the validators that ran, in order, and their
// issues, each with its Source set to one of them. A source without issues ran and found nothing.
type ValidatorRun struct {
	Sources []string
	Issues  []validation.Issue
}

// DataOutcome is what the hooks of a request did to the instance besides changing the documents of
// DataWork.Changed in place. The handler carries it out when it saves: first the changed documents (DataWork.Changed
// and Changed below, each when it differs from its previous state), then Added, Updated and Removed. A data element
// in Removed is not saved even when it is also in a Changed list.
type DataOutcome struct {
	// Changed are documents of data elements outside DataWork.Changed that a hook loaded and changed.
	Changed []ChangedData
	// Added are data elements to create. Document is set for form data, Content for binary data.
	Added []AddedData
	// Updated are new contents for existing binary data elements.
	Updated []UpdatedBinary
	// Removed are the ids of existing data elements to delete.
	Removed []string
}

// Empty reports whether the hooks did nothing beyond changing the documents of DataWork.Changed in place.
func (o DataOutcome) Empty() bool {
	return len(o.Changed) == 0 && len(o.Added) == 0 && len(o.Updated) == 0 && len(o.Removed) == 0
}

// AddedData is a data element a hook asked for. TempID is the request-local id (pending-N) the hook was given; the
// handler replaces it with the id Storage assigns.
type AddedData struct {
	TempID, DataType, ContentType, Filename string
	Document                                *formdata.Document // form data, nil for binary
	Content                                 []byte             // binary, nil for form data
}

// UpdatedBinary is new content for an existing binary data element.
type UpdatedBinary struct {
	ID, ContentType string
	Content         []byte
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
	// Elements are the data elements this request created, deleted or retagged without changing form data: an
	// upload, a delete, a tag change. A request with Elements and no Changed is still incremental: validators of
	// form data that did not change do not run.
	Elements []ElementChange
	// Docs makes documents of a data type for hooks, with the schema attached. Nil leaves documents as they are.
	Docs DocumentSource
}

// DocumentSource gives hooks form data documents of a data type with the schema of the data type attached, so that
// coercion, completion, CheckShape and strict mode apply to them like to a document the runtime loaded.
type DocumentSource interface {
	// New returns an empty, complete document of the data type. It fails for a data type that is not form data.
	New(dataType string) (*formdata.Document, error)
	// Adopt attaches the schema of the data type to a document an app built and makes it strict as configured. It
	// fails when the data type is not form data, when the document already has another schema, or when its
	// content does not fit the schema.
	Adopt(dataType string, doc *formdata.Document) error
}

// ChangedData is one form data element before and after the change of the request.
type ChangedData struct {
	DataElement instance.DataElement
	DataType    string
	Previous    *formdata.Document // nil for a data element created by this request
	Current     *formdata.Document
}

// ElementKind is what a request did to a data element as a whole.
type ElementKind int

// Values of ElementKind.
const (
	ElementCreated ElementKind = iota + 1
	ElementDeleted
	ElementTagsChanged
)

// ElementChange is one data element a request created, deleted or retagged. For a deletion DataElement is the
// element as it was; it is no longer on DataWork.Instance once the request has saved.
type ElementChange struct {
	DataElement instance.DataElement
	DataType    string
	Kind        ElementKind
}

// Incremental reports whether the work describes a change, so that validation runs incrementally, rather than a
// request that validates the whole task.
func (w DataWork) Incremental() bool { return len(w.Changed) > 0 || len(w.Elements) > 0 }

// UploadedFile is an upload for the app's file analysers and validators, after the built-in checks.
type UploadedFile struct {
	DataType    string
	Filename    string
	ContentType string
	Content     []byte
	Language    string
	// Analysers and Validators are the enabledFileAnalysers and enabledFileValidators of the data type, in order.
	Analysers, Validators []string
}

// FileChecker is implemented by hooks that run file analysers and validators on an upload. A DataHooks without it
// accepts every upload that passes the built-in checks.
type FileChecker interface {
	// CheckFile runs the analysers, then the validators, of f. It returns nil when the upload may be stored,
	// otherwise the issues of the validators that refused it, each with its Source set. An error is a failure of a
	// hook, not a refusal.
	CheckFile(ctx context.Context, f UploadedFile) ([]validation.Issue, error)
}

// DataLoader reads data elements of the instance for hooks that reach beyond what the request changed.
type DataLoader interface {
	FormData(ctx context.Context, dataElementID string) (*formdata.Document, error)
	Binary(ctx context.Context, dataElementID string) ([]byte, error)
}

type noHooks struct{}

func (noHooks) Instantiated(context.Context, DataWork) (DataOutcome, error) {
	return DataOutcome{}, nil
}
func (noHooks) DataWritten(context.Context, DataWork) (DataOutcome, error) { return DataOutcome{}, nil }
func (noHooks) Validate(context.Context, DataWork, func(string) bool) (ValidatorRun, error) {
	return ValidatorRun{}, nil
}
