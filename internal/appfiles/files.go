// Package appfiles reads an unchanged Altinn app directory tree through an fs.FS.
//
// Everything is read and validated once at startup, like AppFilesLoader in .NET (Altinn.App.Core/Internal/App),
// so a broken app fails to start instead of failing on the first request. Only wwwroot is left on the file system,
// because it is served as static files.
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
)

// Files is the content of one app directory. It is immutable after Load.
type Files struct {
	org, app string

	metadata map[string]json.RawMessage
	policy   []byte
	process  []byte
	assets   *BrowserAssets

	texts   map[string]textFile // by file name part, "nb" in resource.nb.json
	models  map[string]*ModelFiles
	options map[string][]byte

	uiSettings []byte
	footer     []byte
	folders    map[string]*uiFolder

	wwwroot   fs.FS
	customCSS []string
	customJS  []string
}

type textFile struct {
	raw []byte
}

type uiFolder struct {
	settings []byte
	layouts  map[string][]byte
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
		texts:   map[string]textFile{},
		models:  map[string]*ModelFiles{},
		options: map[string][]byte{},
		folders: map[string]*uiFolder{},
	}

	meta := l.json("config/applicationmetadata.json")
	if meta == nil {
		l.errs = append(l.errs, "config/applicationmetadata.json: the application metadata file is missing")
	}
	f.policy = l.read("config/authorization/policy.xml")
	f.process = l.read("config/process/process.bpmn")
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
			f.texts[lang] = textFile{raw: l.json("config/texts/" + name)}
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

	for _, name := range l.names("options", false) {
		if id, ok := strings.CutSuffix(name, ".json"); ok && id != "" {
			f.options[id] = l.json("options/" + name)
		}
	}

	f.uiSettings = l.json("ui/Settings.json")
	f.footer = l.json("ui/footer.json")
	for _, folder := range l.names("ui", true) {
		uf := &uiFolder{settings: l.json("ui/" + folder + "/Settings.json"), layouts: map[string][]byte{}}
		for _, name := range l.names("ui/"+folder+"/layouts", false) {
			if page, ok := strings.CutSuffix(name, ".json"); ok && page != "" {
				uf.layouts[page] = l.json("ui/" + folder + "/layouts/" + name)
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

	f.metadata, f.org, f.app, err = parseMetadata(meta)
	if err != nil {
		return nil, fmt.Errorf("config/applicationmetadata.json: %w", err)
	}
	return f, nil
}

// Org and App are taken from the id in application metadata ("org/app"), as AppIdentifier is in .NET.
func (f *Files) Org() string { return f.org }
func (f *Files) App() string { return f.app }

// Policy is the XACML policy, nil when the app has none.
func (f *Files) Policy() []byte { return f.policy }

// Process is the BPMN file, nil when the app has none.
func (f *Files) Process() []byte { return f.process }

// Wwwroot is the static files folder, nil when the app has none.
func (f *Files) Wwwroot() fs.FS { return f.wwwroot }

// CustomCSS and CustomJS are file names in wwwroot/custom-css and wwwroot/custom-js, in ordinal order.
func (f *Files) CustomCSS() []string { return f.customCSS }
func (f *Files) CustomJS() []string  { return f.customJS }

// Assets is config/assets.json, nil when absent.
func (f *Files) Assets() *BrowserAssets { return f.assets }

// Model returns the files of a data type, nil when none exist.
func (f *Files) Model(dataTypeID string) *ModelFiles { return f.models[dataTypeID] }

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
