package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/validation"
)

// attachmentRoutes registers upload, delete and tags of data elements (DataController.Post and Delete,
// DataTagsController.SetTags).
func (s *Server) attachmentRoutes(mux router, p string) {
	mux.HandleFunc("POST "+p+"/instances/{partyId}/{instanceGuid}/data/{dataType}", s.handleUpload)
	mux.HandleFunc("POST "+p+"/instances/{partyId}/{instanceGuid}/data/type/{dataType}", s.handleUpload)
	mux.HandleFunc("DELETE "+p+"/instances/{partyId}/{instanceGuid}/data/{dataGuid}", s.handleDeleteData)
	mux.HandleFunc("PUT "+p+"/instances/{partyId}/{instanceGuid}/data/{dataGuid}/tags", s.handleSetTags)
}

// pdfDataType is PdfService.PdfElementType: the generated PDF, which no request may change.
const pdfDataType = "ref-data-as-pdf"

// maxUploadBody is REQUEST_SIZE_LIMIT of DataController (2000 MB), the limit when a data type has no maxSize.
const maxUploadBody = 2000 * 1024 * 1024

// dataAccessProblem is DataElementAccessChecker.GetMutationProblem, the checks common to create, update and delete,
// in .NET's order, without actionRequiredToWrite: that is a PDP decision, which Storage makes when the app writes
// with the user's token (design/authorization.md).
func (s *Server) dataAccessProblem(in *instance.Instance, dt *appfiles.DataType, p *auth.Principal) *problemResult {
	if strings.EqualFold(dt.ID, pdfDataType) {
		return &problemResult{status: http.StatusForbidden, title: "Forbidden", det: "Data element of type " + dt.ID + " cannot be modified"}
	}
	if conflictsWith(dt, in) {
		bound := strings.Join(dt.TaskIDs, ", ")
		detail := fmt.Sprintf("Data element of type %s can only be modified in %s (current task %s)", dt.ID, bound, currentTaskID(in))
		if currentTaskID(in) == "" {
			detail = fmt.Sprintf("Data element of type %s can only be modified in %s (no current task)", dt.ID, bound)
		}
		return &problemResult{status: http.StatusConflict, title: "Conflict with Current Task", det: detail}
	}
	if st := in.Status; st != nil && (st.IsArchived || st.IsSoftDeleted || st.IsHardDeleted) {
		return &problemResult{status: http.StatusConflict, title: "Instance Not Active",
			det: "Cannot update data element of archived or deleted instance " + in.ID}
	}
	if !validContributor(dt, p) {
		return &problemResult{status: http.StatusForbidden, title: "Forbidden", det: "User is not a valid contributor to the data type"}
	}
	if in.Process != nil && in.Process.Status != "" && in.Process.Status != instance.ProcessStatusIdle {
		return &problemResult{status: http.StatusConflict, typ: "instance-processing", title: "Instance mutation blocked.",
			det: "The instance cannot be changed while its process status is '" + strings.ToLower(string(in.Process.Status)) + "'.",
			ext: map[string]any{"processStatus": string(in.Process.Status)}}
	}
	return nil
}

// validContributor is AllowedContributorsHelper.IsValidContributor: with allowedContributors, only a service owner
// whose org or organisation number is listed may write. The entries were checked at startup.
func validContributor(dt *appfiles.DataType, p *auth.Principal) bool {
	list := dt.Contributors()
	if len(list) == 0 {
		return true
	}
	if p == nil || p.Kind != auth.KindServiceOwner {
		return false
	}
	for _, item := range list {
		k, v, _ := strings.Cut(item, ":")
		switch {
		case strings.EqualFold(k, "org") && p.Org != "" && strings.EqualFold(v, p.Org):
			return true
		case strings.EqualFold(k, "orgno") && p.OrgNumber != "" && strings.EqualFold(v, p.OrgNumber):
			return true
		}
	}
	return false
}

// createProblem is DataElementAccessChecker.GetCreateProblem (without the size, which the upload checks itself).
func (s *Server) createProblem(in *instance.Instance, dt *appfiles.DataType, p *auth.Principal) *problemResult {
	if prob := s.dataAccessProblem(in, dt, p); prob != nil {
		return prob
	}
	existing := 0
	for _, el := range in.Data {
		if el.DataType == dt.ID {
			existing++
		}
	}
	if dt.MaxCount > 0 && existing >= dt.MaxCount {
		return &problemResult{status: http.StatusConflict, title: "Max Count Exceeded",
			det: fmt.Sprintf("Cannot create more than %d data elements of type %s", dt.MaxCount, dt.ID)}
	}
	if dt.DisallowUserCreate() && (p == nil || p.Kind != auth.KindServiceOwner) {
		return &problemResult{status: http.StatusBadRequest, title: "User Create Disallowed",
			det: fmt.Sprintf("Cannot create data element of type %s as it is disallowed by app logic", dt.ID)}
	}
	return nil
}

// deleteProblem is DataElementAccessChecker.GetDeleteProblem. Like .NET it does not look at the element's lock.
func (s *Server) deleteProblem(in *instance.Instance, dt *appfiles.DataType, p *auth.Principal) *problemResult {
	if prob := s.dataAccessProblem(in, dt, p); prob != nil {
		return prob
	}
	if dt.IsFormData() && dt.MaxCount == 1 && dt.MinCount == 1 {
		return &problemResult{status: http.StatusBadRequest, title: "Cannot Delete main data element",
			det: "Cannot delete the only data element of a class with app logic"}
	}
	if dt.DisallowUserDelete() && (p == nil || p.Kind != auth.KindServiceOwner) {
		return &problemResult{status: http.StatusBadRequest, title: "User Delete Disallowed",
			det: fmt.Sprintf("Cannot delete data element of type %s as it is disallowed by app logic", dt.ID)}
	}
	return nil
}

// ignoredValidators is the ignoredValidators query parameter: nil when it is absent, which means no validation
// in the response (DataController.Post and Delete, DataTagsController.SetTags), otherwise the comma separated list.
func ignoredValidators(r *http.Request) []string {
	vals, ok := r.URL.Query()["ignoredValidators"]
	if !ok {
		return nil
	}
	out := []string{}
	for _, part := range strings.Split(strings.Join(vals, ","), ",") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// uploadIssue is an issue of the built-in upload checks (DataRestrictionValidation), source DataRestrictionValidation.
func uploadIssue(code, description string) validation.Issue {
	return validation.Issue{Severity: validation.SeverityError, Code: code, Description: description, Source: "DataRestrictionValidation"}
}

// The codes of ValidationIssueCodes.DataElementCodes the upload checks use.
const (
	codeContentTypeNotAllowed = "ContentTypeNotAllowed"
	codeDataElementTooLarge   = "DataElementTooLarge"
	codeMissingFileName       = "MissingFileName"
	codeInvalidFileNameFormat = "InvalidFileNameFormat"
)

// uploadRestrictions is DataRestrictionValidation.CompliesWithDataRestrictions: the first failing check, in .NET's
// order, with .NET's codes and texts (some codes are misleading, oddity A19), and the file name on success.
func uploadRestrictions(r *http.Request, dt *appfiles.DataType) (string, *validation.Issue) {
	const base = "Invalid data provided. Error:"
	cd := r.Header.Get("Content-Disposition")
	if _, ok := r.Header["Content-Disposition"]; !ok {
		i := uploadIssue(codeContentTypeNotAllowed, base+" The request must include a Content-Disposition header")
		return "", &i
	}
	if limit, ok := dt.MaxSizeBytes(); ok && r.ContentLength > limit {
		i := uploadIssue(codeDataElementTooLarge, fmt.Sprintf("%s Binary attachment exceeds limit of %d", base, limit))
		return "", &i
	}
	filename, ok := filenameFromHeader(cd)
	if !ok {
		i := uploadIssue(codeMissingFileName, base+" The Content-Disposition header must contain a valid filename")
		return "", &i
	}
	if !strings.Contains(filename, ".") {
		i := uploadIssue(codeInvalidFileNameFormat, fmt.Sprintf("%s Invalid format for filename: %s. Filename is expected to end with '.{filetype}'.", base, filename))
		return "", &i
	}
	if len(dt.AllowedContentTypes) == 0 {
		return filename, nil
	}
	types := mimeTypes[strings.ToLower(path.Ext(filename))]
	if len(types) == 0 {
		types = []string{"application/octet-stream"}
	}
	cts, ok := r.Header["Content-Type"]
	if !ok {
		i := uploadIssue(codeInvalidFileNameFormat, base+" Content-Type header must be included in request.")
		return "", &i
	}
	ct := strings.Join(cts, ",")
	if ct != "application/octet-stream" && !slices.ContainsFunc(types, func(t string) bool { return strings.EqualFold(t, ct) }) {
		i := uploadIssue(codeInvalidFileNameFormat, fmt.Sprintf("%s Content type header %s does not match mime type %s for uploaded file. Please fix header or upload another file.", base, ct, types[0]))
		return "", &i
	}
	if !slices.ContainsFunc(dt.AllowedContentTypes, func(t string) bool { return strings.EqualFold(t, ct) }) &&
		!slices.Contains(dt.AllowedContentTypes, "application/octet-stream") {
		i := uploadIssue(codeContentTypeNotAllowed, fmt.Sprintf("%s Invalid content type: %s. Please try another file. Permitted content types include: %s",
			base, types[0], strings.Join(dt.AllowedContentTypes, ", ")))
		return "", &i
	}
	return filename, nil
}

// filenameFromHeader is DataRestrictionValidation.TryGetFileNameFromHeader: filename* before filename, quotes
// removed, characters that are not valid in a file name replaced by '_' (on Linux, where the apps run, '/' and
// NUL: Path.GetInvalidFileNameChars). Unlike .NET it also percent-decodes the name (O7 of design/m4.md): the
// frontend sends encodeURIComponent(name), which .NET stores as it is (oddity A13). A name that does not decode is
// kept as sent.
func filenameFromHeader(header string) (string, bool) {
	if header == "" {
		return "", false
	}
	_, params, err := mime.ParseMediaType(header)
	if err != nil {
		return "", false
	}
	name := strings.Trim(params["filename"], `"`) // ParseMediaType puts a decoded filename* here
	if dec, err := url.PathUnescape(name); err == nil {
		name = dec
	}
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == 0 {
			return '_'
		}
		return r
	}, name)
	return name, strings.TrimSpace(name) != ""
}

// dataPostResponse is DataPostResponse.
type dataPostResponse struct {
	NewDataElementID string         `json:"newDataElementId"`
	Instance         wireInstance   `json:"instance"`
	ValidationIssues []sourceIssues `json:"validationIssues"`
	NewDataModels    []modelPair    `json:"newDataModels"`
}

// modelPair is DataModelPairResponse.
type modelPair struct {
	DataElementID string          `json:"dataElementId"`
	Data          json.RawMessage `json:"data"`
}

func modelPairs(changes []ChangedData) []modelPair {
	out := make([]modelPair, 0, len(changes))
	for _, c := range changes {
		out = append(out, modelPair{DataElementID: c.DataElement.ID, Data: c.Current.Bytes()})
	}
	return out
}

// handleUpload is DataController.Post for a binary data type: the raw file as body, the name in
// Content-Disposition. The sequence: Storage read of the instance with the user's token (its 401/403/404 is the
// answer), data type, the access checks of GetCreateProblem, the restriction checks, the body within maxSize, the
// app's file analysers and validators, the Storage write, the app's task data hooks with the new element, the save
// of what they changed, validation when ignoredValidators is given, DataPostResponse.
//
// A data type with form data (classRef) is not created here: .NET creates a form data element from the body (the
// subform route), which this runtime does not support, so it answers 501 before anything is written.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	in := ref.Inst
	dt := s.files.DataType(r.PathValue("dataType"))
	if dt == nil {
		writeTitled(w, http.StatusBadRequest, "", "Data Type Not Found",
			fmt.Sprintf("Could not find the specified data type: %q in applicationmetadata.json", r.PathValue("dataType")), nil)
		return
	}
	if dt.IsFormData() {
		s.notImplemented(w, "creating a form data element with POST data/"+dt.ID+" (subforms)", "later")
		return
	}
	if prob := s.createProblem(in, dt, p); prob != nil {
		prob.write(w)
		return
	}
	taskID := currentTaskID(in)
	if taskID == "" {
		writeTitled(w, http.StatusConflict, "", "No current task", "Cannot create data element without a current task", nil)
		return
	}

	filename, issue := uploadRestrictions(r, dt)
	if issue != nil {
		writeUploadRefused(w, "Common checks failed", []validation.Issue{*issue})
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		writeTitled(w, http.StatusBadRequest, "", "Missing content type", "The request is missing a content type header.", nil)
		return
	}
	limit, hasLimit := dt.MaxSizeBytes()
	if !hasLimit {
		limit = maxUploadBody
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			mb := "no"
			if hasLimit {
				mb = fmt.Sprint(*dt.MaxSize)
			}
			writeTitled(w, http.StatusRequestEntityTooLarge, "", "Request too large",
				fmt.Sprintf("The request body is too large. The content length is more than %d bytes, which exceeds the limit of %s MB", limit, mb), nil)
			return
		}
		writeTitled(w, http.StatusBadRequest, "", "Bad Request", "The request body could not be read.", nil)
		return
	}
	if len(body) == 0 {
		writeTitled(w, http.StatusBadRequest, "", "Invalid data", "Invalid data provided. Error: The file is zero bytes.", nil)
		return
	}

	language := r.URL.Query().Get("language")
	if fc, ok := s.hooks.(FileChecker); ok && (len(dt.EnabledFileAnalysers) > 0 || len(dt.EnabledFileValidators) > 0) {
		refused, err := fc.CheckFile(r.Context(), UploadedFile{DataType: dt.ID, Filename: filename, ContentType: contentType,
			Content: body, Language: language, Analysers: dt.EnabledFileAnalysers, Validators: dt.EnabledFileValidators})
		if err != nil {
			s.log.ErrorContext(r.Context(), "file analyser or validator failed", "instance", in.ID, "dataType", dt.ID, "error", err)
			writeProblem(w, http.StatusInternalServerError, "", nil)
			return
		}
		if len(refused) > 0 {
			texts := s.textState(r, in, taskID, language)
			for i := range refused {
				s.describe(texts, &refused[i], language)
			}
			writeUploadRefused(w, "File validation failed", refused)
			return
		}
	}

	el, err := s.storage.CreateData(r.Context(), in.ID, dt.ID, contentType, body, storageFilename(filename))
	if err != nil {
		s.storageError(w, r, fmt.Errorf("creating data element of type %s: %w", dt.ID, err), "data element of type "+dt.ID)
		return
	}
	in.Data = append(in.Data, *el)
	noteChanged(in, el)

	work := DataWork{Instance: in, TaskID: taskID, Language: language, Docs: docSource{s},
		Elements: []ElementChange{{DataElement: *el, DataType: dt.ID, Kind: ElementCreated}}}
	work.Loader = s.newLoader(in, &work)
	saved, ok := s.runElementHooks(w, r, work)
	if !ok {
		return
	}
	issues, ok := s.elementValidation(w, r, work, saved)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, dataPostResponse{
		NewDataElementID: el.ID,
		Instance:         instanceResponse(r, in, plainProcess(in.Process), nil),
		ValidationIssues: issues,
		NewDataModels:    modelPairs(saved),
	})
}

// storageFilename passes the file name to Storage; the client encodes it so that Storage stores it as it is.
func storageFilename(name string) storage.DataOptions { return storage.DataOptions{Filename: name} }

// textState is the layout state the texts of issues are translated with.
func (s *Server) textState(r *http.Request, in *instance.Instance, taskID, language string) *layout.State {
	loader := &dataLoader{s: s, in: in, docs: map[string]*formdata.Document{}}
	return layout.NewState(s.logic.models[taskID], &evalData{ctx: r.Context(), s: s, in: in, docs: loader.FormData, language: language})
}

// writeUploadRefused is DataPostErrorResponse: 400 with the issues in uploadValidationIssues, which the frontend
// shows under the component.
func writeUploadRefused(w http.ResponseWriter, detail string, issues []validation.Issue) {
	writeTitled(w, http.StatusBadRequest, "", "File validation failed", detail, map[string]any{"uploadValidationIssues": issues})
}

// runElementHooks runs the app's data hooks for an upload or a delete (RunDataProcessors), with calculations for
// what they change, and saves their outcome. It returns the form data that was saved, for newDataModels.
func (s *Server) runElementHooks(w http.ResponseWriter, r *http.Request, work DataWork) ([]ChangedData, bool) {
	in := work.Instance
	outcome, err := s.hooks.DataWritten(r.Context(), work)
	if err != nil {
		s.log.ErrorContext(r.Context(), "data hook failed", "instance", in.ID, "error", err)
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return nil, false
	}
	if outcome.Empty() {
		return []ChangedData{}, true
	}
	if err := s.runCalculations(r.Context(), work, nil, &outcome); err != nil {
		s.log.ErrorContext(r.Context(), "calculation failed", "instance", in.ID, "error", err)
		if httpx.StatusOf(err) != 0 {
			s.storageError(w, r, err, "calculation")
		} else {
			writeProblem(w, http.StatusInternalServerError, "", nil)
		}
		return nil, false
	}
	saved, err := s.saveWork(r.Context(), in, nil, outcome)
	if err != nil {
		s.log.ErrorContext(r.Context(), "saving what the data hooks changed failed", "instance", in.ID, "error", err)
		if httpx.StatusOf(err) != 0 {
			s.storageError(w, r, err, "saving data")
		} else {
			writeProblem(w, http.StatusInternalServerError, "", nil)
		}
		return nil, false
	}
	return saved, true
}

// elementValidation is the validation of an upload, delete or tag change: incremental, and only when the request
// has ignoredValidators, as in .NET (the frontend sends it only for tags; after an upload or delete it validates
// with the PATCH that adds or removes the element id in the data model). The issues are [] otherwise.
func (s *Server) elementValidation(w http.ResponseWriter, r *http.Request, work DataWork, saved []ChangedData) ([]sourceIssues, bool) {
	ignored := ignoredValidators(r)
	if ignored == nil {
		return []sourceIssues{}, true
	}
	work.Changed = saved
	issues, err := s.runValidation(r.Context(), work, validationRequest{ignored: ignored})
	if err != nil {
		s.validationFailed(w, r, work.Instance, err)
		return nil, false
	}
	return issues, true
}

// handleDeleteData is DataController.Delete: Storage read, element and its data type, GetDeleteProblem, the app's
// task data hooks with the deletion, the Storage delete, the save of what the hooks changed, validation when
// ignoredValidators is given, and DataDeleteResponse.
func (s *Server) handleDeleteData(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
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
	in := ref.Inst
	el, dt, ok := s.elementOr(w, ref, dataGuid)
	if !ok {
		return
	}
	if prob := s.deleteProblem(in, dt, p); prob != nil {
		prob.write(w)
		return
	}
	taskID := currentTaskID(in)
	if taskID == "" {
		// .NET throws here ("Instance have no process") and answers 500.
		writeTitled(w, http.StatusConflict, "", "No current task", "Cannot delete a data element without a current task", nil)
		return
	}

	language := r.URL.Query().Get("language")
	work := DataWork{Instance: in, TaskID: taskID, Language: language, Docs: docSource{s},
		Elements: []ElementChange{{DataElement: el, DataType: dt.ID, Kind: ElementDeleted}}}
	work.Loader = s.newLoader(in, &work)
	outcome, err := s.hooks.DataWritten(r.Context(), work)
	if err != nil {
		s.log.ErrorContext(r.Context(), "data hook failed", "instance", in.ID, "error", err)
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return
	}
	if err := s.storage.DeleteData(r.Context(), in.ID, el.ID, false); err != nil {
		s.storageError(w, r, fmt.Errorf("deleting data element %s: %w", el.ID, err), "data element "+el.ID)
		return
	}
	in.Data = slices.DeleteFunc(in.Data, func(e instance.DataElement) bool { return e.ID == el.ID })
	outcome.Removed = slices.DeleteFunc(outcome.Removed, func(id string) bool { return id == el.ID })
	saved := []ChangedData{}
	if !outcome.Empty() {
		if err := s.runCalculations(r.Context(), work, nil, &outcome); err != nil {
			s.log.ErrorContext(r.Context(), "calculation failed", "instance", in.ID, "error", err)
			writeProblem(w, http.StatusInternalServerError, "", nil)
			return
		}
		if saved, err = s.saveWork(r.Context(), in, nil, outcome); err != nil {
			s.log.ErrorContext(r.Context(), "saving what the data hooks changed failed", "instance", in.ID, "error", err)
			if httpx.StatusOf(err) != 0 {
				s.storageError(w, r, err, "saving data")
			} else {
				writeProblem(w, http.StatusInternalServerError, "", nil)
			}
			return
		}
	}
	issues, ok := s.elementValidation(w, r, work, saved)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Instance         wireInstance   `json:"instance"`
		ValidationIssues []sourceIssues `json:"validationIssues"`
		NewDataModels    []modelPair    `json:"newDataModels"`
	}{instanceResponse(r, in, plainProcess(in.Process), nil), issues, modelPairs(saved)})
}

// tagPattern is DataTagsController.LettersRegex.
var tagPattern = regexp.MustCompile(`^[\p{L}\-_]+$`)

// handleSetTags is DataTagsController.SetTags: the tags of a data element replaced, then validation when
// ignoredValidators is given (the frontend sends it), with the new tags on the instance the validators see.
//
// Unlike .NET, the body is checked after the Storage read: every route starts with the read of the instance with
// the user's token (design/authorization.md), so a caller who may not see the instance gets its 403 or 404 first.
func (s *Server) handleSetTags(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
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
	in := ref.Inst

	var req struct {
		Tags *[]string `json:"tags"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || json.Unmarshal(raw, &req) != nil {
		badRequest(w, "$", "The request body is not valid.")
		return
	}
	if req.Tags == nil {
		badRequest(w, "tags", "The tags field is required.")
		return
	}
	tags := *req.Tags
	for _, t := range tags {
		if strings.TrimSpace(t) == "" || !tagPattern.MatchString(t) {
			writeTitled(w, http.StatusBadRequest, "", "Invalid tag name", "Tags may only contain letters, '-' and '_'.", nil)
			return
		}
	}

	idx := slices.IndexFunc(in.Data, func(e instance.DataElement) bool { return e.ID == dataGuid })
	if idx < 0 {
		writeTitled(w, http.StatusNotFound, "", "Data element not found",
			fmt.Sprintf("The instance %s doesn't have a data element with id '%s'.", in.ID, dataGuid), nil)
		return
	}
	el := in.Data[idx]
	dt := s.files.DataType(el.DataType)
	if dt == nil {
		writeTitled(w, http.StatusInternalServerError, "", "Data type not found",
			fmt.Sprintf("Unable to find data type %q in applicationmetadata for data element %s.", el.DataType, dataGuid), nil)
		return
	}
	if prob := s.dataAccessProblem(in, dt, p); prob != nil {
		prob.write(w)
		return
	}

	el.Tags = distinct(tags)
	updated, err := s.storage.UpdateDataElement(r.Context(), in.ID, el)
	if err != nil {
		s.storageError(w, r, fmt.Errorf("updating the tags of data element %s: %w", el.ID, err), "data element "+el.ID)
		return
	}
	in.Data[idx] = *updated
	noteChanged(in, updated)

	resp := struct {
		Tags             []string        `json:"tags"`
		ValidationIssues *[]sourceIssues `json:"validationIssues,omitempty"`
	}{Tags: updated.Tags}
	if resp.Tags == nil {
		resp.Tags = []string{}
	}
	if ignored := ignoredValidators(r); ignored != nil {
		taskID := currentTaskID(in)
		if taskID == "" {
			// .NET reads instance.Process.CurrentTask.ElementId and fails; there is nothing to validate.
			writeJSON(w, http.StatusOK, resp)
			return
		}
		work := DataWork{Instance: in, TaskID: taskID, Language: r.URL.Query().Get("language"), Docs: docSource{s},
			Elements: []ElementChange{{DataElement: *updated, DataType: dt.ID, Kind: ElementTagsChanged}}}
		work.Loader = s.newLoader(in, &work)
		issues, err := s.runValidation(r.Context(), work, validationRequest{ignored: ignored})
		if err != nil {
			s.validationFailed(w, r, in, err)
			return
		}
		resp.ValidationIssues = &issues
	}
	writeJSON(w, http.StatusOK, resp)
}

// distinct keeps the first of equal strings, compared ordinally.
func distinct(list []string) []string {
	out := []string{}
	for _, s := range list {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
