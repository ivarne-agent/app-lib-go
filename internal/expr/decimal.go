package expr

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// decimal is a number with the range and precision of .NET System.Decimal: a magnitude below 2^96 and a scale
// of 0 to 28 decimal places. A result that needs more is rounded half to even, and a result too large for the
// magnitude at scale 0 is an overflow, as in .NET. The sign is kept apart from the magnitude because .NET keeps
// it for a zero too: -5 + 5 is -0, which becomes the double -0.
//
// The arithmetic is exact and rounds once at the end. .NET rounds once as well, except that division can round
// twice when rounding up the last digit carries past the magnitude; such a quotient may differ in its 29th
// digit, which is below the precision of the double the result becomes.
type decimal struct {
	mag   *big.Int
	scale int
	neg   bool
}

const maxDecimalScale = 28

var (
	maxDecimalMag = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 96), big.NewInt(1))
	bigTen        = big.NewInt(10)
	bigTwo        = big.NewInt(2)
)

func pow10(n int) *big.Int {
	return new(big.Int).Exp(bigTen, big.NewInt(int64(n)), nil)
}

// decimalFromFloat converts as .NET ExpressionValue.DoubleToDecimal does: through the shortest text that reads
// back to the same double, so 0.3 is 0.3 and not the decimal expansion of its binary value. ok is false for NaN,
// the infinities and numbers beyond the range.
func decimalFromFloat(f float64) (decimal, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return decimal{}, false
	}
	text := strconv.FormatFloat(f, 'e', -1, 64)
	neg := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(text, "-")
	mantissa, expText, _ := strings.Cut(text, "e")
	exp, err := strconv.Atoi(expText)
	if err != nil {
		return decimal{}, false
	}
	intPart, fracPart, _ := strings.Cut(mantissa, ".")
	mag, ok := new(big.Int).SetString(intPart+fracPart, 10)
	if !ok {
		return decimal{}, false
	}
	// The value is mag * 10^(exp - len(fracPart)).
	scale := len(fracPart) - exp
	if scale < 0 {
		if -scale > 40 {
			return decimal{}, false
		}
		mag.Mul(mag, pow10(-scale))
		scale = 0
	}
	return normalizeDecimal(mag, scale, neg)
}

func decimalFromInt(n int64) decimal {
	mag := big.NewInt(n)
	neg := n < 0
	mag.Abs(mag)
	return decimal{mag: mag, neg: neg}
}

// normalizeDecimal makes a decimal of the exact value mag / 10^scale (mag ≥ 0, scale ≥ 0): it drops decimal
// places, rounding half to even, until the scale is at most 28 and the magnitude fits. ok is false when the
// integer part does not fit.
func normalizeDecimal(mag *big.Int, scale int, neg bool) (decimal, bool) {
	if scale <= maxDecimalScale && mag.Cmp(maxDecimalMag) <= 0 {
		return decimal{mag: mag, scale: scale, neg: neg}, true
	}
	drop := max(0, scale-maxDecimalScale)
	if drop == 0 {
		drop = 1
	}
	for ; drop <= scale; drop++ {
		q := roundQuo(mag, pow10(drop))
		if q.Cmp(maxDecimalMag) <= 0 {
			return decimal{mag: q, scale: scale - drop, neg: neg}, true
		}
	}
	return decimal{}, false
}

// roundQuo is n / d rounded half to even, for n ≥ 0 and d > 0.
func roundQuo(n, d *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(n, d, new(big.Int))
	r.Mul(r, bigTwo)
	if c := r.Cmp(d); c > 0 || (c == 0 && q.Bit(0) == 1) {
		q.Add(q, big.NewInt(1))
	}
	return q
}

// aligned gives the magnitudes of a and b at the larger of their scales.
func aligned(a, b decimal) (am, bm *big.Int, scale int) {
	am, bm = a.mag, b.mag
	switch {
	case a.scale < b.scale:
		am = new(big.Int).Mul(am, pow10(b.scale-a.scale))
	case b.scale < a.scale:
		bm = new(big.Int).Mul(bm, pow10(a.scale-b.scale))
	}
	return am, bm, max(a.scale, b.scale)
}

func (a decimal) add(b decimal) (decimal, bool) {
	// .NET scales up the operand with the smaller scale (a when they are equal). When that operand is 0 the
	// result is the other one, sign and all; when the operands cancel, the result has its sign.
	left := a
	if b.scale < a.scale {
		left = b
	}
	if a.scale != b.scale && left.mag.Sign() == 0 {
		if left.scale == a.scale {
			return b, true
		}
		return a, true
	}
	am, bm, scale := aligned(a, b)
	if a.neg == b.neg {
		return normalizeDecimal(new(big.Int).Add(am, bm), scale, a.neg)
	}
	diff := new(big.Int).Sub(am, bm)
	switch diff.Sign() {
	case 0:
		return decimal{mag: diff, scale: scale, neg: left.neg}, true
	case -1:
		return normalizeDecimal(diff.Neg(diff), scale, b.neg)
	}
	return normalizeDecimal(diff, scale, a.neg)
}

func (a decimal) sub(b decimal) (decimal, bool) {
	b.neg = !b.neg
	return a.add(b)
}

func (a decimal) mul(b decimal) (decimal, bool) {
	product := new(big.Int).Mul(a.mag, b.mag)
	scale := a.scale + b.scale
	// The sign of a zero product follows the paths of .NET: operands below 2^32 keep it unless the scale is
	// beyond 28 + 19, larger operands drop it.
	small := a.mag.BitLen() <= 32 && b.mag.BitLen() <= 32
	if (small && scale > maxDecimalScale+19) || (!small && product.Sign() == 0) {
		return decimal{mag: new(big.Int)}, true
	}
	return normalizeDecimal(product, scale, a.neg != b.neg)
}

// quo divides with as many decimal places as fit, up to 28. nonZero is false when b is 0.
func (a decimal) quo(b decimal) (d decimal, ok, nonZero bool) {
	if b.mag.Sign() == 0 {
		return decimal{}, false, false
	}
	neg := a.neg != b.neg
	// When the magnitudes divide, the quotient has the scale a.scale - b.scale (at least 0), as in .NET.
	natural := a.scale - b.scale
	q, r := new(big.Int).QuoRem(a.mag, b.mag, new(big.Int))
	if r.Sign() == 0 {
		if natural < 0 {
			q.Mul(q, pow10(-natural))
			natural = 0
		}
		if q.Cmp(maxDecimalMag) > 0 {
			return decimal{}, false, true
		}
		return decimal{mag: q, scale: natural, neg: neg}, true, true
	}
	// Otherwise it has as many decimal places as fit, rounded, and then no trailing zeros. With s decimal places
	// it is a / b * 10^s = (a.mag * 10^(b.scale+s)) / (b.mag * 10^a.scale).
	den := new(big.Int).Mul(b.mag, pow10(a.scale))
	for s := maxDecimalScale; s >= 0; s-- {
		num := new(big.Int).Mul(a.mag, pow10(b.scale+s))
		q := roundQuo(num, den)
		if q.Cmp(maxDecimalMag) <= 0 {
			for s > 0 && new(big.Int).Rem(q, bigTen).Sign() == 0 {
				q.Quo(q, bigTen)
				s--
			}
			return decimal{mag: q, scale: s, neg: neg}, true, true
		}
	}
	return decimal{}, false, true
}

// float64 converts to the nearest double, as .NET (double)decimal does.
func (a decimal) float64() float64 {
	f, _ := new(big.Rat).SetFrac(a.mag, pow10(a.scale)).Float64()
	if a.neg {
		f = -f
	}
	return f
}
