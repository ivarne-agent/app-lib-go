package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/validate"
	"altinn.studio/app-lib-go/validation"
)

// sourceDataAnnotations is the source of the JSON Schema issues. .NET validates the C# model's data annotations
// under this name, and the frontend lists it among the validators it runs itself.
const sourceDataAnnotations = "DataAnnotations"

// evalData is the layout engine's view of one instance in one request: layout.Data over the loader of the request.
type evalData struct {
	ctx      context.Context
	s        *Server
	in       *instance.Instance
	docs     func(ctx context.Context, id string) (*formdata.Document, error)
	language string
	// action is ["gatewayAction"]: the action of the process/next whose gateways are evaluated.
	action string
}

func (d *evalData) Instance() *instance.Instance { return d.in }

func (d *evalData) FormData(id string) (*formdata.Document, error) { return d.docs(d.ctx, id) }

func (d *evalData) DataType(id string) (layout.DataType, bool) {
	dt := d.s.files.DataType(id)
	if dt == nil {
		return layout.DataType{}, false
	}
	return layout.DataType{ID: dt.ID, MaxCount: dt.MaxCount, HasAppLogic: dt.IsFormData()}, true
}

// TextResources are the texts of the language, parsed at startup. The slice is shared and must not be changed.
func (d *evalData) TextResources(language string) ([]layout.TextResource, error) {
	t := d.s.logic.texts[language]
	return t.list, t.err
}

func (d *evalData) FrontendSettings() map[string]string { return d.s.cfg.FrontEndSettings }
func (d *evalData) Language() string                    { return d.language }
func (d *evalData) GatewayAction() string               { return d.action }
func (d *evalData) TimeZone() *time.Location            { return nil }

// sourceIssues is ValidationSourcePair: the issues of one validator. In the response of a write, a pair with no
// issues tells the frontend to drop the issues it has of that source.
type sourceIssues struct {
	Source string             `json:"source"`
	Issues []validation.Issue `json:"issues"`
}

// validationRequest says which validators run.
type validationRequest struct {
	// ignored are sources to leave out, compared without case (ignoredValidators).
	ignored []string
	// onlyIncremental is the onlyIncrementalValidators parameter of the validate endpoint. Every validator of this
	// runtime is incremental, so false selects none and true or nil selects all.
	onlyIncremental *bool
}

func (q validationRequest) wants(source string) bool {
	if q.onlyIncremental != nil && !*q.onlyIncremental {
		return false
	}
	return !q.ignores(source)
}

// wantsFull is wants for a validator that runs only when the whole task is validated (NoIncrementalValidation in
// .NET): onlyIncrementalValidators=true leaves it out, false selects it.
func (q validationRequest) wantsFull(source string) bool {
	if q.onlyIncremental != nil && *q.onlyIncremental {
		return false
	}
	return !q.ignores(source)
}

func (q validationRequest) ignores(source string) bool {
	return slices.ContainsFunc(q.ignored, func(i string) bool { return strings.EqualFold(i, source) })
}

// runValidation is ValidationService: the built-in validators, then the app's. With no work.Changed and no
// work.Elements it validates the whole task (ValidateInstanceAtTask); with changes it is the incremental run after a write
// (ValidateIncrementalFormData), where the built-in validators still look at everything, as HasRelevantChanges of
// the .NET ones always says, and the app's validators are narrowed by their options.
//
// The result has one entry per validator that ran, in order, also when it found nothing.
func (s *Server) runValidation(ctx context.Context, work DataWork, q validationRequest) ([]sourceIssues, error) {
	in, taskID := work.Instance, work.TaskID
	data := &evalData{ctx: ctx, s: s, in: in, docs: work.Loader.FormData, language: work.Language}
	model := s.logic.models[taskID]
	texts := layout.NewState(model, data)
	out := []sourceIssues{}
	add := func(source string, issues []validation.Issue) {
		for i := range issues {
			issues[i].Source = source
			s.describe(texts, &issues[i], work.Language)
		}
		if issues == nil {
			issues = []validation.Issue{}
		}
		out = append(out, sourceIssues{Source: source, Issues: issues})
	}

	// The form data elements of the task: data types with app logic that are bound to it.
	var elements []instance.DataElement
	for _, el := range in.Data {
		if dt := s.files.DataType(el.DataType); dt != nil && dt.IsFormData() && dt.BoundTo(taskID) {
			elements = append(elements, el)
		}
	}

	if model != nil && q.wants(validate.SourceRequired) {
		issues, err := validate.Required(layout.NewState(model, data))
		if err != nil {
			return nil, fmt.Errorf("required validation: %w", err)
		}
		add(validate.SourceRequired, issues)
	}

	if q.wants(validate.SourceExpression) && slices.ContainsFunc(elements, func(el instance.DataElement) bool {
		return s.logic.exprs[el.DataType] != nil
	}) {
		state := layout.NewState(model, data)
		var issues []validation.Issue
		for _, el := range elements {
			cfg := s.logic.exprs[el.DataType]
			if cfg == nil {
				continue
			}
			got, err := cfg.Validate(state, el.ID)
			if err != nil {
				return nil, fmt.Errorf("expression validation of data element %s: %w", el.ID, err)
			}
			issues = append(issues, got...)
		}
		add(validate.SourceExpression, issues)
	}

	if q.wants(sourceDataAnnotations) && slices.ContainsFunc(elements, func(el instance.DataElement) bool {
		return s.logic.schemas[el.DataType] != nil
	}) {
		// On a copy with the hidden data removed, rows set to null so that the indexes of the issues stay those of
		// the stored data (DataAnnotationValidator.ShouldRunAfterRemovingHiddenData, RowRemovalOption.SetToNull).
		clean := map[string]*formdata.Document{}
		cleanData := *data
		cleanData.docs = func(ctx context.Context, id string) (*formdata.Document, error) {
			if d, ok := clean[id]; ok {
				return d, nil
			}
			d, err := work.Loader.FormData(ctx, id)
			if err != nil {
				return nil, err
			}
			clean[id] = d.Clone()
			return clean[id], nil
		}
		if model != nil {
			if err := layout.NewState(model, &cleanData).RemoveHiddenData(formdata.SetToNull, false); err != nil {
				return nil, fmt.Errorf("removing hidden data before schema validation: %w", err)
			}
		}
		var issues []validation.Issue
		for _, el := range elements {
			sv := s.logic.schemas[el.DataType]
			if sv == nil {
				continue
			}
			doc, err := cleanData.docs(ctx, el.ID)
			if err != nil {
				return nil, err
			}
			got, err := sv.ValidateContext(ctx, doc, work.Language)
			if err != nil {
				// Some values were not matched against their pattern and have no issue; the rest is checked.
				s.log.WarnContext(ctx, "schema validation is incomplete", "instance", in.ID, "dataElement", el.ID, "error", err)
			}
			for _, i := range got {
				i.DataElementID = el.ID
				issues = append(issues, i)
			}
		}
		add(sourceDataAnnotations, issues)
	}

	// DefaultTaskValidator and DefaultDataElementValidator: counts, content types, sizes and file scan of the data
	// types bound to the task. They are not incremental, so they run only when the whole task is validated.
	if !work.Incremental() {
		if q.wantsFull(validate.SourceDefaultTask) {
			add(validate.SourceDefaultTask, validate.TaskDataTypes(in, taskID, s.files.DataTypes()))
		}
		if q.wantsFull(validate.SourceDefaultDataElement) {
			add(validate.SourceDefaultDataElement, validate.DataElements(in, taskID, s.files.DataTypes()))
		}
	}

	run, err := s.hooks.Validate(ctx, work, q.wants)
	if err != nil {
		return nil, err
	}
	bySource := map[string][]validation.Issue{}
	for _, i := range run.Issues {
		// An issue about a field must name a data element the instance has (EnsureIssuesReferenceDataElements).
		if i.DataElementID == "" && i.Field != "" {
			return nil, fmt.Errorf("validator %s returned an issue with field %q and code %q but no data element", i.Source, i.Field, i.Code)
		}
		if i.DataElementID != "" {
			if _, ok := instanceElement(in.Data, i.DataElementID); !ok {
				return nil, fmt.Errorf("validator %s returned an issue with code %q for data element %s, which instance %s does not have",
					i.Source, i.Code, i.DataElementID, in.ID)
			}
		}
		bySource[i.Source] = append(bySource[i.Source], i)
	}
	for _, source := range run.Sources {
		if q.wants(source) {
			add(source, bySource[source])
		}
	}
	return out, nil
}

// builtInTexts are the texts of BuiltInValidationIssues that this runtime raises, by text key and language.
var builtInTexts = map[string]map[string]string{
	validate.RequiredTextKey: {"nb": "Feltet er påkrevd", "nn": "Feltet er påkravd", "en": "Field is required"},
}

// describe gives an issue that has a text key and no description the text as its description
// (ValidationIssueTranslation): the app's text resource for the key, otherwise the built-in text, which exists in nb,
// nn and en, with en for any other language. An issue whose key has no text keeps an empty description. Variables
// of an app text are filled in without a component context, and the data source customTextParameters is not
// supported here.
func (s *Server) describe(texts *layout.State, i *validation.Issue, language string) {
	if i.Description != "" || i.CustomTextKey == "" {
		return
	}
	if t, err := texts.Translate(i.CustomTextKey, nil); err == nil && t != i.CustomTextKey {
		i.Description = t
		return
	}
	byLang, ok := builtInTexts[i.CustomTextKey]
	if !ok {
		byLang, ok = validate.DataElementTexts[i.CustomTextKey]
	}
	if ok {
		switch language {
		case "":
			language = "nb"
		case "nb", "nn":
		default:
			language = "en"
		}
		// The built-in texts name their parameters ({maxCount}); fill them from the issue's custom text parameters.
		text := byLang[language]
		for k, v := range i.CustomTextParameters {
			text = strings.ReplaceAll(text, "{"+k+"}", v)
		}
		i.Description = text
	}
}

// flatten is the list of the validate endpoint: every issue with its source.
func flatten(pairs []sourceIssues) []validation.Issue {
	out := []validation.Issue{}
	for _, p := range pairs {
		out = append(out, p.Issues...)
	}
	return out
}

// handleValidate is ValidateController.ValidateInstance: all validation of the current task.
func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.needAuth(w, r); !ok {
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
	taskID := currentTaskID(in)
	if taskID == "" {
		writeTitled(w, http.StatusConflict, "", "Validation error", "Unable to validate instance without a started process.", nil)
		return
	}
	query := r.URL.Query()
	q := validationRequest{}
	for _, part := range strings.Split(query.Get("ignoredValidators"), ",") {
		if part = strings.TrimSpace(part); part != "" {
			q.ignored = append(q.ignored, part)
		}
	}
	switch strings.ToLower(query.Get("onlyIncrementalValidators")) {
	case "true":
		q.onlyIncremental = new(true)
	case "false":
		q.onlyIncremental = new(false)
	}
	work := DataWork{Instance: in, TaskID: taskID, Language: query.Get("language"), Docs: docSource{s}}
	work.Loader = s.newLoader(in, &work)
	pairs, err := s.runValidation(r.Context(), work, q)
	if err != nil {
		s.validationFailed(w, r, in, err)
		return
	}
	writeJSON(w, http.StatusOK, flatten(pairs))
}

// validationFailed answers for a validation run that could not finish: the Storage status when reading data failed,
// as storageError maps it, otherwise 500 with the cause in the log. The Storage response body is not passed on.
func (s *Server) validationFailed(w http.ResponseWriter, r *http.Request, in *instance.Instance, err error) {
	s.log.ErrorContext(r.Context(), "validation failed", "instance", in.ID, "error", err)
	if httpx.StatusOf(err) != 0 {
		s.storageError(w, r, err, "validation")
		return
	}
	writeProblem(w, http.StatusInternalServerError, "", nil)
}
