package calculate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"altinn.studio/app-lib-go/internal/expr"
)

// Calculation is one item of "calculations": the base field, such as "rows.total", which stands for that field
// in every row, and the expression whose result is written into it.
type Calculation struct {
	Field      string
	Expression expr.Expr
}

// Config is a parsed <dataType>.calculation.json. It is immutable and safe for concurrent use.
type Config struct {
	calcs []Calculation
}

// Calculations are the calculations in file order. The slice must not be changed.
func (c *Config) Calculations() []Calculation { return c.calcs }

// Parse reads a calculation.json, {"calculations": [{"field": ..., "expression": ...}, ...]}, the v9 format, as
// CalculationConfig.Parse does: property names match without regard to case, the last of duplicate properties
// wins and unknown properties are ignored. data must be strict JSON (the app file loader removes comments and
// trailing commas).
//
// Errors, with the .NET message where .NET has its own: JSON that cannot be read; a root that is not an object;
// "calculations" missing, null, not a list, an object (the v8 format) or with a null item; an item that is not an
// object or has no "field" or "expression"; a field that is not a string, is blank or is not a valid field path;
// an expression that is null or cannot be parsed. The field path check is Go's own: .NET throws for a malformed
// path only when a calculation reaches it.
func Parse(data []byte) (*Config, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, errors.New("the calculation configuration is empty")
	}
	if !json.Valid(data) {
		return nil, errors.New("the calculation configuration is not valid JSON")
	}
	root, err := parseNode(data)
	if err != nil {
		return nil, err
	}
	switch root.kind {
	case kObject:
	case kNull:
		return nil, errors.New("The calculation configuration is null")
	default:
		return nil, fmt.Errorf("the calculation configuration is %s, not an object", strings.ToLower(root.valueKind()))
	}
	// HasCalculationsObject looks at the first property named so; deserialization takes the last.
	for _, m := range root.members {
		if strings.EqualFold(m.key, "calculations") {
			if m.val.kind == kObject {
				return nil, errors.New(`"calculations" is an object keyed by field, which is the v8 format. In v9 it is a list of ` +
					`{ "field", "expression" } items. Run studioctl app upgrade v9 to convert the file.`)
			}
			break
		}
	}
	list, ok := property(root, "calculations")
	if !ok {
		return nil, errors.New("JSON deserialization for type 'CalculationConfig' was missing required properties including: 'calculations'.")
	}
	if list.kind != kArray {
		return nil, errors.New(`"calculations" must be an array`)
	}
	cfg := &Config{calcs: make([]Calculation, 0, len(list.items))}
	for i, item := range list.items {
		c, err := parseItem(item)
		if err != nil {
			return nil, fmt.Errorf("calculations[%d]: %w", i, err)
		}
		cfg.calcs = append(cfg.calcs, c)
	}
	return cfg, nil
}

func parseItem(item node) (Calculation, error) {
	switch item.kind {
	case kObject:
	case kNull:
		return Calculation{}, errors.New(`"calculations" must not contain null`)
	default:
		return Calculation{}, fmt.Errorf("a calculation must be an object, not %s", strings.ToLower(item.valueKind()))
	}
	field, hasField := property(item, "field")
	expression, hasExpr := property(item, "expression")
	var missing []string
	if !hasField {
		missing = append(missing, "'field'")
	}
	if !hasExpr {
		missing = append(missing, "'expression'")
	}
	if len(missing) > 0 {
		return Calculation{}, fmt.Errorf("JSON deserialization for type 'CalculationItem' was missing required properties including: %s.",
			strings.Join(missing, ", "))
	}
	switch field.kind {
	case kString:
		if strings.TrimSpace(field.s) == "" {
			return Calculation{}, errors.New(`"field" must be a non-empty string`)
		}
	case kNull:
		return Calculation{}, errors.New(`"field" must be a non-empty string`)
	default:
		return Calculation{}, fmt.Errorf(`"field" must be a string, not %s`, strings.ToLower(field.valueKind()))
	}
	if err := checkField(field.s); err != nil {
		return Calculation{}, err
	}
	var raw strings.Builder
	expression.encode(&raw)
	e, err := expr.Parse([]byte(raw.String()))
	if err != nil {
		return Calculation{}, fmt.Errorf("the expression of %s: %w", field.s, err)
	}
	if e.IsLiteral() && e.Value().Kind() == expr.KindNull {
		return Calculation{}, errors.New(`"expression" must not be null`)
	}
	return Calculation{Field: field.s, Expression: e}, nil
}

// property is the last property of an object whose name matches without regard to case, as System.Text.Json with
// PropertyNameCaseInsensitive reads it.
func property(obj node, name string) (node, bool) {
	var out node
	found := false
	for _, m := range obj.members {
		if strings.EqualFold(m.key, name) {
			out, found = m.val, true
		}
	}
	return out, found
}

// checkField checks a field path the way the data model wrapper reads it: names separated by dots, each with an
// optional row index, [n], or empty brackets, [], for every row.
func checkField(field string) error {
	for _, part := range strings.Split(field, ".") {
		name := part
		if open := strings.IndexByte(part, '['); open >= 0 {
			name = part[:open]
			index := part[open:]
			if len(index) < 2 || index[len(index)-1] != ']' {
				return fmt.Errorf("invalid field %q: %q is not a name with an optional [index]", field, part)
			}
			for _, c := range index[1 : len(index)-1] {
				if c < '0' || c > '9' {
					return fmt.Errorf("invalid field %q: %q is not a name with an optional [index]", field, part)
				}
			}
		}
		if name == "" || strings.ContainsAny(name, " \t\r\n[]") {
			return fmt.Errorf("invalid field %q: %q is not a name with an optional [index]", field, part)
		}
	}
	return nil
}
