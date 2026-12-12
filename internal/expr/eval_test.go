package expr

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func newFakeSource() *fakeSource {
	action := "sign"
	return &fakeSource{
		language: "nb",
		data: map[string]Value{
			":a.b":       String("default"),
			"other:a.b":  Number(5),
			":list":      mustJSON(`[1,"2",null]`),
			":timestamp": String("2023-06-01T22:30:00Z"),
		},
		components: map[string]Value{"comp": String("component value")},
		settings:   map[string]string{"theme": "dark"},
		texts:      map[string]string{"greeting": "Hei"},
		action:     &action,
		counts:     map[string]int{"attachment": 3},
		instance:   map[string]string{"appId": "org/app"},
	}
}

func mustJSON(s string) Value {
	v, err := FromJSON([]byte(s))
	if err != nil {
		panic(err)
	}
	return v
}

type evalCase struct {
	expr string
	want string // the result as JSON
	err  string // the exact error message
}

func runEvalCases(t *testing.T, src Source, positional []Value, cases []evalCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.expr, func(t *testing.T) {
			e, err := Parse([]byte(c.expr))
			if err != nil {
				t.Fatal(err)
			}
			got, err := Evaluate(e, src, positional)
			if c.err != "" {
				if err == nil || err.Error() != c.err {
					t.Fatalf("got %s, %v; want error %q", got, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error %v, want %s", err, c.want)
			}
			if got.JSON() != c.want {
				t.Fatalf("got %s (%s), want %s", got.JSON(), got.KindName(), c.want)
			}
		})
	}
}

func TestSourceFunctions(t *testing.T) {
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		{expr: `["dataModel", "a.b"]`, want: `"default"`},
		{expr: `["dataModel", "a.b", null]`, want: `"default"`},
		{expr: `["dataModel", "a.b", "other"]`, want: `5`},
		{expr: `["dataModel", "missing"]`, want: `null`},
		{expr: `["dataModel", null]`, err: `Type error in expression: Cannot lookup dataModel null with args: ["dataModel" null]`},
		{expr: `["dataModel", 1]`, err: `Type error in expression: expected 1-2 argument(s) with args: ["dataModel" 1]`},
		{expr: `["dataModel", "a", 1]`, err: `Type error in expression: expected 1-2 argument(s) with args: ["dataModel" "a", 1]`},
		{expr: `["dataModel", "a", ["concat"]]`, err: `The data type must be a string (expressions cannot be used here)`},
		{expr: `["component", "comp"]`, want: `"component value"`},
		{expr: `["component", 5]`, err: `Type error in expression: Cannot lookup component 5 with args: ["component" 5]`},
		{expr: `["component"]`, err: `Type error in expression: Expected 1 argument with args: ["component" ]`},
		{expr: `["countDataElements", "attachment"]`, want: `3`},
		{expr: `["countDataElements", "none"]`, want: `0`},
		{expr: `["countDataElements"]`, err: `Expected 1 argument(s), got 0`},
		{expr: `["countDataElements", 1]`, err: `Expected dataType argument to be a string`},
		{expr: `["instanceContext", "appId"]`, want: `"org/app"`},
		{expr: `["instanceContext", 1]`, err: `Type error in expression: Unknown Instance context property type with args: ["instanceContext" 1]`},
		{expr: `["frontendSettings", "theme"]`, want: `"dark"`},
		{expr: `["frontendSettings", "missing"]`, want: `null`},
		{expr: `["frontendSettings", null]`, err: `Type error in expression: Value cannot be null. (Parameter 'key') with args: ["frontendSettings" null]`},
		{expr: `["frontendSettings"]`, err: `Type error in expression: Expected 1 argument with args: ["frontendSettings" ]`},
		{expr: `["text", "greeting"]`, want: `"Hei"`},
		{expr: `["text", "unknown.key"]`, want: `"unknown.key"`},
		{expr: `["text", null]`, want: `null`},
		{expr: `["text", 1]`, err: `Type error in expression: Expression ["text"] expects a single string argument with args: ["text" 1]`},
		{expr: `["language"]`, want: `"nb"`},
		{expr: `["gatewayAction"]`, want: `"sign"`},
	})

	src := newFakeSource()
	src.action = nil
	runEvalCases(t, src, nil, []evalCase{{expr: `["gatewayAction"]`, want: `null`}})
}

func TestSourceErrorsAreUnchanged(t *testing.T) {
	src := newFakeSource()
	src.data = nil
	_, err := Evaluate(Call("concat", Call("dataModel", Literal(String("a")))), src, nil)
	if !errors.Is(err, errNoData) {
		t.Fatalf("got %v, want the Source error", err)
	}
	var evalErr *Error
	if errors.As(err, &evalErr) {
		t.Fatalf("a Source error is an *Error: %v", err)
	}
	_, err = Evaluate(Call("instanceContext", Literal(String("bogus"))), src, nil)
	if err == nil || errors.As(err, &evalErr) {
		t.Fatalf("got %v, want the Source error", err)
	}
}

func TestEvaluationOrder(t *testing.T) {
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		// Unknown functions fail after their arguments are evaluated.
		{expr: `["applicationSettings", "x"]`, err: `Function "applicationSettings" not implemented in backend ["applicationSettings","x"]`},
		{expr: `["datamodel", ["dataModel", null]]`, err: `Type error in expression: Cannot lookup dataModel null with args: ["dataModel" null]`},
		// The literal checks come before any argument is evaluated.
		{expr: `["if", ["dataModel", null], 1, ["concat", "else"], 2]`, err: `Expected third argument to be "else"`},
		{expr: `["compare", ["dataModel", null], ["concat"], 1]`, err: `Invalid operator (it cannot be an expression or null)`},
		{expr: `["compare", 1, ["concat"], ["concat"], 1]`, err: `Invalid operator (it cannot be an expression or null)`},
		{expr: `["compare", 1, ["concat"], "equals", 1]`, err: `Second argument must be "not" when providing 4 arguments in total`},
		// and, or and if evaluate every argument.
		{expr: `["and", false, "x"]`, err: `Expected boolean, got value "x"`},
		{expr: `["or", true, ["dataModel", null]]`, err: `Type error in expression: Cannot lookup dataModel null with args: ["dataModel" null]`},
		{expr: `["if", false, ["dataModel", null]]`, err: `Type error in expression: Cannot lookup dataModel null with args: ["dataModel" null]`},
		{expr: `["if", true, 1, "ELSE", 2]`, want: `1`},
		{expr: `["if", false, 1, "else", 2]`, want: `2`},
		{expr: `["if", false, 1]`, want: `null`},
		{expr: `["if", false, 1, "else"]`, err: `Expected either 2 arguments (if) or 4 (if + else), got 3`},
		{expr: `["if", false, 1, "elſe", 2]`, err: `Expected third argument to be "else"`},
	})
}

func TestNestingLimit(t *testing.T) {
	e := Literal(String("x"))
	for range maxDepth + 10 {
		e = Call("concat", e)
	}
	_, err := Evaluate(e, newFakeSource(), nil)
	if err == nil || err.Error() != "Expression is nested too deeply" {
		t.Fatalf("got %v", err)
	}
}

func TestStringsInUTF16(t *testing.T) {
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		{expr: `["stringLength", "😀a"]`, want: `3`},
		{expr: `["stringIndexOf", "a😀b", "b"]`, want: `3`},
		{expr: `["stringIndexOf", "abc", ""]`, want: `0`},
		{expr: `["stringSlice", "a😀b", 1, 3]`, want: `"😀"`},
		{expr: `["stringSlice", "a😀b", 2]`, want: `"�b"`},
		{expr: `["stringSlice", "a😀b", 0, 2]`, want: `"a�"`},
		{expr: `["stringSlice", "hello", 1.9, 3.5]`, want: `"e"`},
		{expr: `["stringSlice", "hello", 3, 1]`, err: "length ('-2') must be a non-negative value. (Parameter 'length')\nActual value was -2."},
		{expr: `["stringSlice", null, 1]`, want: `null`},
		{expr: `["stringSlice", "hello", null]`, err: `Start/end index cannot be null (if you used an expression like stringIndexOf here, make sure to guard against null)`},
		{expr: `["stringSlice", "hello", true]`, err: `Expected number, got value true`},
		{expr: `["upperCaseFirst", "😀a"]`, want: `"😀a"`},
		{expr: `["upperCaseFirst", "ærlig"]`, want: `"Ærlig"`},
		{expr: `["upperCaseFirst", ""]`, want: `""`},
		{expr: `["lowerCaseFirst", "ÆRLIG"]`, want: `"æRLIG"`},
		{expr: `["upperCase", "straße ı"]`, want: `"STRAßE ı"`},
		{expr: `["lowerCase", "İ"]`, want: `"İ"`},
		{expr: `["upperCase", true]`, want: `"TRUE"`},
		{expr: `["upperCase", "a", "b"]`, err: `Expected 1 argument, got 2`},
		{expr: `["stringReplace", "a-b-c", "-", null]`, want: `"abc"`},
		{expr: `["stringReplace", "", "-", "x"]`, want: `null`},
		{expr: `["stringReplace", "abc", "", "x"]`, want: `null`},
		{expr: `["commaContains", " a , b ,c", "b"]`, want: `true`},
		{expr: `["commaContains", "a,b"]`, err: `Type error in expression: expect 2 arguments with args: ["commaContains" "a,b"]`},
		{expr: `["stringLength", "a", "b"]`, err: `Type error in expression: 1 argument with args: ["stringLength" "a", "b"]`},
		{expr: `["endsWith", "a"]`, err: `Type error in expression: Expected 2 argument(s) with args: ["endsWith" "a"]`},
		{expr: `["concat", "a", null, 1.5, true, ["list", 1]]`, want: `"a1.5true[1]"`},
		{expr: `["equals", "falſe", false]`, want: `false`},
		{expr: `["equals", "FALSE", false]`, want: `true`},
		{expr: `["equals", 0.00001, "1E-05"]`, want: `true`},
	})
}

func TestNumbers(t *testing.T) {
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		{expr: `["plus", 0.1, 0.2]`, want: `0.3`},
		{expr: `["plus", 1]`, want: `1`},
		{expr: `["plus"]`, err: `Invalid number of args`},
		{expr: `["plus", -5, 5]`, want: `-0`},
		{expr: `["plus", 5, -5]`, want: `0`},
		{expr: `["multiply", 0, -5]`, want: `-0`},
		{expr: `["multiply", 0, -10.437142857142858]`, want: `0`},
		{expr: `["divide", 0, -5]`, want: `-0`},
		{expr: `["divide", 1, 3]`, want: `0.3333333333333333`},
		{expr: `["divide", 1e28, 0.1]`, err: `Arithmetic overflow: 1E+28 and 0.1 or operation on them exceeds the supported range`},
		{expr: `["divide", 1, 0]`, err: `The second argument is 0, cannot divide by 0`},
		{expr: `["minus", 1e30, 0]`, err: `Arithmetic overflow: 1E+30 and 0 or operation on them exceeds the supported range`},
		{expr: `["plus", 1e30, 0]`, err: `Arithmetic overflow: One of the operands or the result of the operation exceeds the supported range`},
		{expr: `["multiply", 1e20, 1e20]`, err: `Arithmetic overflow: One of the operands or the result of the operation exceeds the supported range`},
		{expr: `["multiply", 1e-20, 1e-20]`, want: `0`},
		{expr: `["plus", "1,5", 1]`, err: `Expected number, got value "1,5" (a comma is not a decimal separator, use a period)`},
		{expr: `["plus", ["list"], 1]`, err: `Expected number, got value []`},
		{expr: `["sum", ["list"]]`, want: `0`},
		{expr: `["sum", "x"]`, err: `Expected argument to be list, got String`},
		{expr: `["sum", ["list", ["list", 1]]]`, err: `Expected number, got value [1]`},
		{expr: `["average", ["list"], null]`, want: `null`},
		{expr: `["average", ["list", 1], true]`, err: `Expected number, got value true`},
		{expr: `["average", ["list", 1, 2]]`, err: `Expected 2 argument(s), got 1`},
		{expr: `["count", null]`, err: `Expected argument to be list, got Null`},
		{expr: `["greaterThan", "2", 1]`, want: `true`},
		{expr: `["greaterThan", null, 1]`, want: `false`},
		{expr: `["greaterThan", 1]`, err: `Invalid number of args`},
		{expr: `["lessThan", 1, "x"]`, err: `Expected number, got value "x"`},
		{expr: `["round", 2.5]`, want: `"2"`},
		{expr: `["round", 3.5]`, want: `"4"`},
		{expr: `["round", 0.125, 2]`, want: `"0.12"`},
		{expr: `["round", 1.005, 2]`, want: `"1.00"`},
		{expr: `["round", -0.001, 2]`, want: `"-0.00"`},
		{expr: `["round", 1234567.891, 2]`, want: `"1,234,567.89"`},
		{expr: `["round", 1e23]`, want: `"99,999,999,999,999,991,611,392"`},
		{expr: `["round", 0.1, 20]`, want: `"0.10000000000000000555"`},
		{expr: `["round", 2.99, 1.9]`, want: `"3.0"`},
		{expr: `["round", -3.2, -5]`, want: `"-N-5"`},
		{expr: `["round", 3.2, -5]`, want: `"N-5"`},
		{expr: `["round", 1e999]`, want: `"Infinity"`},
		{expr: `["round", 1, 1e10]`, err: `Format specifier was invalid.`},
		{expr: `["round", 1, 100000]`, err: `Expected at most 10000 decimal places, got 100000`},
		{expr: `["round", 1, 2, 3]`, err: `Type error in expression: Expected 1-2 argument(s), got 3 with args: ["round" 1, 2, 3]`},
	})
}

func TestArgv(t *testing.T) {
	positional := []Value{String("a"), Null}
	runEvalCases(t, newFakeSource(), positional, []evalCase{
		{expr: `["argv", 0]`, want: `"a"`},
		{expr: `["argv", 1.9]`, want: `null`},
		{expr: `["argv", "0"]`, want: `"a"`},
		{expr: `["argv", -0.5]`, want: `"a"`},
		{expr: `["argv", 2]`, err: `Index 2 out of range`},
		{expr: `["argv", -1]`, err: `Index -1 out of range`},
		{expr: `["argv", null]`, err: `Expected number, got value "null"`},
		{expr: `["argv"]`, err: `Expected 1 argument(s), got 0`},
	})
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		{expr: `["argv", 0]`, err: `No positional arguments available`},
	})
	runEvalCases(t, newFakeSource(), []Value{}, []evalCase{
		{expr: `["argv", 0]`, err: `Index 0 out of range`},
	})
}

func TestJSONFunctions(t *testing.T) {
	runEvalCases(t, newFakeSource(), nil, []evalCase{
		{expr: `["list", 1, "a", null, true, ["object", "k", 1.50]]`, want: `[1,"a",null,true,{"k":1.5}]`},
		{expr: `["object", "b", 1, "a", 2]`, want: `{"b":1,"a":2}`},
		{expr: `["object", "a"]`, err: `Type error in expression: The object function must have an even number of arguments. with args: ["object" "a"]`},
		{expr: `["object", 1, 2]`, err: `Type error in expression: Object keys must be strings. with args: ["object" 1, 2]`},
		{expr: `["object", "a", 1, "a", 2]`, err: `Type error in expression: Object keys must be unique. with args: ["object" "a", 1, "a", 2]`},
		{expr: `["list", 1e999]`, err: `expr: Infinity cannot be written as JSON`},
		{expr: `["jmespath", ["list", 1, 2, 3], "[1]"]`, want: `2`},
		{expr: `["jmespath", ["object", "a", "<&>"], "a"]`, want: `"<&>"`},
		{expr: `["jmespath", ["dataModel", "list"], "length(@)"]`, want: `3`},
		{expr: `["jmespath", 1, 2]`, err: `Type error in expression: Expected argument to be string, got 2 with args: ["jmespath" 1, 2]`},
	})
	_, err := Evaluate(Call("jmespath", Call("list"), Literal(String("#"))), newFakeSource(), nil)
	if err == nil || !strings.HasPrefix(err.Error(), `Type error in expression: Jmespath error: "`) || !strings.HasSuffix(err.Error(), `" with args: ["jmespath" [], "#"]`) {
		t.Fatalf("got %v", err)
	}
}

func TestDates(t *testing.T) {
	src := newFakeSource()
	oslo, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Skip("no time zone data:", err)
	}
	src.zone = oslo
	runEvalCases(t, src, nil, []evalCase{
		// A timestamp with a zone is shown in the zone of the user; one without is shown as it is.
		{expr: `["formatDate", "2023-06-01T22:30:00Z", "yyyy-MM-dd HH:mm"]`, want: `"2023-06-02 00:30"`},
		{expr: `["formatDate", "2023-06-01T22:30:00", "yyyy-MM-dd HH:mm"]`, want: `"2023-06-01 22:30"`},
		{expr: `["formatDate", ["dataModel", "timestamp"]]`, want: `"02.06.2023"`},
		{expr: `["formatDate", "  "]`, want: `null`},
		{expr: `["formatDate", null, "yyyy"]`, want: `null`},
		{expr: `["formatDate", 5]`, err: `Date expressions only accept strings or null, got 5 of type Number`},
		{expr: `["formatDate", "2023-02-30"]`, err: `Unable to parse date "2023-02-30": Format was recognized, but the date/time is invalid`},
		{expr: `["formatDate"]`, err: `Expected 1-2 argument(s), got 0`},
		{expr: `["compare", "2023-01-01", "isBefore", "2023-01-02"]`, want: `true`},
		{expr: `["compare", "2023-01-01T00:00:00+01:00", "isBefore", "2023-01-01T00:00:00Z"]`, want: `true`},
		{expr: `["compare", "2023-01-01", "not", "isAfterEq", "2023-01-01"]`, want: `false`},
		{expr: `["compare", "2023-01-01", "isBefore", ""]`, want: `false`},
		{expr: `["compare", "2023-01-01", "isBefore", "2023-01-02Z"]`, err: `Unable to parse date "2023-01-02Z": Unknown format`},
		{expr: `["compare", "2023-01-01", "isBefore", "2023-01-02T00:00:00Z"]`, err: `Type error in expression: Can not compare timestamps with timezone info against timestamps without timezone info with args: ["compare" "2023-01-01", "2023-01-02T00:00:00Z"]`},
		{expr: `["compare", "2023-01-01T23:00:00Z", "isSameDay", "2023-01-01T01:00:00Z"]`, want: `true`},
		{expr: `["compare", "2023-01-01T23:00:00Z", "isSameDay", "2023-01-01T23:00:00+01:00"]`, err: `Type error in expression: Can not figure out if timestamps in different timezones are in the same day with args: ["compare" "2023-01-01T23:00:00Z", "isSameDay", "2023-01-01T23:00:00+01:00"]`},
		{expr: `["compare", "2023-01-01", "isSameDay", "2023-01-01T01:00:00Z"]`, err: `Type error in expression: Can not compare timestamps where only one specify timezone with args: ["compare" "2023-01-01", "isSameDay", "2023-01-01T01:00:00Z"]`},
		{expr: `["compare", null, "isSameDay", "2023-01-01"]`, want: `false`},
		{expr: `["compare", null, "bogus", 1]`, want: `false`},
		{expr: `["compare", 1, "bogus", 1]`, err: `Invalid operator "bogus"`},
		{expr: `["compare", 1, null, 1]`, err: `Type error in expression: Expected 3-4 argument(s), got 3 with args: ["compare" 1, null, 1]`},
		{expr: `["compare", 1, "yes", "equals", 1]`, err: `Second argument must be "not" when providing 4 arguments in total`},
		{expr: `["compare", null, "equals", "null"]`, want: `true`},
	})
}

func TestFormatNumber(t *testing.T) {
	for f, want := range map[float64]string{
		1e-5:                 "1E-05",
		1e-4:                 "0.0001",
		1.5e-7:               "1.5E-07",
		1e16:                 "10000000000000000",
		1234567890123456.7:   "1234567890123456.8",
		1e17:                 "1E+17",
		1.2345e20:            "1.2345E+20",
		math.Copysign(0, -1): "-0",
		5e-324:               "5E-324",
	} {
		if got := FormatNumber(f); got != want {
			t.Errorf("FormatNumber(%v) = %s, want %s", f, got, want)
		}
	}
}

func TestDecimalFromFloat(t *testing.T) {
	for f, want := range map[float64]float64{
		0.1:     0.1,
		1e-30:   0,
		6e-29:   1e-28,
		7.9e28:  7.9e28,
		-2.5e-5: -2.5e-5,
	} {
		d, ok := decimalFromFloat(f)
		if !ok || d.float64() != want {
			t.Errorf("decimalFromFloat(%v) = %v, %v; want %v", f, d.float64(), ok, want)
		}
	}
	for _, f := range []float64{8e28, math.Inf(1), math.NaN(), 1e300} {
		if _, ok := decimalFromFloat(f); ok {
			t.Errorf("decimalFromFloat(%v) is ok, want overflow", f)
		}
	}
}

func FuzzEvaluate(f *testing.F) {
	for _, seed := range []string{
		`["round", 1.5, 2]`, `["stringSlice", "a😀b", -1, 2]`, `["divide", 1, 3]`, `["jmespath", ["list", 1], "[0]"]`,
		`["object", "a", ["list", 1]]`, `["compare", "2023-01-01", "isSameDay", "2023-01-01"]`, `["argv", 0]`,
		`["sum", ["list", "1", 2]]`, `["formatDate", "2023-01-01T10:00:00Z", "EEEE d. MMMM"]`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		e, err := Parse([]byte(text))
		if err != nil {
			return
		}
		_, _ = Evaluate(e, newFakeSource(), []Value{Number(1)})
	})
}

func TestStringReplaceSizeLimit(t *testing.T) {
	src := newFakeSource()
	src.data[":a"] = String(strings.Repeat(" ", 16000))
	src.data[":b"] = String(strings.Repeat("x", 16000))
	runEvalCases(t, src, nil, []evalCase{
		{expr: `["stringReplace", ["dataModel", "a"], " ", ["dataModel", "b"]]`, err: "stringReplace result of 256000000 bytes is larger than the limit of 10485760 bytes"},
		{expr: `["stringReplace", "a b b", " ", "--"]`, want: `"a--b--b"`},
	})
}

func TestFormatDateClampsLikeDotnet(t *testing.T) {
	src := newFakeSource()
	for zone, c := range map[string]evalCase{
		"Europe/Oslo":      {expr: `["formatDate", "9999-12-31T23:30:00Z", "yyyy-MM-dd HH:mm"]`, want: `"9999-12-31 23:59"`},
		"America/New_York": {expr: `["formatDate", "0001-01-01T00:30:00+00:00", "yyyy-MM-dd HH:mm"]`, want: `"0001-01-01 00:00"`},
	} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Skip("no time zone data:", err)
		}
		src.zone = loc
		runEvalCases(t, src, nil, []evalCase{c})
	}
}
