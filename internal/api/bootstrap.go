package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/validation"
)

// handleBootstrapForm is FormBootstrapController.GetInstanceFormBootstrap: layouts, the data models the layouts
// refer to (schema, initial data with row ids, writable) and static options, in one response.
//
// The whole current task is validated (every validator, none ignored): the issues of a data element the response
// has go into its initialValidationIssues, the ones without a data element into validationIssues, and both are
// left out when empty. expressionValidationConfig and calculationConfig are passed through from the app files.
func (s *Server) handleBootstrapForm(w http.ResponseWriter, r *http.Request) {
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
	folder := r.PathValue("uiFolder")
	if s.files.FolderSettings(folder) == nil {
		writeTitled(w, http.StatusNotFound, "", "UI folder not found", fmt.Sprintf("UI folder '%s' not found", folder), nil)
		return
	}
	defaultType := s.files.DefaultDataType(folder)
	in := ref.Inst

	override := r.URL.Query().Get("dataElementId")
	if override != "" {
		el, found := instanceElement(in.Data, override)
		if !found {
			writeTitled(w, http.StatusNotFound, "", "Data element not found", fmt.Sprintf("Data element '%s' not found on instance.", override), nil)
			return
		}
		if defaultType != "" && el.DataType != defaultType {
			writeTitled(w, http.StatusBadRequest, "", "Data type mismatch",
				fmt.Sprintf("Data element type '%s' does not match expected data type '%s'.", el.DataType, defaultType), nil)
			return
		}
	} else if defaultType != "" && len(in.DataElementsOfType(defaultType)) > 1 {
		writeTitled(w, http.StatusBadRequest, "", "Missing data element ID",
			fmt.Sprintf("'dataElementId' is a required argument when multiple data elements of type '%s' exist on the instance.", defaultType), nil)
		return
	}
	if defaultType == "" {
		s.log.ErrorContext(r.Context(), "ui folder has no defaultDataType", "folder", folder)
		writeTitled(w, http.StatusInternalServerError, "", "Failed to load form data", "Unable to find default data type for folder", nil)
		return
	}

	layouts := s.files.Layouts(folder)
	types, options, static := analyzeLayouts(layouts, defaultType)

	// pdf is the bool query parameter, which ASP.NET binds ignoring case. A PDF render gets no validation and no
	// validation or calculation config (FormBootstrapService.GetInstanceFormBootstrap and LoadInstanceDataModels).
	pdf := strings.EqualFold(r.URL.Query().Get("pdf"), "true")

	// Initial validation, as LoadAndPartitionInitialValidations: not for PDF, and only in a task.
	byElement := map[string][]validation.Issue{}
	var taskIssues []validation.Issue
	if taskID := currentTaskID(in); taskID != "" && !pdf {
		work := DataWork{Instance: in, TaskID: taskID, Language: r.URL.Query().Get("language"), Docs: docSource{s}}
		work.Loader = s.newLoader(in, &work)
		pairs, err := s.runValidation(r.Context(), work, validationRequest{onlyIncremental: new(true)})
		if err != nil {
			s.validationFailed(w, r, in, err)
			return
		}
		for _, i := range flatten(pairs) {
			if i.DataElementID == "" {
				taskIssues = append(taskIssues, i)
			} else {
				byElement[i.DataElementID] = append(byElement[i.DataElementID], i)
			}
		}
	}

	models := map[string]json.RawMessage{}
	for _, id := range types {
		dt := s.files.DataType(id)
		if dt == nil || !dt.IsFormData() {
			continue // .NET logs "missing AppLogic.ClassRef" and skips it
		}
		var el = in.DataElementsOfType(id)
		if id == defaultType && override != "" {
			e, _ := instanceElement(in.Data, override)
			el = el[:0]
			el = append(el, e)
		}
		if len(el) == 0 {
			continue
		}
		if len(el) > 1 {
			writeTitled(w, http.StatusBadRequest, "", "Failed to load form data", fmt.Sprintf("Multiple data elements found for data type '%s'", id), nil)
			return
		}
		doc, err := s.readFormData(r.Context(), in, el[0], dt)
		if err != nil {
			s.dataReadError(w, r, err, el[0].ID)
			return
		}
		doc.InitializeRowIDs() // includeRowId: true; not stored here, the first patch carries the ids
		info := struct {
			Schema                     json.RawMessage    `json:"schema"`
			InitialData                json.RawMessage    `json:"initialData"`
			DataElementID              string             `json:"dataElementId"`
			Writable                   bool               `json:"writable"`
			ExpressionValidationConfig json.RawMessage    `json:"expressionValidationConfig,omitempty"`
			CalculationConfig          json.RawMessage    `json:"calculationConfig,omitempty"`
			InitialValidationIssues    []validation.Issue `json:"initialValidationIssues,omitempty"`
		}{Schema: json.RawMessage("{}"), InitialData: doc.Bytes(), DataElementID: el[0].ID, Writable: writable(dt, in, el[0]),
			InitialValidationIssues: byElement[el[0].ID]}
		if files := s.files.Model(id); files != nil {
			if len(files.JSONSchema) > 0 {
				info.Schema = files.JSONSchema
			}
			if info.Writable && !pdf {
				if len(files.Validation) > 0 {
					info.ExpressionValidationConfig = files.Validation
				}
				if len(files.Calculation) > 0 {
					info.CalculationConfig = files.Calculation
				}
			}
		}
		b, err := json.Marshal(info)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "", nil)
			return
		}
		models[id] = b
	}

	language := r.URL.Query().Get("language")
	if language == "" {
		language = "nb" // FormBootstrapController: [FromQuery] string language = "nb"
	}
	staticOptions := s.loadStaticOptions(r.Context(), options, static, language)
	writeJSON(w, http.StatusOK, struct {
		Layouts          json.RawMessage            `json:"layouts"`
		DataModels       map[string]json.RawMessage `json:"dataModels"`
		StaticOptions    map[string]staticOptionSet `json:"staticOptions"`
		ValidationIssues []validation.Issue         `json:"validationIssues,omitempty"`
	}{Layouts: layouts, DataModels: models, StaticOptions: staticOptions, ValidationIssues: taskIssues})
}

func instanceElement(data []instance.DataElement, id string) (instance.DataElement, bool) {
	for _, d := range data {
		if d.ID == id {
			return d, true
		}
	}
	return instance.DataElement{}, false
}

// analyzeLayouts is LayoutAnalysisService: the data types the layouts refer to (the default one, binding objects with a
// dataType, and ["dataModel", path, dataType] expressions) and the options ids (optionsId properties and
// ["optionLabel", id, ...] expressions). Both sorted. static are the options ids that GetStaticOptionsReferences
// counts as statically configured: those of an optionLabel expression or of at least one component with neither
// mapping nor queryParameters (missing, null or {}).
func analyzeLayouts(layouts []byte, defaultType string) (types, options []string, static map[string]bool) {
	set, opts := map[string]bool{defaultType: true}, map[string]bool{}
	static = map[string]bool{}
	var root any
	if json.Unmarshal(layouts, &root) != nil {
		return []string{defaultType}, nil, static
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if b, ok := x["dataModelBindings"].(map[string]any); ok {
				for _, bv := range b {
					if bo, ok := bv.(map[string]any); ok {
						if dt, ok := bo["dataType"].(string); ok && dt != "" {
							set[dt] = true
						}
					}
				}
			}
			if id, ok := x["optionsId"].(string); ok && id != "" {
				opts[id] = true
				if missingNullOrEmpty(x, "mapping") && missingNullOrEmpty(x, "queryParameters") {
					static[id] = true
				}
			}
			for _, c := range x {
				walk(c)
			}
		case []any:
			if len(x) >= 3 {
				if a, ok := x[0].(string); ok && a == "dataModel" {
					if _, ok := x[1].(string); ok {
						if dt, ok := x[2].(string); ok && dt != "" {
							set[dt] = true
						}
					}
				}
			}
			if len(x) >= 2 {
				if a, ok := x[0].(string); ok && a == "optionLabel" {
					if id, ok := x[1].(string); ok && id != "" {
						opts[id] = true
						static[id] = true
					}
				}
			}
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(root)
	for k := range set {
		types = append(types, k)
	}
	for k := range opts {
		options = append(options, k)
	}
	slices.Sort(types)
	slices.Sort(options)
	return types, options, static
}

// missingNullOrEmpty is LayoutAnalysisService.IsMissingNullOrEmptyObject.
func missingNullOrEmpty(obj map[string]any, prop string) bool {
	v, ok := obj[prop]
	if !ok || v == nil {
		return true
	}
	m, isObj := v.(map[string]any)
	return isObj && len(m) == 0
}
