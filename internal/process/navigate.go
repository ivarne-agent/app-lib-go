package process

import (
	"context"
	"fmt"
	"strings"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/expr"
)

// TargetKind is what a transition leads to.
type TargetKind uint8

// Target kinds.
const (
	TargetTask TargetKind = iota + 1
	TargetServiceTask
	TargetEndEvent
)

// Target is the element a transition leads to.
type Target struct {
	ID, Name, TaskType string // TaskType empty for an end event
	Kind               TargetKind
}

// Gateway is what a condition is evaluated for.
type Gateway struct {
	ID                  string
	ConnectedDataTypeID string
}

// Condition evaluates one gateway flow condition. It returns true only for a JSON boolean true.
type Condition func(ctx context.Context, gw Gateway, cond expr.Expr) (bool, error)

// Next follows the flows from the element `from` through exclusive gateways (design/process.md 5.3). Every
// conditioned flow of a gateway that has conditions is evaluated, in file order; a flow without a condition counts
// as valid. cond may be nil when no gateway on the way has a condition.
func (m *Model) Next(ctx context.Context, from string, cond Condition) (Target, error) {
	if _, ok := m.p.Elements[from]; !ok {
		return Target{}, fmt.Errorf("process: unable to find an element with id %q", from)
	}
	var next []string
	for _, f := range m.p.FlowsFrom(from) {
		ids, err := m.resolve(ctx, f.Target, cond, map[string]bool{})
		if err != nil {
			return Target{}, err
		}
		next = append(next, ids...)
	}
	switch {
	case len(next) == 0:
		return Target{}, fmt.Errorf("process: no next element from %q", from)
	case len(next) > 1:
		return Target{}, fmt.Errorf("process: multiple next elements found from %q (%s); supply a condition or define a default flow",
			from, strings.Join(next, ", "))
	}
	return m.target(next[0])
}

func (m *Model) target(id string) (Target, error) {
	el := m.p.Elements[id]
	switch el.Kind {
	case appfiles.KindEndEvent:
		return Target{ID: id, Name: el.Name, Kind: TargetEndEvent}, nil
	case appfiles.KindTask, appfiles.KindServiceTask:
		t, ok := m.Task(id)
		if !ok {
			break
		}
		kind := TargetTask
		if m.types[t.Type] {
			kind = TargetServiceTask
		}
		return Target{ID: id, Name: t.Name, TaskType: t.Type, Kind: kind}, nil
	}
	return Target{}, fmt.Errorf("process: the next element %q is neither a task nor an end event", id)
}

// resolve returns the elements an element leads to: itself, or for a gateway what its chosen flow leads to.
func (m *Model) resolve(ctx context.Context, id string, cond Condition, seen map[string]bool) ([]string, error) {
	el, ok := m.p.Elements[id]
	if !ok {
		return nil, fmt.Errorf("process: sequence flow target %q is not an element of the process", id)
	}
	if el.Kind != appfiles.KindExclusiveGateway {
		return []string{id}, nil
	}
	if seen[id] {
		return nil, fmt.Errorf("process: exclusive gateway %q is reached again without a task in between", id)
	}
	seen[id] = true
	gw := m.p.Gateway(id)
	if gw == nil {
		return nil, fmt.Errorf("process: exclusive gateway %q not found", id)
	}
	flows := m.p.FlowsFrom(id)
	anyCond := false
	var def *appfiles.SequenceFlow
	for i := range flows {
		if flows[i].Condition != nil {
			anyCond = true
		}
		if flows[i].ID == gw.Default {
			def = &flows[i]
		}
	}
	var valid []appfiles.SequenceFlow
	for _, f := range flows {
		if def != nil && f.ID == def.ID {
			continue
		}
		if !anyCond || f.Condition == nil {
			valid = append(valid, f)
			continue
		}
		e, ok := m.conds[f.ID]
		if !ok {
			return nil, fmt.Errorf("process: sequence flow %q has no parsed condition", f.ID)
		}
		if cond == nil {
			return nil, fmt.Errorf("process: exclusive gateway %q has conditions and no evaluator was given", id)
		}
		holds, err := cond(ctx, Gateway{ID: gw.ID, ConnectedDataTypeID: gw.ConnectedDataTypeID}, e)
		if err != nil {
			return nil, fmt.Errorf("process: exclusive gateway %q, sequence flow %q: %w", id, f.ID, err)
		}
		if holds {
			valid = append(valid, f)
		}
	}
	switch {
	case len(valid) > 1:
		ids := make([]string, len(valid))
		for i, f := range valid {
			ids[i] = f.ID
		}
		return nil, fmt.Errorf("process: exclusive gateway %q has %d valid outgoing flows (%s), expected 1", id, len(valid), strings.Join(ids, ", "))
	case len(valid) == 0 && def == nil:
		return nil, fmt.Errorf("process: exclusive gateway %q has no valid outgoing flow and no default flow", id)
	case len(valid) == 0:
		valid = []appfiles.SequenceFlow{*def}
	}
	return m.resolve(ctx, valid[0].Target, cond, seen)
}
