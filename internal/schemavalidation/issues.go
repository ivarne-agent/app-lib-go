package schemavalidation

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/validation"
)

// issueText is what an error kind becomes, before the language and errorMessage are applied.
type issueText struct {
	code      string // the JSON Schema keyword
	textKey   string // the frontend's validation_errors.<textKey>, empty when the frontend has no text
	paramName string // the frontend's parameter name (Ajv's params.<paramName>)
	param     string
	english   string // Description when textKey is empty
}

// keywordRank orders issues on the same field: roughly the order jsonschema evaluates the keywords.
var keywordRank = []string{"type", "const", "enum", "format", "formatMinimum", "formatExclusiveMinimum",
	"formatMaximum", "formatExclusiveMaximum", "minLength", "maxLength", "pattern", "minimum", "exclusiveMinimum",
	"maximum", "exclusiveMaximum", "multipleOf", "totalDigits", "minItems", "maxItems", "uniqueItems"}

func rank(code string) int {
	if i := slices.Index(keywordRank, code); i >= 0 {
		return i
	}
	return len(keywordRank)
}

// leaf is the error of one keyword, at its location in the document, with the value it was found on (the
// coerced value, when the error comes from validating a value coerced as Ajv coerces it).
type leaf struct {
	err   *jsonschema.ValidationError
	loc   []string
	value any
}

// issues turns the error tree into issues, filtered as the frontend filters Ajv's errors.
func (v *Validator) issues(root *jsonschema.ValidationError, inst any, order map[string]int, language string) []validation.Issue {
	leaves := v.leaves(root, inst, nil, 0)

	formatAt := map[string]bool{}
	for _, l := range leaves {
		if _, ok := l.err.ErrorKind.(*kind.Format); ok {
			formatAt[locKey(l.loc)] = true
		}
	}

	type item struct {
		issue validation.Issue
		ord   int
		rank  int
		key   string
	}
	var items []item
	seen := map[string]bool{}
	for _, l := range leaves {
		if l.value == nil || l.value == "" {
			continue // the frontend skips error.data == null || error.data === ''
		}
		if _, ok := l.err.ErrorKind.(*formatLimitKind); ok && formatAt[locKey(l.loc)] {
			continue // the frontend skips a format limit when the value breaks the format itself
		}
		node := v.schemaNode(l.err.SchemaURL)
		m, keep := describe(l.err.ErrorKind, l.err.SchemaURL, node)
		if !keep {
			continue
		}
		is := validation.Issue{Severity: validation.SeverityError, Field: fieldPath(inst, l.loc), Code: m.code}
		if m.paramName != "" {
			is.CustomTextParameters = map[string]string{m.paramName: m.param}
		}
		switch em, _ := node["errorMessage"].(string); {
		case em != "":
			is.CustomTextKey, is.Description, is.CustomTextParameters = em, em, nil
		case m.textKey != "" && hasPlaceholder(m.textKey):
			is.Description, _ = frontendText(language, m.textKey, m.param)
		case m.textKey != "":
			is.CustomTextKey = "validation_errors." + m.textKey
			is.Description, _ = frontendText(language, m.textKey, "")
		default:
			is.Description = m.english
		}
		key := strings.Join([]string{is.Field, is.Code, is.CustomTextKey, is.Description, m.paramName, m.param}, "\x00")
		if seen[key] {
			continue
		}
		seen[key] = true
		items = append(items, item{is, order[locKey(l.loc)], rank(m.code), key})
	}
	if len(items) == 0 {
		return nil
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.ord != b.ord {
			return a.ord < b.ord
		}
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		return a.key < b.key
	})
	out := make([]validation.Issue, len(items))
	for i, it := range items {
		out[i] = it.issue
	}
	return out
}

// maxCoercions bounds nested coercion: a coerced value is a scalar, so one level is all a real schema needs.
const maxCoercions = 4

// leaves walks past the wrappers ($ref, allOf, groups, and anyOf and oneOf when no branch matched) to the errors
// of single keywords. inst is the value e was found on, at base in the document.
//
// A type error on a value Ajv would coerce (coerceTypes: true) is replaced by the errors of the coerced value
// against the same schema, none when it is valid. An anyOf or oneOf with a branch that is valid after coercion
// has no leaves, since Ajv finds that branch valid; a oneOf that several branches matched has none either, as
// the frontend drops oneOf errors.
func (v *Validator) leaves(e *jsonschema.ValidationError, inst any, base []string, depth int) []leaf {
	switch k := e.ErrorKind.(type) {
	case *kind.Schema, *kind.Group, *kind.Reference, *kind.AllOf:
		var out []leaf
		for _, c := range e.Causes {
			out = append(out, v.leaves(c, inst, base, depth)...)
		}
		return out
	case *kind.OneOf, *kind.AnyOf:
		if o, ok := k.(*kind.OneOf); ok && o.Subschemas != nil {
			return nil
		}
		var out []leaf
		for _, c := range e.Causes {
			l := v.leaves(c, inst, base, depth)
			if len(l) == 0 {
				return nil
			}
			out = append(out, l...)
		}
		return out
	case *kind.Type:
		value, _ := valueAt(inst, e.InstanceLocation)
		loc := slices.Concat(base, e.InstanceLocation)
		if depth < maxCoercions {
			if coerced, ok := ajvCoerce(value, typeNames(v.schemaNode(e.SchemaURL), k.Want)); ok {
				if sub := v.subschema(e.SchemaURL); sub != nil {
					err := sub.Validate(coerced)
					if err == nil {
						return nil
					}
					if ve, ok := err.(*jsonschema.ValidationError); ok {
						return v.leaves(ve, coerced, loc, depth+1)
					}
				}
			}
		}
		out := []leaf{{e, loc, value}}
		// Ajv (allErrors) goes on with the keywords that apply to every type; jsonschema stops at type.
		node := v.schemaNode(e.SchemaURL)
		if c, ok := node["const"]; ok && !jsonEqual(value, c) {
			out = append(out, leaf{&jsonschema.ValidationError{SchemaURL: e.SchemaURL, InstanceLocation: e.InstanceLocation,
				ErrorKind: &kind.Const{Got: value, Want: c}}, loc, value})
		}
		if en, ok := node["enum"].([]any); ok && !slices.ContainsFunc(en, func(x any) bool { return jsonEqual(value, x) }) {
			out = append(out, leaf{&jsonschema.ValidationError{SchemaURL: e.SchemaURL, InstanceLocation: e.InstanceLocation,
				ErrorKind: &kind.Enum{Got: value, Want: en}}, loc, value})
		}
		return out
	}
	value, _ := valueAt(inst, e.InstanceLocation)
	return []leaf{{e, slices.Concat(base, e.InstanceLocation), value}}
}

// subschema returns the compiled schema at a location jsonschema reported. The compiler has it already; the lock
// is there because a Compiler is not safe for concurrent use.
func (v *Validator) subschema(loc string) *jsonschema.Schema {
	v.mu.Lock()
	defer v.mu.Unlock()
	if s, ok := v.subs[loc]; ok {
		return s
	}
	s, err := v.compiler.Compile(loc)
	if err != nil {
		s = nil
	}
	v.subs[loc] = s
	return s
}

// typeNames is the schema's type in the order written, which is the order Ajv tries coercions in.
func typeNames(node map[string]any, fallback []string) []string {
	switch t := node["type"].(type) {
	case string:
		return []string{t}
	case []any:
		var names []string
		for _, n := range t {
			if s, ok := n.(string); ok {
				names = append(names, s)
			}
		}
		return names
	}
	return fallback
}

// describe maps an error kind to the issue's code, text and parameter. keep is false for what is not an issue
// here: required, additionalProperties and unevaluatedProperties, the {type: "null"} branch of a nillable
// oneOf/anyOf, and internal errors.
func describe(ek jsonschema.ErrorKind, schemaURL string, node map[string]any) (m issueText, keep bool) {
	limit := func(kw string, r *big.Rat) string { return numberText(node, kw, r) }
	switch k := ek.(type) {
	case *kind.Required, *kind.AdditionalProperties, *kind.RefCycle, *kind.InvalidJsonValue:
		return m, false
	case *kind.FalseSchema:
		if strings.HasSuffix(schemaURL, "/unevaluatedProperties") {
			return m, false
		}
		return issueText{code: "false", english: "No value is allowed here."}, true
	case *kind.Type:
		if len(k.Want) == 1 && k.Want[0] == "null" {
			return m, false
		}
		// Ajv's params.type is the schema's type; the frontend joins a list with ", "
		param := strings.Join(k.Want, ", ")
		switch t := node["type"].(type) {
		case string:
			param = t
		case []any:
			names := make([]string, len(t))
			for i, n := range t {
				names[i] = jsText(n, "")
			}
			param = strings.Join(names, ", ")
		}
		return issueText{code: "type", textKey: "pattern", paramName: "type", param: param}, true
	case *kind.Const:
		return issueText{code: "const", textKey: "enum", paramName: "allowedValue", param: jsText(k.Want, "null")}, true
	case *kind.Enum:
		vals := make([]string, len(k.Want))
		for i, w := range k.Want {
			vals[i] = jsText(w, "")
		}
		return issueText{code: "enum", textKey: "enum", paramName: "allowedValues", param: strings.Join(vals, ", ")}, true
	case *kind.Format:
		return issueText{code: "format", textKey: "pattern", paramName: "format", param: k.Want}, true
	case *kind.MinLength:
		return issueText{code: "minLength", textKey: "minLength", paramName: "limit", param: strconv.Itoa(k.Want)}, true
	case *kind.MaxLength:
		return issueText{code: "maxLength", textKey: "maxLength", paramName: "limit", param: strconv.Itoa(k.Want)}, true
	case *kind.Pattern:
		return issueText{code: "pattern", textKey: "pattern", paramName: "pattern", param: k.Want}, true
	case *kind.Minimum:
		return issueText{code: "minimum", textKey: "min", paramName: "limit", param: limit("minimum", k.Want)}, true
	case *kind.ExclusiveMinimum:
		return issueText{code: "exclusiveMinimum", textKey: "min", paramName: "limit", param: limit("exclusiveMinimum", k.Want)}, true
	case *kind.Maximum:
		return issueText{code: "maximum", textKey: "max", paramName: "limit", param: limit("maximum", k.Want)}, true
	case *kind.ExclusiveMaximum:
		return issueText{code: "exclusiveMaximum", textKey: "max", paramName: "limit", param: limit("exclusiveMaximum", k.Want)}, true
	case *kind.MultipleOf:
		p := limit("multipleOf", k.Want)
		return issueText{code: "multipleOf", paramName: "multipleOf", param: p,
			english: "The value must be a multiple of " + p + "."}, true
	case *kind.MinItems:
		return issueText{code: "minItems", textKey: "minItems", paramName: "limit", param: strconv.Itoa(k.Want)}, true
	case *kind.MaxItems:
		return issueText{code: "maxItems", textKey: "maxItems", paramName: "limit", param: strconv.Itoa(k.Want)}, true
	case *kind.UniqueItems:
		return issueText{code: "uniqueItems", english: fmt.Sprintf("Rows %d and %d are equal; the rows must be unique.",
			k.Duplicates[0]+1, k.Duplicates[1]+1)}, true
	case *kind.Not:
		return issueText{code: "not", english: "The value is not allowed."}, true
	case *kind.MinProperties:
		return issueText{code: "minProperties", paramName: "limit", param: strconv.Itoa(k.Want),
			english: fmt.Sprintf("At least %d properties are required.", k.Want)}, true
	case *kind.MaxProperties:
		return issueText{code: "maxProperties", paramName: "limit", param: strconv.Itoa(k.Want),
			english: fmt.Sprintf("At most %d properties are allowed.", k.Want)}, true
	case *kind.Dependency:
		return issueText{code: "dependencies", english: fmt.Sprintf("%s requires %s.", k.Prop, strings.Join(k.Missing, ", "))}, true
	case *kind.DependentRequired:
		return issueText{code: "dependentRequired", english: fmt.Sprintf("%s requires %s.", k.Prop, strings.Join(k.Missing, ", "))}, true
	case *kind.PropertyNames:
		return issueText{code: "propertyNames", english: fmt.Sprintf("The property name %q is not allowed.", k.Property)}, true
	case *kind.AdditionalItems:
		return issueText{code: "additionalItems", english: "There are more rows than allowed."}, true
	case *kind.Contains, *kind.MinContains, *kind.MaxContains:
		return issueText{code: ek.KeywordPath()[0], english: "The rows do not contain what is required."}, true
	case *totalDigitsKind:
		return issueText{code: "totalDigits", textKey: "pattern", paramName: "totalDigits", param: strconv.Itoa(k.Want)}, true
	case *formatLimitKind:
		key := "formatMinimum"
		if strings.Contains(k.Keyword, "Maximum") {
			key = "formatMaximum"
		}
		return issueText{code: k.Keyword, textKey: key, paramName: "limit", param: k.Limit}, true
	}
	code := "invalid"
	if p := ek.KeywordPath(); len(p) > 0 {
		code = p[0]
	}
	return issueText{code: code, english: "The value is not valid."}, true
}

// numberText is the keyword's number as written in the schema, or else the exact value.
func numberText(node map[string]any, kw string, r *big.Rat) string {
	if n, ok := node[kw].(json.Number); ok {
		return n.String()
	}
	if r == nil {
		return ""
	}
	if r.IsInt() {
		return r.Num().String()
	}
	if d, ok := formdata.DecimalFromFloat(func() float64 { f, _ := r.Float64(); return f }()); ok {
		return d.String()
	}
	return r.RatString()
}

// jsText renders a JSON value as JavaScript's String() and Array.join do for the frontend's {0}: strings as they
// are, numbers as written, null as null (or "" in a join). Objects and lists are written as JSON.
func jsText(v any, null string) string {
	switch v := v.(type) {
	case nil:
		return null
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// schemaNode returns the schema object at a location jsonschema reports, such as "urn:...#/$defs/Adresse".
func (v *Validator) schemaNode(loc string) map[string]any {
	_, frag, _ := strings.Cut(loc, "#")
	if f, err := url.PathUnescape(frag); err == nil {
		frag = f
	}
	cur := v.doc
	if frag != "" {
		for _, tok := range strings.Split(strings.TrimPrefix(frag, "/"), "/") {
			tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
			switch c := cur.(type) {
			case map[string]any:
				cur = c[tok]
			case []any:
				i, err := strconv.Atoi(tok)
				if err != nil || i < 0 || i >= len(c) {
					return nil
				}
				cur = c[i]
			default:
				return nil
			}
		}
	}
	m, _ := cur.(map[string]any)
	return m
}

// valueAt returns the instance value at a location.
func valueAt(inst any, loc []string) (any, bool) {
	cur := inst
	for _, tok := range loc {
		switch c := cur.(type) {
		case map[string]any:
			v, ok := c[tok]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(c) {
				return nil, false
			}
			cur = c[i]
		default:
			return nil, false
		}
	}
	return cur, true
}

// fieldPath is the dotted path of a location, with row indexes where the instance has a list ("varer[1].antall").
// A property name the dotted syntax cannot spell gives the JSON Pointer instead.
func fieldPath(inst any, loc []string) string {
	var p formdata.Path
	cur := inst
	for _, tok := range loc {
		switch c := cur.(type) {
		case []any:
			i, _ := strconv.Atoi(tok)
			p = p.Row(i)
			if i >= 0 && i < len(c) {
				cur = c[i]
			} else {
				cur = nil
			}
		case map[string]any:
			p = p.Child(tok)
			cur = c[tok]
		default:
			p = p.Child(tok)
			cur = nil
		}
	}
	if d, err := p.Dotted(); err == nil {
		return d
	}
	return p.Pointer()
}

// ajvCoerce coerces a scalar to the first of the types it can be coerced to, as Ajv does with coerceTypes: true
// (lib/compile/validate/dataType.ts, coerceData). null is not coerced: the frontend's null becomes 0, "" or
// false and then fails minimum, enum and the like, but a null is never an issue here.
func ajvCoerce(v any, types []string) (any, bool) {
	if v == nil {
		return nil, false
	}
	for _, t := range types {
		switch t {
		case "string":
			switch x := v.(type) {
			case json.Number:
				if f, err := strconv.ParseFloat(string(x), 64); err == nil {
					return jsNumberString(f), true
				}
			case bool:
				return strconv.FormatBool(x), true
			}
		case "number", "integer":
			var f float64
			switch x := v.(type) {
			case bool:
				if x {
					f = 1
				}
			case string:
				n, ok := jsNumber(x)
				if x == "" || !ok {
					continue
				}
				f = n
			default:
				continue
			}
			if t == "integer" && f != math.Trunc(f) {
				continue
			}
			return json.Number(jsNumberString(f)), true
		case "boolean":
			switch {
			case v == "false" || isNumber(v, 0):
				return false, true
			case v == "true" || isNumber(v, 1):
				return true, true
			}
		case "null":
			if v == "" || v == false || isNumber(v, 0) {
				return nil, true
			}
		}
	}
	return nil, false
}

func isNumber(v any, want float64) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	f, err := strconv.ParseFloat(string(n), 64)
	return err == nil && f == want
}

var (
	jsDecimal = regexp.MustCompile(`^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?$`)
	jsRadix   = regexp.MustCompile(`^0(?:[xX][0-9a-fA-F]+|[oO][0-7]+|[bB][01]+)$`)
)

// jsNumber is JavaScript's Number(s) for a string, without Infinity, which JSON cannot hold.
func jsNumber(s string) (float64, bool) {
	s = strings.TrimFunc(s, jsSpace)
	switch {
	case s == "":
		return 0, true
	case jsRadix.MatchString(s):
		base := map[byte]int{'x': 16, 'X': 16, 'o': 8, 'O': 8, 'b': 2, 'B': 2}[s[1]]
		n, ok := new(big.Int).SetString(s[2:], base)
		if !ok {
			return 0, false
		}
		f, _ := new(big.Float).SetInt(n).Float64()
		return f, !math.IsInf(f, 0)
	case jsDecimal.MatchString(s):
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	}
	return 0, false
}

// jsNumberString formats a number as JavaScript's String(n) does.
func jsNumberString(f float64) string {
	if f == 0 {
		return "0"
	}
	if a := math.Abs(f); a >= 1e-6 && a < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // 1e-07, 1.5e+21
	mant, exp, _ := strings.Cut(s, "e")
	sign := exp[:1]
	exp = strings.TrimLeft(exp[1:], "0")
	return mant + "e" + sign + exp
}

// jsonEqual compares two JSON values, numbers by value.
func jsonEqual(a, b any) bool {
	switch x := a.(type) {
	case json.Number:
		y, ok := b.(json.Number)
		if !ok {
			return false
		}
		rx, okx := new(big.Rat).SetString(string(x))
		ry, oky := new(big.Rat).SetString(string(y))
		return okx && oky && rx.Cmp(ry) == 0
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, xv := range x {
			if yv, ok := y[k]; !ok || !jsonEqual(xv, yv) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, jsonEqual)
	}
	return a == b
}
