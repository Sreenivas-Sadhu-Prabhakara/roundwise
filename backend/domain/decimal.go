package domain

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Every amount in this app is an integer. Nothing here is a float, and nothing
// here is a fixed count of the smallest unit of some currency either: which unit
// a counterparty settles in is the question this program is trying to answer
// from their figures, so fixing one would be assuming the answer.
//
// The unit is a MILLIONTH of one accounting unit. It is finer than the finest
// quantum in the catalogue by a factor of a hundred, so a candidate policy can
// never be eliminated by a limit of this representation rather than by the
// figures.

// MicroScale is how many micros make one accounting unit.
const MicroScale int64 = 1_000_000

// MicroPlaces is how many decimal places a micro can carry.
const MicroPlaces = 6

// Micros is an exact amount, a rate or a quantity, as an integer count of
// millionths of one unit. 1.00 is 1000000; a tax rate of 8.25% is the ratio
// 0.0825, which is 82500.
type Micros int64

// ErrTooManyPlaces is returned by ParseMicros for a number written with more
// decimal places than a micro can hold. It is an error rather than a rounding,
// because a program about rounding that quietly rounds its own input is a
// program whose answer is about its own arithmetic and not about yours.
var ErrTooManyPlaces = errors.New("more decimal places than this app carries")

// MaxMicroDigits caps how long a number may be before the decimal point. It
// keeps the exact-integer products below in a size that stays quick to work
// with; a figure with sixteen digits in front of the point is not a settlement
// line.
const MaxMicroDigits = 15

// ParseMicros reads a plain decimal number into micros.
//
// It accepts an optional sign, digits, an optional decimal point and up to six
// places after it. It does not accept exponents, thousands separators, currency
// symbols or spaces inside the number: every one of those is a place where two
// readers could disagree about what the file said, and this app has to be able
// to say exactly what it read.
func ParseMicros(s string) (Micros, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, errors.New("there is no number here")
	}

	neg := false
	switch t[0] {
	case '+':
		t = t[1:]
	case '-':
		neg = true
		t = t[1:]
	}
	if t == "" {
		return 0, errors.New("a sign with no number after it")
	}

	intPart, fracPart, hasPoint := strings.Cut(t, ".")
	if hasPoint && strings.Contains(fracPart, ".") {
		return 0, errors.New("more than one decimal point")
	}
	if intPart == "" && fracPart == "" {
		return 0, errors.New("a decimal point with no digits around it")
	}
	if err := allDigits(intPart); err != nil {
		return 0, err
	}
	if err := allDigits(fracPart); err != nil {
		return 0, err
	}
	if len(fracPart) > MicroPlaces {
		return 0, fmt.Errorf("%w: %d places, and this app carries %d",
			ErrTooManyPlaces, len(fracPart), MicroPlaces)
	}
	if len(strings.TrimLeft(intPart, "0")) > MaxMicroDigits {
		return 0, fmt.Errorf("more than %d digits before the decimal point", MaxMicroDigits)
	}

	var whole int64
	for i := 0; i < len(intPart); i++ {
		whole = whole*10 + int64(intPart[i]-'0')
	}
	var frac int64
	for i := 0; i < MicroPlaces; i++ {
		frac *= 10
		if i < len(fracPart) {
			frac += int64(fracPart[i] - '0')
		}
	}

	out := whole*MicroScale + frac
	if neg {
		out = -out
	}
	return Micros(out), nil
}

func allDigits(s string) error {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return fmt.Errorf("%q is not a digit", string(s[i]))
		}
	}
	return nil
}

// String renders micros as a plain decimal with the trailing zeros taken off,
// keeping at least two places: 1500000 is "1.50", 1234560 is "1.23456", 0 is
// "0.00". Two places is the floor because a settlement figure written as a whole
// number reads like a count rather than an amount.
func (m Micros) String() string { return m.Format(2) }

// Format renders micros as a plain decimal with at least minPlaces places and no
// trailing zeros beyond that. It never rounds: every micro is shown.
func (m Micros) Format(minPlaces int) string {
	if minPlaces < 0 {
		minPlaces = 0
	}
	if minPlaces > MicroPlaces {
		minPlaces = MicroPlaces
	}
	n := int64(m)
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	whole := n / MicroScale
	frac := n % MicroScale

	digits := []byte(fmt.Sprintf("%06d", frac))
	end := len(digits)
	for end > minPlaces && digits[end-1] == '0' {
		end--
	}
	if end == 0 {
		return fmt.Sprintf("%s%d", sign, whole)
	}
	return fmt.Sprintf("%s%d.%s", sign, whole, digits[:end])
}

// Plain renders micros with exactly the places the figure uses and no more: a
// quantum of a hundredth prints as "0.01" and a quantum of a whole unit as "1",
// which is how the catalogue writes them and how a reader would say them.
func (m Micros) Plain() string { return m.Format(m.Places()) }

// Places is how many decimal places this figure actually uses, with trailing
// zeros ignored. It is how the report says a file is written to two places.
func (m Micros) Places() int {
	n := int64(m)
	if n < 0 {
		n = -n
	}
	frac := n % MicroScale
	if frac == 0 {
		return 0
	}
	places := MicroPlaces
	for frac%10 == 0 {
		frac /= 10
		places--
	}
	return places
}

// --- the exact arithmetic --------------------------------------------------
//
// Every intermediate value in a replay is an exact rational whose denominator
// divides ExactDenominator. Carrying the numerator alone, as an arbitrary-size
// integer, means that nothing in the replay is ever approximate and that no
// value has to be rounded before the policy under test says to round it.
//
// Why 10^24: a line's value is a quantity times a unit price times one minus a
// discount ratio times one plus a tax ratio. Each of those four is an integer
// count of millionths, so the product of the four numerators sits over 10^24.

// ExactDenominator is the fixed denominator every exact numerator is taken over.
var ExactDenominator = pow10(24)

// microToExact is the factor that turns a figure in micros into a numerator over
// ExactDenominator.
var microToExact = pow10(18)

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}
