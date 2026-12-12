package expr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/jmespath/go-jmespath"
)

// items splits an array into its values.
func (v Value) items() ([]Value, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(v.s)))
	if _, err := dec.Token(); err != nil {
		return nil, newError("Invalid list: " + err.Error())
	}
	var items []Value
	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, newError("Invalid list: " + err.Error())
		}
		item, err := FromJSON(raw)
		if err != nil {
			return nil, newError("Invalid list: " + err.Error())
		}
		items = append(items, item)
	}
	return items, nil
}

func list(args []Value) (Value, error) {
	var b bytes.Buffer
	b.WriteByte('[')
	for i, arg := range args {
		if i > 0 {
			b.WriteByte(',')
		}
		data, err := arg.MarshalJSON()
		if err != nil {
			return Undefined, newError(err.Error())
		}
		b.Write(data)
	}
	b.WriteByte(']')
	return Value{kind: KindArray, s: b.String()}, nil
}

func object(args []Value) (Value, error) {
	if len(args)%2 == 1 {
		return Undefined, typeError("The object function must have an even number of arguments.", "object", args)
	}
	keys := make(map[string]bool, len(args)/2)
	for i := 0; i < len(args); i += 2 {
		if args[i].Kind() != KindString {
			return Undefined, typeError("Object keys must be strings.", "object", args)
		}
	}
	for i := 0; i < len(args); i += 2 {
		key, _ := args[i].AsString()
		if keys[key] {
			return Undefined, typeError("Object keys must be unique.", "object", args)
		}
		keys[key] = true
	}
	var b bytes.Buffer
	b.WriteByte('{')
	for i := 0; i < len(args); i += 2 {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := args[i].AsString()
		b.WriteString(quote(key))
		b.WriteByte(':')
		data, err := args[i+1].MarshalJSON()
		if err != nil {
			return Undefined, newError(err.Error())
		}
		b.Write(data)
	}
	b.WriteByte('}')
	return Value{kind: KindObject, s: b.String()}, nil
}

func jmespathFunc(args []Value) (Value, error) {
	if len(args) != 2 {
		return Undefined, typeError(fmt.Sprintf("Expected 2 argument(s), got %d", len(args)), "jmespath", args)
	}
	query, ok := args[1].AsString()
	if !ok {
		return Undefined, typeError("Expected argument to be string, got "+args[1].JSON(), "jmespath", args)
	}
	result, err := searchJMESPath(args[0], query)
	if err != nil {
		return Undefined, typeError(fmt.Sprintf(`Jmespath error: "%s"`, err.Error()), "jmespath", []Value{args[0], String(query)})
	}
	return result, nil
}

// searchJMESPath runs the query on the JSON text of data, as .NET runs it on ExpressionValue.ToString, and reads
// the result back as a value.
//
// The library works on Go maps, which have no order. An object that the query returns as it was in the data is
// written with its properties in the order of the data, which is what .NET gives; an object the query builds (a
// multiselect hash, merge) is written with sorted property names, where .NET keeps the order of the query.
func searchJMESPath(data Value, query string) (result Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	order := map[uintptr][]string{}
	dec := json.NewDecoder(strings.NewReader(data.JSON()))
	input, err := decodeOrdered(dec, order, 0)
	if err != nil {
		return Undefined, err
	}
	compiled, err := jmespath.Compile(query)
	if err != nil {
		return Undefined, err
	}
	out, err := compiled.Search(input)
	if err != nil {
		return Undefined, err
	}
	var text bytes.Buffer
	if err := encodeOrdered(&text, out, order, 0); err != nil {
		return Undefined, err
	}
	return FromJSON(text.Bytes())
}

// decodeOrdered reads a JSON value into the types encoding/json gives (map[string]any, []any, float64, ...) and
// records the property order of every object under the identity of its map.
func decodeOrdered(dec *json.Decoder, order map[uintptr][]string, depth int) (any, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("JSON is nested too deeply")
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return tok, nil
	}
	switch delim {
	case '{':
		obj := map[string]any{}
		var keys []string
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, _ := keyTok.(string)
			value, err := decodeOrdered(dec, order, depth+1)
			if err != nil {
				return nil, err
			}
			if _, seen := obj[key]; !seen {
				keys = append(keys, key)
			}
			obj[key] = value
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		order[reflect.ValueOf(obj).Pointer()] = keys
		return obj, nil
	case '[':
		arr := []any{}
		for dec.More() {
			value, err := decodeOrdered(dec, order, depth+1)
			if err != nil {
				return nil, err
			}
			arr = append(arr, value)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return arr, nil
	}
	return nil, fmt.Errorf("unexpected %v in JSON", delim)
}

// encodeOrdered writes a query result as JSON. An object known from decodeOrdered keeps its property order when
// it still has the same properties; any other object is written with sorted names.
func encodeOrdered(b *bytes.Buffer, v any, order map[uintptr][]string, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("JSON is nested too deeply")
	}
	switch t := v.(type) {
	case map[string]any:
		keys, known := order[reflect.ValueOf(t).Pointer()]
		if !known || len(keys) != len(t) {
			keys = slices.Sorted(maps.Keys(t))
		}
		b.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(quote(key))
			b.WriteByte(':')
			if err := encodeOrdered(b, t[key], order, depth+1); err != nil {
				return err
			}
		}
		b.WriteByte('}')
		return nil
	case []any:
		b.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encodeOrdered(b, item, order, depth+1); err != nil {
				return err
			}
		}
		b.WriteByte(']')
		return nil
	}
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	b.Truncate(b.Len() - 1) // the newline Encode adds
	return nil
}
