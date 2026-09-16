package domain

import (
	"fmt"
	"strings"
	"testing"
)

// fileFrom writes a file whose counterparty columns are what one policy says, so
// a test can hand the replay a file it knows the answer to.
func fileFrom(t *testing.T, p Policy, docs ...Document) string {
	t.Helper()
	rows := []string{HeaderLine}
	for _, d := range docs {
		f := Replay(p, d)
		if f.Overflowed {
			t.Fatalf("%s overflowed on %s", p, d.Ref)
		}
		for i, l := range d.Lines {
			rows = append(rows, strings.Join([]string{
				d.Ref, fmt.Sprintf("%d", l.Number),
				l.Quantity.Plain(), l.UnitPrice.Plain(),
				l.DiscountRatio.Plain(), l.TaxRatio.Plain(),
				f.LineNet[i].String(), f.LineTax[i].String(), f.LineGross[i].String(),
			}, ","))
		}
		rows = append(rows, strings.Join([]string{
			d.Ref, TotalLineLabel, "", "", "", "",
			f.Net.String(), f.Tax.String(), f.Gross.String(),
		}, ","))
	}
	return strings.Join(rows, "\n") + "\n"
}

func document(t *testing.T, ref string, lines ...[4]string) Document {
	t.Helper()
	d := Document{Ref: ref}
	for i, l := range lines {
		d.Lines = append(d.Lines, line(t, i+1, l[0], l[1], l[2], l[3]))
	}
	return d
}

// A settlement file with two documents and four lines, produced by a policy this
// test knows. Everything below builds on it.
func settlementDocs(t *testing.T) []Document {
	return []Document{
		document(t, "SETTLE-1",
			[4]string{"3", "19.99", "0.125", "0.0825"},
			[4]string{"7", "4.255", "0.05", "0.0825"}),
		document(t, "SETTLE-2",
			[4]string{"2", "12.345", "0.05", "0.19"},
			[4]string{"5", "0.335", "0.125", "0.19"}),
	}
}

func hasSurvivor(v Verdict, p Policy) bool {
	for _, s := range v.Survivors {
		if s == p {
			return true
		}
	}
	return false
}

// The one invariant everything else rests on: the policy that produced a file is
// always among the candidates that survive it. If it were not, this app would be
// refuting the truth, and every other answer it gave would be worth nothing.
func TestTheTruthAlwaysSurvives(t *testing.T) {
	docs := settlementDocs(t)
	catalogue := testCatalogue()
	tried := 0
	for _, p := range catalogue.Enumerate() {
		src := fileFrom(t, p, docs...)
		r := Evaluate(src, "truth.csv", testRules(), catalogue, testSettings())
		if r.TooLarge {
			t.Fatalf("%s: the file was not read", p)
		}
		if !hasSurvivor(r.Verdict, p) {
			t.Fatalf("%s produced the file and was then refuted by it; the survivors are %v",
				p, r.Verdict.Survivors)
		}
		tried++
	}
	if tried != 520 {
		t.Fatalf("only %d candidates were tried", tried)
	}
}

// A file that pins some of the policy down and leaves the rest open, which is the
// ordinary outcome. The quantum is settled, the residual allocation cannot
// matter, and the mode and the stage are reported as still open rather than
// guessed at.
func TestASettlementFileNarrowsAndSaysWhatIsLeft(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	v := r.Verdict
	if !hasSurvivor(v, truth) {
		t.Fatalf("the truth did not survive; survivors are %v", v.Survivors)
	}
	if v.Eliminated == 0 {
		t.Fatal("18 figures eliminated nothing")
	}
	if !v.Named {
		t.Fatalf("18 figures was not enough to name anything (the minimum is %d)", v.MinObservations)
	}
	if r.ObservationCount != 18 {
		t.Fatalf("read %d figures, want 18", r.ObservationCount)
	}

	byDim := map[string]DimensionVerdict{}
	for _, d := range v.Dimensions {
		byDim[d.Dimension] = d
	}
	if q := byDim[DimQuantum]; !q.Determined || len(q.Values) != 1 || q.Values[0] != "0.01" {
		t.Errorf("the quantum came out as %+v, want 0.01 settled", q)
	}
	if a := byDim[DimAlloc]; len(a.Values) != 0 || len(a.InertFor) == 0 {
		t.Errorf("the residual allocation came out as %+v, want it inert for every survivor", a)
	}
	if m := byDim[DimMode]; len(m.Values) < 2 || m.Determined {
		t.Errorf("the rounding mode came out as %+v, want more than one still standing", m)
	}

	// The undetermined dimensions are reported as open, and each one carries a
	// document that would settle it.
	if !hasCode(r, RuleUndetermined) {
		t.Fatalf("nothing was reported as still open; the report has %v", codesOf(r))
	}
	if !hasCode(r, RuleWitness) {
		t.Fatalf("nothing was offered as a way to settle what is open")
	}
	if !hasCode(r, RuleDetermined) {
		t.Fatalf("nothing was reported as settled")
	}
	if !hasCode(r, RuleInertDimension) {
		t.Fatalf("the inert dimensions were not reported")
	}
	// And a report that leaves anything open is not clean, whatever else it said.
	if r.Clean() {
		t.Fatal("a report with open dimensions called itself clean")
	}
}

// A refutation names the value that is out and the row that ruled it out, and it
// is anchored at a row a reader can open the file and look at.
func TestARefutationIsAnchoredAtARow(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	f := findingWith(t, r, RuleRefuted)
	if f.Row < 2 {
		t.Errorf("a refutation is anchored at row %d, which is the header or before it", f.Row)
	}
	if f.Doc == "" || f.Line == "" || f.Field == "" {
		t.Errorf("a refutation does not say where: doc %q line %q field %q", f.Doc, f.Line, f.Field)
	}
	if f.Excerpt == "" {
		t.Error("a refutation quotes nothing back")
	}
	// The row it names really does hold the figure it quotes.
	rows := splitRows(src)
	if f.Row > len(rows) {
		t.Fatalf("a refutation is anchored at row %d and the file has %d", f.Row, len(rows))
	}
	if rows[f.Row-1] != f.Excerpt {
		t.Errorf("the excerpt is %q and row %d of the file is %q", f.Excerpt, f.Row, rows[f.Row-1])
	}
	if f.LeavesOpen == "" {
		t.Error("a refutation does not say what it leaves open")
	}
}

// Three figures are not enough to name anything, and the report says so instead
// of naming the first survivor it finds. This is the case that produces a
// fluent, wrong answer in a tool that does not have this guard.
func TestThinEvidenceRefusesToName(t *testing.T) {
	src := file("THIN-1,1,1,10,0,0,10.00,0.00,10.00")
	r := Evaluate(src, "thin.csv", testRules(), testCatalogue(), testSettings())
	if r.ObservationCount >= testSettings().MinObservations {
		t.Fatalf("this fixture states %d figures, which is not thin", r.ObservationCount)
	}
	if r.Verdict.Named {
		t.Fatal("a report built on three figures named a policy")
	}
	if !hasCode(r, RuleThinEvidence) {
		t.Fatalf("nothing said the evidence was thin; the report has %v", codesOf(r))
	}
	if hasCode(r, RuleDetermined) {
		t.Fatal("something was called settled on three figures")
	}
	if hasCode(r, RuleRefuted) {
		t.Fatal("a candidate was called refuted on evidence too thin to name one")
	}
	for _, d := range r.Verdict.Dimensions {
		if d.Determined {
			t.Errorf("%s was called determined on three figures", d.Dimension)
		}
	}
}

// Enough figures, but figures that separate nothing: every candidate reproduces
// them. The report says the file discriminated nothing rather than presenting
// the whole catalogue as a shortlist.
func TestNoDiscrimination(t *testing.T) {
	src := file(
		"ROUND-1,1,2,10,0,0,20.00,0.00,20.00",
		"ROUND-1,2,3,5,0,0,15.00,0.00,15.00",
		"ROUND-1,total,,,,,35.00,0.00,35.00",
	)
	r := Evaluate(src, "round.csv", testRules(), testCatalogue(), testSettings())
	if r.Verdict.Eliminated != 0 {
		t.Fatalf("whole-number figures eliminated %d candidates", r.Verdict.Eliminated)
	}
	if r.Verdict.Named {
		t.Fatal("a report that eliminated nothing named a policy")
	}
	if !hasCode(r, RuleNoDiscrimination) {
		t.Fatalf("nothing said the figures separated nothing; the report has %v", codesOf(r))
	}
}

// A counterparty stepping in five cents is outside any cross product of powers of
// ten. Nothing matches, and the report says what the nearest candidate got wrong
// and what every figure in the file is a multiple of -- rather than saying
// nothing, which is what would happen just when it was needed.
func TestOutOfSpaceCounterpartyGetsABestFit(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: Micros(50_000), // five cents
		Stage: StagePerLine, Order: Inert, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "five-cent.csv", testRules(), testCatalogue(), testSettings())

	if len(r.Verdict.Survivors) != 0 {
		t.Fatalf("a five-cent counterparty left %d survivors", len(r.Verdict.Survivors))
	}
	if r.Verdict.BestFit == nil {
		t.Fatal("nothing matched and no nearest candidate was reported")
	}
	best := r.Verdict.BestFit
	if best.TotalError <= 0 {
		t.Errorf("the nearest candidate is out by %s", best.TotalError)
	}
	if len(best.Residuals) == 0 {
		t.Error("the nearest candidate's differences have no shape at all")
	}
	if best.StepGCD != micros(t, "0.05") {
		t.Errorf("the step every figure is a multiple of is %s, want 0.05", best.StepGCD)
	}
	if !best.StepOutsideCatalogue {
		t.Error("a step of 0.05 was not reported as outside the catalogue")
	}
	for _, code := range []string{RuleNoExactMatch, RuleResidualFingerprint, RuleQuantumOutside} {
		if !hasCode(r, code) {
			t.Errorf("no %s; the report has %v", code, codesOf(r))
		}
	}
	// And the residuals really are the small regular set the fingerprint claims.
	for _, d := range best.Residuals {
		if d < micros(t, "-0.05") || d > micros(t, "0.05") {
			t.Errorf("a residual of %s is larger than the step it is being explained by", d)
		}
	}
}

// The rule book is load-bearing. A rule switched off produces no finding, on the
// very next run, with no change to any code.
func TestARetiredRuleStopsItsFindings(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)

	with := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	if !hasCode(with, RuleRefuted) {
		t.Fatal("the fixture produces no refutation to switch off")
	}

	without := Evaluate(src, "settlement.csv",
		testRulesWithout(RuleRefuted), testCatalogue(), testSettings())
	if hasCode(without, RuleRefuted) {
		t.Fatal("a retired rule still produced findings")
	}
	if len(without.Findings) >= len(with.Findings) {
		t.Fatalf("retiring a rule left %d findings and keeping it left %d",
			len(without.Findings), len(with.Findings))
	}
	// And the verdict is unchanged: what the figures settle does not depend on
	// which of it somebody wants printed.
	if without.Verdict.Eliminated != with.Verdict.Eliminated {
		t.Errorf("retiring a rule changed how many candidates were eliminated: %d against %d",
			without.Verdict.Eliminated, with.Verdict.Eliminated)
	}
}

// A narrowed catalogue is reported as narrowed, because an answer found in a
// smaller space is an answer conditional on the narrowing.
func TestANarrowedCatalogueSaysSo(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	narrow := testCatalogueWithout("mode:ceiling", "mode:floor")

	r := Evaluate(src, "settlement.csv", testRules(), narrow, testSettings())
	if !r.Verdict.Narrowed {
		t.Fatal("a catalogue with two retired modes did not report itself narrowed")
	}
	if !hasCode(r, RuleSpaceNarrowed) {
		t.Fatalf("nothing said the space was narrowed; the report has %v", codesOf(r))
	}
	if r.Verdict.Behaviours >= 520 {
		t.Errorf("the narrowed space still holds %d candidates", r.Verdict.Behaviours)
	}
}

// Retiring the truth's own mode leaves nothing that can reproduce the figures,
// and the report falls back to a best fit rather than to silence.
func TestRetiringTheTruthLeavesNoSurvivor(t *testing.T) {
	truth := Policy{Mode: ModeCeiling, Quantum: QuantumHundredth,
		Stage: StagePerLine, Order: Inert, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)

	// Retire every mode this file leaves standing, not only the one that wrote
	// it: on figures that never go below zero, several modes agree with the
	// ceiling, and retiring one of them would leave the others to survive.
	full := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	retired := map[string]bool{}
	for _, p := range full.Verdict.Survivors {
		retired[p.Mode] = true
	}
	if len(retired) == 0 {
		t.Fatal("the fixture leaves no survivor to retire")
	}
	args := []string{}
	for mode := range retired {
		args = append(args, "mode:"+mode)
	}

	r := Evaluate(src, "settlement.csv", testRules(), testCatalogueWithout(args...), testSettings())
	if len(r.Verdict.Survivors) != 0 {
		t.Fatalf("retiring every surviving mode left %d survivors", len(r.Verdict.Survivors))
	}
	if r.Verdict.BestFit == nil {
		t.Fatal("no nearest candidate was reported")
	}
	if !hasCode(r, RuleNoExactMatch) {
		t.Fatalf("nothing said the catalogue holds no match; the report has %v", codesOf(r))
	}
}

// An empty dimension empties the space, and the report says the space was empty
// rather than letting "nothing matched" be read as a fact about the figures.
func TestAnEmptySpaceIsReportedAsEmpty(t *testing.T) {
	retired := []string{}
	for _, code := range catalogueCodes[DimStage] {
		retired = append(retired, "stage:"+code)
	}
	src := file("X-1,1,1,1,0,0,1.00,0.00,1.00", "X-1,total,,,,,1.00,0.00,1.00")
	r := Evaluate(src, "empty.csv", testRules(), testCatalogueWithout(retired...), testSettings())

	if !hasCode(r, RuleSpaceEmpty) {
		t.Fatalf("nothing said the space was empty; the report has %v", codesOf(r))
	}
	if hasCode(r, RuleNoExactMatch) {
		t.Fatal("an empty space was reported as nothing matching the figures")
	}
	if hasCode(r, RuleDetermined) || hasCode(r, RuleUndetermined) {
		t.Fatal("an empty space still produced a verdict about a dimension")
	}
}

// A file over the size limit is not read, and a report of a file nothing read is
// never clean. This is the guard at both ends: too many bytes and too many rows.
func TestAFileNothingReadIsNeverClean(t *testing.T) {
	settings := testSettings()

	byBytes := settings
	byBytes.MaxBytes = 10
	r := Evaluate(file("X-1,1,1,1,0,0,1.00,0.00,1.00"), "big.csv", testRules(), testCatalogue(), byBytes)
	if !r.TooLarge {
		t.Fatal("a file over the byte limit was read anyway")
	}
	if r.Clean() {
		t.Fatal("a file nothing read was reported as clean")
	}
	if len(r.Findings) != 0 {
		t.Fatalf("a file nothing read produced findings: %v", codesOf(r))
	}
	if !strings.Contains(r.Text(TextOptions{}), "nothing was replayed") {
		t.Errorf("the text does not say nothing was replayed:\n%s", r.Text(TextOptions{}))
	}

	byRows := settings
	byRows.MaxRows = 2
	r = Evaluate(file(
		"X-1,1,1,1,0,0,1.00,0.00,1.00",
		"X-1,2,1,1,0,0,1.00,0.00,1.00",
		"X-1,total,,,,,2.00,0.00,2.00",
	), "long.csv", testRules(), testCatalogue(), byRows)
	if !r.TooLarge {
		t.Fatal("a file over the row limit was read anyway")
	}
	if r.Clean() {
		t.Fatal("a file over the row limit was reported as clean")
	}
}

// A findings list cut at the limit says it was cut. A short list shown as a whole
// one is worse than no list.
func TestATruncatedListSaysSo(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	settings := testSettings()
	settings.MaxFindings = 2

	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), settings)
	if !r.Truncated {
		t.Fatal("a report cut at two findings did not say it was cut")
	}
	if len(r.Findings) != 2 {
		t.Fatalf("the list holds %d findings, want 2", len(r.Findings))
	}
	if r.TruncatedAt != 2 {
		t.Errorf("the report says it was cut at %d", r.TruncatedAt)
	}
	if !strings.Contains(r.Text(TextOptions{}), "the list stops at 2 findings") {
		t.Error("the text does not say the list was cut")
	}
}

// Two runs over the same bytes produce the same report, figure for figure and
// finding for finding. Without that a saved run could not be compared against a
// fresh one, and the demo seed could not be re-derived.
func TestTwoRunsAgree(t *testing.T) {
	truth := Policy{Mode: ModeHalfEven, Quantum: QuantumHundredth,
		Stage: StageAtTotal, Order: Inert, Alloc: AllocLastRow}
	src := fileFrom(t, truth, settlementDocs(t)...)
	a := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())
	b := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	if a.Text(TextOptions{Verbose: true}) != b.Text(TextOptions{Verbose: true}) {
		t.Fatal("two runs over the same bytes produced different reports")
	}
	if len(a.Findings) != len(b.Findings) {
		t.Fatalf("%d findings against %d", len(a.Findings), len(b.Findings))
	}
	for i := range a.Findings {
		if a.Findings[i] != b.Findings[i] {
			t.Fatalf("finding %d differs:\n%+v\n%+v", i+1, a.Findings[i], b.Findings[i])
		}
	}
}

// Findings come back in row order, and a finding about the whole run comes before
// one about a row, so the list reads down the file.
func TestFindingsAreInRowOrder(t *testing.T) {
	truth := Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert}
	src := fileFrom(t, truth, settlementDocs(t)...)
	r := Evaluate(src, "settlement.csv", testRules(), testCatalogue(), testSettings())

	last := -1
	for i, f := range r.Findings {
		if f.FindingNo != i+1 {
			t.Errorf("finding %d is numbered %d", i+1, f.FindingNo)
		}
		if f.Row < last {
			t.Errorf("finding %d is at row %d and the one before it was at %d", i+1, f.Row, last)
		}
		last = f.Row
	}
}

// The case this app is at its best on: a catalogue narrowed to one stage, and a
// document written to land on every boundary the modes disagree about. Everything
// is settled, nothing is left open, and the report says so.
//
// It is here because it is the ONLY shape in which that happens, and the
// honest-limits block says as much: on a real counterparty's file, with the whole
// catalogue in play, something is almost always left open.
func TestAFullySettledFileIsClean(t *testing.T) {
	// Six lines that separate all eight modes: a tie between an odd and an even
	// number of quanta, a tie the other way round, the same on the negative side,
	// a value below the midpoint and one above it.
	doc := document(t, "PIN-1",
		[4]string{"1", "0.015", "0", "0"},
		[4]string{"1", "0.025", "0", "0"},
		[4]string{"1", "-0.015", "0", "0"},
		[4]string{"1", "0.0124", "0", "0"},
		[4]string{"1", "-0.0124", "0", "0"},
		[4]string{"1", "0.0176", "0", "0"},
	)
	retired := []string{}
	for _, stage := range catalogueCodes[DimStage] {
		if stage != StagePerLine {
			retired = append(retired, "stage:"+stage)
		}
	}
	catalogue := testCatalogueWithout(retired...)

	truth := Policy{Mode: ModeHalfEven, Quantum: QuantumHundredth,
		Stage: StagePerLine, Order: Inert, Alloc: Inert}
	src := fileFrom(t, truth, doc)
	r := Evaluate(src, "pinned.csv", testRules(), catalogue, testSettings())

	if n := len(r.Verdict.Survivors); n != 1 {
		t.Fatalf("%d candidates survived, want exactly one; they are %v", n, r.Verdict.Survivors)
	}
	if r.Verdict.Survivors[0] != truth {
		t.Fatalf("the survivor is %s and the truth is %s", r.Verdict.Survivors[0], truth)
	}
	if !r.Clean() {
		t.Fatalf("a fully settled report is not clean; it has %v\n%s", codesOf(r), r.Text(TextOptions{}))
	}
	if r.OpenOrWrong() != 0 {
		t.Fatalf("%d findings are still open or unread", r.OpenOrWrong())
	}
	if hasCode(r, RuleUndetermined) || hasCode(r, RuleThinEvidence) || hasCode(r, RuleNoExactMatch) {
		t.Fatalf("a settled report carries an open finding: %v", codesOf(r))
	}
	if !strings.Contains(r.Text(TextOptions{}), "every figure is reproduced and nothing is left open") {
		t.Errorf("the text does not say the file is settled:\n%s", r.Text(TextOptions{}))
	}
}

// A file with a header and nothing else has nothing to replay. It is not clean,
// and nothing in the report is a statement about any figures.
func TestAFileWithNoDocuments(t *testing.T) {
	r := Evaluate(HeaderLine+"\n", "empty.csv", testRules(), testCatalogue(), testSettings())
	if r.DocumentCount != 0 || r.ObservationCount != 0 {
		t.Fatalf("read %d documents and %d figures out of a header", r.DocumentCount, r.ObservationCount)
	}
	if len(r.Verdict.Survivors) != 0 {
		t.Error("a file with no figures left survivors")
	}
	if hasCode(r, RuleDetermined) {
		t.Error("something was settled by a file with no figures")
	}
	if !strings.Contains(r.Text(TextOptions{}), "states none of the counterparty's figures") {
		t.Errorf("the text does not say the file states nothing:\n%s", r.Text(TextOptions{}))
	}
}

// Nothing at all is a degenerate input and produces the header finding rather
// than a verdict.
func TestAnEmptyFile(t *testing.T) {
	r := Evaluate("", "nothing.csv", testRules(), testCatalogue(), testSettings())
	if !hasCode(r, RuleNoHeader) {
		t.Fatalf("an empty file produced %v", codesOf(r))
	}
	if r.Clean() {
		t.Fatal("an empty file was reported as clean")
	}
}
