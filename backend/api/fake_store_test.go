package api

import (
	"context"
	"sort"
	"strings"

	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/backend/domain"
)

// fakeStore is an in-memory domain.Store. The handler tests run against it, so
// they need no database at all: that is what declaring the interface in the
// domain buys. The SQLite implementation is tested separately, against a real
// file.
type fakeStore struct {
	catalogue map[string]domain.CatalogueValue
	rules     map[string]domain.Rule
	settings  map[string]domain.Setting
	runs      map[int64]domain.Run
	nextID    int64

	// failWith, when set, is returned by every method, so the handlers' 500 path
	// can be exercised.
	failWith error
}

var _ domain.Store = (*fakeStore)(nil)

// catalogueKey is how the map is keyed, because a code is only unique inside its
// dimension.
func catalogueKey(dimension, code string) string { return dimension + "/" + code }

// seedCatalogue is the same catalogue db/seed/reference.sql ships, so the
// handler tests and the seed cannot disagree about what a fresh install looks
// like. backend/store carries the test that the two have not drifted apart.
var seedCatalogue = []struct {
	dimension string
	codes     []string
}{
	{domain.DimMode, []string{
		domain.ModeHalfUp, domain.ModeHalfDown, domain.ModeHalfEven, domain.ModeHalfOdd,
		domain.ModeCeiling, domain.ModeFloor, domain.ModeAwayFromZero, domain.ModeTowardZero,
	}},
	{domain.DimQuantum, []string{"0.0001", "0.001", "0.01", "0.1", "1"}},
	{domain.DimStage, []string{
		domain.StagePerLine, domain.StageAfterDiscount, domain.StagePerTaxComponent,
		domain.StageAtTotal, domain.StageNoneUntilEnd,
	}},
	{domain.DimOrder, []string{domain.OrderDiscountFirst, domain.OrderTaxFirst}},
	{domain.DimAlloc, []string{
		domain.AllocLargestRemainder, domain.AllocFirstRow,
		domain.AllocLastRow, domain.AllocRoundRobin,
	}},
}

// seedRuleTier is the tier each shipped rule carries.
func seedRuleTier(code string) domain.Tier {
	switch {
	case strings.HasPrefix(code, "RW-IN-"):
		return domain.TierInput
	}
	switch code {
	case domain.RuleSpaceEmpty, domain.RuleNoExactMatch, domain.RuleResidualFingerprint,
		domain.RuleQuantumOutside, domain.RuleOverflow:
		return domain.TierNoMatch
	case domain.RuleUndetermined, domain.RuleNoWitnessFound,
		domain.RuleThinEvidence, domain.RuleNoDiscrimination:
		return domain.TierOpen
	}
	return domain.TierProof
}

func newFakeStore() *fakeStore {
	f := &fakeStore{
		catalogue: map[string]domain.CatalogueValue{},
		rules:     map[string]domain.Rule{},
		settings:  map[string]domain.Setting{},
		runs:      map[int64]domain.Run{},
		nextID:    1,
	}
	id := int64(0)
	for _, group := range seedCatalogue {
		for i, code := range group.codes {
			id++
			f.catalogue[catalogueKey(group.dimension, code)] = domain.CatalogueValue{
				ID: id, Dimension: group.dimension, Code: code,
				Label: group.dimension + " " + code, Ordinal: i + 1,
				Definition: "what " + code + " does",
				Active:     true, Source: domain.SourceSeed,
			}
		}
	}
	for i, code := range domain.AllRuleCodes {
		f.rules[code] = domain.Rule{
			ID: int64(i + 1), Code: code,
			Title: "the title of " + code, Tier: seedRuleTier(code),
			Explanation: "what " + code + " means",
			LeavesOpen:  "what " + code + " does not settle",
			Active:      true, Source: domain.SourceSeed,
		}
	}
	// One value and one rule that somebody has already retired, so the list
	// endpoints have something to leave out.
	retiredValue := f.catalogue[catalogueKey(domain.DimMode, domain.ModeHalfOdd)]
	retiredValue.Active = false
	retiredValue.Source = domain.SourceUser
	f.catalogue[catalogueKey(domain.DimMode, domain.ModeHalfOdd)] = retiredValue

	retiredRule := f.rules[domain.RuleNoWitnessFound]
	retiredRule.Active = false
	retiredRule.Source = domain.SourceUser
	f.rules[domain.RuleNoWitnessFound] = retiredRule

	for _, s := range []domain.Setting{
		{ID: 1, Key: domain.SettingMinObservations, Label: "Figures needed before a policy is named",
			Unit: "figures", ValueInt: domain.DefaultMinObservations, Source: domain.SourceSeed},
		{ID: 2, Key: domain.SettingMaxFindings, Label: "Most findings one report carries",
			Unit: "findings", ValueInt: domain.DefaultMaxFindings, Source: domain.SourceSeed},
		{ID: 3, Key: domain.SettingMaxRows, Label: "Most rows this app will read in one file",
			Unit: "rows", ValueInt: domain.DefaultMaxRows, Source: domain.SourceSeed},
		{ID: 4, Key: domain.SettingMaxBytes, Label: "Largest file this app will read",
			Unit: "bytes", ValueInt: domain.DefaultMaxBytes, Source: domain.SourceSeed},
		{ID: 5, Key: domain.SettingWitnessBudget, Label: "Probe documents the witness search may try",
			Unit: "probes", ValueInt: domain.DefaultWitnessBudget, Source: domain.SourceSeed},
		{ID: 6, Key: domain.SettingExcerptChars, Label: "How much of a row is quoted back",
			Unit: "characters", ValueInt: domain.DefaultExcerptChars, Source: domain.SourceSeed},
	} {
		f.settings[s.Key] = s
	}
	return f
}

func (f *fakeStore) ListCatalogue(_ context.Context, _ int64, includeRetired bool) ([]domain.CatalogueValue, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.CatalogueValue{}
	for _, v := range f.catalogue {
		if v.Active || includeRetired {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dimension != out[j].Dimension {
			return out[i].Dimension < out[j].Dimension
		}
		return out[i].Ordinal < out[j].Ordinal
	})
	return out, nil
}

func (f *fakeStore) SetCatalogueActive(_ context.Context, _ int64, dimension, code string, active bool) (domain.CatalogueValue, error) {
	if f.failWith != nil {
		return domain.CatalogueValue{}, f.failWith
	}
	v, ok := f.catalogue[catalogueKey(dimension, code)]
	if !ok {
		return domain.CatalogueValue{}, domain.ErrNotFound
	}
	v.Active = active
	v.Source = domain.SourceUser
	f.catalogue[catalogueKey(dimension, code)] = v
	return v, nil
}

func (f *fakeStore) ListRules(_ context.Context, _ int64, includeRetired bool) ([]domain.Rule, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.Rule{}
	for _, r := range f.rules {
		if r.Active || includeRetired {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (f *fakeStore) GetRule(_ context.Context, _ int64, code string) (domain.Rule, error) {
	if f.failWith != nil {
		return domain.Rule{}, f.failWith
	}
	r, ok := f.rules[code]
	if !ok {
		return domain.Rule{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakeStore) UpdateRule(_ context.Context, _ int64, code string, in domain.RuleUpdate) (domain.Rule, error) {
	if f.failWith != nil {
		return domain.Rule{}, f.failWith
	}
	r, ok := f.rules[code]
	if !ok {
		return domain.Rule{}, domain.ErrNotFound
	}
	r.Title = in.Title
	r.Tier = in.Tier
	r.Explanation = in.Explanation
	r.LeavesOpen = in.LeavesOpen
	r.Source = domain.SourceUser
	f.rules[code] = r
	return r, nil
}

func (f *fakeStore) SetRuleActive(_ context.Context, _ int64, code string, active bool) (domain.Rule, error) {
	if f.failWith != nil {
		return domain.Rule{}, f.failWith
	}
	r, ok := f.rules[code]
	if !ok {
		return domain.Rule{}, domain.ErrNotFound
	}
	r.Active = active
	r.Source = domain.SourceUser
	f.rules[code] = r
	return r, nil
}

func (f *fakeStore) ListSettings(_ context.Context, _ int64) ([]domain.Setting, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.Setting{}
	for _, s := range f.settings {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) UpdateSetting(_ context.Context, _ int64, key string, valueInt int64) (domain.Setting, error) {
	if f.failWith != nil {
		return domain.Setting{}, f.failWith
	}
	s, ok := f.settings[key]
	if !ok {
		return domain.Setting{}, domain.ErrNotFound
	}
	s.ValueInt = valueInt
	s.Source = domain.SourceUser
	f.settings[key] = s
	return s, nil
}

func (f *fakeStore) ListRuns(_ context.Context, _ int64, limit int) ([]domain.Run, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.Run{}
	for _, r := range f.runs {
		r.Findings = nil
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeStore) GetRun(_ context.Context, _ int64, id int64) (domain.Run, error) {
	if f.failWith != nil {
		return domain.Run{}, f.failWith
	}
	r, ok := f.runs[id]
	if !ok {
		return domain.Run{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakeStore) CreateRun(_ context.Context, _ int64, in domain.RunInput, report domain.Report) (domain.Run, error) {
	if f.failWith != nil {
		return domain.Run{}, f.failWith
	}
	for _, r := range f.runs {
		if r.Reference == in.Reference {
			return domain.Run{}, domain.ErrDuplicate
		}
	}
	run := domain.Run{
		ID: f.nextID, Reference: in.Reference, Title: in.Title, Filename: in.Filename,
		RunDate: in.RunDate, Source: in.Source,
		RowCount: report.RowCount, FindingCount: len(report.Findings),
		Provenance: domain.SourceUser, Findings: report.Findings,
	}
	f.nextID++
	f.runs[run.ID] = run
	return run, nil
}
