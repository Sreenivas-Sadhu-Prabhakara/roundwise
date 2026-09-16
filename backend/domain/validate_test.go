package domain

import (
	"strings"
	"testing"
)

func validRunInput(t *testing.T) RunInput {
	t.Helper()
	return RunInput{
		Reference: "JAN-SETTLEMENT",
		Title:     "January settlement from the counterparty",
		Filename:  "settlement-jan.csv",
		RunDate:   mustDate(t, "2026-02-09"),
		Source:    file("X-1,1,1,1,0,0,1.00,0.00,1.00"),
	}
}

func TestRunInputValidate_Accepts(t *testing.T) {
	if errs := validRunInput(t).Validate(); !errs.OK() {
		t.Fatalf("a valid run was rejected: %v", errs)
	}
}

func TestRunInputValidate_Rejects(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*RunInput)
		wantField string
	}{
		{"no reference", func(in *RunInput) { in.Reference = "" }, "reference"},
		{"a reference of spaces", func(in *RunInput) { in.Reference = "   " }, "reference"},
		{"an over-long reference", func(in *RunInput) { in.Reference = strings.Repeat("x", 41) }, "reference"},
		// A real run must not be able to claim the sample marker: the interface
		// labels anything carrying it SAMPLE, so accepting this would put a
		// made-up badge on a genuine counterparty's file.
		{"a reference claiming the sample marker",
			func(in *RunInput) { in.Reference = SampleReferencePrefix + "0001" }, "reference"},
		{"the sample marker in lower case",
			func(in *RunInput) { in.Reference = strings.ToLower(SampleReferencePrefix) + "0001" }, "reference"},
		{"no title", func(in *RunInput) { in.Title = "" }, "title"},
		{"an over-long title", func(in *RunInput) { in.Title = strings.Repeat("x", 121) }, "title"},
		{"no file name", func(in *RunInput) { in.Filename = "" }, "filename"},
		{"an over-long file name", func(in *RunInput) { in.Filename = strings.Repeat("x", 201) }, "filename"},
		{"no date", func(in *RunInput) { in.RunDate = Date{} }, "runDate"},
		{"nothing to replay", func(in *RunInput) { in.Source = "" }, "source"},
		{"a file longer than this app saves",
			func(in *RunInput) { in.Source = strings.Repeat("x", MaxSourceChars+1) }, "source"},
	}
	for _, tc := range tests {
		in := validRunInput(t)
		tc.mutate(&in)
		errs := in.Validate()
		if errs.OK() {
			t.Errorf("%s was accepted", tc.name)
			continue
		}
		if _, ok := errs[tc.wantField]; !ok {
			t.Errorf("%s was rejected on %v, want the %s field named", tc.name, errs, tc.wantField)
		}
	}
}

// The sample marker has to work in both directions or it means nothing: a
// made-up run always carries it, and a real one can never be given it.
func TestIsSample(t *testing.T) {
	if !(Run{Reference: SampleReferencePrefix + "0001"}).IsSample() {
		t.Error("a run carrying the marker does not report itself as a sample")
	}
	if !(Run{Reference: strings.ToLower(SampleReferencePrefix) + "0001"}).IsSample() {
		t.Error("the marker is case-sensitive, so a lower-case one would slip through")
	}
	if (Run{Reference: "JAN-SETTLEMENT"}).IsSample() {
		t.Error("an ordinary reference reports itself as a sample")
	}
}

func TestRuleUpdateValidate(t *testing.T) {
	valid := RuleUpdate{
		Title:       "A rule",
		Tier:        TierOpen,
		Explanation: "what it means",
		LeavesOpen:  "what it does not settle",
	}
	if errs := valid.Validate(); !errs.OK() {
		t.Fatalf("a valid edit was rejected: %v", errs)
	}

	tests := []struct {
		name      string
		mutate    func(*RuleUpdate)
		wantField string
	}{
		{"no title", func(u *RuleUpdate) { u.Title = "" }, "title"},
		{"an over-long title", func(u *RuleUpdate) { u.Title = strings.Repeat("x", 201) }, "title"},
		{"a tier below the scale", func(u *RuleUpdate) { u.Tier = 0 }, "tier"},
		{"a tier above the scale", func(u *RuleUpdate) { u.Tier = 5 }, "tier"},
		{"no explanation", func(u *RuleUpdate) { u.Explanation = "" }, "explanation"},
		{"nothing said about what is left open", func(u *RuleUpdate) { u.LeavesOpen = "" }, "leavesOpen"},
		{"an over-long sentence about what is left open",
			func(u *RuleUpdate) { u.LeavesOpen = strings.Repeat("x", 601) }, "leavesOpen"},
	}
	for _, tc := range tests {
		u := valid
		tc.mutate(&u)
		errs := u.Validate()
		if errs.OK() {
			t.Errorf("%s was accepted", tc.name)
			continue
		}
		if _, ok := errs[tc.wantField]; !ok {
			t.Errorf("%s was rejected on %v, want the %s field named", tc.name, errs, tc.wantField)
		}
	}
}

// Every one of the four tiers is inside the scale and every one outside it is
// not, and each of the four says something in words rather than rendering as a
// number a reader cannot interpret.
func TestTiers(t *testing.T) {
	for _, tier := range []Tier{TierNoMatch, TierOpen, TierProof, TierInput} {
		if !tier.Known() {
			t.Errorf("tier %d is not known to the scale", tier)
		}
		if tier.Label() == "" || tier.Short() == "" {
			t.Errorf("tier %d has no words", tier)
		}
	}
	for _, tier := range []Tier{-1, 0, 5, 99} {
		if tier.Known() {
			t.Errorf("tier %d was accepted into the four-way scale", tier)
		}
		if !strings.Contains(tier.Label(), "outside") {
			t.Errorf("tier %d renders as %q, which does not say it is off the scale", tier, tier.Label())
		}
	}
}

func TestSettingValidation(t *testing.T) {
	tests := []struct {
		key      string
		value    int64
		accepted bool
	}{
		{SettingMinObservations, 5, true},
		{SettingMinObservations, 0, false},
		{SettingMinObservations, -1, false},
		{SettingMinObservations, 100001, false},
		{SettingMaxFindings, 500, true},
		{SettingMaxFindings, 100001, false},
		{SettingMaxRows, 5000, true},
		{SettingMaxRows, 200001, false},
		// The read limit is the one the save path can actually honour. A larger
		// one would let a file be read and reported on in full and then refused
		// at the save, against a limit the interface said was something else.
		{SettingMaxBytes, MaxSourceChars, true},
		{SettingMaxBytes, MaxSourceChars + 1, false},
		{SettingWitnessBudget, 20000, true},
		{SettingWitnessBudget, 1000001, false},
		{SettingExcerptChars, 160, true},
		{SettingExcerptChars, 2001, false},
		{"no_such_setting", 7, true},
	}
	for _, tc := range tests {
		errs := ValidateSettingValue(tc.key, tc.value)
		if errs.OK() != tc.accepted {
			t.Errorf("%s = %d was accepted=%v, want %v (%v)", tc.key, tc.value, errs.OK(), tc.accepted, errs)
		}
	}
	// The read limit and the save limit are the same number, and must stay so.
	if DefaultMaxBytes != MaxSourceChars {
		t.Fatalf("the read limit is %d and the save limit is %d; a file between them would be read and then refused",
			DefaultMaxBytes, MaxSourceChars)
	}
}

// A settings row that is missing, or carries a value of zero, falls back to the
// shipped figure rather than to nothing: a database that has not been seeded yet
// still produces a report.
func TestSettingsFallBack(t *testing.T) {
	got := ReplaySettingsFrom(nil)
	if got.MinObservations != DefaultMinObservations || got.MaxFindings != DefaultMaxFindings ||
		got.MaxRows != DefaultMaxRows || got.MaxBytes != DefaultMaxBytes ||
		got.WitnessBudget != DefaultWitnessBudget || got.ExcerptChars != DefaultExcerptChars {
		t.Fatalf("an empty settings list resolved to %+v", got)
	}
	got = ReplaySettingsFrom([]Setting{
		{Key: SettingMinObservations, ValueInt: 0},
		{Key: SettingMaxFindings, ValueInt: -5},
		{Key: "no_such_setting", ValueInt: 3},
		{Key: SettingExcerptChars, ValueInt: 40},
	})
	if got.MinObservations != DefaultMinObservations {
		t.Errorf("a zero value overrode the default: %d", got.MinObservations)
	}
	if got.MaxFindings != DefaultMaxFindings {
		t.Errorf("a negative value overrode the default: %d", got.MaxFindings)
	}
	if got.ExcerptChars != 40 {
		t.Errorf("a real value was not used: %d", got.ExcerptChars)
	}
}

// Provenance is the whole of the merge rule as the rest of the app sees it.
func TestSource(t *testing.T) {
	if !SourceSeed.Valid() || !SourceUser.Valid() || Source("anything").Valid() {
		t.Error("Source.Valid accepts the wrong set")
	}
	if !SourceSeed.IsDefault() || SourceUser.IsDefault() {
		t.Error("IsDefault does not distinguish a shipped row from somebody's own")
	}
}
