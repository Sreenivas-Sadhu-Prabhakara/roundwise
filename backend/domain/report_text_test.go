package domain

import (
	"strings"
	"testing"
)

// The first line of every finding is in the shape an editor or a script already
// understands, so a line can be clicked, grepped or cut on a colon.
func TestTextLineShape(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	text := r.Text(TextOptions{})

	lines := strings.Split(text, "\n")
	anchored := 0
	for _, l := range lines {
		// A finding line is "file:row: ...". The summary line at the foot is
		// "file: ..." with a space after the colon, and is not one.
		if !strings.HasPrefix(l, "settlement.csv:") || strings.HasPrefix(l, "settlement.csv: ") {
			continue
		}
		parts := strings.SplitN(l, ":", 3)
		if len(parts) != 3 {
			t.Errorf("a finding line does not split on two colons: %q", l)
			continue
		}
		if parts[0] != "settlement.csv" {
			t.Errorf("a finding line names %q", parts[0])
		}
		// The second field is a row number or a dash, and nothing else.
		if parts[1] != "-" {
			for _, c := range parts[1] {
				if c < '0' || c > '9' {
					t.Errorf("a finding line's row field is %q", parts[1])
					break
				}
			}
			anchored++
		}
	}
	if anchored == 0 {
		t.Error("no finding is anchored at a row at all")
	}
}

// The verbose form adds the rule and the sentence saying what the finding does
// not settle. That sentence is the one thing this app most needs to keep in front
// of a reader, so it travels into the terminal and not only into the interface.
func TestTextVerboseCarriesWhatIsLeftOpen(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	plain := r.Text(TextOptions{})
	verbose := r.Text(TextOptions{Verbose: true})
	if len(verbose) <= len(plain) {
		t.Fatal("the verbose form is no longer than the plain one")
	}
	if !strings.Contains(verbose, "leaves open:") {
		t.Error("the verbose form does not say what a finding leaves open")
	}
	if !strings.Contains(verbose, "rule:") {
		t.Error("the verbose form does not name the rule")
	}
	if strings.Contains(plain, "leaves open:") {
		t.Error("the plain form carries the verbose block")
	}
	// No escape codes anywhere, so piping into a file gives the same bytes as
	// reading it.
	if strings.ContainsRune(verbose, '\x1b') {
		t.Error("the renderer emitted an escape code")
	}
	if r.Text(TextOptions{Verbose: true, NoColour: true}) != verbose {
		t.Error("NoColour changed the output, and this renderer has no colour to turn off")
	}
}

// The verdict block is the table a reader takes in at a glance: every dimension,
// what is left of it, and why.
func TestVerdictTextNamesEveryDimension(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	text := r.VerdictText()

	for _, dim := range Dimensions {
		if !strings.Contains(text, DimensionLabel(dim)) {
			t.Errorf("the verdict does not mention the %s:\n%s", DimensionLabel(dim), text)
		}
	}
	if !strings.Contains(text, "1600 tuples, 520 of them distinct arithmetic") {
		t.Errorf("the verdict does not say how much of the space is the same arithmetic:\n%s", text)
	}
	if !strings.Contains(text, "survivors:") {
		t.Errorf("the verdict does not say what survived:\n%s", text)
	}
	if !strings.Contains(text, "one document would settle") {
		t.Errorf("the verdict offers no way to settle what is open:\n%s", text)
	}
}

// A report of a file nothing read says so and says nothing else, so it can never
// be mistaken for a report where everything agreed.
func TestTextOfAFileNothingRead(t *testing.T) {
	settings := testSettings()
	settings.MaxBytes = 10
	r := Evaluate(file("X-1,1,1,1,0,0,1.00,0.00,1.00"), "big.csv", testRules(), testCatalogue(), settings)
	text := r.Text(TextOptions{Verbose: true})

	if !strings.Contains(text, "not read") {
		t.Errorf("the text does not say the file was not read:\n%s", text)
	}
	if !strings.Contains(text, "nothing was replayed") {
		t.Errorf("the text does not say nothing was replayed:\n%s", text)
	}
	if strings.Contains(text, "survivors:") {
		t.Errorf("a file nothing read still produced a verdict:\n%s", text)
	}
}

// A report with no file name still renders, and says it has no name rather than
// printing an empty one that reads like a missing field.
func TestTextWithNoFilename(t *testing.T) {
	r := Evaluate(file("X-1,1,1,1,0,0,1.00,0.00,1.00"), "", testRules(), testCatalogue(), testSettings())
	if !strings.Contains(r.Text(TextOptions{}), "(unnamed)") {
		t.Errorf("a report with no file name renders as:\n%s", r.Text(TextOptions{}))
	}
}

// Every finding in a report carries the four things a reader needs: which rule,
// what was found, what it leaves open, and where.
func TestEveryFindingIsComplete(t *testing.T) {
	truth := Policy{Mode: ModeHalfEven, Quantum: QuantumHundredth,
		Stage: StageAtTotal, Order: Inert, Alloc: AllocLastRow}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	if len(r.Findings) == 0 {
		t.Fatal("the fixture produced no findings")
	}
	for _, f := range r.Findings {
		if f.RuleCode == "" {
			t.Errorf("finding %d has no rule code", f.FindingNo)
		}
		if strings.TrimSpace(f.Detail) == "" {
			t.Errorf("%s says nothing about what was found", f.RuleCode)
		}
		if strings.TrimSpace(f.RuleTitle) == "" {
			t.Errorf("%s carries no rule title", f.RuleCode)
		}
		if strings.TrimSpace(f.LeavesOpen) == "" {
			t.Errorf("%s does not say what it leaves open", f.RuleCode)
		}
		if !f.Tier.Known() {
			t.Errorf("%s carries tier %d, which is off the scale", f.RuleCode, f.Tier)
		}
	}
}

// ByRule is the summary column the interface shows: how many findings each rule
// produced, the busiest first.
func TestByRule(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	counts := r.ByRule()
	if len(counts) == 0 {
		t.Fatal("ByRule counted nothing")
	}
	total := 0
	for i, c := range counts {
		total += c.Count
		if i > 0 && counts[i-1].Count < c.Count {
			t.Errorf("ByRule is not in order: %s has %d and %s has %d",
				counts[i-1].Code, counts[i-1].Count, c.Code, c.Count)
		}
	}
	if total != r.Count() {
		t.Errorf("ByRule counts %d findings and the report has %d", total, r.Count())
	}
}

// Worst is the most serious tier present, and false when there is nothing.
func TestWorst(t *testing.T) {
	r := Evaluate("", "nothing.csv", testRules(), testCatalogue(), testSettings())
	worst, any := r.Worst()
	if !any || worst != TierInput {
		t.Errorf("an unreadable file's worst tier is %d (any=%v), want %d", worst, any, TierInput)
	}

	empty := Report{}
	if _, any := empty.Worst(); any {
		t.Error("an empty report claims a worst tier")
	}
	if empty.TierSummary() != "nothing" {
		t.Errorf("an empty report summarises as %q", empty.TierSummary())
	}
}
