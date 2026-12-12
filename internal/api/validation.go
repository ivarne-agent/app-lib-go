package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/schemavalidation"
	"altinn.studio/app-lib-go/internal/validate"
	"altinn.studio/app-lib-go/validation"
)

// sourceDataAnnotations is the source of the JSON Schema issues. .NET validates the C# model's data annotations
// under this name, and the frontend lists it among the validators it runs itself.
const sourceDataAnnotations = "DataAnnotations"

// validators is what validation needs from the app files, built once at startup: the layout model of every ui
// folder, and per form data type the compiled JSON Schema and the expression validations.
type validators struct {
	models  map[string]*layout.Model // by ui folder, which is the task id
	schemas map[string]*schemavalidation.Validator
	exprs   map[string]*validate.ExpressionConfig
}

// newValidators parses layouts, schemas and validation configurations. A file that cannot be used is an error that
// names it, so the app does not start with validation that silently does less than the files say.
func newValidators(files *appfiles.Files, log *slog.Logger) (*validators, error) {
	v := &validators{models: map[string]*layout.Model{}, schemas: map[string]*schemavalidation.Validator{},
		exprs: map[string]*validate.ExpressionConfig{}}

	var sets []*layout.LayoutSet
	var withLayouts []string
	for _, folder := range files.UIFolders() {
		pages := files.LayoutPages(folder)
		if len(pages) == 0 {
			continue
		}
		lp := make([]layout.Page, len(pages))
		for i, p := range pages {
			lp[i] = layout.Page{Name: p.Name, JSON: p.JSON}
		}
		set, err := layout.ParseLayoutSet(folder, files.DefaultDataType(folder), lp)
		if err != nil {
			return nil, fmt.Errorf("ui/%s: %w", folder, err)
		}
		sets = append(sets, set)
		withLayouts = append(withLayouts, folder)
	}
	for _, folder := range withLayouts {
		m, err := layout.NewModel(sets, folder) // every set, because a subform shows another set
		if err != nil {
			return nil, fmt.Errorf("ui/%s: %w", folder, err)
		}
		v.models[folder] = m
	}

	for _, dt := range files.DataTypes() {
		if !dt.IsFormData() {
			continue
		}
		mf := files.Model(dt.ID)
		if mf == nil {
			continue
		}
		if len(mf.JSONSchema) > 0 {
			name := "models/" + dt.ID + ".schema.json"
			sv, err := schemavalidation.Compile(name, mf.JSONSchema, schemavalidation.WithClassRef(dt.AppLogic.ClassRef))
			if err != nil {
				return nil, err
			}
			for _, w := range sv.Warnings() {
				log.Warn("JSON schema is not fully checked", "file", name, "warning", w)
			}
			v.schemas[dt.ID] = sv
		}
		if len(mf.Validation) > 0 {
			name := "models/" + dt.ID + ".validation.json"
			cfg, err := validate.ParseExpressionConfig(mf.Validation)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			for _, m := range cfg.Skipped() {
				log.Error("expression validation is skipped", "file", name, "reason", m)
			}
			v.exprs[dt.ID] = cfg
		}
	}
	return v, nil
}

// evalData is the layout engine's view of one instance in one request: layout.Data over the loader of the request.
type evalData struct {
	ctx      context.Context
	s        *Server
	in       *instance.Instance
	docs     func(ctx context.Context, id string) (*formdata.Document, error)
	language string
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

func (d *evalData) TextResources(language string) ([]layout.TextResource, error) {
	raw := d.s.files.TextResources(language)
	if raw == nil {
		return nil, nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var out []layout.TextResource
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("text resources of %q: %w", language, err)
	}
	return out, nil
}

func (d *evalData) FrontendSettings() map[string]string { return d.s.cfg.FrontEndSettings }
func (d *evalData) Language() string                    { return d.language }
func (d *evalData) GatewayAction() string               { return "" }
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
	return !slices.ContainsFunc(q.ignored, func(i string) bool { return strings.EqualFold(i, source) })
}

// runValidation is ValidationService: the built-in validators, then the app's. With no work.Changed it validates
// the whole task (ValidateInstanceAtTask); with changes it is the incremental run after a write
// (ValidateIncrementalFormData), where the built-in validators still look at everything, as HasRelevantChanges of
// the .NET ones always says, and the app's validators are narrowed by their options.
//
// The result has one entry per validator that ran, in order, also when it found nothing.
func (s *Server) runValidation(ctx context.Context, work DataWork, q validationRequest) ([]sourceIssues, error) {
	in, taskID := work.Instance, work.TaskID
	data := &evalData{ctx: ctx, s: s, in: in, docs: work.Loader.FormData, language: work.Language}
	model := s.validators.models[taskID]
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
		return s.validators.exprs[el.DataType] != nil
	}) {
		state := layout.NewState(model, data)
		var issues []validation.Issue
		for _, el := range elements {
			cfg := s.validators.exprs[el.DataType]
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
		return s.validators.schemas[el.DataType] != nil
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
			sv := s.validators.schemas[el.DataType]
			if sv == nil {
				continue
			}
			doc, err := cleanData.docs(ctx, el.ID)
			if err != nil {
				return nil, err
			}
			for _, i := range sv.Validate(doc, work.Language) {
				i.DataElementID = el.ID
				issues = append(issues, i)
			}
		}
		add(sourceDataAnnotations, issues)
	}

	run, err := s.hooks.Validate(ctx, work)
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
	if byLang, ok := builtInTexts[i.CustomTextKey]; ok {
		switch language {
		case "":
			language = "nb"
		case "nb", "nn":
		default:
			language = "en"
		}
		i.Description = byLang[language]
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
// otherwise 500 with the cause in the log.
func (s *Server) validationFailed(w http.ResponseWriter, r *http.Request, in *instance.Instance, err error) {
	s.log.ErrorContext(r.Context(), "validation failed", "instance", in.ID, "error", err)
	writeProblem(w, http.StatusInternalServerError, "", nil)
}
