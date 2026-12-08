package formdata

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// maxExponent bounds the exponent of a number that is read as an exact value, so that a hostile "1e999999999"
// cannot make an addition allocate gigabytes. Larger numbers are kept as text but have no exact reading.
const maxExponent = 1000

// number is a JSON number split into sign, decimal digits and a power of ten: value = (-1)^neg * digits * 10^exp.
// Leading zeros of digits are dropped.
type number struct {
	neg    bool
	digits string // no leading zeros, "" for zero
	exp    int    // power of ten applied to digits, trailing zeros are NOT folded in
}

// scanNumber parses text with the JSON number grammar. ok is false for anything else, and for an exponent beyond
// +-maxExponent.
func scanNumber(text string) (n number, ok bool) {
	i := 0
	if i < len(text) && text[i] == '-' {
		n.neg = true
		i++
	}
	start := i
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	intPart := text[start:i]
	if intPart == "" || (len(intPart) > 1 && intPart[0] == '0') {
		return number{}, false
	}
	frac := ""
	if i < len(text) && text[i] == '.' {
		i++
		fs := i
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		frac = text[fs:i]
		if frac == "" {
			return number{}, false
		}
	}
	exp := 0
	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		i++
		es := i
		if i < len(text) && (text[i] == '+' || text[i] == '-') {
			i++
		}
		ds := i
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		if ds == i || i-ds > 6 {
			return number{}, false
		}
		e, err := strconv.Atoi(text[es:i])
		if err != nil {
			return number{}, false
		}
		exp = e
	}
	if i != len(text) {
		return number{}, false
	}
	if exp > maxExponent || exp < -maxExponent {
		return number{}, false
	}
	n.digits = strings.TrimLeft(intPart+frac, "0")
	n.exp = exp - len(frac)
	if n.digits == "" {
		n.neg = false
	}
	return n, true
}

// canonical folds trailing zeros of the digits into the exponent.
func (n number) canonical() number {
	t := strings.TrimRight(n.digits, "0")
	n.exp += len(n.digits) - len(t)
	n.digits = t
	if t == "" {
		n.exp = 0
	}
	return n
}

// numberEqual compares two number texts by value, so 1, 1.0 and 1e0 are equal. Texts that do not parse are equal
// only when identical.
func numberEqual(a, b string) bool {
	if a == b {
		return true
	}
	x, ok1 := scanNumber(a)
	y, ok2 := scanNumber(b)
	return ok1 && ok2 && x.canonical() == y.canonical()
}

// integer returns the value as int64 when it is a whole number in range.
func (n number) integer() (int64, bool) {
	c := n.canonical()
	if c.digits == "" {
		return 0, true
	}
	if c.exp < 0 || len(c.digits)+c.exp > 19 {
		return 0, false
	}
	s := c.digits + strings.Repeat("0", c.exp)
	if c.neg {
		s = "-" + s
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// formatFloat renders f as a JSON number, the way encoding/json does.
func formatFloat(f float64) (string, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", false
	}
	abs := math.Abs(f)
	format := byte('f')
	if abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		format = 'e'
	}
	s := strconv.FormatFloat(f, format, -1, 64)
	if format == 'e' {
		// clean up e-09 to e-9
		if n := len(s); n >= 4 && s[n-4] == 'e' && s[n-3] == '-' && s[n-2] == '0' {
			s = s[:n-2] + s[n-1:]
		}
	}
	return s, true
}

// Decimal is an exact decimal number: an integer coefficient and a power of ten. It keeps the scale it was read
// with, so 1.50 stays 1.50. The zero value is 0.
//
// Decimal covers what form logic needs: read an amount, add, subtract and multiply amounts, compare, and write the
// result back. It has no division and no rounding; use float64 or a decimal library for anything beyond that.
type Decimal struct {
	coef *big.Int // nil is zero
	exp  int32
}

// Zero is the decimal 0.
var Zero Decimal

// ParseDecimal reads a JSON number, such as "12", "-0.50" or "1.5e3". It reports false for other text and for an
// exponent beyond +-1000.
func ParseDecimal(text string) (Decimal, bool) {
	n, ok := scanNumber(text)
	if !ok {
		return Decimal{}, false
	}
	c := new(big.Int)
	if n.digits != "" {
		c.SetString(n.digits, 10)
	}
	if n.neg {
		c.Neg(c)
	}
	return Decimal{coef: c, exp: int32(n.exp)}, true
}

// DecimalFromInt converts an integer.
func DecimalFromInt(v int64) Decimal { return Decimal{coef: big.NewInt(v)} }

// DecimalFromFloat converts through the shortest text that reads back as the same float64, so 0.1 becomes 0.1
// and not its binary expansion. It reports false for NaN and infinities.
func DecimalFromFloat(f float64) (Decimal, bool) {
	s, ok := formatFloat(f)
	if !ok {
		return Decimal{}, false
	}
	return ParseDecimal(s)
}

func (d Decimal) c() *big.Int {
	if d.coef == nil {
		return new(big.Int)
	}
	return d.coef
}

// align returns the coefficients of a and b at the smaller of their exponents.
func align(a, b Decimal) (x, y *big.Int, exp int32) {
	x, y = a.c(), b.c()
	switch {
	case a.exp > b.exp:
		x = new(big.Int).Mul(x, pow10(int(a.exp-b.exp)))
		exp = b.exp
	case b.exp > a.exp:
		y = new(big.Int).Mul(y, pow10(int(b.exp-a.exp)))
		exp = a.exp
	default:
		exp = a.exp
	}
	return x, y, exp
}

func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// Add returns d + o.
func (d Decimal) Add(o Decimal) Decimal {
	x, y, e := align(d, o)
	return Decimal{coef: new(big.Int).Add(x, y), exp: e}
}

// Sub returns d - o.
func (d Decimal) Sub(o Decimal) Decimal {
	x, y, e := align(d, o)
	return Decimal{coef: new(big.Int).Sub(x, y), exp: e}
}

// Mul returns d * o.
func (d Decimal) Mul(o Decimal) Decimal {
	return Decimal{coef: new(big.Int).Mul(d.c(), o.c()), exp: d.exp + o.exp}
}

// Neg returns -d.
func (d Decimal) Neg() Decimal { return Decimal{coef: new(big.Int).Neg(d.c()), exp: d.exp} }

// Cmp compares d and o by value and returns -1, 0 or +1.
func (d Decimal) Cmp(o Decimal) int {
	x, y, _ := align(d, o)
	return x.Cmp(y)
}

// Sign returns -1, 0 or +1.
func (d Decimal) Sign() int { return d.c().Sign() }

// IsZero reports whether d is 0.
func (d Decimal) IsZero() bool { return d.c().Sign() == 0 }

// Int64 returns the value when it is a whole number that fits in an int64.
func (d Decimal) Int64() (int64, bool) {
	c := new(big.Int).Set(d.c())
	switch {
	case d.exp > 0:
		if d.exp > 19 {
			return 0, c.Sign() == 0
		}
		c.Mul(c, pow10(int(d.exp)))
	case d.exp < 0:
		if d.exp < -4000 {
			return 0, false
		}
		q, r := new(big.Int).QuoRem(c, pow10(int(-d.exp)), new(big.Int))
		if r.Sign() != 0 {
			return 0, false
		}
		c = q
	}
	if !c.IsInt64() {
		return 0, false
	}
	return c.Int64(), true
}

// Float64 returns the nearest float64.
func (d Decimal) Float64() float64 {
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// String renders plain notation without an exponent and with the scale kept: 1.50 prints as "1.50". The result is
// a valid JSON number.
func (d Decimal) String() string {
	s := new(big.Int).Abs(d.c()).String()
	neg := d.c().Sign() < 0
	switch {
	case d.exp > 0:
		if s != "0" {
			s += strings.Repeat("0", int(d.exp))
		}
	case d.exp < 0:
		scale := int(-d.exp)
		if len(s) <= scale {
			s = strings.Repeat("0", scale-len(s)+1) + s
		}
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	}
	if neg {
		s = "-" + s
	}
	return s
}
