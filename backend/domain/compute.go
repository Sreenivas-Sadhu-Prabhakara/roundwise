package domain

import "math/big"

// The three figures a document can state, per line and in total.
const (
	// FieldNet is the amount after the discount and before the tax.
	FieldNet = "net"
	// FieldTax is the tax amount.
	FieldTax = "tax"
	// FieldGross is the amount after the discount and the tax.
	FieldGross = "gross"
)

// Fields in the order a report prints them.
var Fields = []string{FieldNet, FieldTax, FieldGross}

// FieldLabel is the field in the words the input file's header uses.
func FieldLabel(field string) string {
	switch field {
	case FieldNet:
		return "their_net"
	case FieldTax:
		return "their_tax"
	case FieldGross:
		return "their_gross"
	}
	return field
}

// Line is one line of one document as the input file wrote it: what the line is
// for, and the four numbers the arithmetic starts from.
type Line struct {
	// Number is the line number the file gave it.
	Number int
	// RowNo is the physical row of the input file this line was read from, so a
	// finding about it can be anchored where the reader can see it.
	RowNo int
	// Excerpt is that row as it was written.
	Excerpt string

	Quantity      Micros
	UnitPrice     Micros
	DiscountRatio Micros
	TaxRatio      Micros
}

// Document is one invoice, settlement or remittance: its lines, and the figures
// the counterparty stated for it.
type Document struct {
	Ref          string
	RowNo        int
	Lines        []Line
	TotalRowNo   int
	TotalExcerpt string
	// Observations are every figure the counterparty supplied, line-level and
	// document-level, in file order.
	Observations []Observation
}

// Observation is one figure the counterparty stated, and where in the input file
// it was stated.
//
// It is what a candidate policy is tested against: the replay computes the same
// figure and the two are compared as integers, exactly. An observation is also
// the anchor of every finding about it, which is why it carries the row and the
// text of the row rather than only the number.
type Observation struct {
	// LineIndex is the index into the document's lines, or -1 for a figure the
	// document stated about itself.
	LineIndex int
	Field     string
	Value     Micros
	RowNo     int
	Excerpt   string
	// Label is how a report names the place: "line 2", or "total".
	Label string
}

// exactLine holds one line's five exact values, as numerators over
// [ExactDenominator]. They do not depend on the policy, so they are worked out
// once per line and then reused by every candidate: that is what keeps a replay
// of five hundred and twenty candidates over a real settlement file quick.
type exactLine struct {
	// net is quantity x price x (1 - discount).
	net *big.Int
	// gross is quantity x price x (1 - discount) x (1 + tax).
	gross *big.Int
	// taxed is quantity x price x (1 + tax): the base with the tax on it and the
	// discount not yet taken off, which is what the other operand order needs.
	taxed *big.Int
	// taxOnNet is gross - net: the tax as it falls on the discounted amount.
	taxOnNet *big.Int
	// taxOnBase is quantity x price x tax: the tax as it falls on the amount
	// before the discount.
	taxOnBase *big.Int
	// The two scalars themselves, as integer counts of millionths: one minus the
	// discount ratio, and one plus the tax ratio. The two stages that round
	// between the multiplications need to apply the second factor to a figure
	// that has already been rounded, so they need the factor and not only the
	// product it would have made.
	discountFactor *big.Int
	taxFactor      *big.Int
}

// exactDocument is a document with its lines' exact values and their sums
// already worked out.
type exactDocument struct {
	lines    []exactLine
	sumNet   *big.Int
	sumGross *big.Int
	sumTax   *big.Int
}

var (
	bigMicroScale = big.NewInt(MicroScale)
)

// newExactDocument works out every line's exact value, once.
func newExactDocument(doc Document) exactDocument {
	out := exactDocument{
		lines:    make([]exactLine, len(doc.Lines)),
		sumNet:   new(big.Int),
		sumGross: new(big.Int),
		sumTax:   new(big.Int),
	}
	for i, l := range doc.Lines {
		base := new(big.Int).Mul(big.NewInt(int64(l.Quantity)), big.NewInt(int64(l.UnitPrice)))
		discountFactor := new(big.Int).Sub(bigMicroScale, big.NewInt(int64(l.DiscountRatio)))
		taxFactor := new(big.Int).Add(bigMicroScale, big.NewInt(int64(l.TaxRatio)))

		e := exactLine{}
		// net = base * (1 - d), as a numerator over 10^24: the base sits over
		// 10^12, one more factor of 10^6 comes from the discount, and the last
		// 10^6 is the factor the tax would have contributed.
		e.net = new(big.Int).Mul(base, discountFactor)
		e.net.Mul(e.net, bigMicroScale)
		e.gross = new(big.Int).Mul(base, discountFactor)
		e.gross.Mul(e.gross, taxFactor)
		e.taxed = new(big.Int).Mul(base, taxFactor)
		e.taxed.Mul(e.taxed, bigMicroScale)
		e.taxOnNet = new(big.Int).Sub(e.gross, e.net)
		e.taxOnBase = new(big.Int).Mul(base, big.NewInt(int64(l.TaxRatio)))
		e.taxOnBase.Mul(e.taxOnBase, bigMicroScale)
		e.discountFactor = discountFactor
		e.taxFactor = taxFactor

		out.lines[i] = e
		out.sumNet.Add(out.sumNet, e.net)
		out.sumGross.Add(out.sumGross, e.gross)
		out.sumTax.Add(out.sumTax, e.taxOnNet)
	}
	return out
}

// Figures is what one candidate policy says a document's numbers are.
//
// Every figure is a whole number of the policy's quantum, and the line figures
// always add up to the document figures, because a set of figures that does not
// add up is not a thing any settlement system would have produced.
type Figures struct {
	LineNet   []Micros
	LineTax   []Micros
	LineGross []Micros
	Net       Micros
	Tax       Micros
	Gross     Micros
	// Overflowed is true when a figure came out too large to hold in this app's
	// integer amount. The replay then declines to compare it rather than
	// comparing a number it had to damage to carry.
	Overflowed bool
}

// Figure returns one of the nine figures by field and line index, and whether
// the document has it at all.
func (f Figures) Figure(lineIndex int, field string) (Micros, bool) {
	if f.Overflowed {
		return 0, false
	}
	if lineIndex < 0 {
		switch field {
		case FieldNet:
			return f.Net, true
		case FieldTax:
			return f.Tax, true
		case FieldGross:
			return f.Gross, true
		}
		return 0, false
	}
	var from []Micros
	switch field {
	case FieldNet:
		from = f.LineNet
	case FieldTax:
		from = f.LineTax
	case FieldGross:
		from = f.LineGross
	default:
		return 0, false
	}
	if lineIndex >= len(from) {
		return 0, false
	}
	return from[lineIndex], true
}

// Replay computes what one policy says a document's figures are.
//
// The five stages are five different places to put the rounding, and each one is
// written out below rather than folded into a shared loop with flags, because
// the difference between them is the whole subject and a reader has to be able
// to see it.
func Replay(policy Policy, doc Document) Figures {
	return replayExact(policy, newExactDocument(doc))
}

func replayExact(policy Policy, ex exactDocument) Figures {
	n := len(ex.lines)
	divisor := new(big.Int).Mul(big.NewInt(int64(policy.Quantum)), microToExact)
	mode := policy.Mode

	netSteps := make([]*big.Int, n)
	taxSteps := make([]*big.Int, n)
	grossSteps := make([]*big.Int, n)
	totalNet, totalTax, totalGross := new(big.Int), new(big.Int), new(big.Int)

	switch policy.Stage {
	case StageAfterDiscount:
		// Rounding sits between the discount and the tax, so which of the two is
		// applied first changes what the second one is applied to.
		for i, e := range ex.lines {
			if policy.Order == OrderTaxFirst {
				taxed := quantise(e.taxed, divisor, mode)
				// The discount then falls on the ROUNDED taxed amount. The
				// division by a million is exact: a rounded value is a whole
				// number of quanta and the finest quantum is a hundred micros.
				grossExact := new(big.Int).Mul(taxed, e.discountFactor)
				grossExact.Quo(grossExact, bigMicroScale)
				grossSteps[i] = quantiseSteps(grossExact, divisor, mode)
			} else {
				net := quantise(e.net, divisor, mode)
				grossExact := new(big.Int).Mul(net, e.taxFactor)
				grossExact.Quo(grossExact, bigMicroScale)
				grossSteps[i] = quantiseSteps(grossExact, divisor, mode)
			}
			netSteps[i] = quantiseSteps(e.net, divisor, mode)
			taxSteps[i] = new(big.Int).Sub(grossSteps[i], netSteps[i])
		}
		sumInto(totalNet, netSteps)
		sumInto(totalTax, taxSteps)
		sumInto(totalGross, grossSteps)

	case StagePerTaxComponent:
		// The tax is rounded on its own rather than fallen out of the difference
		// between two rounded figures, so what it is a percentage OF is visible.
		for i, e := range ex.lines {
			netSteps[i] = quantiseSteps(e.net, divisor, mode)
			if policy.Order == OrderTaxFirst {
				taxSteps[i] = quantiseSteps(e.taxOnBase, divisor, mode)
			} else {
				taxSteps[i] = quantiseSteps(e.taxOnNet, divisor, mode)
			}
			grossSteps[i] = new(big.Int).Add(netSteps[i], taxSteps[i])
		}
		sumInto(totalNet, netSteps)
		sumInto(totalTax, taxSteps)
		sumInto(totalGross, grossSteps)

	case StageAtTotal:
		// Nothing is rounded per line. Each document figure is rounded once from
		// its own exact sum, and the line figures are what allocating those
		// document figures back over the lines produces -- which is where the
		// residual, and the dimension that decides what happens to it, comes in.
		totalNet = quantiseSteps(ex.sumNet, divisor, mode)
		totalTax = quantiseSteps(ex.sumTax, divisor, mode)
		totalGross = quantiseSteps(ex.sumGross, divisor, mode)
		netSteps = allocate(totalNet, fieldOf(ex, FieldNet), divisor, policy.Alloc)
		taxSteps = allocate(totalTax, fieldOf(ex, FieldTax), divisor, policy.Alloc)
		grossSteps = allocate(totalGross, fieldOf(ex, FieldGross), divisor, policy.Alloc)

	case StageNoneUntilEnd:
		// One figure is rounded for the whole document: the grand total. The net
		// total and the tax total are what splitting that one rounded figure
		// between them gives, so neither of them is rounded in its own right and
		// either can sit a quantum away from where rounding it would have put it.
		totalGross = quantiseSteps(ex.sumGross, divisor, mode)
		split := allocate(totalGross, []*big.Int{ex.sumNet, ex.sumTax}, divisor, policy.Alloc)
		totalNet, totalTax = split[0], split[1]
		netSteps = allocate(totalNet, fieldOf(ex, FieldNet), divisor, policy.Alloc)
		taxSteps = allocate(totalTax, fieldOf(ex, FieldTax), divisor, policy.Alloc)
		grossSteps = allocate(totalGross, fieldOf(ex, FieldGross), divisor, policy.Alloc)

	default: // StagePerLine
		// Each line is rounded once, from the complete product. The discount and
		// the tax are multiplied together before anything rounds, which is why
		// the operand order cannot be seen from a file produced this way.
		for i, e := range ex.lines {
			netSteps[i] = quantiseSteps(e.net, divisor, mode)
			grossSteps[i] = quantiseSteps(e.gross, divisor, mode)
			taxSteps[i] = new(big.Int).Sub(grossSteps[i], netSteps[i])
		}
		sumInto(totalNet, netSteps)
		sumInto(totalTax, taxSteps)
		sumInto(totalGross, grossSteps)
	}

	out := Figures{
		LineNet:   make([]Micros, n),
		LineTax:   make([]Micros, n),
		LineGross: make([]Micros, n),
	}
	ok := true
	for i := 0; i < n; i++ {
		out.LineNet[i], ok = stepsToMicros(netSteps[i], policy.Quantum, ok)
		out.LineTax[i], ok = stepsToMicros(taxSteps[i], policy.Quantum, ok)
		out.LineGross[i], ok = stepsToMicros(grossSteps[i], policy.Quantum, ok)
	}
	out.Net, ok = stepsToMicros(totalNet, policy.Quantum, ok)
	out.Tax, ok = stepsToMicros(totalTax, policy.Quantum, ok)
	out.Gross, ok = stepsToMicros(totalGross, policy.Quantum, ok)
	out.Overflowed = !ok
	return out
}

func fieldOf(ex exactDocument, field string) []*big.Int {
	out := make([]*big.Int, len(ex.lines))
	for i, e := range ex.lines {
		switch field {
		case FieldNet:
			out[i] = e.net
		case FieldTax:
			out[i] = e.taxOnNet
		default:
			out[i] = e.gross
		}
	}
	return out
}

func sumInto(dst *big.Int, steps []*big.Int) {
	for _, s := range steps {
		dst.Add(dst, s)
	}
}

// stepsToMicros turns a count of quanta into an amount. It carries the "still
// fine" flag through rather than returning an error at every call site, so that
// one figure too large to hold marks the whole set as unusable instead of being
// quietly clipped.
func stepsToMicros(steps *big.Int, quantum Micros, ok bool) (Micros, bool) {
	if !ok {
		return 0, false
	}
	v := new(big.Int).Mul(steps, big.NewInt(int64(quantum)))
	if !v.IsInt64() {
		return 0, false
	}
	return Micros(v.Int64()), true
}
