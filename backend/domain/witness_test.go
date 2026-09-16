package domain

import (
	"strings"
	"testing"
)

// A witness is a document the two remaining values really do disagree about, and
// it is printed as a file this app can read back.
func TestWitnessSeparatesWhatItClaims(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfDown, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	w, probes := findWitness(survivors, DimMode, DefaultWitnessBudget)
	if w == nil {
		t.Fatalf("no document was found to tell half_up from half_down in %d probes", probes)
	}
	if w.AFigure == w.BFigure {
		t.Fatalf("the witness claims %s and %s differ and both are %s",
			w.AValueName, w.BValueName, w.AFigure)
	}
	if w.AValueName == w.BValueName {
		t.Fatalf("the witness separates %q from itself", w.AValueName)
	}

	// The two candidates really do differ on the document the witness prints,
	// and they differ where it says they do.
	doc := w.doc
	fa, fb := Replay(w.A, doc), Replay(w.B, doc)
	if sameFigures(fa, fb) {
		t.Fatalf("the two candidates agree on the document the witness offers:\n%s", w.FileText())
	}
	where, av, bv, differ := firstDifference(doc, fa, fb)
	if !differ || where != w.Ask || av != w.AFigure || bv != w.BFigure {
		t.Fatalf("the witness says %q is %s against %s, and replaying it gives %q %s against %s",
			w.Ask, w.AFigure, w.BFigure, where, av, bv)
	}
}

// The witness document has every column the counterparty is being asked to fill
// in left blank, because those are the figures being asked for.
func TestWitnessLeavesTheAnswerBlank(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeTowardZero, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	w, _ := findWitness(survivors, DimMode, DefaultWitnessBudget)
	if w == nil {
		t.Fatal("no witness was found")
	}
	if w.Rows[0] != HeaderLine {
		t.Errorf("the witness does not start with the header: %q", w.Rows[0])
	}
	for _, row := range w.Rows[1:] {
		if !strings.HasSuffix(row, ",,,") {
			t.Errorf("row %q states a figure; the counterparty is supposed to", row)
		}
	}
	if !strings.Contains(w.Rows[len(w.Rows)-1], ","+TotalLineLabel+",") {
		t.Errorf("the witness has no total row: %q", w.Rows[len(w.Rows)-1])
	}
}

// The residual allocation cannot be told apart on a document with one line: with
// one part there is nothing to allocate between. The search has to reach the
// documents with more than one line, and it does.
func TestWitnessForAllocationNeedsMoreThanOneLine(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAtTotal, Order: Inert, Alloc: AllocFirstRow},
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAtTotal, Order: Inert, Alloc: AllocLastRow},
	}
	w, probes := findWitness(survivors, DimAlloc, DefaultWitnessBudget)
	if w == nil {
		t.Fatalf("no document was found to tell first_row from last_row in %d probes", probes)
	}
	if len(w.doc.Lines) < 2 {
		t.Fatalf("a one-line document was offered as telling two allocations apart:\n%s", w.FileText())
	}
}

// A budget of nothing to spend finds nothing, and says how little it tried
// rather than reporting that no such document exists. The two are different
// claims and only the first one is true.
func TestWitnessRespectsItsBudget(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfDown, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	// One probe is not enough, and the count reported is the count tried.
	w, probes := findWitness(survivors, DimMode, 1)
	if probes != 1 {
		t.Errorf("a budget of one tried %d probes", probes)
	}
	if w != nil && probes > 1 {
		t.Error("a witness was found past the budget")
	}
}

// Two candidates that agree on the dimension, or a list with only one candidate
// in it, have nothing to separate, and the search says so instead of picking a
// pair at random.
func TestWitnessWithNothingToSeparate(t *testing.T) {
	one := []Policy{{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert}}
	if w, probes := findWitness(one, DimMode, DefaultWitnessBudget); w != nil || probes != 0 {
		t.Errorf("one candidate produced a witness after %d probes", probes)
	}
	// Two candidates that differ in the quantum but not in the mode: asked about
	// the mode, there is no pair to separate.
	same := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfUp, Quantum: QuantumTenth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	if w, _ := findWitness(same, DimMode, DefaultWitnessBudget); w != nil {
		t.Error("two candidates with the same rounding mode produced a witness for the mode")
	}
	// A dimension that is inert for both is never separable, and the search does
	// not pretend otherwise.
	if w, _ := findWitness(same, DimAlloc, DefaultWitnessBudget); w != nil {
		t.Error("an inert dimension produced a witness")
	}
}

// The probe catalogue is fixed and ordered, so the same undetermined dimension
// always produces the same document. A report that suggested a different
// question every time it was run would be one nobody could act on.
func TestWitnessIsTheSameEveryTime(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfEven, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	first, _ := findWitness(survivors, DimMode, DefaultWitnessBudget)
	if first == nil {
		t.Fatal("no witness was found")
	}
	for i := 0; i < 3; i++ {
		again, _ := findWitness(survivors, DimMode, DefaultWitnessBudget)
		if again == nil || again.FileText() != first.FileText() || again.Ask != first.Ask {
			t.Fatalf("run %d offered a different document", i+2)
		}
	}
}

// Every probe document reads back as a file this app can parse. A probe that did
// not would be printed to a reader as a question they could not ask.
func TestEveryProbeIsAReadableFile(t *testing.T) {
	for i, doc := range probeDocuments() {
		rows := probeRows(doc)
		// A probe states no figure of its own, which is the whole point of it,
		// so one is filled in here: without it the reader drops the document as
		// stating nothing and this check would be reading an empty list.
		rows[1] = strings.TrimSuffix(rows[1], ",,,") + ",1.00,,"
		last := len(rows) - 1
		rows[last] = strings.TrimSuffix(rows[last], ",,,") + ",1.00,,"
		text := strings.Join(rows, "\n") + "\n"
		parsed, raw := ParseCase(text, testSettings())
		if len(raw) != 0 {
			t.Fatalf("probe %d does not read back: %v\n%s", i, raw, text)
		}
		if len(parsed.Documents) != 1 {
			t.Fatalf("probe %d read back as %d documents\n%s", i, len(parsed.Documents), text)
		}
		if len(parsed.Documents[0].Lines) != len(doc.Lines) {
			t.Fatalf("probe %d read back with %d lines, want %d",
				i, len(parsed.Documents[0].Lines), len(doc.Lines))
		}
		for j, l := range parsed.Documents[0].Lines {
			want := doc.Lines[j]
			if l.Quantity != want.Quantity || l.UnitPrice != want.UnitPrice ||
				l.DiscountRatio != want.DiscountRatio || l.TaxRatio != want.TaxRatio {
				t.Fatalf("probe %d line %d read back as %s x %s -%s +%s, want %s x %s -%s +%s",
					i, j+1, l.Quantity, l.UnitPrice, l.DiscountRatio, l.TaxRatio,
					want.Quantity, want.UnitPrice, want.DiscountRatio, want.TaxRatio)
			}
		}
	}
}
