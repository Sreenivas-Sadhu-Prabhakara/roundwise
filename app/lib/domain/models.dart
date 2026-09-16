/// The shapes every screen works in.
///
/// Each one can be built two ways: read off the wire from the Go service, or
/// produced by the Dart replay in this same directory for the browser
/// demonstration. Nothing above this line knows which it has.
library;

import 'decimal.dart';
import 'policy.dart';

export 'compute.dart' show Document, Line, Observation, Figures, fieldLabel;
export 'policy.dart'
    show
        Catalogue,
        CatalogueValue,
        InertSummary,
        Policy,
        dimAlloc,
        dimMode,
        dimOrder,
        dimQuantum,
        dimStage,
        dimensionLabel,
        dimensionLabelPlural,
        dimensions,
        inert,
        inertDisplay,
        inertProof;

/// Where a row's current values came from.
///
/// This is the whole of the reference-seed merge rule as the interface sees it:
/// a `seed` row still carries what this app shipped and the next reference seed
/// may update it; a `user` row is somebody's own judgement and the seed will
/// never touch it again. Every screen that shows one has to say which it is.
enum Source {
  seed('seed'),
  user('user');

  const Source(this.wire);

  final String wire;

  bool get isDefault => this == Source.seed;

  /// Parses the wire value. An unknown value is treated as the user's, which is
  /// the safe direction: a row wrongly shown as somebody's own judgement invites
  /// a second look, a row wrongly shown as a shipped default invites a shrug.
  static Source fromWire(String? s) =>
      s == Source.seed.wire ? Source.seed : Source.user;
}

/// The marker that says a saved run is made up.
///
/// db/seed/demo.sql gives every sample run this prefix and the interface shows a
/// SAMPLE banner for any run whose reference carries it. The same string is
/// declared in backend/domain, and scripts/verify.sh fails if the two halves
/// disagree, because a marker only means something while both hold.
const String sampleReferencePrefix = 'DEMO-';

/// What a finding costs the reader, on a four-way axis that runs from most
/// serious to least.
///
/// The axis is about how much of the question is still open after the finding,
/// not about how alarming it sounds. That matters more here than it would in
/// most tools, because the failure mode of a program that infers a policy from
/// figures is to sound as though it has answered a question it has only
/// narrowed.
class Tier {
  const Tier(this.value);

  final int value;

  /// Nothing in the catalogue reproduces the figures at all.
  static const Tier noMatch = Tier(1);

  /// A row of the file could not be read, so it took no part in the answer.
  static const Tier input = Tier(2);

  /// The figures do not settle the question.
  static const Tier open = Tier(3);

  /// Settled, and the report says why.
  static const Tier proof = Tier(4);

  static const int lowest = 1;
  static const int highest = 4;

  /// The four, in the order a report sorts them.
  static const List<Tier> all = <Tier>[noMatch, input, open, proof];

  bool get known => value >= lowest && value <= highest;

  /// The tier in words. A tier outside the four says so rather than rendering as
  /// a number the reader has no way to interpret.
  String get label {
    switch (value) {
      case 1:
        return 'nothing in the catalogue reproduces these figures';
      case 2:
        return 'this row could not be read';
      case 3:
        return 'the figures do not settle this';
      case 4:
        return 'settled, and here is why';
      default:
        return 'outside the four-way scale';
    }
  }

  /// The one-word form, which is what the command line prints in its left column
  /// and what the interface shows on a badge.
  String get short {
    switch (value) {
      case 1:
        return 'nomatch';
      case 2:
        return 'input';
      case 3:
        return 'open';
      case 4:
        return 'settled';
      default:
        return 'other';
    }
  }

  @override
  bool operator ==(Object other) => other is Tier && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'Tier($value)';
}

/// One row of the rule book: something a report is allowed to say, with what a
/// finding of that kind does not settle.
class Rule {
  const Rule({
    required this.code,
    required this.title,
    required this.tier,
    required this.explanation,
    required this.leavesOpen,
    required this.active,
    required this.source,
  });

  final String code;
  final String title;
  final Tier tier;
  final String explanation;

  /// What a finding of this kind does NOT settle. It travels with the finding
  /// into the report and into the terminal, because the single largest way a
  /// tool like this misleads is by sounding like it has answered a question it
  /// has only narrowed.
  final String leavesOpen;
  final bool active;
  final Source source;

  bool get isDefault => source.isDefault;

  Rule copyWith({
    String? title,
    Tier? tier,
    String? explanation,
    String? leavesOpen,
    bool? active,
    Source? source,
  }) =>
      Rule(
        code: code,
        title: title ?? this.title,
        tier: tier ?? this.tier,
        explanation: explanation ?? this.explanation,
        leavesOpen: leavesOpen ?? this.leavesOpen,
        active: active ?? this.active,
        source: source ?? this.source,
      );

  static Rule fromJson(Map<String, dynamic> json) => Rule(
        code: json['code'] as String? ?? '',
        title: json['title'] as String? ?? '',
        tier: Tier((json['tier'] as num?)?.toInt() ?? 0),
        explanation: json['explanation'] as String? ?? '',
        leavesOpen: json['leavesOpen'] as String? ?? '',
        active: json['active'] as bool? ?? false,
        source: Source.fromWire(json['source'] as String?),
      );
}

/// An edit to one rule. Every editable field is replaced, so there is no partial
/// update whose omitted fields have to be guessed at.
class RuleUpdate {
  const RuleUpdate({
    required this.title,
    required this.tier,
    required this.explanation,
    required this.leavesOpen,
  });

  final String title;
  final Tier tier;
  final String explanation;
  final String leavesOpen;

  Map<String, dynamic> toJson() => <String, dynamic>{
        'title': title,
        'tier': tier.value,
        'explanation': explanation,
        'leavesOpen': leavesOpen,
      };
}

/// One operational default.
class Setting {
  const Setting({
    required this.key,
    required this.label,
    required this.unit,
    required this.valueInt,
    required this.source,
  });

  final String key;
  final String label;
  final String unit;
  final int valueInt;
  final Source source;

  bool get isDefault => source.isDefault;

  Setting copyWith({int? valueInt, Source? source}) => Setting(
        key: key,
        label: label,
        unit: unit,
        valueInt: valueInt ?? this.valueInt,
        source: source ?? this.source,
      );

  static Setting fromJson(Map<String, dynamic> json) => Setting(
        key: json['key'] as String? ?? '',
        label: json['label'] as String? ?? '',
        unit: json['unit'] as String? ?? '',
        valueInt: (json['valueInt'] as num?)?.toInt() ?? 0,
        source: Source.fromWire(json['source'] as String?),
      );
}

/// One thing the report says, anchored where it can be checked.
class Finding {
  const Finding({
    required this.findingNo,
    required this.ruleCode,
    required this.row,
    required this.doc,
    required this.line,
    required this.field,
    required this.excerpt,
    required this.detail,
    required this.tier,
    required this.ruleTitle,
    required this.explanation,
    required this.leavesOpen,
  });

  final int findingNo;
  final String ruleCode;

  /// The physical row of the input file, or 0 for a finding about the whole run.
  final int row;
  final String doc;
  final String line;
  final String field;
  final String excerpt;
  final String detail;

  final Tier tier;
  final String ruleTitle;
  final String explanation;
  final String leavesOpen;

  /// The row as a report renders it: a dash where the finding is about the whole
  /// run rather than about a row.
  String get rowDisplay => row > 0 ? '$row' : '-';

  /// The anchor, in the words every screen prints: the document, then the place
  /// inside it, then the column.
  String get where => <String>[doc, line, field]
      .where((s) => s.isNotEmpty)
      .join(' ');

  static Finding fromJson(Map<String, dynamic> json) => Finding(
        findingNo: (json['findingNo'] as num?)?.toInt() ?? 0,
        ruleCode: json['ruleCode'] as String? ?? '',
        row: (json['row'] as num?)?.toInt() ?? 0,
        doc: json['doc'] as String? ?? '',
        line: json['line'] as String? ?? '',
        field: json['field'] as String? ?? '',
        excerpt: json['excerpt'] as String? ?? '',
        detail: json['detail'] as String? ?? '',
        tier: Tier((json['tier'] as num?)?.toInt() ?? 0),
        ruleTitle: json['ruleTitle'] as String? ?? '',
        explanation: json['explanation'] as String? ?? '',
        leavesOpen: json['leavesOpen'] as String? ?? '',
      );
}

/// One figure the counterparty could send back, and what would still be
/// standing if they did.
class WitnessAnswer {
  WitnessAnswer({
    required this.figure,
    required this.values,
    this.candidates = 0,
  });

  /// The answer.
  final String figure;

  /// The values of the dimension carried by the survivors that produce it, in
  /// catalogue order. [inert] appears here when a survivor that produces it is
  /// one the dimension cannot change at all.
  final List<String> values;

  /// How many survivors produce it.
  int candidates;

  static WitnessAnswer fromJson(Map<String, dynamic> json) => WitnessAnswer(
        figure: json['figure'] as String? ?? '',
        values: ((json['values'] as List<dynamic>?) ?? <dynamic>[])
            .map((v) => v as String)
            .toList(),
        candidates: (json['candidates'] as num?)?.toInt() ?? 0,
      );
}

/// A document whose answer would narrow, or settle, one dimension.
///
/// What it claims is checked against EVERY surviving candidate, not against the
/// two it was found from. [answers] is the whole answer key: each figure the
/// counterparty could send back, and every value of the dimension still possible
/// if they send it. When each answer leaves exactly one value the witness
/// settles the dimension and says so; when an answer leaves several it says
/// that instead.
class Witness {
  const Witness({
    required this.dimension,
    required this.rows,
    required this.ask,
    required this.answers,
    required this.settles,
  });

  /// The dimension the answer key is about.
  final String dimension;

  /// The probe written as a file: the header, the lines, then the total row,
  /// with the counterparty's columns left blank for them to fill in.
  final List<String> rows;

  /// The figure the counterparty is being asked for.
  final String ask;

  /// Every figure a surviving candidate makes of that figure, in ascending
  /// order, with the values each answer would leave standing.
  final List<WitnessAnswer> answers;

  /// True when every answer leaves exactly one value, so whatever the
  /// counterparty replies the dimension is settled.
  final bool settles;

  String get fileText => '${rows.join('\n')}\n';

  /// The word for what this witness does. Nothing in this app prints "settle"
  /// for a question that does not.
  String get verb => settles ? 'settle' : 'narrow';

  /// The answer key in words: each figure the counterparty could send back, and
  /// what it would leave.
  String get answerText => _answerParts.join('; ');

  List<String> get _answerParts => answers
      .map((a) =>
          '${a.figure} ${a.values.length == 1 ? "means" : "leaves"} ${witnessValues(a.values)}')
      .toList();

  /// The answer key trimmed to fit a one-line finding, with a count of what was
  /// left out. It never trims silently: a key that did not fit says so, and the
  /// whole of it is printed under the document.
  String answerTextWithin(int limit) {
    final parts = _answerParts;
    final max = limit <= 0 ? witnessAnswerChars : limit;
    final shown = <String>[];
    var used = 0;
    for (var i = 0; i < parts.length; i++) {
      if (i > 0 && used + 2 + parts[i].length > max) break;
      shown.add(parts[i]);
      used += parts[i].length + 2;
    }
    var text = shown.join('; ');
    final left = parts.length - shown.length;
    if (left > 0) {
      text += '; and $left more '
          '${left == 1 ? 'answer' : 'answers'}, printed in full with the '
          'document below';
    }
    return text;
  }

  static Witness? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    return Witness(
      dimension: json['dimension'] as String? ?? '',
      rows: ((json['rows'] as List<dynamic>?) ?? <dynamic>[])
          .map((r) => r as String)
          .toList(),
      ask: json['ask'] as String? ?? '',
      answers: ((json['answers'] as List<dynamic>?) ?? <dynamic>[])
          .map((a) => WitnessAnswer.fromJson(a as Map<String, dynamic>))
          .toList(),
      settles: json['settles'] as bool? ?? false,
    );
  }
}

/// How much of an answer key a one-line finding carries. The whole key is
/// printed under the document in the verdict block.
const int witnessAnswerChars = 480;

/// Renders the values one answer leaves. An [inert] among them is written out
/// rather than shown as a dash: the reader is being told that the answer is also
/// consistent with a candidate the dimension cannot change, which is a sentence
/// and not a symbol.
String witnessValues(List<String> values) {
  final out = values
      .map((v) => v == inert ? 'a candidate it cannot change' : v)
      .toList();
  if (out.isEmpty) return '';
  if (out.length == 1) return out.first;
  if (out.length == 2) return '${out[0]} or ${out[1]}';
  return '${out.sublist(0, out.length - 1).join(', ')} or ${out.last}';
}

/// What the file settled about one dimension.
class DimensionVerdict {
  const DimensionVerdict({
    required this.dimension,
    required this.values,
    required this.inertFor,
    required this.inertProofText,
    required this.determined,
    required this.witness,
    required this.witnessProbes,
    required this.witnessSearched,
  });

  final String dimension;

  /// The values still standing among the survivors, counting only survivors for
  /// which the dimension is live.
  final List<String> values;

  /// The surviving stages under which this dimension cannot matter at all.
  final List<String> inertFor;
  final String inertProofText;
  final bool determined;
  final Witness? witness;
  final int witnessProbes;
  final bool witnessSearched;

  String get label => dimensionLabel(dimension);

  /// True when one value is left among the survivors that exercise the dimension
  /// at all, while other survivors make it inert. It is a weaker claim than
  /// [determined] and the interface prints it as a weaker one.
  bool get determinedWhereLive =>
      !determined && values.length == 1 && inertFor.isNotEmpty;

  static DimensionVerdict fromJson(Map<String, dynamic> json) =>
      DimensionVerdict(
        dimension: json['dimension'] as String? ?? '',
        values: ((json['values'] as List<dynamic>?) ?? <dynamic>[])
            .map((v) => v as String)
            .toList(),
        inertFor: ((json['inertFor'] as List<dynamic>?) ?? <dynamic>[])
            .map((v) => v as String)
            .toList(),
        inertProofText: json['inertProof'] as String? ?? '',
        determined: json['determined'] as bool? ?? false,
        witness: Witness.fromJson(json['witness'] as Map<String, dynamic>?),
        witnessProbes: (json['witnessProbes'] as num?)?.toInt() ?? 0,
        witnessSearched: json['witnessSearched'] as bool? ?? false,
      );
}

/// The nearest candidate when nothing matched, and the shape of its error.
class BestFit {
  const BestFit({
    required this.policy,
    required this.matched,
    required this.totalError,
    required this.residuals,
    required this.residualsTruncated,
    required this.stepGcd,
    required this.stepOutsideCatalogue,
  });

  final String policy;
  final int matched;
  final String totalError;
  final List<String> residuals;
  final bool residualsTruncated;

  /// The largest amount that divides every figure the counterparty stated.
  final String stepGcd;
  final bool stepOutsideCatalogue;

  static BestFit? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    return BestFit(
      policy: (json['policy'] as Map<String, dynamic>?)?['oneLine'] as String? ?? '',
      matched: (json['matched'] as num?)?.toInt() ?? 0,
      totalError: json['totalError'] as String? ?? '',
      residuals: ((json['residuals'] as List<dynamic>?) ?? <dynamic>[])
          .map((v) => v as String)
          .toList(),
      residualsTruncated: json['residualsTruncated'] as bool? ?? false,
      stepGcd: json['stepGcd'] as String? ?? '',
      stepOutsideCatalogue: json['stepOutsideCatalogue'] as bool? ?? false,
    );
  }
}

/// What the replay concluded: how large the space was, what is left of it, what
/// was settled and what was not.
class Verdict {
  const Verdict({
    required this.tuples,
    required this.behaviours,
    required this.observedBehaviours,
    required this.survivors,
    required this.survivorCount,
    required this.eliminated,
    required this.spaceComplete,
    required this.missingDimensions,
    required this.narrowed,
    required this.spaceSummary,
    required this.inert,
    required this.dimensionVerdicts,
    required this.marginalCombinations,
    required this.named,
    required this.minObservations,
    required this.observations,
    required this.bestFit,
  });

  /// The raw cross product of the catalogue.
  final int tuples;

  /// How many of those tuples are distinct FUNCTIONS. The difference is the
  /// inert dimensions, and it is proved before anything is replayed.
  final int behaviours;

  /// How many distinct sets of figures those functions produced on this file.
  final int observedBehaviours;

  final List<String> survivors;
  final int survivorCount;

  /// How many candidates the figures ruled out. A report that has eliminated
  /// nothing has learnt nothing, whatever is left standing.
  final int eliminated;

  final bool spaceComplete;
  final List<String> missingDimensions;
  final bool narrowed;
  final String spaceSummary;
  final List<InertSummary> inert;
  final List<DimensionVerdict> dimensionVerdicts;

  /// How many policies the per-dimension lists in [dimensionVerdicts] imply,
  /// with the inert dimensions collapsed the way the enumeration collapses them.
  ///
  /// Those lists are MARGINALS -- what is left of each dimension on its own --
  /// and a reader who combines them is reading something the file may have
  /// refuted. Every survivor is inside the rectangle they describe; the
  /// rectangle is not inside the survivors.
  final int marginalCombinations;

  /// Whether this report is allowed to name a policy at all.
  final bool named;
  final int minObservations;
  final int observations;
  final BestFit? bestFit;

  static const Verdict empty = Verdict(
    tuples: 0,
    behaviours: 0,
    observedBehaviours: 0,
    survivors: <String>[],
    survivorCount: 0,
    eliminated: 0,
    spaceComplete: true,
    missingDimensions: <String>[],
    narrowed: false,
    spaceSummary: '',
    inert: <InertSummary>[],
    dimensionVerdicts: <DimensionVerdict>[],
    marginalCombinations: 0,
    named: false,
    minObservations: 0,
    observations: 0,
    bestFit: null,
  );

  static Verdict fromJson(Map<String, dynamic> json) => Verdict(
        tuples: (json['tuples'] as num?)?.toInt() ?? 0,
        behaviours: (json['behaviours'] as num?)?.toInt() ?? 0,
        observedBehaviours: (json['observedBehaviours'] as num?)?.toInt() ?? 0,
        survivors: ((json['survivors'] as List<dynamic>?) ?? <dynamic>[])
            .map((v) => (v as Map<String, dynamic>)['oneLine'] as String? ?? '')
            .toList(),
        survivorCount: (json['survivorCount'] as num?)?.toInt() ?? 0,
        eliminated: (json['eliminated'] as num?)?.toInt() ?? 0,
        spaceComplete: json['spaceComplete'] as bool? ?? true,
        missingDimensions:
            ((json['missingDimensions'] as List<dynamic>?) ?? <dynamic>[])
                .map((v) => v as String)
                .toList(),
        narrowed: json['narrowed'] as bool? ?? false,
        spaceSummary: json['spaceSummary'] as String? ?? '',
        inert: ((json['inert'] as List<dynamic>?) ?? <dynamic>[]).map((v) {
          final m = v as Map<String, dynamic>;
          return InertSummary(
            stage: m['stage'] as String? ?? '',
            inertFor: ((m['inert'] as List<dynamic>?) ?? <dynamic>[])
                .map((s) => s as String)
                .toList(),
            tuples: (m['tuples'] as num?)?.toInt() ?? 0,
            behaviours: (m['behaviours'] as num?)?.toInt() ?? 0,
          );
        }).toList(),
        dimensionVerdicts:
            ((json['dimensions'] as List<dynamic>?) ?? <dynamic>[])
                .map((v) => DimensionVerdict.fromJson(v as Map<String, dynamic>))
                .toList(),
        marginalCombinations:
            (json['marginalCombinations'] as num?)?.toInt() ?? 0,
        named: json['named'] as bool? ?? false,
        minObservations: (json['minObservations'] as num?)?.toInt() ?? 0,
        observations: (json['observations'] as num?)?.toInt() ?? 0,
        bestFit: BestFit.fromJson(json['bestFit'] as Map<String, dynamic>?),
      );
}

/// Everything one run of the replay concluded.
class Report {
  const Report({
    required this.filename,
    required this.rowCount,
    required this.documentCount,
    required this.observationCount,
    required this.findings,
    required this.tierCounts,
    required this.truncated,
    required this.truncatedAt,
    required this.tooLarge,
    required this.sizeBytes,
    required this.limitBytes,
    required this.rowLimit,
    required this.rulesConsidered,
    required this.verdict,
  });

  final String filename;
  final int rowCount;
  final int documentCount;

  /// How many of the counterparty's figures were found and compared. It is the
  /// number that decides whether the report is allowed to name a policy.
  final int observationCount;
  final List<Finding> findings;

  /// How many findings landed in each tier, indexed by tier number 1 to 4. Index
  /// 0 counts findings whose rule carries a tier outside the four-way scale.
  final List<int> tierCounts;

  final bool truncated;
  final int truncatedAt;
  final bool tooLarge;
  final int sizeBytes;
  final int limitBytes;
  final int rowLimit;
  final int rulesConsidered;
  final Verdict verdict;

  int get findingCount => findings.length;

  /// How many findings are the kind that make a file unclean.
  int get openOrWrong =>
      tierCounts[Tier.noMatch.value] +
      tierCounts[Tier.input.value] +
      tierCounts[Tier.open.value] +
      tierCounts[0];

  /// Whether the file was read, every figure in it was reproduced by something
  /// in the catalogue, and nothing was left open.
  ///
  /// It is deliberately NOT "the report has no findings". Most of what this app
  /// prints is good news, and a report full of that has answered the question
  /// rather than failed.
  bool get clean => !tooLarge && openOrWrong == 0;

  static Report fromJson(Map<String, dynamic> json) {
    final counts = List<int>.filled(5, 0);
    for (final v in (json['tierCounts'] as List<dynamic>?) ?? <dynamic>[]) {
      final m = v as Map<String, dynamic>;
      final tier = (m['tier'] as num?)?.toInt() ?? 0;
      if (tier >= 0 && tier < counts.length) {
        counts[tier] = (m['count'] as num?)?.toInt() ?? 0;
      }
    }
    return Report(
      filename: json['filename'] as String? ?? '',
      rowCount: (json['rowCount'] as num?)?.toInt() ?? 0,
      documentCount: (json['documentCount'] as num?)?.toInt() ?? 0,
      observationCount: (json['observationCount'] as num?)?.toInt() ?? 0,
      findings: ((json['findings'] as List<dynamic>?) ?? <dynamic>[])
          .map((f) => Finding.fromJson(f as Map<String, dynamic>))
          .toList(),
      tierCounts: counts,
      truncated: json['truncated'] as bool? ?? false,
      truncatedAt: (json['truncatedAt'] as num?)?.toInt() ?? 0,
      tooLarge: json['tooLarge'] as bool? ?? false,
      sizeBytes: (json['sizeBytes'] as num?)?.toInt() ?? 0,
      limitBytes: (json['limitBytes'] as num?)?.toInt() ?? 0,
      rowLimit: (json['rowLimit'] as num?)?.toInt() ?? 0,
      rulesConsidered: (json['rulesConsidered'] as num?)?.toInt() ?? 0,
      verdict: Verdict.fromJson(
          (json['verdict'] as Map<String, dynamic>?) ?? <String, dynamic>{}),
    );
  }
}

/// A saved run: the file it was produced from, and the findings that came out of
/// it.
class Run {
  const Run({
    required this.id,
    required this.reference,
    required this.title,
    required this.filename,
    required this.runDate,
    required this.rowCount,
    required this.findingCount,
    required this.sourceText,
    required this.findings,
  });

  final int id;
  final String reference;
  final String title;
  final String filename;
  final String runDate;
  final int rowCount;
  final int findingCount;
  final String sourceText;
  final List<Finding> findings;

  /// Whether this run is one of the made-up ones.
  bool get isSample =>
      reference.toUpperCase().startsWith(sampleReferencePrefix);

  static Run fromJson(Map<String, dynamic> json) => Run(
        id: (json['id'] as num?)?.toInt() ?? 0,
        reference: json['reference'] as String? ?? '',
        title: json['title'] as String? ?? '',
        filename: json['filename'] as String? ?? '',
        runDate: json['runDate'] as String? ?? '',
        rowCount: (json['rowCount'] as num?)?.toInt() ?? 0,
        findingCount: (json['findingCount'] as num?)?.toInt() ?? 0,
        sourceText: json['sourceText'] as String? ?? '',
        findings: ((json['findings'] as List<dynamic>?) ?? <dynamic>[])
            .map((f) => Finding.fromJson(f as Map<String, dynamic>))
            .toList(),
      );
}

/// A run somebody asked to keep.
class RunDraft {
  const RunDraft({
    required this.reference,
    required this.title,
    required this.filename,
    required this.runDate,
    required this.source,
  });

  final String reference;
  final String title;
  final String filename;
  final String runDate;
  final String source;

  Map<String, dynamic> toJson() => <String, dynamic>{
        'reference': reference,
        'title': title,
        'filename': filename,
        'runDate': runDate,
        'source': source,
      };
}

/// The six figures the replay uses, resolved from the stored rows.
class ReplaySettings {
  const ReplaySettings({
    required this.minObservations,
    required this.maxFindings,
    required this.maxRows,
    required this.maxBytes,
    required this.witnessBudget,
    required this.excerptChars,
  });

  final int minObservations;
  final int maxFindings;
  final int maxRows;
  final int maxBytes;
  final int witnessBudget;
  final int excerptChars;

  /// The shipped figures, used when a row is missing or carries a value of zero,
  /// so a database that has not been seeded yet still produces a report.
  static const ReplaySettings shipped = ReplaySettings(
    minObservations: 5,
    maxFindings: 500,
    maxRows: 5000,
    maxBytes: 2000000,
    witnessBudget: 20000,
    excerptChars: 160,
  );

  static ReplaySettings from(List<Setting> settings) {
    var out = shipped;
    for (final s in settings) {
      if (s.valueInt <= 0) continue;
      switch (s.key) {
        case settingMinObservations:
          out = out._with(minObservations: s.valueInt);
        case settingMaxFindings:
          out = out._with(maxFindings: s.valueInt);
        case settingMaxRows:
          out = out._with(maxRows: s.valueInt);
        case settingMaxBytes:
          out = out._with(maxBytes: s.valueInt);
        case settingWitnessBudget:
          out = out._with(witnessBudget: s.valueInt);
        case settingExcerptChars:
          out = out._with(excerptChars: s.valueInt);
      }
    }
    return out;
  }

  ReplaySettings _with({
    int? minObservations,
    int? maxFindings,
    int? maxRows,
    int? maxBytes,
    int? witnessBudget,
    int? excerptChars,
  }) =>
      ReplaySettings(
        minObservations: minObservations ?? this.minObservations,
        maxFindings: maxFindings ?? this.maxFindings,
        maxRows: maxRows ?? this.maxRows,
        maxBytes: maxBytes ?? this.maxBytes,
        witnessBudget: witnessBudget ?? this.witnessBudget,
        excerptChars: excerptChars ?? this.excerptChars,
      );
}

// The setting keys, spelled exactly as db/seed/reference.sql spells them.
const String settingMinObservations = 'min_observations_to_name';
const String settingMaxFindings = 'max_findings_per_report';
const String settingMaxRows = 'max_input_rows';
const String settingMaxBytes = 'max_input_bytes';
const String settingWitnessBudget = 'witness_probe_budget';
const String settingExcerptChars = 'excerpt_chars';

/// The largest file this app will save, restated from the replay_run column's
/// own constraint.
const int maxSourceChars = 2000000;

/// The limits a setting edit is checked against, so a rejection names the field
/// instead of arriving later as a refusal nobody was warned about.
String? validateSettingValue(String key, int value) {
  if (value <= 0) return 'the value must be greater than zero';
  switch (key) {
    case settingMinObservations:
      if (value > 100000) return 'a report cannot wait for more than 100000 figures';
    case settingMaxFindings:
      if (value > 100000) return 'a report cannot carry more than 100000 findings';
    case settingMaxRows:
      if (value > 200000) {
        return 'this app does not read more than 200000 rows in one file';
      }
    case settingMaxBytes:
      if (value > maxSourceChars) {
        return 'this app does not read files larger than $maxSourceChars bytes';
      }
    case settingWitnessBudget:
      if (value > 1000000) {
        return 'the witness search does not try more than 1000000 probe rows';
      }
    case settingExcerptChars:
      if (value > 2000) return 'an excerpt cannot be longer than 2000 characters';
  }
  return null;
}

/// The nine columns of the input file, in the order the header is written.
const List<String> requiredColumns = <String>[
  'doc',
  'line',
  'qty',
  'unit_price',
  'discount',
  'tax',
  'their_net',
  'their_tax',
  'their_gross',
];

/// The header this app writes when it prints a witness document.
final String headerLine = requiredColumns.join(',');

/// What the `line` column says on the row carrying a document's own figures.
const String totalLineLabel = 'total';

/// Re-exported so a screen can render a figure without reaching into the
/// arithmetic.
String formatFigure(int value) => micros(value);
