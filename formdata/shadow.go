package formdata

import "strings"

// RemovePrefixed removes every object property whose name starts with prefix, at any depth, including inside rows:
// the shadow fields of a data type (appLogic.shadowFields), which .NET strips when the task ends
// (CommonTaskFinalization, JsonSerializerIgnorePrefix). In a document with a schema the property is set to null, as
// Remove does, since the stored shape has every property of the schema and the .NET model reads a stripped property
// back as null; without a schema it is deleted. It reports whether anything changed. An empty prefix does nothing.
func (d *Document) RemovePrefixed(prefix string) bool {
	if prefix == "" {
		return false
	}
	return removePrefixed(d.root, prefix, d.schema != nil)
}

func removePrefixed(n *node, prefix string, nullify bool) bool {
	if n == nil {
		return false
	}
	changed := false
	switch n.kind {
	case kObject:
		kept := n.obj[:0]
		for _, m := range n.obj {
			if strings.HasPrefix(m.key, prefix) {
				if !nullify {
					changed = true
					continue
				}
				if m.val == nil || m.val.kind != kNull {
					m.val = newNull()
					changed = true
				}
			} else if removePrefixed(m.val, prefix, nullify) {
				changed = true
			}
			kept = append(kept, m)
		}
		n.obj = kept
	case kArray:
		for _, e := range n.arr {
			if removePrefixed(e, prefix, nullify) {
				changed = true
			}
		}
	}
	return changed
}
