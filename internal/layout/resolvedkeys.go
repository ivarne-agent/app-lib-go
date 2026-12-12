package layout

import (
	"fmt"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/formdata"
)

// ResolvedKeys returns every indexed field a base field of the data element stands for, in data order (.NET
// LayoutEvaluatorState.GetResolvedKeys and DataModelWrapper.GetResolvedKeys). A list in the middle of the path is
// expanded over its rows, skipping rows that are null: "people.names.name" gives "people[0].names[0].name",
// "people[0].names[1].name" and so on. A list at the end of the path is the list itself ("people"); "people[]"
// gives every row and "people[2]" the one row. A property that is not in the model gives nothing, and so does a
// list that is missing or null, or a row index beyond the list.
//
// Whether a property is in the model and whether it is a list comes from the schema of the document; without a
// schema it comes from the data, so a property that is missing from the data is not in the model. A property
// that is not a list but is followed by more of the path is descended into even when it is null, as .NET does
// with the declared type, so with a schema "a.b" gives "a.b" when a is null.
func (s *State) ResolvedKeys(ref DataReference) ([]DataReference, error) {
	doc, err := s.document(ref.DataElementID)
	if err != nil {
		return nil, err
	}
	keys, err := resolvedKeys(doc, ref.Field)
	if err != nil {
		return nil, err
	}
	out := make([]DataReference, len(keys))
	for i, k := range keys {
		out[i] = DataReference{DataElementID: ref.DataElementID, Field: k}
	}
	return out, nil
}

func resolvedKeys(doc *formdata.Document, field string) ([]string, error) {
	parts := strings.Split(field, ".")
	keyParts := make([]keyPart, len(parts))
	for i, p := range parts {
		kp, err := parseKeyPart(p)
		if err != nil {
			return nil, err
		}
		keyParts[i] = kp
	}
	var root *formdata.Type
	if sc := doc.Schema(); sc != nil {
		root = sc.Root()
	}
	r := keyResolver{doc: doc, parts: keyParts}
	r.walk(0, "", root, true)
	return r.out, nil
}

// keyPart is one dot-separated part of a field: a name, with a row index ("a[2]") or an empty index ("a[]").
type keyPart struct {
	name       string
	index      int // -1 when there is none
	emptyIndex bool
}

// parseKeyPart reads a part as .NET DataModelWrapper.ParseKeyPart does.
func parseKeyPart(s string) (keyPart, error) {
	if s == "" {
		return keyPart{}, fmt.Errorf("Tried to parse empty part of dataModel key")
	}
	if !strings.HasSuffix(s, "]") {
		return keyPart{name: s, index: -1}, nil
	}
	if name, ok := strings.CutSuffix(s, "[]"); ok {
		return keyPart{name: name, index: -1, emptyIndex: true}, nil
	}
	open := strings.LastIndexByte(s, '[')
	name, digits := "", ""
	if open > 0 {
		name, digits = s[:open], s[open+1:len(s)-1]
	}
	n, err := strconv.Atoi(digits)
	if name == "" || strings.ContainsAny(name, " \t\r\n[]") || err != nil || n < 0 || strings.ContainsAny(digits, "+-") {
		return keyPart{}, fmt.Errorf("invalid part %q of dataModel key", s)
	}
	return keyPart{name: name, index: n}, nil
}

type keyResolver struct {
	doc   *formdata.Document
	parts []keyPart
	out   []string
}

func joinKey(current, key string) string {
	if current == "" {
		return key
	}
	return current + "." + key
}

// walk resolves the parts from i on. current is the resolved path so far, typ its schema type (nil without a
// schema or under a node the schema does not constrain) and exists whether there is a non-null value at it.
func (r *keyResolver) walk(i int, current string, typ *formdata.Type, exists bool) {
	if i == len(r.parts) {
		r.out = append(r.out, current)
		return
	}
	part := r.parts[i]
	last := i == len(r.parts)-1
	path := joinKey(current, part.name)

	var value formdata.Value
	if exists {
		value = r.doc.Get(path)
	}
	valueExists := exists && value.Err() == nil && value.Exists()

	var childType *formdata.Type
	isList := false
	if typ != nil && typ.Kind() != formdata.KindAny {
		t, ok := typ.Property(part.name)
		if !ok {
			return
		}
		childType = t
		isList = t.Kind() == formdata.KindArray
	} else {
		if !valueExists {
			return
		}
		isList = value.IsArray()
	}

	if !isList {
		if last {
			r.out = append(r.out, path)
			return
		}
		r.walk(i+1, path, childType, valueExists && !value.IsNull())
		return
	}

	if last && part.index < 0 && !part.emptyIndex {
		r.out = append(r.out, path)
		return
	}
	if !valueExists || !value.IsArray() {
		return
	}
	var elem *formdata.Type
	if childType != nil {
		elem = childType.Elem()
	}
	visit := func(n int) {
		rowPath := path + "[" + strconv.Itoa(n) + "]"
		row := r.doc.Get(rowPath)
		if row.Err() != nil || !row.Exists() || row.IsNull() {
			return
		}
		r.walk(i+1, rowPath, elem, true)
	}
	if part.index >= 0 {
		if part.index < value.Len() {
			visit(part.index)
		}
		return
	}
	for n := range value.Len() {
		visit(n)
	}
}
