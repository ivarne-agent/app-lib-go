package formdata

import (
	"crypto/rand"
	"fmt"
)

// newUUID returns a random (version 4) UUID in the text form of .NET Guid.ToString().
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

const emptyGUID = "00000000-0000-0000-0000-000000000000"

// InitializeRowIDs gives every row, an object that is an item of a list, an altinnRowId that has none: a random
// UUID in the text form of a .NET Guid, as the first property of the row. A row whose altinnRowId is missing,
// null, empty or the empty Guid gets a new one; an id that is there stays. It reports whether anything changed.
//
// This is InitializeAltinnRowIds of IFormDataWrapper. The runtime calls it before a patch is saved and when form
// data is read for the frontend. Unlike .NET, which does it for the row classes the model generator marks, it
// applies to all lists of objects, including lists inside rows.
func (d *Document) InitializeRowIDs() bool { return initRowIDs(d.root, false) }

// RemoveRowIDs removes the altinnRowId of every row. It reports whether anything changed. The runtime calls it
// when a task ends, so that finished data carries no row ids, and when form data is read without row ids.
func (d *Document) RemoveRowIDs() bool { return dropRowIDs(d.root) }

func initRowIDs(n *node, isRow bool) bool {
	if n == nil {
		return false
	}
	changed := false
	switch n.kind {
	case kObject:
		if isRow {
			id := n.get(rowIDKey)
			if id == nil || id.kind != kString || id.s == "" || id.s == emptyGUID {
				v := newString(newUUID())
				if i := n.index(rowIDKey); i >= 0 {
					n.obj[i].val = v
				} else {
					n.obj = append(n.obj, member{})
					copy(n.obj[1:], n.obj)
					n.obj[0] = member{rowIDKey, v}
				}
				changed = true
			}
		}
		for _, m := range n.obj {
			if m.key != rowIDKey && initRowIDs(m.val, false) {
				changed = true
			}
		}
	case kArray:
		for _, e := range n.arr {
			if initRowIDs(e, true) {
				changed = true
			}
		}
	}
	return changed
}

func dropRowIDs(n *node) bool {
	if n == nil {
		return false
	}
	changed := false
	switch n.kind {
	case kObject:
		for _, m := range n.obj {
			if dropRowIDs(m.val) {
				changed = true
			}
		}
	case kArray:
		for _, e := range n.arr {
			if e != nil && e.kind == kObject && e.index(rowIDKey) >= 0 {
				e.del(rowIDKey)
				changed = true
			}
			if dropRowIDs(e) {
				changed = true
			}
		}
	}
	return changed
}
