package schemavalidation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/validation"
)

// Option configures Compile.
type Option func(*config)

type config struct {
	classRef string
	budget   time.Duration
}

// WithClassRef gives the classRef of the data type (appLogic.classRef in applicationmetadata.json). The frontend
// validates the data against the definition of that name ("Altinn.App.Models." removed) in $defs or definitions,
// when the schema has no info.rootNode or info.meldingsnavn and has such a definition. Without it, validation
// starts at the same place as with a classRef that names no definition.
func WithClassRef(classRef string) Option { return func(c *config) { c.classRef = classRef } }

// Validator checks form data against the JSON Schema of one data type. It is safe for concurrent use.
//
// Each concurrent validation needs a compiled schema of its own, because the patterns of a compiled schema charge
// their matches to the budget of the validation that uses it. The Validator keeps the compiled schemas it has made
// and compiles another when all are in use.
type Validator struct {
	name     string
	doc      any // the schema as compiled, to read errorMessage and keyword values
	warnings []string
	budget   time.Duration
	build    func() (*compiled, error)

	mu   sync.Mutex // guards free
	free []*compiled
}

// compiled is one compilation of the schema, used by one validation at a time.
type compiled struct {
	schema   *jsonschema.Schema
	compiler *jsonschema.Compiler
	subs     map[string]*jsonschema.Schema // subschemas by location, for validating coerced values
	budget   budgetRef
}

// schemaURL is the location the schema is compiled at. It is not loaded from anywhere.
const schemaURL = "urn:altinn:app-lib-go:schemavalidation:schema"

// PatternBudget is the time one validation may spend matching values against "pattern" and "patternProperties",
// unless WithPatternBudget gives another.
const PatternBudget = 500 * time.Millisecond

// WithPatternBudget sets the time one validation may spend matching patterns. Zero or less means
// PatternBudget.
func WithPatternBudget(d time.Duration) Option { return func(c *config) { c.budget = d } }

// Compile parses and compiles the JSON Schema of one data type. name is the file name, used in errors.
//
// It accepts what Altinn Studio writes and the app backend reads: a UTF-8 BOM, // and /* */ comments and
// trailing commas. Drafts 2020-12, 2019-09, 07, 06 and 04 are supported; a schema without $schema, or with the
// unversioned http://json-schema.org/schema#, is read as draft-07, the Ajv class the frontend picks for it.
// Nothing is loaded over the network or from files: a $ref to another document or an unknown $schema is an error.
func Compile(name string, schema []byte, opts ...Option) (*Validator, error) {
	var cfg config
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.budget <= 0 {
		cfg.budget = PatternBudget
	}
	v := &Validator{name: name, budget: cfg.budget}
	var (
		mu     sync.Mutex
		frozen bool // set when Compile returns: the list is read without a lock afterwards
	)
	warn := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		if frozen {
			return
		}
		for _, w := range v.warnings {
			if w == s {
				return
			}
		}
		v.warnings = append(v.warnings, s)
	}
	c, root, err := compile(name, schema, cfg, warn)
	mu.Lock()
	frozen = true
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	v.doc = root
	v.free = []*compiled{c}
	schema = bytes.Clone(schema)
	v.build = func() (*compiled, error) {
		c, _, err := compile(name, schema, cfg, func(string) {})
		return c, err
	}
	return v, nil
}

// compile parses the schema and compiles it once. warn gets what cannot be enforced.
func compile(name string, schema []byte, cfg config, warn func(string)) (*compiled, map[string]any, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(stripJSONC(bytes.TrimPrefix(schema, []byte("\xef\xbb\xbf")))))
	if err != nil {
		return nil, nil, fmt.Errorf("schema %s: invalid JSON: %w", name, err)
	}
	root, ok := doc.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("schema %s: the root must be a JSON object", name)
	}
	if tooDeep(root, 0) {
		return nil, nil, fmt.Errorf("schema %s: nested deeper than %d levels", name, maxSchemaDepth)
	}
	draft07 := false
	switch s, _ := root["$schema"].(string); {
	case s == "":
		draft07 = true
	case isUnversioned(s):
		root["$schema"] = "http://json-schema.org/draft-07/schema#"
		draft07 = true
	default:
		draft07 = strings.Contains(s, "/draft-0")
	}
	if draft07 {
		// Ajv applies keywords next to $ref in every draft; draft-07 ignores them.
		refSiblingsToAllOf(root)
	}
	frag, err := rootFragment(root, cfg.classRef)
	if err != nil {
		return nil, nil, fmt.Errorf("schema %s: %w", name, err)
	}

	out := &compiled{subs: map[string]*jsonschema.Schema{}}
	eng := &engine{budget: &out.budget, compileEngine: newBudgetedEngine(func(pattern string, err error) {
		warn(fmt.Sprintf("pattern %q is not checked: %v", pattern, err))
	}, &out.budget)}
	eng.compiling.Store(true)

	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft7)
	c.UseLoader(noLoader{})
	c.UseRegexpEngine(eng.compile)
	c.AssertFormat()
	c.AssertVocabs()
	c.RegisterVocabulary(vocabulary(warn))
	for _, f := range formatList {
		c.RegisterFormat(f)
	}
	if err := c.AddResource(schemaURL, root); err != nil {
		return nil, nil, fmt.Errorf("schema %s: %w", name, err)
	}
	sch, err := c.Compile(schemaURL + "#" + frag)
	eng.compiling.Store(false)
	if err != nil {
		return nil, nil, fmt.Errorf("schema %s: %w", name, err)
	}
	out.schema, out.compiler = sch, c
	return out, root, nil
}

// Warnings lists what Compile could not enforce (patterns not checked, unknown formats, ...), for the caller to
// log at startup.
func (v *Validator) Warnings() []string { return append([]string(nil), v.warnings...) }

// Validate is ValidateContext without a context, and without the report of values not matched against their
// pattern.
func (v *Validator) Validate(doc *formdata.Document, language string) []validation.Issue {
	issues, _ := v.ValidateContext(context.Background(), doc, language)
	return issues
}

// ValidateContext returns the schema issues of doc, in document order. language selects the Description: "nb",
// "nn" or "en"; any other language gets nb, the default of the app frontend. Issues have severity error, Field
// set, and DataElementID and Source empty for the caller to fill in. A nil document has no issues.
//
// Matching patterns stops when the pattern budget is spent or ctx is done. The values left are not matched and get
// no pattern issue; the issues are returned with an error that says how many values were left and wraps
// ErrPatternBudget or the cause of ctx, for the caller to log. Every other keyword is still checked.
func (v *Validator) ValidateContext(ctx context.Context, doc *formdata.Document, language string) ([]validation.Issue, error) {
	if v == nil || v.build == nil || doc == nil {
		return nil, nil
	}
	inst, order, err := decodeOrdered(doc.Bytes())
	if err != nil {
		return nil, nil // Bytes is always valid JSON
	}
	c, err := v.get()
	if err != nil {
		return nil, err
	}
	defer v.put(c)
	b := &budget{ctx: ctx, deadline: time.Now().Add(v.budget)}
	c.budget.b = b
	defer func() { c.budget.b = nil }()

	var issues []validation.Issue
	verr := c.schema.Validate(inst)
	var ve *jsonschema.ValidationError
	if errors.As(verr, &ve) {
		issues = v.issues(c, ve, inst, order, language)
	}
	if b.skipped > 0 {
		return issues, fmt.Errorf("schema %s: %d values not checked against their pattern: %w", v.name, b.skipped, b.cause)
	}
	return issues, nil
}

// ErrPatternBudget is the cause of the error of ValidateContext when the time for matching patterns ran out.
var ErrPatternBudget = errors.New("pattern time budget spent")

func (v *Validator) get() (*compiled, error) {
	v.mu.Lock()
	if n := len(v.free); n > 0 {
		c := v.free[n-1]
		v.free = v.free[:n-1]
		v.mu.Unlock()
		return c, nil
	}
	v.mu.Unlock()
	return v.build()
}

func (v *Validator) put(c *compiled) {
	v.mu.Lock()
	v.free = append(v.free, c)
	v.mu.Unlock()
}

// engine is the regexp engine given to jsonschema. While Compile runs, it is the engine of regex.go, which warns
// about a pattern it cannot compile and matches every value with it. Afterwards jsonschema calls it for format
// "regex" on a value, where a pattern that cannot be compiled is invalid, as with new RegExp in the frontend.
type engine struct {
	compiling     atomic.Bool
	compileEngine jsonschema.RegexpEngine
	budget        *budgetRef
}

func (e *engine) compile(s string) (jsonschema.Regexp, error) {
	if e.compiling.Load() {
		return e.compileEngine(s)
	}
	ok := !zAnchor(s)
	re, _ := newBudgetedEngine(func(string, error) { ok = false }, e.budget)(s)
	if !ok {
		return nil, errors.New("invalid regular expression")
	}
	return re, nil
}

type noLoader struct{}

func (noLoader) Load(u string) (any, error) {
	return nil, fmt.Errorf("%s is outside the schema file; only references inside the file are supported", u)
}

func isUnversioned(s string) bool {
	s = strings.TrimSuffix(s, "#")
	return s == "http://json-schema.org/schema" || s == "https://json-schema.org/schema"
}

// maxSchemaDepth is the deepest JSON nesting of a schema, the limit formdata.ParseSchema has too.
const maxSchemaDepth = 256

func tooDeep(v any, depth int) bool {
	if depth > maxSchemaDepth {
		return true
	}
	switch v := v.(type) {
	case map[string]any:
		for _, c := range v {
			if tooDeep(c, depth+1) {
				return true
			}
		}
	case []any:
		for _, c := range v {
			if tooDeep(c, depth+1) {
				return true
			}
		}
	}
	return false
}

// refSiblingsToAllOf moves a $ref that has other keywords next to it into allOf, so that a draft-07 schema is
// validated as Ajv does. Values that are data, not schemas, are left alone.
func refSiblingsToAllOf(v any) {
	switch v := v.(type) {
	case map[string]any:
		if ref, ok := v["$ref"]; ok && len(v) > 1 {
			delete(v, "$ref")
			all, _ := v["allOf"].([]any)
			v["allOf"] = append([]any{map[string]any{"$ref": ref}}, all...)
		}
		for k, c := range v {
			switch k {
			case "enum", "const", "default", "examples", "info":
				continue
			}
			refSiblingsToAllOf(c)
		}
	case []any:
		for _, c := range v {
			refSiblingsToAllOf(c)
		}
	}
}

// rootFragment finds where the frontend starts validating (getRootElementPath in the app frontend's
// src/utils/schemaUtils.ts): info.rootNode, a JSON Pointer fragment such as "#/definitions/Skjema" (a plain
// name is read as a root property, as formdata.ParseSchema reads it); for SERES schemas the $ref of the root
// property named by info.meldingsnavn; the definition named by the classRef; else the root.
func rootFragment(root map[string]any, classRef string) (string, error) {
	info, _ := root["info"].(map[string]any)
	if rn, _ := info["rootNode"].(string); rn != "" {
		if strings.HasPrefix(rn, "#") {
			return rn[1:], nil
		}
		return "/properties/" + escapeToken(rn), nil
	}
	if m, _ := info["meldingsnavn"].(string); m != "" {
		if props, ok := root["properties"].(map[string]any); ok {
			p, _ := props[m].(map[string]any)
			ref, _ := p["$ref"].(string)
			if ref == "" {
				return "", nil
			}
			if !strings.HasPrefix(ref, "#") {
				return "", fmt.Errorf("info.meldingsnavn: $ref %q is not inside the file", ref)
			}
			return ref[1:], nil
		}
	}
	if name := strings.TrimPrefix(classRef, "Altinn.App.Models."); name != "" {
		for _, defs := range []string{"$defs", "definitions"} {
			if m, ok := root[defs].(map[string]any); ok {
				if _, ok := m[name]; ok {
					return "/" + defs + "/" + escapeToken(name), nil
				}
			}
		}
	}
	return "", nil
}

func escapeToken(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
	return url.PathEscape(s)
}

// stripJSONC removes // and /* */ comments and commas before } or ], outside strings. Valid JSON is returned
// unchanged.
func stripJSONC(b []byte) []byte {
	if !bytes.Contains(b, []byte("/")) && !bytes.Contains(b, []byte(",")) {
		return b
	}
	out := make([]byte, 0, len(b))
	inString := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case inString:
			out = append(out, c)
			if c == '\\' && i+1 < len(b) {
				i++
				out = append(out, b[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
			if i < len(b) {
				out = append(out, '\n')
			}
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			end := bytes.Index(b[i+2:], []byte("*/"))
			if end < 0 {
				return append(out, b[i:]...) // unterminated: left for the JSON parser to reject
			}
			i += end + 3
			out = append(out, ' ')
		case c == ']' || c == '}':
			j := len(out) - 1
			for j >= 0 && (out[j] == ' ' || out[j] == '\t' || out[j] == '\n' || out[j] == '\r') {
				j--
			}
			if j >= 0 && out[j] == ',' {
				out = append(out[:j], out[j+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// decodeOrdered decodes JSON with numbers as json.Number, as jsonschema wants it, and numbers every value in
// document order (depth first), keyed by locKey of its location.
func decodeOrdered(data []byte) (any, map[string]int, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	order := map[string]int{}
	var loc []string
	var value func() (any, error)
	value = func() (any, error) {
		order[locKey(loc)] = len(order)
		tok, err := d.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case json.Delim:
			if t == '{' {
				m := map[string]any{}
				for d.More() {
					kt, err := d.Token()
					if err != nil {
						return nil, err
					}
					k, _ := kt.(string)
					loc = append(loc, k)
					v, err := value()
					loc = loc[:len(loc)-1]
					if err != nil {
						return nil, err
					}
					m[k] = v
				}
				_, err := d.Token()
				return m, err
			}
			var a []any
			for i := 0; d.More(); i++ {
				loc = append(loc, fmt.Sprint(i))
				v, err := value()
				loc = loc[:len(loc)-1]
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err := d.Token()
			if a == nil {
				a = []any{}
			}
			return a, err
		default:
			return t, nil
		}
	}
	v, err := value()
	if err == nil {
		if _, err2 := d.Token(); err2 != io.EOF {
			err = errors.New("trailing data")
		}
	}
	return v, order, err
}

func locKey(loc []string) string { return strings.Join(loc, "\x00") }
