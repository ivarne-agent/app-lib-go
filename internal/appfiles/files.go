// Package appfiles reads an unchanged Altinn app directory tree through an fs.FS.
//
// Everything is read and validated once at startup, like AppFilesLoader in .NET (Altinn.App.Core/Internal/App),
// so a broken app fails to start instead of failing on the first request. The application metadata, the BPMN
// process and the JSON schemas are parsed into typed accessors. Only wwwroot is left on the file system, because it
// is served as static files.
package appfiles

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"

	"altinn.studio/app-lib-go/formdata"
)

// Files is the content of one app directory. It is immutable after Load.
type Files struct {
	org, appName string

	metadata   map[string]json.RawMessage
	app        *application
	policy     []byte
	process    *Process
	processXML []byte
	assets     *BrowserAssets

	texts   map[string]*textFile // by file name part, "nb" in resource.nb.json
	models  map[string]*ModelFiles
	schemas map[string]*formdata.Schema // by data type id, only those with a schema file
	options map[string][]AppOption

	uiSettings    []byte                     // ui/Settings.json as it is served
	uiSettingsMap map[string]json.RawMessage // and its members
	footer        []byte
	folders       map[string]*uiFolder

	wwwroot   fs.FS
	customCSS []string
	customJS  []string
}

// textFile is a text resource file: the language written in it and its resources, nil when the file has none.
type textFile struct {
	language  *string
	resources []map[string]json.RawMessage
}

type uiFolder struct {
	settings    []byte // ui/<folder>/Settings.json as it is served, nil when the folder has none
	settingsMap map[string]json.RawMessage
	layouts     map[string][]byte
}

// ModelFiles are the files in models/ that belong to one data type.
type ModelFiles struct {
	JSONSchema, XSD, Prefill, Validation, Calculation []byte
}

// Load reads the app directory at root inside fsys. root may be "." or "".
func Load(fsys fs.FS, root string) (*Files, error) {
	if root == "" {
		root = "."
	}
	sub, err := fs.Sub(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("app files root %q: %w", root, err)
	}
	l := &loader{fsys: sub}
	f := &Files{
		texts:   map[string]*textFile{},
		models:  map[string]*ModelFiles{},
		schemas: map[string]*formdata.Schema{},
		options: map[string][]AppOption{},
		folders: map[string]*uiFolder{},
	}

	meta := l.json("config/applicationmetadata.json")
	if meta == nil {
		l.errs = append(l.errs, "config/applicationmetadata.json: the application metadata file is missing")
	}
	f.policy = l.read("config/authorization/policy.xml")
	if raw := l.read("config/process/process.bpmn"); raw != nil {
		var err error
		f.processXML = raw
		if f.process, err = parseProcess(raw); err != nil {
			l.errs = append(l.errs, "config/process/process.bpmn: "+err.Error())
		}
	}
	if raw := l.json("config/assets.json"); raw != nil {
		f.assets = &BrowserAssets{}
		if err := json.Unmarshal(raw, f.assets); err != nil {
			l.errs = append(l.errs, "config/assets.json: "+err.Error())
		}
	}

	for _, name := range l.names("config/texts", false) {
		lang, ok := strings.CutPrefix(name, "resource.")
		lang, ok2 := strings.CutSuffix(lang, ".json")
		if ok && ok2 && lang != "" {
			if tf := l.textFile("config/texts/" + name); tf != nil {
				f.texts[lang] = tf
			}
		}
	}

	for _, name := range l.names("models", false) {
		for _, kind := range []struct {
			suffix string
			set    func(*ModelFiles, []byte)
			json   bool
		}{
			{".schema.json", func(m *ModelFiles, b []byte) { m.JSONSchema = b }, true},
			{".prefill.json", func(m *ModelFiles, b []byte) { m.Prefill = b }, true},
			{".validation.json", func(m *ModelFiles, b []byte) { m.Validation = b }, true},
			{".calculation.json", func(m *ModelFiles, b []byte) { m.Calculation = b }, true},
			{".xsd", func(m *ModelFiles, b []byte) { m.XSD = b }, false},
		} {
			id, ok := strings.CutSuffix(name, kind.suffix)
			if !ok || id == "" {
				continue
			}
			m := f.models[id]
			if m == nil {
				m = &ModelFiles{}
				f.models[id] = m
			}
			if kind.json {
				kind.set(m, l.json("models/"+name))
			} else {
				kind.set(m, l.read("models/"+name))
			}
			break
		}
	}

	for id, m := range f.models {
		if len(m.JSONSchema) == 0 {
			continue
		}
		sc, err := formdata.ParseSchema(id, m.JSONSchema)
		if err != nil {
			l.errs = append(l.errs, "models/"+id+".schema.json: "+err.Error())
			continue
		}
		f.schemas[id] = sc
	}

	for _, name := range l.names("options", false) {
		if id, ok := strings.CutSuffix(name, ".json"); ok && id != "" {
			if opts := l.options("options/" + name); opts != nil {
				f.options[id] = opts
			}
		}
	}

	f.uiSettings, f.uiSettingsMap = l.object("ui/Settings.json")
	f.footer, _ = l.object("ui/footer.json")
	for _, folder := range l.names("ui", true) {
		uf := &uiFolder{layouts: map[string][]byte{}}
		uf.settings, uf.settingsMap = l.object("ui/" + folder + "/Settings.json")
		for _, name := range l.names("ui/"+folder+"/layouts", false) {
			if page, ok := strings.CutSuffix(name, ".json"); ok && page != "" {
				uf.layouts[page], _ = l.object("ui/" + folder + "/layouts/" + name)
			}
		}
		f.folders[folder] = uf
	}

	f.customCSS = l.names("wwwroot/custom-css", false)
	f.customJS = l.names("wwwroot/custom-js", false)
	if w, err := fs.Sub(sub, "wwwroot"); err == nil {
		if st, err := fs.Stat(w, "."); err == nil && st.IsDir() {
			f.wwwroot = w
		}
	}

	if len(l.errs) > 0 {
		sort.Strings(l.errs)
		return nil, errors.New("the app files cannot be loaded, fix the following and restart the app:\n - " +
			strings.Join(l.errs, "\n - "))
	}

	f.metadata, f.org, f.appName, err = parseMetadata(meta)
	if err != nil {
		return nil, fmt.Errorf("config/applicationmetadata.json: %w", err)
	}
	if f.app, err = decodeApplication(f.metadata); err != nil {
		return nil, fmt.Errorf("config/applicationmetadata.json: %w", err)
	}
	return f, nil
}

// Org and App are taken from the id in application metadata ("org/app"), as AppIdentifier is in .NET.
func (f *Files) Org() string { return f.org }
func (f *Files) App() string { return f.appName }

// Policy is the XACML policy, nil when the app has none.
func (f *Files) Policy() []byte { return f.policy }

// ProcessXML is the content of config/process/process.bpmn as it is served, nil when the app has none.
func (f *Files) ProcessXML() []byte { return f.processXML }

// Process is config/process/process.bpmn parsed, nil when the app has none.
func (f *Files) Process() *Process { return f.process }

// Wwwroot is the static files folder, nil when the app has none.
func (f *Files) Wwwroot() fs.FS { return f.wwwroot }

// CustomCSS and CustomJS are file names in wwwroot/custom-css and wwwroot/custom-js, in ordinal order.
func (f *Files) CustomCSS() []string { return f.customCSS }
func (f *Files) CustomJS() []string  { return f.customJS }

// Assets is config/assets.json, nil when absent.
func (f *Files) Assets() *BrowserAssets { return f.assets }

// Model returns the files of a data type, nil when none exist.
func (f *Files) Model(dataTypeID string) *ModelFiles { return f.models[dataTypeID] }

// Schema is the parsed JSON schema of a data type, nil when the data type has no schema file. It is shared and must
// not be modified.
func (f *Files) Schema(dataTypeID string) *formdata.Schema { return f.schemas[dataTypeID] }

// Footer is ui/footer.json, nil when absent.
func (f *Files) Footer() []byte { return f.footer }

// FolderSettings is ui/<folder>/Settings.json, or ui/Settings.json when folder is empty.
func (f *Files) FolderSettings(folder string) []byte {
	if folder == "" {
		return f.uiSettings
	}
	if uf := f.folders[folder]; uf != nil {
		return uf.settings
	}
	return nil
}

// Layouts returns the layout pages of a folder as one JSON object keyed by page name, in key order, like
// AppResourcesSI.GetLayoutsInFolder. An unknown folder gives "{}".
func (f *Files) Layouts(folder string) []byte {
	var buf bytes.Buffer
	buf.WriteByte('{')
	if uf := f.folders[folder]; uf != nil {
		pages := make([]string, 0, len(uf.layouts))
		for p := range uf.layouts {
			pages = append(pages, p)
		}
		slices.Sort(pages)
		for i, p := range pages {
			if i > 0 {
				buf.WriteByte(',')
			}
			k, _ := json.Marshal(p)
			buf.Write(k)
			buf.WriteByte(':')
			// Valid JSON was checked on load, so Compact cannot fail.
			_ = json.Compact(&buf, uf.layouts[p])
		}
	}
	buf.WriteByte('}')
	return buf.Bytes()
}

// loader accumulates every problem so they are all reported at once.
type loader struct {
	fsys fs.FS
	errs []string
}

func (l *loader) read(name string) []byte {
	b, err := fs.ReadFile(l.fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		l.errs = append(l.errs, name+": "+err.Error())
		return nil
	}
	return bytes.TrimPrefix(b, utf8BOM)
}

// json reads a JSON file in the lenient dialect and returns strict JSON, or nil when absent or invalid.
func (l *loader) json(name string) []byte {
	b := l.read(name)
	if b == nil {
		return nil
	}
	b = standardize(b)
	if !json.Valid(b) {
		var v any
		err := json.Unmarshal(b, &v)
		l.errs = append(l.errs, name+": "+err.Error())
		return nil
	}
	return b
}

// object reads a JSON file that must hold an object, and returns its content and members.
func (l *loader) object(name string) ([]byte, map[string]json.RawMessage) {
	b := l.json(name)
	if b == nil {
		return nil, nil
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(b, &members); err != nil || members == nil {
		l.errs = append(l.errs, name+": must be a JSON object")
		return nil, nil
	}
	return b, members
}

// textFile reads a text resource file: an object with an optional language and a list of resources.
func (l *loader) textFile(name string) *textFile {
	b := l.json(name)
	if b == nil {
		return nil
	}
	var file struct {
		Language  *string                      `json:"language"`
		Resources []map[string]json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		l.errs = append(l.errs, name+": "+err.Error())
		return nil
	}
	return &textFile{language: file.Language, resources: file.Resources}
}

// options reads a code list file; see [parseOptions] for the accepted shape.
func (l *loader) options(name string) []AppOption {
	b := l.json(name)
	if b == nil {
		return nil
	}
	opts, err := parseOptions(b)
	if err != nil {
		l.errs = append(l.errs, name+err.Error())
		return nil
	}
	return opts
}

// names lists a directory's files (or sub directories), sorted; a missing directory is empty.
func (l *loader) names(dir string, dirs bool) []string {
	entries, err := fs.ReadDir(l.fsys, path.Clean(dir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() == dirs {
			out = append(out, e.Name())
		}
	}
	return out // ReadDir sorts by file name
}

// UIFolders are the names of the folders in ui/ that have layouts or settings, sorted.
func (f *Files) UIFolders() []string {
	names := make([]string, 0, len(f.folders))
	for n := range f.folders {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// LayoutPage is one layout file of a ui folder: its name without ".json" and its content.
type LayoutPage struct {
	Name string
	JSON []byte
}

// LayoutPages are the layout files of a folder: first the pages that pages.order of the folder's Settings.json
// lists, in that order, then the rest sorted by name. An unknown folder has none.
func (f *Files) LayoutPages(folder string) []LayoutPage {
	uf := f.folders[folder]
	if uf == nil {
		return nil
	}
	var order []string
	if raw, ok := uf.settingsMap["pages"]; ok {
		var pages struct {
			Order []string `json:"order"`
		}
		if json.Unmarshal(raw, &pages) == nil {
			order = pages.Order
		}
	}
	out := make([]LayoutPage, 0, len(uf.layouts))
	seen := map[string]bool{}
	for _, name := range order {
		if b, ok := uf.layouts[name]; ok && !seen[name] {
			seen[name] = true
			out = append(out, LayoutPage{name, b})
		}
	}
	rest := make([]string, 0, len(uf.layouts))
	for name := range uf.layouts {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	slices.Sort(rest)
	for _, name := range rest {
		out = append(out, LayoutPage{name, uf.layouts[name]})
	}
	return out
}

// TextLanguages are the language parts of the names of every text resource file, in no particular order.
func (f *Files) TextLanguages() []string {
	out := make([]string, 0, len(f.texts))
	for k := range f.texts {
		out = append(out, k)
	}
	return out
}

// TextResources are the resources of resource.<language>.json as the file has them, nil when the app has no file
// for the language.
func (f *Files) TextResources(language string) []map[string]json.RawMessage {
	if tf := f.texts[language]; tf != nil {
		return tf.resources
	}
	return nil
}
