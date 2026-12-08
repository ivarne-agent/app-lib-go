package formdata

import (
	"errors"
	"fmt"
	"strings"
)

// RowRemoval says what Remove does when the path ends in a row index, as RowRemovalOption does in .NET.
type RowRemoval uint8

const (
	// DeleteRow removes the row, so later rows move up one place.
	DeleteRow RowRemoval = iota
	// SetToNull replaces the row with null, so that the indexes of the other rows stay the same.
	SetToNull
	// Ignore leaves a row alone. A path that does not end in a row index is removed regardless.
	Ignore
)

// Option configures a Document.
type Option func(*Document)

// WithSchema gives the document the type tree of its data type. The schema is used for list detection on paths
// that have no data yet, for coercion of written values, for strict mode and for CheckShape, and it makes the
// document complete: every property of the schema is there, null when not set (see complete.go). With ParseDocument
// and New the content is completed when the document is made; the content is not checked, CheckShape does that.
// To give an existing document a schema, use AttachSchema.
func WithSchema(s *Schema) Option { return func(d *Document) { d.schema = s } }

// WithStrict turns strict mode on or off. In strict mode Get, Set, AddRow, Remove, Rows and RowCount fail with an
// error for a path the schema does not have, naming the path, the data type and the closest property, and the
// typed readers of Value (AsInt, AsString ...) report a read that does not fit the schema type to the function of
// WithReport. Outside strict mode an unknown path reads as missing, is reported once to WithReport and Remove does
// nothing; Set and AddRow still fail, since they cannot store the value.
// Strict mode has no effect without a schema.
func WithStrict(on bool) Option { return func(d *Document) { d.strict = on } }

// WithReport sets a function that receives the problems that cannot be returned as an error: in a strict document
// the mismatches the typed readers of Value (AsInt on a string property) find, since they return only (value, ok);
// in a document that is not strict, a read, Remove or Rows of a path the schema does not have, which reads as
// missing, once for each such path (the first one, and the same path with other row indexes is the same path).
// Tests set it to fail the test; the runtime logs it.
func WithReport(fn func(error)) Option { return func(d *Document) { d.report = fn } }

// WithAllowUnknownProperties makes CheckShape and the coercion of written objects accept properties the schema
// does not have. The default is to reject them, as deserialization into the generated model does in .NET.
func WithAllowUnknownProperties(on bool) Option { return func(d *Document) { d.allowUnknown = on } }

// Document is the form data of one data element: an order-preserving JSON tree addressed with paths. Numbers keep
// their source text, so a number that is not touched is written back byte for byte.
//
// A Document is not safe for concurrent use. Clone gives an independent copy that shares the (immutable) schema.
type Document struct {
	root         *node
	schema       *Schema
	strict       bool
	report       func(error)
	allowUnknown bool
	warned       map[string]struct{} // unknown paths already reported in a document that is not strict
}

// New returns an empty document, the JSON object {}.
func New(opts ...Option) *Document {
	d := &Document{root: &node{kind: kObject, obj: []member{}}}
	for _, o := range opts {
		o(d)
	}
	d.completeAll()
	return d
}

// ParseDocument reads a JSON document. The root must be an object. Duplicate property names, invalid UTF-8 and nesting
// deeper than 256 levels are errors (ErrSyntax).
func ParseDocument(data []byte, opts ...Option) (*Document, error) {
	root, err := parseRoot(data)
	if err != nil {
		return nil, err
	}
	d := &Document{root: root}
	for _, o := range opts {
		o(d)
	}
	d.completeAll()
	return d, nil
}

// Clone returns a deep copy with the same options.
func (d *Document) Clone() *Document {
	c := *d
	c.root = d.root.clone()
	c.warned = nil
	return &c
}

// Schema returns the schema of the document, or nil.
func (d *Document) Schema() *Schema { return d.schema }

// Bytes returns compact JSON with the property order of the document.
func (d *Document) Bytes() []byte { return d.root.appendJSON(nil) }

// MarshalJSON implements json.Marshaler.
func (d *Document) MarshalJSON() ([]byte, error) { return d.Bytes(), nil }

// UnmarshalJSON implements json.Unmarshaler. It replaces the content and keeps the options.
func (d *Document) UnmarshalJSON(data []byte) error {
	root, err := parseRoot(data)
	if err != nil {
		return err
	}
	d.root = root
	d.completeAll()
	return nil
}

// parseRoot parses form data; the root must be an object.
func parseRoot(data []byte) (*node, error) {
	root, err := parseNode(data)
	if err != nil {
		return nil, err
	}
	if root.kind != kObject {
		return nil, fmt.Errorf("%w: the form data root must be an object, not %s", ErrSyntax, root.kind)
	}
	return root, nil
}

// String is the document as JSON.
func (d *Document) String() string { return string(d.Bytes()) }

// Equal reports whether both documents hold the same JSON value: property order is ignored and numbers are
// compared by value.
//
// A nil document is equal only to another nil document.
func (d *Document) Equal(o *Document) bool {
	if d == nil || o == nil {
		return d == o
	}
	return nodeEqual(d.root, o.root)
}

func (d *Document) strictOn() bool { return d.strict && d.schema != nil }

func (d *Document) rootType() *Type {
	if d.schema == nil {
		return nil
	}
	return d.schema.root
}

func (d *Document) dataType() string {
	if d.schema == nil {
		return ""
	}
	return d.schema.name
}

func (d *Document) pathErr(kind error, p Path, format string, args ...any) *PathError {
	return &PathError{Kind: kind, Path: p.String(), DataType: d.dataType(), Msg: fmt.Sprintf(format, args...)}
}

// resolution is where a path ends: the concrete path (only property names, row indexes and a final append
// position), the node there (nil when missing) and its schema type (nil when unknown).
type resolution struct {
	path Path
	node *node
	typ  *Type
}

// resolve completes a path with the row indexes of the context and finds the node and type it addresses. It
// follows .NET AddIndexToPath: a list property without an index takes the next context index; an explicit index
// ends the use of context indexes; surplus context indexes are ignored; a list in the middle of the path that
// finds no index is an error.
func (d *Document) resolve(p Path, rows []int) (resolution, error) {
	cur, typ := d.root, d.rootType()
	out := make([]segment, 0, len(p.segs)+len(rows))
	last := len(p.segs) - 1
	for i := 0; i <= last; i++ {
		seg := p.segs[i]
		base := cur
		if base != nil && base.kind == kNull {
			base = nil
		}
		switch seg.kind {
		case segTok:
			switch {
			case base != nil && base.kind == kArray, base == nil && typ.known() && typ.kind == KindArray:
				seg.kind = segIdx
			case base != nil, typ.known():
				seg.kind = segKey // an object, or something that has no children and fails below
			default:
				return resolution{}, d.pathErr(ErrAmbiguous, p,
					"%q may be a row index or a property name, and neither the data nor the schema tells which", seg.key)
			}
		case segAppend:
			if i != last {
				return resolution{}, syntaxErr(p.Pointer(), "'-' is only valid as the last token")
			}
			if base != nil && base.kind == kObject || base == nil && typ.known() && typ.kind == KindObject {
				seg.kind = segKey
			}
		}

		switch seg.kind {
		case segIdx:
			if base != nil && base.kind != kArray || base == nil && typ.known() && typ.kind != KindArray {
				return resolution{}, d.pathErr(ErrNotList, p, "row index [%d] on something that is not a list", seg.index)
			}
			cur = element(base, seg.index)
			typ = elemType(typ)
			out = append(out, seg)
		case segAppend:
			if base != nil && base.kind != kArray || base == nil && typ.known() && typ.kind != KindArray {
				return resolution{}, d.pathErr(ErrNotList, p, "the append position '-' on something that is not a list")
			}
			cur, typ = nil, elemType(typ)
			out = append(out, seg)
		default: // segName, segKey
			var child *node
			if base != nil {
				if base.kind != kObject {
					return resolution{}, d.pathErr(ErrNotContainer, p, "%q is under a %s", seg.key, base.kind)
				}
				child = base.get(seg.key)
			}
			var ct *Type
			if typ.known() {
				if typ.kind != KindObject {
					return resolution{}, d.schema.notInSchema(Path{append(out[:len(out):len(out)], seg)}, typ, seg)
				}
				c, ok := typ.props[seg.key]
				if !ok {
					return resolution{}, d.schema.notInSchema(Path{append(out[:len(out):len(out)], seg)}, typ, seg)
				}
				ct = c
			}
			out = append(out, segment{kind: segKey, key: seg.key})
			cur, typ = child, ct
			if seg.kind != segName {
				continue
			}
			listNode := cur != nil && cur.kind == kArray
			listType := (cur == nil || cur.kind == kNull) && ct.known() && ct.kind == KindArray
			notList := cur != nil && cur.kind != kArray && cur.kind != kNull || ct.known() && ct.kind != KindArray
			if i < last && p.segs[i+1].kind == segIdx {
				if notList {
					return resolution{}, d.pathErr(ErrNotList, p, "row index on %q, which is not a list", seg.key)
				}
				rows = nil // an explicit index ends the use of context indexes
			} else if listNode || listType {
				switch {
				case len(rows) > 0:
					out = append(out, segment{kind: segIdx, index: rows[0]})
					cur, typ = element(cur, rows[0]), elemType(ct)
					rows = rows[1:]
				case i == last:
					// the whole list
				default:
					return resolution{}, d.pathErr(ErrNoRowIndex, p, "%q is a list and needs a row index", seg.key)
				}
			}
		}
	}
	return resolution{Path{out}, cur, typ}, nil
}

func element(list *node, i int) *node {
	if list == nil || list.kind != kArray || i < 0 || i >= len(list.arr) {
		return nil
	}
	return list.arr[i]
}

func elemType(t *Type) *Type {
	if t == nil || t.kind != KindArray {
		return nil
	}
	return t.elem
}

// Resolve returns the path completed with the row indexes of the context, the .NET AddIndexToPath: for the path
// "a.b.c" with rows 1 and 2 it returns a[1].b[2].c when a and b are lists. Explicit indexes are kept and end the
// use of context indexes. For a JSON Pointer it decides, for each token that looks like a number, whether it is
// a row index or a property name, from the data and otherwise the schema; rows are not used. The result
// can be spelled with Dotted or Pointer.
//
// Resolve fails for a path the schema does not have, a list without an index, and a row index on a property that
// is not a list, whether or not the document is strict.
func (d *Document) Resolve(path string, rows ...int) (Path, error) {
	p, err := Parse(path)
	if err != nil {
		return Path{}, err
	}
	r, err := d.resolve(p, rows)
	return r.path, err
}

// Get reads the value at a path. rows are the row indexes of the context, used to complete a dotted path that
// leaves out the indexes of its lists. A missing path gives a Value that does not Exist; so does a path the
// schema does not have, unless the document is strict, where the Value carries an error. A path that cannot be
// parsed always carries an error (Value.Err), so reads can be chained without checking each one.
func (d *Document) Get(path string, rows ...int) Value {
	p, err := Parse(path)
	if err != nil {
		return Value{d: d, err: err}
	}
	return d.get(p, rows)
}

// GetPath is Get for a parsed path.
func (d *Document) GetPath(p Path) Value { return d.get(p, nil) }

func (d *Document) get(p Path, rows []int) Value {
	r, err := d.resolve(p, rows)
	if err != nil {
		if !d.strictOn() && softKind(err) {
			d.warn(err)
			err = nil
		}
		return Value{d: d, path: p, err: err}
	}
	return Value{d: d, path: r.path, n: r.node, typ: r.typ}
}

// Set writes a value at a path, creating the objects on the way when they are missing or null. A row is not
// created: the index of a row must exist, and AddRow appends. A JSON Pointer that ends in "-" appends like AddRow.
//
// value can be nil, a string, bool, any integer or float type, json.Number, Decimal, json.RawMessage, a Value, a
// *Document, a map[string]any or []any, or anything else encoding/json can marshal. With a schema the value is
// coerced to the type of the target: a string "12" is stored as the number 12 in an integer or number property
// and "true" or "false" as a boolean, and a whole number as float64 or Decimal into an integer property; every
// other mismatch, such as an int into a string property, is an error (ErrType), and so is an unknown property
// in an object value. Setting nil stores null, on every property, whatever its type, and never removes the
// property; into an item of a list of integers, numbers or booleans that cannot be null it is an error. An
// object or row that is stored, or created on the way, is completed with null for every property of its type
// (see the stored shape in complete.go) when the document has a schema.
//
// A failed Set leaves the document unchanged.
func (d *Document) Set(path string, value any, rows ...int) error {
	p, err := Parse(path)
	if err != nil {
		return err
	}
	return d.set(p, value, rows)
}

// SetPath is Set for a parsed path.
func (d *Document) SetPath(p Path, value any) error { return d.set(p, value, nil) }

func (d *Document) set(p Path, value any, rows []int) error {
	r, err := d.resolve(p, rows)
	if err != nil {
		return err
	}
	if n := len(r.path.segs); n > 0 && r.path.segs[n-1].kind == segAppend {
		_, err := d.addRow(r.path.Parent(), value, nil, p)
		return err
	}
	last := len(r.path.segs) - 1
	pl := placeProp
	if last >= 0 && r.path.segs[last].kind == segIdx {
		pl = placeOfItem(r.typ)
	}
	n, err := d.toNode(value, r.typ, r.path, pl)
	if err != nil {
		return err
	}
	if n.kind == kNull && pl == placeItem && r.typ.known() && r.typ.nonNullableScalar() {
		return d.pathErr(ErrType, r.path, "null cannot be stored in an item of a list of %s", r.typ.kind)
	}
	if len(r.path.segs) == 0 && n.kind != kObject {
		return d.pathErr(ErrType, r.path, "the form data root must be an object")
	}
	root, err := d.put(d.root, r.path, r.path.segs, n)
	if err != nil {
		return err
	}
	d.root = root
	return nil
}

// put returns the node that replaces cur. It changes existing nodes only on the way back, after the leaf was
// placed, so a failure leaves the document as it was.
func (d *Document) put(cur *node, whole Path, segs []segment, v *node) (*node, error) {
	if len(segs) == 0 {
		return v, nil
	}
	if cur != nil && cur.kind == kNull {
		cur = nil
	}
	seg := segs[0]
	at := Path{whole.segs[:len(whole.segs)-len(segs)+1]}
	switch seg.kind {
	case segKey:
		if cur == nil {
			cur = &node{kind: kObject, obj: []member{}}
			d.completeObject(cur, Path{whole.segs[:len(whole.segs)-len(segs)]})
		} else if cur.kind != kObject {
			return nil, d.pathErr(ErrNotContainer, at, "%q is under a %s", seg.key, cur.kind)
		}
		nc, err := d.put(cur.get(seg.key), whole, segs[1:], v)
		if err != nil {
			return nil, err
		}
		cur.set(seg.key, nc)
		return cur, nil
	case segIdx:
		if cur == nil || cur.kind != kArray {
			if cur != nil {
				return nil, d.pathErr(ErrNotList, at, "row index [%d] on a %s", seg.index, cur.kind)
			}
			return nil, d.pathErr(ErrOutOfRange, at, "there is no list, and a row index cannot create one: use AddRow")
		}
		if seg.index < 0 || seg.index >= len(cur.arr) {
			return nil, d.pathErr(ErrOutOfRange, at, "the list has %d rows: use AddRow to append", len(cur.arr))
		}
		nc, err := d.put(cur.arr[seg.index], whole, segs[1:], v)
		if err != nil {
			return nil, err
		}
		cur.arr[seg.index] = nc
		return cur, nil
	case segAppend:
		if cur == nil {
			cur = &node{kind: kArray, arr: []*node{}}
		} else if cur.kind != kArray {
			return nil, d.pathErr(ErrNotList, at, "cannot append to a %s", cur.kind)
		}
		if len(segs) != 1 {
			return nil, syntaxErr(whole.Pointer(), "'-' is only valid as the last token")
		}
		cur.arr = append(cur.arr, v)
		return cur, nil
	}
	return nil, d.pathErr(ErrAmbiguous, at, "unresolved path")
}

// AddRow appends a row to the list at the path and returns the path of the new row. The list is created when it
// is missing or null. The path must be the list itself: a path that ends in a row index is an error (ErrNotList),
// and so is a trailing "-", which is taken as the list. The value is coerced to the item type like Set does.
//
// A new row gets no altinnRowId; InitializeRowIDs does that for all rows.
func (d *Document) AddRow(path string, value any, rows ...int) (Path, error) {
	p, err := Parse(path)
	if err != nil {
		return Path{}, err
	}
	if n := len(p.segs); n > 0 && p.segs[n-1].kind == segAppend {
		p = p.Parent()
	}
	r, err := d.resolve(p, rows)
	if err != nil {
		return Path{}, err
	}
	return d.addRow(r.path, value, &r, p)
}

// addRow appends to the list at the concrete path list. r is the resolution of list when the caller has it.
func (d *Document) addRow(list Path, value any, r *resolution, orig Path) (Path, error) {
	if r == nil {
		rr, err := d.resolve(list, nil)
		if err != nil {
			return Path{}, err
		}
		r = &rr
	}
	if n := len(list.segs); n == 0 || list.segs[n-1].kind != segKey {
		return Path{}, d.pathErr(ErrNotList, orig, "AddRow needs the path of a list, not of a row")
	}
	if r.typ.known() && r.typ.kind != KindArray || r.node != nil && r.node.kind != kArray && r.node.kind != kNull {
		return Path{}, d.pathErr(ErrNotList, orig, "AddRow needs a list")
	}
	n, err := d.toNode(value, elemType(r.typ), list.Row(0), placeOfItem(elemType(r.typ)))
	if err != nil {
		return Path{}, err
	}
	if n.kind == kNull && elemType(r.typ).known() && elemType(r.typ).nonNullableScalar() {
		return Path{}, d.pathErr(ErrType, list, "null cannot be added to a list of %s", elemType(r.typ).kind)
	}
	segs := append(list.segs[:len(list.segs):len(list.segs)], segment{kind: segAppend})
	root, err := d.put(d.root, Path{segs}, segs, n)
	if err != nil {
		return Path{}, err
	}
	d.root = root
	count := 0
	if l := d.nodeAt(list); l != nil {
		count = len(l.arr)
	}
	return list.Row(count - 1), nil
}

// nodeAt finds the node at a concrete path.
func (d *Document) nodeAt(p Path) *node {
	cur := d.root
	for _, s := range p.segs {
		if cur == nil {
			return nil
		}
		switch s.kind {
		case segKey:
			if cur.kind != kObject {
				return nil
			}
			cur = cur.get(s.key)
		case segIdx:
			cur = element(cur, s.index)
		default:
			return nil
		}
	}
	return cur
}

// Remove removes the value at a path. When the path ends in a row index, opt says whether the row is deleted,
// set to null or left alone. For any other path opt is not used: in a document with a schema the property is set
// to null, in place, since the stored shape has every property of the schema (the .NET model does the same: a
// removed value is null again); without a schema the property is deleted and reads as missing. Removing what is
// not there does nothing. rows complete the path like they do in Get.
func (d *Document) Remove(path string, opt RowRemoval, rows ...int) error {
	p, err := Parse(path)
	if err != nil {
		return err
	}
	r, err := d.resolve(p, rows)
	if err != nil {
		if !d.strictOn() && softKind(err) {
			d.warn(err)
			return nil
		}
		return err
	}
	if len(r.path.segs) == 0 {
		return d.pathErr(ErrType, p, "the root cannot be removed")
	}
	if r.path.segs[len(r.path.segs)-1].kind == segAppend {
		return syntaxErr(p.Pointer(), "'-' is not an existing position")
	}
	return remove(d.root, r.path.segs, opt, r.typ != nil)
}

// remove removes the node at segs from cur. With nullify a property is set to null in place instead of being
// deleted, which is what keeps a document with a schema complete.
func remove(cur *node, segs []segment, opt RowRemoval, nullify bool) error {
	if cur == nil || cur.kind == kNull {
		return nil
	}
	seg, last := segs[0], len(segs) == 1
	switch seg.kind {
	case segKey:
		if cur.kind != kObject {
			return nil
		}
		if last {
			if i := cur.index(seg.key); i >= 0 && nullify {
				cur.obj[i].val = newNull()
			} else {
				cur.del(seg.key)
			}
			return nil
		}
		return remove(cur.get(seg.key), segs[1:], opt, nullify)
	case segIdx:
		if cur.kind != kArray {
			return fmt.Errorf("%w: row index [%d] on a %s", ErrNotList, seg.index, cur.kind)
		}
		if seg.index < 0 || seg.index >= len(cur.arr) {
			return nil
		}
		if !last {
			return remove(cur.arr[seg.index], segs[1:], opt, nullify)
		}
		switch opt {
		case DeleteRow:
			cur.arr = append(cur.arr[:seg.index], cur.arr[seg.index+1:]...)
		case SetToNull:
			cur.arr[seg.index] = newNull()
		}
	}
	return nil
}

// RowCount returns the number of rows of the list at the path. A list that has no rows yet, because it is missing
// or null, has 0 when the schema says the path is a list or there is no schema; a path that holds something
// else is an error (ErrNotList).
func (d *Document) RowCount(path string, rows ...int) (int, error) {
	list, err := d.list(path, rows)
	return len(list), err
}

// Row is one row of a list: its index, its concrete path and the document, so that paths relative to the row can
// be read and written.
type Row struct {
	// Index is the position of the row in its list.
	Index int
	// Path is the concrete path of the row, such as expenses[2].
	Path Path
	doc  *Document
}

// Rows returns the rows of the list at the path, in order. A row that is null is included; its Get reads as
// missing. The result is empty when the list is missing.
func (d *Document) Rows(path string, rows ...int) ([]Row, error) {
	p, err := Parse(path)
	if err != nil {
		return nil, err
	}
	return d.rowsAt(p, rows)
}

// rowsAt returns the rows of the list at p, empty when the list is missing.
func (d *Document) rowsAt(p Path, rows []int) ([]Row, error) {
	r, list, err := d.listAt(p, rows)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	out := make([]Row, len(list))
	for i := range list {
		out[i] = Row{Index: i, Path: r.path.Row(i), doc: d}
	}
	return out, nil
}

func (d *Document) list(path string, rows []int) ([]*node, error) {
	p, err := Parse(path)
	if err != nil {
		return nil, err
	}
	_, list, err := d.listAt(p, rows)
	return list, err
}

func (d *Document) listAt(p Path, rows []int) (resolution, []*node, error) {
	r, err := d.resolve(p, rows)
	if err != nil {
		if !d.strictOn() && softKind(err) {
			d.warn(err)
			err = nil
		}
		return r, nil, err
	}
	if n := len(r.path.segs); n > 0 && r.path.segs[n-1].kind == segAppend {
		return r, nil, d.pathErr(ErrNotList, p, "the append position is not a list")
	}
	switch {
	case r.node == nil || r.node.kind == kNull:
		if r.typ.known() && r.typ.kind != KindArray {
			return r, nil, d.pathErr(ErrNotList, p, "the schema type is %s", r.typ.kind)
		}
		return r, nil, nil
	case r.node.kind != kArray:
		return r, nil, d.pathErr(ErrNotList, p, "found a %s", r.node.kind)
	}
	return r, r.node.arr, nil
}

// Value is the row itself.
func (r Row) Value() Value { return r.doc.get(r.Path, nil) }

// Get reads a path relative to the row, in either syntax: "amount" or "/amount".
func (r Row) Get(rel string) Value {
	p, err := Parse(rel)
	if err != nil {
		return Value{d: r.doc, err: err}
	}
	return r.doc.get(r.Path.join(p), nil)
}

// Set writes a path relative to the row.
func (r Row) Set(rel string, value any) error {
	p, err := Parse(rel)
	if err != nil {
		return err
	}
	return r.doc.set(r.Path.join(p), value, nil)
}

// Rows returns the rows of a list inside the row.
func (r Row) Rows(rel string) ([]Row, error) {
	p, err := Parse(rel)
	if err != nil {
		return nil, err
	}
	return r.doc.rowsAt(r.Path.join(p), nil)
}

func (d *Document) violation(err error) {
	if d.report != nil {
		d.report(err)
	}
}

// warn reports a path the schema does not have, when the document is not strict and the read goes on with a missing
// value, once for each path (row indexes ignored).
func (d *Document) warn(err error) {
	var pe *PathError
	if d.report == nil || !errors.As(err, &pe) || !errors.Is(pe.Kind, ErrNotInSchema) {
		return
	}
	key := withoutIndexes(pe.Path)
	if _, seen := d.warned[key]; seen {
		return
	}
	if d.warned == nil {
		d.warned = map[string]struct{}{}
	}
	d.warned[key] = struct{}{}
	d.report(err)
}

// withoutIndexes drops the [n] of a dotted path, so that a path is one path whatever the row.
func withoutIndexes(p string) string {
	if !strings.Contains(p, "[") {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		if p[i] == '[' {
			j := strings.IndexByte(p[i:], ']')
			if j < 0 {
				break
			}
			i += j
			continue
		}
		b.WriteByte(p[i])
	}
	return b.String()
}
