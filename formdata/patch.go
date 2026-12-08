package formdata

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Patch operation names (RFC 6902).
const (
	OpAdd     = "add"
	OpRemove  = "remove"
	OpReplace = "replace"
	OpMove    = "move"
	OpCopy    = "copy"
	OpTest    = "test"
)

// Errors of a patch, matched with errors.Is on the error from ApplyPatch or from decoding a PatchOperation.
var (
	// ErrInvalidPatch is a patch that is malformed: an unknown op, a missing member, a pointer that is not RFC
	// 6901, a value with duplicate property names. The API layer answers 400 (.NET: 400 from model binding).
	ErrInvalidPatch = errors.New("invalid JSON Patch")
	// ErrPatchFailed is an operation that cannot be applied to this document: a path that does not exist, an array
	// index out of range, a parent that is not a container, a test of a path that does not exist. The API layer
	// answers 422 (.NET: 422 for every failed operation that is not a test failure).
	ErrPatchFailed = errors.New("JSON Patch operation failed")
	// ErrPatchTestFailed is a test operation whose target exists and holds another value: the document is not in
	// the state the patch expects. The API layer answers 409 and returns the current document so the client can
	// resync, as .NET does with DataPatchError.
	ErrPatchTestFailed = errors.New("JSON Patch test failed")
)

// PatchError is the error of ApplyPatch: which operation failed (Index into the patch) and why. Kind is
// ErrPatchFailed, ErrPatchTestFailed or ErrInvalidPatch.
type PatchError struct {
	Index     int
	Operation PatchOperation
	Kind      error
	Msg       string
}

func (e *PatchError) Error() string {
	return fmt.Sprintf("%v: operation %d (%s %q): %s", e.Kind, e.Index, e.Operation.Op, e.Operation.Path, e.Msg)
}

func (e *PatchError) Unwrap() error { return e.Kind }

// PatchOperation is one operation of a JSON Patch document in its wire format. Path and From are JSON Pointers.
// Value is raw JSON, present for add, replace and test (null is a value), absent for the others.
//
// Decoding with encoding/json validates the operation (ErrInvalidPatch): known op, required members, pointer
// syntax and a value without duplicate property names. Like the .NET API, move and copy are valid here;
// an API that refuses them checks Op after decoding.
type PatchOperation struct {
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	From  string          `json:"from,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler and validates the operation.
func (o *PatchOperation) UnmarshalJSON(data []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		return fmt.Errorf("%w: an operation must be an object: %v", ErrInvalidPatch, err)
	}
	*o = PatchOperation{}
	var present struct{ op, path, from bool }
	for key, raw := range members {
		var err error
		switch key {
		case "op":
			present.op = true
			err = json.Unmarshal(raw, &o.Op)
		case "path":
			present.path = true
			err = json.Unmarshal(raw, &o.Path)
		case "from":
			present.from = true
			err = json.Unmarshal(raw, &o.From)
		case "value":
			o.Value = raw
		}
		if err != nil {
			return fmt.Errorf("%w: %q must be a string", ErrInvalidPatch, key)
		}
	}
	if !present.op || !present.path {
		return fmt.Errorf("%w: an operation needs op and path", ErrInvalidPatch)
	}
	if o.Op == OpMove || o.Op == OpCopy {
		if !present.from {
			return fmt.Errorf("%w: %s needs from", ErrInvalidPatch, o.Op)
		}
	}
	return o.Validate()
}

// Validate checks the operation as decoding does, including that its value is valid JSON. ApplyPatch validates operations that
// were not decoded, such as ones written in Go.
func (o *PatchOperation) Validate() error {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalidPatch, fmt.Sprintf(format, args...))
	}
	switch o.Op {
	case OpAdd, OpReplace, OpTest:
		if o.Value == nil {
			return fail("%s needs a value", o.Op)
		}
		if _, err := parseNode(o.Value); err != nil {
			return fail("the value of %s %q: %v", o.Op, o.Path, err)
		}
	case OpRemove:
	case OpMove, OpCopy:
		if _, err := ParsePointer(o.From); err != nil {
			return fail("from: %v", err)
		}
	default:
		return fail("unknown op %q", o.Op)
	}
	if _, err := ParsePointer(o.Path); err != nil {
		return fail("path: %v", err)
	}
	return nil
}

// ApplyPatch applies the operations in order, in place. It is atomic: when an operation fails, the document is
// left exactly as it was and the error is a *PatchError that says which. The operations see each other's
// effects, as RFC 6902 says.
//
// Pointer tokens are resolved against the data: a token addresses a row when the parent is a list and a property
// when it is an object. The patch is not checked against the schema; run CheckShape on the result, and roll back
// (by working on a Clone) when it reports errors. The operations work on the plain JSON, so a remove deletes the
// property; when the document has a schema the result is completed afterwards (see complete.go), and a
// property that was removed is null again.
func (d *Document) ApplyPatch(ops []PatchOperation) error {
	if len(ops) == 0 {
		return nil
	}
	work := d.root.clone()
	for i := range ops {
		op := &ops[i]
		fail := func(kind error, format string, args ...any) error {
			return &PatchError{Index: i, Operation: *op, Kind: kind, Msg: fmt.Sprintf(format, args...)}
		}
		var value *node // Value, parsed now: it may have been changed since the operation was decoded
		if op.Op == OpAdd || op.Op == OpReplace || op.Op == OpTest {
			if op.Value == nil {
				return fail(ErrInvalidPatch, "%s needs a value", op.Op)
			}
			var err error
			if value, err = parseNode(op.Value); err != nil {
				return fail(ErrInvalidPatch, "the value of %s %q: %v", op.Op, op.Path, err)
			}
		}
		toks, err := pointerTokens(op.Path)
		if err != nil {
			return fail(ErrInvalidPatch, "%v", err)
		}
		var opErr error
		switch op.Op {
		case OpAdd:
			opErr = addAt(&work, toks, value)
		case OpReplace:
			opErr = replaceAt(&work, toks, value)
		case OpRemove:
			_, opErr = removeAt(&work, toks)
		case OpTest:
			target, ok := lookupTokens(work, toks)
			switch {
			case !ok:
				opErr = failf("the path does not exist")
			case !nodeEqual(target, value):
				opErr = &opFail{kind: ErrPatchTestFailed, msg: "the value at the path is not the expected value"}
			}
		case OpCopy, OpMove:
			from, ferr := pointerTokens(op.From)
			if ferr != nil {
				return fail(ErrInvalidPatch, "from: %v", ferr)
			}
			opErr = copyOrMove(&work, op.Op == OpMove, from, toks)
		default:
			return fail(ErrInvalidPatch, "unknown op %q", op.Op)
		}
		if opErr != nil {
			var f *opFail
			if errors.As(opErr, &f) {
				return fail(f.kind, "%s", f.msg)
			}
			return fail(ErrPatchFailed, "%v", opErr)
		}
	}
	if d.schema != nil {
		complete(work, d.schema.root) // a property the patch removed is null again, as in the .NET model
	}
	d.root = work
	return nil
}

// opFail is the failure of one operation, before it is given its index.
type opFail struct {
	kind error
	msg  string
}

func (e *opFail) Error() string { return e.msg }

func failf(format string, args ...any) error {
	return &opFail{kind: ErrPatchFailed, msg: fmt.Sprintf(format, args...)}
}

func pointerTokens(ptr string) ([]string, error) {
	p, err := ParsePointer(ptr)
	if err != nil {
		return nil, err
	}
	toks := make([]string, len(p.segs))
	for i, s := range p.segs {
		toks[i] = s.key // "-" for the append token
	}
	return toks, nil
}

// arrayIndex reads a token as the index of an existing or next position, RFC 6901 style: digits, no leading zero.
func arrayIndex(tok string) (int, bool) {
	if !isPointerIndex(tok) {
		return 0, false
	}
	return parseIndex(tok)
}

func lookupTokens(root *node, toks []string) (*node, bool) {
	cur := root
	for _, t := range toks {
		switch cur.kind {
		case kObject:
			if cur = cur.get(t); cur == nil {
				return nil, false
			}
		case kArray:
			i, ok := arrayIndex(t)
			if !ok || i >= len(cur.arr) {
				return nil, false
			}
			cur = cur.arr[i]
		default:
			return nil, false
		}
	}
	return cur, true
}

func replaceRoot(root **node, v *node) error {
	if v.kind != kObject {
		return failf("the root of form data must be an object")
	}
	*root = v
	return nil
}

func addAt(root **node, toks []string, v *node) error {
	if len(toks) == 0 {
		return replaceRoot(root, v)
	}
	parent, ok := lookupTokens(*root, toks[:len(toks)-1])
	if !ok {
		return failf("the parent of the path does not exist")
	}
	last := toks[len(toks)-1]
	switch parent.kind {
	case kObject:
		parent.set(last, v)
	case kArray:
		if last == "-" {
			parent.arr = append(parent.arr, v)
			return nil
		}
		i, ok := arrayIndex(last)
		if !ok || i > len(parent.arr) {
			return failf("%q is not a valid position in a list of %d rows", last, len(parent.arr))
		}
		parent.arr = append(parent.arr, nil)
		copy(parent.arr[i+1:], parent.arr[i:])
		parent.arr[i] = v
	default:
		return failf("the parent of the path is a %s", parent.kind)
	}
	return nil
}

func replaceAt(root **node, toks []string, v *node) error {
	if len(toks) == 0 {
		return replaceRoot(root, v)
	}
	if _, ok := lookupTokens(*root, toks); !ok {
		return failf("the path does not exist")
	}
	parent, _ := lookupTokens(*root, toks[:len(toks)-1])
	last := toks[len(toks)-1]
	if parent.kind == kObject {
		parent.set(last, v)
	} else {
		i, _ := arrayIndex(last)
		parent.arr[i] = v
	}
	return nil
}

func removeAt(root **node, toks []string) (*node, error) {
	if len(toks) == 0 {
		return nil, failf("the root cannot be removed")
	}
	target, ok := lookupTokens(*root, toks)
	if !ok {
		return nil, failf("the path does not exist")
	}
	parent, _ := lookupTokens(*root, toks[:len(toks)-1])
	last := toks[len(toks)-1]
	if parent.kind == kObject {
		parent.del(last)
	} else {
		i, _ := arrayIndex(last)
		parent.arr = append(parent.arr[:i], parent.arr[i+1:]...)
	}
	return target, nil
}

func copyOrMove(root **node, move bool, from, to []string) error {
	src, ok := lookupTokens(*root, from)
	if !ok {
		return failf("the from path does not exist")
	}
	if move {
		if len(to) > len(from) && equalTokens(from, to[:len(from)]) {
			return failf("a value cannot be moved into itself")
		}
		if equalTokens(from, to) {
			return nil
		}
		moved, err := removeAt(root, from)
		if err != nil {
			return err
		}
		return addAt(root, to, moved)
	}
	return addAt(root, to, src.clone())
}

func equalTokens(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
