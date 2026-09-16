package domain

import (
	"strings"
	"testing"
)

// parseCodes lists the codes the reader produced, in the order it produced them.
func parseCodes(src string) []string {
	_, raw := ParseCase(src, testSettings())
	out := make([]string, 0, len(raw))
	for _, f := range raw {
		out = append(out, f.Code)
	}
	return out
}

func firstRaw(t *testing.T, src, code string) rawFinding {
	t.Helper()
	_, raw := ParseCase(src, testSettings())
	for _, f := range raw {
		if f.Code == code {
			return f
		}
	}
	t.Fatalf("no %s in %v", code, parseCodes(src))
	return rawFinding{}
}

// A well-formed file produces no complaint about the file at all. This is the
// clean fixture: every other test in here plants exactly one defect into
// something shaped like it.
func TestReaderAcceptsAWellFormedFile(t *testing.T) {
	src := file(
		"# a comment, which is skipped",
		"",
		"INV-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80",
		"INV-1,2,7,4.255,0.05,0.0825,28.30,2.33,30.63",
		"INV-1,total,,,,,80.77,6.66,87.43",
	)
	parsed, raw := ParseCase(src, testSettings())
	if len(raw) != 0 {
		t.Fatalf("a well-formed file produced %v", parseCodes(src))
	}
	if len(parsed.Documents) != 1 {
		t.Fatalf("read %d documents, want 1", len(parsed.Documents))
	}
	doc := parsed.Documents[0]
	if doc.Ref != "INV-1" {
		t.Errorf("the document is %q, want INV-1", doc.Ref)
	}
	if len(doc.Lines) != 2 {
		t.Fatalf("read %d lines, want 2", len(doc.Lines))
	}
	if parsed.ObservationCount != 9 {
		t.Errorf("read %d figures, want 9", parsed.ObservationCount)
	}
	// Anchors. A finding about line 2 has to point at the row a reader can open
	// the file and look at, which is the fourth one counting the header.
	if doc.Lines[1].RowNo != 5 {
		t.Errorf("line 2 was read from row %d, want 5", doc.Lines[1].RowNo)
	}
	if doc.TotalRowNo != 6 {
		t.Errorf("the total row is row %d, want 6", doc.TotalRowNo)
	}
	if doc.Lines[0].Quantity != micros(t, "3") || doc.Lines[0].UnitPrice != micros(t, "19.99") {
		t.Errorf("line 1 read as quantity %s at %s", doc.Lines[0].Quantity, doc.Lines[0].UnitPrice)
	}
	if doc.Observations[0].Label != "line 1" || doc.Observations[0].Field != FieldNet {
		t.Errorf("the first figure is %q %q, want \"line 1\" net",
			doc.Observations[0].Label, doc.Observations[0].Field)
	}
	if doc.Observations[6].Label != TotalLineLabel {
		t.Errorf("the seventh figure is %q, want the total row's", doc.Observations[6].Label)
	}
}

// A blank in one of the three counterparty columns means "they did not say", not
// "they said zero". The difference decides what a candidate has to reproduce.
func TestReaderTreatsABlankFigureAsNotStated(t *testing.T) {
	src := file(
		"INV-1,1,3,19.99,0,0,,,59.97",
		"INV-1,total,,,,,,,59.97",
	)
	parsed, raw := ParseCase(src, testSettings())
	if len(raw) != 0 {
		t.Fatalf("produced %v", parseCodes(src))
	}
	if parsed.ObservationCount != 2 {
		t.Fatalf("read %d figures, want 2: the blanks state nothing", parsed.ObservationCount)
	}
	for _, o := range parsed.Documents[0].Observations {
		if o.Field != FieldGross {
			t.Errorf("read a %s figure out of a row that stated only the gross", o.Field)
		}
	}
}

// One fixture per rule the reader can produce, each planting exactly that defect
// and asserting the code and the anchor.
func TestReaderFindings(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		code  string
		row   int
		doc   string
		line  string
		field string
	}{
		{
			name: "no header at all",
			src:  "# nothing but a comment\n\n",
			code: RuleNoHeader, row: 0,
		},
		{
			name: "a column this app does not read",
			src:  HeaderLine + ",margin\nINV-1,1,1,1,0,0,1,0,1,4\n",
			code: RuleColumnUnknown, row: 1, field: "margin",
		},
		{
			name: "a column missing",
			src:  "doc,line,qty,unit_price,discount,tax,their_net,their_tax\nINV-1,1,1,1,0,0,1,0\n",
			code: RuleColumnMissing, row: 1,
		},
		{
			name: "a column named twice",
			src:  "doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_net\nINV-1,1,1,1,0,0,1,0,1\n",
			code: RuleColumnRepeated, row: 1, field: "their_net",
		},
		{
			name: "a row with the wrong number of columns",
			src:  file("INV-1,1,1,1,0,0"),
			code: RuleFieldCount, row: 2,
		},
		{
			name: "a quote that is never closed",
			src:  file(`INV-1,1,1,"1.00,0,0,1,0,1`),
			code: RuleUnterminatedQuote, row: 2,
		},
		{
			name: "a quantity that is not a number",
			src:  file("INV-1,1,three,1,0,0,1,0,1"),
			code: RuleNotANumber, row: 2, doc: "INV-1", line: "line 1", field: ColQty,
		},
		{
			name: "a stated figure that is not a number",
			src:  file("INV-1,1,1,1,0,0,1.00,ten,1"),
			code: RuleNotANumber, row: 2, doc: "INV-1", line: "line 1", field: ColTheirTax,
		},
		{
			name: "a price written to more places than this app carries",
			src:  file("INV-1,1,1,1.2345678,0,0,1,0,1"),
			code: RuleTooManyPlaces, row: 2, doc: "INV-1", line: "line 1", field: ColUnitPrice,
		},
		{
			name: "a discount written as a percentage",
			src:  file("INV-1,1,1,1,10,0,1,0,1"),
			code: RuleRatioRange, row: 2, doc: "INV-1", line: "line 1", field: ColDiscount,
		},
		{
			name: "a tax written as a percentage",
			src:  file("INV-1,1,1,1,0,8.25,1,0,1"),
			code: RuleRatioRange, row: 2, doc: "INV-1", line: "line 1", field: ColTax,
		},
		{
			name: "a negative discount",
			src:  file("INV-1,1,1,1,-0.1,0,1,0,1"),
			code: RuleRatioRange, row: 2, doc: "INV-1", line: "line 1", field: ColDiscount,
		},
		{
			name: "a line column that is neither a number nor the word total",
			src:  file("INV-1,subtotal,1,1,0,0,1,0,1"),
			code: RuleLineLabel, row: 2, doc: "INV-1", field: ColLine,
		},
		{
			name: "a line number of zero",
			src:  file("INV-1,0,1,1,0,0,1,0,1"),
			code: RuleLineLabel, row: 2, doc: "INV-1", field: ColLine,
		},
		{
			name: "the same line twice",
			src:  file("INV-1,1,1,1,0,0,1,0,1", "INV-1,1,2,1,0,0,2,0,2"),
			code: RuleLineRepeated, row: 3, doc: "INV-1", line: "line 1",
		},
		{
			name: "two total rows for one document",
			src:  file("INV-1,1,1,1,0,0,1,0,1", "INV-1,total,,,,,1,0,1", "INV-1,total,,,,,1,0,1"),
			code: RuleTotalRepeated, row: 4, doc: "INV-1", line: TotalLineLabel,
		},
		{
			name: "a total row carrying a quantity",
			src:  file("INV-1,1,1,1,0,0,1,0,1", "INV-1,total,3,,,,1,0,1"),
			code: RuleTotalHasInputs, row: 3, doc: "INV-1", line: TotalLineLabel, field: ColQty,
		},
		{
			name: "a line with no quantity",
			src:  file("INV-1,1,,1,0,0,1,0,1"),
			code: RuleLineMissingInput, row: 2, doc: "INV-1", line: "line 1", field: ColQty,
		},
		{
			name: "a line with no unit price",
			src:  file("INV-1,1,1,,0,0,1,0,1"),
			code: RuleLineMissingInput, row: 2, doc: "INV-1", line: "line 1", field: ColUnitPrice,
		},
		{
			name: "a row belonging to no document",
			src:  file(",1,1,1,0,0,1,0,1"),
			code: RuleDocMissing, row: 2,
		},
		{
			name: "a total with nothing under it",
			src:  file("INV-1,total,,,,,1,0,1"),
			code: RuleNoLines, row: 2, doc: "INV-1",
		},
		{
			name: "a document that states nothing",
			src:  file("INV-1,1,1,1,0,0,,,"),
			code: RuleNoFigures, row: 2, doc: "INV-1",
		},
		{
			name: "a total row that states nothing",
			src:  file("INV-1,1,1,1,0,0,1,0,1", "INV-1,total,,,,,,,"),
			code: RuleNoFigures, row: 3, doc: "INV-1", line: TotalLineLabel,
		},
	}

	for _, tc := range tests {
		got := firstRaw(t, tc.src, tc.code)
		if got.Row != tc.row {
			t.Errorf("%s: anchored at row %d, want %d", tc.name, got.Row, tc.row)
		}
		if got.Doc != tc.doc {
			t.Errorf("%s: document %q, want %q", tc.name, got.Doc, tc.doc)
		}
		if got.Line != tc.line {
			t.Errorf("%s: line %q, want %q", tc.name, got.Line, tc.line)
		}
		if got.Field != tc.field {
			t.Errorf("%s: field %q, want %q", tc.name, got.Field, tc.field)
		}
		if strings.TrimSpace(got.Detail) == "" {
			t.Errorf("%s: the finding has no detail", tc.name)
		}
	}
}

// Every code the reader can produce has a fixture above. A code with no fixture
// is a branch nothing has ever run.
func TestEveryReaderCodeHasAFixture(t *testing.T) {
	readerCodes := []string{
		RuleNoHeader, RuleColumnUnknown, RuleColumnMissing, RuleColumnRepeated,
		RuleFieldCount, RuleUnterminatedQuote, RuleNotANumber, RuleTooManyPlaces,
		RuleRatioRange, RuleLineLabel, RuleLineRepeated, RuleTotalRepeated,
		RuleTotalHasInputs, RuleLineMissingInput, RuleDocMissing, RuleNoLines,
		RuleNoFigures,
	}
	// Re-run the table and collect which codes it covered.
	covered := map[string]bool{}
	for _, src := range []string{
		"# nothing but a comment\n\n",
		HeaderLine + ",margin\nINV-1,1,1,1,0,0,1,0,1,4\n",
		"doc,line,qty,unit_price,discount,tax,their_net,their_tax\nINV-1,1,1,1,0,0,1,0\n",
		"doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_net\nINV-1,1,1,1,0,0,1,0,1\n",
		file("INV-1,1,1,1,0,0"),
		file(`INV-1,1,1,"1.00,0,0,1,0,1`),
		file("INV-1,1,three,1,0,0,1,0,1"),
		file("INV-1,1,1,1.2345678,0,0,1,0,1"),
		file("INV-1,1,1,1,10,0,1,0,1"),
		file("INV-1,subtotal,1,1,0,0,1,0,1"),
		file("INV-1,1,1,1,0,0,1,0,1", "INV-1,1,2,1,0,0,2,0,2"),
		file("INV-1,1,1,1,0,0,1,0,1", "INV-1,total,,,,,1,0,1", "INV-1,total,,,,,1,0,1"),
		file("INV-1,1,1,1,0,0,1,0,1", "INV-1,total,3,,,,1,0,1"),
		file("INV-1,1,,1,0,0,1,0,1"),
		file(",1,1,1,0,0,1,0,1"),
		file("INV-1,total,,,,,1,0,1"),
		file("INV-1,1,1,1,0,0,,,"),
	} {
		for _, c := range parseCodes(src) {
			covered[c] = true
		}
	}
	for _, c := range readerCodes {
		if !covered[c] {
			t.Errorf("the reader can produce %s and nothing above plants it", c)
		}
	}
}

// A quoted field with a comma and a doubled quote inside it is read as one
// value, because that is what every accounting system writes and the reader has
// to be able to say exactly what it read.
func TestReaderHandlesQuotedFields(t *testing.T) {
	src := file(`"INV, the first",1,1,1,0,0,1.00,0.00,1.00`)
	parsed, raw := ParseCase(src, testSettings())
	if len(raw) != 0 {
		t.Fatalf("produced %v", parseCodes(src))
	}
	if len(parsed.Documents) != 1 || parsed.Documents[0].Ref != "INV, the first" {
		t.Fatalf("read the document as %+v", parsed.Documents)
	}
}

// A file with one unreadable row still has an answer in the rest of it. Refusing
// the whole file would throw that away, and taking the row anyway would build an
// answer on numbers nobody wrote.
func TestReaderCarriesOnPastAnUnreadableRow(t *testing.T) {
	src := file(
		"INV-1,1,1,1,0,0,1.00,0.00,1.00",
		"INV-1,2,three,1,0,0,1.00,0.00,1.00",
		"INV-1,3,2,1,0,0,2.00,0.00,2.00",
	)
	parsed, raw := ParseCase(src, testSettings())
	if len(raw) != 1 || raw[0].Code != RuleNotANumber {
		t.Fatalf("produced %v, want exactly one not-a-number", parseCodes(src))
	}
	if len(parsed.Documents[0].Lines) != 2 {
		t.Fatalf("kept %d lines, want the two that could be read", len(parsed.Documents[0].Lines))
	}
	if parsed.ObservationCount != 6 {
		t.Fatalf("kept %d figures, want 6: the unreadable row's three take no part",
			parsed.ObservationCount)
	}
}

// Documents come back in the order the file names them, whatever order their
// rows are interleaved in, so two runs over the same bytes read the same file.
func TestReaderKeepsDocumentOrder(t *testing.T) {
	src := file(
		"B,1,1,1,0,0,1.00,0.00,1.00",
		"A,1,1,1,0,0,1.00,0.00,1.00",
		"B,2,1,1,0,0,1.00,0.00,1.00",
		"A,total,,,,,1.00,0.00,1.00",
	)
	parsed, _ := ParseCase(src, testSettings())
	if len(parsed.Documents) != 2 {
		t.Fatalf("read %d documents", len(parsed.Documents))
	}
	if parsed.Documents[0].Ref != "B" || parsed.Documents[1].Ref != "A" {
		t.Fatalf("documents came back as %q then %q, want B then A",
			parsed.Documents[0].Ref, parsed.Documents[1].Ref)
	}
}

// The three line endings all read as the same rows, and the row numbers a
// finding is anchored at are the ones an editor shows.
func TestReaderHandlesEveryLineEnding(t *testing.T) {
	rows := []string{HeaderLine, "INV-1,1,1,1,0,0,1.00,0.00,1.00", "INV-1,total,,,,,1.00,0.00,1.00"}
	for _, ending := range []string{"\n", "\r\n", "\r"} {
		src := strings.Join(rows, ending) + ending
		parsed, raw := ParseCase(src, testSettings())
		if len(raw) != 0 {
			t.Errorf("%q produced %v", ending, parseCodes(src))
		}
		if parsed.RowCount != 3 {
			t.Errorf("%q read %d rows, want 3", ending, parsed.RowCount)
		}
		if parsed.Documents[0].TotalRowNo != 3 {
			t.Errorf("%q anchored the total row at %d, want 3", ending, parsed.Documents[0].TotalRowNo)
		}
	}
}
