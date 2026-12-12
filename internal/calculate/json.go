package calculate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/expr"
)

// node is a JSON value with the properties of an object in their order, the order the results of calculations
// are written in.
type node struct {
	kind    kind
	b       bool
	num     float64 // the number as a double, as .NET reads a result
	s       string
	items   []node
	members []member
}

type member struct {
	key string
	val node
}

type kind uint8

const (
	kNull kind = iota
	kBool
	kNumber
	kString
	kArray
	kObject
)

// valueKind is the name of the JsonValueKind of n, as .NET writes it in its log messages.
func (n node) valueKind() string {
	switch n.kind {
	case kBool:
		if n.b {
			return "True"
		}
		return "False"
	case kNumber:
		return "Number"
	case kString:
		return "String"
	case kArray:
		return "Array"
	case kObject:
		return "Object"
	}
	return "Null"
}

// fromExpr converts the result of an expression. Undefined is null.
func fromExpr(v expr.Value) (node, error) {
	switch v.Kind() {
	case expr.KindBool:
		b, _ := v.AsBool()
		return node{kind: kBool, b: b}, nil
	case expr.KindNumber:
		f, _ := v.AsNumber()
		return node{kind: kNumber, num: f}, nil
	case expr.KindString:
		s, _ := v.AsString()
		return node{kind: kString, s: s}, nil
	case expr.KindObject, expr.KindArray:
		return parseNode([]byte(v.JSON()))
	}
	return node{}, nil
}

// parseNode reads one JSON value. Nesting is limited, so that malformed input cannot exhaust the stack.
func parseNode(data []byte) (node, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := readNode(dec, 0)
	if err != nil {
		return node{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return node{}, errors.New("invalid JSON: more than one value")
	}
	return n, nil
}

const maxDepth = 256

func readNode(dec *json.Decoder, depth int) (node, error) {
	if depth > maxDepth {
		return node{}, errors.New("invalid JSON: nested too deeply")
	}
	tok, err := dec.Token()
	if err != nil {
		return node{}, fmt.Errorf("invalid JSON: %w", err)
	}
	switch t := tok.(type) {
	case nil:
		return node{}, nil
	case bool:
		return node{kind: kBool, b: t}, nil
	case string:
		return node{kind: kString, s: t}, nil
	case json.Number:
		// A number beyond the range of a double is an infinity, as .NET double.Parse gives.
		f, _ := strconv.ParseFloat(string(t), 64)
		return node{kind: kNumber, num: f}, nil
	case json.Delim:
		switch t {
		case '[':
			n := node{kind: kArray, items: []node{}}
			for dec.More() {
				item, err := readNode(dec, depth+1)
				if err != nil {
					return node{}, err
				}
				n.items = append(n.items, item)
			}
			_, err := dec.Token()
			return n, err
		case '{':
			n := node{kind: kObject, members: []member{}}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return node{}, err
				}
				key, _ := keyTok.(string)
				val, err := readNode(dec, depth+1)
				if err != nil {
					return node{}, err
				}
				n.members = append(n.members, member{key, val})
			}
			_, err := dec.Token()
			return n, err
		}
	}
	return node{}, errors.New("invalid JSON")
}

// encodeKey writes the name of m and the colon.
func (m member) encodeKey(b *strings.Builder) {
	q, _ := json.Marshal(m.key)
	b.Write(q)
	b.WriteByte(':')
}

// rawJSON is JSON text to write with formdata.Document.Set.
func rawJSON(s string) json.RawMessage { return json.RawMessage(s) }

// encode writes n as JSON, a number as the shortest text that reads back as the same double.
func (n node) encode(b *strings.Builder) {
	switch n.kind {
	case kNull:
		b.WriteString("null")
	case kBool:
		b.WriteString(strconv.FormatBool(n.b))
	case kNumber:
		b.WriteString(strconv.FormatFloat(n.num, 'g', -1, 64))
	case kString:
		q, _ := json.Marshal(n.s)
		b.Write(q)
	case kArray:
		b.WriteByte('[')
		for i, it := range n.items {
			if i > 0 {
				b.WriteByte(',')
			}
			it.encode(b)
		}
		b.WriteByte(']')
	case kObject:
		b.WriteByte('{')
		for i, m := range n.members {
			if i > 0 {
				b.WriteByte(',')
			}
			m.encodeKey(b)
			m.val.encode(b)
		}
		b.WriteByte('}')
	}
}
