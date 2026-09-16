package domain

import (
	"encoding/json"
	"os"
	"testing"
)

// The parity golden.
//
// The browser demonstration has no Go binary behind it, so the replay exists
// twice: once here and once in app/lib/domain, ported line for line. This file
// is what stops the two drifting apart. It is a list of input files and the
// report each one produces, and BOTH implementations are asserted against it --
// this test on the Go side, app/test/domain/parity_test.dart on the Dart side.
//
// A change to the arithmetic that reaches only one of them turns one of the two
// red. A change that reaches both still turns both red, because the golden did
// not move; regenerating it is then a deliberate act with a diff to read.
//
// It reads a file, which a test may do and the package under test may not.

const parityFixture = "../../app/test/fixtures/parity.json"

type parityCase struct {
	Name     string         `json:"name"`
	Source   string         `json:"source"`
	Expected parityExpected `json:"expected"`
}

type parityExpected struct {
	RowCount             int             `json:"rowCount"`
	DocumentCount        int             `json:"documentCount"`
	ObservationCount     int             `json:"observationCount"`
	Clean                bool            `json:"clean"`
	OpenOrWrong          int             `json:"openOrWrong"`
	TooLarge             bool            `json:"tooLarge"`
	Tuples               int             `json:"tuples"`
	Behaviours           int             `json:"behaviours"`
	ObservedBehaviours   int             `json:"observedBehaviours"`
	SurvivorCount        int             `json:"survivorCount"`
	Eliminated           int             `json:"eliminated"`
	Named                bool            `json:"named"`
	MarginalCombinations int             `json:"marginalCombinations"`
	Survivors            []string        `json:"survivors"`
	Dimensions           []parityDim     `json:"dimensions"`
	BestFit              *parityBestFit  `json:"bestFit"`
	Findings             []parityFinding `json:"findings"`
}

type parityDim struct {
	Dimension      string   `json:"dimension"`
	Values         []string `json:"values"`
	InertFor       []string `json:"inertFor"`
	Determined     bool     `json:"determined"`
	Witness        []string `json:"witness"`
	WitnessAsk     string   `json:"witnessAsk"`
	WitnessSettles bool     `json:"witnessSettles"`
	WitnessAnswers string   `json:"witnessAnswers"`
}

type parityBestFit struct {
	Policy               string   `json:"policy"`
	Matched              int      `json:"matched"`
	TotalError           string   `json:"totalError"`
	Residuals            []string `json:"residuals"`
	StepGCD              string   `json:"stepGcd"`
	StepOutsideCatalogue bool     `json:"stepOutsideCatalogue"`
}

type parityFinding struct {
	FindingNo int    `json:"findingNo"`
	RuleCode  string `json:"ruleCode"`
	Row       int    `json:"row"`
	Doc       string `json:"doc"`
	Line      string `json:"line"`
	Field     string `json:"field"`
	Excerpt   string `json:"excerpt"`
	Detail    string `json:"detail"`
	Tier      int    `json:"tier"`
}

func loadParityCases(t *testing.T) []parityCase {
	t.Helper()
	body, err := os.ReadFile(parityFixture)
	if err != nil {
		t.Fatalf("read %s: %v", parityFixture, err)
	}
	var cases []parityCase
	if err := json.Unmarshal(body, &cases); err != nil {
		t.Fatalf("read %s: %v", parityFixture, err)
	}
	if len(cases) < 5 {
		t.Fatalf("%s holds %d cases, want at least five", parityFixture, len(cases))
	}
	return cases
}

func TestParityGolden(t *testing.T) {
	cases := loadParityCases(t)
	rules := testRules()
	catalogue := testCatalogue()
	settings := testSettings()

	for _, tc := range cases {
		r := Evaluate(tc.Source, "parity.csv", rules, catalogue, settings)
		want := tc.Expected

		check := func(name string, got, expected any) {
			t.Helper()
			if got != expected {
				t.Errorf("%s: %s is %v, want %v", tc.Name, name, got, expected)
			}
		}
		check("rowCount", r.RowCount, want.RowCount)
		check("documentCount", r.DocumentCount, want.DocumentCount)
		check("observationCount", r.ObservationCount, want.ObservationCount)
		check("clean", r.Clean(), want.Clean)
		check("openOrWrong", r.OpenOrWrong(), want.OpenOrWrong)
		check("tooLarge", r.TooLarge, want.TooLarge)
		check("tuples", r.Verdict.Tuples, want.Tuples)
		check("behaviours", r.Verdict.Behaviours, want.Behaviours)
		check("observedBehaviours", r.Verdict.ObservedBehaviours, want.ObservedBehaviours)
		check("survivorCount", len(r.Verdict.Survivors), want.SurvivorCount)
		check("eliminated", r.Verdict.Eliminated, want.Eliminated)
		check("named", r.Verdict.Named, want.Named)
		check("marginalCombinations", r.Verdict.MarginalCombinations, want.MarginalCombinations)

		if len(r.Verdict.Survivors) == len(want.Survivors) {
			for i, p := range r.Verdict.Survivors {
				if p.String() != want.Survivors[i] {
					t.Errorf("%s: survivor %d is %s, want %s", tc.Name, i+1, p, want.Survivors[i])
				}
			}
		}

		if len(r.Verdict.Dimensions) != len(want.Dimensions) {
			t.Errorf("%s: %d dimension verdicts, want %d",
				tc.Name, len(r.Verdict.Dimensions), len(want.Dimensions))
		} else {
			for i, d := range r.Verdict.Dimensions {
				w := want.Dimensions[i]
				if d.Dimension != w.Dimension || d.Determined != w.Determined {
					t.Errorf("%s: dimension %d is %s determined=%v, want %s determined=%v",
						tc.Name, i+1, d.Dimension, d.Determined, w.Dimension, w.Determined)
				}
				if !sameStrings(d.Values, w.Values) {
					t.Errorf("%s: %s values are %v, want %v", tc.Name, d.Dimension, d.Values, w.Values)
				}
				if !sameStrings(d.InertFor, w.InertFor) {
					t.Errorf("%s: %s inert for %v, want %v", tc.Name, d.Dimension, d.InertFor, w.InertFor)
				}
				gotWitness := []string{}
				if d.Witness != nil {
					gotWitness = d.Witness.Rows
				}
				if !sameStrings(gotWitness, w.Witness) {
					t.Errorf("%s: %s witness is %v, want %v", tc.Name, d.Dimension, gotWitness, w.Witness)
				}
				if d.Witness != nil {
					check("witnessAsk", d.Witness.Ask, w.WitnessAsk)
					check("witnessSettles", d.Witness.Settles, w.WitnessSettles)
					check("witnessAnswers", d.Witness.AnswerText(), w.WitnessAnswers)
				}
			}
		}

		if (r.Verdict.BestFit == nil) != (want.BestFit == nil) {
			t.Errorf("%s: bestFit present=%v, want present=%v",
				tc.Name, r.Verdict.BestFit != nil, want.BestFit != nil)
		} else if want.BestFit != nil {
			got := r.Verdict.BestFit
			check("bestFit.policy", got.Policy.String(), want.BestFit.Policy)
			check("bestFit.matched", got.Matched, want.BestFit.Matched)
			check("bestFit.totalError", got.TotalError.String(), want.BestFit.TotalError)
			check("bestFit.stepGcd", got.StepGCD.String(), want.BestFit.StepGCD)
			check("bestFit.stepOutside", got.StepOutsideCatalogue, want.BestFit.StepOutsideCatalogue)
			residuals := []string{}
			for _, v := range got.Residuals {
				residuals = append(residuals, v.String())
			}
			if !sameStrings(residuals, want.BestFit.Residuals) {
				t.Errorf("%s: residuals are %v, want %v", tc.Name, residuals, want.BestFit.Residuals)
			}
		}

		if len(r.Findings) != len(want.Findings) {
			t.Errorf("%s: %d findings, want %d (%v)",
				tc.Name, len(r.Findings), len(want.Findings), codesOf(r))
			continue
		}
		for i, f := range r.Findings {
			w := want.Findings[i]
			if f.FindingNo != w.FindingNo || f.RuleCode != w.RuleCode || f.Row != w.Row ||
				f.Doc != w.Doc || f.Line != w.Line || f.Field != w.Field ||
				f.Excerpt != w.Excerpt || f.Detail != w.Detail || int(f.Tier) != w.Tier {
				t.Errorf("%s: finding %d differs\n  got:  %+v\n  want: %+v", tc.Name, i+1, f, w)
			}
		}
	}
}

// The golden has to cover every shape this app can report, or a shape that only
// one of the two implementations gets right would never be compared.
func TestParityGoldenCoversEveryShape(t *testing.T) {
	cases := loadParityCases(t)
	rules := testRules()
	catalogue := testCatalogue()
	settings := testSettings()

	seen := map[string]bool{}
	for _, tc := range cases {
		r := Evaluate(tc.Source, "parity.csv", rules, catalogue, settings)
		for _, f := range r.Findings {
			seen[f.RuleCode] = true
		}
	}
	for _, code := range []string{
		RuleDetermined, RuleUndetermined, RuleWitness, RuleInertDimension,
		RuleListsDoNotCombine,
		RuleRefuted, RuleThinEvidence, RuleNoDiscrimination,
		RuleNoExactMatch, RuleResidualFingerprint, RuleQuantumOutside,
		RuleNoHeader, RuleNotANumber, RuleTooManyPlaces, RuleLineRepeated,
		RuleTotalHasInputs, RuleDocMissing,
	} {
		if !seen[code] {
			t.Errorf("no case in the parity golden produces %s, so nothing compares the two implementations on it", code)
		}
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
