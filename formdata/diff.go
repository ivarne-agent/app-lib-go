package formdata

// ChangedPaths returns the paths where next differs from prev, as the smallest set that describes the change:
// a changed, added or removed scalar or property is reported by its own path, a value that changed type or a
// property that appeared or disappeared as an object or list by the path of that property, and rows are
// compared by position, so an added row is reported as the row, a removed row as each index that no longer
// exists, and a row that moved up because an earlier one was deleted as changed values inside it.
//
// Missing and null are different states: a property that goes from missing to null is changed. Numbers are
// compared by value, and property order is ignored. The paths are concrete, in document order of prev followed
// by what only next has, and can be spelled with Dotted or Pointer.
//
// A nil document counts as having no content: with only one of them nil the result is the root path (everything
// is new, or everything is gone), and with both nil it is nil.
//
// This is what a data-write hook needs for Changed(path), and for returning what a patch changed.
func ChangedPaths(prev, next *Document) []Path {
	switch {
	case prev == nil && next == nil:
		return nil
	case prev == nil || next == nil:
		return []Path{{}}
	}
	var out []Path
	diffNodes(prev.root, next.root, make([]segment, 0, 16), &out)
	return out
}

// emit reports the path at plus extra; at is copied because the caller keeps reusing its stack.
func emit(out *[]Path, at []segment, extra ...segment) {
	*out = append(*out, Path{append(append([]segment(nil), at...), extra...)})
}

// diffNodes walks both trees; at is the stack of segments down to a and b, copied only when a path is reported.
func diffNodes(a, b *node, at []segment, out *[]Path) {
	switch {
	case a == nil && b == nil:
		return
	case a == nil || b == nil || a.kind != b.kind:
		emit(out, at)
		return
	}
	switch a.kind {
	case kObject:
		inB, inA := b.lookup(), a.lookup()
		for _, m := range a.obj {
			diffNodes(m.val, inB(m.key), append(at, segment{kind: segKey, key: m.key}), out)
		}
		for _, m := range b.obj {
			if inA(m.key) == nil {
				emit(out, at, segment{kind: segKey, key: m.key})
			}
		}
	case kArray:
		common := min(len(a.arr), len(b.arr))
		for i := 0; i < common; i++ {
			diffNodes(a.arr[i], b.arr[i], append(at, segment{kind: segIdx, index: i}), out)
		}
		for i := common; i < max(len(a.arr), len(b.arr)); i++ {
			emit(out, at, segment{kind: segIdx, index: i})
		}
	default:
		if !nodeEqual(a, b) {
			emit(out, at)
		}
	}
}
