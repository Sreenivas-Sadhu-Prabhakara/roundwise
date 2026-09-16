package domain

// The rule codes.
//
// A code is a promise: it identifies the same thing in every version of this
// app, so a script that greps for one keeps working and a rule somebody has
// re-graded keeps its identity. A code is never reused for a different thing and
// never renamed to mean something else.
//
// The middle part says which family the rule belongs to -- IN for something
// about the file you handed over, RP for something the replay concluded. The
// tier that counts is the one in the rule book, which a reader may have changed.
const (
	// --- the input file ---------------------------------------------------
	RuleNoHeader          = "RW-IN-NO-HEADER"
	RuleColumnUnknown     = "RW-IN-COLUMN-UNKNOWN"
	RuleColumnMissing     = "RW-IN-COLUMN-MISSING"
	RuleColumnRepeated    = "RW-IN-COLUMN-REPEATED"
	RuleFieldCount        = "RW-IN-FIELD-COUNT"
	RuleUnterminatedQuote = "RW-IN-UNTERMINATED-QUOTE"
	RuleNotANumber        = "RW-IN-NOT-A-NUMBER"
	RuleTooManyPlaces     = "RW-IN-TOO-MANY-PLACES"
	RuleRatioRange        = "RW-IN-RATIO-RANGE"
	RuleLineLabel         = "RW-IN-LINE-LABEL"
	RuleLineRepeated      = "RW-IN-LINE-REPEATED"
	RuleTotalRepeated     = "RW-IN-TOTAL-REPEATED"
	RuleTotalHasInputs    = "RW-IN-TOTAL-HAS-INPUTS"
	RuleLineMissingInput  = "RW-IN-LINE-MISSING-INPUT"
	RuleDocMissing        = "RW-IN-DOC-MISSING"
	RuleNoLines           = "RW-IN-NO-LINES"
	RuleNoFigures         = "RW-IN-NO-FIGURES"

	// --- what the replay concluded ----------------------------------------
	RuleSpaceEmpty          = "RW-RP-SPACE-EMPTY"
	RuleSpaceNarrowed       = "RW-RP-SPACE-NARROWED"
	RuleInertDimension      = "RW-RP-INERT-DIMENSION"
	RuleRefuted             = "RW-RP-REFUTED"
	RuleDetermined          = "RW-RP-DETERMINED"
	RuleUndetermined        = "RW-RP-UNDETERMINED"
	RuleListsDoNotCombine   = "RW-RP-LISTS-DO-NOT-COMBINE"
	RuleWitness             = "RW-RP-WITNESS"
	RuleNoWitnessFound      = "RW-RP-NO-WITNESS-FOUND"
	RuleThinEvidence        = "RW-RP-THIN-EVIDENCE"
	RuleNoDiscrimination    = "RW-RP-NO-DISCRIMINATION"
	RuleNoExactMatch        = "RW-RP-NO-EXACT-MATCH"
	RuleResidualFingerprint = "RW-RP-RESIDUAL-FINGERPRINT"
	RuleQuantumOutside      = "RW-RP-QUANTUM-OUTSIDE-SPACE"
	RuleOverflow            = "RW-RP-FIGURE-TOO-LARGE"
)

// AllRuleCodes is every code this package can produce, in the order the rule
// book ships them.
//
// It exists so that a test can assert the rule book and the code have not
// drifted apart: a rule book row nothing can produce is a promise nothing keeps,
// and a code with no rule book row produces a finding that cannot be explained,
// re-graded or switched off.
var AllRuleCodes = []string{
	RuleNoHeader,
	RuleColumnUnknown,
	RuleColumnMissing,
	RuleColumnRepeated,
	RuleFieldCount,
	RuleUnterminatedQuote,
	RuleNotANumber,
	RuleTooManyPlaces,
	RuleRatioRange,
	RuleLineLabel,
	RuleLineRepeated,
	RuleTotalRepeated,
	RuleTotalHasInputs,
	RuleLineMissingInput,
	RuleDocMissing,
	RuleNoLines,
	RuleNoFigures,

	RuleSpaceEmpty,
	RuleSpaceNarrowed,
	RuleInertDimension,
	RuleRefuted,
	RuleDetermined,
	RuleUndetermined,
	RuleListsDoNotCombine,
	RuleWitness,
	RuleNoWitnessFound,
	RuleThinEvidence,
	RuleNoDiscrimination,
	RuleNoExactMatch,
	RuleResidualFingerprint,
	RuleQuantumOutside,
	RuleOverflow,
}
