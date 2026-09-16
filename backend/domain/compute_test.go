package domain

import "testing"

// line builds one line from the four numbers as a file would write them.
func line(t *testing.T, number int, qty, price, discount, tax string) Line {
	t.Helper()
	parse := func(s string) Micros {
		m, err := ParseMicros(s)
		if err != nil {
			t.Fatalf("ParseMicros(%q): %v", s, err)
		}
		return m
	}
	return Line{
		Number: number, RowNo: number + 1,
		Quantity: parse(qty), UnitPrice: parse(price),
		DiscountRatio: parse(discount), TaxRatio: parse(tax),
	}
}

func micros(t *testing.T, s string) Micros {
	t.Helper()
	m, err := ParseMicros(s)
	if err != nil {
		t.Fatalf("ParseMicros(%q): %v", s, err)
	}
	return m
}

// One line, worked out by hand, under every stage and every operand order.
//
//	quantity      3
//	unit price    19.99      so the base is            59.97
//	discount      0.125      so the net is             52.47375
//	tax           0.0825     so the gross is           56.80283437500
//	                         the base with tax on it   64.917525
//	                         the tax on the net        4.329084375
//	                         the tax on the base       4.947525
//
// Rounded to a hundredth, ties away from zero. Every number below can be checked
// on paper from those seven.
func TestStagesOnOneLine(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{line(t, 1, "3", "19.99", "0.125", "0.0825")}}

	tests := []struct {
		name            string
		policy          Policy
		net, tax, gross string
		why             string
	}{
		{
			name:   "per_line rounds the complete product once",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerLine, Order: Inert, Alloc: Inert},
			net:    "52.47", tax: "4.33", gross: "56.80",
			why: "52.47375 rounds to 52.47 and 56.80283... rounds to 56.80; the tax is the difference",
		},
		{
			name:   "after_discount taxes the ROUNDED net",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAfterDiscount, Order: OrderDiscountFirst, Alloc: Inert},
			net:    "52.47", tax: "4.33", gross: "56.80",
			why: "52.47 x 1.0825 is 56.798775, which rounds to 56.80",
		},
		{
			name:   "after_discount the other way round taxes first and then discounts the ROUNDED taxed amount",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAfterDiscount, Order: OrderTaxFirst, Alloc: Inert},
			net:    "52.47", tax: "4.34", gross: "56.81",
			why: "64.917525 rounds to 64.92, and 64.92 x 0.875 is exactly 56.805, which ties and goes away from zero",
		},
		{
			name:   "per_tax_component rounds the tax on the exact discounted base",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerTaxComponent, Order: OrderDiscountFirst, Alloc: Inert},
			net:    "52.47", tax: "4.33", gross: "56.80",
			why: "4.329084375 rounds to 4.33, and the gross is the net plus that",
		},
		{
			name:   "per_tax_component the other way round taxes the base before the discount",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StagePerTaxComponent, Order: OrderTaxFirst, Alloc: Inert},
			net:    "52.47", tax: "4.95", gross: "57.42",
			why: "4.947525 rounds to 4.95, which is the tax on 59.97 rather than on 52.47375",
		},
		{
			name:   "at_total rounds each document figure from its own exact sum",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageAtTotal, Order: Inert, Alloc: AllocLargestRemainder},
			net:    "52.47", tax: "4.33", gross: "56.80",
			why: "with one line the document figures are the line's, each rounded from its own exact value",
		},
		{
			name:   "none_until_end rounds the grand total and splits it, and the net lands a quantum away",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageNoneUntilEnd, Order: Inert, Alloc: AllocFirstRow},
			net:    "52.48", tax: "4.32", gross: "56.80",
			why: "the gross rounds to 56.80, which is one quantum more than 52.47 + 4.32; first_row gives that quantum to the net",
		},
		{
			name:   "none_until_end with the residual going to the biggest leftover instead",
			policy: Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth, Stage: StageNoneUntilEnd, Order: Inert, Alloc: AllocLargestRemainder},
			net:    "52.47", tax: "4.33", gross: "56.80",
			why: "the tax has 0.009084 left over and the net has 0.00375, so the spare quantum goes to the tax",
		},
	}

	for _, tc := range tests {
		f := Replay(tc.policy, doc)
		if f.Overflowed {
			t.Errorf("%s: overflowed", tc.name)
			continue
		}
		wantNet, wantTax, wantGross := micros(t, tc.net), micros(t, tc.tax), micros(t, tc.gross)
		if f.LineNet[0] != wantNet || f.LineTax[0] != wantTax || f.LineGross[0] != wantGross {
			t.Errorf("%s: line is %s / %s / %s, want %s / %s / %s (%s)",
				tc.name, f.LineNet[0], f.LineTax[0], f.LineGross[0],
				tc.net, tc.tax, tc.gross, tc.why)
		}
		if f.Net != wantNet || f.Tax != wantTax || f.Gross != wantGross {
			t.Errorf("%s: document is %s / %s / %s, want %s / %s / %s",
				tc.name, f.Net, f.Tax, f.Gross, tc.net, tc.tax, tc.gross)
		}
	}
}

// Every stage in the catalogue appears in the table above. A stage with no row
// would be a branch nothing exercises, which is how half-applied arithmetic gets
// shipped.
func TestEveryStageIsWorkedOut(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{line(t, 1, "3", "19.99", "0.125", "0.0825")}}
	seen := map[string]bool{}
	for _, stage := range catalogueCodes[DimStage] {
		orders := catalogueCodes[DimOrder]
		if !OrderIsLive(stage) {
			orders = []string{Inert}
		}
		allocs := catalogueCodes[DimAlloc]
		if !AllocIsLive(stage) {
			allocs = []string{Inert}
		}
		for _, order := range orders {
			for _, alloc := range allocs {
				f := Replay(Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
					Stage: stage, Order: order, Alloc: alloc}, doc)
				if f.Overflowed {
					t.Errorf("%s/%s/%s overflowed on a three-line-item document", stage, order, alloc)
				}
				seen[stage] = true
			}
		}
	}
	for _, stage := range catalogueCodes[DimStage] {
		if !seen[stage] {
			t.Errorf("stage %s was never replayed", stage)
		}
	}
}

// The three stages that round every line always foot: the document figures are
// the sums of the line figures, and the gross is the net plus the tax. The two
// that round a document figure on its own need not foot, and at_total in
// particular can state a net, a tax and a gross that do not add up -- which is a
// real thing a real file shows, and is why this app does not force it.
func TestFootingByStage(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{
		line(t, 1, "3", "19.99", "0.125", "0.0825"),
		line(t, 2, "7", "4.255", "0.05", "0.0825"),
		line(t, 3, "1", "0.125", "0", "0.0825"),
	}}
	for _, stage := range []string{StagePerLine, StageAfterDiscount, StagePerTaxComponent} {
		order := OrderDiscountFirst
		if !OrderIsLive(stage) {
			order = Inert
		}
		f := Replay(Policy{Mode: ModeHalfEven, Quantum: QuantumHundredth,
			Stage: stage, Order: order, Alloc: Inert}, doc)
		if got := sum(f.LineNet); got != f.Net {
			t.Errorf("%s: the line nets come to %s and the document net is %s", stage, got, f.Net)
		}
		if got := sum(f.LineTax); got != f.Tax {
			t.Errorf("%s: the line taxes come to %s and the document tax is %s", stage, got, f.Tax)
		}
		if got := sum(f.LineGross); got != f.Gross {
			t.Errorf("%s: the line grosses come to %s and the document gross is %s", stage, got, f.Gross)
		}
		if f.Net+f.Tax != f.Gross {
			t.Errorf("%s: %s + %s is not %s", stage, f.Net, f.Tax, f.Gross)
		}
	}
	// And the lines still add up to the document under the two stages that round
	// at the document level, because that is what the allocation is for.
	for _, stage := range []string{StageAtTotal, StageNoneUntilEnd} {
		for _, alloc := range catalogueCodes[DimAlloc] {
			f := Replay(Policy{Mode: ModeHalfEven, Quantum: QuantumHundredth,
				Stage: stage, Order: Inert, Alloc: alloc}, doc)
			if got := sum(f.LineNet); got != f.Net {
				t.Errorf("%s/%s: the line nets come to %s and the document net is %s",
					stage, alloc, got, f.Net)
			}
			if got := sum(f.LineGross); got != f.Gross {
				t.Errorf("%s/%s: the line grosses come to %s and the document gross is %s",
					stage, alloc, got, f.Gross)
			}
		}
	}
}

// at_total over three lines, worked out by hand, under each allocation. The
// three prices leave 0.006, 0.007 and 0.008 behind, the exact sum is 3.021 and
// rounds to 3.02, so two quanta have to be placed and the four rules place them
// four different ways.
func TestAtTotalAllocatesOverLines(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{
		line(t, 1, "1", "1.006", "0", "0"),
		line(t, 2, "1", "1.007", "0", "0"),
		line(t, 3, "1", "1.008", "0", "0"),
	}}
	tests := []struct {
		alloc string
		want  []string
	}{
		{AllocLargestRemainder, []string{"1.00", "1.01", "1.01"}},
		{AllocFirstRow, []string{"1.02", "1.00", "1.00"}},
		{AllocLastRow, []string{"1.00", "1.00", "1.02"}},
		{AllocRoundRobin, []string{"1.01", "1.01", "1.00"}},
	}
	for _, tc := range tests {
		f := Replay(Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
			Stage: StageAtTotal, Order: Inert, Alloc: tc.alloc}, doc)
		if f.Net != micros(t, "3.02") {
			t.Errorf("%s: the document net is %s, want 3.02", tc.alloc, f.Net)
		}
		for i, want := range tc.want {
			if f.LineNet[i] != micros(t, want) {
				t.Errorf("%s: line %d net is %s, want %s (whole answer %v)",
					tc.alloc, i+1, f.LineNet[i], want, f.LineNet)
			}
		}
	}
}

// Degenerate inputs produce a neutral answer, not a computed one. A document
// with no lines, a line of zero quantity and a line at a price of zero all come
// out as zero rather than as a panic or an invented figure.
func TestDegenerateDocuments(t *testing.T) {
	cases := []struct {
		name string
		doc  Document
	}{
		{"no lines at all", Document{Ref: "D"}},
		{"a line of nothing", Document{Ref: "D", Lines: []Line{line(t, 1, "0", "19.99", "0.125", "0.0825")}}},
		{"a line priced at nothing", Document{Ref: "D", Lines: []Line{line(t, 1, "3", "0", "0.125", "0.0825")}}},
		{"everything off", Document{Ref: "D", Lines: []Line{line(t, 1, "3", "19.99", "1", "0.0825")}}},
		{"no tax and no discount", Document{Ref: "D", Lines: []Line{line(t, 1, "3", "0", "0", "0")}}},
	}
	for _, tc := range cases {
		for _, stage := range catalogueCodes[DimStage] {
			order, alloc := Inert, Inert
			if OrderIsLive(stage) {
				order = OrderDiscountFirst
			}
			if AllocIsLive(stage) {
				alloc = AllocLargestRemainder
			}
			f := Replay(Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
				Stage: stage, Order: order, Alloc: alloc}, tc.doc)
			if f.Overflowed {
				t.Errorf("%s under %s: overflowed", tc.name, stage)
			}
			if f.Net != 0 || f.Tax != 0 || f.Gross != 0 {
				t.Errorf("%s under %s: the document is %s / %s / %s, want three zeroes",
					tc.name, stage, f.Net, f.Tax, f.Gross)
			}
		}
	}
}

// A figure larger than this app's integer amount is reported as too large rather
// than clipped. A clipped figure is a wrong number presented as a fact, and it
// would be compared against the counterparty's and quietly refute a candidate.
func TestOverflowIsReportedAndNotClipped(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{
		{Number: 1, Quantity: Micros(999_999_999_999_999_000), UnitPrice: Micros(999_999_999_999_999_000)},
	}}
	f := Replay(Policy{Mode: ModeHalfUp, Quantum: QuantumTenThousandth,
		Stage: StagePerLine, Order: Inert, Alloc: Inert}, doc)
	if !f.Overflowed {
		t.Fatalf("a product of a million million million was carried as %s", f.Gross)
	}
	if _, ok := f.Figure(0, FieldNet); ok {
		t.Fatal("an overflowed set of figures still offered a figure to compare")
	}
	if _, ok := f.Figure(-1, FieldGross); ok {
		t.Fatal("an overflowed set of figures still offered a document total")
	}
}

// Figure says no for a line that does not exist and for a column that is not one
// of the three, rather than returning a zero that would compare equal to a
// stated zero.
func TestFigureRefusesWhatItDoesNotHave(t *testing.T) {
	doc := Document{Ref: "D", Lines: []Line{line(t, 1, "1", "1", "0", "0")}}
	f := Replay(Policy{Mode: ModeHalfUp, Quantum: QuantumHundredth,
		Stage: StagePerLine, Order: Inert, Alloc: Inert}, doc)
	if _, ok := f.Figure(5, FieldNet); ok {
		t.Error("a line that does not exist produced a figure")
	}
	if _, ok := f.Figure(0, "profit"); ok {
		t.Error("a column that does not exist produced a figure")
	}
	if _, ok := f.Figure(-1, "profit"); ok {
		t.Error("a document column that does not exist produced a figure")
	}
}
