package expr

import (
	"fmt"
	"strconv"
)

// Evaluate runs an expression. positional are the values the argv function reads; nil means there are none.
//
// A function call first checks the arguments that must be literals (the data type of dataModel, the "else" of
// if, the operator of compare), then evaluates every argument, also for and, or and if, which do not
// short-circuit, and then runs the function. Evaluation errors are *Error; an error from a Source method is
// returned unchanged.
func Evaluate(e Expr, src Source, positional []Value) (Value, error) {
	ev := evaluator{src: src, positional: positional}
	return ev.eval(e, 0)
}

type evaluator struct {
	src        Source
	positional []Value
}

type function func(ev *evaluator, args []Value) (Value, error)

// functions are the functions of the .NET ExpressionFunction enum, by their case-sensitive name.
var functions map[string]function

func init() {
	functions = map[string]function{
		"dataModel":         (*evaluator).dataModel,
		"component":         (*evaluator).component,
		"countDataElements": (*evaluator).countDataElements,
		"instanceContext":   (*evaluator).instanceContext,
		"formatDate":        (*evaluator).formatDate,
		"if":                pure(ifFunc),
		"frontendSettings":  (*evaluator).frontendSettings,
		"concat":            pure(concat),
		"upperCase":         pure(upperCase),
		"lowerCase":         pure(lowerCase),
		"upperCaseFirst":    pure(upperCaseFirst),
		"lowerCaseFirst":    pure(lowerCaseFirst),
		"compare":           pure(compare),
		"contains":          pure(boolResult(contains)),
		"notContains":       pure(boolResult(not(contains))),
		"commaContains":     pure(boolResult(commaContains)),
		"endsWith":          pure(boolResult(endsWith)),
		"startsWith":        pure(boolResult(startsWith)),
		"equals":            pure(boolResult(equals)),
		"notEquals":         pure(boolResult(not(equals))),
		"greaterThanEq":     pure(boolResult(numberComparison(func(a, b float64) bool { return a >= b }))),
		"lessThan":          pure(boolResult(numberComparison(func(a, b float64) bool { return a < b }))),
		"lessThanEq":        pure(boolResult(numberComparison(func(a, b float64) bool { return a <= b }))),
		"greaterThan":       pure(boolResult(numberComparison(func(a, b float64) bool { return a > b }))),
		"stringLength":      pure(stringLength),
		"stringIndexOf":     pure(stringIndexOf),
		"stringReplace":     pure(stringReplace),
		"stringSlice":       pure(stringSlice),
		"round":             pure(round),
		"and":               pure(and),
		"or":                pure(or),
		"not":               pure(notFunc),
		"argv":              (*evaluator).argv,
		"gatewayAction":     (*evaluator).gatewayAction,
		"language":          (*evaluator).language,
		"text":              (*evaluator).text,
		"plus":              pure(plus),
		"minus":             pure(minus),
		"multiply":          pure(multiply),
		"divide":            pure(divide),
		"list":              pure(list),
		"object":            pure(object),
		"jmespath":          pure(jmespathFunc),
		"sum":               pure(sum),
		"average":           pure(average),
		"count":             pure(count),
	}
}

// pure adapts a function that reads nothing but its arguments.
func pure(f func(args []Value) (Value, error)) function {
	return func(_ *evaluator, args []Value) (Value, error) { return f(args) }
}

func boolResult(f func(args []Value) (bool, error)) func(args []Value) (Value, error) {
	return func(args []Value) (Value, error) {
		b, err := f(args)
		if err != nil {
			return Undefined, err
		}
		return Bool(b), nil
	}
}

func not(f func(args []Value) (bool, error)) func(args []Value) (bool, error) {
	return func(args []Value) (bool, error) {
		b, err := f(args)
		return !b, err
	}
}

func (ev *evaluator) eval(e Expr, depth int) (Value, error) {
	if e.IsLiteral() {
		return e.Value(), nil
	}
	if depth > maxDepth {
		return Undefined, newError("Expression is nested too deeply")
	}
	if err := validateLiteralArgs(e); err != nil {
		return Undefined, err
	}
	args := make([]Value, len(e.Args()))
	for i, arg := range e.Args() {
		v, err := ev.eval(arg, depth+1)
		if err != nil {
			return Undefined, err
		}
		args[i] = v
	}
	f, ok := functions[e.Function()]
	if !ok {
		return Undefined, newError(fmt.Sprintf("Function %s not implemented in backend %s", String(e.Function()).JSON(), e))
	}
	return f(ev, args)
}

// validateLiteralArgs checks the arguments that must be literal values and not function calls, before any
// argument is evaluated.
func validateLiteralArgs(e Expr) error {
	args := e.Args()
	switch e.Function() {
	case "dataModel":
		if len(args) == 2 && !args[1].IsLiteral() {
			return newError("The data type must be a string (expressions cannot be used here)")
		}
	case "if":
		if len(args) == 4 && !args[2].IsLiteral() {
			return newError(`Expected third argument to be "else"`)
		}
	case "compare":
		if (len(args) == 3 && !args[1].IsLiteral()) || (len(args) == 4 && !args[2].IsLiteral()) {
			return newError("Invalid operator (it cannot be an expression or null)")
		}
		if len(args) == 4 && !args[1].IsLiteral() {
			return newError(`Second argument must be "not" when providing 4 arguments in total`)
		}
	}
	return nil
}

func (ev *evaluator) dataModel(args []Value) (Value, error) {
	if len(args) == 1 || len(args) == 2 {
		if field, ok := args[0].AsString(); ok {
			if len(args) == 1 || args[1].Kind() == KindNull {
				return ev.src.DataModel(field, "")
			}
			if dataType, ok := args[1].AsString(); ok {
				return ev.src.DataModel(field, dataType)
			}
		}
	}
	if len(args) == 1 && args[0].Kind() == KindNull {
		return Undefined, typeError("Cannot lookup dataModel null", "dataModel", args)
	}
	return Undefined, typeError("expected 1-2 argument(s)", "dataModel", args)
}

func (ev *evaluator) component(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, typeError("Expected 1 argument", "component", args)
	}
	id, ok := args[0].AsString()
	if !ok {
		return Undefined, typeError("Cannot lookup component "+args[0].JSON(), "component", args)
	}
	return ev.src.Component(id)
}

func (ev *evaluator) countDataElements(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, newError(fmt.Sprintf("Expected 1 argument(s), got %d", len(args)))
	}
	dataType, ok := args[0].AsString()
	if !ok {
		return Undefined, newError("Expected dataType argument to be a string")
	}
	return Number(float64(ev.src.CountDataElements(dataType))), nil
}

func (ev *evaluator) instanceContext(args []Value) (Value, error) {
	if len(args) == 1 {
		if key, ok := args[0].AsString(); ok {
			s, err := ev.src.InstanceContext(key)
			if err != nil {
				return Undefined, err
			}
			return String(s), nil
		}
	}
	return Undefined, typeError("Unknown Instance context property type", "instanceContext", args)
}

func (ev *evaluator) frontendSettings(args []Value) (Value, error) {
	if len(args) == 1 {
		if key, ok := args[0].AsString(); ok {
			if s, ok := ev.src.FrontendSetting(key); ok {
				return String(s), nil
			}
			return Null, nil
		}
		if args[0].Kind() == KindNull {
			return Undefined, typeError("Value cannot be null. (Parameter 'key')", "frontendSettings", args)
		}
	}
	return Undefined, typeError("Expected 1 argument", "frontendSettings", args)
}

func (ev *evaluator) text(args []Value) (Value, error) {
	if len(args) == 1 {
		if args[0].Kind() == KindNull {
			return Null, nil
		}
		if key, ok := args[0].AsString(); ok {
			s, err := ev.src.Text(key)
			if err != nil {
				return Undefined, err
			}
			return String(s), nil
		}
	}
	return Undefined, typeError(`Expression ["text"] expects a single string argument`, "text", args)
}

// gatewayAction ignores its arguments, as in .NET.
func (ev *evaluator) gatewayAction([]Value) (Value, error) {
	if action, ok := ev.src.GatewayAction(); ok {
		return String(action), nil
	}
	return Null, nil
}

// language ignores its arguments, as in .NET.
func (ev *evaluator) language([]Value) (Value, error) {
	return String(ev.src.Language()), nil
}

func (ev *evaluator) argv(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, newError(fmt.Sprintf("Expected 1 argument(s), got %d", len(args)))
	}
	n, ok, err := numericArg(args[0])
	if err != nil {
		return Undefined, err
	}
	if !ok {
		return Undefined, newError(fmt.Sprintf(`Expected number, got value "%s"`, args[0].JSON()))
	}
	if ev.positional == nil {
		return Undefined, newError("No positional arguments available")
	}
	index := toInt32(n)
	if index < 0 || int(index) >= len(ev.positional) {
		return Undefined, newError("Index " + strconv.Itoa(int(index)) + " out of range")
	}
	return ev.positional[index], nil
}

func ifFunc(args []Value) (Value, error) {
	if len(args) == 2 {
		cond, err := boolArg(args[0])
		if err != nil {
			return Undefined, err
		}
		if cond {
			return args[1], nil
		}
		return Null, nil
	}
	if len(args) > 2 {
		s, ok := args[2].AsString()
		if !ok || !isElse(s) {
			return Undefined, newError(`Expected third argument to be "else"`)
		}
	}
	if len(args) == 4 {
		cond, err := boolArg(args[0])
		if err != nil {
			return Undefined, err
		}
		if cond {
			return args[1], nil
		}
		return args[3], nil
	}
	return Undefined, newError("Expected either 2 arguments (if) or 4 (if + else), got " + strconv.Itoa(len(args)))
}

// isElse reports whether s is "else" in any ASCII casing.
func isElse(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := range 4 {
		if s[i]|0x20 != "else"[i] {
			return false
		}
	}
	return true
}

// boolArg converts an argument of and, or, not and if (.NET PrepareBooleanArg).
func boolArg(v Value) (bool, error) {
	b, ok := v.BoolLoose()
	if !ok {
		return false, newError("Expected boolean, got value " + v.JSON())
	}
	return b, nil
}

func and(args []Value) (Value, error) {
	if len(args) == 0 {
		return Undefined, newError("Expected 1+ argument(s), got 0")
	}
	all := true
	for _, arg := range args {
		b, err := boolArg(arg)
		if err != nil {
			return Undefined, err
		}
		all = all && b
	}
	return Bool(all), nil
}

func or(args []Value) (Value, error) {
	if len(args) == 0 {
		return Undefined, newError("Expected 1+ argument(s), got 0")
	}
	anyTrue := false
	for _, arg := range args {
		b, err := boolArg(arg)
		if err != nil {
			return Undefined, err
		}
		anyTrue = anyTrue || b
	}
	return Bool(anyTrue), nil
}

func notFunc(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, newError(fmt.Sprintf("Expected 1 argument(s), got %d", len(args)))
	}
	b, err := boolArg(args[0])
	if err != nil {
		return Undefined, err
	}
	return Bool(!b), nil
}

func equals(args []Value) (bool, error) {
	if len(args) != 2 {
		return false, newError(fmt.Sprintf("Expected 2 argument(s), got %d", len(args)))
	}
	return equalValues(args[0], args[1]), nil
}

// equalValues compares the texts of EqualsString, where the values that count as null equal each other.
func equalValues(a, b Value) bool {
	as, aok := a.EqualsString()
	bs, bok := b.EqualsString()
	return aok == bok && as == bs
}
