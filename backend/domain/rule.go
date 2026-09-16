package domain

import (
	"fmt"
	"sort"
	"time"
	"unicode/utf8"
)

// Source records where a row's current values came from. It is the whole of the
// reference-seed merge rule: the seed updates rows that are still 'seed' and
// never touches rows that are 'user', and any write through the app flips a row
// to 'user' permanently.
type Source string

const (
	// SourceSeed marks a row whose values are still the shipped ones. The
	// reference seed may update it.
	SourceSeed Source = "seed"
	// SourceUser marks a row somebody has written to. The reference seed must
	// never touch it again.
	SourceUser Source = "user"
)

// Valid reports whether s is one of the two permitted values.
func (s Source) Valid() bool { return s == SourceSeed || s == SourceUser }

// IsDefault reports whether the row still carries the shipped values.
func (s Source) IsDefault() bool { return s == SourceSeed }

// Tier is what a finding costs the reader, on a four-way axis.
//
// The axis is about how much of the question is still open after the finding,
// not about how alarming it sounds. That matters more here than it would in most
// tools, because the failure mode of a program that infers a policy from figures
// is to sound as though it has answered a question it has only narrowed.
type Tier int

// The scale runs from most serious to least, so that the worst thing in a report
// is the lowest number in it and a reader who sorts by tier reads the report in
// the order they should act on it.
const (
	// TierNoMatch means no policy in the catalogue reproduces the figures at
	// all, so the counterparty is doing something this app cannot express. It is
	// the most serious thing this app can say, because everything below it
	// assumes the catalogue can express the answer.
	TierNoMatch Tier = 1
	// TierInput means a row of the file could not be read, so whatever it said
	// took no part in the answer -- and the answer is therefore about less of
	// the file than the reader handed over.
	TierInput Tier = 2
	// TierOpen means the figures do not settle the question: more than one
	// policy survives, and they will not agree forever.
	TierOpen Tier = 3
	// TierProof means something is settled -- a dimension that cannot matter, a
	// dimension the figures pinned down, a candidate a row refuted. It is the
	// least serious tier because it is the app having answered.
	TierProof Tier = 4
)

// TierLowest and TierHighest bound the axis. The database column is not
// constrained to this range on purpose: the range is a semantic rule, and a
// semantic rule belongs where it can be answered with a message naming the field
// rather than as a driver error. Tier.Known is that answer.
const (
	TierLowest  = 1
	TierHighest = 4
)

// Known reports whether t is one of the four tiers this app defines.
func (t Tier) Known() bool { return t >= TierLowest && t <= TierHighest }

// Label is the tier in words. A tier outside the four says so rather than
// rendering as a number the reader has no way to interpret.
func (t Tier) Label() string {
	switch t {
	case TierNoMatch:
		return "nothing in the catalogue reproduces these figures"
	case TierInput:
		return "this row could not be read"
	case TierOpen:
		return "the figures do not settle this"
	case TierProof:
		return "settled, and here is why"
	default:
		return "outside the four-way scale"
	}
}

// Short is the one-word form used in the command line's left column.
func (t Tier) Short() string {
	switch t {
	case TierNoMatch:
		return "nomatch"
	case TierInput:
		return "input"
	case TierOpen:
		return "open"
	case TierProof:
		return "settled"
	default:
		return "other"
	}
}

// Rule is one row of the rule book: something a report is allowed to say, in
// plain words, with what a finding of that kind does not settle.
//
// Every field except Code is editable. A reader who thinks an undetermined
// operand order is not worth their attention re-grades it or switches it off,
// the row flips to source 'user', and no later version of this app overwrites
// that judgement.
type Rule struct {
	ID int64
	// Code is the stable identifier a finding reports and a script greps for.
	Code string
	// Title is what the finding says, in one line.
	Title string
	// Tier is the severity on the four-way axis.
	Tier Tier
	// Explanation is the longer form: what this kind of finding means and why it
	// is worth printing.
	Explanation string
	// LeavesOpen is what a finding of this kind does NOT settle. It travels with
	// the finding into the report and into the command line's output, because
	// the single largest way a tool like this misleads is by sounding like it
	// has answered a question it has only narrowed.
	LeavesOpen string
	// Active is false for a rule that has been retired. A retired rule produces
	// no findings. Retiring is how a rule is taken out of use; deleting the row
	// would only invite the next reference seed to put it back.
	Active    bool
	Source    Source
	UpdatedAt time.Time
}

// RuleUpdate is an edit to one rule. Every editable field is replaced, so the
// caller sends the whole row back and there is no partial update to reason
// about. Code is not here: a rule's code is its identity.
type RuleUpdate struct {
	Title       string
	Tier        Tier
	Explanation string
	LeavesOpen  string
}

// Field length limits. They are the same numbers db/migrations spells as column
// CHECKs, so a rejection arrives as a 400 naming the field rather than as a
// driver error.
const (
	MaxRuleTitleChars       = 200
	MaxRuleExplanationChars = 900
	MaxRuleLeavesOpenChars  = 600
)

// Validate checks a rule edit.
func (u RuleUpdate) Validate() FieldErrors {
	errs := FieldErrors{}
	// Rune counts, not byte counts: the column constraints use SQL length(),
	// which counts characters.
	if n := utf8.RuneCountInString(u.Title); n < 1 || n > MaxRuleTitleChars {
		errs.Add("title", "the title must be between 1 and 200 characters")
	}
	if !u.Tier.Known() {
		errs.Add("tier", "severity must be 1 (nothing matches), 2 (an unreadable row), 3 (not settled) or 4 (settled)")
	}
	if n := utf8.RuneCountInString(u.Explanation); n < 1 || n > MaxRuleExplanationChars {
		errs.Add("explanation", "the explanation must be between 1 and 900 characters")
	}
	if n := utf8.RuneCountInString(u.LeavesOpen); n < 1 || n > MaxRuleLeavesOpenChars {
		errs.Add("leavesOpen", "what the finding leaves open must be between 1 and 600 characters")
	}
	return errs
}

// RuleSet is the rule book as the replay uses it: rules by code.
//
// The rule book is the product, together with the catalogue. The replay can
// notice a great many things, but it cannot report one unless the book carries a
// rule with that code and that rule is active. That is what makes the seeded rows
// load-bearing rather than documentation: retire a rule in the interface and the
// findings for it stop, on the very next run, with no code change.
type RuleSet struct {
	byCode map[string]Rule
}

// NewRuleSet indexes the rule book.
func NewRuleSet(rules []Rule) RuleSet {
	byCode := make(map[string]Rule, len(rules))
	for _, r := range rules {
		byCode[r.Code] = r
	}
	return RuleSet{byCode: byCode}
}

// Lookup returns the rule with this code and whether it is there and active.
func (s RuleSet) Lookup(code string) (Rule, bool) {
	r, ok := s.byCode[code]
	if !ok || !r.Active {
		return Rule{}, false
	}
	return r, true
}

// Len is how many rules the book carries, retired ones included.
func (s RuleSet) Len() int { return len(s.byCode) }

// ActiveLen is how many rules are in use.
func (s RuleSet) ActiveLen() int {
	n := 0
	for _, r := range s.byCode {
		if r.Active {
			n++
		}
	}
	return n
}

// Codes lists every code in the book, sorted, retired ones included.
func (s RuleSet) Codes() []string {
	out := make([]string, 0, len(s.byCode))
	for c := range s.byCode {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// --- settings ---------------------------------------------------------------

// Setting keys the replay uses. A setting missing from the database is not an
// error: ReplaySettingsFrom falls back to the figure named beside each key
// below, and the interface says the figure is a default.
const (
	// SettingMinObservations is how many of the counterparty's figures must be
	// present before a report will name a policy at all.
	SettingMinObservations = "min_observations_to_name"
	// SettingMaxFindings caps how many findings one report carries.
	SettingMaxFindings = "max_findings_per_report"
	// SettingMaxRows caps how many rows of a file this app will read.
	SettingMaxRows = "max_input_rows"
	// SettingMaxBytes caps the size of a file this app will read.
	SettingMaxBytes = "max_input_bytes"
	// SettingWitnessBudget caps how many probe rows the witness search tries
	// before it gives up and says so.
	SettingWitnessBudget = "witness_probe_budget"
	// SettingExcerptChars caps how much of a row is quoted back.
	SettingExcerptChars = "excerpt_chars"
)

// Fallback values for the six settings, used only when the row is missing.
//
// None of them is a measurement of anything. They are round numbers chosen so
// that a report stays readable and so that it does not speak with more certainty
// than the number of figures behind it warrants; the interface labels every one
// of them an editable default with no source.
const (
	// DefaultMinObservations is deliberately not one. A single figure leaves a
	// large part of the catalogue standing, and every member of that remainder
	// reproduces it, so naming one of them would be naming one at random.
	DefaultMinObservations = 5
	DefaultMaxFindings     = 500
	DefaultMaxRows         = 5000
	// DefaultMaxBytes is MaxSourceChars, deliberately, and the two must stay
	// equal. This is the size of a file the app will READ; MaxSourceChars is the
	// length of one it will SAVE, restated from the replay_run source_text
	// column's CHECK. A limit a user is shown has to be one the app can honour,
	// and a file is UTF-8, so a cap in bytes can never admit more characters
	// than itself.
	DefaultMaxBytes      = MaxSourceChars
	DefaultWitnessBudget = 20000
	DefaultExcerptChars  = 160
)

// Setting is one operational default. Like Rule and the catalogue it is
// reference-seeded, so it carries provenance.
type Setting struct {
	ID        int64
	Key       string
	Label     string
	Unit      string
	ValueInt  int64
	Source    Source
	UpdatedAt time.Time
}

// ReplaySettings is the six figures the replay actually uses, resolved from the
// stored rows.
type ReplaySettings struct {
	MinObservations int
	MaxFindings     int
	MaxRows         int
	MaxBytes        int
	WitnessBudget   int
	ExcerptChars    int
}

// ReplaySettingsFrom resolves stored rows into the values the replay needs.
// Unknown keys are ignored and a missing or non-positive value falls back to the
// constant above, so a database that has not been seeded yet still produces a
// report rather than an error.
func ReplaySettingsFrom(settings []Setting) ReplaySettings {
	out := ReplaySettings{
		MinObservations: DefaultMinObservations,
		MaxFindings:     DefaultMaxFindings,
		MaxRows:         DefaultMaxRows,
		MaxBytes:        DefaultMaxBytes,
		WitnessBudget:   DefaultWitnessBudget,
		ExcerptChars:    DefaultExcerptChars,
	}
	for _, s := range settings {
		if s.ValueInt <= 0 {
			continue
		}
		switch s.Key {
		case SettingMinObservations:
			out.MinObservations = int(s.ValueInt)
		case SettingMaxFindings:
			out.MaxFindings = int(s.ValueInt)
		case SettingMaxRows:
			out.MaxRows = int(s.ValueInt)
		case SettingMaxBytes:
			out.MaxBytes = int(s.ValueInt)
		case SettingWitnessBudget:
			out.WitnessBudget = int(s.ValueInt)
		case SettingExcerptChars:
			out.ExcerptChars = int(s.ValueInt)
		}
	}
	return out
}

// ValidateSettingValue checks a setting edit. The upper bounds are the ones the
// rest of the app can actually honour, so the rejection names the field instead
// of arriving later as a refusal the reader was never warned about.
func ValidateSettingValue(key string, value int64) FieldErrors {
	errs := FieldErrors{}
	if value <= 0 {
		errs.Add("valueInt", "the value must be greater than zero")
		return errs
	}
	switch key {
	case SettingMinObservations:
		if value > 100000 {
			errs.Add("valueInt", "a report cannot wait for more than 100000 figures")
		}
	case SettingMaxFindings:
		if value > 100000 {
			errs.Add("valueInt", "a report cannot carry more than 100000 findings")
		}
	case SettingMaxRows:
		if value > 200000 {
			errs.Add("valueInt", "this app does not read more than 200000 rows in one file")
		}
	case SettingMaxBytes:
		// The bound is the figure replay_run.source_text is actually CHECKed
		// against. A larger read limit would let a file be read and reported on
		// in full and then refused at the save, with a limit the interface had
		// said was something else.
		if value > MaxSourceChars {
			errs.Add("valueInt", fmt.Sprintf(
				"this app does not read files larger than %d bytes", MaxSourceChars))
		}
	case SettingWitnessBudget:
		if value > 1000000 {
			errs.Add("valueInt", "the witness search does not try more than 1000000 probe rows")
		}
	case SettingExcerptChars:
		if value > 2000 {
			errs.Add("valueInt", "an excerpt cannot be longer than 2000 characters")
		}
	}
	return errs
}
