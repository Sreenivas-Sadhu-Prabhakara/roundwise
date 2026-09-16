/// The replay proper, ported from backend/domain/replay.go.
///
/// The order of what happens here is the order the report prints it in:
///
///  1. the file is read, and what could not be read is said so, anchored;
///  2. the inert dimensions are PROVED, before anything is enumerated, so the
///     space that gets searched is a space of distinct functions;
///  3. every candidate is replayed and compared, exactly, in integers;
///  4. what survived is reported, with what it does not settle;
///  5. if nothing survived, the nearest candidate and the shape of its error are
///     reported rather than an empty list.
library;

import 'codes.dart';
import 'compute.dart';
import 'decimal.dart';
import 'models.dart';
import 'parse.dart';
import 'policy.dart';
import 'witness.dart';

/// One observation with the document it came from, flattened into the single
/// ordered list the comparison walks.
class _FlatObs {
  const _FlatObs(this.docIndex, this.docRef, this.obs);
  final int docIndex;
  final String docRef;
  final Observation obs;
}

/// What one candidate did against the whole file.
class _Trace {
  _Trace();
  bool survived = true;
  int firstMiss = -1;
  int computed = 0;
  int matched = 0;
  int totalError = 0;
  String signature = '';
  bool overflow = false;
}

/// Reads a file, replays every candidate policy over it, and produces the
/// report.
Report evaluate(
  String src,
  String filename,
  List<Rule> rules,
  Catalogue catalogue,
  ReplaySettings settings,
) {
  final activeRules = <String, Rule>{};
  var considered = 0;
  for (final r in rules) {
    activeRules[r.code] = r;
    if (r.active) considered++;
  }

  if (settings.maxBytes > 0 && src.length > settings.maxBytes) {
    return _emptyReport(filename, src.length, settings, considered,
        tooLarge: true);
  }

  final parsed = parseCase(src, excerptChars: settings.excerptChars);
  if (settings.maxRows > 0 && parsed.rowCount > settings.maxRows) {
    return _emptyReport(filename, src.length, settings, considered,
        tooLarge: true, rowCount: parsed.rowCount);
  }

  final raw = <RawFinding>[...parsed.findings];
  final judged = _judge(parsed, catalogue, settings);
  raw.addAll(judged.findings);

  final findings = <Finding>[];
  for (final r in raw) {
    final rule = activeRules[r.code];
    if (rule == null || !rule.active) continue;
    findings.add(Finding(
      findingNo: 0,
      ruleCode: r.code,
      row: r.row,
      doc: r.doc,
      line: r.line,
      field: r.field,
      excerpt: excerptOf(r.excerpt, settings.excerptChars),
      detail: r.detail,
      tier: rule.tier,
      ruleTitle: rule.title,
      explanation: rule.explanation,
      leavesOpen: rule.leavesOpen,
    ));
  }
  findings.sort((a, b) {
    if (a.row != b.row) return a.row.compareTo(b.row);
    if (a.ruleCode != b.ruleCode) return a.ruleCode.compareTo(b.ruleCode);
    return a.detail.compareTo(b.detail);
  });

  var limit = settings.maxFindings;
  if (limit <= 0) limit = ReplaySettings.shipped.maxFindings;
  var truncated = false;
  var truncatedAt = 0;
  var kept = findings;
  if (findings.length > limit) {
    kept = findings.sublist(0, limit);
    truncated = true;
    truncatedAt = limit;
  }

  final numbered = <Finding>[];
  final counts = List<int>.filled(5, 0);
  for (var i = 0; i < kept.length; i++) {
    final f = kept[i];
    numbered.add(Finding(
      findingNo: i + 1,
      ruleCode: f.ruleCode,
      row: f.row,
      doc: f.doc,
      line: f.line,
      field: f.field,
      excerpt: f.excerpt,
      detail: f.detail,
      tier: f.tier,
      ruleTitle: f.ruleTitle,
      explanation: f.explanation,
      leavesOpen: f.leavesOpen,
    ));
    counts[f.tier.known ? f.tier.value : 0]++;
  }

  return Report(
    filename: filename,
    rowCount: parsed.rowCount,
    documentCount: parsed.documents.length,
    observationCount: parsed.observationCount,
    findings: numbered,
    tierCounts: counts,
    truncated: truncated,
    truncatedAt: truncatedAt,
    tooLarge: false,
    sizeBytes: src.length,
    limitBytes: settings.maxBytes,
    rowLimit: settings.maxRows,
    rulesConsidered: considered,
    verdict: judged.verdict,
  );
}

Report _emptyReport(String filename, int size, ReplaySettings settings,
    int considered,
    {required bool tooLarge, int rowCount = 0}) =>
    Report(
      filename: filename,
      rowCount: rowCount,
      documentCount: 0,
      observationCount: 0,
      findings: const <Finding>[],
      tierCounts: List<int>.filled(5, 0),
      truncated: false,
      truncatedAt: 0,
      tooLarge: tooLarge,
      sizeBytes: size,
      limitBytes: settings.maxBytes,
      rowLimit: settings.maxRows,
      rulesConsidered: considered,
      verdict: Verdict.empty,
    );

class _Judged {
  const _Judged(this.verdict, this.findings);
  final Verdict verdict;
  final List<RawFinding> findings;
}

_Judged _judge(ParsedCase c, Catalogue catalogue, ReplaySettings settings) {
  final findings = <RawFinding>[];
  final tuples = catalogue.tupleCount;
  final behaviours = catalogue.behaviourCount;
  final inertSummaries = catalogue.inertSummaries;
  final missing = catalogue.missingDimensions;

  Verdict shell({
    List<String> survivors = const <String>[],
    int survivorCount = 0,
    int eliminated = 0,
    int observedBehaviours = 0,
    List<DimensionVerdict> dims = const <DimensionVerdict>[],
    int marginalCombinations = 0,
    bool named = false,
    BestFit? bestFit,
  }) =>
      Verdict(
        tuples: tuples,
        behaviours: behaviours,
        observedBehaviours: observedBehaviours,
        survivors: survivors,
        survivorCount: survivorCount,
        eliminated: eliminated,
        spaceComplete: missing.isEmpty,
        missingDimensions: missing,
        narrowed: catalogue.narrowed,
        spaceSummary: catalogue.spaceSummary,
        inert: inertSummaries,
        dimensionVerdicts: dims,
        marginalCombinations: marginalCombinations,
        named: named,
        minObservations: settings.minObservations,
        observations: c.observationCount,
        bestFit: bestFit,
      );

  if (missing.isNotEmpty) {
    findings.add(RawFinding(
      code: ruleSpaceEmpty,
      detail: 'every value of the ${_joinAnd(missing.map(dimensionLabel).toList())} '
          'has been retired in the catalogue, so the space this run searched was '
          'empty and nothing here is a verdict about your figures',
    ));
    return _Judged(shell(), findings);
  }
  if (catalogue.narrowed) {
    findings.add(RawFinding(
      code: ruleSpaceNarrowed,
      detail: 'the catalogue has retired values in it, so this run searched '
          '${catalogue.spaceSummary}. A candidate that is not in the catalogue '
          'cannot survive, and cannot be reported as refuted either',
    ));
  }
  if (tuples != behaviours) {
    findings.add(RawFinding(
      code: ruleInertDimension,
      detail: "the catalogue's cross product is $tuples tuples and $behaviours "
          'distinct functions. The other ${tuples - behaviours} are the same '
          'arithmetic wearing a different label -- an operand order where '
          'nothing rounds between the two multiplications, or a residual '
          'allocation where no residual can exist -- and this app never reports '
          'them as separate answers',
    ));
  }

  if (c.documents.isEmpty) {
    return _Judged(shell(), findings);
  }

  final policies = catalogue.enumerate();
  final obs = <_FlatObs>[];
  for (var i = 0; i < c.documents.length; i++) {
    for (final o in c.documents[i].observations) {
      obs.add(_FlatObs(i, c.documents[i].ref, o));
    }
  }
  final exact = c.documents.map(ExactDocument.new).toList();

  final traces = <_Trace>[];
  final survivors = <Policy>[];
  final signatures = <String>{};
  var overflowed = 0;
  for (final p in policies) {
    final t = _Trace();
    final figures = exact.map((e) => replayExact(p, e)).toList();
    for (final f in figures) {
      if (f.overflowed) t.overflow = true;
    }
    final parts = StringBuffer();
    for (var oi = 0; oi < obs.length; oi++) {
      final o = obs[oi];
      final got = figures[o.docIndex].figure(o.obs.lineIndex, o.obs.field);
      if (got == null) {
        t.survived = false;
        if (t.firstMiss < 0) t.firstMiss = oi;
        continue;
      }
      parts.write('$got,');
      final diff = got - o.obs.value;
      if (diff == 0) {
        t.matched++;
        continue;
      }
      t.survived = false;
      if (t.firstMiss < 0) {
        t.firstMiss = oi;
        t.computed = got;
      }
      t.totalError += diff < 0 ? -diff : diff;
    }
    t.signature = parts.toString();
    traces.add(t);
    signatures.add(t.signature);
    if (t.overflow) overflowed++;
    if (t.survived) survivors.add(p);
  }

  final eliminated = policies.length - survivors.length;
  if (overflowed > 0) {
    findings.add(RawFinding(
      code: ruleOverflow,
      detail: '$overflowed of the ${policies.length} candidates produced a '
          'figure too large for this app to hold, so they were not compared '
          'against anything and are counted as refuted',
    ));
  }

  final named = c.observationCount >= settings.minObservations && eliminated > 0;
  if (c.observationCount < settings.minObservations) {
    findings.add(RawFinding(
      code: ruleThinEvidence,
      detail: 'this file states ${_plural(c.observationCount, 'figure', 'figures')} '
          'and the least this app will name a policy from is '
          '${settings.minObservations}. ${survivors.length} of '
          '${policies.length} candidates are still standing, and every one of '
          'them reproduces what you gave it',
    ));
  } else if (eliminated == 0) {
    findings.add(RawFinding(
      code: ruleNoDiscrimination,
      detail: 'all ${policies.length} candidates reproduce every figure in this '
          'file, so these figures separate nothing and naming one of them would '
          'be naming one at random',
    ));
  }

  if (survivors.isEmpty) {
    final best = _bestFit(policies, traces, exact, obs, catalogue, findings);
    return _Judged(
      shell(
        eliminated: eliminated,
        observedBehaviours: signatures.length,
        named: named,
        bestFit: best,
      ),
      findings,
    );
  }

  final dims = _dimensionVerdicts(survivors, catalogue, settings, named, findings);
  final combinations = _marginalCombinations(dims);
  if (combinations > survivors.length) {
    findings.add(RawFinding(
      code: ruleListsDoNotCombine,
      detail: 'the lists above are one per dimension and they do not combine: '
          'the values still standing imply $combinations policies, and '
          '${combinations - survivors.length} of those $combinations were '
          'refuted by a figure in this file. '
          '${_plural(survivors.length, 'candidate', 'candidates')} survived, '
          'and it is those, not the columns, that reproduce your figures',
    ));
  }
  if (named) {
    findings.addAll(_refutations(policies, traces, obs, catalogue, survivors));
  }

  return _Judged(
    shell(
      survivors: survivors.map((p) => p.oneLine).toList(),
      survivorCount: survivors.length,
      eliminated: eliminated,
      observedBehaviours: signatures.length,
      dims: dims,
      marginalCombinations: combinations,
      named: named,
    ),
    findings,
  );
}

/// How many policies the per-dimension lists imply.
///
/// It is the cross product of the values left standing in each dimension, taken
/// stage by stage so that the dimensions a stage cannot see are collapsed
/// exactly as the enumeration collapses them -- which is what makes the number
/// comparable with the number of survivors.
int _marginalCombinations(List<DimensionVerdict> dims) {
  final values = <String, List<String>>{};
  for (final dv in dims) {
    values[dv.dimension] = dv.values;
  }
  final modes = values[dimMode]?.length ?? 0;
  final quanta = values[dimQuantum]?.length ?? 0;
  final stages = values[dimStage] ?? const <String>[];
  if (modes == 0 || quanta == 0 || stages.isEmpty) return 0;
  var total = 0;
  for (final stage in stages) {
    var n = modes * quanta;
    if (orderIsLive(stage)) n *= _atLeastOne(values[dimOrder]?.length ?? 0);
    if (allocIsLive(stage)) n *= _atLeastOne(values[dimAlloc]?.length ?? 0);
    total += n;
  }
  return total;
}

int _atLeastOne(int n) => n < 1 ? 1 : n;

List<DimensionVerdict> _dimensionVerdicts(
  List<Policy> survivors,
  Catalogue catalogue,
  ReplaySettings settings,
  bool named,
  List<RawFinding> findings,
) {
  final out = <DimensionVerdict>[];
  for (final dim in dimensions) {
    final seen = <String>[];
    final inertStages = <String>{};
    for (final p in survivors) {
      final v = p.value(dim);
      if (v == inert) {
        inertStages.add(p.stage);
        continue;
      }
      if (!seen.contains(v)) seen.add(v);
    }
    final order = catalogue.displayValues(dim);
    seen.sort((a, b) {
      final ai = order.indexOf(a);
      final bi = order.indexOf(b);
      if (ai >= 0 && bi >= 0) return ai.compareTo(bi);
      return a.compareTo(b);
    });
    final inertFor = inertStages.toList()..sort();
    final determined = seen.length == 1 && inertFor.isEmpty && named;

    Witness? witness;
    var probes = 0;
    var searched = false;

    if (seen.isEmpty) {
      findings.add(RawFinding(
        code: ruleInertDimension,
        field: dim,
        detail: 'the ${dimensionLabel(dim)} is not exercised by anything that '
            'survived: every surviving candidate is ${_joinAnd(inertFor)}, and '
            '${inertProof(inertFor.first, dim)}',
      ));
    } else if (seen.length == 1 && named && inertFor.isEmpty) {
      findings.add(RawFinding(
        code: ruleDetermined,
        field: dim,
        detail: 'the ${dimensionLabel(dim)} is ${seen.first}: every candidate '
            'with any other value was refuted by a figure in this file',
      ));
    } else if (seen.length == 1 && named) {
      findings.add(RawFinding(
        code: ruleDetermined,
        field: dim,
        detail: 'the ${dimensionLabel(dim)} is ${seen.first} IF the stage is one '
            'that can see it. It is the only value left among the candidates it '
            'can change, and under ${_joinAnd(inertFor)} it cannot change '
            'anything at all, so this is not the same as the counterparty '
            'having chosen it',
      ));
    } else if (seen.length > 1) {
      final search =
          findWitness(survivors, dim, catalogue.displayValues(dim), settings.witnessBudget);
      witness = search.witness;
      probes = search.probes;
      searched = true;

      var detail = 'the ${dimensionLabel(dim)} is still one of ${seen.join(', ')}, '
          'and nothing in this file tells them apart';
      if (inertFor.isNotEmpty) {
        detail += '. Under ${_joinAnd(inertFor)} it cannot matter at all, so a '
            'survivor there carries none of those values';
      }
      findings.add(RawFinding(code: ruleUndetermined, field: dim, detail: detail));

      if (witness != null) {
        findings.add(RawFinding(
          code: ruleWitness,
          field: dim,
          excerpt: witness.rows.length < 3
              ? witness.rows.join(' ; ')
              : witness.rows.sublist(1, witness.rows.length - 1).join(' ; '),
          detail: 'one document would ${witness.verb} the ${dimensionLabel(dim)}. '
              'Ask the counterparty what they make of ${witness.ask}: '
              '${witness.answerTextWithin(witnessAnswerChars)}. Any other figure refutes '
              'every one of the '
              '${survivors.length} candidates still standing, and those '
              '${survivors.length} are what this answer key was built from',
        ));
      } else {
        findings.add(RawFinding(
          code: ruleNoWitnessFound,
          field: dim,
          detail: 'none of the $probes probe documents this app tries narrows '
              'those ${dimensionLabel(dim)} values: on each of them an answer '
              'the counterparty could give is consistent with every value still '
              'standing. That is not a proof that no such document exists, only '
              'that this search did not find one',
        ));
      }
    }

    out.add(DimensionVerdict(
      dimension: dim,
      values: seen,
      inertFor: inertFor,
      inertProofText: inertFor.isEmpty ? '' : inertProof(inertFor.first, dim),
      determined: determined,
      witness: witness,
      witnessProbes: probes,
      witnessSearched: searched,
    ));
  }
  return out;
}

/// Names, for every catalogue value that nothing surviving carries, the row that
/// did the most to rule it out.
List<RawFinding> _refutations(
  List<Policy> policies,
  List<_Trace> traces,
  List<_FlatObs> obs,
  Catalogue catalogue,
  List<Policy> survivors,
) {
  final findings = <RawFinding>[];
  for (final dim in dimensions) {
    final surviving = <String>{};
    final inertStages = <String>{};
    var allInert = true;
    for (final p in survivors) {
      final v = p.value(dim);
      surviving.add(v);
      if (v == inert) {
        inertStages.add(p.stage);
      } else {
        allInert = false;
      }
    }
    if (allInert) continue;

    var caveat = '';
    if (inertStages.isNotEmpty) {
      final stages = inertStages.toList()..sort();
      caveat = ' (candidates under ${_joinAnd(stages)} carry neither value, '
          'because the ${dimensionLabel(dim)} cannot change anything there)';
    }

    for (final value in catalogue.displayValues(dim)) {
      if (surviving.contains(value)) continue;
      final byObs = <int, int>{};
      var total = 0;
      for (var pi = 0; pi < policies.length; pi++) {
        if (policies[pi].value(dim) != value) continue;
        total++;
        if (traces[pi].firstMiss < 0) continue;
        byObs[traces[pi].firstMiss] = (byObs[traces[pi].firstMiss] ?? 0) + 1;
      }
      if (total == 0 || byObs.isEmpty) continue;
      var best = -1;
      var bestCount = -1;
      final keys = byObs.keys.toList()..sort();
      for (final oi in keys) {
        final n = byObs[oi]!;
        if (n > bestCount || (n == bestCount && oi < best)) {
          best = oi;
          bestCount = n;
        }
      }
      var example = -1;
      for (var pi = 0; pi < policies.length; pi++) {
        if (policies[pi].value(dim) == value && traces[pi].firstMiss == best) {
          example = pi;
          break;
        }
      }
      if (example < 0) continue;
      final o = obs[best];
      findings.add(RawFinding(
        code: ruleRefuted,
        row: o.obs.rowNo,
        doc: o.docRef,
        line: o.obs.label,
        field: fieldLabel(o.obs.field),
        excerpt: o.obs.excerpt,
        detail: 'no candidate with ${dimensionLabel(dim)} = $value survives'
            '$caveat. This figure refuted $bestCount of the $total of them: it '
            'states ${micros(o.obs.value)}, and ${policies[example].oneLine} '
            'computes ${micros(traces[example].computed)}',
      ));
    }
  }
  return findings;
}

/// What the report says when nothing in the catalogue reproduces the figures,
/// which on a real counterparty's file is the ordinary outcome.
BestFit? _bestFit(
  List<Policy> policies,
  List<_Trace> traces,
  List<ExactDocument> exact,
  List<_FlatObs> obs,
  Catalogue catalogue,
  List<RawFinding> findings,
) {
  if (policies.isEmpty || obs.isEmpty) return null;

  var best = 0;
  for (var pi = 0; pi < policies.length; pi++) {
    if (traces[pi].overflow) continue;
    if (traces[best].overflow ||
        traces[pi].totalError < traces[best].totalError ||
        (traces[pi].totalError == traces[best].totalError &&
            traces[pi].matched > traces[best].matched)) {
      best = pi;
    }
  }

  final byDoc = exact.map((e) => replayExact(policies[best], e)).toList();
  final residuals = <int>[];
  for (final o in obs) {
    final got = byDoc[o.docIndex].figure(o.obs.lineIndex, o.obs.field);
    if (got == null) continue;
    final d = got - o.obs.value;
    if (!residuals.contains(d)) residuals.add(d);
  }
  residuals.sort();
  var truncated = false;
  var shown = residuals;
  if (residuals.length > 12) {
    shown = residuals.sublist(0, 12);
    truncated = true;
  }

  var gcd = 0;
  for (final o in obs) {
    var v = o.obs.value;
    if (v < 0) v = -v;
    if (v == 0) continue;
    gcd = _gcd(gcd, v);
  }
  final inCatalogue = catalogue.codes(dimQuantum).any((code) {
    try {
      return parseMicros(code) == gcd;
    } on MicrosFormatException {
      return false;
    }
  });
  final outside = gcd > 0 && !inCatalogue;

  final fit = BestFit(
    policy: policies[best].oneLine,
    matched: traces[best].matched,
    totalError: micros(traces[best].totalError),
    residuals: shown.map(micros).toList(),
    residualsTruncated: truncated,
    stepGcd: micros(gcd),
    stepOutsideCatalogue: outside,
  );

  findings.add(RawFinding(
    code: ruleNoExactMatch,
    detail: 'no candidate reproduces every figure. The nearest is '
        '${fit.policy}, which reproduced ${fit.matched} of ${obs.length} and is '
        'out by ${fit.totalError} in total',
  ));
  findings.add(RawFinding(
    code: ruleResidualFingerprint,
    detail: 'what the nearest candidate got wrong has a shape. Its differences '
        'from your figures take {${fit.residuals.join(', ')}}'
        '${truncated ? ', and there are more than that' : ''}',
  ));
  if (outside) {
    findings.add(RawFinding(
      code: ruleQuantumOutside,
      field: dimQuantum,
      detail: 'every one of the ${obs.length} figures in this file is an exact '
          'multiple of ${fit.stepGcd}, and no quantum in the catalogue is '
          '${fit.stepGcd}. A counterparty rounding to ${fit.stepGcd} would '
          'produce figures exactly like these',
    ));
  }
  return fit;
}

int _gcd(int a, int b) {
  var x = a;
  var y = b;
  while (y != 0) {
    final t = y;
    y = x % y;
    x = t;
  }
  return x;
}

String _joinAnd(List<String> items) {
  switch (items.length) {
    case 0:
      return '';
    case 1:
      return items.first;
    case 2:
      return '${items[0]} and ${items[1]}';
  }
  return '${items.sublist(0, items.length - 1).join(', ')} and ${items.last}';
}

String _plural(int n, String one, String many) =>
    n == 1 ? '1 $one' : '$n $many';
