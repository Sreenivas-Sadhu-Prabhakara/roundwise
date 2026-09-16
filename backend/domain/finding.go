package domain

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// SampleReferencePrefix marks a saved run as made up.
//
// db/seed/demo.sql gives every run it inserts this prefix, and the interface
// shows a SAMPLE marker on any run whose reference carries it. That only means
// anything while both directions hold: a made-up run must always carry it, and a
// real one must never be able to. RunInput.Validate enforces the second half, so
// nobody can save a run over their own file that the interface would then label
// as fiction. The first half is checked against the live demo seed by
// scripts/verify.sh.
//
// The Flutter side declares the same string in app/lib/domain/models.dart, and
// the gate fails if the two halves disagree.
const SampleReferencePrefix = "DEMO-"

// Finding is one thing the report says, anchored where it can be checked.
//
// Row is the 1-based physical row of the input file. A finding about a figure
// points at the row that figure was written on; a finding about the policy space
// as a whole points at row 0, which the renderer shows as no row rather than as
// row zero. An anchor that points at the wrong row is a false claim, so the
// number is carried from the reader all the way here rather than recomputed at
// the end.
type Finding struct {
	// FindingNo is the finding's 1-based position in the report, in report
	// order. It is what a saved run's rows are keyed by.
	FindingNo int
	// RuleCode is the rule book row this finding is explained by.
	RuleCode string
	// Row is the physical row of the input file, or 0 for a finding about the
	// whole run.
	Row int
	// Doc is the document reference the finding is about, when it is about one.
	Doc string
	// Line is how the finding names the place inside the document: "line 2",
	// "total", or empty.
	Line string
	// Field is the column the finding is about, when it is about one.
	Field string
	// Excerpt is the row as it was written, truncated to the excerpt-length
	// setting.
	Excerpt string
	// Detail says what was actually found, here, in this file. The rule's Title
	// says what this kind of finding is; Detail says what this run found.
	Detail string

	// The next four are copied from the rule book row at replay time, so a saved
	// run keeps the wording it was produced under even if the book is edited
	// afterwards.
	Tier        Tier
	RuleTitle   string
	Explanation string
	LeavesOpen  string
}

// Where renders the anchor the way every screen and the command line print it:
// the document, then the place inside it, then the column.
func (f Finding) Where() string {
	parts := []string{}
	if f.Doc != "" {
		parts = append(parts, f.Doc)
	}
	if f.Line != "" {
		parts = append(parts, f.Line)
	}
	if f.Field != "" {
		parts = append(parts, f.Field)
	}
	return strings.Join(parts, " ")
}

// Report is everything one run of the replay concluded.
type Report struct {
	// Filename is what the caller called the file. It is a label, not a path
	// this app opens: the domain does no file I/O.
	Filename string
	// RowCount is the number of physical rows in the file.
	RowCount int
	// DocumentCount is how many documents were read out of it.
	DocumentCount int
	// ObservationCount is how many of the counterparty's figures were found and
	// compared. It is the number that decides whether this report is allowed to
	// name a policy at all.
	ObservationCount int
	// Findings are in report order: by row, then by rule code, so two runs over
	// the same bytes produce the same list in the same order.
	Findings []Finding
	// TierCounts holds how many findings landed in each tier, indexed by tier
	// number 1 to 4. Index 0 counts findings whose rule carries a tier outside
	// the four-way scale.
	TierCounts [5]int
	// Truncated is true when the findings list was cut at the max-findings
	// setting, so a reader is never shown a short list as if it were the whole
	// one.
	Truncated   bool
	TruncatedAt int
	// TooLarge is true when the file was longer than the size or row limit and
	// was not read at all. The report is then empty and says so rather than
	// reporting that nothing was wrong.
	TooLarge   bool
	SizeBytes  int
	LimitBytes int
	RowLimit   int
	// RulesConsidered is how many active rules the rule book offered.
	RulesConsidered int

	// Verdict is what the replay concluded about the policy. It is empty when
	// nothing was replayed, which happens when the file could not be read.
	Verdict Verdict
}

// Clean reports whether the file was read, every figure in it was reproduced by
// something in the catalogue, and nothing was left open.
//
// It is deliberately NOT "the report has no findings". Most of what this app
// prints is good news -- a dimension pinned down, a candidate a row refuted, a
// dimension that cannot matter and the argument for why -- and a report full of
// those has answered the question rather than failed. What makes a file unclean
// is a figure nothing reproduces (tier 1), a question the figures leave open
// (tier 2), or a row that could not be read at all (tier 4).
//
// A file that was too large to read is never clean: nothing was replayed, so
// nothing is settled.
//
// On a real counterparty's file this is rare, and the honest-limits block says
// so. It is what the command line's exit status means, so a script downstream
// can branch on "fully explained and fully determined" without reading the text.
func (r Report) Clean() bool {
	if r.TooLarge {
		return false
	}
	return r.TierCounts[TierNoMatch] == 0 &&
		r.TierCounts[TierOpen] == 0 &&
		r.TierCounts[TierInput] == 0 &&
		r.TierCounts[0] == 0
}

// OpenOrWrong is how many findings are the kind that make a file unclean. It is
// what the command line counts before it chooses an exit status.
func (r Report) OpenOrWrong() int {
	return r.TierCounts[TierNoMatch] + r.TierCounts[TierOpen] +
		r.TierCounts[TierInput] + r.TierCounts[0]
}

// Count is how many findings the report carries.
func (r Report) Count() int { return len(r.Findings) }

// CountAtTier is how many findings landed in one tier.
func (r Report) CountAtTier(t Tier) int {
	if t < 0 || int(t) >= len(r.TierCounts) {
		return 0
	}
	return r.TierCounts[t]
}

// Worst is the most serious tier present, taking tier 1 as most serious, and
// false when the report carries no finding at all.
func (r Report) Worst() (Tier, bool) {
	for t := TierLowest; t <= TierHighest; t++ {
		if r.TierCounts[t] > 0 {
			return Tier(t), true
		}
	}
	if r.TierCounts[0] > 0 {
		return Tier(0), true
	}
	return 0, false
}

// TierSummary names how many findings landed in each tier that has any.
func (r Report) TierSummary() string {
	parts := []string{}
	for t := TierLowest; t <= TierHighest; t++ {
		if n := r.TierCounts[t]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, Tier(t).Label()))
		}
	}
	if n := r.TierCounts[0]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", n, Tier(0).Label()))
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, "; ")
}

// RuleCount is one row of Report.ByRule.
type RuleCount struct {
	Code  string
	Count int
}

// ByRule counts the findings per rule code, most first, then by code. It is what
// the interface's summary column shows.
func (r Report) ByRule() []RuleCount {
	counts := map[string]int{}
	for _, f := range r.Findings {
		counts[f.RuleCode]++
	}
	out := make([]RuleCount, 0, len(counts))
	for code, n := range counts {
		out = append(out, RuleCount{Code: code, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// sortFindings puts the list in report order and numbers it. Sorting by row,
// then code, then detail makes the order total, so the same bytes always produce
// the same report -- which is what lets a saved run be compared against a fresh
// one in a test.
func sortFindings(findings []Finding) []Finding {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Row != findings[j].Row {
			return findings[i].Row < findings[j].Row
		}
		if findings[i].RuleCode != findings[j].RuleCode {
			return findings[i].RuleCode < findings[j].RuleCode
		}
		return findings[i].Detail < findings[j].Detail
	})
	for i := range findings {
		findings[i].FindingNo = i + 1
	}
	return findings
}

// excerptOf truncates a row for display, counting characters rather than bytes
// so a multi-byte character is never cut in half.
func excerptOf(text string, limit int) string {
	if limit <= 0 {
		limit = DefaultExcerptChars
	}
	text = strings.TrimRight(text, " \t")
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit]) + "…"
}
