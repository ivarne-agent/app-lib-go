package formdata

import "testing"

func TestDecimal(t *testing.T) {
	d := func(s string) Decimal { return mustDec(t, s) }
	tests := []struct {
		name string
		got  Decimal
		want string
	}{
		{"parse keeps scale", d("1.50"), "1.50"},
		{"parse exponent", d("1.5e3"), "1500"},
		{"parse negative exponent", d("15e-3"), "0.015"},
		{"negative", d("-0.05"), "-0.05"},
		{"zero value", Zero, "0"},
		{"add", d("0.1").Add(d("0.2")), "0.3"},
		{"add scales", d("1.50").Add(d("2")), "3.50"},
		{"add exponent", d("1e3").Add(d("0.5")), "1000.5"},
		{"sub", d("1").Sub(d("0.25")), "0.75"},
		{"sub to negative", d("1").Sub(d("2.5")), "-1.5"},
		{"mul", d("1.5").Mul(d("2.5")), "3.75"},
		{"mul by zero", d("1.5").Mul(Zero), "0.0"},
		{"neg", d("2.5").Neg(), "-2.5"},
		{"sum of rows", Zero.Add(d("10.10")).Add(d("20.20")).Add(DecimalFromInt(5)), "35.30"},
		{"from int", DecimalFromInt(-42), "-42"},
		{"big", d("123456789012345678901234567890").Add(d("1")), "123456789012345678901234567891"},
	}
	for _, tt := range tests {
		if got := tt.got.String(); got != tt.want {
			t.Errorf("%s = %s, want %s", tt.name, got, tt.want)
		}
	}
	if f, ok := DecimalFromFloat(0.1); !ok || f.String() != "0.1" {
		t.Errorf("DecimalFromFloat(0.1) = %v %v", f, ok)
	}
	if _, ok := DecimalFromFloat(nan()); ok {
		t.Error("DecimalFromFloat(NaN)")
	}
	if f := d("0.1").Add(d("0.2")).Float64(); f != 0.3 {
		t.Errorf("Float64 = %v", f)
	}
	for _, bad := range []string{"", "x", "1.", "1e5000"} {
		if _, ok := ParseDecimal(bad); ok {
			t.Errorf("ParseDecimal(%q) succeeded", bad)
		}
	}
}

func TestDecimalCompare(t *testing.T) {
	d := func(s string) Decimal { return mustDec(t, s) }
	if d("1.0").Cmp(d("1")) != 0 || d("1").Cmp(d("2")) != -1 || d("2").Cmp(d("1.99")) != 1 || d("-1").Cmp(d("1")) != -1 {
		t.Error("Cmp")
	}
	if !Zero.IsZero() || !d("0.000").IsZero() || d("0.1").IsZero() {
		t.Error("IsZero")
	}
	if d("-3").Sign() != -1 || d("0").Sign() != 0 || d("3").Sign() != 1 {
		t.Error("Sign")
	}
	ints := map[string]struct {
		v  int64
		ok bool
	}{"12": {12, true}, "12.00": {12, true}, "1.2e1": {12, true}, "12.5": {0, false}, "-7": {-7, true}, "0": {0, true},
		"1e30": {0, false}, "1e19": {0, false}, "0e30": {0, true}, "9223372036854775808": {0, false}, "0.0000001": {0, false}}
	for s, want := range ints {
		if v, ok := d(s).Int64(); v != want.v || ok != want.ok {
			t.Errorf("Int64(%s) = %d, %v; want %d, %v", s, v, ok, want.v, want.ok)
		}
	}
	if v, ok := Zero.Int64(); v != 0 || !ok {
		t.Error("Zero.Int64")
	}
}

func TestDecimalRoundTripThroughDocument(t *testing.T) {
	doc := mustDoc(t, `{"rows":[{"amount":10.10},{"amount":"x"},{"amount":20.2}],"total":0}`)
	rows, err := doc.Rows("rows")
	if err != nil {
		t.Fatal(err)
	}
	total := Zero
	for _, r := range rows {
		if a, ok := r.Get("amount").AsDecimal(); ok {
			total = total.Add(a)
		}
	}
	if err := doc.Set("total", total); err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, doc, "total"); got != "30.30" {
		t.Errorf("total = %s", got)
	}
}
