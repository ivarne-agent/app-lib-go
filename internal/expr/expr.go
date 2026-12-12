package expr

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// Expr is a parsed expression: a literal value, or a function with argument expressions. The zero Expr is the
// literal Undefined, which is what a property that is not set evaluates to.
type Expr struct {
	fn    string
	args  []Expr
	value Value
	call  bool
}

// SyntaxError is the error of Parse. Its message is the one the .NET ExpressionConverter gives.
type SyntaxError struct {
	Message string
}

func (e *SyntaxError) Error() string { return e.Message }

// Literal returns the expression that evaluates to v.
func Literal(v Value) Expr { return Expr{value: v} }

// Call returns the expression that calls the function with the arguments. The name is not checked here; an
// unknown function fails when it is evaluated, as in .NET.
func Call(function string, args ...Expr) Expr {
	if args == nil {
		args = []Expr{}
	}
	return Expr{fn: function, args: args, call: true}
}

// Parse reads an expression from JSON. An object anywhere in it, an empty array and an array that does not start
// with a string are errors (*SyntaxError); a function name that does not exist is not, until it is evaluated.
func Parse(data []byte) (Expr, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return Expr{}, &SyntaxError{Message: "Invalid JSON in expression: " + err.Error()}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Expr{}, &SyntaxError{Message: "Invalid JSON in expression: unexpected data after the value"}
	}
	return fromAny(raw, 0)
}

// maxDepth bounds the nesting of an expression, so that a hostile layout cannot exhaust the stack.
const maxDepth = 256

func fromAny(raw any, depth int) (Expr, error) {
	if depth > maxDepth {
		return Expr{}, &SyntaxError{Message: "Expression is nested too deeply"}
	}
	switch v := raw.(type) {
	case nil:
		return Literal(Null), nil
	case bool:
		return Literal(Bool(v)), nil
	case string:
		return Literal(String(v)), nil
	case json.Number:
		return Literal(Number(parseJSONNumber(string(v)))), nil
	case map[string]any:
		return Expr{}, &SyntaxError{Message: `Invalid type "object"`}
	case []any:
		if len(v) == 0 {
			return Expr{}, &SyntaxError{Message: "Missing function name in expression"}
		}
		name, ok := v[0].(string)
		if !ok {
			return Expr{}, &SyntaxError{Message: "Function name in expression should be string"}
		}
		args := make([]Expr, 0, len(v)-1)
		for _, item := range v[1:] {
			arg, err := fromAny(item, depth+1)
			if err != nil {
				return Expr{}, err
			}
			args = append(args, arg)
		}
		return Expr{fn: name, args: args, call: true}, nil
	}
	return Expr{}, &SyntaxError{Message: "Invalid JSON in expression"}
}

// IsLiteral reports whether the expression is a literal value and not a function call.
func (e Expr) IsLiteral() bool { return !e.call }

// IsLiteralString reports whether the expression is a literal string.
func (e Expr) IsLiteralString() bool { return !e.call && e.value.Kind() == KindString }

// Value is the value of a literal, and Undefined for a function call.
func (e Expr) Value() Value {
	if e.call {
		return Undefined
	}
	return e.value
}

// Function is the function name of a call, and "" for a literal.
func (e Expr) Function() string { return e.fn }

// Args are the argument expressions of a call. The slice must not be changed.
func (e Expr) Args() []Expr { return e.args }

// String is the expression as JSON, the form error messages quote.
func (e Expr) String() string {
	var b strings.Builder
	e.write(&b)
	return b.String()
}

func (e Expr) write(b *strings.Builder) {
	if !e.call {
		if e.value.Kind() == KindUndefined {
			b.WriteString("null")
			return
		}
		b.WriteString(e.value.JSON())
		return
	}
	b.WriteByte('[')
	b.WriteString(String(e.fn).JSON())
	for _, arg := range e.args {
		b.WriteByte(',')
		arg.write(b)
	}
	b.WriteByte(']')
}

// MarshalJSON implements json.Marshaler.
func (e Expr) MarshalJSON() ([]byte, error) { return []byte(e.String()), nil }

// UnmarshalJSON implements json.Unmarshaler.
func (e *Expr) UnmarshalJSON(data []byte) error {
	parsed, err := Parse(data)
	if err != nil {
		return err
	}
	*e = parsed
	return nil
}
