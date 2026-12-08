package formdata

import "fmt"

// The stored shape.
//
// A document that has a schema always has every property of its schema: an object that is there has all the
// properties of its type, null where nothing was set, and so has every row of a list. This is what the generated
// .NET model gives when it is serialized, and the frontend depends on it: its JSON Patch operations start with a
// `test` of the old value, `{"op":"test","path":"/navn","value":null}`, and a `test` of a path that is missing
// fails. The rule lives here, in the document, so that no caller can end up with an incomplete document:
//
//   - ParseDocument, New and UnmarshalJSON complete the content they read when the document has a schema
//   - AttachSchema completes the content it accepts
//   - Set and AddRow complete the value they store, and an object they create on the way
//   - ApplyPatch completes the result of the patch
//   - Remove of a property sets it to null instead of deleting it (a row is still deleted)
//
// Only objects that are there are completed. A property that holds null, or is an object or list that was never
// set, stays null (.NET writes null for an unset reference property, not an object of nulls) and is completed
// when something is written below it. A list is never given rows. A row that is null stays null.
//
// Completion adds missing properties at the end of the object, in the order of the schema, and never changes
// or moves a property that is there. It is idempotent, and it does not look at the values: a value of the wrong
// type is left for CheckShape to report.

// complete adds the missing properties of t to n and to every object below it. It is a no-op for anything that is
// not an object or list of the shape t describes.
func complete(n *node, t *Type) {
	if n == nil || !t.known() {
		return
	}
	switch {
	case n.kind == kObject && t.kind == KindObject:
		for _, name := range t.names {
			if n.index(name) < 0 {
				n.obj = append(n.obj, member{name, newNull()})
			}
		}
		for _, m := range n.obj {
			if c, ok := t.props[m.key]; ok && c.holdsObjects() {
				complete(m.val, c)
			}
		}
	case n.kind == kArray && t.kind == KindArray && t.elem.holdsObjects():
		for _, e := range n.arr {
			complete(e, t.elem)
		}
	}
}

// holdsObjects reports whether completion has anything to do below a value of this type.
func (t *Type) holdsObjects() bool {
	return t != nil && (t.kind == KindObject || t.kind == KindArray && t.elem.holdsObjects())
}

// completeObject completes the object n that was created at the concrete path at, one level only: what is below
// it is the value being stored, which is completed on its own.
func (d *Document) completeObject(n *node, at Path) {
	if d.schema == nil {
		return
	}
	t, err := d.schema.Lookup(at)
	if err != nil || !t.known() || t.kind != KindObject {
		return
	}
	for _, name := range t.names {
		if n.index(name) < 0 {
			n.obj = append(n.obj, member{name, newNull()})
		}
	}
}

// completeAll completes the whole document, when it has a schema.
func (d *Document) completeAll() {
	if d.schema != nil {
		complete(d.root, d.schema.root)
	}
}

// AttachSchema gives a document that has none the schema of its data type, so that coercion, completion,
// CheckShape and path checking apply to it like to a document that was loaded with WithSchema. Use it on a
// document that was built without a schema; a document of a known data type is better made with
// WithSchema from the start.
//
// The content is checked against the schema as Set checks a value: it is coerced where Set coerces ("12" becomes
// 12 in an integer property), then completed. When it does not fit, because a value has the wrong type or a
// property is not in the schema, AttachSchema returns an error (a *PathError) naming the first problem and the
// document is unchanged. A document that already has the same schema is accepted as it is; one with another
// schema is an error, since its content was already checked against that.
func (d *Document) AttachSchema(s *Schema) error {
	if s == nil {
		return fmt.Errorf("AttachSchema: no schema")
	}
	if d.schema == s {
		return nil
	}
	if d.schema != nil {
		return fmt.Errorf("the document already has the schema of %q, and cannot take the schema of %q", d.schema.name, s.name)
	}
	d.schema = s
	root, err := d.fit(d.root.clone(), s.root, Path{}, placeProp)
	if err != nil {
		d.schema = nil
		return err
	}
	complete(root, s.root)
	d.root = root
	return nil
}

// Configure applies options to an existing document: WithStrict, WithReport and WithAllowUnknownProperties. It
// is how the runtime makes the documents it hands to hooks strict. WithSchema is not applied here, since
// attaching a schema can fail: use AttachSchema.
func (d *Document) Configure(opts ...Option) {
	keep := d.schema
	for _, o := range opts {
		o(d)
	}
	d.schema = keep
}
