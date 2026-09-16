/// The rule codes, ported from backend/domain/codes.go.
///
/// A code is a promise: it identifies the same thing in every version of this
/// app, so a script that greps for one keeps working and a rule somebody has
/// re-graded keeps its identity.
library;

// The input file.
const String ruleNoHeader = 'RW-IN-NO-HEADER';
const String ruleColumnUnknown = 'RW-IN-COLUMN-UNKNOWN';
const String ruleColumnMissing = 'RW-IN-COLUMN-MISSING';
const String ruleColumnRepeated = 'RW-IN-COLUMN-REPEATED';
const String ruleFieldCount = 'RW-IN-FIELD-COUNT';
const String ruleUnterminatedQuote = 'RW-IN-UNTERMINATED-QUOTE';
const String ruleNotANumber = 'RW-IN-NOT-A-NUMBER';
const String ruleTooManyPlaces = 'RW-IN-TOO-MANY-PLACES';
const String ruleRatioRange = 'RW-IN-RATIO-RANGE';
const String ruleLineLabel = 'RW-IN-LINE-LABEL';
const String ruleLineRepeated = 'RW-IN-LINE-REPEATED';
const String ruleTotalRepeated = 'RW-IN-TOTAL-REPEATED';
const String ruleTotalHasInputs = 'RW-IN-TOTAL-HAS-INPUTS';
const String ruleLineMissingInput = 'RW-IN-LINE-MISSING-INPUT';
const String ruleDocMissing = 'RW-IN-DOC-MISSING';
const String ruleNoLines = 'RW-IN-NO-LINES';
const String ruleNoFigures = 'RW-IN-NO-FIGURES';

// What the replay concluded.
const String ruleSpaceEmpty = 'RW-RP-SPACE-EMPTY';
const String ruleSpaceNarrowed = 'RW-RP-SPACE-NARROWED';
const String ruleInertDimension = 'RW-RP-INERT-DIMENSION';
const String ruleRefuted = 'RW-RP-REFUTED';
const String ruleDetermined = 'RW-RP-DETERMINED';
const String ruleUndetermined = 'RW-RP-UNDETERMINED';
const String ruleListsDoNotCombine = 'RW-RP-LISTS-DO-NOT-COMBINE';
const String ruleWitness = 'RW-RP-WITNESS';
const String ruleNoWitnessFound = 'RW-RP-NO-WITNESS-FOUND';
const String ruleThinEvidence = 'RW-RP-THIN-EVIDENCE';
const String ruleNoDiscrimination = 'RW-RP-NO-DISCRIMINATION';
const String ruleNoExactMatch = 'RW-RP-NO-EXACT-MATCH';
const String ruleResidualFingerprint = 'RW-RP-RESIDUAL-FINGERPRINT';
const String ruleQuantumOutside = 'RW-RP-QUANTUM-OUTSIDE-SPACE';
const String ruleOverflow = 'RW-RP-FIGURE-TOO-LARGE';

/// Every code this port can produce, in the order the rule book ships them.
const List<String> allRuleCodes = <String>[
  ruleNoHeader,
  ruleColumnUnknown,
  ruleColumnMissing,
  ruleColumnRepeated,
  ruleFieldCount,
  ruleUnterminatedQuote,
  ruleNotANumber,
  ruleTooManyPlaces,
  ruleRatioRange,
  ruleLineLabel,
  ruleLineRepeated,
  ruleTotalRepeated,
  ruleTotalHasInputs,
  ruleLineMissingInput,
  ruleDocMissing,
  ruleNoLines,
  ruleNoFigures,
  ruleSpaceEmpty,
  ruleSpaceNarrowed,
  ruleInertDimension,
  ruleRefuted,
  ruleDetermined,
  ruleUndetermined,
  ruleListsDoNotCombine,
  ruleWitness,
  ruleNoWitnessFound,
  ruleThinEvidence,
  ruleNoDiscrimination,
  ruleNoExactMatch,
  ruleResidualFingerprint,
  ruleQuantumOutside,
  ruleOverflow,
];
