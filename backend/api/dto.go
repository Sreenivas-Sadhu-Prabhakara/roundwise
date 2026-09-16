// Package api is the HTTP boundary: request and response shapes, validation of
// everything that arrives from a client, and the mapping from domain errors to
// status codes.
//
// It depends on domain.Store, never on the concrete SQLite type in
// backend/store.
package api

import (
	"strconv"

	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/backend/domain"
)

// catalogueValueDTO is one row of the policy catalogue on the wire.
//
// Source is on it deliberately. A screen that shows the catalogue has to show
// whether a value is still in use because this app shipped it that way or
// because somebody decided, and it can only do that if the API says which.
type catalogueValueDTO struct {
	Dimension      string `json:"dimension"`
	DimensionLabel string `json:"dimensionLabel"`
	Code           string `json:"code"`
	Label          string `json:"label"`
	Ordinal        int    `json:"ordinal"`
	Definition     string `json:"definition"`
	Active         bool   `json:"active"`
	Source         string `json:"source"`
	IsDefault      bool   `json:"isDefault"`
}

func catalogueValueToDTO(v domain.CatalogueValue) catalogueValueDTO {
	return catalogueValueDTO{
		Dimension: v.Dimension, DimensionLabel: domain.DimensionLabel(v.Dimension),
		Code: v.Code, Label: v.Label, Ordinal: v.Ordinal, Definition: v.Definition,
		Active: v.Active, Source: string(v.Source), IsDefault: v.Source.IsDefault(),
	}
}

func catalogueToDTO(values []domain.CatalogueValue) []catalogueValueDTO {
	out := make([]catalogueValueDTO, 0, len(values))
	for _, v := range values {
		out = append(out, catalogueValueToDTO(v))
	}
	return out
}

// activeRequest is the body of both of the endpoints that retire or restore a
// row. Retiring is how a row is taken out of use; there is no delete, because
// the next reference seed would put a deleted row back.
type activeRequest struct {
	Active *bool `json:"active"`
}

// ruleDTO is one rule book row on the wire.
type ruleDTO struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Tier        int    `json:"tier"`
	TierLabel   string `json:"tierLabel"`
	TierShort   string `json:"tierShort"`
	TierKnown   bool   `json:"tierKnown"`
	Explanation string `json:"explanation"`
	LeavesOpen  string `json:"leavesOpen"`
	Active      bool   `json:"active"`
	Source      string `json:"source"`
	IsDefault   bool   `json:"isDefault"`
}

func ruleToDTO(r domain.Rule) ruleDTO {
	return ruleDTO{
		Code: r.Code, Title: r.Title,
		Tier: int(r.Tier), TierLabel: r.Tier.Label(), TierShort: r.Tier.Short(), TierKnown: r.Tier.Known(),
		Explanation: r.Explanation, LeavesOpen: r.LeavesOpen, Active: r.Active,
		Source: string(r.Source), IsDefault: r.Source.IsDefault(),
	}
}

func rulesToDTO(rules []domain.Rule) []ruleDTO {
	out := make([]ruleDTO, 0, len(rules))
	for _, r := range rules {
		out = append(out, ruleToDTO(r))
	}
	return out
}

// ruleUpdateRequest is the body of PUT /api/rules/{code}. Every field is
// required: the whole row is replaced, so there is no partial update whose
// omitted fields have to be guessed at.
type ruleUpdateRequest struct {
	Title       *string `json:"title"`
	Tier        *int    `json:"tier"`
	Explanation *string `json:"explanation"`
	LeavesOpen  *string `json:"leavesOpen"`
}

// toDomain reports every missing field by name before any of them is read.
func (r ruleUpdateRequest) toDomain() (domain.RuleUpdate, domain.FieldErrors) {
	errs := domain.FieldErrors{}
	required := map[string]bool{
		"title":       r.Title != nil,
		"tier":        r.Tier != nil,
		"explanation": r.Explanation != nil,
		"leavesOpen":  r.LeavesOpen != nil,
	}
	for field, present := range required {
		if !present {
			errs.Add(field, "this field is required")
		}
	}
	if !errs.OK() {
		return domain.RuleUpdate{}, errs
	}
	return domain.RuleUpdate{
		Title:       *r.Title,
		Tier:        domain.Tier(*r.Tier),
		Explanation: *r.Explanation,
		LeavesOpen:  *r.LeavesOpen,
	}, errs
}

type settingDTO struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Unit      string `json:"unit"`
	ValueInt  int64  `json:"valueInt"`
	Source    string `json:"source"`
	IsDefault bool   `json:"isDefault"`
}

func settingToDTO(s domain.Setting) settingDTO {
	return settingDTO{
		Key: s.Key, Label: s.Label, Unit: s.Unit, ValueInt: s.ValueInt,
		Source: string(s.Source), IsDefault: s.Source.IsDefault(),
	}
}

func settingsToDTO(settings []domain.Setting) []settingDTO {
	out := make([]settingDTO, 0, len(settings))
	for _, s := range settings {
		out = append(out, settingToDTO(s))
	}
	return out
}

type settingUpdateRequest struct {
	ValueInt *int64 `json:"valueInt"`
}

// findingDTO is one finding on the wire.
//
// RowDisplay is the row number rendered the way every screen and the command
// line print it -- a dash where the finding is about the whole run rather than
// about a row -- so a figure a reader compares across the two is formatted in
// exactly one place.
type findingDTO struct {
	FindingNo   int    `json:"findingNo"`
	RuleCode    string `json:"ruleCode"`
	Row         int    `json:"row"`
	RowDisplay  string `json:"rowDisplay"`
	Doc         string `json:"doc"`
	Line        string `json:"line"`
	Field       string `json:"field"`
	Where       string `json:"where"`
	Tier        int    `json:"tier"`
	TierLabel   string `json:"tierLabel"`
	TierShort   string `json:"tierShort"`
	Excerpt     string `json:"excerpt"`
	Detail      string `json:"detail"`
	RuleTitle   string `json:"ruleTitle"`
	Explanation string `json:"explanation"`
	LeavesOpen  string `json:"leavesOpen"`
}

func findingToDTO(f domain.Finding) findingDTO {
	row := "-"
	if f.Row > 0 {
		row = strconv.Itoa(f.Row)
	}
	return findingDTO{
		FindingNo: f.FindingNo, RuleCode: f.RuleCode,
		Row: f.Row, RowDisplay: row,
		Doc: f.Doc, Line: f.Line, Field: f.Field, Where: f.Where(),
		Tier: int(f.Tier), TierLabel: f.Tier.Label(), TierShort: f.Tier.Short(),
		Excerpt: f.Excerpt, Detail: f.Detail, RuleTitle: f.RuleTitle,
		Explanation: f.Explanation, LeavesOpen: f.LeavesOpen,
	}
}

func findingsToDTO(findings []domain.Finding) []findingDTO {
	out := make([]findingDTO, 0, len(findings))
	for _, f := range findings {
		out = append(out, findingToDTO(f))
	}
	return out
}

// tierCountDTO is how many findings landed in one tier.
type tierCountDTO struct {
	Tier  int    `json:"tier"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// policyDTO is one candidate policy on the wire, with the inert dimensions
// rendered as the dash a report prints rather than as an empty string.
type policyDTO struct {
	Mode     string `json:"mode"`
	Quantum  string `json:"quantum"`
	Stage    string `json:"stage"`
	Order    string `json:"order"`
	Alloc    string `json:"allocation"`
	OneLine  string `json:"oneLine"`
	OrderOK  bool   `json:"orderIsLive"`
	AllocOK  bool   `json:"allocationIsLive"`
	StageStr string `json:"stageLabel"`
}

func policyToDTO(p domain.Policy) policyDTO {
	return policyDTO{
		Mode: p.Mode, Quantum: p.Quantum.Plain(), Stage: p.Stage,
		Order: p.Order, Alloc: p.Alloc, OneLine: p.String(),
		OrderOK: domain.OrderIsLive(p.Stage), AllocOK: domain.AllocIsLive(p.Stage),
		StageStr: p.Stage,
	}
}

func policiesToDTO(policies []domain.Policy) []policyDTO {
	out := make([]policyDTO, 0, len(policies))
	for _, p := range policies {
		out = append(out, policyToDTO(p))
	}
	return out
}

// witnessDTO is a document whose answer would narrow, or settle, an
// undetermined dimension, with the answer key it was found with.
type witnessDTO struct {
	Rows       []string           `json:"rows"`
	FileText   string             `json:"fileText"`
	Ask        string             `json:"ask"`
	Settles    bool               `json:"settles"`
	Verb       string             `json:"verb"`
	AnswerText string             `json:"answerText"`
	Answers    []witnessAnswerDTO `json:"answers"`
}

// witnessAnswerDTO is one figure the counterparty could send back, and what it
// would leave standing.
type witnessAnswerDTO struct {
	Figure     string   `json:"figure"`
	Values     []string `json:"values"`
	Candidates int      `json:"candidates"`
}

func witnessToDTO(w *domain.Witness) *witnessDTO {
	if w == nil {
		return nil
	}
	answers := make([]witnessAnswerDTO, 0, len(w.Answers))
	for _, a := range w.Answers {
		answers = append(answers, witnessAnswerDTO{
			Figure: a.Figure.String(), Values: nonNil(a.Values), Candidates: a.Candidates,
		})
	}
	return &witnessDTO{
		Rows: w.Rows, FileText: w.FileText(), Ask: w.Ask,
		Settles: w.Settles, Verb: w.Verb(), AnswerText: w.AnswerText(),
		Answers: answers,
	}
}

// dimensionVerdictDTO is what the file settled about one dimension.
type dimensionVerdictDTO struct {
	Dimension       string      `json:"dimension"`
	Label           string      `json:"label"`
	Values          []string    `json:"values"`
	InertFor        []string    `json:"inertFor"`
	InertProof      string      `json:"inertProof"`
	Determined      bool        `json:"determined"`
	Witness         *witnessDTO `json:"witness"`
	WitnessProbes   int         `json:"witnessProbes"`
	WitnessSearched bool        `json:"witnessSearched"`
}

func dimensionVerdictToDTO(d domain.DimensionVerdict) dimensionVerdictDTO {
	proof := ""
	if len(d.InertFor) > 0 {
		proof = domain.InertProof(d.InertFor[0], d.Dimension)
	}
	return dimensionVerdictDTO{
		Dimension: d.Dimension, Label: domain.DimensionLabel(d.Dimension),
		Values: nonNil(d.Values), InertFor: nonNil(d.InertFor), InertProof: proof,
		Determined: d.Determined, Witness: witnessToDTO(d.Witness),
		WitnessProbes: d.WitnessProbes, WitnessSearched: d.WitnessSearched,
	}
}

// inertSummaryDTO is one line of the proof table: a stage, and the dimensions
// that cannot matter under it.
type inertSummaryDTO struct {
	Stage      string   `json:"stage"`
	Inert      []string `json:"inert"`
	Tuples     int      `json:"tuples"`
	Behaviours int      `json:"behaviours"`
	Proof      string   `json:"proof"`
}

// bestFitDTO is the nearest candidate when nothing matched.
type bestFitDTO struct {
	Policy               policyDTO `json:"policy"`
	Matched              int       `json:"matched"`
	TotalError           string    `json:"totalError"`
	Residuals            []string  `json:"residuals"`
	ResidualsTruncated   bool      `json:"residualsTruncated"`
	StepGCD              string    `json:"stepGcd"`
	StepOutsideCatalogue bool      `json:"stepOutsideCatalogue"`
}

// verdictDTO is the whole of what the replay concluded.
type verdictDTO struct {
	Tuples             int                   `json:"tuples"`
	Behaviours         int                   `json:"behaviours"`
	ObservedBehaviours int                   `json:"observedBehaviours"`
	Survivors          []policyDTO           `json:"survivors"`
	SurvivorCount      int                   `json:"survivorCount"`
	Eliminated         int                   `json:"eliminated"`
	SpaceComplete      bool                  `json:"spaceComplete"`
	MissingDimensions  []string              `json:"missingDimensions"`
	Narrowed           bool                  `json:"narrowed"`
	SpaceSummary       string                `json:"spaceSummary"`
	Inert              []inertSummaryDTO     `json:"inert"`
	Dimensions         []dimensionVerdictDTO `json:"dimensions"`
	// MarginalCombinations is how many policies the per-dimension lists imply.
	// It is on the wire because a reader who multiplies those lists is reading
	// combinations the file may have refuted, and an interface needs both
	// numbers to say so.
	MarginalCombinations int         `json:"marginalCombinations"`
	Named                bool        `json:"named"`
	MinObservations      int         `json:"minObservations"`
	Observations         int         `json:"observations"`
	BestFit              *bestFitDTO `json:"bestFit"`
}

// maxSurvivorsOnTheWire caps how many surviving candidates a response lists.
//
// The count is always exact; it is the list that is cut. A screen cannot show
// five hundred rows usefully and a client that wants them all can narrow the
// catalogue instead.
const maxSurvivorsOnTheWire = 64

func verdictToDTO(v domain.Verdict) verdictDTO {
	survivors := v.Survivors
	if len(survivors) > maxSurvivorsOnTheWire {
		survivors = survivors[:maxSurvivorsOnTheWire]
	}
	inert := make([]inertSummaryDTO, 0, len(v.Inert))
	for _, s := range v.Inert {
		proof := ""
		if len(s.Inert) > 0 {
			proof = domain.InertProof(s.Stage, s.Inert[0])
		}
		inert = append(inert, inertSummaryDTO{
			Stage: s.Stage, Inert: nonNil(s.Inert),
			Tuples: s.Tuples, Behaviours: s.Behaviours, Proof: proof,
		})
	}
	dims := make([]dimensionVerdictDTO, 0, len(v.Dimensions))
	for _, d := range v.Dimensions {
		dims = append(dims, dimensionVerdictToDTO(d))
	}

	var best *bestFitDTO
	if v.BestFit != nil {
		residuals := make([]string, 0, len(v.BestFit.Residuals))
		for _, r := range v.BestFit.Residuals {
			residuals = append(residuals, r.String())
		}
		best = &bestFitDTO{
			Policy: policyToDTO(v.BestFit.Policy), Matched: v.BestFit.Matched,
			TotalError: v.BestFit.TotalError.String(), Residuals: residuals,
			ResidualsTruncated:   v.BestFit.ResidualsTruncated,
			StepGCD:              v.BestFit.StepGCD.String(),
			StepOutsideCatalogue: v.BestFit.StepOutsideCatalogue,
		}
	}
	return verdictDTO{
		Tuples: v.Tuples, Behaviours: v.Behaviours, ObservedBehaviours: v.ObservedBehaviours,
		Survivors: policiesToDTO(survivors), SurvivorCount: len(v.Survivors),
		Eliminated: v.Eliminated, SpaceComplete: v.SpaceComplete,
		MissingDimensions: nonNil(v.MissingDimensions), Narrowed: v.Narrowed,
		SpaceSummary: v.SpaceSummary, Inert: inert, Dimensions: dims,
		MarginalCombinations: v.MarginalCombinations,
		Named:                v.Named, MinObservations: v.MinObservations, Observations: v.Observations,
		BestFit: best,
	}
}

// reportDTO is a whole report.
//
// tooLarge and truncated are on the wire because a short list and a whole list
// look identical once they are rendered, and a report of a file nothing read
// must never be shown as one where everything agreed.
type reportDTO struct {
	Filename         string         `json:"filename"`
	RowCount         int            `json:"rowCount"`
	RowDisplay       string         `json:"rowDisplay"`
	DocumentCount    int            `json:"documentCount"`
	ObservationCount int            `json:"observationCount"`
	FindingCount     int            `json:"findingCount"`
	CountDisplay     string         `json:"countDisplay"`
	Findings         []findingDTO   `json:"findings"`
	TierCounts       []tierCountDTO `json:"tierCounts"`
	TierSummary      string         `json:"tierSummary"`
	Clean            bool           `json:"clean"`
	Truncated        bool           `json:"truncated"`
	TruncatedAt      int            `json:"truncatedAt"`
	TooLarge         bool           `json:"tooLarge"`
	SizeBytes        int            `json:"sizeBytes"`
	LimitBytes       int            `json:"limitBytes"`
	RowLimit         int            `json:"rowLimit"`
	RulesConsidered  int            `json:"rulesConsidered"`
	Verdict          verdictDTO     `json:"verdict"`
	Text             string         `json:"text"`
}

func reportToDTO(r domain.Report) reportDTO {
	counts := make([]tierCountDTO, 0, 5)
	for t := domain.TierLowest; t <= domain.TierHighest; t++ {
		counts = append(counts, tierCountDTO{
			Tier: t, Label: domain.Tier(t).Label(), Count: r.TierCounts[t],
		})
	}
	if r.TierCounts[0] > 0 {
		counts = append(counts, tierCountDTO{Tier: 0, Label: domain.Tier(0).Label(), Count: r.TierCounts[0]})
	}
	return reportDTO{
		Filename:         r.Filename,
		RowCount:         r.RowCount,
		RowDisplay:       strconv.Itoa(r.RowCount),
		DocumentCount:    r.DocumentCount,
		ObservationCount: r.ObservationCount,
		FindingCount:     r.Count(),
		CountDisplay:     strconv.Itoa(r.Count()),
		Findings:         findingsToDTO(r.Findings),
		TierCounts:       counts,
		TierSummary:      r.TierSummary(),
		Clean:            r.Clean(),
		Truncated:        r.Truncated, TruncatedAt: r.TruncatedAt,
		TooLarge: r.TooLarge, SizeBytes: r.SizeBytes, LimitBytes: r.LimitBytes,
		RowLimit:        r.RowLimit,
		RulesConsidered: r.RulesConsidered,
		Verdict:         verdictToDTO(r.Verdict),
		Text:            r.Text(domain.TextOptions{}),
	}
}

// replayRequest is the body of POST /api/replays: replay a file without saving
// anything.
type replayRequest struct {
	Filename string `json:"filename"`
	Source   string `json:"source"`
}

// saveRunRequest is the body of POST /api/runs.
type saveRunRequest struct {
	Reference string `json:"reference"`
	Title     string `json:"title"`
	Filename  string `json:"filename"`
	RunDate   string `json:"runDate"`
	Source    string `json:"source"`
}

// runDTO is one saved run on the wire.
type runDTO struct {
	ID           int64        `json:"id"`
	Reference    string       `json:"reference"`
	Title        string       `json:"title"`
	Filename     string       `json:"filename"`
	RunDate      string       `json:"runDate"`
	RowCount     int          `json:"rowCount"`
	FindingCount int          `json:"findingCount"`
	CountDisplay string       `json:"countDisplay"`
	IsSample     bool         `json:"isSample"`
	Source       string       `json:"sourceText"`
	Findings     []findingDTO `json:"findings"`
}

func runToDTO(r domain.Run) runDTO {
	return runDTO{
		ID: r.ID, Reference: r.Reference, Title: r.Title, Filename: r.Filename,
		RunDate: r.RunDate.String(), RowCount: r.RowCount,
		FindingCount: r.FindingCount, CountDisplay: strconv.Itoa(r.FindingCount),
		IsSample: r.IsSample(), Source: r.Source,
		Findings: findingsToDTO(r.Findings),
	}
}

func runsToDTO(runs []domain.Run) []runDTO {
	out := make([]runDTO, 0, len(runs))
	for _, r := range runs {
		out = append(out, runToDTO(r))
	}
	return out
}

// nonNil turns a nil slice into an empty one, so the JSON carries [] rather than
// null and a client never has to handle two shapes of "nothing".
func nonNil(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// The response envelopes. Every list is wrapped in an object rather than
// returned as a bare array, so a field can be added later without changing the
// shape a client already parses.
type (
	catalogueResponse struct {
		Values []catalogueValueDTO `json:"values"`
	}
	catalogueValueResponse struct {
		Value catalogueValueDTO `json:"value"`
	}
	rulesResponse struct {
		Rules []ruleDTO `json:"rules"`
	}
	ruleResponse struct {
		Rule ruleDTO `json:"rule"`
	}
	settingsResponse struct {
		Settings []settingDTO `json:"settings"`
	}
	settingResponse struct {
		Setting settingDTO `json:"setting"`
	}
	runsResponse struct {
		Runs []runDTO `json:"runs"`
	}
	reportResponse struct {
		Report reportDTO `json:"report"`
	}
	healthResponse struct {
		Status    string `json:"status"`
		Rules     int    `json:"rules"`
		Catalogue int    `json:"catalogue"`
	}
)
