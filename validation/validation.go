// Package validation holds the validation issue that data validators return and the frontend renders.
//
// An [Issue] is the Go counterpart of ValidationIssue in Altinn.App.Core and marshals to the JSON the frontend
// reads (docs/m1-reference/exchanges/09-get-bootstrap-form.md): the severity is a number, field is the dotted path
// of the data model field, and the optional properties are left out when empty.
//
// The constructors take a data model path in either syntax, dotted ("soker.adresse[2].gate") or JSON Pointer
// ("/soker/adresse/2/gate"), and always store the dotted spelling, which is what the frontend matches against its
// component bindings:
//
//	validation.Error("verge.fnr", "verge.mangler")
//	validation.Warning("soker.alder", "alder.hoy").WithParams(map[string]string{"max": "120"})
package validation

import (
	"encoding/json"
	"fmt"
	"strconv"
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
	// Field is the dotted path of the data model field, empty when the issue is not about one field.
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
	return Issue{Severity: s, Field: Dotted(path), Code: textKey, CustomTextKey: textKey}
}

// Dotted returns path in the dotted spelling. A numeric JSON Pointer token after a property name is read as a row
// index, as an app writing a field of a repeating group would mean it. A path that does not parse is returned as
// it was written, so a typo shows up in the response instead of disappearing.
func Dotted(path string) string {
	if path == "" {
		return ""
	}
	if path[0] == '/' {
		return dottedFromPointer(path)
	}
	p, err := formdata.ParseDotted(path)
	if err != nil {
		return path
	}
	d, err := p.Dotted()
	if err != nil {
		return path
	}
	return d
}

func dottedFromPointer(path string) string {
	var b strings.Builder
	for i, tok := range strings.Split(path[1:], "/") {
		tok = strings.NewReplacer("~1", "/", "~0", "~").Replace(tok)
		if n, err := strconv.Atoi(tok); err == nil && n >= 0 && strconv.Itoa(n) == tok && i > 0 {
			fmt.Fprintf(&b, "[%d]", n)
			continue
		}
		if tok == "" || strings.ContainsAny(tok, ".[]") || tok == "-" {
			return path
		}
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(tok)
	}
	return b.String()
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

// wire is the JSON form: dataElementId, field, code, description and source are always present, null when empty,
// as in .NET; the rest is left out when empty.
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
	return json.Marshal(wire{i.Severity, ptr(i.DataElementID), ptr(i.Field), i.ComponentID, i.RowIndexes, ptr(i.Code),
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
