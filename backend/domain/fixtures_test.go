package domain

import (
	"strings"
	"testing"
)

// The fixtures every test in this package builds on.
//
// They mirror db/seed/reference.sql, and they are written out here rather than
// read from it so that the domain's tests need no file and no database at all --
// which is check 3 of the gate, and is also what makes a failure in this package
// a failure of the arithmetic rather than of the plumbing.
//
// backend/store carries the test that the two have not drifted apart: it applies
// the real seed and asserts the catalogue and the rule book it produces name
// exactly the codes the constants in this package do.

func mustDate(t *testing.T, s string) Date {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", s, err)
	}
	return d
}

// catalogueCodes is the shipped catalogue, dimension by dimension, in the order
// the seed gives them.
var catalogueCodes = map[string][]string{
	DimMode: {
		ModeHalfUp, ModeHalfDown, ModeHalfEven, ModeHalfOdd,
		ModeCeiling, ModeFloor, ModeAwayFromZero, ModeTowardZero,
	},
	DimQuantum: {"0.0001", "0.001", "0.01", "0.1", "1"},
	DimStage: {
		StagePerLine, StageAfterDiscount, StagePerTaxComponent,
		StageAtTotal, StageNoneUntilEnd,
	},
	DimOrder: {OrderDiscountFirst, OrderTaxFirst},
	DimAlloc: {
		AllocLargestRemainder, AllocFirstRow, AllocLastRow, AllocRoundRobin,
	},
}

// testCatalogue is the whole shipped catalogue, every value in use.
func testCatalogue() Catalogue { return testCatalogueWithout() }

// testCatalogueWithout is the shipped catalogue with some values retired, which
// is how a test exercises the narrowing the interface offers. Each argument is
// "dimension:code".
func testCatalogueWithout(retired ...string) Catalogue {
	out := []CatalogueValue{}
	id := int64(0)
	for _, dim := range Dimensions {
		for i, code := range catalogueCodes[dim] {
			id++
			active := true
			for _, r := range retired {
				if r == dim+":"+code {
					active = false
				}
			}
			out = append(out, CatalogueValue{
				ID: id, Dimension: dim, Code: code,
				Label: dim + " " + code, Ordinal: i + 1,
				Definition: "a definition of " + code,
				Active:     active, Source: SourceSeed,
			})
		}
	}
	return NewCatalogue(out)
}

// ruleTiers is the tier the shipped rule book gives each code. The gate's
// drift test in backend/store asserts these are the tiers the seed actually
// carries.
var ruleTiers = map[string]Tier{
	// 1: nothing in the catalogue reproduces the figures.
	RuleSpaceEmpty: TierNoMatch, RuleNoExactMatch: TierNoMatch,
	RuleResidualFingerprint: TierNoMatch, RuleQuantumOutside: TierNoMatch,
	RuleOverflow: TierNoMatch,

	// 2: a row of the file could not be read.
	RuleNoHeader: TierInput, RuleColumnUnknown: TierInput, RuleColumnMissing: TierInput,
	RuleColumnRepeated: TierInput, RuleFieldCount: TierInput, RuleUnterminatedQuote: TierInput,
	RuleNotANumber: TierInput, RuleTooManyPlaces: TierInput, RuleRatioRange: TierInput,
	RuleLineLabel: TierInput, RuleLineRepeated: TierInput, RuleTotalRepeated: TierInput,
	RuleTotalHasInputs: TierInput, RuleLineMissingInput: TierInput, RuleDocMissing: TierInput,
	RuleNoLines: TierInput, RuleNoFigures: TierInput,

	// 3: the figures do not settle it.
	RuleUndetermined: TierOpen, RuleNoWitnessFound: TierOpen,
	RuleThinEvidence: TierOpen, RuleNoDiscrimination: TierOpen,

	// 4: settled, and the report says why.
	RuleSpaceNarrowed: TierProof, RuleInertDimension: TierProof,
	RuleRefuted: TierProof, RuleDetermined: TierProof, RuleWitness: TierProof,
	RuleListsDoNotCombine: TierProof,
}

// testRules is the whole shipped rule book, every rule in use.
func testRules() RuleSet { return testRulesWithout() }

// testRulesWithout is the rule book with some rules retired, which is how a test
// proves the book is load-bearing: a finding whose rule is off is not reported.
func testRulesWithout(retired ...string) RuleSet {
	rules := make([]Rule, 0, len(AllRuleCodes))
	for i, code := range AllRuleCodes {
		active := true
		for _, r := range retired {
			if r == code {
				active = false
			}
		}
		rules = append(rules, Rule{
			ID: int64(i + 1), Code: code,
			Title: "the title of " + code, Tier: ruleTiers[code],
			Explanation: "what " + code + " means",
			LeavesOpen:  "what " + code + " does not settle",
			Active:      active, Source: SourceSeed,
		})
	}
	return NewRuleSet(rules)
}

// testSettings is the six shipped settings.
func testSettings() ReplaySettings {
	return ReplaySettingsFrom([]Setting{
		{Key: SettingMinObservations, ValueInt: DefaultMinObservations, Source: SourceSeed},
		{Key: SettingMaxFindings, ValueInt: DefaultMaxFindings, Source: SourceSeed},
		{Key: SettingMaxRows, ValueInt: DefaultMaxRows, Source: SourceSeed},
		{Key: SettingMaxBytes, ValueInt: DefaultMaxBytes, Source: SourceSeed},
		{Key: SettingWitnessBudget, ValueInt: DefaultWitnessBudget, Source: SourceSeed},
		{Key: SettingExcerptChars, ValueInt: DefaultExcerptChars, Source: SourceSeed},
	})
}

// file joins rows into the text of an input file, header included.
func file(rows ...string) string {
	return HeaderLine + "\n" + strings.Join(rows, "\n") + "\n"
}

// codesOf lists the rule codes a report produced, in report order.
func codesOf(r Report) []string {
	out := make([]string, 0, len(r.Findings))
	for _, f := range r.Findings {
		out = append(out, f.RuleCode)
	}
	return out
}

// hasCode reports whether a report carries a finding with this code.
func hasCode(r Report, code string) bool {
	for _, f := range r.Findings {
		if f.RuleCode == code {
			return true
		}
	}
	return false
}

// findingWith returns the first finding with this code.
func findingWith(t *testing.T, r Report, code string) Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.RuleCode == code {
			return f
		}
	}
	t.Fatalf("no %s finding; the report has %v", code, codesOf(r))
	return Finding{}
}
