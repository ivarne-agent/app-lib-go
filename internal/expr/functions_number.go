package expr

import (
	"fmt"
	"math"
	"strings"
)

// numericArg converts a numeric argument (.NET PrepareNumericArg): a number, or a string that ParseNumber reads.
// ok is false for Null and Undefined. A boolean, object, array or other string is an error.
func numericArg(v Value) (n float64, ok bool, err error) {
	switch v.Kind() {
	case KindNumber:
		n, _ = v.AsNumber()
		return n, true, nil
	case KindString:
		s, _ := v.AsString()
		n, isNumber := ParseNumber(s)
		if !isNumber {
			hint := ""
			if strings.Contains(s, ",") {
				hint = " (a comma is not a decimal separator, use a period)"
			}
			return 0, false, newError(fmt.Sprintf(`Expected number, got value "%s"%s`, s, hint))
		}
		return n, true, nil
	case KindBool, KindObject, KindArray:
		return 0, false, newError("Expected number, got value " + v.JSON())
	}
	return 0, false, nil
}

// numericArgOrZero is numericArg with null as 0, as the arithmetic functions read their arguments.
func numericArgOrZero(v Value) (float64, error) {
	n, _, err := numericArg(v)
	return n, err
}

// numberComparison is greaterThan, lessThan and the like: false when an argument is null.
func numberComparison(cmp func(a, b float64) bool) func(args []Value) (bool, error) {
	return func(args []Value) (bool, error) {
		if len(args) != 2 {
			return false, newError("Invalid number of args")
		}
		a, aok, err := numericArg(args[0])
		if err != nil {
			return false, err
		}
		b, bok, err := numericArg(args[1])
		if err != nil {
			return false, err
		}
		return aok && bok && cmp(a, b), nil
	}
}

// toInt32 is the C# cast from double to int: it truncates, saturates at the range of int, and gives 0 for NaN.
func toInt32(f float64) int32 {
	switch {
	case math.IsNaN(f):
		return 0
	case f >= math.MaxInt32:
		return math.MaxInt32
	case f <= math.MinInt32:
		return math.MinInt32
	}
	return int32(f)
}

const overflowAny = "Arithmetic overflow: One of the operands or the result of the operation exceeds the supported range"

// reduce converts the numbers to decimal and folds them with op from the left (.NET
// PerformArithmeticWithReducer). An overflow, in a conversion or in op, is the generic overflow error.
func reduce(numbers []float64, op func(a, b decimal) (decimal, bool)) (decimal, error) {
	decimals := make([]decimal, len(numbers))
	for i, n := range numbers {
		d, ok := decimalFromFloat(n)
		if !ok {
			return decimal{}, newError(overflowAny)
		}
		decimals[i] = d
	}
	acc := decimals[0]
	for _, d := range decimals[1:] {
		var ok bool
		if acc, ok = op(acc, d); !ok {
			return decimal{}, newError(overflowAny)
		}
	}
	return acc, nil
}

// numericArgs reads the arguments of plus and multiply, with null as 0.
func numericArgs(args []Value) ([]float64, error) {
	if len(args) == 0 {
		return nil, newError("Invalid number of args")
	}
	return numericItems(args)
}

func numericItems(items []Value) ([]float64, error) {
	numbers := make([]float64, len(items))
	for i, arg := range items {
		n, err := numericArgOrZero(arg)
		if err != nil {
			return nil, err
		}
		numbers[i] = n
	}
	return numbers, nil
}

func plus(args []Value) (Value, error) {
	numbers, err := numericArgs(args)
	if err != nil {
		return Undefined, err
	}
	d, err := reduce(numbers, decimal.add)
	if err != nil {
		return Undefined, err
	}
	return Number(d.float64()), nil
}

func multiply(args []Value) (Value, error) {
	numbers, err := numericArgs(args)
	if err != nil {
		return Undefined, err
	}
	d, err := reduce(numbers, decimal.mul)
	if err != nil {
		return Undefined, err
	}
	return Number(d.float64()), nil
}

func minus(args []Value) (Value, error) {
	return binaryArithmetic(args, func(a, b decimal) (decimal, bool, bool) {
		d, ok := a.sub(b)
		return d, ok, true
	})
}

func divide(args []Value) (Value, error) {
	return binaryArithmetic(args, decimal.quo)
}

// binaryArithmetic is .NET PerformArithmetic for minus and divide. op reports an overflow with ok false and a
// division by zero with nonZero false.
func binaryArithmetic(args []Value, op func(a, b decimal) (d decimal, ok, nonZero bool)) (Value, error) {
	if len(args) != 2 {
		return Undefined, newError("Invalid number of args")
	}
	a, err := numericArgOrZero(args[0])
	if err != nil {
		return Undefined, err
	}
	b, err := numericArgOrZero(args[1])
	if err != nil {
		return Undefined, err
	}
	overflow := newError(fmt.Sprintf("Arithmetic overflow: %s and %s or operation on them exceeds the supported range", FormatNumber(a), FormatNumber(b)))
	da, ok := decimalFromFloat(a)
	if !ok {
		return Undefined, overflow
	}
	db, ok := decimalFromFloat(b)
	if !ok {
		return Undefined, overflow
	}
	d, ok, nonZero := op(da, db)
	if !nonZero {
		return Undefined, newError("The second argument is 0, cannot divide by 0")
	}
	if !ok {
		return Undefined, overflow
	}
	return Number(d.float64()), nil
}

// listArg reads the list argument of sum, average and count.
func listArg(v Value) ([]Value, error) {
	if v.Kind() != KindArray {
		return nil, newError("Expected argument to be list, got " + v.KindName())
	}
	return v.items()
}

func sum(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, newError(fmt.Sprintf("Expected 1 argument(s), got %d", len(args)))
	}
	items, err := listArg(args[0])
	if err != nil {
		return Undefined, err
	}
	numbers, err := numericItems(items)
	if err != nil {
		return Undefined, err
	}
	if len(numbers) == 0 {
		return Number(0), nil
	}
	d, err := reduce(numbers, decimal.add)
	if err != nil {
		return Undefined, err
	}
	return Number(d.float64()), nil
}

func average(args []Value) (Value, error) {
	if len(args) != 2 {
		return Undefined, newError(fmt.Sprintf("Expected 2 argument(s), got %d", len(args)))
	}
	items, err := listArg(args[0])
	if err != nil {
		return Undefined, err
	}
	fallback, fallbackOK, err := numericArg(args[1])
	if err != nil {
		return Undefined, err
	}
	if len(items) == 0 {
		if !fallbackOK {
			return Null, nil
		}
		return Number(fallback), nil
	}
	numbers, err := numericItems(items)
	if err != nil {
		return Undefined, err
	}
	total, err := reduce(numbers, decimal.add)
	if err != nil {
		return Undefined, err
	}
	// The count of a list always fits, and is not 0 here.
	d, _, _ := total.quo(decimalFromInt(int64(len(numbers))))
	return Number(d.float64()), nil
}

func count(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, newError(fmt.Sprintf("Expected 1 argument(s), got %d", len(args)))
	}
	items, err := listArg(args[0])
	if err != nil {
		return Undefined, err
	}
	return Number(float64(len(items))), nil
}
