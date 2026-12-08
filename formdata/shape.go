package formdata

import (
	"errors"
	"fmt"
	"strconv"
)

// ShapeError is one place where the document does not have the shape its schema describes.
type ShapeError struct {
	// Path is the concrete path of the offending value.
	Path Path
	// Unknown is true for a property the schema does not have, and false for a value of the wrong type.
	Unknown bool
	// Message says what is wrong, for example `expected integer, found string`.
	Message string
}

func (e ShapeError) Error() string { return fmt.Sprintf("%s: %s", e.Path.String(), e.Message) }

// CheckShape checks the document against the types of its schema: the kind of every value (string, whole
// number, number, boolean, object, list) and, unless the document was made WithAllowUnknownProperties, that every
// property is in the schema. A property named altinnRowId on a row, an object in a list, is always accepted when
// it holds a string. It returns nil for a document without a schema.
//
// This is the hard check the API layer runs on a patched document before saving, the counterpart of the failed
// deserialization that gives .NET a 422: it is about whether the data can be stored in the model at all, not
// about validation rules such as length, pattern or required.
//
// Null is accepted for every property, whatever its type, because the stored shape has null for every property
// that is not set (see complete.go) and the properties of the .NET model are nullable. It is not accepted for an
// item of a list of integers, numbers or booleans that cannot be null. Required properties and values outside
// the range of an enum are not checked here.
func (d *Document) CheckShape() []ShapeError {
	if d.schema == nil {
		return nil
	}
	var errs []ShapeError
	d.shape(d.root, d.schema.root, make([]segment, 0, 16), placeProp, &errs)
	return errs
}

// shape walks the tree; at is the stack of segments down to n, copied only when an error is reported.
func (d *Document) shape(n *node, t *Type, at []segment, pl place, errs *[]ShapeError) {
	if !t.known() {
		return
	}
	bad := func(format string, args ...any) { addShapeError(errs, at, false, "", format, args...) }
	if n.kind == kNull {
		if pl == placeItem && t.nonNullableScalar() {
			bad("null is not allowed for an item of a list of %s", t.kind)
		}
		return
	}
	switch t.kind {
	case KindString:
		if n.kind != kString {
			bad("expected string, found %s", n.kind)
		}
	case KindBoolean:
		if n.kind != kBool {
			bad("expected boolean, found %s", n.kind)
		}
	case KindNumber:
		if n.kind != kNumber {
			bad("expected number, found %s", n.kind)
		} else if _, ok := scanNumber(n.s); !ok {
			bad("%q is not a number this runtime can read", n.s)
		} else if outOfRange(n.s) {
			bad("%s is out of range", n.s)
		}
	case KindInteger:
		if n.kind != kNumber {
			bad("expected integer, found %s", n.kind)
		} else if x, ok := scanNumber(n.s); !ok {
			bad("%q is not a number this runtime can read", n.s)
		} else if _, whole := x.integer(); !whole {
			bad("expected integer, found %s", n.s)
		}
	case KindObject:
		if n.kind != kObject {
			bad("expected object, found %s", n.kind)
			return
		}
		for _, m := range n.obj {
			c, ok := t.props[m.key]
			if !ok {
				if pl == placeRow && m.key == rowIDKey {
					if m.val.kind != kString {
						addShapeError(errs, at, false, m.key, "expected string, found %s", m.val.kind)
					}
					continue
				}
				if !d.allowUnknown {
					msg := fmt.Sprintf("unknown property %q", m.key)
					if s := closest(m.key, t.names); s != "" {
						msg += fmt.Sprintf(", did you mean %q?", s)
					}
					addShapeError(errs, at, true, m.key, "%s", msg)
				}
				continue
			}
			d.shape(m.val, c, append(at, segment{kind: segKey, key: m.key}), placeProp, errs)
		}
	case KindArray:
		if n.kind != kArray {
			bad("expected list, found %s", n.kind)
			return
		}
		item := placeOfItem(t.elem)
		for i, e := range n.arr {
			d.shape(e, t.elem, append(at, segment{kind: segIdx, index: i}), item, errs)
		}
	}
}

func addShapeError(errs *[]ShapeError, at []segment, unknown bool, key string, format string, args ...any) {
	p := append([]segment(nil), at...)
	if key != "" {
		p = append(p, segment{kind: segKey, key: key})
	}
	*errs = append(*errs, ShapeError{Path: Path{p}, Unknown: unknown, Message: fmt.Sprintf(format, args...)})
}

// outOfRange reports whether a number does not fit a float64 (overflow; underflow to zero is accepted).
func outOfRange(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return errors.Is(err, strconv.ErrRange)
}
