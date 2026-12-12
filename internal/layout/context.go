package layout

import (
	"errors"
	"fmt"

	"altinn.studio/app-lib-go/internal/expr"
)

// Context is a component in one place of the generated layout: the component, the row indexes of the repeating
// groups around it and the data element its bindings default to. Pages, rows of repeating groups and rows of
// group-backed options components have contexts of their own.
type Context struct {
	state       *State
	component   *Component
	rows        []int
	dataElement string
	parent      *Context
	children    []*Context
	hasChildren bool

	hidden, removeWhenHidden memo
}

// memo holds a boolean that is computed once. busy is set while it is computed, to catch expressions that
// depend on themselves.
type memo struct {
	value, done, busy bool
}

func (s *State) newContext(c *Component, rows []int, dataElement string, children []*Context, hasChildren bool) *Context {
	ctx := &Context{state: s, component: c, rows: rows, dataElement: dataElement, children: children, hasChildren: hasChildren}
	for _, child := range children {
		child.parent = ctx
	}
	return ctx
}

// Component is the component of the context, nil for a context without one.
func (c *Context) Component() *Component { return c.component }

// RowIndices are the row indexes of the repeating groups the context is in, outermost first; nil outside
// repeating groups. The slice must not be changed.
func (c *Context) RowIndices() []int { return c.rows }

// DataElementID is the id of the data element bindings without a data type refer to; "" when there is none.
func (c *Context) DataElementID() string { return c.dataElement }

// Parent is the context the context belongs to (component, row, group, page), nil for a page and a context made
// with NewContext.
func (c *Context) Parent() *Context { return c.parent }

// Children are the contexts that belong to this one, in layout order. The slice must not be changed.
func (c *Context) Children() []*Context { return c.children }

// Descendants are all contexts below this one, depth first in layout order, not including this one.
func (c *Context) Descendants() []*Context {
	var out []*Context
	var walk func(*Context)
	walk = func(n *Context) {
		for _, child := range n.children {
			out = append(out, child)
			walk(child)
		}
	}
	walk(c)
	return out
}

var errNoComponent = errors.New("the context has no component")

// Hidden reports whether the context is hidden: a parent is hidden, or its own hidden expression is loosely
// true. A row of a repeating group is also hidden when the row is null in the data. The own expression is
// evaluated once.
func (c *Context) Hidden() (bool, error) { return c.HiddenForRemoval(false) }

// HiddenForRemoval is Hidden as hidden-data removal sees it: when evaluateRemoveWhenHidden is true, a context
// whose removeWhenHidden is false, or that has a parent whose removeWhenHidden is false, counts as not hidden.
func (c *Context) HiddenForRemoval(evaluateRemoveWhenHidden bool) (bool, error) {
	if evaluateRemoveWhenHidden {
		remove, err := c.shouldRemoveWhenHidden()
		if err != nil || !remove {
			return false, err
		}
	}
	if c.parent != nil {
		hidden, err := c.parent.HiddenForRemoval(evaluateRemoveWhenHidden)
		if err != nil || hidden {
			return hidden, err
		}
	}
	return c.ownHidden()
}

func (c *Context) ownHidden() (bool, error) {
	if c.component == nil {
		return false, errNoComponent
	}
	return c.hidden.get(c, "hidden", func() (bool, error) {
		comp := c.component
		if comp.kind == KindRepeatingGroupRow {
			row, err := c.state.ModelData(comp.groupBinding, c)
			if err != nil {
				return false, err
			}
			if row.IsNull() {
				return true, nil
			}
		}
		v, err := c.state.Evaluate(comp.hidden, c, nil)
		if err != nil {
			return false, err
		}
		hidden, _ := v.BoolLoose()
		return hidden, nil
	})
}

func (c *Context) shouldRemoveWhenHidden() (bool, error) {
	if c.component == nil {
		return false, errNoComponent
	}
	return c.removeWhenHidden.get(c, "removeWhenHidden", func() (bool, error) {
		v, err := c.state.Evaluate(c.component.removeWhenHidden, c, nil)
		if err != nil {
			return false, err
		}
		if v.IsNull() {
			return true, nil
		}
		remove, ok := v.BoolLoose()
		if !ok {
			return true, nil
		}
		return remove, nil
	})
}

func (m *memo) get(c *Context, what string, compute func() (bool, error)) (bool, error) {
	if m.done {
		return m.value, nil
	}
	if m.busy {
		return false, fmt.Errorf("the %s expression of component %q depends on itself", what, c.component.id)
	}
	m.busy = true
	v, err := compute()
	m.busy = false
	if err != nil {
		return false, err
	}
	m.value, m.done = v, true
	return v, nil
}

// Required reports whether the required expression of the component is loosely true. It is evaluated each time.
func (c *Context) Required() (bool, error) {
	if c.component == nil {
		return false, errNoComponent
	}
	v, err := c.state.Evaluate(c.component.required, c, nil)
	if err != nil {
		return false, err
	}
	required, _ := v.BoolLoose()
	return required, nil
}

// ReadOnly reports whether the readOnly expression of the component is loosely true.
func (c *Context) ReadOnly() (bool, error) {
	if c.component == nil {
		return false, errNoComponent
	}
	v, err := c.state.Evaluate(c.component.readOnly, c, nil)
	if err != nil {
		return false, err
	}
	readOnly, _ := v.BoolLoose()
	return readOnly, nil
}

// Evaluate evaluates an expression in the context.
func (c *Context) Evaluate(e expr.Expr, positional []expr.Value) (expr.Value, error) {
	return c.state.Evaluate(e, c, positional)
}

// String identifies the context in messages: the component id and the row indexes.
func (c *Context) String() string {
	id := "<no component>"
	if c.component != nil {
		id = c.component.id
	}
	if len(c.rows) == 0 {
		return id
	}
	return fmt.Sprintf("%s%v", id, c.rows)
}
