package domain

import (
	"math/big"
	"os"
	"regexp"
	"strings"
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

	// in is written in micros: 10_000 is 0.01, one hundredth, and 15_000 is
	// 0.015, the midpoint between one hundredth and two.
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

// The explainer's worked table of the eight modes, replayed through the rounder
// it describes.
//
// The page tells the reader "you can check each cell on paper", which makes
// every cell a claim about this program. This test is the gate on that claim: it
// reads the table out of explainer/index.html and rounds each column's value
// under each row's mode, so a cell that disagrees with the arithmetic turns the
// suite red instead of teaching a reader something false. The page ships
// byte-for-byte in the companion repo, which check 25 of the gate enforces, so
// covering this copy covers both.
//
// It reads a file, which a test may do and the package under test may not.
func TestExplainerRoundingTableIsWhatThisProgramDoes(t *testing.T) {
	const page = "../../explainer/index.html"
	body, err := os.ReadFile(page)
	if err != nil {
		t.Fatalf("read %s: %v", page, err)
	}
	table := modeTable(t, string(body))
	if len(table.values) < 3 {
		t.Fatalf("the mode table has %d value columns, want at least three", len(table.values))
	}
	if len(table.rows) != len(catalogueCodes[DimMode]) {
		t.Fatalf("the mode table has %d rows and the catalogue ships %d modes",
			len(table.rows), len(catalogueCodes[DimMode]))
	}
	seen := map[string]bool{}
	for _, row := range table.rows {
		seen[row.mode] = true
		for i, cell := range row.cells {
			want := quantiseMicros(t, table.values[i], QuantumHundredth, row.mode)
			if cell != want.Format(2) {
				t.Errorf("%s: the page says %s rounds %s to %s, and this program makes it %s",
					page, row.mode, table.values[i], cell, want.Format(2))
			}
		}
	}
	for _, mode := range catalogueCodes[DimMode] {
		if !seen[mode] {
			t.Errorf("%s: the table has no row for %s", page, mode)
		}
	}
}

type explainerTable struct {
	values []Micros
	rows   []explainerRow
}

type explainerRow struct {
	mode  string
	cells []string
}

var (
	numericCell = regexp.MustCompile(`<t[hd] class="n">([^<]+)</t[hd]>`)
	modeCell    = regexp.MustCompile(`<td><code>([a-z_]+)</code></td>`)
)

// modeTable reads the one table on the explainer whose first heading is Mode.
func modeTable(t *testing.T, page string) explainerTable {
	t.Helper()
	start := strings.Index(page, "<tr><th>Mode</th>")
	if start < 0 {
		t.Fatal("the explainer has no table of rounding modes")
	}
	end := strings.Index(page[start:], "</table>")
	if end < 0 {
		t.Fatal("the rounding mode table is never closed")
	}
	block := page[start : start+end]

	out := explainerTable{}
	for _, line := range strings.Split(block, "\n") {
		cells := numericCell.FindAllStringSubmatch(line, -1)
		if strings.Contains(line, "<th>Mode</th>") {
			for _, c := range cells {
				v, err := ParseMicros(c[1])
				if err != nil {
					t.Fatalf("the column heading %q is not a number this app can read: %v", c[1], err)
				}
				out.values = append(out.values, v)
			}
			continue
		}
		mode := modeCell.FindStringSubmatch(line)
		if mode == nil || len(cells) == 0 {
			continue
		}
		row := explainerRow{mode: mode[1]}
		for _, c := range cells {
			row.cells = append(row.cells, c[1])
		}
		if len(row.cells) != len(out.values) {
			t.Fatalf("the %s row has %d figures and the table has %d columns",
				row.mode, len(row.cells), len(out.values))
		}
		out.rows = append(out.rows, row)
	}
	return out
}
