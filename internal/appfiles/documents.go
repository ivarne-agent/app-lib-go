package appfiles

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// BrowserAssets is config/assets.json: extra tags the index page loads (BrowserAssetsConfiguration.cs).
type BrowserAssets struct {
	Stylesheets []BrowserStylesheet `json:"stylesheets"`
	Scripts     []BrowserScript     `json:"scripts"`
}

type BrowserStylesheet struct {
	URL         string `json:"url"`
	Media       string `json:"media"`
	Integrity   string `json:"integrity"`
	CrossOrigin bool   `json:"crossorigin"`
}

type BrowserScript struct {
	URL         string  `json:"url"`
	Type        *string `json:"type"`
	Async       bool    `json:"async"`
	Defer       bool    `json:"defer"`
	NoModule    bool    `json:"nomodule"`
	Integrity   string  `json:"integrity"`
	CrossOrigin bool    `json:"crossorigin"`
}

// Properties of ApplicationMetadata (Storage's Application plus app-lib's additions), camel-cased as System.Text.Json
// writes them. Used to repair the case of keys the way PropertyNameCaseInsensitive does on read.
var applicationProperties = []string{
	"id", "versionId", "org", "title", "validFrom", "validTo", "processId", "dataTypes", "partyTypesAllowed",
	"autoDeleteOnProcessEnd", "preventInstanceDeletionForDays", "presentationFields", "dataFields", "eFormidling",
	"onEntry", "messageBoxConfig", "copyInstanceSettings", "apiScopes", "storageAccountNumber",
	"disallowUserInstantiation", "homepage", "keywords", "description", "access", "contactPoints", "status",
	"created", "createdBy", "lastChanged", "lastChangedBy",
	"features", "logo", "altinnNugetVersion", "promptForParty", "externalApiIds", "onProcessEnd",
}

// RuntimeVersion is what altinnNugetVersion says. The frontend does not read it.
const RuntimeVersion = "go-m0"

func parseMetadata(b []byte) (map[string]json.RawMessage, string, string, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil || raw == nil {
		return nil, "", "", errors.New("must be a JSON object")
	}
	m := canonicalKeys(raw, applicationProperties, true)
	var id string
	if err := json.Unmarshal(m["id"], &id); err != nil {
		return nil, "", "", errors.New(`"id" must be a string like "org/app"`)
	}
	org, app, ok := strings.Cut(id, "/")
	if !ok || org == "" || app == "" || strings.Contains(app, "/") {
		return nil, "", "", fmt.Errorf(`"id" must be "org/app", got %q`, id)
	}
	return m, org, app, nil
}

// ApplicationMetadata returns the metadata as the runtime serves it: the file, plus what app-lib adds (feature
// toggles, the entry default, altinnNugetVersion) and the defaults of non-nullable properties. With includeNulls the
// remaining unset Application properties appear as null, as on the REST endpoint; the global data omits them.
//
// Nested objects such as dataTypes are passed through untouched, so their defaults are not filled in.
func (f *Files) ApplicationMetadata(features map[string]bool, includeNulls bool) map[string]any {
	out := make(map[string]any, len(f.metadata)+len(applicationProperties))
	for k, v := range f.metadata {
		if string(bytes.TrimSpace(v)) == "null" {
			continue
		}
		out[k] = v
	}
	setDefault := func(k string, v any) {
		if _, ok := out[k]; !ok {
			out[k] = v
		}
	}
	setDefault("autoDeleteOnProcessEnd", false)
	setDefault("disallowUserInstantiation", false)
	out["altinnNugetVersion"] = RuntimeVersion
	out["features"] = nonNil(features)

	onEntry := map[string]json.RawMessage{}
	if raw, ok := out["onEntry"].(json.RawMessage); ok {
		_ = json.Unmarshal(raw, &onEntry)
	}
	if show, ok := onEntry["show"]; !ok || string(bytes.TrimSpace(show)) == "null" {
		onEntry["show"] = json.RawMessage(`"new-instance"`)
	}
	out["onEntry"] = onEntry

	if includeNulls {
		for _, k := range applicationProperties {
			if _, ok := out[k]; !ok {
				out[k] = nil
			}
		}
	}
	return out
}

func nonNil(m map[string]bool) map[string]bool {
	if m == nil {
		return map[string]bool{}
	}
	return m
}

// Known properties of GlobalPageSettings, Pages and LayoutSettings. Unknown keys are dropped on a round trip through
// the .NET types, so they are dropped here too.
var (
	globalSettingsProperties = []string{
		"hideCloseButton", "showLanguageSelector", "showExpandWidthButton", "expandedWidth", "showProgress",
		"hideOptionalIndicator", "autoSaveBehavior", "navigationTitle", "taskNavigation", "validationOnNavigation",
		"validateOnBackToSummary", "hideAppNameInPdf",
	}
	pagesProperties = append(slices.Clone(globalSettingsProperties),
		"order", "groups", "excludeFromPdf", "pdfLayoutName")
	layoutSettingsProperties = []string{"$schema", "defaultDataType", "pages", "components"}
)

// UIConfiguration is the "ui" part of the global data: settings per folder plus the global settings with
// defaults. It fails when no folder has a Settings.json, as BootstrapGlobalService does.
func (f *Files) UIConfiguration() (map[string]any, error) {
	folders := map[string]any{}
	for id, uf := range f.folders {
		if uf.settings == nil {
			continue
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(uf.settings, &raw); err != nil || raw == nil {
			return nil, fmt.Errorf("ui/%s/Settings.json: must be a JSON object", id)
		}
		s := canonicalKeys(raw, layoutSettingsProperties, false)
		if p, ok := s["pages"]; ok {
			var pages map[string]json.RawMessage
			if err := json.Unmarshal(p, &pages); err == nil && pages != nil {
				s["pages"] = mustMarshal(dropNulls(canonicalKeys(pages, pagesProperties, false)))
			}
		}
		folders[id] = dropNulls(s)
	}
	if len(folders) == 0 {
		return nil, errors.New("no UI configuration found: no ui/<folder>/Settings.json")
	}

	settings := map[string]any{
		"hideCloseButton":       false,
		"showLanguageSelector":  false,
		"showExpandWidthButton": false,
		"expandedWidth":         false,
		"showProgress":          false,
		"hideOptionalIndicator": false,
		"autoSaveBehavior":      "onChangeFormData",
	}
	if f.uiSettings != nil {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(f.uiSettings, &raw); err != nil || raw == nil {
			return nil, errors.New("ui/Settings.json: must be a JSON object")
		}
		for k, v := range dropNulls(canonicalKeys(raw, globalSettingsProperties, false)) {
			settings[k] = v
		}
	}
	return map[string]any{"folders": folders, "settings": settings}, nil
}

// Language is one entry of applicationlanguages.
type Language struct {
	Language *string `json:"language"`
}

// Languages lists the languages of the text files named resource.xx.json, as ApplicationLanguage does: the
// language value comes from inside each file, not from its name.
func (f *Files) Languages() []Language {
	keys := make([]string, 0, len(f.texts))
	for k := range f.texts {
		// Only two lower case letters count, as before the files were served from memory.
		if len(k) == 2 && k[0] >= 'a' && k[0] <= 'z' && k[1] >= 'a' && k[1] <= 'z' {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	out := make([]Language, 0, len(keys))
	for _, k := range keys {
		var l struct {
			Language *string `json:"language"`
		}
		_ = json.Unmarshal(f.texts[k].raw, &l) // lenient: an unusual file yields a null language, as in .NET
		out = append(out, Language{Language: l.Language})
	}
	return out
}

// HasText reports whether resource.<language>.json exists.
func (f *Files) HasText(language string) bool {
	_, ok := f.texts[language]
	return ok
}

// Text returns the text resource for a language as the TextResource model serialises: id, org, language and
// resources, where each resource has id, value and variables. The REST endpoint writes missing values as null,
// the global data omits them.
func (f *Files) Text(org, app, language string, includeNulls bool) (map[string]any, error) {
	tf, ok := f.texts[language]
	if !ok {
		return nil, nil
	}
	var file struct {
		Resources []map[string]json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(tf.raw, &file); err != nil {
		return nil, fmt.Errorf("text resource %s: %w", language, err)
	}
	resources := make([]map[string]any, 0, len(file.Resources))
	for _, r := range file.Resources {
		r = canonicalKeys(r, []string{"id", "value", "variables"}, false)
		res := map[string]any{}
		for _, k := range []string{"id", "value", "variables"} {
			if v, ok := r[k]; ok && string(bytes.TrimSpace(v)) != "null" {
				res[k] = v
			} else if includeNulls {
				res[k] = nil
			}
		}
		resources = append(resources, res)
	}
	doc := map[string]any{
		"id":       org + "-" + app + "-" + language,
		"org":      org,
		"language": language,
	}
	switch {
	case file.Resources != nil:
		doc["resources"] = resources
	case includeNulls:
		doc["resources"] = nil
	}
	return doc, nil
}

// AppOption is one code list entry. Value keeps the JSON type it had in the file.
type AppOption struct {
	Value       any               `json:"value"`
	Label       string            `json:"label"`
	Description string            `json:"description,omitempty"`
	HelpText    string            `json:"helpText,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
}

// Options reads options/<id>.json. It returns nil, nil when there is no such file. The accepted shape follows
// AppOptionConverter: unknown properties and a missing label are errors.
func (f *Files) Options(id string) ([]AppOption, error) {
	raw, ok := f.options[id]
	if !ok {
		return nil, nil
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("options/%s.json: %w", id, err)
	}
	out := make([]AppOption, 0, len(items))
	for i, item := range items {
		var o AppOption
		var haveLabel bool
		for k, v := range item {
			var err error
			switch strings.ToLower(k) {
			case "value":
				// Numbers are doubles in .NET (AppOption writes a double), booleans and null keep their type.
				var x any
				err = json.Unmarshal(v, &x)
				switch x.(type) {
				case string, float64, bool, nil:
					o.Value = x
				default:
					err = errors.New("must be a string, number, boolean or null")
				}
			case "label":
				err = json.Unmarshal(v, &o.Label)
				haveLabel = true
			case "description":
				err = json.Unmarshal(v, &o.Description)
			case "helptext":
				err = json.Unmarshal(v, &o.HelpText)
			case "tags":
				err = json.Unmarshal(v, &o.Tags)
			default:
				err = errors.New("unknown property")
			}
			if err != nil {
				return nil, fmt.Errorf("options/%s.json[%d].%s: %w", id, i, k, err)
			}
		}
		if !haveLabel {
			return nil, fmt.Errorf("options/%s.json[%d]: missing required property 'label'", id, i)
		}
		out = append(out, o)
	}
	return out, nil
}

// canonicalKeys renames keys that match a known property case-insensitively. Unknown keys are kept or dropped.
func canonicalKeys(in map[string]json.RawMessage, known []string, keepUnknown bool) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(in))
	for k, v := range in {
		if i := slices.IndexFunc(known, func(s string) bool { return strings.EqualFold(s, k) }); i >= 0 {
			out[known[i]] = v
		} else if keepUnknown {
			out[k] = v
		}
	}
	return out
}

// dropNulls removes properties whose value is null: the global data is written with WhenWritingNull.
func dropNulls(in map[string]json.RawMessage) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if string(bytes.TrimSpace(v)) != "null" {
			out[k] = v
		}
	}
	return out
}

func mustMarshal(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // inputs are already valid JSON
	}
	return b
}
