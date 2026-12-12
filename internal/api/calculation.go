package api

import (
	"context"
	"fmt"
	"log/slog"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/calculate"
	"altinn.studio/app-lib-go/internal/layout"
)

// runCalculations is DataModelFieldCalculator.Calculate: the calculations of every form data element of the task
// whose data type has a calculation.json, in instance order, on the documents of the request. tracked are the
// documents the save step already compares with their previous state; a document the calculations change
// outside them and outside outcome.Changed is added to outcome.Changed, so it is saved and returned like a change
// a hook made. Elements the hooks remove are not calculated, and neither are elements the hooks add, which .NET
// does not calculate either (they are not on the instance yet).
//
// What .NET logs is logged; the error is for form data that cannot be read.
func (s *Server) runCalculations(ctx context.Context, work DataWork, tracked []ChangedData, outcome *DataOutcome) error {
	in := work.Instance
	skip := map[string]bool{}
	for _, id := range outcome.Removed {
		skip[id] = true
	}
	seen := map[string]bool{}
	for _, c := range append(tracked[:len(tracked):len(tracked)], outcome.Changed...) {
		seen[c.DataElement.ID] = true
	}
	var state *layout.State
	for _, el := range in.Data {
		cfg := s.logic.calcs[el.DataType]
		if cfg == nil || skip[el.ID] {
			continue
		}
		dt := s.files.DataType(el.DataType)
		if dt == nil || !dt.IsFormData() || !dt.BoundTo(work.TaskID) {
			continue
		}
		if state == nil {
			data := &evalData{ctx: ctx, s: s, in: in, docs: work.Loader.FormData, language: work.Language}
			state = layout.NewState(s.logic.models[work.TaskID], data)
		}
		doc, err := state.FormData(el.ID)
		if err != nil {
			return err
		}
		var prev *formdata.Document
		if !seen[el.ID] {
			prev = doc.Clone()
		}
		if err := cfg.Run(state, el.ID, func(e calculate.Event) { s.logCalculation(ctx, in, el, e) }); err != nil {
			return fmt.Errorf("calculations of data element %s: %w", el.ID, err)
		}
		if prev != nil && !doc.Equal(prev) {
			outcome.Changed = append(outcome.Changed, ChangedData{DataElement: el, DataType: el.DataType, Previous: prev, Current: doc})
			seen[el.ID] = true
		}
	}
	return nil
}

// logCalculation logs an event of a calculation at the level .NET logs it.
func (s *Server) logCalculation(ctx context.Context, in *instance.Instance, el instance.DataElement, e calculate.Event) {
	level := slog.LevelWarn
	if e.Level == calculate.LevelError {
		level = slog.LevelError
	}
	attrs := []any{"instance", in.ID, "dataElement", el.ID, "file", "models/" + el.DataType + ".calculation.json", "field", e.Field}
	if e.Err != nil {
		attrs = append(attrs, "error", e.Err)
	}
	s.log.Log(ctx, level, e.Message, attrs...)
}
