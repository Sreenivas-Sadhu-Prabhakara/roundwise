package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Verdict is what the replay concluded: how large the space was, what is left of
// it, what was settled, what was not, and -- when nothing in the space
// reproduces the figures at all -- what the nearest candidate got wrong.
//
// Nothing in here is an estimate. Every number is a count of candidates or a
// figure computed in exact integers from the file.
type Verdict struct {
	// Tuples is the raw cross product of the catalogue: every value of every
	// dimension against every other.
	Tuples int
	// Behaviours is how many of those tuples are distinct FUNCTIONS. The
	// difference between the two is the inert dimensions, and it is proved
	// before anything is replayed.
	Behaviours int
	// ObservedBehaviours is how many distinct sets of figures those functions
	// produced on this file. It is never larger than Behaviours and is usually
	// much smaller: two candidates that differ only where this file cannot see
	// are one answer here, whatever their labels say.
	ObservedBehaviours int

	// Survivors are the candidates that reproduced every figure exactly.
	Survivors []Policy
	// Eliminated is how many candidates the figures ruled out. It is the
	// discrimination counter: a report that has eliminated nothing has learnt
	// nothing, whatever is left standing.
	Eliminated int

	// SpaceComplete is false when a dimension has no value left in use, which
	// makes the space empty and every verdict below meaningless.
	SpaceComplete     bool
	MissingDimensions []string
	// Narrowed is true when somebody has retired a catalogue value, so the
	// answer is conditional on that narrowing.
	Narrowed bool
	// SpaceSummary is the catalogue in one line.
	SpaceSummary string

	// Inert is the per-stage proof of which dimensions cannot matter, computed
	// before the enumeration and independent of the file.
	Inert []InertSummary

	// Dimensions is one verdict per dimension, in dimension order.
	Dimensions []DimensionVerdict
	// MarginalCombinations is how many policies the per-dimension lists in
	// Dimensions imply, with the inert dimensions collapsed the way the
	// enumeration collapses them.
	//
	// It exists because those lists are MARGINALS -- what is left of each
	// dimension on its own -- and a reader who combines them is reading
	// something the file may have refuted. Every survivor is inside the
	// rectangle they describe; the rectangle is not inside the survivors. When
	// this number is larger than the number of survivors the report says so,
	// with both numbers, rather than leaving the reader to multiply.
	MarginalCombinations int

	// Named is whether this report is allowed to name a policy. It is false when
	// the file carries fewer figures than the minimum, or when the figures
	// eliminated nothing.
	Named           bool
	MinObservations int
	Observations    int

	// BestFit is filled in only when nothing survived: the nearest candidate,
	// and the shape of what it got wrong.
	BestFit *BestFit
}

// DimensionVerdict is what the file settled about one dimension.
type DimensionVerdict struct {
	Dimension string
	// Values are the distinct values still standing among the survivors, in
	// catalogue order, counting only survivors for which the dimension is live.
	Values []string
	// InertFor names the surviving stages under which this dimension cannot
	// matter at all. A dimension that is inert for every survivor is settled in
	// the strongest way there is: not "we could not tell" but "it cannot make a
	// difference, and here is the argument".
	InertFor []string
	// Determined is true when one value is left, no survivor makes the dimension
	// inert, and the report is allowed to name it. It is the only state this app
	// calls settled without a qualifier.
	Determined bool
	// DeterminedWhereLive is true when one value is left among the survivors that
	// exercise this dimension at all, while other survivors make it inert. That
	// is a weaker claim than Determined and is printed as a weaker one: the value
	// holds IF the stage is one of the ones that can see it, and under the others
	// the question does not arise.
	DeterminedWhereLive bool
	// Witness is a row that would tell two of the remaining values apart, when
	// one was found.
	Witness *Witness
	// WitnessProbes is how many candidate rows the search tried.
	WitnessProbes int
	// WitnessSearched is true when a search was run at all.
	WitnessSearched bool
}

// BestFit is the nearest candidate when nothing matched, and the shape of its
// error.
//
// It exists because the honest common outcome of this job is that the
// counterparty is doing something outside any finite catalogue -- a minimum
// charge, a tier, a proration, a per-jurisdiction tax rounding, a coarser step --
// and a report that says nothing at all in that case is a report that fails
// exactly when it was needed.
type BestFit struct {
	Policy Policy
	// Matched is how many figures it did reproduce, of Observations.
	Matched int
	// TotalError is the sum of the absolute differences, in micros.
	TotalError Micros
	// Residuals are the distinct values of computed minus stated, smallest
	// first.
	Residuals []Micros
	// ResidualsTruncated is true when there were too many distinct residuals to
	// list, so the list shown is not all of them.
	ResidualsTruncated bool
	// StepGCD is the largest amount that divides every figure the counterparty
	// stated. When it is larger than any quantum in the catalogue, the
	// counterparty is very likely stepping in something the catalogue does not
	// carry -- which is worth being told, and is not a proof.
	StepGCD Micros
	// StepOutsideCatalogue is true when StepGCD is not one of the quanta in use.
	StepOutsideCatalogue bool
}

// policyTrace is what one candidate did against the whole file.
type policyTrace struct {
	survived bool
	// firstMiss is the index of the first figure it got wrong, or -1.
	firstMiss int
	// computed is what it made of that figure.
	computed Micros
	// matched is how many figures it did reproduce.
	matched int
	// totalError is the sum of the absolute differences.
	totalError Micros
	// signature is a digest of every figure it produced, so that two candidates
	// this file cannot tell apart can be counted as one answer.
	signature uint64
	// overflow is true when a figure came out too large to hold.
	overflow bool
}

// Evaluate reads a file, replays every candidate policy over it, and produces the
// report.
//
// The order of what happens here is the order the report prints it in, and it is
// deliberate:
//
//  1. the file is read, and what could not be read is said so, anchored;
//  2. the inert dimensions are PROVED, before anything is enumerated, so the
//     space that gets searched is a space of distinct functions rather than of
//     labels;
//  3. every candidate is replayed and compared, exactly, in integers;
//  4. what survived is reported, with what it does not settle;
//  5. if nothing survived, the nearest candidate and the shape of its error are
//     reported rather than an empty list.
func Evaluate(src, filename string, rules RuleSet, catalogue Catalogue, settings ReplaySettings) Report {
	report := Report{
		Filename:        filename,
		SizeBytes:       len(src),
		LimitBytes:      settings.MaxBytes,
		RowLimit:        settings.MaxRows,
		RulesConsidered: rules.ActiveLen(),
	}
	if settings.MaxBytes > 0 && len(src) > settings.MaxBytes {
		report.TooLarge = true
		return report
	}

	parsed, raw := ParseCase(src, settings)
	report.RowCount = parsed.RowCount
	if settings.MaxRows > 0 && parsed.RowCount > settings.MaxRows {
		report.TooLarge = true
		return report
	}
	report.DocumentCount = len(parsed.Documents)
	report.ObservationCount = parsed.ObservationCount

	verdict, verdictFindings := judge(parsed, catalogue, settings)
	report.Verdict = verdict
	raw = append(raw, verdictFindings...)

	findings := make([]Finding, 0, len(raw))
	for _, r := range raw {
		rule, ok := rules.Lookup(r.Code)
		if !ok {
			// A rule book with no row for this code, or a row somebody has
			// retired, means the finding is not reported at all. That is what
			// makes the book load-bearing rather than documentation.
			continue
		}
		findings = append(findings, Finding{
			RuleCode: r.Code, Row: r.Row, Doc: r.Doc, Line: r.Line, Field: r.Field,
			Excerpt: excerptOf(r.Excerpt, settings.ExcerptChars), Detail: r.Detail,
			Tier: rule.Tier, RuleTitle: rule.Title,
			Explanation: rule.Explanation, LeavesOpen: rule.LeavesOpen,
		})
	}
	findings = sortFindings(findings)

	limit := settings.MaxFindings
	if limit <= 0 {
		limit = DefaultMaxFindings
	}
	if len(findings) > limit {
		findings = findings[:limit]
		report.Truncated = true
		report.TruncatedAt = limit
	}
	report.Findings = findings
	for _, f := range findings {
		if f.Tier.Known() {
			report.TierCounts[f.Tier]++
		} else {
			report.TierCounts[0]++
		}
	}
	return report
}

// flatObs is one observation with the document it came from, flattened into the
// single ordered list the comparison walks.
type flatObs struct {
	DocIndex int
	DocRef   string
	Obs      Observation
}

func flatten(c Case) []flatObs {
	out := []flatObs{}
	for i, doc := range c.Documents {
		for _, o := range doc.Observations {
			out = append(out, flatObs{DocIndex: i, DocRef: doc.Ref, Obs: o})
		}
	}
	return out
}

// judge is the replay proper.
func judge(c Case, catalogue Catalogue, settings ReplaySettings) (Verdict, []rawFinding) {
	findings := []rawFinding{}
	v := Verdict{
		Tuples:          catalogue.TupleCount(),
		Behaviours:      catalogue.BehaviourCount(),
		Inert:           catalogue.InertSummaries(),
		SpaceSummary:    catalogue.DescribeSpace(),
		MinObservations: settings.MinObservations,
		Observations:    c.ObservationCount,
	}
	complete, missing := catalogue.Complete()
	v.SpaceComplete = complete
	v.MissingDimensions = missing
	for _, dim := range Dimensions {
		if catalogue.Retired(dim) > 0 {
			v.Narrowed = true
		}
	}

	if !complete {
		findings = append(findings, rawFinding{
			Code: RuleSpaceEmpty, Row: 0,
			Detail: fmt.Sprintf("every value of the %s has been retired in the catalogue, so the space this run searched was empty and nothing here is a verdict about your figures",
				joinAnd(labelsOf(missing))),
		})
		return v, findings
	}
	if v.Narrowed {
		findings = append(findings, rawFinding{
			Code: RuleSpaceNarrowed, Row: 0,
			Detail: "the catalogue has retired values in it, so this run searched " + v.SpaceSummary +
				". A candidate that is not in the catalogue cannot survive, and cannot be reported as refuted either",
		})
	}

	// The inert dimensions, proved before anything is enumerated.
	findings = append(findings, inertFindings(v)...)

	if len(c.Documents) == 0 {
		return v, findings
	}

	policies := catalogue.Enumerate()
	obs := flatten(c)
	exact := make([]exactDocument, len(c.Documents))
	for i, doc := range c.Documents {
		exact[i] = newExactDocument(doc)
	}

	traces := make([]policyTrace, len(policies))
	for pi, p := range policies {
		traces[pi] = trace(p, exact, obs, len(c.Documents))
	}

	overflowed := 0
	behaviours := map[uint64]bool{}
	for pi := range policies {
		behaviours[traces[pi].signature] = true
		if traces[pi].overflow {
			overflowed++
		}
		if traces[pi].survived {
			v.Survivors = append(v.Survivors, policies[pi])
		}
	}
	v.ObservedBehaviours = len(behaviours)
	v.Eliminated = len(policies) - len(v.Survivors)

	if overflowed > 0 {
		findings = append(findings, rawFinding{
			Code: RuleOverflow, Row: 0,
			Detail: fmt.Sprintf("%d of the %d candidates produced a figure too large for this app to hold, so they were not compared against anything and are counted as refuted",
				overflowed, len(policies)),
		})
	}

	v.Named = c.ObservationCount >= settings.MinObservations && v.Eliminated > 0
	switch {
	case c.ObservationCount < settings.MinObservations:
		findings = append(findings, rawFinding{
			Code: RuleThinEvidence, Row: 0,
			Detail: fmt.Sprintf("this file states %s and the least this app will name a policy from is %d. %d of %d candidates are still standing, and every one of them reproduces what you gave it",
				plural(c.ObservationCount, "figure", "figures"), settings.MinObservations,
				len(v.Survivors), len(policies)),
		})
	case v.Eliminated == 0:
		findings = append(findings, rawFinding{
			Code: RuleNoDiscrimination, Row: 0,
			Detail: fmt.Sprintf("all %d candidates reproduce every figure in this file, so these figures separate nothing and naming one of them would be naming one at random",
				len(policies)),
		})
	}

	if len(v.Survivors) == 0 {
		findings = append(findings, bestFitFindings(&v, policies, traces, exact, obs, catalogue)...)
		return v, findings
	}

	v.Dimensions, findings = dimensionVerdicts(&v, catalogue, settings, findings)
	v.MarginalCombinations = marginalCombinations(v.Dimensions)
	if v.MarginalCombinations > len(v.Survivors) {
		findings = append(findings, rawFinding{
			Code: RuleListsDoNotCombine, Row: 0,
			Detail: fmt.Sprintf("the lists above are one per dimension and they do not combine: the values still standing imply %d policies, and %d of those %d were refuted by a figure in this file. %s survived, and it is those, not the columns, that reproduce your figures",
				v.MarginalCombinations, v.MarginalCombinations-len(v.Survivors),
				v.MarginalCombinations, plural(len(v.Survivors), "candidate", "candidates")),
		})
	}
	findings = append(findings, refutationFindings(policies, traces, obs, catalogue, v)...)
	return v, findings
}

// trace replays one candidate over the whole file.
func trace(p Policy, exact []exactDocument, obs []flatObs, docs int) policyTrace {
	t := policyTrace{firstMiss: -1, signature: offset64, survived: true}
	figures := make([]Figures, docs)
	for di := range exact {
		figures[di] = replayExact(p, exact[di])
		if figures[di].Overflowed {
			t.overflow = true
		}
	}
	for oi, o := range obs {
		got, ok := figures[o.DocIndex].Figure(o.Obs.LineIndex, o.Obs.Field)
		if !ok {
			t.survived = false
			if t.firstMiss < 0 {
				t.firstMiss = oi
			}
			continue
		}
		t.signature = hashMicros(t.signature, got)
		diff := got - o.Obs.Value
		if diff == 0 {
			t.matched++
			continue
		}
		t.survived = false
		if t.firstMiss < 0 {
			t.firstMiss = oi
			t.computed = got
		}
		if diff < 0 {
			diff = -diff
		}
		t.totalError += diff
	}
	return t
}

// inertFindings is the one line the report prints about the size of the space
// before anything is replayed.
//
// The per-dimension proofs are NOT printed here. They are printed against the
// survivors, in dimensionVerdicts, where they say something about this file
// rather than about the catalogue in the abstract -- and the whole per-stage
// table is on the Verdict either way, so an interface can show all of it without
// the report repeating itself five times.
func inertFindings(v Verdict) []rawFinding {
	if v.Tuples == v.Behaviours {
		return nil
	}
	return []rawFinding{{
		Code: RuleInertDimension, Row: 0,
		Detail: fmt.Sprintf("the catalogue's cross product is %d tuples and %d distinct functions. The other %d are the same arithmetic wearing a different label -- an operand order where nothing rounds between the two multiplications, or a residual allocation where no residual can exist -- and this app never reports them as separate answers",
			v.Tuples, v.Behaviours, v.Tuples-v.Behaviours),
	}}
}

// dimensionVerdicts works out what the file settled about each dimension, and
// looks for a row that would settle what it did not.
func dimensionVerdicts(v *Verdict, catalogue Catalogue, settings ReplaySettings, findings []rawFinding) ([]DimensionVerdict, []rawFinding) {
	out := []DimensionVerdict{}
	for _, dim := range Dimensions {
		dv := DimensionVerdict{Dimension: dim}
		seen := map[string]bool{}
		inertStages := map[string]bool{}
		for _, p := range v.Survivors {
			val := p.Value(dim)
			if val == Inert {
				inertStages[p.Stage] = true
				continue
			}
			if !seen[val] {
				seen[val] = true
				dv.Values = append(dv.Values, val)
			}
		}
		dv.Values = inCatalogueOrder(catalogue, dim, dv.Values)
		dv.InertFor = sortedKeys(inertStages)
		dv.Determined = len(dv.Values) == 1 && len(dv.InertFor) == 0 && v.Named
		dv.DeterminedWhereLive = len(dv.Values) == 1 && len(dv.InertFor) > 0 && v.Named

		switch {
		case len(dv.Values) == 0:
			findings = append(findings, rawFinding{
				Code: RuleInertDimension, Row: 0, Field: dim,
				Detail: fmt.Sprintf("the %s is not exercised by anything that survived: every surviving candidate is %s, and %s",
					DimensionLabel(dim), joinAnd(dv.InertFor), InertProof(dv.InertFor[0], dim)),
			})
		case len(dv.Values) == 1 && v.Named && len(dv.InertFor) == 0:
			findings = append(findings, rawFinding{
				Code: RuleDetermined, Row: 0, Field: dim,
				Detail: fmt.Sprintf("the %s is %s: every candidate with any other value was refuted by a figure in this file",
					DimensionLabel(dim), dv.Values[0]),
			})
		case len(dv.Values) == 1 && v.Named:
			// One value left, but only among the survivors that exercise the
			// dimension at all. That is a conditional answer and it is printed as
			// one: under the other surviving stages the question does not arise,
			// so the value cannot be read as the counterparty's own setting.
			findings = append(findings, rawFinding{
				Code: RuleDetermined, Row: 0, Field: dim,
				Detail: fmt.Sprintf("the %s is %s IF the stage is one that can see it. It is the only value left among the candidates it can change, and under %s it cannot change anything at all, so this is not the same as the counterparty having chosen it",
					DimensionLabel(dim), dv.Values[0], joinAnd(dv.InertFor)),
			})
		case len(dv.Values) > 1:
			w, probes := findWitness(v.Survivors, dim, displayValues(catalogue, dim), settings.WitnessBudget)
			dv.Witness = w
			dv.WitnessProbes = probes
			dv.WitnessSearched = true
			detail := fmt.Sprintf("the %s is still one of %s, and nothing in this file tells them apart",
				DimensionLabel(dim), strings.Join(dv.Values, ", "))
			if len(dv.InertFor) > 0 {
				detail += fmt.Sprintf(". Under %s it cannot matter at all, so a survivor there carries none of those values",
					joinAnd(dv.InertFor))
			}
			findings = append(findings, rawFinding{
				Code: RuleUndetermined, Row: 0, Field: dim, Detail: detail,
			})
			if w != nil {
				findings = append(findings, rawFinding{
					Code: RuleWitness, Row: 0, Field: dim, Excerpt: w.LineRows(),
					Detail: fmt.Sprintf("one document would %s the %s. Ask the counterparty what they make of %s: %s. Any other figure refutes every one of the %d candidates still standing, and those %d are what this answer key was built from",
						w.Verb(), DimensionLabel(dim), w.Ask, w.AnswerTextWithin(WitnessAnswerChars),
						len(v.Survivors), len(v.Survivors)),
				})
			} else {
				findings = append(findings, rawFinding{
					Code: RuleNoWitnessFound, Row: 0, Field: dim,
					Detail: fmt.Sprintf("none of the %d probe documents this app tries narrows those %s values: on each of them an answer the counterparty could give is consistent with every value still standing. That is not a proof that no such document exists, only that this search did not find one",
						probes, DimensionLabel(dim)),
				})
			}
		}
		out = append(out, dv)
	}
	return out, findings
}

// marginalCombinations is how many policies the per-dimension lists imply.
//
// It is the cross product of the values left standing in each dimension, taken
// stage by stage so that the dimensions a stage cannot see are collapsed exactly
// as the enumeration collapses them -- which is what makes the number comparable
// with the number of survivors rather than an inflated one that would always
// look alarming.
func marginalCombinations(dims []DimensionVerdict) int {
	values := map[string][]string{}
	for _, dv := range dims {
		values[dv.Dimension] = dv.Values
	}
	modes, quanta := len(values[DimMode]), len(values[DimQuantum])
	if modes == 0 || quanta == 0 || len(values[DimStage]) == 0 {
		// A dimension with nothing standing in it means there are no survivors
		// to describe, and a product with a zero in it would say the lists imply
		// no policies at all, which is a different claim.
		return 0
	}
	total := 0
	for _, stage := range values[DimStage] {
		n := modes * quanta
		if OrderIsLive(stage) {
			n *= atLeastOne(len(values[DimOrder]))
		}
		if AllocIsLive(stage) {
			n *= atLeastOne(len(values[DimAlloc]))
		}
		total += n
	}
	return total
}

func atLeastOne(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

// refutationFindings names, for every catalogue value that nothing surviving
// carries, the row that did the most to rule it out.
//
// It is per value rather than per candidate on purpose. A candidate is a tuple
// of five things and there are hundreds of them; what a reader wants to know is
// which VALUES their file has ruled out and which row ruled them out, and that
// list is never longer than the catalogue.
func refutationFindings(policies []Policy, traces []policyTrace, obs []flatObs, catalogue Catalogue, v Verdict) []rawFinding {
	if !v.Named {
		return nil
	}
	findings := []rawFinding{}
	for _, dim := range Dimensions {
		surviving := map[string]bool{}
		inertStages := map[string]bool{}
		allInert := true
		for _, p := range v.Survivors {
			val := p.Value(dim)
			surviving[val] = true
			if val == Inert {
				inertStages[p.Stage] = true
			} else {
				allInert = false
			}
		}
		if allInert {
			// The dimension is not exercised by anything that survived, so "no
			// candidate with this value survives" would be true of every value
			// and would mean nothing. The inert proof already said the useful
			// thing.
			continue
		}
		// Where some survivors make the dimension inert, saying "no candidate with
		// this value survives" without the caveat would invite a reader to
		// conclude the counterparty does not use it. Under an inert stage a
		// candidate carries neither value, so it is not evidence either way.
		caveat := ""
		if len(inertStages) > 0 {
			caveat = fmt.Sprintf(" (candidates under %s carry neither value, because the %s cannot change anything there)",
				joinAnd(sortedKeys(inertStages)), DimensionLabel(dim))
		}
		for _, value := range displayValues(catalogue, dim) {
			if surviving[value] {
				continue
			}
			f, ok := refutationFor(policies, traces, obs, dim, value, caveat)
			if ok {
				findings = append(findings, f)
			}
		}
	}
	return findings
}

// refutationFor finds the row that refuted the most candidates carrying one
// value of one dimension.
func refutationFor(policies []Policy, traces []policyTrace, obs []flatObs, dim, value, caveat string) (rawFinding, bool) {
	byObs := map[int]int{}
	total := 0
	for pi, p := range policies {
		if p.Value(dim) != value {
			continue
		}
		total++
		if traces[pi].firstMiss < 0 {
			continue
		}
		byObs[traces[pi].firstMiss]++
	}
	if total == 0 || len(byObs) == 0 {
		return rawFinding{}, false
	}
	best, bestCount := -1, -1
	for oi, n := range byObs {
		if n > bestCount || (n == bestCount && oi < best) {
			best, bestCount = oi, n
		}
	}
	example := -1
	for pi, p := range policies {
		if p.Value(dim) == value && traces[pi].firstMiss == best {
			example = pi
			break
		}
	}
	if example < 0 {
		return rawFinding{}, false
	}
	o := obs[best]
	return rawFinding{
		Code: RuleRefuted, Row: o.Obs.RowNo, Doc: o.DocRef, Line: o.Obs.Label,
		Field: FieldLabel(o.Obs.Field), Excerpt: o.Obs.Excerpt,
		Detail: fmt.Sprintf("no candidate with %s = %s survives%s. This figure refuted %d of the %d of them: it states %s, and %s computes %s",
			DimensionLabel(dim), value, caveat, bestCount, total,
			o.Obs.Value.String(), policies[example].String(), traces[example].computed.String()),
	}, true
}

// bestFitFindings is what the report says when nothing in the catalogue
// reproduces the figures, which on a real counterparty's file is the ordinary
// outcome rather than the exceptional one.
func bestFitFindings(v *Verdict, policies []Policy, traces []policyTrace,
	exact []exactDocument, obs []flatObs, catalogue Catalogue) []rawFinding {
	findings := []rawFinding{}
	if len(policies) == 0 || len(obs) == 0 {
		return findings
	}

	best := 0
	for pi := range policies {
		if traces[pi].overflow {
			continue
		}
		if traces[best].overflow ||
			traces[pi].totalError < traces[best].totalError ||
			(traces[pi].totalError == traces[best].totalError && traces[pi].matched > traces[best].matched) {
			best = pi
		}
	}

	fit := BestFit{Policy: policies[best], Matched: traces[best].matched, TotalError: traces[best].totalError}

	// The residuals of the nearest candidate. Their SHAPE is the finding: a set
	// like {-0.02, -0.01, 0, 0.01, 0.02} is what a counterparty stepping in
	// something coarser than any candidate quantum leaves behind.
	computed := figuresByObservation(policies[best], exact, obs)
	seen := map[Micros]bool{}
	for oi, o := range obs {
		got, ok := computed[oi]
		if !ok {
			continue
		}
		d := got - o.Obs.Value
		if !seen[d] {
			seen[d] = true
			fit.Residuals = append(fit.Residuals, d)
		}
	}
	sort.Slice(fit.Residuals, func(i, j int) bool { return fit.Residuals[i] < fit.Residuals[j] })
	const maxResiduals = 12
	if len(fit.Residuals) > maxResiduals {
		fit.Residuals = fit.Residuals[:maxResiduals]
		fit.ResidualsTruncated = true
	}

	// And the step the counterparty's own figures move in, which is an exact
	// fact about the file rather than a guess about them.
	fit.StepGCD = statedGCD(obs)
	fit.StepOutsideCatalogue = fit.StepGCD > 0 && !quantumInCatalogue(catalogue, fit.StepGCD)
	v.BestFit = &fit

	findings = append(findings, rawFinding{
		Code: RuleNoExactMatch, Row: 0,
		Detail: fmt.Sprintf("no candidate reproduces every figure. The nearest is %s, which reproduced %d of %d and is out by %s in total",
			fit.Policy.String(), fit.Matched, len(obs), fit.TotalError.String()),
	})
	findings = append(findings, rawFinding{
		Code: RuleResidualFingerprint, Row: 0,
		Detail: fmt.Sprintf("what the nearest candidate got wrong has a shape. Its differences from your figures take %s%s",
			formatMicrosSet(fit.Residuals), truncatedNote(fit.ResidualsTruncated)),
	})
	if fit.StepOutsideCatalogue {
		findings = append(findings, rawFinding{
			Code: RuleQuantumOutside, Row: 0, Field: DimQuantum,
			Detail: fmt.Sprintf("every one of the %d figures in this file is an exact multiple of %s, and no quantum in the catalogue is %s. A counterparty rounding to %s would produce figures exactly like these",
				len(obs), fit.StepGCD.String(), fit.StepGCD.String(), fit.StepGCD.String()),
		})
	}
	return findings
}

// figuresByObservation works one candidate's figures out again, indexed by
// observation. The main loop keeps only the first difference per candidate,
// because keeping every difference for every candidate would be a large amount
// of memory held for the hundreds that are about to be thrown away.
func figuresByObservation(p Policy, exact []exactDocument, obs []flatObs) map[int]Micros {
	byDoc := make([]Figures, len(exact))
	for di := range exact {
		byDoc[di] = replayExact(p, exact[di])
	}
	out := map[int]Micros{}
	for oi, o := range obs {
		if got, ok := byDoc[o.DocIndex].Figure(o.Obs.LineIndex, o.Obs.Field); ok {
			out[oi] = got
		}
	}
	return out
}

// statedGCD is the largest amount that divides every non-zero figure the
// counterparty stated.
func statedGCD(obs []flatObs) Micros {
	var g int64
	for _, o := range obs {
		v := int64(o.Obs.Value)
		if v < 0 {
			v = -v
		}
		if v == 0 {
			continue
		}
		g = gcd64(g, v)
	}
	return Micros(g)
}

func gcd64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func quantumInCatalogue(catalogue Catalogue, q Micros) bool {
	for _, code := range catalogue.Codes(DimQuantum) {
		v, err := ParseMicros(code)
		if err == nil && v == q {
			return true
		}
	}
	return false
}

// displayValues is a dimension's catalogue codes as a report writes them: the
// quantum dimension's codes are amounts, and an amount is written one way
// everywhere in this app.
func displayValues(catalogue Catalogue, dim string) []string {
	codes := catalogue.Codes(dim)
	out := make([]string, 0, len(codes))
	for _, code := range codes {
		if dim == DimQuantum {
			if q, err := ParseMicros(code); err == nil {
				out = append(out, q.Plain())
				continue
			}
		}
		out = append(out, code)
	}
	return out
}

// --- small helpers ---------------------------------------------------------

const offset64 = 14695981039346656037

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func inCatalogueOrder(catalogue Catalogue, dim string, values []string) []string {
	order := map[string]int{}
	for i, v := range displayValues(catalogue, dim) {
		order[v] = i
	}
	out := append([]string(nil), values...)
	sort.SliceStable(out, func(i, j int) bool {
		a, aok := order[out[i]]
		b, bok := order[out[j]]
		if aok && bok {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

func labelsOf(dims []string) []string {
	out := make([]string, 0, len(dims))
	for _, d := range dims {
		out = append(out, DimensionLabel(d))
	}
	return out
}

func joinAnd(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func formatMicrosSet(values []Micros) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		parts = append(parts, v.String())
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func truncatedNote(truncated bool) string {
	if truncated {
		return ", and there are more than that"
	}
	return ""
}

func hashMicros(h uint64, v Micros) uint64 {
	n := uint64(v)
	for i := 0; i < 8; i++ {
		h ^= n & 0xff
		h *= 1099511628211
		n >>= 8
	}
	return h
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
