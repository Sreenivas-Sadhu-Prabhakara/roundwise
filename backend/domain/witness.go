package domain

import (
	"fmt"
	"strings"
)

// Witness is a document that would tell two surviving candidates apart.
//
// It is the answer to the only useful question a reader has left once the report
// says a dimension is undetermined: what do I have to ask for, to settle it? A
// witness is printed as a file this app can read, so it can be pasted into a mail
// to the counterparty and the answer pasted back.
type Witness struct {
	// A and B are the two candidates the witness separates.
	A, B Policy
	// AValueName and BValueName are their values on the dimension in question.
	AValueName, BValueName string
	// Rows is the probe written as a file: the header, then the lines, then the
	// total row, with the counterparty's columns left blank for them to fill in.
	Rows []string
	// Ask names the figure the two candidates disagree about.
	Ask string
	// AFigure and BFigure are what each of them makes of that figure.
	AFigure, BFigure Micros

	// doc is the probe itself. It is kept so that a test can replay the two
	// candidates over the very document the witness prints, rather than over a
	// second copy of it built by reading the printed rows back -- which would
	// only prove that the printer and the reader agree.
	doc Document
}

// FileText is the witness as a file, ready to be saved or pasted.
func (w Witness) FileText() string { return strings.Join(w.Rows, "\n") + "\n" }

// LineRows is the witness's line rows on one line, for the place a report has
// room to quote only one. It leaves out the header, which is the same every
// time, and the total row, which states nothing.
func (w Witness) LineRows() string {
	if len(w.Rows) < 3 {
		return strings.Join(w.Rows, " ; ")
	}
	return strings.Join(w.Rows[1:len(w.Rows)-1], " ; ")
}

// findWitness looks for a document that tells two of the surviving values of one
// dimension apart.
//
// What it does NOT do is search forever. It tries a fixed, ordered catalogue of
// probe documents -- built to land exactly on the midpoints and to leave
// residuals, which is where candidates differ if they differ anywhere -- and
// stops at the first one that separates the pair or when the budget runs out. If
// it finds nothing it says so, and it says so as "this search did not find one"
// rather than "none exists", because those are different claims and only the
// first one is true.
//
// The genuinely impossible cases do not reach here at all: two candidates that
// differ only in a dimension that is inert for their stage are the same function,
// they were collapsed into one candidate before the replay began, and the report
// prints the proof of why instead of a witness.
func findWitness(survivors []Policy, dim string, budget int) (*Witness, int) {
	a, b, ok := pickPair(survivors, dim)
	if !ok {
		return nil, 0
	}
	if budget <= 0 {
		budget = DefaultWitnessBudget
	}

	probes := probeDocuments()
	tried := 0
	for _, doc := range probes {
		if tried >= budget {
			break
		}
		tried++
		fa := Replay(a, doc)
		fb := Replay(b, doc)
		if fa.Overflowed || fb.Overflowed {
			continue
		}
		if where, av, bv, differ := firstDifference(doc, fa, fb); differ {
			return &Witness{
				A: a, B: b,
				AValueName: a.Value(dim), BValueName: b.Value(dim),
				Rows:    probeRows(doc),
				Ask:     where,
				AFigure: av, BFigure: bv,
				doc: doc,
			}, tried
		}
	}
	return nil, tried
}

// pickPair chooses which two survivors to separate: two that take different
// values on the dimension and agree on as much else as possible, so that the
// witness is about that dimension and not about four things at once.
func pickPair(survivors []Policy, dim string) (Policy, Policy, bool) {
	bestA, bestB, bestDistance := Policy{}, Policy{}, -1
	for i := 0; i < len(survivors); i++ {
		for j := i + 1; j < len(survivors); j++ {
			a, b := survivors[i], survivors[j]
			if a.Value(dim) == b.Value(dim) || a.Value(dim) == Inert || b.Value(dim) == Inert {
				continue
			}
			d := 0
			for _, other := range Dimensions {
				if other != dim && a.Value(other) != b.Value(other) {
					d++
				}
			}
			if bestDistance < 0 || d < bestDistance {
				bestA, bestB, bestDistance = a, b, d
				if d == 0 {
					return bestA, bestB, true
				}
			}
		}
	}
	return bestA, bestB, bestDistance >= 0
}

// firstDifference is the first figure, in reading order, that two candidates
// disagree about: line by line, then the document's own totals.
func firstDifference(doc Document, a, b Figures) (string, Micros, Micros, bool) {
	for i, line := range doc.Lines {
		for _, field := range Fields {
			av, aok := a.Figure(i, field)
			bv, bok := b.Figure(i, field)
			if aok && bok && av != bv {
				return fmt.Sprintf("line %d's %s", line.Number, FieldLabel(field)), av, bv, true
			}
		}
	}
	for _, field := range Fields {
		av, aok := a.Figure(-1, field)
		bv, bok := b.Figure(-1, field)
		if aok && bok && av != bv {
			return "the total row's " + FieldLabel(field), av, bv, true
		}
	}
	return "", 0, 0, false
}

// probeRows writes a probe document as a file, with the counterparty's three
// columns left blank: those are the figures being asked for.
func probeRows(doc Document) []string {
	rows := []string{HeaderLine}
	for _, l := range doc.Lines {
		rows = append(rows, strings.Join([]string{
			doc.Ref, fmt.Sprintf("%d", l.Number),
			l.Quantity.Format(0), l.UnitPrice.Format(2),
			l.DiscountRatio.Format(0), l.TaxRatio.Format(0),
			"", "", "",
		}, ","))
	}
	rows = append(rows, doc.Ref+","+TotalLineLabel+",,,,,,,")
	return rows
}

// --- the probe catalogue ---------------------------------------------------
//
// The catalogue is fixed and ordered, so the same undetermined dimension always
// produces the same witness: a report that suggested a different question every
// time it was run would be a report nobody could act on.
//
// The numbers in it are chosen, not random. A rounding mode only shows itself at
// an exact midpoint, so the prices below are the ones whose products land exactly
// on one: a half of a hundredth, a half of a thousandth, a half of a unit. A
// residual allocation only shows itself when a rounded total and the sum of the
// rounded parts differ, which needs at least two lines that each leave a part of
// a quantum behind, so the two-line and three-line probes come after the
// one-line ones and exist for that.

var probeCatalogue []Document

func probeDocuments() []Document {
	if probeCatalogue != nil {
		return probeCatalogue
	}
	prices := []string{
		"0.005", "0.015", "0.025", "0.045", "0.125", "0.105",
		"1.005", "1.015", "2.675", "0.5", "5", "3.3333", "7.7777",
		"0.0005", "0.00005",
	}
	quantities := []string{"1", "2", "3", "7"}
	discounts := []string{"0", "0.05", "0.1", "0.125", "0.3333"}
	taxes := []string{"0", "0.05", "0.0825", "0.1", "0.19"}

	docs := []Document{}
	add := func(lines [][4]string) {
		// A probe whose literals this app cannot read is dropped rather than
		// turned into a document of zeroes. A document of zeroes separates
		// nothing, so it would make the search quietly weaker instead of
		// visibly broken; the count of probes tried, which every report prints,
		// then says how much of the catalogue was actually usable.
		doc, ok := probeDoc(lines)
		if ok {
			docs = append(docs, doc)
		}
	}
	for _, price := range prices {
		for _, qty := range quantities {
			for _, d := range discounts {
				for _, t := range taxes {
					add([][4]string{{qty, price, d, t}})
				}
			}
		}
	}
	// Two and three lines, for the dimensions that need a residual to exist
	// before they can say anything at all.
	pairPrices := [][2]string{
		{"0.005", "0.005"}, {"0.005", "0.015"}, {"0.015", "0.025"},
		{"1.005", "2.675"}, {"0.125", "0.375"}, {"3.3333", "7.7777"},
		{"0.045", "0.055"}, {"0.105", "0.205"},
	}
	for _, pair := range pairPrices {
		for _, d := range discounts {
			for _, t := range taxes {
				add([][4]string{
					{"1", pair[0], d, t},
					{"1", pair[1], d, t},
				})
				add([][4]string{
					{"1", pair[0], d, t},
					{"1", pair[1], d, t},
					{"1", pair[0], d, t},
				})
			}
		}
	}
	probeCatalogue = docs
	return probeCatalogue
}

// probeDocName is the reference a probe document carries. It is not a document
// anybody has: it is the one being asked for.
const probeDocName = "WITNESS"

func probeDoc(lines [][4]string) (Document, bool) {
	doc := Document{Ref: probeDocName}
	for i, l := range lines {
		values := [4]Micros{}
		for j, raw := range l {
			v, err := ParseMicros(raw)
			if err != nil {
				return Document{}, false
			}
			values[j] = v
		}
		doc.Lines = append(doc.Lines, Line{
			Number: i + 1, Quantity: values[0], UnitPrice: values[1],
			DiscountRatio: values[2], TaxRatio: values[3],
		})
	}
	return doc, true
}
