package formdata

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"
)

// maxDepth is the deepest nesting Parse accepts. It keeps every recursive walk in this package bounded.
const maxDepth = 256

type kind uint8

const (
	kNull kind = iota
	kBool
	kNumber
	kString
	kArray
	kObject
)

func (k kind) String() string {
	switch k {
	case kNull:
		return "null"
	case kBool:
		return "boolean"
	case kNumber:
		return "number"
	case kString:
		return "string"
	case kArray:
		return "array"
	case kObject:
		return "object"
	}
	return "unknown"
}

type member struct {
	key string
	val *node
}

// node is one JSON value. A nil *node means "missing", which is a different state from a node of kind kNull.
type node struct {
	kind kind
	b    bool     // kBool
	s    string   // kString, and the source text of a kNumber
	arr  []*node  // kArray
	obj  []member // kObject, in document order
}

func newString(s string) *node { return &node{kind: kString, s: s} }
func newNumber(s string) *node { return &node{kind: kNumber, s: s} }
func newBool(b bool) *node     { return &node{kind: kBool, b: b} }
func newNull() *node           { return &node{kind: kNull} }

func (n *node) index(key string) int {
	for i := range n.obj {
		if n.obj[i].key == key {
			return i
		}
	}
	return -1
}

// get returns the member value, or nil when n has no such member.
func (n *node) get(key string) *node {
	if i := n.index(key); i >= 0 {
		return n.obj[i].val
	}
	return nil
}

// set replaces the member value, or appends the member when it is new.
func (n *node) set(key string, v *node) {
	if i := n.index(key); i >= 0 {
		n.obj[i].val = v
		return
	}
	n.obj = append(n.obj, member{key, v})
}

// lookup returns a function that finds members by name. Object lookup is a linear scan, which is the fastest
// for the few members of a form object; for a large object (a hostile one, say) a map keeps whole-object
// comparisons linear.
func (n *node) lookup() func(string) *node {
	if len(n.obj) <= 32 {
		return n.get
	}
	m := make(map[string]*node, len(n.obj))
	for _, mem := range n.obj {
		m[mem.key] = mem.val
	}
	return func(k string) *node { return m[k] }
}

func (n *node) del(key string) {
	if i := n.index(key); i >= 0 {
		n.obj = append(n.obj[:i], n.obj[i+1:]...)
	}
}

func (n *node) clone() *node {
	if n == nil {
		return nil
	}
	c := &node{kind: n.kind, b: n.b, s: n.s}
	if n.arr != nil {
		c.arr = make([]*node, len(n.arr))
		for i, e := range n.arr {
			c.arr[i] = e.clone()
		}
	}
	if n.obj != nil {
		c.obj = make([]member, len(n.obj))
		for i, m := range n.obj {
			c.obj[i] = member{m.key, m.val.clone()}
		}
	}
	return c
}

// nodeEqual is JSON equality: object member order is irrelevant and numbers are compared by value.
func nodeEqual(a, b *node) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case kBool:
		return a.b == b.b
	case kString:
		return a.s == b.s
	case kNumber:
		return numberEqual(a.s, b.s)
	case kArray:
		if len(a.arr) != len(b.arr) {
			return false
		}
		for i := range a.arr {
			if !nodeEqual(a.arr[i], b.arr[i]) {
				return false
			}
		}
	case kObject:
		if len(a.obj) != len(b.obj) {
			return false
		}
		find := b.lookup()
		for _, m := range a.obj {
			if !nodeEqual(m.val, find(m.key)) {
				return false
			}
		}
	}
	return true
}

// ErrSyntax is wrapped by the errors of Parse and ParsePatch for text that is not valid JSON.
var ErrSyntax = errors.New("invalid JSON")

// parseNode reads exactly one JSON value. Duplicate member names, invalid UTF-8 and nesting deeper than maxDepth
// are errors. Numbers keep their source text.
func parseNode(data []byte) (*node, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	n, err := readNode(dec, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected data after the top-level value")
		}
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	return n, nil
}

func readNode(dec *jsontext.Decoder, depth int) (*node, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("nesting deeper than %d", maxDepth)
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	switch tok.Kind() {
	case 'n':
		return newNull(), nil
	case 't':
		return newBool(true), nil
	case 'f':
		return newBool(false), nil
	case '"':
		return newString(tok.String()), nil
	case '0':
		return newNumber(tok.String()), nil
	case '[':
		n := &node{kind: kArray, arr: []*node{}}
		for dec.PeekKind() != ']' {
			e, err := readNode(dec, depth+1)
			if err != nil {
				return nil, err
			}
			n.arr = append(n.arr, e)
		}
		_, err := dec.ReadToken()
		return n, err
	case '{':
		n := &node{kind: kObject, obj: []member{}}
		for dec.PeekKind() != '}' {
			k, err := dec.ReadToken()
			if err != nil {
				return nil, err
			}
			key := k.String() // before the next read, which voids the token
			v, err := readNode(dec, depth+1)
			if err != nil {
				return nil, err
			}
			n.obj = append(n.obj, member{key, v})
		}
		_, err := dec.ReadToken()
		return n, err
	}
	return nil, fmt.Errorf("unexpected token %q", tok.String())
}

// appendJSON writes compact JSON, keeping member order and number text.
func (n *node) appendJSON(dst []byte) []byte {
	if n == nil {
		return append(dst, "null"...)
	}
	switch n.kind {
	case kNull:
		return append(dst, "null"...)
	case kBool:
		return strconv.AppendBool(dst, n.b)
	case kNumber:
		return append(dst, n.s...)
	case kString:
		return appendQuoted(dst, n.s)
	case kArray:
		dst = append(dst, '[')
		for i, e := range n.arr {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = e.appendJSON(dst)
		}
		return append(dst, ']')
	default:
		dst = append(dst, '{')
		for i, m := range n.obj {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendQuoted(dst, m.key)
			dst = append(dst, ':')
			dst = m.val.appendJSON(dst)
		}
		return append(dst, '}')
	}
}

const hexDigits = "0123456789abcdef"

func appendQuoted(dst []byte, s string) []byte {
	dst = append(dst, '"')
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			dst = append(dst, '\\', c)
		case c == '\n':
			dst = append(dst, '\\', 'n')
		case c == '\r':
			dst = append(dst, '\\', 'r')
		case c == '\t':
			dst = append(dst, '\\', 't')
		case c < 0x20:
			dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
		case c < utf8.RuneSelf:
			dst = append(dst, c)
		default:
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size == 1 {
				dst = append(dst, "�"...)
			} else {
				dst = append(dst, s[i:i+size]...)
			}
			i += size
			continue
		}
		i++
	}
	return append(dst, '"')
}
