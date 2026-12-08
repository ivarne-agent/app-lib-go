package instance

import (
	"encoding/json"
	"reflect"
	"strings"
)

// Every model type below keeps the JSON properties it has no field for in an Extra map, and writes them back
// when it is marshalled. A newer Storage can add properties to Instance, DataElement or ProcessState; an app
// that reads such an object, changes a field and sends it back (the instance template, the process state,
// data element metadata) must not drop them, and the .NET models would not either, because Storage owns the
// schema and the app is a pass-through for what it does not know.
//
// Extra values are raw JSON, exactly as received. A property that has a field never ends up in Extra.

// unmarshalExtra decodes data into plain, a pointer to the model type under a method-less alias (to avoid
// calling UnmarshalJSON recursively), and stores unknown properties in extra.
func unmarshalExtra(data []byte, plain any, extra *map[string]json.RawMessage) error {
	if err := json.Unmarshal(data, plain); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil || all == nil {
		// null, or not an object: the first Unmarshal already decided what that means.
		*extra = nil
		return nil
	}
	for _, name := range jsonNames(reflect.TypeOf(plain).Elem()) {
		for key := range all {
			// encoding/json matches property names case-insensitively, so unknown means unknown in any case.
			if strings.EqualFold(key, name) {
				delete(all, key)
			}
		}
	}
	if len(all) == 0 {
		all = nil
	}
	*extra = all
	return nil
}

// marshalExtra encodes plain (the model under its alias, as a value) and adds the extra properties that plain
// does not set itself.
func marshalExtra(plain any, extra map[string]json.RawMessage) ([]byte, error) {
	known, err := json.Marshal(plain)
	if err != nil || len(extra) == 0 {
		return known, err
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(known, &merged); err != nil {
		return nil, err
	}
	for k, v := range extra {
		if _, ok := merged[k]; !ok {
			merged[k] = v
		}
	}
	return json.Marshal(merged)
}

// jsonNames lists the JSON property names of a struct type's exported fields.
func jsonNames(t reflect.Type) []string {
	var names []string
	for f := range t.Fields() {
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch name {
		case "-":
			continue
		case "":
			name = f.Name
		}
		names = append(names, name)
	}
	return names
}
