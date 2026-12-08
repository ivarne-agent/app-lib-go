package api

import (
	"altinn.studio/app-lib-go/internal/guid"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

const jsonContentType = "application/json"

func schemaOpts(sc *formdata.Schema) []formdata.Option {
	if sc == nil {
		return nil
	}
	return []formdata.Option{formdata.WithSchema(sc)}
}

// shape gives a document of the data type the shape the .NET model has when it is serialized: every property of the
// schema is there, null where it has no value, in every object and every row. It is the only place that does it, and
// it is called where a document enters or changes: when it is created (autoCreateForTask), read (readFormData),
// patched (handlePatch, so the hooks see the shape) and before it is saved (saveWork, after the hooks may have
// changed it).
//
// The frontend depends on the shape: its JSON patches start with a `test` of the old value, and
// `{"op":"test","path":"/navn","value":null}` fails on a missing property (docs/m1-reference/README.md, PATCH
// details). A property that is removed by a patch is null again afterwards, as in the capture (exchange 19).
//
// The nulls are added with `add` operations, because Document.Set removes a property instead of storing null when
// the schema type is a non-nullable number.
func (s *Server) shape(doc *formdata.Document, dataTypeID string) error {
	sc := s.files.Schema(dataTypeID)
	if sc == nil {
		return nil
	}
	var ops []formdata.PatchOperation
	collectNulls(doc, formdata.Path{}, sc.Root(), &ops)
	if len(ops) == 0 {
		return nil
	}
	return doc.ApplyPatch(ops)
}

func collectNulls(doc *formdata.Document, at formdata.Path, t *formdata.Type, ops *[]formdata.PatchOperation) {
	if t == nil {
		return
	}
	switch t.Kind() {
	case formdata.KindObject:
		v := doc.GetPath(at)
		if !v.IsObject() {
			return
		}
		for _, name := range t.Properties() {
			child := at.Child(name)
			pt, _ := t.Property(name)
			if !doc.GetPath(child).Exists() {
				*ops = append(*ops, formdata.PatchOperation{Op: formdata.OpAdd, Path: child.Pointer(), Value: json.RawMessage("null")})
				continue
			}
			collectNulls(doc, child, pt, ops)
		}
	case formdata.KindArray:
		v := doc.GetPath(at)
		if !v.IsArray() || t.Elem() == nil {
			return
		}
		for i := range v.Len() {
			collectNulls(doc, at.Row(i), t.Elem(), ops)
		}
	}
}

// shapeProblems are the CheckShape errors that .NET's deserialization would report: a null is never one of them,
// because the model properties of optional fields are nullable even when the schema says "integer".
func shapeProblems(doc *formdata.Document) []string {
	var out []string
	for _, e := range doc.CheckShape() {
		if doc.GetPath(e.Path).IsNull() {
			continue
		}
		out = append(out, e.Path.Pointer()+": "+e.Message)
	}
	return out
}

// dataLoader is the DataLoader of the hooks, over the Storage client and the token of the request.
type dataLoader struct {
	s    *Server
	in   *instance.Instance
	docs map[string]*formdata.Document
}

// newLoader returns a loader that already holds the documents of work.Changed, so a hook that asks for an element
// the request changed gets the changed state.
func (s *Server) newLoader(in *instance.Instance, work *DataWork) *dataLoader {
	l := &dataLoader{s: s, in: in, docs: map[string]*formdata.Document{}}
	for _, c := range work.Changed {
		if c.DataElement.ID != "" {
			l.docs[c.DataElement.ID] = c.Current
		}
	}
	return l
}

func (l *dataLoader) FormData(ctx context.Context, dataElementID string) (*formdata.Document, error) {
	if d, ok := l.docs[dataElementID]; ok {
		return d, nil
	}
	el, dt, err := l.s.findElement(l.in, dataElementID)
	if err != nil {
		return nil, err
	}
	doc, err := l.s.readFormData(ctx, l.in, el, dt)
	if err != nil {
		return nil, err
	}
	l.docs[dataElementID] = doc
	return doc, nil
}

func (l *dataLoader) Binary(ctx context.Context, dataElementID string) ([]byte, error) {
	if _, _, err := l.s.findElement(l.in, dataElementID); err != nil {
		return nil, err
	}
	c, err := l.s.storage.GetData(ctx, l.in.ID, dataElementID)
	if err != nil {
		return nil, fmt.Errorf("reading data element %s: %w", dataElementID, err)
	}
	return c.Bytes, nil
}

// findElement finds a data element of the instance and its data type in the application metadata.
func (s *Server) findElement(in *instance.Instance, id string) (instance.DataElement, *appfiles.DataType, error) {
	for _, el := range in.Data {
		if el.ID == id {
			dt := s.files.DataType(el.DataType)
			if dt == nil {
				return el, nil, fmt.Errorf("data element %s has data type %q, which is not in applicationmetadata.json", id, el.DataType)
			}
			return el, dt, nil
		}
	}
	return instance.DataElement{}, nil, fmt.Errorf("data element %s is not on instance %s", id, in.ID)
}

// readFormData reads a form data element from Storage and parses it with the schema of its data type. The document
// has the .NET shape (shape) but no row ids are added.
func (s *Server) readFormData(ctx context.Context, in *instance.Instance, el instance.DataElement, dt *appfiles.DataType) (*formdata.Document, error) {
	c, err := s.storage.GetData(ctx, in.ID, el.ID)
	if err != nil {
		return nil, fmt.Errorf("reading data element %s: %w", el.ID, err)
	}
	body := c.Bytes
	if len(bytes.TrimSpace(body)) == 0 {
		body = []byte("{}")
	}
	doc, err := formdata.ParseDocument(body, schemaOpts(s.files.Schema(dt.ID))...)
	if err != nil {
		return nil, fmt.Errorf("data element %s is not valid JSON form data: %w", el.ID, err)
	}
	if err := s.shape(doc, dt.ID); err != nil {
		return nil, fmt.Errorf("shaping data element %s: %w", el.ID, err)
	}
	return doc, nil
}

// saveChanges stores every document that is new or differs from its previous state, one Storage write per element,
// in order. Row ids are added first (GetDataElementChanges(initializeAltinnRowId: true) in .NET). Elements that were
// written before a failing one stay written: the Go Storage client has no `mutations` call, which is atomic in .NET.
// It updates the elements and times of in with what Storage answered, and ChangedData.DataElement of created ones.
func (s *Server) saveChanges(ctx context.Context, in *instance.Instance, changes []ChangedData) error {
	for i := range changes {
		c := &changes[i]
		c.Current.InitializeRowIDs()
		body := c.Current.Bytes()
		if c.Previous != nil && bytes.Equal(body, c.Previous.Bytes()) {
			continue
		}
		var el *instance.DataElement
		var err error
		if c.Previous == nil {
			el, err = s.storage.CreateData(ctx, in.ID, c.DataType, jsonContentType, body, storage.DataOptions{})
			if err != nil {
				return fmt.Errorf("creating data element of type %s: %w", c.DataType, err)
			}
			in.Data = append(in.Data, *el)
		} else {
			el, err = s.storage.ReplaceData(ctx, in.ID, c.DataElement.ID, jsonContentType, body, storage.DataOptions{})
			if err != nil {
				return fmt.Errorf("replacing data element %s: %w", c.DataElement.ID, err)
			}
			for j := range in.Data {
				if in.Data[j].ID == el.ID {
					in.Data[j] = *el
				}
			}
		}
		c.DataElement = *el
		if el.LastChanged != nil {
			in.LastChanged, in.LastChangedBy = el.LastChanged, el.LastChangedBy
		}
	}
	return nil
}

// saveWork is the save step after the hooks, for instantiation and PATCH alike. It saves the documents of changed and
// of the outcome (each only when it differs from its previous state), then creates the added elements, replaces
// updated binaries and deletes removed elements, one Storage call each. A removed element is not saved. Documents get
// the .NET shape and row ids first. It returns the form data that was created or updated, with the ids
// Storage assigned: what the PATCH response lists as newDataModels (GetNewDataModels in .NET: every form data change
// that is not a deletion). Nothing here is atomic; see saveChanges.
func (s *Server) saveWork(ctx context.Context, in *instance.Instance, changed []ChangedData, o DataOutcome) ([]ChangedData, error) {
	removed := map[string]bool{}
	for _, id := range o.Removed {
		removed[id] = true
	}
	var docs []ChangedData
	for _, c := range append(slices.Clone(changed), o.Changed...) {
		if !removed[c.DataElement.ID] {
			docs = append(docs, c)
		}
	}
	// Every document that is saved leaves here with the .NET shape: the changed ones, which a hook may have changed
	// after the patch was shaped, and the form data the hooks add.
	type shaped struct {
		doc      *formdata.Document
		dataType string
		what     string
	}
	var toShape []shaped
	for _, c := range docs {
		toShape = append(toShape, shaped{c.Current, c.DataType, "the document of data element " + c.DataElement.ID})
	}
	for _, a := range o.Added {
		if a.Document == nil {
			continue
		}
		if dt := s.files.DataType(a.DataType); dt == nil || !dt.IsFormData() {
			return nil, internalError{fmt.Errorf("a hook added form data of data type %q, which is not a data type with appLogic in applicationmetadata.json", a.DataType)}
		}
		toShape = append(toShape, shaped{a.Document, a.DataType, "the added data element " + a.TempID})
	}
	for _, x := range toShape {
		if err := s.shape(x.doc, x.dataType); err != nil {
			return nil, internalError{fmt.Errorf("shaping %s after the hooks: %w", x.what, err)}
		}
	}
	if err := s.saveChanges(ctx, in, docs); err != nil {
		return nil, err
	}

	for _, a := range o.Added {
		var body []byte
		ct := a.ContentType
		if a.Document != nil {
			a.Document.InitializeRowIDs()
			body, ct = a.Document.Bytes(), jsonContentType
		} else {
			body = a.Content
		}
		el, err := s.storage.CreateData(ctx, in.ID, a.DataType, ct, body, storage.DataOptions{Filename: a.Filename})
		if err != nil {
			return nil, fmt.Errorf("creating data element of type %s: %w", a.DataType, err)
		}
		in.Data = append(in.Data, *el)
		noteChanged(in, el)
		if a.Document != nil {
			docs = append(docs, ChangedData{DataElement: *el, DataType: a.DataType, Current: a.Document})
		}
	}
	for _, u := range o.Updated {
		if removed[u.ID] {
			continue
		}
		el, err := s.storage.ReplaceData(ctx, in.ID, u.ID, u.ContentType, u.Content, storage.DataOptions{})
		if err != nil {
			return nil, fmt.Errorf("replacing data element %s: %w", u.ID, err)
		}
		for j := range in.Data {
			if in.Data[j].ID == el.ID {
				in.Data[j] = *el
			}
		}
		noteChanged(in, el)
	}
	for _, id := range o.Removed {
		if err := s.storage.DeleteData(ctx, in.ID, id, false); err != nil {
			return nil, fmt.Errorf("deleting data element %s: %w", id, err)
		}
		in.Data = slices.DeleteFunc(in.Data, func(e instance.DataElement) bool { return e.ID == id })
	}
	return docs, nil
}

// noteChanged copies the change time of a written element to the instance, as Storage does.
func noteChanged(in *instance.Instance, el *instance.DataElement) {
	if el.LastChanged != nil {
		in.LastChanged, in.LastChangedBy = el.LastChanged, el.LastChangedBy
	}
}

// handleGetData is DataController.Get: form data as JSON (row ids only with includeRowId=true), binary data as is.
func (s *Server) handleGetData(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.needAuth(w, r); !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	dataGuid := r.PathValue("dataGuid")
	if !guid.Valid(dataGuid) {
		writeProblem(w, http.StatusNotFound, "", nil)
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	el, dt, ok := s.elementOr(w, ref, dataGuid)
	if !ok {
		return
	}
	if want := r.PathValue("dataType"); want != "" && dt.ID != want {
		writeTitled(w, http.StatusBadRequest, "", "Data type mismatch",
			fmt.Sprintf("Data type %s does not match data element %s, which is of type %s", want, dataGuid, dt.ID), nil)
		return
	}
	if !dt.IsFormData() {
		c, err := s.storage.GetData(r.Context(), ref.id(), el.ID)
		if err != nil {
			s.storageError(w, r, fmt.Errorf("reading data element %s: %w", el.ID, err), "data element "+el.ID)
			return
		}
		ct := c.ContentType
		if ct == "" {
			ct = el.ContentType
		}
		if el.Filename != "" {
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": el.Filename}))
		}
		writeBytes(w, http.StatusOK, ct, c.Bytes)
		return
	}
	doc, err := s.readFormData(r.Context(), ref.Inst, el, dt)
	if err != nil {
		s.dataReadError(w, r, err, el.ID)
		return
	}
	includeRowID := strings.EqualFold(r.URL.Query().Get("includeRowId"), "true")
	if includeRowID {
		// .NET stores the added ids when the element may be written; a refusal is ignored (it only means read access).
		if doc.InitializeRowIDs() && writable(dt, ref.Inst, el) {
			if _, err := s.storage.ReplaceData(r.Context(), ref.id(), el.ID, jsonContentType, doc.Bytes(), storage.DataOptions{}); err != nil {
				s.log.InfoContext(r.Context(), "row ids were not stored", "element", el.ID, "error", err)
			}
		}
	} else {
		doc.RemoveRowIDs()
	}
	writeBytes(w, http.StatusOK, "application/json; charset=utf-8", doc.Bytes())
}

// elementOr finds the element and its data type or answers the .NET problem.
func (s *Server) elementOr(w http.ResponseWriter, ref instanceRef, id string) (instance.DataElement, *appfiles.DataType, bool) {
	for _, el := range ref.Inst.Data {
		if el.ID != id {
			continue
		}
		dt := s.files.DataType(el.DataType)
		if dt == nil {
			writeTitled(w, http.StatusBadRequest, "", "Data Type Not Found",
				fmt.Sprintf("Could not find the specified data type: %q in applicationmetadata.json", el.DataType), nil)
			return el, nil, false
		}
		return el, dt, true
	}
	writeTitled(w, http.StatusNotFound, "", "Data Element Not Found",
		fmt.Sprintf("Did not find data element %s on instance %s", id, ref.id()), nil)
	return instance.DataElement{}, nil, false
}

// dataReadError answers for a failed read of a data element: a Storage status as itself, anything else (stored
// content that is not valid form data, a broken schema) as 500.
func (s *Server) dataReadError(w http.ResponseWriter, r *http.Request, err error, elementID string) {
	if httpx.StatusOf(err) != 0 {
		s.storageError(w, r, err, "data element "+elementID)
		return
	}
	s.log.ErrorContext(r.Context(), "form data could not be read", "element", elementID, "error", err)
	writeProblem(w, http.StatusInternalServerError, "", nil)
}

// patchRequest is DataPatchRequestMultiple.
type patchRequest struct {
	Patches *[]struct {
		DataElementID string                    `json:"dataElementId"`
		Patch         []formdata.PatchOperation `json:"patch"`
	} `json:"patches"`
	IgnoredValidators []string `json:"ignoredValidators"`
}

const maxPatchBody = 32 << 20

// handlePatchData is DataController.PatchFormDataMultiple.
//
// The sequence: Storage read of the instance (its 401/403/404 is the answer), checks, read of every patched element,
// all patches applied to copies (any failure answers and nothing is written), data hooks, one Storage write per
// changed element, response with the full new models. There is no lock: two overlapping requests for the same
// element rely on the `test` operations, as in .NET, and on Storage.
func (s *Server) handlePatchData(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.needAuth(w, r); !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	var req patchRequest
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPatchBody))
	if err != nil {
		writeTitled(w, http.StatusBadRequest, "", "Bad Request", "The request body could not be read.", nil)
		return
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		field := "$"
		msg := "The request body is not valid."
		if errors.Is(err, formdata.ErrInvalidPatch) {
			field, msg = "patches", "A patch operation is not valid: "+err.Error()
		}
		badRequest(w, field, msg)
		return
	}
	if req.Patches == nil {
		badRequest(w, "patches", "The patches field is required.")
		return
	}
	seen := map[string]bool{}
	for _, pi := range *req.Patches {
		if !guid.Valid(pi.DataElementID) {
			badRequest(w, "patches", "dataElementId must be a GUID.")
			return
		}
		if seen[strings.ToLower(pi.DataElementID)] {
			badRequest(w, "patches", "a data element can be patched only once per request.")
			return
		}
		seen[strings.ToLower(pi.DataElementID)] = true
		for _, op := range pi.Patch {
			if op.Op == formdata.OpMove || op.Op == formdata.OpCopy {
				badRequest(w, "patches", "the operations move and copy are not supported.")
				return
			}
		}
	}

	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	in := ref.Inst
	if in.Process == nil || in.Process.CurrentTask == nil {
		writeTitled(w, http.StatusConflict, "", "Instance Not In A Task", "The instance has no current task.", nil)
		return
	}
	taskID := in.Process.CurrentTask.ElementID

	type target struct {
		el  instance.DataElement
		dt  *appfiles.DataType
		id  string
		raw []formdata.PatchOperation
	}
	var targets []target
	for _, pi := range *req.Patches {
		var el instance.DataElement
		found := false
		for _, e := range in.Data {
			if strings.EqualFold(e.ID, pi.DataElementID) {
				el, found = e, true
			}
		}
		if !found {
			writeTitled(w, http.StatusNotFound, "", "Data Element Not Found",
				fmt.Sprintf("Did not find data element %s on instance %s", pi.DataElementID, ref.id()), nil)
			return
		}
		dt := s.files.DataType(el.DataType)
		if dt == nil {
			writeTitled(w, http.StatusInternalServerError, "", "Data Type Not Found",
				fmt.Sprintf("Data element %s requires data type %q, but it was not found in applicationmetadata.json", el.ID, el.DataType), nil)
			return
		}
		if !dt.IsFormData() {
			writeTitled(w, http.StatusBadRequest, "", "Not Form Data", fmt.Sprintf("Data element %s is of type %s, which has no app logic and cannot be patched.", el.ID, dt.ID), nil)
			return
		}
		if prob := s.mutationProblem(in, dt); prob != nil {
			prob.write(w)
			return
		}
		targets = append(targets, target{el: el, dt: dt, id: pi.DataElementID, raw: pi.Patch})
	}

	changes := make([]ChangedData, 0, len(targets))
	for _, t := range targets {
		prev, err := s.readFormData(r.Context(), in, t.el, t.dt)
		if err != nil {
			s.dataReadError(w, r, err, t.el.ID)
			return
		}
		cur := prev.Clone()
		if err := cur.ApplyPatch(t.raw); err != nil {
			s.patchFailed(w, r, err, prev, t.el.ID)
			return
		}
		if probs := shapeProblems(cur); len(probs) > 0 {
			writeTitled(w, http.StatusUnprocessableEntity, "https://datatracker.ietf.org/doc/html/rfc6902/", "Patch operation did not deserialize",
				strings.Join(probs, "; "), nil)
			return
		}
		if err := s.shape(cur, t.dt.ID); err != nil {
			s.log.ErrorContext(r.Context(), "shaping the patched document", "element", t.el.ID, "error", err)
			writeProblem(w, http.StatusInternalServerError, "", nil)
			return
		}
		changes = append(changes, ChangedData{DataElement: t.el, DataType: t.dt.ID, Previous: prev, Current: cur})
	}

	work := DataWork{Instance: in, TaskID: taskID, Language: r.URL.Query().Get("language"), Changed: changes}
	work.Loader = s.newLoader(in, &work)
	outcome, err := s.hooks.DataWritten(r.Context(), work)
	if err != nil {
		s.log.ErrorContext(r.Context(), "data hook failed", "instance", in.ID, "error", err)
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return
	}
	saved, err := s.saveWork(r.Context(), in, work.Changed, outcome)
	if err != nil {
		s.log.ErrorContext(r.Context(), "saving form data failed", "instance", in.ID, "error", err)
		if httpx.StatusOf(err) != 0 {
			s.storageError(w, r, err, "saving form data")
		} else {
			writeProblem(w, http.StatusInternalServerError, "", nil)
		}
		return
	}

	type modelPair struct {
		DataElementID string          `json:"dataElementId"`
		Data          json.RawMessage `json:"data"`
	}
	models := make([]modelPair, 0, len(saved))
	for _, c := range saved {
		models = append(models, modelPair{DataElementID: c.DataElement.ID, Data: c.Current.Bytes()})
	}
	// No owner party and no enrichment in this response (capture 10-20).
	writeJSON(w, http.StatusOK, struct {
		ValidationIssues []any        `json:"validationIssues"`
		NewDataModels    []modelPair  `json:"newDataModels"`
		Instance         wireInstance `json:"instance"`
	}{
		ValidationIssues: []any{}, // no validation yet
		NewDataModels:    models,
		Instance:         instanceResponse(r, in, plainProcess(in.Process), nil),
	})
}

type problemResult struct {
	status          int
	typ, title, det string
	ext             map[string]any
}

func (p *problemResult) write(w http.ResponseWriter) {
	writeTitled(w, p.status, p.typ, p.title, p.det, p.ext)
}

// mutationProblem is DataElementAccessChecker.GetUpdateProblem without the parts that are authorization: the task
// binding of the data type, an archived or deleted instance and a process that is being moved.
func (s *Server) mutationProblem(in *instance.Instance, dt *appfiles.DataType) *problemResult {
	if conflictsWith(dt, in) {
		cur := currentTaskID(in)
		detail := fmt.Sprintf("Data element of type %s can only be modified in %s (current task %s)", dt.ID, strings.Join(dt.TaskIDs, ", "), cur)
		return &problemResult{status: http.StatusConflict, title: "Conflict with Current Task", det: detail}
	}
	if st := in.Status; st != nil && (st.IsArchived || st.IsSoftDeleted || st.IsHardDeleted) {
		return &problemResult{status: http.StatusConflict, title: "Instance Not Active",
			det: "Cannot update data element of archived or deleted instance " + in.ID}
	}
	if in.Process != nil && in.Process.Status != "" && in.Process.Status != instance.ProcessStatusIdle {
		return &problemResult{status: http.StatusConflict, typ: "instance-processing", title: "Instance mutation blocked.",
			det: "The instance cannot be changed while its process status is '" + strings.ToLower(string(in.Process.Status)) + "'.",
			ext: map[string]any{"processStatus": string(in.Process.Status)}}
	}
	return nil
}

// patchFailed maps the error of ApplyPatch (InternalPatchService.ToPatchedModel): a failed `test` is 409 with the
// previous model, any other operation that cannot be applied 422.
func (s *Server) patchFailed(w http.ResponseWriter, r *http.Request, err error, prev *formdata.Document, elementID string) {
	idx := 0
	var pe *formdata.PatchError
	if errors.As(err, &pe) {
		idx = pe.Index
	}
	ext := map[string]any{"previousModel": json.RawMessage(prev.Bytes()), "dataElementId": elementID, "patchOperationIndex": idx}
	const rfc6902 = "https://datatracker.ietf.org/doc/html/rfc6902/"
	switch {
	case errors.Is(err, formdata.ErrPatchTestFailed):
		writeTitled(w, http.StatusConflict, rfc6902, "Precondition in patch failed", err.Error(), ext)
	case errors.Is(err, formdata.ErrInvalidPatch):
		badRequest(w, "patches", err.Error())
	default:
		writeTitled(w, http.StatusUnprocessableEntity, rfc6902, "Patch Operation Failed", err.Error(), ext)
	}
	s.log.InfoContext(r.Context(), "patch refused", "element", elementID, "operation", idx)
}
