// Package validation holds the validation issue that data validators return and the frontend renders.
//
// An [Issue] is the Go counterpart of ValidationIssue in Altinn.App.Core and marshals to the JSON the frontend
// reads (docs/m1-reference/exchanges/09-get-bootstrap-form.md): the severity is a number, field is the dotted path
// of the data model field, and the optional properties are left out when empty.
//
// The constructors take a data model path in either syntax, dotted ("soker.adresse[2].gate") or JSON Pointer
// ("/soker/adresse/2/gate"), and keep it as written. The frontend matches the dotted spelling against its
// component bindings, so an issue is sent with the dotted path whichever syntax the app used. A pointer token that
// looks like a number cannot be converted without the document, see [Issue.NeedsResolve]:
//
//	validation.Error("verge.fnr", "verge.mangler")
//	validation.Warning("soker.alder", "alder.hoy").WithParams(map[string]string{"max": "120"})
package validation

import (
	"encoding/json"
	"errors"
	"strings"

	"altinn.studio/app-lib-go/formdata"
)

// Severity is the severity of an issue. The values are the numbers of ValidationIssueSeverity in .NET, which
// is also what the frontend expects on the wire.
type Severity int

// Values of Severity.
const (
	SeverityUnspecified   Severity = 0
	SeverityError         Severity = 1 // blocks moving to the next task
	SeverityWarning       Severity = 2
	SeverityInformational Severity = 3
	SeverityFixed         Severity = 4 // obsolete in .NET, kept so a value from Storage or the frontend round-trips
	SeveritySuccess       Severity = 5
)

// String returns the .NET name of the severity.
func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "Error"
	case SeverityWarning:
		return "Warning"
	case SeverityInformational:
		return "Informational"
	case SeverityFixed:
		return "Fixed"
	case SeveritySuccess:
		return "Success"
	}
	return "Unspecified"
}

// Issue is one validation message about the data of an instance.
//
// Validators normally build it with [Error], [Warning] or [Info] and leave DataElementID and Source empty:
// the runtime fills in the data element a data type validator ran for, and the source that identifies the
// validator (the .NET service does the same, and a source set by the app is an error there from v9).
type Issue struct {
	Severity Severity
	// DataElementID is the data element the issue belongs to, empty for an issue about the task as a whole.
	DataElementID string
	// Field is the path of the data model field as the validator wrote it, dotted or JSON Pointer, empty when the
	// issue is not about one field. It is sent to the frontend in the dotted spelling.
	Field string
	// ComponentID is the layout component the issue should show on, when it cannot be found from Field.
	ComponentID string
	// RowIndexes are the row indexes of Field when it is inside repeating groups, outermost first.
	RowIndexes []int
	// Code is a short machine readable code. The constructors set it to the text key.
	Code string
	// Description is a ready made text. Prefer a text key: the frontend looks it up in the app's texts, in
	// the language of the user.
	Description string
	// Source is set by the runtime and names the validator.
	Source string
	// NoIncrementalUpdates tells the frontend to refetch all validation instead of merging this source.
	NoIncrementalUpdates bool
	// CustomTextKey is the key in the app's text resources.
	CustomTextKey string
	// CustomTextParameters fill the {0}-style variables of the text, by name.
	CustomTextParameters map[string]string
}

// Error returns an issue that blocks the user from moving on. path is the data model path of the field, in
// either syntax, or empty. textKey is looked up in the app's text resources and is also the issue code.
func Error(path, textKey string) Issue { return newIssue(SeverityError, path, textKey) }

// Warning returns an issue the user can move on from. See [Error].
func Warning(path, textKey string) Issue { return newIssue(SeverityWarning, path, textKey) }

// Info returns an informational issue. See [Error].
func Info(path, textKey string) Issue { return newIssue(SeverityInformational, path, textKey) }

func newIssue(s Severity, path, textKey string) Issue {
	return Issue{Severity: s, Field: path, Code: textKey, CustomTextKey: textKey}
}

// NeedsResolve reports whether Field is a JSON Pointer with a token that looks like a number ("/years/2020/sum"),
// which is a row index or a property name depending on the data and the schema. The issue keeps the path as the
// app wrote it until the runtime has resolved it against the document: set Field to the dotted spelling of
// formdata.Document.Resolve(i.Field) when this is true. Until then the issue marshals with the raw pointer, never
// with a guess.
func (i Issue) NeedsResolve() bool {
	if !strings.HasPrefix(i.Field, "/") {
		return false
	}
	p, err := formdata.ParsePointer(i.Field)
	if err != nil {
		return false
	}
	_, err = p.Dotted()
	return errors.Is(err, formdata.ErrAmbiguous)
}

// wireField is the field as the frontend gets it: the dotted spelling. A dotted path is sent as written. A
// JSON Pointer without a number-like token is converted. A path that cannot be converted (an ambiguous token that
// is not resolved yet, an invalid escape, a typo) is sent as written, so it shows up in the response.
func (i Issue) wireField() string {
	if !strings.HasPrefix(i.Field, "/") {
		return i.Field
	}
	p, err := formdata.ParsePointer(i.Field)
	if err != nil {
		return i.Field
	}
	d, err := p.Dotted()
	if err != nil {
		return i.Field
	}
	return d
}

// WithDescription returns a copy of i with a ready made description.
func (i Issue) WithDescription(text string) Issue { i.Description = text; return i }

// WithCode returns a copy of i with another machine readable code.
func (i Issue) WithCode(code string) Issue { i.Code = code; return i }

// WithParams returns a copy of i with the parameters of its text.
func (i Issue) WithParams(params map[string]string) Issue { i.CustomTextParameters = params; return i }

// WithComponent returns a copy of i that shows on a layout component.
func (i Issue) WithComponent(id string) Issue { i.ComponentID = id; return i }

// WithRows returns a copy of i for a field inside repeating groups, with the row index of each level.
func (i Issue) WithRows(indexes ...int) Issue { i.RowIndexes = indexes; return i }

// OnElement returns a copy of i for the given data element. A task validator uses it for the element the issue
// is about; a data type validator does not need it.
func (i Issue) OnElement(dataElementID string) Issue { i.DataElementID = dataElementID; return i }

// wire is the JSON form: dataElementId, field, code and description are always present, null when empty, as in
// .NET; source is always present too, as an empty string when unset; the rest is left out when empty.
type wire struct {
	Severity             Severity          `json:"severity"`
	DataElementID        *string           `json:"dataElementId"`
	Field                *string           `json:"field"`
	ComponentID          string            `json:"componentId,omitempty"`
	RowIndexes           []int             `json:"rowIndexes,omitempty"`
	Code                 *string           `json:"code"`
	Description          *string           `json:"description"`
	Source               string            `json:"source"`
	NoIncrementalUpdates bool              `json:"noIncrementalUpdates,omitempty"`
	CustomTextKey        string            `json:"customTextKey,omitempty"`
	CustomTextParameters map[string]string `json:"customTextParameters,omitempty"`
}

func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// MarshalJSON implements json.Marshaler.
func (i Issue) MarshalJSON() ([]byte, error) {
	return json.Marshal(wire{i.Severity, ptr(i.DataElementID), ptr(i.wireField()), i.ComponentID, i.RowIndexes, ptr(i.Code),
		ptr(i.Description), i.Source, i.NoIncrementalUpdates, i.CustomTextKey, i.CustomTextParameters})
}

// UnmarshalJSON implements json.Unmarshaler.
func (i *Issue) UnmarshalJSON(b []byte) error {
	var w wire
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	*i = Issue{w.Severity, str(w.DataElementID), str(w.Field), w.ComponentID, w.RowIndexes, str(w.Code),
		str(w.Description), w.Source, w.NoIncrementalUpdates, w.CustomTextKey, w.CustomTextParameters}
	return nil
}
