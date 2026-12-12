package schemavalidation_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/schemavalidation"
)

// knownDifferences lists unexplained differences between the Go package and the frontend (Ajv), keyed
// fixture/case/field/keyword/side with side go-only, oracle-only, param or errorMessageKey. Each value says why.
var knownDifferences = map[string]string{}

type oracleCase struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type oracleEntry struct {
	Field           string `json:"field"`
	Keyword         string `json:"keyword"`
	Param           any    `json:"param"`
	ErrorMessageKey any    `json:"errorMessageKey"`
}

type oracleResult struct {
	Frontend []oracleEntry `json:"frontend"`
}

type pair struct{ field, keyword string }

type pairInfo struct {
	param    string
	hasParam bool
	emk      string
	hasEMK   bool
}

// ruleTotals counts pairs explained per rule.
type ruleTotals map[string]int

// jsonValue holds a case's data decoded with numbers kept as written.
func decodeData(t *testing.T, raw []byte) any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	return v
}

var segRe = regexp.MustCompile(`([^.\[\]]+)|\[(\d+)\]`)

// resolve walks a dotted indexed path (a.b[1].c) in decoded data.
func resolve(data any, field string) (any, bool) {
	cur := data
	if field == "" {
		return cur, true
	}
	for _, m := range segRe.FindAllStringSubmatch(field, -1) {
		if m[2] != "" {
			i, _ := strconv.Atoi(m[2])
			a, ok := cur.([]any)
			if !ok || i >= len(a) {
				return nil, false
			}
			cur = a[i]
			continue
		}
		o, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = o[m[1]]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

// unescapePointer undoes the JSON Pointer escaping the frontend leaves in field names.
func unescapePointer(s string) string {
	return strings.NewReplacer("~1", "/", "~0", "~").Replace(s)
}

func paramString(p any) (string, bool) {
	switch x := p.(type) {
	case nil:
		return "", false
	case string:
		return x, true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	default:
		b, _ := json.Marshal(x)
		return string(b), true
	}
}

func sameParam(a, b string) bool {
	if a == b {
		return true
	}
	ra, ok1 := new(big.Rat).SetString(a)
	rb, ok2 := new(big.Rat).SetString(b)
	return ok1 && ok2 && ra.Cmp(rb) == 0
}

// ruleNonObjectRoot: formdata rejects a document whose root is not an object, so there is nothing to validate in
// Go; the frontend reports a root type error.
func ruleNonObjectRoot(data any) bool {
	_, isObj := data.(map[string]any)
	return !isObj
}

// ruleNullCoerced: Ajv coerces null to 0, "" or false for a non-nullable type and then reports on it; Go never
// reports an issue on a null value.
func ruleNullCoerced(data any, p pair, _ pairInfo) bool {
	v, ok := resolve(data, p.field)
	return ok && v == nil
}

// ruleAdditionalProperties: the frontend keeps additionalProperties errors; Go leaves them to formdata.CheckShape.
func ruleAdditionalProperties(p pair) bool {
	return p.keyword == "additionalProperties" || p.keyword == "unevaluatedProperties"
}

// ruleAnyOfWrapper: the frontend keeps the anyOf wrapper error; Go reports the leaves only.
func ruleAnyOfWrapper(p pair) bool { return p.keyword == "anyOf" }

// ruleTotalDigits: Go enforces Designer's totalDigits, Ajv ignores it.
func ruleTotalDigits(p pair) bool { return p.keyword == "totalDigits" }

// ruleMultipleOfFloat: Ajv divides in floating point and reports false multipleOf errors; Go is exact. Applies
// when the value is an exact multiple of the oracle's parameter.
func ruleMultipleOfFloat(data any, p pair, info pairInfo) bool {
	if p.keyword != "multipleOf" || !info.hasParam {
		return false
	}
	v, ok := resolve(data, p.field)
	if !ok {
		return false
	}
	var txt string
	switch x := v.(type) {
	case json.Number:
		txt = x.String()
	case string:
		txt = x
	default:
		return false
	}
	val, ok1 := new(big.Rat).SetString(txt)
	mul, ok2 := new(big.Rat).SetString(info.param)
	if !ok1 || !ok2 || mul.Sign() == 0 {
		return false
	}
	return new(big.Rat).Quo(val, mul).IsInt()
}

// ruleRegexEngine: in handmade-ecma-patterns, \p{L} is a literal in JS without the u flag and a Unicode class
// in Go, and . matches U+2028/U+2029 in Go but not in JS. Scoped to patterns containing \p{ or values containing
// those separators.
func ruleRegexEngine(fixture string, data any, p pair, info pairInfo) bool {
	if fixture != "handmade-ecma-patterns" || p.keyword != "pattern" {
		return false
	}
	if strings.Contains(info.param, `\p{`) {
		return true
	}
	v, _ := resolve(data, p.field)
	s, _ := v.(string)
	return strings.ContainsAny(s, "  ")
}

func fixtureNames(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("testdata/*.cases.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases files: %v", err)
	}
	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".cases.json"))
	}
	sort.Strings(names)
	return names
}

func formatSet(m map[pair]pairInfo) string {
	var ks []string
	for p, i := range m {
		s := p.field + "|" + p.keyword
		if i.hasParam {
			s += "|" + i.param
		}
		ks = append(ks, s)
	}
	sort.Strings(ks)
	return "[" + strings.Join(ks, "; ") + "]"
}

func TestAgainstAjvOracle(t *testing.T) {
	var (
		fixtures, cases, compared, identical int
		rules                                = ruleTotals{}
		usedKnown                            = map[string]bool{}
	)
	for _, name := range fixtureNames(t) {
		fixtures++
		schema, err := os.ReadFile("testdata/" + name + ".schema.json")
		if err != nil {
			t.Fatal(err)
		}
		v, err := schemavalidation.Compile(name+".schema.json", schema)
		if err != nil {
			t.Errorf("%s: Compile: %v", name, err)
			continue
		}
		for _, w := range v.Warnings() {
			t.Logf("%s: warning: %s", name, w)
		}
		var cs []oracleCase
		readJSON(t, "testdata/"+name+".cases.json", &cs)
		var oracle map[string]oracleResult
		readJSON(t, "testdata/"+name+".ajv.json", &oracle)

		for _, c := range cs {
			cases++
			t.Run(name+"/"+c.Name, func(t *testing.T) {
				res, ok := oracle[c.Name]
				if !ok {
					t.Fatalf("no oracle result for case")
				}
				data := decodeData(t, c.Data)
				doc, err := formdata.ParseDocument(c.Data)
				if err != nil {
					if ruleNonObjectRoot(data) {
						// Go never sees the document; the frontend's one root type error is what that rule explains.
						for range res.Frontend {
							rules["non-object-root"]++
							compared++
						}
						return
					}
					t.Fatalf("ParseDocument: %v", err)
				}

				goSet := map[pair]pairInfo{}
				for _, is := range v.Validate(doc, "en") {
					info := pairInfo{}
					for _, val := range is.CustomTextParameters {
						info.param, info.hasParam = val, true
					}
					p := pair{is.Field, is.Code}
					if _, dup := goSet[p]; !dup {
						goSet[p] = info
					}
				}
				orSet := map[pair]pairInfo{}
				for _, e := range res.Frontend {
					info := pairInfo{}
					info.param, info.hasParam = paramString(e.Param)
					if s, ok := e.ErrorMessageKey.(string); ok {
						info.emk, info.hasEMK = s, true
					}
					p := pair{unescapePointer(e.Field), e.Keyword}
					if _, dup := orSet[p]; !dup {
						orSet[p] = info
					}
				}

				var unexplained []string
				report := func(p pair, side string) {
					key := strings.Join([]string{name, c.Name, p.field, p.keyword, side}, "/")
					if _, ok := knownDifferences[key]; ok {
						usedKnown[key] = true
						return
					}
					unexplained = append(unexplained, key)
				}
				explain := func(rule string) { rules[rule]++; compared++ }

				all := map[pair]bool{}
				for p := range goSet {
					all[p] = true
				}
				for p := range orSet {
					all[p] = true
				}
				var ps []pair
				for p := range all {
					ps = append(ps, p)
				}
				sort.Slice(ps, func(i, j int) bool {
					if ps[i].field != ps[j].field {
						return ps[i].field < ps[j].field
					}
					return ps[i].keyword < ps[j].keyword
				})
				for _, p := range ps {
					g, inGo := goSet[p]
					o, inOr := orSet[p]
					info := o
					if !inOr {
						info = g
					}
					switch {
					case inGo && inOr:
						if ruleRegexEngine(name, data, p, info) {
							explain("regex-engine")
							continue
						}
						compared++
						bad := false
						if g.hasParam && o.hasParam && !sameParam(g.param, o.param) {
							report(p, "param")
							bad = true
						}
						if o.hasEMK && g.emk != "" && g.emk != o.emk {
							report(p, "errorMessageKey")
							bad = true
						}
						if !bad {
							identical++
						}
					case inOr:
						switch {
						case ruleRegexEngine(name, data, p, info):
							explain("regex-engine")
						case ruleNullCoerced(data, p, info):
							explain("null-coerced")
						case ruleAdditionalProperties(p):
							explain("additionalProperties")
						case ruleAnyOfWrapper(p):
							explain("anyOf-wrapper")
						case ruleMultipleOfFloat(data, p, info):
							explain("multipleOf-float")
						default:
							compared++
							report(p, "oracle-only")
						}
					default:
						switch {
						case ruleRegexEngine(name, data, p, info):
							explain("regex-engine")
						case ruleTotalDigits(p):
							explain("totalDigits")
						default:
							compared++
							report(p, "go-only")
						}
					}
				}
				if len(unexplained) > 0 {
					t.Errorf("unexplained differences %v\nfixture %s case %s\ngo:     %s\noracle: %s\ndata: %s",
						unexplained, name, c.Name, formatSet(goSet), formatSet(orSet), c.Data)
				}
			})
		}
	}
	for k, why := range knownDifferences {
		if !usedKnown[k] {
			t.Errorf("knownDifferences entry no longer occurs: %s (%s)", k, why)
		}
		t.Logf("known difference %s: %s", k, why)
	}
	var names []string
	for r := range rules {
		names = append(names, r)
	}
	sort.Strings(names)
	var parts []string
	for _, r := range names {
		parts = append(parts, fmt.Sprintf("%s=%d", r, rules[r]))
	}
	t.Logf("fixtures=%d cases=%d compared pairs=%d identical=%d explained: %s",
		fixtures, cases, compared, identical, strings.Join(parts, " "))
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestOracleInvalidSchemas(t *testing.T) {
	files, err := filepath.Glob("testdata/invalid-*.schema.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no invalid schemas: %v", err)
	}
	for _, f := range files {
		base := filepath.Base(f)
		name := strings.TrimSuffix(base, ".schema.json")
		t.Run(name, func(t *testing.T) {
			var oracle struct {
				CompileError string `json:"compileError"`
			}
			readJSON(t, "testdata/"+name+".ajv.json", &oracle)
			if oracle.CompileError == "" {
				t.Fatalf("oracle has no compileError")
			}
			schema, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			v, err := schemavalidation.Compile(base, schema)
			if name == "invalid-bad-pattern" {
				if err != nil {
					t.Fatalf("Compile must not fail on a bad pattern: %v", err)
				}
				w := v.Warnings()
				if len(w) == 0 || !strings.Contains(strings.Join(w, "\n"), "unbalanced (") {
					t.Errorf("warnings should mention the pattern, got %q", w)
				}
				return
			}
			if err == nil {
				t.Fatalf("Compile must fail (Ajv: %s)", oracle.CompileError)
			}
			if !strings.Contains(err.Error(), base) {
				t.Errorf("error should contain %q: %v", base, err)
			}
		})
	}
}
