package validate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/validation"
)

// ExpressionRule is one resolved rule of a validation.json: when Condition is true for a field, the field gets an
// issue whose code and text key are the text of Message.
type ExpressionRule struct {
	Condition expr.Expr
	Message   expr.Expr
	Severity  validation.Severity
}

// FieldRules are the rules of one field of "validations", in file order. Field is the base field as written,
// such as "form.people.name", which stands for that field in every row.
type FieldRules struct {
	Field string
	Rules []ExpressionRule
}

// ExpressionConfig is a parsed <dataType>.validation.json. It is immutable and safe for concurrent use; build it
// once at startup with ParseExpressionConfig and run it with Validate for each data element of the type.
type ExpressionConfig struct {
	fields  []FieldRules
	skipped []string
}

// Fields are the fields with their rules, in file order. The slice must not be changed.
func (c *ExpressionConfig) Fields() []FieldRules { return c.fields }

// Skipped are the messages for definitions and rules that were left out because they cannot be resolved: a
// reference to a definition that does not exist (or comes later in the file, or was itself left out), a rule
// without message or condition, or a null. .NET logs these as errors and goes on; the caller should log them.
func (c *ExpressionConfig) Skipped() []string { return c.skipped }

// ParseExpressionConfig reads a validation.json: "definitions", an object of named rules that may refer to an
// earlier definition with "ref", and "validations", an object of base field to a list of rules, where a rule is
// the name of a definition or an object with "message", "condition", "severity" and "ref". The properties of a
// rule override those of the definition it refers to; the severity is "error" (the default), "warning", "info"
// or "success".
//
// data must be strict JSON (the app file loader removes comments and trailing commas). Empty data is an empty
// config. What .NET logs and skips is skipped and reported by Skipped; what makes .NET throw is an error: JSON
// that cannot be read, a root, definitions, validations or rule that has the wrong JSON type, an expression that
// cannot be parsed, and an unknown severity. .NET throws these on every validation run; the caller of this
// function can fail at startup instead.
func ParseExpressionConfig(data []byte) (*ExpressionConfig, error) {
	cfg := &ExpressionConfig{}
	if len(data) == 0 {
		return cfg, nil
	}
	root, err := objectMembers(data)
	if err != nil {
		return nil, fmt.Errorf("validation config: %w", err)
	}
	definitions := map[string]*rawRule{}
	if raw, ok := lastMember(root, "definitions"); ok {
		defs, err := objectMembers(raw)
		if err != nil {
			return nil, fmt.Errorf("validation config: definitions: %w", err)
		}
		for _, d := range defs {
			r, err := cfg.resolveDefinition(d, definitions)
			if err != nil {
				return nil, fmt.Errorf("validation config: definition %s: %w", d.name, err)
			}
			if r == nil {
				cfg.skip("Validation definition %s could not be resolved", d.name)
				continue
			}
			definitions[d.name] = r
		}
	}

	if raw, ok := lastMember(root, "validations"); ok {
		fields, err := objectMembers(raw)
		if err != nil {
			return nil, fmt.Errorf("validation config: validations: %w", err)
		}
		index := map[string]int{}
		for _, f := range fields {
			items, err := arrayItems(f.value)
			if err != nil {
				return nil, fmt.Errorf("validation config: validations of %s: %w", f.name, err)
			}
			for _, item := range items {
				i, ok := index[f.name]
				if !ok {
					i = len(cfg.fields)
					index[f.name] = i
					cfg.fields = append(cfg.fields, FieldRules{Field: f.name})
				}
				rule, err := cfg.resolveRule(f.name, item, definitions)
				if err != nil {
					return nil, fmt.Errorf("validation config: validation of %s: %w", f.name, err)
				}
				if rule == nil {
					cfg.skip("Validation for field %s could not be resolved", f.name)
					continue
				}
				cfg.fields[i].Rules = append(cfg.fields[i].Rules, *rule)
			}
		}
	}
	return cfg, nil
}

func (c *ExpressionConfig) skip(format string, args ...any) {
	c.skipped = append(c.skipped, fmt.Sprintf(format, args...))
}

// rawRule is a rule or definition as written; nil fields are not set.
type rawRule struct {
	message, condition *expr.Expr
	severity           *validation.Severity
	ref                *string
}

// override sets the fields that o has.
func (r *rawRule) override(o *rawRule) {
	if o.message != nil {
		r.message = o.message
	}
	if o.condition != nil {
		r.condition = o.condition
	}
	if o.severity != nil {
		r.severity = o.severity
	}
}

// copyFrom takes message, condition and severity of a definition, set or not.
func (r *rawRule) copyFrom(d *rawRule) {
	r.message, r.condition, r.severity = d.message, d.condition, d.severity
}

func (c *ExpressionConfig) resolveDefinition(d member, definitions map[string]*rawRule) (*rawRule, error) {
	raw, err := decodeRule(d.value)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		c.skip("Validation definition %s could not be parsed", d.name)
		return nil, nil
	}
	resolved := &rawRule{}
	if raw.ref != nil {
		ref, ok := definitions[*raw.ref]
		if !ok {
			c.skip("Could not resolve reference %s for validation %s", *raw.ref, d.name)
			return nil, nil
		}
		resolved.copyFrom(ref)
	}
	resolved.override(raw)
	if resolved.message == nil {
		c.skip("Validation %s is missing message", d.name)
		return nil, nil
	}
	if resolved.condition == nil {
		c.skip("Validation %s is missing condition", d.name)
		return nil, nil
	}
	return resolved, nil
}

func (c *ExpressionConfig) resolveRule(field string, item json.RawMessage, definitions map[string]*rawRule) (*ExpressionRule, error) {
	resolved := &rawRule{}
	if firstByte(item) == '"' {
		var name string
		if err := json.Unmarshal(item, &name); err != nil {
			return nil, err
		}
		ref, ok := definitions[name]
		if !ok {
			c.skip("Could not resolve reference %s for validation for field %s", name, field)
			return nil, nil
		}
		resolved.copyFrom(ref)
	} else {
		raw, err := decodeRule(item)
		if err != nil {
			return nil, err
		}
		if raw == nil {
			c.skip("Validation for field %s could not be parsed", field)
			return nil, nil
		}
		if raw.ref != nil {
			ref, ok := definitions[*raw.ref]
			if !ok {
				c.skip("Could not resolve reference %s for validation for field %s", *raw.ref, field)
				return nil, nil
			}
			resolved.copyFrom(ref)
		}
		resolved.override(raw)
	}
	if resolved.message == nil {
		c.skip("Validation for field %s is missing message", field)
		return nil, nil
	}
	if resolved.condition == nil {
		c.skip("Validation for field %s is missing condition", field)
		return nil, nil
	}
	rule := &ExpressionRule{Condition: *resolved.condition, Message: *resolved.message, Severity: validation.SeverityError}
	if resolved.severity != nil {
		rule.Severity = *resolved.severity
	}
	return rule, nil
}

// decodeRule reads a rule object as System.Text.Json reads RawExpressionValidation: null is nil, anything but an
// object is an error, property names are case-sensitive, unknown properties are ignored, the last of duplicate
// properties wins and a property that is null is not set.
func decodeRule(raw json.RawMessage) (*rawRule, error) {
	if isNull(raw) {
		return nil, nil
	}
	members, err := objectMembers(raw)
	if err != nil {
		return nil, err
	}
	r := &rawRule{}
	for _, m := range members {
		switch m.name {
		case "message", "condition":
			var target **expr.Expr
			if m.name == "message" {
				target = &r.message
			} else {
				target = &r.condition
			}
			*target = nil
			if isNull(m.value) {
				continue
			}
			e, err := expr.Parse(m.value)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", m.name, err)
			}
			*target = &e
		case "severity":
			r.severity = nil
			if isNull(m.value) {
				continue
			}
			var s string
			if firstByte(m.value) != '"' || json.Unmarshal(m.value, &s) != nil {
				return nil, fmt.Errorf("severity must be a string, not %s", m.value)
			}
			sev, ok := severities[s]
			if !ok {
				return nil, fmt.Errorf("unknown severity %q", s)
			}
			r.severity = &sev
		case "ref":
			r.ref = nil
			if isNull(m.value) {
				continue
			}
			var s string
			if firstByte(m.value) != '"' || json.Unmarshal(m.value, &s) != nil {
				return nil, fmt.Errorf("ref must be a string, not %s", m.value)
			}
			r.ref = &s
		}
	}
	return r, nil
}

// severities are the severity names of the frontend (.NET FrontendSeverityConverter).
var severities = map[string]validation.Severity{
	"error":   validation.SeverityError,
	"warning": validation.SeverityWarning,
	"info":    validation.SeverityInformational,
	"success": validation.SeveritySuccess,
}

// Validate runs the rules on the form data of one data element. Every base field is resolved to its indexed
// fields in the data (layout.State.ResolvedKeys); a field that a hidden component refers to, or that starts with
// such a field, is skipped, and so is a field whose value is null or missing. Condition and message are evaluated
// in a context without component, with the row indexes of the field, and with the field as argv 0. A condition
// that is true gives an issue with the field, the data element, the severity and the text of the message as code
// and text key; a condition that is not a boolean is an error, as is any evaluation error, and ends the run.
func (c *ExpressionConfig) Validate(state *layout.State, dataElementID string) ([]validation.Issue, error) {
	if len(c.fields) == 0 {
		return nil, nil
	}
	hidden, err := state.HiddenFieldsForRemoval(false)
	if err != nil {
		return nil, err
	}
	var issues []validation.Issue
	for _, fr := range c.fields {
		refs, err := state.ResolvedKeys(layout.DataReference{DataElementID: dataElementID, Field: fr.Field})
		if err != nil {
			return nil, err
		}
		for _, ref := range refs {
			if isHiddenField(hidden, ref) {
				continue
			}
			rows, err := rowIndices(ref.Field)
			if err != nil {
				return nil, err
			}
			ctx := state.NewContext(rows, dataElementID)
			value, err := state.ModelData(layout.Binding{Field: ref.Field}, ctx)
			if err != nil {
				return nil, err
			}
			if value.IsNull() {
				continue // the required validator reports empty fields
			}
			positional := []expr.Value{expr.String(ref.Field)}
			for _, rule := range fr.Rules {
				result, err := state.Evaluate(rule.Condition, ctx, positional)
				if err != nil {
					return nil, err
				}
				if result.Kind() != expr.KindBool {
					return nil, fmt.Errorf("Validation condition for DataReference { Field = %s, DataElementIdentifier = %s } did not evaluate to a boolean", ref.Field, ref.DataElementID)
				}
				if ok, _ := result.AsBool(); !ok {
					continue
				}
				message, err := state.Evaluate(rule.Message, ctx, positional)
				if err != nil {
					return nil, err
				}
				text, _ := message.Text()
				issues = append(issues, validation.Issue{
					Severity:      rule.Severity,
					DataElementID: ref.DataElementID,
					Field:         ref.Field,
					Code:          text,
					CustomTextKey: text,
				})
			}
		}
	}
	return issues, nil
}

// isHiddenField reports whether a field starts with a field that only hidden components refer to. The test is
// on the text, as in .NET, so a hidden "a.b" also hides "a.bc".
func isHiddenField(hidden []layout.DataReference, ref layout.DataReference) bool {
	for _, h := range hidden {
		if h.DataElementID == ref.DataElementID && strings.HasPrefix(ref.Field, h.Field) {
			return true
		}
	}
	return false
}

// rowIndices returns the row indexes written in a field, outermost first, nil when there are none (.NET
// ExpressionHelper.GetRowIndices).
func rowIndices(field string) ([]int, error) {
	var rows []int
	for i := 0; i < len(field); i++ {
		if field[i] != '[' {
			continue
		}
		end := strings.IndexByte(field[i+1:], ']')
		if end < 0 {
			return nil, fmt.Errorf("Unpaired [ character in field: %s", field)
		}
		n, err := strconv.Atoi(field[i+1 : i+1+end])
		if err != nil {
			return nil, fmt.Errorf("Invalid row index in field: %s at position %d", field, i+1)
		}
		rows = append(rows, n)
		i += 1 + end
	}
	return rows, nil
}

// member is a property of a JSON object, in file order.
type member struct {
	name  string
	value json.RawMessage
}

// objectMembers reads a JSON object into its properties, in file order, duplicates included.
func objectMembers(raw []byte) ([]member, error) {
	if firstByte(raw) != '{' {
		return nil, fmt.Errorf("expected an object, not %s", kindOf(raw))
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var out []member
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, _ := tok.(string)
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		out = append(out, member{name, v})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err == nil {
		return nil, errors.New("data after the object")
	}
	return out, nil
}

// lastMember returns the value of the last property with the name, as JsonElement.TryGetProperty does.
func lastMember(ms []member, name string) (json.RawMessage, bool) {
	for i := len(ms) - 1; i >= 0; i-- {
		if ms[i].name == name {
			return ms[i].value, true
		}
	}
	return nil, false
}

func arrayItems(raw json.RawMessage) ([]json.RawMessage, error) {
	if firstByte(raw) != '[' {
		return nil, fmt.Errorf("expected an array, not %s", kindOf(raw))
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func firstByte(raw []byte) byte {
	raw = bytes.TrimLeft(raw, " \t\r\n")
	if len(raw) == 0 {
		return 0
	}
	return raw[0]
}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

func kindOf(raw []byte) string {
	switch firstByte(raw) {
	case '{':
		return "an object"
	case '[':
		return "an array"
	case '"':
		return "a string"
	case 't', 'f':
		return "a boolean"
	case 'n':
		return "null"
	case 0:
		return "nothing"
	}
	return "a number"
}
