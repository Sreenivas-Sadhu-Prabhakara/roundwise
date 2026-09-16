package domain

import (
	"strings"
	"testing"
)

// The shipped catalogue's values of one dimension, which is the order an answer
// key lists them in.
func testOrder(dim string) []string { return displayValues(testCatalogue(), dim) }

// witnessFigure is what one candidate makes of the figure the witness asks
// about, replayed over the very document the witness prints.
func witnessFigure(t *testing.T, w *Witness, p Policy) Micros {
	t.Helper()
	got, ok := Replay(p, w.doc).Figure(w.lineIndex, w.field)
	if !ok {
		t.Fatalf("%s produces no %s on the witness document", p, w.field)
	}
	return got
}

// checkAnswerKey is the property the printed finding claims: whatever the
// counterparty answers, the values listed under that answer are exactly the
// values of the dimension carried by the candidates that produce it.
//
// This is the check the old witness could not pass. It reported the two figures
// that ONE pair of candidates disagreed about and called that pair's two values
// the answer, while other survivors carrying those same values produced the
// other figure -- so a counterparty's answer named a value that the survivors
// contradicted.
func checkAnswerKey(t *testing.T, w *Witness, survivors []Policy, dim string) {
	t.Helper()
	if w == nil {
		t.Fatal("no witness")
	}
	listed := map[Micros]map[string]bool{}
	for _, a := range w.Answers {
		if listed[a.Figure] != nil {
			t.Fatalf("the answer key lists %s twice", a.Figure)
		}
		listed[a.Figure] = map[string]bool{}
		for _, v := range a.Values {
			listed[a.Figure][v] = true
		}
	}
	produced := map[Micros]map[string]bool{}
	for _, p := range survivors {
		got := witnessFigure(t, w, p)
		if listed[got] == nil {
			t.Fatalf("%s makes the witness figure %s, which the answer key does not list at all", p, got)
		}
		if !listed[got][p.Value(dim)] {
			t.Fatalf("%s makes the witness figure %s, and the key says that answer means %v -- it does not name %s",
				p, got, keysOfSet(listed[got]), p.Value(dim))
		}
		if produced[got] == nil {
			produced[got] = map[string]bool{}
		}
		produced[got][p.Value(dim)] = true
	}
	for figure, values := range listed {
		for v := range values {
			if !produced[figure][v] {
				t.Fatalf("the key says an answer of %s leaves %s, and no surviving candidate with that value produces it",
					figure, v)
			}
		}
	}
	if w.Settles {
		for _, a := range w.Answers {
			if len(a.Values) != 1 {
				t.Fatalf("the witness says it settles the %s and an answer of %s leaves %v",
					dim, a.Figure, a.Values)
			}
		}
	}
}

func keysOfSet(set map[string]bool) []string {
	out := []string{}
	for k := range set {
		out = append(out, k)
	}
	return out
}

// A witness is a document the remaining values really do disagree about, and it
// is printed as a file this app can read back.
func TestWitnessSeparatesWhatItClaims(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfDown, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	w, probes := findWitness(survivors, DimMode, testOrder(DimMode), DefaultWitnessBudget)
	if w == nil {
		t.Fatalf("no document was found to tell half_up from half_down in %d probes", probes)
	}
	if !w.Settles {
		t.Fatalf("two candidates that differ only in the mode were not settled: %s", w.AnswerText())
	}
	if w.Verb() != "settle" {
		t.Errorf("a settling witness says it would %q", w.Verb())
	}
	checkAnswerKey(t, w, survivors, DimMode)
}

// The reviewer's case, and the reason this file exists in this shape.
//
// The survivors here are the fourteen a real file left standing: four stages'
// worth of candidates where the figure a stage produces depends on the mode as
// well. No answer to any one question can name the stage on its own, and the
// report must not say it can.
func TestWitnessDoesNotClaimToSettleWhatItOnlyNarrows(t *testing.T) {
	q, err := ParseMicros("0.0001")
	if err != nil {
		t.Fatal(err)
	}
	survivors := []Policy{}
	for _, mode := range []string{ModeHalfUp, ModeHalfDown, ModeHalfEven, ModeHalfOdd} {
		survivors = append(survivors,
			Policy{Mode: mode, Quantum: q, Stage: StagePerLine, Order: Inert, Alloc: Inert},
			Policy{Mode: mode, Quantum: q, Stage: StageAfterDiscount, Order: OrderTaxFirst, Alloc: Inert},
			Policy{Mode: mode, Quantum: q, Stage: StageNoneUntilEnd, Order: Inert, Alloc: AllocLastRow},
		)
	}
	for _, mode := range []string{ModeCeiling, ModeAwayFromZero} {
		survivors = append(survivors,
			Policy{Mode: mode, Quantum: q, Stage: StageNoneUntilEnd, Order: Inert, Alloc: AllocLastRow})
	}

	for _, dim := range []string{DimStage, DimMode} {
		w, probes := findWitness(survivors, dim, testOrder(dim), DefaultWitnessBudget)
		if w == nil {
			continue // nothing found is an honest outcome; a false claim is not
		}
		checkAnswerKey(t, w, survivors, dim)
		if w.Settles && dim == DimMode {
			// ceiling and away_from_zero agree on every figure above zero, and
			// nothing in this file is below it, so no question can name one of
			// them: a witness that says it settles the mode here is wrong.
			t.Errorf("a witness claims to settle the rounding mode with ceiling and away_from_zero both standing: %s (%d probes)",
				w.AnswerText(), probes)
		}
	}
}

// The witness document has every column the counterparty is being asked to fill
// in left blank, because those are the figures being asked for.
func TestWitnessLeavesTheAnswerBlank(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeTowardZero, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	w, _ := findWitness(survivors, DimMode, testOrder(DimMode), DefaultWitnessBudget)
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
	w, probes := findWitness(survivors, DimAlloc, testOrder(DimAlloc), DefaultWitnessBudget)
	if w == nil {
		t.Fatalf("no document was found to tell first_row from last_row in %d probes", probes)
	}
	if len(w.doc.Lines) < 2 {
		t.Fatalf("a one-line document was offered as telling two allocations apart:\n%s", w.FileText())
	}
	checkAnswerKey(t, w, survivors, DimAlloc)
}

// An answer key built where some survivors make the dimension inert names that
// too, rather than reading as though every candidate carried a value.
func TestWitnessNamesTheCandidatesItCannotChange(t *testing.T) {
	survivors := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAtTotal, Order: Inert, Alloc: AllocFirstRow},
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAtTotal, Order: Inert, Alloc: AllocLastRow},
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	w, _ := findWitness(survivors, DimAlloc, testOrder(DimAlloc), DefaultWitnessBudget)
	if w == nil {
		t.Skip("no witness was found for this set, which is an honest outcome")
	}
	checkAnswerKey(t, w, survivors, DimAlloc)
	for _, a := range w.Answers {
		for _, v := range a.Values {
			if v == Inert && !strings.Contains(witnessValues(a.Values), "cannot change") {
				t.Errorf("an answer leaves a candidate the dimension cannot change and the key does not say so: %q",
					w.AnswerText())
			}
		}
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
	w, probes := findWitness(survivors, DimMode, testOrder(DimMode), 1)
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
	if w, probes := findWitness(one, DimMode, testOrder(DimMode), DefaultWitnessBudget); w != nil || probes != 0 {
		t.Errorf("one candidate produced a witness after %d probes", probes)
	}
	same := []Policy{
		{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
		{Mode: ModeHalfUp, Quantum: QuantumTenth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
	}
	if w, _ := findWitness(same, DimMode, testOrder(DimMode), DefaultWitnessBudget); w != nil {
		t.Error("two candidates with the same rounding mode produced a witness for the mode")
	}
	if w, _ := findWitness(same, DimAlloc, testOrder(DimAlloc), DefaultWitnessBudget); w != nil {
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
	first, _ := findWitness(survivors, DimMode, testOrder(DimMode), DefaultWitnessBudget)
	if first == nil {
		t.Fatal("no witness was found")
	}
	for i := 0; i < 3; i++ {
		again, _ := findWitness(survivors, DimMode, testOrder(DimMode), DefaultWitnessBudget)
		if again == nil || again.FileText() != first.FileText() || again.Ask != first.Ask ||
			again.AnswerText() != first.AnswerText() {
			t.Fatalf("run %d offered a different document or a different answer key", i+2)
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

// The exact values cached per probe are the values the probe document has. The
// search replays every survivor over every probe and leans on that cache, so a
// cache that had drifted from the documents would be a search over a different
// catalogue than the one printed.
func TestProbeExactCacheMatchesTheDocuments(t *testing.T) {
	docs, exacts := probeDocuments(), probeExactDocuments()
	if len(docs) != len(exacts) {
		t.Fatalf("%d probe documents and %d exact copies", len(docs), len(exacts))
	}
	p := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAfterDiscount,
		Order: OrderTaxFirst, Alloc: Inert}
	for i := range docs {
		if !sameFigures(Replay(p, docs[i]), replayExact(p, exacts[i])) {
			t.Fatalf("probe %d replays differently from its cached exact copy", i)
		}
	}
}

// Every witness in the parity golden, checked against every candidate that
// survived the file it came from.
//
// This is the reviewer's finding as a gate. A witness used to be found from one
// PAIR of survivors and then reported as settling the dimension those two
// differed in; on a file where other survivors carrying the same two values
// produce the other figure, the counterparty's answer settled nothing and the
// report said it did. The property below is what makes that a red test rather
// than a reading of the output: whatever the counterparty answers, the values
// the key lists under that answer are exactly the values carried by the
// candidates that produce it.
func TestEveryWitnessInTheGoldenHoldsForEverySurvivor(t *testing.T) {
	cases := loadParityCases(t)
	rules, catalogue, settings := testRules(), testCatalogue(), testSettings()
	checked := 0
	for _, tc := range cases {
		r := Evaluate(tc.Source, "parity.csv", rules, catalogue, settings)
		for _, dv := range r.Verdict.Dimensions {
			if dv.Witness == nil {
				continue
			}
			checked++
			checkAnswerKey(t, dv.Witness, r.Verdict.Survivors, dv.Dimension)
		}
	}
	if checked < 5 {
		t.Fatalf("only %d witnesses in the golden were checked", checked)
	}
}

// The lists a report prints per dimension are marginals, and the report says so
// whenever they imply more policies than survived.
//
// Both numbers are computed, so both are checked: the count is the rectangle the
// printed lists describe, every survivor is inside it, and where it is larger
// than the surviving set the finding that says so is in the report.
func TestTheMarginalsAreCountedAndTheGapIsReported(t *testing.T) {
	cases := loadParityCases(t)
	rules, catalogue, settings := testRules(), testCatalogue(), testSettings()
	sawGap := false
	for _, tc := range cases {
		r := Evaluate(tc.Source, "parity.csv", rules, catalogue, settings)
		v := r.Verdict
		if len(v.Survivors) == 0 {
			continue
		}
		if v.MarginalCombinations < len(v.Survivors) {
			t.Errorf("%s: the lists imply %d policies and %d survived, which cannot be",
				tc.Name, v.MarginalCombinations, len(v.Survivors))
		}
		// Every survivor really is inside the rectangle the lists describe, or
		// the count would be describing a different set.
		values := map[string]map[string]bool{}
		for _, dv := range v.Dimensions {
			values[dv.Dimension] = map[string]bool{}
			for _, val := range dv.Values {
				values[dv.Dimension][val] = true
			}
		}
		for _, p := range v.Survivors {
			for _, dim := range Dimensions {
				val := p.Value(dim)
				if val != Inert && !values[dim][val] {
					t.Errorf("%s: %s survived and the %s list does not carry %s",
						tc.Name, p, DimensionLabel(dim), val)
				}
			}
		}
		if v.MarginalCombinations > len(v.Survivors) {
			sawGap = true
			if !hasCode(r, RuleListsDoNotCombine) {
				t.Errorf("%s: the lists imply %d policies, %d survived, and the report does not say so",
					tc.Name, v.MarginalCombinations, len(v.Survivors))
			}
		} else if hasCode(r, RuleListsDoNotCombine) {
			t.Errorf("%s: the lists imply exactly the %d that survived and the report says they do not combine",
				tc.Name, len(v.Survivors))
		}
	}
	if !sawGap {
		t.Fatal("no case in the golden has survivors that are not a rectangle, so nothing exercises the finding")
	}
}

// The reviewer's file, end to end: fifty candidates survive, the five lists
// imply a hundred and fifty-six, and the report says so rather than leaving the
// reader to multiply.
func TestTheProjectionFileReportsItsGap(t *testing.T) {
	src := file(
		"X,1,3,0.090393,0.147935,0.19,0.231,0.044,0.275",
		"X,total,,,,,0.231,0.044,0.275",
	)
	r := Evaluate(src, "projection.csv", testRules(), testCatalogue(), testSettings())
	v := r.Verdict
	if len(v.Survivors) != 50 || v.MarginalCombinations != 156 {
		t.Fatalf("%d survivors and %d implied combinations, want 50 and 156",
			len(v.Survivors), v.MarginalCombinations)
	}
	f := findingWith(t, r, RuleListsDoNotCombine)
	for _, want := range []string{"156", "106", "do not combine"} {
		if !strings.Contains(f.Detail, want) {
			t.Errorf("the finding does not say %q: %s", want, f.Detail)
		}
	}
	// The combination a reader would have taken from the printed lists.
	q, err := ParseMicros("0.0001")
	if err != nil {
		t.Fatal(err)
	}
	read := Policy{Mode: ModeHalfUp, Quantum: q, Stage: StagePerLine, Order: Inert, Alloc: Inert}
	for _, p := range v.Survivors {
		if p == read {
			t.Fatalf("%s survived after all, so this file no longer shows the trap", read)
		}
	}
}
