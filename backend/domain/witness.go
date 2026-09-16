package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Witness is a document whose answer would narrow, or settle, one dimension.
//
// It is the answer to the only useful question a reader has left once the report
// says a dimension is undetermined: what do I have to ask for, to settle it? A
// witness is printed as a file this app can read, so it can be pasted into a mail
// to the counterparty and the answer pasted back.
//
// What it claims is checked against EVERY surviving candidate, not against the
// two it was found from. [Witness.Answers] is the whole answer key: each figure
// the counterparty could send back, and every value of the dimension that is
// still possible if they send it. When each answer leaves exactly one value the
// witness settles the dimension and says so; when an answer leaves several it
// says that instead, because "this question settles the stage" and "this question
// halves the list" are different claims and printing the first one for the second
// is how a reader adopts a policy their own file refuted.
type Witness struct {
	// Dimension is the dimension the answer key is about.
	Dimension string
	// Rows is the probe written as a file: the header, then the lines, then the
	// total row, with the counterparty's columns left blank for them to fill in.
	Rows []string
	// Ask names the figure the counterparty is being asked for.
	Ask string
	// Answers is every figure a surviving candidate makes of that figure, in
	// ascending order, with the values each answer would leave standing.
	Answers []WitnessAnswer
	// Settles is true when every answer leaves exactly one value of the
	// dimension, so whatever the counterparty replies the dimension is settled.
	// When it is false the witness narrows and does not settle.
	Settles bool

	// doc is the probe itself. It is kept so that a test can replay the
	// survivors over the very document the witness prints, rather than over a
	// second copy of it built by reading the printed rows back -- which would
	// only prove that the printer and the reader agree.
	doc Document
	// lineIndex and field locate [Witness.Ask], for the same reason.
	lineIndex int
	field     string
}

// WitnessAnswer is one figure the counterparty could send back, and what would
// still be standing if they did.
type WitnessAnswer struct {
	// Figure is the answer.
	Figure Micros
	// Values are the values of the dimension carried by the survivors that
	// produce this figure, in catalogue order. [Inert] appears here when a
	// survivor that produces it is one the dimension cannot change at all.
	Values []string
	// Candidates is how many survivors produce it.
	Candidates int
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

// Verb is the word for what this witness does: it settles the dimension, or it
// narrows it. Nothing in this app prints "settle" for a question that does not.
func (w Witness) Verb() string {
	if w.Settles {
		return "settle"
	}
	return "narrow"
}

// AnswerText is the answer key in words: each figure the counterparty could send
// back, and what it would leave.
func (w Witness) AnswerText() string { return strings.Join(w.answerParts(), "; ") }

// WitnessAnswerChars is how much of an answer key a one-line finding carries.
//
// A key over a file that has settled nothing can run to a dozen figures, and a
// finding is one line. The finding therefore states as many answers as fit and
// says how many it did not state; the whole key is printed under the document in
// the verdict block, and is on the Witness for any interface that wants it.
const WitnessAnswerChars = 480

// AnswerTextWithin is the answer key trimmed to fit, with a count of what was
// left out. It never trims silently: a key that did not fit says so.
func (w Witness) AnswerTextWithin(limit int) string {
	parts := w.answerParts()
	if limit <= 0 {
		limit = WitnessAnswerChars
	}
	shown, used := []string{}, 0
	for i, part := range parts {
		if i > 0 && used+2+len(part) > limit {
			break
		}
		shown = append(shown, part)
		used += len(part) + 2
	}
	text := strings.Join(shown, "; ")
	if left := len(parts) - len(shown); left > 0 {
		text += fmt.Sprintf("; and %s, printed in full with the document below",
			plural(left, "more answer", "more answers"))
	}
	return text
}

func (w Witness) answerParts() []string {
	parts := make([]string, 0, len(w.Answers))
	for _, a := range w.Answers {
		verb := "leaves"
		if len(a.Values) == 1 {
			verb = "means"
		}
		parts = append(parts, fmt.Sprintf("%s %s %s", a.Figure.String(), verb, witnessValues(a.Values)))
	}
	return parts
}

// witnessValues renders the values one answer leaves. An [Inert] among them is
// written out rather than shown as a dash: the reader is being told that the
// answer is also consistent with a candidate the dimension cannot change, which
// is a sentence and not a symbol.
func witnessValues(values []string) string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == Inert {
			out = append(out, "a candidate it cannot change")
			continue
		}
		out = append(out, v)
	}
	return joinOr(out)
}

func joinOr(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " or " + items[1]
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

// findWitness looks for a document whose answer would narrow, or settle, one
// dimension across the whole surviving set.
//
// What it does NOT do is search forever. It tries a fixed, ordered catalogue of
// probe documents -- built to land exactly on the midpoints and to leave
// residuals, which is where candidates differ if they differ anywhere -- and
// stops at the first one that settles the dimension, or at the best one it found
// when the catalogue or the budget runs out. If it finds nothing it says so, and
// it says so as "this search did not find one" rather than "none exists",
// because those are different claims and only the first one is true.
//
// The search is over the survivors, all of them. An earlier version picked the
// two candidates that differed only in this dimension and reported the figures
// THEY disagree about, which is a true statement about two candidates and a
// false one about the dimension: other survivors carrying the same two values
// can produce either figure, and then the counterparty's answer settles nothing
// while the report says it settles the dimension.
//
// The genuinely impossible cases do not reach here at all: two candidates that
// differ only in a dimension that is inert for their stage are the same function,
// they were collapsed into one candidate before the replay began, and the report
// prints the proof of why instead of a witness.
func findWitness(survivors []Policy, dim string, order []string, budget int) (*Witness, int) {
	live := map[string]bool{}
	for _, p := range survivors {
		if v := p.Value(dim); v != Inert {
			live[v] = true
		}
	}
	if len(live) < 2 {
		// Fewer than two values of this dimension are standing, so there is
		// nothing for an answer to choose between.
		return nil, 0
	}
	if budget <= 0 {
		budget = DefaultWitnessBudget
	}

	rank := valueRank(order)
	ordered := repsFirst(survivors, dim)
	probes, exacts := probeDocuments(), probeExactDocuments()

	var best *Witness
	// bestBranch is the largest number of values any one answer of the best
	// witness so far leaves standing. Zero means nothing has been found, and one
	// means the dimension is settled, which is as good as a question gets.
	bestBranch := 0
	tried := 0
	for pi, doc := range probes {
		if tried >= budget {
			break
		}
		tried++
		w := answerKey(doc, exacts[pi], ordered, dim, rank, bestBranch)
		if w == nil {
			continue
		}
		best = w
		bestBranch = branchWidth(*w)
		if w.Settles {
			return best, tried
		}
	}
	return best, tried
}

// repsFirst puts one candidate per value of the dimension at the front of the
// list, in the order they were found.
//
// It changes no answer: an answer key is a grouping and does not depend on the
// order the candidates are read in. It changes the cost. The search abandons a
// probe as soon as every place on it has already lumped too many values into one
// answer to beat what has been found, and the candidates that spread the values
// out are the ones that decide that -- so replaying them first is what lets a
// hopeless probe be dropped after a handful of replays instead of after all of
// them.
func repsFirst(survivors []Policy, dim string) []Policy {
	seen := map[string]bool{}
	first := make([]Policy, 0, len(survivors))
	rest := make([]Policy, 0, len(survivors))
	for _, p := range survivors {
		v := p.Value(dim)
		if seen[v] {
			rest = append(rest, p)
			continue
		}
		seen[v] = true
		first = append(first, p)
	}
	return append(first, rest...)
}

// place is one figure of a probe document, and the answer key being built for it.
type place struct {
	lineIndex int
	field     string
	alive     bool
	widest    int
	figures   []Micros
	byFigure  map[Micros]*WitnessAnswer
}

// answerKey replays every survivor over one probe and returns the best answer
// key it carries, or nil when the probe narrows nothing or cannot beat the best
// found so far.
//
// The replay is incremental and gives up early. A place whose answers have
// already lumped target values together can never beat a witness that lumps
// target together, because adding candidates only ever merges values into
// answers; when every place on the probe is in that state the rest of the
// survivors are not replayed at all.
func answerKey(doc Document, ex exactDocument, survivors []Policy, dim string, rank map[string]int, target int) *Witness {
	places := []*place{}
	forEachPlace(doc, func(lineIndex int, field string) {
		places = append(places, &place{
			lineIndex: lineIndex, field: field, alive: true,
			byFigure: map[Micros]*WitnessAnswer{},
		})
	})
	all := map[string]bool{}
	liveValues := 0

	for _, p := range survivors {
		figures := replayExact(p, ex)
		if figures.Overflowed {
			// A probe that overflows for one candidate is dropped rather than
			// compared on a figure this app had to damage to carry.
			return nil
		}
		value := p.Value(dim)
		if !all[value] {
			all[value] = true
			if value != Inert {
				liveValues++
			}
		}
		alive := 0
		for _, pl := range places {
			if !pl.alive {
				continue
			}
			got, ok := figures.Figure(pl.lineIndex, pl.field)
			if !ok {
				pl.alive = false
				continue
			}
			answer, seen := pl.byFigure[got]
			if !seen {
				answer = &WitnessAnswer{Figure: got}
				pl.byFigure[got] = answer
				pl.figures = append(pl.figures, got)
			}
			answer.Candidates++
			if !containsString(answer.Values, value) {
				answer.Values = append(answer.Values, value)
				if len(answer.Values) > pl.widest {
					pl.widest = len(answer.Values)
				}
			}
			if target > 0 && pl.widest >= target {
				pl.alive = false
				continue
			}
			alive++
		}
		if alive == 0 {
			return nil
		}
	}

	// The place that leaves the fewest values under any one answer is the
	// question worth asking, and between two that are as good, the one with the
	// shorter answer key: a question whose key runs to a dozen figures is one a
	// reader has to work at. Ties go to the first in reading order, so the same
	// survivors always produce the same question.
	var chosen *place
	for _, pl := range places {
		if !pl.alive || len(pl.figures) < 2 {
			continue
		}
		if !narrowsLiveValues(pl, liveValues) {
			// The answers have to tell the dimension's own values apart. An
			// answer that leaves every value standing says nothing about this
			// dimension, and an answer that leaves only candidates the dimension
			// cannot change says something about the stage rather than about
			// this dimension -- neither is what this finding claims to offer.
			continue
		}
		if chosen == nil || pl.widest < chosen.widest ||
			(pl.widest == chosen.widest && len(pl.figures) < len(chosen.figures)) {
			chosen = pl
		}
	}
	if chosen != nil {

		pl := chosen
		sorted := append([]Micros(nil), pl.figures...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		answers := make([]WitnessAnswer, 0, len(sorted))
		for _, f := range sorted {
			a := *pl.byFigure[f]
			sortByRank(a.Values, rank)
			answers = append(answers, a)
		}
		return &Witness{
			Dimension: dim,
			Rows:      probeRows(doc),
			Ask:       placeLabel(doc, pl.lineIndex, pl.field),
			Answers:   answers,
			// Settled means every answer names one value: whatever the
			// counterparty replies, the dimension is decided or every candidate
			// still standing is refuted.
			Settles:   pl.widest == 1,
			doc:       doc,
			lineIndex: pl.lineIndex,
			field:     pl.field,
		}
	}
	return nil
}

// narrowsLiveValues reports whether some answer on this place would leave at
// least one, but not all, of the dimension's own values standing.
//
// "At least one" is what keeps an answer that leaves nothing but candidates the
// dimension cannot change from being offered as a question about the dimension:
// it would be a question about the stage.
func narrowsLiveValues(pl *place, liveValues int) bool {
	if liveValues < 2 {
		return false
	}
	for _, f := range pl.figures {
		live := 0
		for _, v := range pl.byFigure[f].Values {
			if v != Inert {
				live++
			}
		}
		if live > 0 && live < liveValues {
			return true
		}
	}
	return false
}

// answersValues is every value named anywhere in an answer key.
func answersValues(answers []WitnessAnswer) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, a := range answers {
		for _, v := range a.Values {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out
}

// branchWidth is the largest number of values any one answer leaves.
func branchWidth(w Witness) int {
	widest := 0
	for _, a := range w.Answers {
		if len(a.Values) > widest {
			widest = len(a.Values)
		}
	}
	return widest
}

// forEachPlace walks the figures of a document in reading order: line by line,
// then the document's own totals.
func forEachPlace(doc Document, fn func(lineIndex int, field string)) {
	for i := range doc.Lines {
		for _, field := range Fields {
			fn(i, field)
		}
	}
	for _, field := range Fields {
		fn(-1, field)
	}
}

// placeLabel names one figure of a document the way a report says it.
func placeLabel(doc Document, lineIndex int, field string) string {
	if lineIndex < 0 {
		return "the total row's " + FieldLabel(field)
	}
	return fmt.Sprintf("line %d's %s", doc.Lines[lineIndex].Number, FieldLabel(field))
}

// valueRank is the catalogue order of a dimension's values, so an answer key
// lists them the way every other part of the report does. A value the caller did
// not name -- [Inert] among them -- sorts after the ones it did.
func valueRank(order []string) map[string]int {
	rank := map[string]int{}
	for i, v := range order {
		rank[v] = i
	}
	return rank
}

func sortByRank(values []string, rank map[string]int) {
	sort.SliceStable(values, func(i, j int) bool {
		a, aok := rank[values[i]]
		b, bok := rank[values[j]]
		if aok && bok {
			return a < b
		}
		if aok != bok {
			return aok
		}
		return values[i] < values[j]
	})
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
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

var (
	probeCatalogue []Document
	probeExact     []exactDocument
)

// probeExactDocuments is the probe catalogue with each document's exact values
// worked out once. The search replays every survivor over every probe, and the
// exact values do not depend on the candidate, so working them out once per
// probe rather than once per replay is what keeps that affordable.
func probeExactDocuments() []exactDocument {
	if probeExact != nil {
		return probeExact
	}
	docs := probeDocuments()
	out := make([]exactDocument, len(docs))
	for i, doc := range docs {
		out[i] = newExactDocument(doc)
	}
	probeExact = out
	return probeExact
}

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
