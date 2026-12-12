package api

import (
	"context"
	"fmt"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// autoCreated is a form data element made when the instance enters a task: el is empty until it is saved.
type autoCreated struct {
	el  instance.DataElement
	doc *formdata.Document
}

// autoCreatePlan decides what happens to the data when the instance enters a task: for every data type with
// appLogic.autoCreate whose taskIds include the task, and of which the instance has no element, a new document
// (every schema property null). It saves nothing; instantiation saves with the user's token, the
// CommonTaskInitialization callback stages the documents in its unit of work.
//
// .NET (CommonTaskInitialization.cs:56-86) does the same for IsBoundToTask(taskId) (taskIds only; the v8 taskId binds
// nothing, here as there) and AutoCreate == true, then prefills and runs IInstantiationProcessor.DataCreation and
// the calculators. Prefill is not supported here; the Go instantiation hooks run at instantiation only.
func (s *Server) autoCreatePlan(in *instance.Instance, taskID string) []autoCreated {
	var out []autoCreated
	for _, dt := range s.files.DataTypes() {
		if !autoCreatedIn(dt, taskID) || len(in.DataElementsOfType(dt.ID)) > 0 {
			continue
		}
		out = append(out, autoCreated{el: instance.DataElement{DataType: dt.ID}, doc: formdata.New(s.docOptions(dt.ID)...)})
	}
	return out
}

// autoCreateForTask is autoCreatePlan saved with the token of the request, one Storage create per element, for
// instantiation. The elements are added to in.Data. It is idempotent: a second call for the same task creates nothing.
func (s *Server) autoCreateForTask(ctx context.Context, in *instance.Instance, taskID string) ([]autoCreated, error) {
	planned := s.autoCreatePlan(in, taskID)
	for i := range planned {
		c := &planned[i]
		el, err := s.storage.CreateData(ctx, in.ID, c.el.DataType, jsonContentType, c.doc.Bytes(), storage.DataOptions{})
		if err != nil {
			return nil, fmt.Errorf("creating data element of type %s: %w", c.el.DataType, err)
		}
		in.Data = append(in.Data, *el)
		c.el = *el
	}
	return planned, nil
}
