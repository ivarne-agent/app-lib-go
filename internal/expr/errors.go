package expr

import "strings"

// Error is an error in evaluating an expression: an argument of the wrong type or count, a value that cannot be
// converted, a function that does not exist, or an arithmetic overflow. Its message is the one the .NET backend
// gives. An error from a Source method is returned as it is, not as an *Error.
type Error struct {
	Message string
}

func (e *Error) Error() string { return e.Message }

func newError(msg string) *Error { return &Error{Message: msg} }

// typeError gives the message .NET writes when a function reports the arguments it got:
// Type error in expression: <msg> with args: ["<function>" <args as JSON, joined by ", ">].
func typeError(msg, function string, args []Value) *Error {
	var b strings.Builder
	b.WriteString("Type error in expression: ")
	b.WriteString(msg)
	b.WriteString(` with args: ["`)
	b.WriteString(function)
	b.WriteString(`" `)
	for i, arg := range args {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(arg.JSON())
	}
	b.WriteString("]")
	return &Error{Message: b.String()}
}
