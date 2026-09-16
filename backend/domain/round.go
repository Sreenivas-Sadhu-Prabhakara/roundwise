package domain

import "math/big"

// The eight rounding modes.
//
// A mode is a rule for choosing between the two multiples of the quantum that
// an exact value sits between. Every one of them is defined here in full, by the
// code that runs, and nothing in this app cites an outside document for what a
// mode does: the names below are the conventional ones, and a name is not a
// definition. The explainer prints the same eight rules in words, and
// backend/domain's tests fix each one against a worked table.
const (
	// ModeHalfUp sends an exact half away from zero.
	ModeHalfUp = "half_up"
	// ModeHalfDown sends an exact half toward zero.
	ModeHalfDown = "half_down"
	// ModeHalfEven sends an exact half to whichever neighbour is an even number
	// of quanta.
	ModeHalfEven = "half_even"
	// ModeHalfOdd sends an exact half to whichever neighbour is an odd number of
	// quanta.
	ModeHalfOdd = "half_odd"
	// ModeCeiling always takes the neighbour toward positive infinity.
	ModeCeiling = "ceiling"
	// ModeFloor always takes the neighbour toward negative infinity.
	ModeFloor = "floor"
	// ModeAwayFromZero always takes the neighbour further from zero.
	ModeAwayFromZero = "away_from_zero"
	// ModeTowardZero always takes the neighbour nearer zero: it cuts the digits
	// off and keeps what is left.
	ModeTowardZero = "toward_zero"
)

// The five quanta, as micros. A quantum is the step the counterparty's figures
// move in: 10000 micros is one hundredth of a unit, which is what most money is
// written to.
const (
	QuantumTenThousandth Micros = 100     // 0.0001
	QuantumThousandth    Micros = 1_000   // 0.001
	QuantumHundredth     Micros = 10_000  // 0.01
	QuantumTenth         Micros = 100_000 // 0.1
	QuantumUnit          Micros = 1_000_000
)

// quantiseSteps rounds an exact numerator to a whole number of quanta under one
// mode, and returns that count of quanta.
//
// divisor is the quantum expressed in the same units as the numerator: a value
// of exactly k quanta has numerator k*divisor. Working in counts of quanta
// rather than in the numerator itself is what lets the residual allocation below
// move whole quanta around without ever leaving the integers.
//
// The two candidate answers are always the two neighbours the value sits
// between: `toward`, the one nearer zero, and `away`, the one further from it.
// Every mode is a rule for picking one of those two, so an unknown mode cannot
// silently produce a third answer -- it produces the same answer as toward-zero
// and is reported as unknown by the caller that looked it up.
func quantiseSteps(numerator, divisor *big.Int, mode string) *big.Int {
	toward, rem := new(big.Int).QuoRem(numerator, divisor, new(big.Int))
	if rem.Sign() == 0 {
		return toward
	}

	step := big.NewInt(1)
	if numerator.Sign() < 0 {
		step = big.NewInt(-1)
	}
	away := new(big.Int).Add(toward, step)

	switch mode {
	case ModeTowardZero:
		return toward
	case ModeAwayFromZero:
		return away
	case ModeCeiling:
		if numerator.Sign() > 0 {
			return away
		}
		return toward
	case ModeFloor:
		if numerator.Sign() > 0 {
			return toward
		}
		return away
	}

	// The four half-modes. Comparing twice the remainder against the quantum
	// answers "is this past the midpoint" in integers, with no division and no
	// halved quantum that might not be a whole number.
	twice := new(big.Int).Abs(rem)
	twice.Lsh(twice, 1)
	switch twice.Cmp(divisor) {
	case 1:
		return away
	case -1:
		return toward
	}

	// An exact half. The two neighbours differ by one, so exactly one of them is
	// an even number of quanta and exactly one is odd; the two modes that care
	// can therefore always answer.
	switch mode {
	case ModeHalfUp:
		return away
	case ModeHalfDown:
		return toward
	case ModeHalfEven:
		if toward.Bit(0) == 0 {
			return toward
		}
		return away
	case ModeHalfOdd:
		if toward.Bit(0) == 1 {
			return toward
		}
		return away
	}
	return toward
}

// quantise rounds an exact numerator to a whole number of quanta and returns the
// numerator of that rounded value.
func quantise(numerator, divisor *big.Int, mode string) *big.Int {
	return new(big.Int).Mul(quantiseSteps(numerator, divisor, mode), divisor)
}

// floorSteps is the number of whole quanta at or below a value, and the part
// left over. The remainder is always in [0, divisor), including for a negative
// value, so the residual allocation below can order lines by "how much of a
// quantum is left over" without a sign making the order mean two different
// things in the same document.
func floorSteps(numerator, divisor *big.Int) (steps, remainder *big.Int) {
	steps = new(big.Int)
	remainder = new(big.Int)
	steps.DivMod(numerator, divisor, remainder) // Euclidean: remainder >= 0
	return steps, remainder
}
