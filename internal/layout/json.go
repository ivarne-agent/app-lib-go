package layout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// object is a JSON object read for its properties. A property that is present holds its raw JSON, "null"
// included.
type object map[string]json.RawMessage

// parseObject reads a JSON object; ok is false for any other JSON value.
func parseObject(raw json.RawMessage) (o object, ok bool) {
	if firstByte(raw) != '{' {
		return nil, false
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		return nil, false
	}
	return o, true
}

// parseArray reads a JSON array; ok is false for any other JSON value.
func parseArray(raw json.RawMessage) (items []json.RawMessage, ok bool) {
	if firstByte(raw) != '[' {
		return nil, false
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, false
	}
	return items, true
}

func firstByte(raw []byte) byte {
	raw = bytes.TrimLeft(raw, " \t\r\n")
	if len(raw) == 0 {
		return 0
	}
	return raw[0]
}

// valueKind names the JSON type of a property as .NET JsonValueKind does; Undefined when it is not there.
func valueKind(raw json.RawMessage, present bool) string {
	if !present {
		return "Undefined"
	}
	switch firstByte(raw) {
	case '{':
		return "Object"
	case '[':
		return "Array"
	case '"':
		return "String"
	case 't':
		return "True"
	case 'f':
		return "False"
	case 'n':
		return "Null"
	case 0:
		return "Undefined"
	}
	return "Number"
}

func isNull(raw json.RawMessage) bool { return valueKind(raw, true) == "Null" }

// str reads a string property. present is false when the property is missing; a property that is there but not
// a string is ok == false.
func (o object) str(name string) (value string, present, ok bool) {
	raw, present := o[name]
	if !present {
		return "", false, false
	}
	if firstByte(raw) != '"' {
		return "", true, false
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", true, false
	}
	return value, true, true
}

// member is one property of a JSON object, for objects whose property order matters.
type member struct {
	name  string
	value json.RawMessage
}

// members reads the properties of a JSON object in order. A name that is repeated keeps its first place and its
// last value.
func members(raw json.RawMessage) ([]member, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("expected an object")
	}
	var out []member
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, ok := tok.(string)
		if !ok {
			return nil, errors.New("expected a property name")
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		replaced := false
		for i := range out {
			if out[i].name == name {
				out[i].value = value
				replaced = true
			}
		}
		if !replaced {
			out = append(out, member{name, value})
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("unexpected data after the object")
	}
	return out, nil
}

// stringList reads a JSON array of strings; null gives nil.
func stringList(raw json.RawMessage) ([]string, error) {
	if isNull(raw) {
		return nil, nil
	}
	items, ok := parseArray(raw)
	if !ok {
		return nil, fmt.Errorf("expected a list of strings, found %s", valueKind(raw, true))
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		var s string
		if firstByte(item) != '"' || json.Unmarshal(item, &s) != nil {
			return nil, fmt.Errorf("expected a list of strings, found an item of type %s", valueKind(item, true))
		}
		out = append(out, s)
	}
	return out, nil
}
