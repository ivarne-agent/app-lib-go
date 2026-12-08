package formdata

import (
	"errors"
	"fmt"
)

// Errors for path lookups and writes, matched with errors.Is. They are carried by a *PathError.
var (
	// ErrNotInSchema is a path the data type's schema does not have.
	ErrNotInSchema = errors.New("not in the schema")
	// ErrNotList is a row index, or a row operation, on something that is not a list.
	ErrNotList = errors.New("not a list")
	// ErrNoRowIndex is a list in the middle of a dotted path that has no row index, neither in the path nor from
	// the context.
	ErrNoRowIndex = errors.New("no row index for list")
	// ErrOutOfRange is a row index beyond the end of the list. A new row is added with AddRow.
	ErrOutOfRange = errors.New("row index out of range")
	// ErrType is a value, or a reader, that does not fit the schema type at the path.
	ErrType = errors.New("type mismatch")
	// ErrNotContainer is a path that goes through a value that cannot have that child: a property name under
	// something that is not an object, such as a string or a list.
	ErrNotContainer = errors.New("not an object or list")
)

// PathError is the error of a path operation. Kind is one of the Err values of this package (and matches with
// errors.Is), Path is the path as the caller wrote it, and DataType names the schema when there is one.
type PathError struct {
	Kind       error
	Path       string
	DataType   string
	Msg        string
	Suggestion string // the closest existing property, when there is one
}

func (e *PathError) Error() string {
	s := fmt.Sprintf("path %q", e.Path)
	switch {
	case errors.Is(e.Kind, ErrNotInSchema) && e.DataType != "":
		s += fmt.Sprintf(" is not in the schema of %q", e.DataType)
	case errors.Is(e.Kind, ErrNotInSchema):
		s += " is not in the schema"
	case errors.Is(e.Kind, ErrPathSyntax):
		return fmt.Sprintf("invalid path %q: %s", e.Path, e.Msg)
	default:
		s += fmt.Sprintf(": %v", e.Kind)
	}
	if e.Msg != "" {
		s += ": " + e.Msg
	}
	if e.Suggestion != "" {
		s += fmt.Sprintf(", did you mean %q?", e.Suggestion)
	}
	return s
}

func (e *PathError) Unwrap() error { return e.Kind }

// softKind reports whether the error is only a "nothing there" for a read when the document is not strict.
func softKind(err error) bool {
	return errors.Is(err, ErrNotInSchema) || errors.Is(err, ErrNoRowIndex) ||
		errors.Is(err, ErrAmbiguous) || errors.Is(err, ErrNotContainer)
}
