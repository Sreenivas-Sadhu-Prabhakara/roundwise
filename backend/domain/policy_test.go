package domain

import (
	"fmt"
	"testing"
)

// The shipped catalogue is five dimensions whose cross product is 1600 tuples,
// and 520 of those tuples are distinct functions. The other 1080 are the same
// arithmetic under a different label. Both numbers are asserted here, because
// the second one is the claim this app makes before it makes any other.
func TestCatalogueSize(t *testing.T) {
	c := testCatalogue()
	if got := c.TupleCount(); got != 1600 {
		t.Errorf("the cross product is %d tuples, want 1600", got)
	}
	if got := c.BehaviourCount(); got != 520 {
		t.Errorf("the catalogue describes %d distinct functions, want 520", got)
	}
	policies := c.Enumerate()
	if len(policies) != 520 {
		t.Fatalf("enumerated %d candidates, want 520", len(policies))
	}
	seen := map[string]bool{}
	for _, p := range policies {
		key := p.String()
		if seen[key] {
			t.Errorf("enumerated %s twice", key)
		}
		seen[key] = true
	}
}

// The per-stage inertness table, which is the proof the report prints before it
// reports anything else.
func TestInertDimensionsPerStage(t *testing.T) {
	want := map[string][]string{
		StagePerLine:         {DimOrder, DimAlloc},
		StageAfterDiscount:   {DimAlloc},
		StagePerTaxComponent: {DimAlloc},
		StageAtTotal:         {DimOrder},
		StageNoneUntilEnd:    {DimOrder},
	}
	for _, stage := range catalogueCodes[DimStage] {
		got := InertDimensions(stage)
		expected, ok := want[stage]
		if !ok {
			t.Fatalf("no expectation for stage %s", stage)
		}
		if len(got) != len(expected) {
			t.Errorf("%s: inert dimensions %v, want %v", stage, got, expected)
			continue
		}
		for i := range got {
			if got[i] != expected[i] {
				t.Errorf("%s: inert dimensions %v, want %v", stage, got, expected)
				break
			}
		}
		for _, dim := range got {
			if InertProof(stage, dim) == "" {
				t.Errorf("%s: %s is called inert with no argument for why", stage, dim)
			}
		}
	}
}

// The claim that a dimension is inert is a claim about the arithmetic, so it is
// checked against the arithmetic: every probe document in the catalogue, under
// every mode and every quantum, replayed with the inert dimension set both ways.
// If any pair of answers differed anywhere, the collapse would be throwing away a
// real distinction and the report would be telling a reader something is settled
// when it is not.
func TestInertDimensionsReallyCannotMatter(t *testing.T) {
	probes := probeDocuments()
	quanta := []Micros{QuantumTenThousandth, QuantumHundredth, QuantumUnit}

	for _, stage := range catalogueCodes[DimStage] {
		for _, dim := range InertDimensions(stage) {
			values := catalogueCodes[dim]
			for _, mode := range catalogueCodes[DimMode] {
				for _, quantum := range quanta {
					base := Policy{Mode: mode, Quantum: quantum, Stage: stage,
						Order: Inert, Alloc: Inert}
					if dim != DimOrder && OrderIsLive(stage) {
						base.Order = OrderDiscountFirst
					}
					if dim != DimAlloc && AllocIsLive(stage) {
						base.Alloc = AllocLargestRemainder
					}
					for _, doc := range probes {
						var first Figures
						for i, v := range values {
							p := base
							switch dim {
							case DimOrder:
								p.Order = v
							case DimAlloc:
								p.Alloc = v
							}
							got := Replay(p, doc)
							if i == 0 {
								first = got
								continue
							}
							if !sameFigures(first, got) {
								t.Fatalf("%s is called inert under %s, but %s and %s give different answers on %s at %s (%v vs %v)",
									dim, stage, values[0], v, describeDoc(doc), quantum,
									first.LineNet, got.LineNet)
							}
						}
					}
				}
			}
		}
	}
}

// And the other direction: a dimension this app calls live under a stage really
// does change something somewhere, or calling it live would be inviting a reader
// to worry about a question with one answer.
func TestLiveDimensionsReallyCanMatter(t *testing.T) {
	probes := probeDocuments()
	for _, stage := range catalogueCodes[DimStage] {
		for _, dim := range []string{DimOrder, DimAlloc} {
			live := (dim == DimOrder && OrderIsLive(stage)) || (dim == DimAlloc && AllocIsLive(stage))
			if !live {
				continue
			}
			found := false
			for _, doc := range probes {
				a := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: stage,
					Order: Inert, Alloc: Inert}
				if OrderIsLive(stage) {
					a.Order = catalogueCodes[DimOrder][0]
				}
				if AllocIsLive(stage) {
					a.Alloc = catalogueCodes[DimAlloc][0]
				}
				b := a
				switch dim {
				case DimOrder:
					b.Order = catalogueCodes[DimOrder][1]
				case DimAlloc:
					b.Alloc = catalogueCodes[DimAlloc][1]
				}
				if !sameFigures(Replay(a, doc), Replay(b, doc)) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s is called live under %s and no probe document tells its values apart", dim, stage)
			}
		}
	}
}

func sameFigures(a, b Figures) bool {
	if a.Overflowed != b.Overflowed || a.Net != b.Net || a.Tax != b.Tax || a.Gross != b.Gross {
		return false
	}
	if len(a.LineNet) != len(b.LineNet) {
		return false
	}
	for i := range a.LineNet {
		if a.LineNet[i] != b.LineNet[i] || a.LineTax[i] != b.LineTax[i] || a.LineGross[i] != b.LineGross[i] {
			return false
		}
	}
	return true
}

func describeDoc(d Document) string {
	out := ""
	for _, l := range d.Lines {
		out += fmt.Sprintf("[%s x %s -%s +%s]", l.Quantity, l.UnitPrice, l.DiscountRatio, l.TaxRatio)
	}
	return out
}

// Canonicalise turns a tuple into the function it is, so the 1600 collapse to
// the 520 and two labels for one behaviour become one value.
func TestCanonicalise(t *testing.T) {
	seen := map[string]bool{}
	for _, stage := range catalogueCodes[DimStage] {
		for _, order := range catalogueCodes[DimOrder] {
			for _, alloc := range catalogueCodes[DimAlloc] {
				p := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
					Stage: stage, Order: order, Alloc: alloc}
				c := p.Canonicalise()
				if c.Canonicalise() != c {
					t.Errorf("%s is not settled after one pass", p)
				}
				if OrderIsLive(stage) != (c.Order != Inert) {
					t.Errorf("%s: the operand order is %q and the stage says live=%v",
						stage, c.Order, OrderIsLive(stage))
				}
				if AllocIsLive(stage) != (c.Alloc != Inert) {
					t.Errorf("%s: the allocation is %q and the stage says live=%v",
						stage, c.Alloc, AllocIsLive(stage))
				}
				seen[c.String()] = true
			}
		}
	}
	// 1 + 2 + 2 + 4 + 4 distinct functions for one mode and one quantum.
	if len(seen) != 13 {
		t.Fatalf("the forty tuples of one mode and one quantum collapsed to %d functions, want 13", len(seen))
	}
}

// Retiring a value in the catalogue takes it out of the enumeration, which is
// what makes the catalogue the product rather than documentation.
func TestRetiringNarrowsTheSpace(t *testing.T) {
	full := testCatalogue()
	narrow := testCatalogueWithout("mode:ceiling", "mode:floor", "quantum:1")

	if narrow.Retired(DimMode) != 2 || narrow.Retired(DimQuantum) != 1 {
		t.Fatalf("the catalogue reports %d retired modes and %d retired quanta",
			narrow.Retired(DimMode), narrow.Retired(DimQuantum))
	}
	if got := len(narrow.Codes(DimMode)); got != 6 {
		t.Errorf("%d modes are in use, want 6", got)
	}
	if narrow.BehaviourCount() >= full.BehaviourCount() {
		t.Errorf("narrowing the catalogue left %d functions and the full one has %d",
			narrow.BehaviourCount(), full.BehaviourCount())
	}
	for _, p := range narrow.Enumerate() {
		if p.Mode == ModeCeiling || p.Mode == ModeFloor {
			t.Fatalf("a retired mode was enumerated: %s", p)
		}
		if p.Quantum == QuantumUnit {
			t.Fatalf("a retired quantum was enumerated: %s", p)
		}
	}
}

// A dimension with nothing left in use makes the space empty, and an empty space
// is reported as such rather than as "nothing matched your figures".
func TestAnEmptyDimensionEmptiesTheSpace(t *testing.T) {
	retired := []string{}
	for _, code := range catalogueCodes[DimMode] {
		retired = append(retired, "mode:"+code)
	}
	c := testCatalogueWithout(retired...)
	ok, missing := c.Complete()
	if ok {
		t.Fatal("a catalogue with no rounding mode left says it is complete")
	}
	if len(missing) != 1 || missing[0] != DimMode {
		t.Fatalf("the missing dimensions are %v, want just the mode", missing)
	}
	if got := len(c.Enumerate()); got != 0 {
		t.Fatalf("enumerated %d candidates out of an empty space", got)
	}
}

// Every dimension has a label and a plural, in both the singular and the plural
// form a report uses, because "rounding quantums" is not a phrase.
func TestDimensionLabels(t *testing.T) {
	for _, dim := range Dimensions {
		if DimensionLabel(dim) == dim {
			t.Errorf("%s has no label in words", dim)
		}
		plural := DimensionLabelPlural(dim)
		if plural == dim || plural == DimensionLabel(dim) {
			t.Errorf("%s has no plural distinct from its singular", dim)
		}
	}
}
