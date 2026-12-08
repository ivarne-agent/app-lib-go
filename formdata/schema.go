package formdata

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Kind is the kind of value a schema type describes.
type Kind uint8

// The kinds of Type. KindAny is a schema node the model does not constrain, such as one without a type.
const (
	KindAny Kind = iota
	KindObject
	KindArray
	KindString
	KindInteger
	KindNumber
	KindBoolean
)

func (k Kind) String() string {
	switch k {
	case KindObject:
		return "object"
	case KindArray:
		return "array"
	case KindString:
		return "string"
	case KindInteger:
		return "integer"
	case KindNumber:
		return "number"
	case KindBoolean:
		return "boolean"
	}
	return "any"
}

// Type is a node of the type tree of a Schema. It carries the structure the runtime needs (properties, list
// items, scalar kind and nullability) and nothing of the validation keywords. Types are immutable and shared;
// recursive schemas give a cyclic tree.
type Type struct {
	kind     Kind
	nullable bool
	names    []string // property names in schema order
	props    map[string]*Type
	elem     *Type
}

var anyType = &Type{}

// Kind returns the kind of value.
func (t *Type) Kind() Kind { return t.kind }

// Nullable reports whether the schema allows null for the type, as `"type": ["string", "null"]` does.
func (t *Type) Nullable() bool { return t.nullable }

// Elem returns the item type of an array, and nil for other kinds.
func (t *Type) Elem() *Type {
	if t.kind != KindArray {
		return nil
	}
	return t.elem
}

// IsRowList reports whether the type is an array of objects, the kind of list that has rows with row ids.
func (t *Type) IsRowList() bool {
	return t.kind == KindArray && t.elem != nil && t.elem.kind == KindObject
}

// Property returns the type of an object property.
func (t *Type) Property(name string) (*Type, bool) {
	c, ok := t.props[name]
	return c, ok
}

// Properties returns the property names of an object in schema order.
func (t *Type) Properties() []string { return append([]string(nil), t.names...) }

// known reports whether the type constrains anything. A nil type is unknown too.
func (t *Type) known() bool { return t != nil && t.kind != KindAny }

// scalar reports whether a null value of this type means "absent" because the type cannot hold null.
func (t *Type) nonNullableScalar() bool {
	switch t.kind {
	case KindInteger, KindNumber, KindBoolean:
		return !t.nullable
	}
	return false
}

// Schema is the type tree of one data type, loaded from its JSON Schema. It is immutable and safe to share
// between documents and goroutines.
type Schema struct {
	name string
	root *Type
}

// Name is the data type id the schema was loaded for. It is used in error messages.
func (s *Schema) Name() string { return s.name }

// Root is the type of the whole document.
func (s *Schema) Root() *Type { return s.root }

// ParseSchema loads a `*.schema.json` as Altinn Studio generates it. dataType is the data type id, used in error
// messages.
//
// It understands `properties`, `items`, `type` (also a list such as ["string","null"]), local `$ref` into `$defs`
// or `definitions`, and the `oneOf`, `anyOf` and `allOf` wrappers around a `$ref` that the generator emits. A
// `oneOf` with several non-null alternatives is KindAny. Everything else, validation keywords such as pattern,
// minimum or enum included, is ignored. A root `info.rootNode` that names a root property makes that property the
// type of the document, as the data of such models is the content of the root element.
func ParseSchema(dataType string, data []byte) (*Schema, error) {
	root, err := parseNode(data)
	if err != nil {
		return nil, fmt.Errorf("schema %q: %w", dataType, err)
	}
	if root.kind != kObject {
		return nil, fmt.Errorf("schema %q: the root must be a JSON object", dataType)
	}
	b := &schemaBuilder{root: root, refs: map[string]*Type{}}
	t, err := b.build(root, 0)
	if err != nil {
		return nil, fmt.Errorf("schema %q: %w", dataType, err)
	}
	if info := root.get("info"); info != nil && info.kind == kObject {
		if rn := info.get("rootNode"); rn != nil && rn.kind == kString && rn.s != "" {
			if c, ok := t.props[rn.s]; ok {
				t = c
			}
		}
	}
	return &Schema{name: dataType, root: t}, nil
}

type schemaBuilder struct {
	root *node
	refs map[string]*Type
}

func str(n *node, key string) (string, bool) {
	if v := n.get(key); v != nil && v.kind == kString {
		return v.s, true
	}
	return "", false
}

func (b *schemaBuilder) build(n *node, depth int) (*Type, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("schema nested deeper than %d", maxDepth)
	}
	if n == nil || n.kind != kObject {
		return anyType, nil // true, false or garbage constrains nothing
	}
	ref, hasRef := str(n, "$ref")
	if hasRef && onlyAnnotations(n) {
		return b.ref(ref, depth)
	}
	t := &Type{}
	if hasRef {
		target, err := b.ref(ref, depth)
		if err != nil {
			return nil, err
		}
		merge(t, target)
	}
	if tv := n.get("type"); tv != nil {
		var names []string
		switch tv.kind {
		case kString:
			names = []string{tv.s}
		case kArray:
			for _, e := range tv.arr {
				if e.kind == kString {
					names = append(names, e.s)
				}
			}
		}
		var typed []string
		for _, name := range names {
			if name == "null" {
				t.nullable = true
			} else {
				typed = append(typed, name)
			}
		}
		if len(typed) == 1 {
			t.kind = kindByName(typed[0])
		}
	}
	if t.kind == KindAny {
		switch {
		case n.get("properties") != nil:
			t.kind = KindObject
		case n.get("items") != nil:
			t.kind = KindArray
		}
	}
	if p := n.get("properties"); p != nil && p.kind == kObject {
		if t.props == nil {
			t.props = make(map[string]*Type, len(p.obj))
		}
		for _, m := range p.obj {
			c, err := b.build(m.val, depth+1)
			if err != nil {
				return nil, err
			}
			if _, dup := t.props[m.key]; !dup {
				t.names = append(t.names, m.key)
			}
			t.props[m.key] = c
		}
	}
	if it := n.get("items"); it != nil && t.kind == KindArray {
		c, err := b.build(it, depth+1)
		if err != nil {
			return nil, err
		}
		t.elem = c
	}
	if t.kind == KindArray && t.elem == nil {
		t.elem = anyType
	}
	if a := n.get("allOf"); a != nil && a.kind == kArray {
		for _, s := range a.arr {
			c, err := b.build(s, depth+1)
			if err != nil {
				return nil, err
			}
			merge(t, c)
		}
	}
	for _, key := range []string{"oneOf", "anyOf"} {
		a := n.get(key)
		if a == nil || a.kind != kArray {
			continue
		}
		var alts []*Type
		for _, s := range a.arr {
			c, err := b.build(s, depth+1)
			if err != nil {
				return nil, err
			}
			if s.kind == kObject {
				if tv, _ := str(s, "type"); tv == "null" && len(s.obj) == 1 {
					t.nullable = true
					continue
				}
			}
			alts = append(alts, c)
		}
		if len(alts) == 1 {
			merge(t, alts[0])
		}
	}
	return t, nil
}

// onlyAnnotations reports whether a node with a $ref has no sibling that changes the type.
func onlyAnnotations(n *node) bool {
	for _, m := range n.obj {
		switch m.key {
		case "type", "properties", "items", "oneOf", "anyOf", "allOf":
			return false
		}
	}
	return true
}

func kindByName(s string) Kind {
	switch s {
	case "object":
		return KindObject
	case "array":
		return KindArray
	case "string":
		return KindString
	case "integer":
		return KindInteger
	case "number":
		return KindNumber
	case "boolean":
		return KindBoolean
	}
	return KindAny
}

// merge adds what src says to dst: the kind when dst has none, nullability and properties. dst is never shared.
func merge(dst, src *Type) {
	if dst.kind == KindAny {
		dst.kind = src.kind
		dst.elem = src.elem
	}
	dst.nullable = dst.nullable || src.nullable
	for _, name := range src.names {
		if dst.props == nil {
			dst.props = map[string]*Type{}
		}
		if _, ok := dst.props[name]; !ok {
			dst.names = append(dst.names, name)
			dst.props[name] = src.props[name]
		}
	}
}

func (b *schemaBuilder) ref(ref string, depth int) (*Type, error) {
	if t, ok := b.refs[ref]; ok {
		return t, nil
	}
	if !strings.HasPrefix(ref, "#") {
		return nil, fmt.Errorf("unsupported $ref %q: only references inside the same file are supported", ref)
	}
	target := b.root
	if frag := ref[1:]; frag != "" {
		if frag[0] != '/' {
			return nil, fmt.Errorf("unsupported $ref %q", ref)
		}
		for _, raw := range strings.Split(frag[1:], "/") {
			tok, err := url.PathUnescape(raw)
			if err == nil {
				tok, err = unescapePointerToken(tok)
			}
			if err != nil {
				return nil, fmt.Errorf("bad $ref %q: %v", ref, err)
			}
			switch {
			case target != nil && target.kind == kObject:
				target = target.get(tok)
			case target != nil && target.kind == kArray:
				i, ok := parseIndex(tok)
				if !ok || i >= len(target.arr) {
					target = nil
				} else {
					target = target.arr[i]
				}
			default:
				target = nil
			}
		}
	}
	if target == nil {
		return nil, fmt.Errorf("$ref %q does not point to anything", ref)
	}
	placeholder := &Type{}
	b.refs[ref] = placeholder // set before building, so that a recursive schema ends up pointing at itself
	t, err := b.build(target, depth+1)
	if err != nil {
		return nil, err
	}
	*placeholder = *t
	return placeholder, nil
}

// Lookup returns the type at a path. Row indexes and undecided pointer tokens descend into list items, and so does
// a dotted property name that follows a list, since a dotted path may leave out the row index. An error
// for a path the schema does not have is a *PathError that matches ErrNotInSchema and carries a suggestion.
func (s *Schema) Lookup(p Path) (*Type, error) {
	t := s.root
	for i, seg := range p.segs {
		next, err := s.step(t, seg, p.segs[:i])
		if err != nil {
			return nil, err
		}
		t = next
	}
	return t, nil
}

func (s *Schema) step(t *Type, seg segment, before []segment) (*Type, error) {
	switch {
	case !t.known():
		return anyType, nil
	case t.kind == KindArray && (seg.kind == segIdx || seg.kind == segTok || seg.kind == segAppend):
		return t.elem, nil
	case t.kind == KindArray && seg.kind == segName && t.elem.known():
		// a dotted path leaves out the row index of a list: "group.field" is the field of the items
		return s.step(t.elem, seg, before)
	case t.kind == KindObject && seg.kind != segIdx && seg.kind != segAppend:
		if c, ok := t.props[seg.key]; ok {
			return c, nil
		}
	}
	return nil, s.notInSchema(Path{append(before[:len(before):len(before)], seg)}, t, seg)
}

// notInSchema builds the error for a segment that type t has no place for.
func (s *Schema) notInSchema(p Path, t *Type, seg segment) error {
	e := &PathError{Kind: ErrNotInSchema, Path: p.String(), DataType: s.name}
	parent := p.Parent().String()
	if parent == "" {
		parent = "the root"
	} else {
		parent = fmt.Sprintf("%q", parent)
	}
	switch {
	case t.kind == KindObject && (seg.kind == segName || seg.kind == segKey || seg.kind == segTok):
		e.Msg = fmt.Sprintf("%s has no property %q", parent, seg.key)
		e.Suggestion = closest(seg.key, t.names)
	case t.kind == KindArray:
		e.Msg = fmt.Sprintf("%s is a list; address a property of a row with a row index", parent)
	default:
		e.Msg = fmt.Sprintf("%s is a %s and has no children", parent, t.kind)
	}
	return e
}

// closest returns the candidate with the smallest edit distance to name, when it is near enough to be a typo.
func closest(name string, candidates []string) string {
	best, bestDist := "", 1<<30
	lower := strings.ToLower(name)
	sorted := append([]string(nil), candidates...)
	sort.Strings(sorted)
	for _, c := range sorted {
		d := editDistance(lower, strings.ToLower(c))
		if d < bestDist {
			best, bestDist = c, d
		}
	}
	limit := len([]rune(name)) / 3
	if limit < 2 {
		limit = 2
	}
	if bestDist > limit || best == name {
		return ""
	}
	return best
}

func editDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	prev := make([]int, len(y)+1)
	cur := make([]int, len(y)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(x); i++ {
		cur[0] = i
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(y)]
}
