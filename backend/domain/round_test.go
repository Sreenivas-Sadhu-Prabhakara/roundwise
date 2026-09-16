package domain

import (
	"math/big"
	"testing"
)

// quantiseMicros is the worked table's view of the rounder: an amount in micros,
// rounded to a quantum in micros, under one mode.
func quantiseMicros(t *testing.T, value, quantum Micros, mode string) Micros {
	t.Helper()
	divisor := new(big.Int).Mul(big.NewInt(int64(quantum)), microToExact)
	numerator := new(big.Int).Mul(big.NewInt(int64(value)), microToExact)
	steps := quantiseSteps(numerator, divisor, mode)
	got, ok := stepsToMicros(steps, quantum, true)
	if !ok {
		t.Fatalf("quantise(%s, %s, %s) overflowed", value, quantum, mode)
	}
	return got
}

// Every mode against every interesting position: below the midpoint, exactly on
// it, above it, exactly on a quantum, and each of those again on the negative
// side. There are eight modes and nothing here shares a branch with anything
// else, so a change to one of them cannot pass by being averaged out.
func TestRoundingModes(t *testing.T) {
	const q = QuantumHundredth // 0.01

	// in is written in micros: 12_500 is 0.0125, exactly half a hundredth above
	// 0.01.
	tests := []struct {
		name string
		in   Micros
		want map[string]Micros
	}{
		{
			name: "below the midpoint",
			in:   12_400, // 0.0124
			want: map[string]Micros{
				ModeHalfUp: 10_000, ModeHalfDown: 10_000, ModeHalfEven: 10_000, ModeHalfOdd: 10_000,
				ModeCeiling: 20_000, ModeFloor: 10_000, ModeAwayFromZero: 20_000, ModeTowardZero: 10_000,
			},
		},
		{
			name: "exactly on the midpoint, between 0.01 and 0.02",
			in:   15_000, // 0.015 -- one quantum is odd, two is even
			want: map[string]Micros{
				ModeHalfUp: 20_000, ModeHalfDown: 10_000, ModeHalfEven: 20_000, ModeHalfOdd: 10_000,
				ModeCeiling: 20_000, ModeFloor: 10_000, ModeAwayFromZero: 20_000, ModeTowardZero: 10_000,
			},
		},
		{
			name: "exactly on the midpoint, between 0.02 and 0.03",
			in:   25_000, // 0.025 -- two quanta is even, three is odd
			want: map[string]Micros{
				ModeHalfUp: 30_000, ModeHalfDown: 20_000, ModeHalfEven: 20_000, ModeHalfOdd: 30_000,
				ModeCeiling: 30_000, ModeFloor: 20_000, ModeAwayFromZero: 30_000, ModeTowardZero: 20_000,
			},
		},
		{
			name: "above the midpoint",
			in:   17_600, // 0.0176
			want: map[string]Micros{
				ModeHalfUp: 20_000, ModeHalfDown: 20_000, ModeHalfEven: 20_000, ModeHalfOdd: 20_000,
				ModeCeiling: 20_000, ModeFloor: 10_000, ModeAwayFromZero: 20_000, ModeTowardZero: 10_000,
			},
		},
		{
			name: "exactly on a quantum: every mode leaves it alone",
			in:   20_000, // 0.02
			want: map[string]Micros{
				ModeHalfUp: 20_000, ModeHalfDown: 20_000, ModeHalfEven: 20_000, ModeHalfOdd: 20_000,
				ModeCeiling: 20_000, ModeFloor: 20_000, ModeAwayFromZero: 20_000, ModeTowardZero: 20_000,
			},
		},
		{
			name: "zero",
			in:   0,
			want: map[string]Micros{
				ModeHalfUp: 0, ModeHalfDown: 0, ModeHalfEven: 0, ModeHalfOdd: 0,
				ModeCeiling: 0, ModeFloor: 0, ModeAwayFromZero: 0, ModeTowardZero: 0,
			},
		},
		{
			name: "negative, below the midpoint in size",
			in:   -12_400,
			want: map[string]Micros{
				ModeHalfUp: -10_000, ModeHalfDown: -10_000, ModeHalfEven: -10_000, ModeHalfOdd: -10_000,
				ModeCeiling: -10_000, ModeFloor: -20_000, ModeAwayFromZero: -20_000, ModeTowardZero: -10_000,
			},
		},
		{
			name: "negative, exactly on the midpoint",
			in:   -15_000,
			want: map[string]Micros{
				ModeHalfUp: -20_000, ModeHalfDown: -10_000, ModeHalfEven: -20_000, ModeHalfOdd: -10_000,
				ModeCeiling: -10_000, ModeFloor: -20_000, ModeAwayFromZero: -20_000, ModeTowardZero: -10_000,
			},
		},
	}

	for _, tc := range tests {
		for _, mode := range catalogueCodes[DimMode] {
			want, ok := tc.want[mode]
			if !ok {
				t.Fatalf("%s: the table has no expected value for mode %q; every shipped mode must be in it",
					tc.name, mode)
			}
			if got := quantiseMicros(t, tc.in, q, mode); got != want {
				t.Errorf("%s: %s under %s = %s, want %s",
					tc.name, tc.in, mode, got, want)
			}
		}
	}
}

// The ceiling and floor of a negative value are the two that are most often
// written the wrong way round, so they get their own assertion in words.
func TestCeilingAndFloorDirections(t *testing.T) {
	if got := quantiseMicros(t, -12_400, QuantumHundredth, ModeCeiling); got >= 0 || got != -10_000 {
		t.Errorf("ceiling of -0.0124 = %s, want -0.01: the ceiling moves toward positive infinity", got)
	}
	if got := quantiseMicros(t, -12_400, QuantumHundredth, ModeFloor); got != -20_000 {
		t.Errorf("floor of -0.0124 = %s, want -0.02: the floor moves toward negative infinity", got)
	}
	if got := quantiseMicros(t, 12_400, QuantumHundredth, ModeCeiling); got != 20_000 {
		t.Errorf("ceiling of 0.0124 = %s, want 0.02", got)
	}
	if got := quantiseMicros(t, 12_400, QuantumHundredth, ModeFloor); got != 10_000 {
		t.Errorf("floor of 0.0124 = %s, want 0.01", got)
	}
}

// Every quantum in the catalogue, under one mode, so that a quantum that was
// wired up wrongly shows here rather than as a policy nobody can reproduce.
func TestEveryQuantum(t *testing.T) {
	tests := []struct {
		quantum Micros
		in      Micros
		want    Micros
	}{
		{QuantumTenThousandth, 123_456, 123_500}, // 0.123456 -> 0.1235
		{QuantumThousandth, 123_456, 123_000},    // -> 0.123
		{QuantumHundredth, 123_456, 120_000},     // -> 0.12
		{QuantumTenth, 123_456, 100_000},         // -> 0.1
		{QuantumUnit, 123_456, 0},                // -> 0
		{QuantumUnit, 1_500_000, 2_000_000},      // 1.5 -> 2
	}
	for _, tc := range tests {
		if got := quantiseMicros(t, tc.in, tc.quantum, ModeHalfUp); got != tc.want {
			t.Errorf("%s to a quantum of %s under half_up = %s, want %s",
				tc.in, tc.quantum, got, tc.want)
		}
	}
}

// An unknown mode must not invent a third answer. It is not reachable through
// the catalogue, but a database somebody has edited can carry one, and the worst
// thing it could do is round in a way no rule in the book describes.
func TestUnknownModeFallsToANeighbour(t *testing.T) {
	got := quantiseMicros(t, 12_400, QuantumHundredth, "no_such_mode")
	if got != 10_000 && got != 20_000 {
		t.Fatalf("an unknown mode produced %s, which is neither neighbour of 0.0124", got)
	}
}

// floorSteps has to keep the remainder non-negative on both sides of zero, or
// the allocation below orders two lines by a number that means two different
// things in the same document.
func TestFloorStepsRemainderIsNeverNegative(t *testing.T) {
	divisor := big.NewInt(100)
	for _, n := range []int64{-250, -101, -100, -99, -1, 0, 1, 99, 100, 101, 250} {
		steps, rem := floorSteps(big.NewInt(n), divisor)
		if rem.Sign() < 0 || rem.Cmp(divisor) >= 0 {
			t.Errorf("floorSteps(%d, 100) remainder %s is outside [0, 100)", n, rem)
		}
		back := new(big.Int).Mul(steps, divisor)
		back.Add(back, rem)
		if back.Int64() != n {
			t.Errorf("floorSteps(%d, 100) = %s remainder %s, which rebuilds as %s", n, steps, rem, back)
		}
	}
}
