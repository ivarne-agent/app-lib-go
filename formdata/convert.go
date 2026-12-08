package formdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// rowIDKey is the property that holds the id of a row. It is the JSON name of AltinnRowId in the generated .NET
// model, and what the frontend reads (ALTINN_ROW_ID).
const rowIDKey = "altinnRowId"

func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "�")
}

// place is where a value goes, which decides whether null is accepted and whether altinnRowId is a property.
type place uint8

const (
	placeProp place = iota // a property of an object, the root included: null is always accepted
	placeItem              // an item of a list of scalars: null is not accepted when the type cannot be null
	placeRow               // an item of a list of objects: a row
)

// placeOfItem is the place of an item of a list whose item type is t.
func placeOfItem(t *Type) place {
	if t.known() && t.kind == KindObject {
		return placeRow
	}
	return placeItem
}

// toNode turns a Go value into a fresh tree, coerced to type t when it is known, and completed (see complete.go).
func (d *Document) toNode(v any, t *Type, at Path, pl place) (*node, error) {
	n, err := fromGo(v)
	if err != nil {
		return nil, d.pathErr(ErrType, at, "%v", err)
	}
	if n.kind == kNull {
		return n, nil // whether null is allowed here depends on the place: a property takes it, an item may not
	}
	n, err = d.fit(n, t, at, pl)
	if err == nil && d.schema != nil {
		complete(n, t)
	}
	return n, err
}

// fromGo builds a tree from a Go value. The result never shares nodes with v.
func fromGo(v any) (*node, error) {
	switch x := v.(type) {
	case nil:
		return newNull(), nil
	case string:
		return newString(toValidUTF8(x)), nil
	case bool:
		return newBool(x), nil
	case int:
		return newNumber(strconv.FormatInt(int64(x), 10)), nil
	case int8:
		return newNumber(strconv.FormatInt(int64(x), 10)), nil
	case int16:
		return newNumber(strconv.FormatInt(int64(x), 10)), nil
	case int32:
		return newNumber(strconv.FormatInt(int64(x), 10)), nil
	case int64:
		return newNumber(strconv.FormatInt(x, 10)), nil
	case uint:
		return newNumber(strconv.FormatUint(uint64(x), 10)), nil
	case uint8:
		return newNumber(strconv.FormatUint(uint64(x), 10)), nil
	case uint16:
		return newNumber(strconv.FormatUint(uint64(x), 10)), nil
	case uint32:
		return newNumber(strconv.FormatUint(uint64(x), 10)), nil
	case uint64:
		return newNumber(strconv.FormatUint(x, 10)), nil
	case float32:
		return fromFloat(float64(x), 32)
	case float64:
		return fromFloat(x, 64)
	case json.Number:
		if _, ok := scanNumber(string(x)); !ok {
			return nil, fmt.Errorf("%q is not a JSON number", string(x))
		}
		return newNumber(string(x)), nil
	case Decimal:
		return newNumber(x.String()), nil
	case json.RawMessage:
		return parseNode(x)
	case Value:
		if x.err != nil {
			return nil, x.err
		}
		if x.n == nil {
			return nil, fmt.Errorf("the value to write is missing")
		}
		return x.n.clone(), nil
	case *Document:
		if x == nil {
			return newNull(), nil
		}
		return x.root.clone(), nil
	case map[string]any:
		n := &node{kind: kObject, obj: make([]member, 0, len(x))}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			c, err := fromGo(x[k])
			if err != nil {
				return nil, err
			}
			n.obj = append(n.obj, member{toValidUTF8(k), c})
		}
		return n, nil
	case []any:
		n := &node{kind: kArray, arr: make([]*node, 0, len(x))}
		for _, e := range x {
			c, err := fromGo(e)
			if err != nil {
				return nil, err
			}
			n.arr = append(n.arr, c)
		}
		return n, nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return parseNode(data)
}

func fromFloat(f float64, bits int) (*node, error) {
	if bits == 32 {
		f, _ = strconv.ParseFloat(strconv.FormatFloat(f, 'g', -1, 32), 64) // 0.1f is 0.1, not 0.10000000149
	}
	s, ok := formatFloat(f)
	if !ok {
		return nil, fmt.Errorf("%v cannot be stored in JSON", f)
	}
	return newNumber(s), nil
}

func (d *Document) typeErr(at Path, n *node, t *Type) error {
	return d.pathErr(ErrType, at, "cannot store a %s in a %s property", n.kind, t.kind)
}

// fit coerces n, in place, to the schema type t. It is the single place with the coercion rules of Set:
//
//   - null is accepted everywhere except for an item of a list of integers, numbers or booleans that cannot be
//     null (a property can always be null, as in the .NET model, whose optional properties are nullable)
//   - a string stays a string; a string holding a JSON number is accepted for integer and number, and "true" and
//     "false" for boolean (the frontend and prefill produce such values)
//   - an integer property takes only whole numbers
//   - nothing else is converted: no number or boolean into a string, no 0 or 1 into a boolean
//   - an object must not have properties the schema lacks (unless WithAllowUnknownProperties), except the row id
//     of a row
func (d *Document) fit(n *node, t *Type, at Path, pl place) (*node, error) {
	if !t.known() {
		return n, nil
	}
	if n.kind == kNull {
		if pl == placeItem && t.nonNullableScalar() {
			return nil, d.pathErr(ErrType, at, "null is not allowed for an item of a list of %s", t.kind)
		}
		return n, nil
	}
	switch t.kind {
	case KindString:
		if n.kind != kString {
			return nil, d.typeErr(at, n, t)
		}
	case KindInteger, KindNumber:
		if n.kind == kString {
			text := strings.TrimSpace(n.s)
			if _, ok := scanNumber(text); !ok {
				return nil, d.pathErr(ErrType, at, "%q is not a number", n.s)
			}
			n = newNumber(text)
		}
		if n.kind != kNumber {
			return nil, d.typeErr(at, n, t)
		}
		if t.kind == KindInteger {
			if x, ok := scanNumber(n.s); !ok {
				return nil, d.pathErr(ErrType, at, "%q is not a number", n.s)
			} else if _, whole := x.integer(); !whole {
				return nil, d.pathErr(ErrType, at, "%s is not a whole number in the range of int64", n.s)
			}
		} else if _, ok := scanNumber(n.s); !ok {
			return nil, d.pathErr(ErrType, at, "%q is not a number", n.s)
		}
		if _, err := strconv.ParseFloat(n.s, 64); errors.Is(err, strconv.ErrRange) {
			return nil, d.pathErr(ErrType, at, "%s is out of range", n.s)
		}
	case KindBoolean:
		if n.kind == kString {
			switch n.s {
			case "true":
				return newBool(true), nil
			case "false":
				return newBool(false), nil
			}
			return nil, d.pathErr(ErrType, at, "%q is not a boolean", n.s)
		}
		if n.kind != kBool {
			return nil, d.typeErr(at, n, t)
		}
	case KindObject:
		if n.kind != kObject {
			return nil, d.typeErr(at, n, t)
		}
		for i, m := range n.obj {
			c, ok := t.props[m.key]
			if !ok {
				if pl == placeRow && m.key == rowIDKey && m.val.kind == kString {
					continue
				}
				if d.allowUnknown {
					continue
				}
				return nil, d.schema.notInSchema(at.Child(m.key), t, segment{kind: segKey, key: m.key})
			}
			f, err := d.fit(m.val, c, at.Child(m.key), placeProp)
			if err != nil {
				return nil, err
			}
			n.obj[i].val = f
		}
	case KindArray:
		if n.kind != kArray {
			return nil, d.typeErr(at, n, t)
		}
		item := placeOfItem(t.elem)
		for i, e := range n.arr {
			f, err := d.fit(e, t.elem, at.Row(i), item)
			if err != nil {
				return nil, err
			}
			n.arr[i] = f
		}
	}
	return n, nil
}
