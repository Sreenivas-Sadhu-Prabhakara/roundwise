package domain

import (
	"math/big"
	"testing"
)

// allocateMicros is the worked table's view of the splitter: a rounded total and
// the parts' exact values, all in micros, split into whole quanta.
func allocateMicros(total Micros, parts []Micros, quantum Micros, rule string) []Micros {
	divisor := new(big.Int).Mul(big.NewInt(int64(quantum)), microToExact)
	totalSteps := new(big.Int).Quo(
		new(big.Int).Mul(big.NewInt(int64(total)), microToExact), divisor)

	weights := make([]*big.Int, len(parts))
	for i, p := range parts {
		weights[i] = new(big.Int).Mul(big.NewInt(int64(p)), microToExact)
	}
	steps := allocate(totalSteps, weights, divisor, rule)

	out := make([]Micros, len(steps))
	for i, s := range steps {
		out[i], _ = stepsToMicros(s, quantum, true)
	}
	return out
}

func sum(values []Micros) Micros {
	var total Micros
	for _, v := range values {
		total += v
	}
	return total
}

// The four rules, on a document whose parts leave three different amounts behind
// and whose total is two quanta more than the parts' whole quanta come to. Every
// rule gives a different answer here, which is the point: these are four
// different things a settlement system can do and a file shows which.
func TestAllocationRules(t *testing.T) {
	parts := []Micros{1_006_000, 1_007_000, 1_008_000} // 1.006, 1.007, 1.008
	total := Micros(3_020_000)                         // 3.02, which is 302 quanta
	// Each part holds 100 whole quanta, so 300 are spoken for and 2 are not.

	tests := []struct {
		rule string
		want []Micros
	}{
		{AllocLargestRemainder, []Micros{1_000_000, 1_010_000, 1_010_000}},
		{AllocFirstRow, []Micros{1_020_000, 1_000_000, 1_000_000}},
		{AllocLastRow, []Micros{1_000_000, 1_000_000, 1_020_000}},
		{AllocRoundRobin, []Micros{1_010_000, 1_010_000, 1_000_000}},
	}
	for _, tc := range tests {
		got := allocateMicros(total, parts, QuantumHundredth, tc.rule)
		if len(got) != len(tc.want) {
			t.Fatalf("%s: got %d parts, want %d", tc.rule, len(got), len(tc.want))
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: part %d = %s, want %s (whole answer %v)",
					tc.rule, i+1, got[i], tc.want[i], got)
			}
		}
		if s := sum(got); s != total {
			t.Errorf("%s: the parts add up to %s and the total is %s", tc.rule, s, total)
		}
	}
	// Every rule in the catalogue has a row in the table above. A rule with no
	// row would be a branch nothing exercises.
	if len(tests) != len(catalogueCodes[DimAlloc]) {
		t.Fatalf("the table covers %d rules and the catalogue ships %d",
			len(tests), len(catalogueCodes[DimAlloc]))
	}
}

// The parts always add up to the total, under every rule, whatever the residual
// is. That is the property the whole dimension exists to keep.
func TestAllocationAlwaysAddsUp(t *testing.T) {
	cases := [][]Micros{
		{1_005_000, 1_005_000},
		{1_001_000, 1_007_000, 1_004_000},
		{330_000, 330_000, 330_000},
		{0, 0, 0},
		{2_500_000},
	}
	for _, parts := range cases {
		exact := sum(parts)
		for _, mode := range catalogueCodes[DimMode] {
			totalSteps := quantiseMicros(t, exact, QuantumHundredth, mode)
			for _, rule := range catalogueCodes[DimAlloc] {
				got := allocateMicros(totalSteps, parts, QuantumHundredth, rule)
				if s := sum(got); s != totalSteps {
					t.Errorf("parts %v under %s/%s add up to %s, and the rounded total is %s",
						parts, mode, rule, s, totalSteps)
				}
			}
		}
	}
}

// A residual bigger than the number of parts can only arise with parts of
// opposite signs, and a residual pointing the other way can only arise if a
// caller hands this function a total below the parts' own whole quanta. Neither
// is reachable from the five stages, and both are covered here rather than left
// to a branch nothing has ever run.
func TestAllocationExtremeResiduals(t *testing.T) {
	parts := []Micros{1_000_000, 1_000_000}
	for _, rule := range catalogueCodes[DimAlloc] {
		big := allocateMicros(2_050_000, parts, QuantumHundredth, rule)
		if s := sum(big); s != 2_050_000 {
			t.Errorf("%s: a residual of five quanta came to %s, want 2.05", rule, s)
		}
		small := allocateMicros(1_950_000, parts, QuantumHundredth, rule)
		if s := sum(small); s != 1_950_000 {
			t.Errorf("%s: a residual pointing downward came to %s, want 1.95", rule, s)
		}
	}
}

// No parts at all is a degenerate input and must produce a neutral answer rather
// than a panic or an invented part.
func TestAllocationWithNoParts(t *testing.T) {
	got := allocateMicros(1_000_000, nil, QuantumHundredth, AllocLargestRemainder)
	if len(got) != 0 {
		t.Fatalf("allocating over no parts produced %v", got)
	}
}

// A tie between two remainders is settled by position, so the same document
// always allocates the same way. A rule that broke ties by map order would give
// two different answers on two runs over the same bytes.
func TestLargestRemainderBreaksTiesByPosition(t *testing.T) {
	parts := []Micros{1_005_000, 1_005_000}
	got := allocateMicros(2_010_000, parts, QuantumHundredth, AllocLargestRemainder)
	want := []Micros{1_010_000, 1_000_000}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("a tie allocated as %v, want %v: the earlier part takes it", got, want)
		}
	}
}
