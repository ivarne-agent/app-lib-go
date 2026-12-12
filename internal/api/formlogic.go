package api

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/calculate"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/schemavalidation"
	"altinn.studio/app-lib-go/internal/validate"
)

// formLogic is what validation and calculation need from the app files, built once at startup: the layout model
// of every ui folder, the text resources of every language, and per form data type the compiled JSON Schema, the
// expression validations and the calculations.
type formLogic struct {
	models  map[string]*layout.Model // by ui folder, which is the task id
	texts   map[string]textResources // by language
	schemas map[string]*schemavalidation.Validator
	exprs   map[string]*validate.ExpressionConfig
	calcs   map[string]*calculate.Config
}

// textResources are the texts of one language as the layout engine reads them, or the error of reading them. The
// slice is shared by every request and must not be changed.
type textResources struct {
	list []layout.TextResource
	err  error
}

func parseTexts(files *appfiles.Files) map[string]textResources {
	out := map[string]textResources{}
	for _, language := range files.TextLanguages() {
		var t textResources
		if b, err := json.Marshal(files.TextResources(language)); err != nil {
			t.err = err
		} else if err := json.Unmarshal(b, &t.list); err != nil {
			t.err = fmt.Errorf("text resources of %q: %w", language, err)
		}
		out[language] = t
	}
	return out
}

// newFormLogic parses layouts, schemas, validation and calculation configurations. A file that cannot be used is
// an error that names it, so the app does not start with validation or calculation that silently does less than
// the files say. .NET rejects an invalid calculation.json when it loads the app files, as here.
func newFormLogic(files *appfiles.Files, log *slog.Logger) (*formLogic, error) {
	v := &formLogic{models: map[string]*layout.Model{}, texts: parseTexts(files), schemas: map[string]*schemavalidation.Validator{},
		exprs: map[string]*validate.ExpressionConfig{}, calcs: map[string]*calculate.Config{}}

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
		if len(mf.Calculation) > 0 {
			name := "models/" + dt.ID + ".calculation.json"
			cfg, err := calculate.Parse(mf.Calculation)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			v.calcs[dt.ID] = cfg
		}
	}
	return v, nil
}
