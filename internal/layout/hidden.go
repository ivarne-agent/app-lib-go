package layout

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"altinn.studio/app-lib-go/formdata"
)

// HiddenFieldsForRemoval returns the fields that only hidden components refer to: the data references of every
// hidden context, minus those of every context that is not hidden (.NET LayoutEvaluator.GetHiddenFieldsForRemoval).
// With evaluateRemoveWhenHidden, components whose removeWhenHidden is false count as not hidden. Without a model
// there is nothing to remove. The order is the order the fields were first found in.
func (s *State) HiddenFieldsForRemoval(evaluateRemoveWhenHidden bool) ([]DataReference, error) {
	if s.model == nil {
		return nil, nil
	}
	pages, err := s.Contexts()
	if err != nil {
		return nil, err
	}
	var hidden []DataReference
	seenHidden := map[DataReference]bool{}
	visible := map[DataReference]bool{}
	var walk func(*Context) error
	walk = func(c *Context) error {
		if c.component == nil {
			return errors.New("Context must have a component when removing hidden fields")
		}
		isHidden, err := c.HiddenForRemoval(evaluateRemoveWhenHidden)
		if err != nil {
			return err
		}
		refs, err := s.DataReferences(c)
		if err != nil {
			return err
		}
		for _, r := range refs {
			switch {
			case !isHidden:
				visible[r] = true
			case !seenHidden[r]:
				seenHidden[r] = true
				hidden = append(hidden, r)
			}
		}
		for _, child := range c.children {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, p := range pages {
		if err := walk(p); err != nil {
			return nil, err
		}
	}
	out := hidden[:0:0]
	for _, r := range hidden {
		if !visible[r] {
			out = append(out, r)
		}
	}
	return out, nil
}

// RemoveHiddenData removes the fields HiddenFieldsForRemoval returns from the form data (.NET
// LayoutEvaluator.RemoveHiddenData), in the documents Data returned. Later rows are removed before earlier ones,
// so that deleting a row does not move the rows still to be removed. opt says what happens to a row. The contexts
// and hidden states of the State are not updated; use a new State to evaluate the changed data.
func (s *State) RemoveHiddenData(opt formdata.RowRemoval, evaluateRemoveWhenHidden bool) error {
	fields, err := s.HiddenFieldsForRemoval(evaluateRemoveWhenHidden)
	if err != nil {
		return err
	}
	for _, r := range SortForRemoval(fields) {
		doc, err := s.document(r.DataElementID)
		if err != nil {
			return err
		}
		if err := doc.Remove(r.Field, opt); err != nil {
			return fmt.Errorf("remove %s of data element %s: %w", r.Field, r.DataElementID, err)
		}
	}
	return nil
}

// SortForRemoval returns the references in the order they are removed in: data element id descending, then
// field descending with numbers compared by value, so that a[10] comes before a[9] and a row before its list.
func SortForRemoval(refs []DataReference) []DataReference {
	out := slices.Clone(refs)
	slices.SortStableFunc(out, func(a, b DataReference) int {
		if c := strings.Compare(b.DataElementID, a.DataElementID); c != 0 {
			return c
		}
		return naturalCompare(b.Field, a.Field)
	})
	return out
}

// naturalCompare compares strings with runs of digits compared as numbers.
func naturalCompare(a, b string) int {
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			da, db := digitRun(a), digitRun(b)
			na, nb := strings.TrimLeft(a[:da], "0"), strings.TrimLeft(b[:db], "0")
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if c := strings.Compare(na, nb); c != 0 {
				return c
			}
			a, b = a[da:], b[db:]
			continue
		}
		if a[0] != b[0] {
			if a[0] < b[0] {
				return -1
			}
			return 1
		}
		a, b = a[1:], b[1:]
	}
	return len(a) - len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func digitRun(s string) int {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return i
}

// DataReferences returns the fields a context refers to, with the row indexes written out: the fields hidden
// data removal removes when the context is hidden and keeps when it is not. Every binding is a field, except for
// an options component with a group binding (only the group), a Likert component (none) and a map (the location,
// the geometries list and the properties of each of its rows that exist).
func (s *State) DataReferences(c *Context) ([]DataReference, error) {
	comp := c.component
	if comp == nil {
		return nil, errNoComponent
	}
	switch comp.kind {
	case KindLikert:
		return nil, nil
	case KindOptions:
		if group, ok := comp.Binding("group"); ok {
			r, err := s.ResolveBinding(group, c)
			if err != nil {
				return nil, err
			}
			return []DataReference{r}, nil
		}
	case KindMap:
		return s.mapReferences(c)
	}
	out := make([]DataReference, 0, len(comp.bindings))
	for _, b := range comp.bindings {
		r, err := s.ResolveBinding(b.Binding, c)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *State) mapReferences(c *Context) ([]DataReference, error) {
	comp := c.component
	var out []DataReference
	if b, ok := comp.Binding("simpleBinding"); ok {
		r, err := s.ResolveBinding(b, c)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	g := comp.geometries
	if g == nil {
		return out, nil
	}
	r, err := s.ResolveBinding(g.list, c)
	if err != nil {
		return nil, err
	}
	out = append(out, r)
	doc, elementID, err := s.formData(g.list, c.dataElement)
	if err != nil || doc == nil {
		return out, err
	}
	count, err := s.rowCount(g.list, c.dataElement, c.rows)
	if err != nil {
		return nil, err
	}
	add := func(field string, rows []int) {
		// A row binding the data does not have, such as a default property the model lacks, is skipped.
		if p, err := doc.Resolve(field, rows...); err == nil {
			if dotted, err := p.Dotted(); err == nil {
				out = append(out, DataReference{DataElementID: elementID, Field: dotted})
			}
		}
	}
	for i := 0; i < count; i++ {
		rows := subRows(c.rows, i)
		add(g.list.Field, rows)
		for _, b := range g.rows {
			add(b.Field, rows)
		}
	}
	return out, nil
}
