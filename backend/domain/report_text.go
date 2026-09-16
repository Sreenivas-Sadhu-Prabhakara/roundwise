package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// TextOptions controls how a report is rendered for a terminal.
type TextOptions struct {
	// Verbose adds, under each finding, the rule it comes from, what that rule
	// means and what a finding of that kind does not settle.
	Verbose bool
	// NoColour is accepted and ignored: this renderer emits no escape codes at
	// all, so piping it into a file produces the same bytes as reading it.
	NoColour bool
}

// Text renders the whole report the way the command line prints it.
//
// It returns a string and opens nothing: the domain does no I/O, so the caller
// decides where the text goes. Keeping the rendering here rather than in the
// command means the exact output a person reads in a terminal is covered by the
// tests in this package.
//
// The first line of every finding is deliberately in the shape editors and
// scripts already understand:
//
//	file.csv:4: settled  RW-RP-REFUTED  INV-1001 line 2 their_gross — ...
//
// so that a line can be clicked, grepped or cut on a colon without this app
// inventing a format of its own.
func (r Report) Text(opts TextOptions) string {
	var b strings.Builder
	name := r.Filename
	if name == "" {
		name = "(unnamed)"
	}

	if r.TooLarge {
		fmt.Fprintf(&b, "%s: not read: %d bytes over %s, and the limits are %d bytes and %d rows\n",
			name, r.SizeBytes, plural(r.RowCount, "row", "rows"), r.LimitBytes, r.RowLimit)
		b.WriteString("nothing was replayed, so nothing here says the figures agree\n")
		return b.String()
	}

	for _, f := range r.Findings {
		where := f.Where()
		detail := f.Detail
		if where != "" {
			detail = where + " — " + detail
		}
		fmt.Fprintf(&b, "%s:%s: %s  %s  %s\n", name, rowLabel(f.Row), pad(f.Tier.Short(), 7), f.RuleCode, detail)
		if !opts.Verbose {
			continue
		}
		if f.Excerpt != "" {
			fmt.Fprintf(&b, "        | %s\n", f.Excerpt)
		}
		if f.RuleTitle != "" {
			fmt.Fprintf(&b, "        rule:        %s\n", f.RuleTitle)
		}
		if f.LeavesOpen != "" {
			fmt.Fprintf(&b, "        leaves open: %s\n", f.LeavesOpen)
		}
		b.WriteString("\n")
	}

	b.WriteString(r.VerdictText())

	fmt.Fprintf(&b, "%s: %s over %s, from %s\n",
		name,
		plural(r.Count(), "finding", "findings"),
		plural(r.RowCount, "row", "rows"),
		plural(r.RulesConsidered, "active rule", "active rules"))
	if r.Count() > 0 {
		b.WriteString("  " + r.TierSummary() + "\n")
	}
	if r.Clean() {
		b.WriteString("  every figure is reproduced and nothing is left open\n")
	} else {
		fmt.Fprintf(&b, "  %s still open or unread\n", plural(r.OpenOrWrong(), "finding", "findings"))
	}
	if r.Truncated {
		fmt.Fprintf(&b, "  the list stops at %d findings, which is where the setting is; there are more\n", r.TruncatedAt)
	}
	return b.String()
}

// VerdictText is the block that says what the replay concluded, written out as a
// table a reader can take in at a glance.
//
// The three columns are the same three every screen shows: the dimension, what
// is left of it, and why that is what is left. A dimension with one value left
// says so; a dimension with several says so and says nothing more, because "we
// narrowed it to three" is not "we found it".
func (r Report) VerdictText() string {
	v := r.Verdict
	var b strings.Builder

	if v.Tuples == 0 {
		return ""
	}
	fmt.Fprintf(&b, "the space:   %s\n", v.SpaceSummary)
	fmt.Fprintf(&b, "             %d tuples, %d of them distinct arithmetic",
		v.Tuples, v.Behaviours)
	if v.ObservedBehaviours > 0 {
		fmt.Fprintf(&b, ", %s on this file",
			plural(v.ObservedBehaviours, "distinct answer", "distinct answers"))
	}
	b.WriteString("\n")

	if !v.SpaceComplete {
		fmt.Fprintf(&b, "             the catalogue has no %s left in use, so the space is empty\n",
			joinAnd(labelsOf(v.MissingDimensions)))
		return b.String()
	}
	if r.ObservationCount == 0 {
		b.WriteString("             this file states none of the counterparty's figures, so nothing was replayed against anything\n")
		return b.String()
	}

	fmt.Fprintf(&b, "figures:     %s over %s\n",
		plural(r.ObservationCount, "figure", "figures"),
		plural(r.DocumentCount, "document", "documents"))
	fmt.Fprintf(&b, "survivors:   %d of %d (%d refuted)\n", len(v.Survivors), v.Behaviours, v.Eliminated)

	for _, dv := range v.Dimensions {
		value := strings.Join(dv.Values, ", ")
		note := ""
		switch {
		case len(dv.Values) == 0:
			value = InertDisplay
			note = "cannot matter under " + joinAnd(dv.InertFor)
		case dv.Determined:
			note = "settled"
		case dv.DeterminedWhereLive:
			note = "the only one left where it matters; inert under " + joinAnd(dv.InertFor)
		case len(dv.Values) == 1:
			note = "the only one left, but not named: see the findings above"
		default:
			note = fmt.Sprintf("%d still standing", len(dv.Values))
		}
		// The value column is padded, never cut. A list of eight rounding modes
		// pushes the note to the right, which is readable; a list cut at a
		// column width is a list that has quietly stopped telling the truth.
		fmt.Fprintf(&b, "  %-20s %-34s %s\n", DimensionLabel(dv.Dimension), value, note)
	}

	// The five lines above are marginals, and a reader who multiplies them is
	// reading combinations this file may have refuted. Both numbers are known,
	// so the report states which of the two cases this is rather than leaving
	// the arithmetic to the reader.
	if v.MarginalCombinations > 0 && len(v.Survivors) > 0 {
		if v.MarginalCombinations > len(v.Survivors) {
			fmt.Fprintf(&b, "  these lists do not combine: they imply %d policies, and %d of those were refuted\n",
				v.MarginalCombinations, v.MarginalCombinations-len(v.Survivors))
		} else {
			fmt.Fprintf(&b, "  these lists do combine: the %d policies they imply are the %d that survived\n",
				v.MarginalCombinations, len(v.Survivors))
		}
	}

	for _, dv := range v.Dimensions {
		if dv.Witness == nil {
			continue
		}
		fmt.Fprintf(&b, "  one document would %s the %s:\n",
			dv.Witness.Verb(), DimensionLabel(dv.Dimension))
		for _, row := range dv.Witness.Rows {
			fmt.Fprintf(&b, "    %s\n", row)
		}
		fmt.Fprintf(&b, "    %s: %s\n", dv.Witness.Ask, dv.Witness.AnswerText())
		b.WriteString("    any other figure refutes every candidate still standing\n")
	}

	if v.BestFit != nil {
		fmt.Fprintf(&b, "  nothing matched. The nearest is %s\n", v.BestFit.Policy.String())
		fmt.Fprintf(&b, "    it reproduced %d of %d figures and is out by %s in all\n",
			v.BestFit.Matched, v.Observations, v.BestFit.TotalError.String())
		fmt.Fprintf(&b, "    its differences take the values %s%s\n",
			formatMicrosSet(v.BestFit.Residuals), truncatedNote(v.BestFit.ResidualsTruncated))
		if v.BestFit.StepGCD > 0 {
			fmt.Fprintf(&b, "    every figure you gave it is a multiple of %s", v.BestFit.StepGCD.String())
			if v.BestFit.StepOutsideCatalogue {
				b.WriteString(", which is not a quantum in the catalogue")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func rowLabel(row int) string {
	if row <= 0 {
		return "-"
	}
	return strconv.Itoa(row)
}

func pad(s string, width int) string {
	for len(s) < width {
		s += " "
	}
	return s
}
