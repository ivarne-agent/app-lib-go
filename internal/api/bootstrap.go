package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"altinn.studio/app-lib-go/instance"
)

// handleBootstrapForm is FormBootstrapController.GetInstanceFormBootstrap: layouts, the data models the layouts
// refer to (schema, initial data with row ids, writable) and static options, in one response.
//
// Validation is M2: the response has no validationIssues and no initialValidationIssues (the same shape as .NET when
// there are no issues). expressionValidationConfig and calculationConfig are passed through from the app files.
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
	m, err := s.model()
	if err != nil {
		s.log.ErrorContext(r.Context(), "reading the app model", "error", err)
		writeProblem(w, http.StatusInternalServerError, "", nil)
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
	types, options := analyzeLayouts(layouts, defaultType)

	models := map[string]json.RawMessage{}
	for _, id := range types {
		dt := m.dataType(id)
		if dt == nil || !dt.isForm() {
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
		doc, err := s.readFormData(r.Context(), m, in, el[0], dt)
		if err != nil {
			s.dataReadError(w, r, err, el[0].ID)
			return
		}
		doc.InitializeRowIDs() // includeRowId: true; not stored here, the first patch carries the ids
		info := struct {
			Schema                     json.RawMessage `json:"schema"`
			InitialData                json.RawMessage `json:"initialData"`
			DataElementID              string          `json:"dataElementId"`
			Writable                   bool            `json:"writable"`
			ExpressionValidationConfig json.RawMessage `json:"expressionValidationConfig,omitempty"`
			CalculationConfig          json.RawMessage `json:"calculationConfig,omitempty"`
		}{Schema: json.RawMessage("{}"), InitialData: doc.Bytes(), DataElementID: el[0].ID, Writable: dt.writable(in, el[0])}
		if files := s.files.Model(id); files != nil {
			if len(files.JSONSchema) > 0 {
				info.Schema = files.JSONSchema
			}
			if info.Writable {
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

	staticOptions := map[string]any{}
	for _, id := range options {
		if opts, err := s.files.Options(id); err == nil && opts != nil {
			staticOptions[id] = map[string]any{"options": opts}
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Layouts       json.RawMessage            `json:"layouts"`
		DataModels    map[string]json.RawMessage `json:"dataModels"`
		StaticOptions map[string]any             `json:"staticOptions"`
	}{Layouts: layouts, DataModels: models, StaticOptions: staticOptions})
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
// ["optionLabel", id, ...] expressions). Both sorted.
func analyzeLayouts(layouts []byte, defaultType string) (types, options []string) {
	set, opts := map[string]bool{defaultType: true}, map[string]bool{}
	var root any
	if json.Unmarshal(layouts, &root) != nil {
		return []string{defaultType}, nil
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
	return types, options
}
