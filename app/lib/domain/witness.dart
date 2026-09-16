/// The witness search, ported from backend/domain/witness.go.
library;

import 'compute.dart';
import 'decimal.dart';
import 'models.dart' show Witness, WitnessAnswer, headerLine, totalLineLabel;
import 'policy.dart';

/// The result of one search: the document it found, and how many it tried.
typedef WitnessSearch = ({Witness? witness, int probes, Document? doc});

/// Looks for a document whose answer would narrow, or settle, one dimension
/// across the whole surviving set.
///
/// What it does NOT do is search forever. It tries a fixed, ordered catalogue of
/// probe documents -- built to land exactly on the midpoints and to leave
/// residuals, which is where candidates differ if they differ anywhere -- and
/// stops at the first one that settles the dimension, or at the best one it
/// found when the catalogue or the budget runs out. If it finds nothing it says
/// "this search did not find one", not "none exists": those are different claims
/// and only the first is true.
///
/// The search is over the survivors, all of them. An earlier version picked the
/// two candidates that differed only in this dimension and reported the figures
/// THEY disagree about, which is a true statement about two candidates and a
/// false one about the dimension.
///
/// Ported from backend/domain/witness.go, and the parity golden holds the two
/// together.
WitnessSearch findWitness(
    List<Policy> survivors, String dim, List<String> order, int budget) {
  final live = <String>{};
  for (final p in survivors) {
    final v = p.value(dim);
    if (v != inert) live.add(v);
  }
  if (live.length < 2) return (witness: null, probes: 0, doc: null);
  final remaining = budget <= 0 ? 20000 : budget;

  final rank = <String, int>{};
  for (var i = 0; i < order.length; i++) {
    rank[order[i]] = i;
  }
  final ordered = _repsFirst(survivors, dim);
  final probes = probeDocuments();
  final exacts = probeExactDocuments();

  Witness? best;
  Document? bestDoc;
  var bestBranch = 0;
  var tried = 0;
  for (var pi = 0; pi < probes.length; pi++) {
    if (tried >= remaining) break;
    tried++;
    final w = _answerKey(probes[pi], exacts[pi], ordered, dim, rank, bestBranch);
    if (w == null) continue;
    best = w;
    bestDoc = probes[pi];
    bestBranch = _branchWidth(w);
    if (w.settles) return (witness: best, probes: tried, doc: bestDoc);
  }
  return (witness: best, probes: tried, doc: bestDoc);
}

/// Puts one candidate per value of the dimension at the front of the list.
///
/// It changes no answer -- an answer key is a grouping and does not depend on
/// the order the candidates are read in -- and it changes the cost: the
/// candidates that spread the values out are the ones that let a hopeless probe
/// be dropped after a handful of replays instead of after all of them.
List<Policy> _repsFirst(List<Policy> survivors, String dim) {
  final seen = <String>{};
  final first = <Policy>[];
  final rest = <Policy>[];
  for (final p in survivors) {
    if (seen.add(p.value(dim))) {
      first.add(p);
    } else {
      rest.add(p);
    }
  }
  return <Policy>[...first, ...rest];
}

int _branchWidth(Witness w) {
  var widest = 0;
  for (final a in w.answers) {
    if (a.values.length > widest) widest = a.values.length;
  }
  return widest;
}

/// One figure of a probe document, and the answer key being built for it.
class _Place {
  _Place(this.lineIndex, this.field);

  final int lineIndex;
  final String field;
  bool alive = true;
  int widest = 0;
  final List<int> figures = <int>[];
  final Map<int, WitnessAnswer> byFigure = <int, WitnessAnswer>{};
}

/// Replays every survivor over one probe and returns the best answer key it
/// carries, or null when the probe narrows nothing or cannot beat the best found
/// so far.
///
/// The replay is incremental and gives up early: a place whose answers have
/// already lumped [target] values together can never beat a witness that lumps
/// [target] together, because adding candidates only ever merges values into
/// answers.
Witness? _answerKey(Document doc, ExactDocument ex, List<Policy> survivors,
    String dim, Map<String, int> rank, int target) {
  final places = <_Place>[];
  for (var i = 0; i < doc.lines.length; i++) {
    for (final field in fields) {
      places.add(_Place(i, field));
    }
  }
  for (final field in fields) {
    places.add(_Place(-1, field));
  }
  final all = <String>{};
  var liveValues = 0;

  for (final p in survivors) {
    final figures = replayExact(p, ex);
    if (figures.overflowed) return null;
    final value = p.value(dim);
    if (all.add(value) && value != inert) liveValues++;
    var alive = 0;
    for (final pl in places) {
      if (!pl.alive) continue;
      final got = figures.figure(pl.lineIndex, pl.field);
      if (got == null) {
        pl.alive = false;
        continue;
      }
      var answer = pl.byFigure[got];
      if (answer == null) {
        answer = WitnessAnswer(figure: micros(got), values: <String>[]);
        pl.byFigure[got] = answer;
        pl.figures.add(got);
      }
      answer.candidates++;
      if (!answer.values.contains(value)) {
        answer.values.add(value);
        if (answer.values.length > pl.widest) pl.widest = answer.values.length;
      }
      if (target > 0 && pl.widest >= target) {
        pl.alive = false;
        continue;
      }
      alive++;
    }
    if (alive == 0) return null;
  }

  // The place that leaves the fewest values under any one answer is the question
  // worth asking, and between two that are as good, the one with the shorter
  // answer key. Ties go to the first in reading order, so the same survivors
  // always produce the same question.
  _Place? chosen;
  for (final pl in places) {
    if (!pl.alive || pl.figures.length < 2) continue;
    // The answers have to tell the dimension's own values apart. An answer that
    // leaves every value standing says nothing about this dimension, and an
    // answer that leaves only candidates the dimension cannot change says
    // something about the stage rather than about this dimension.
    if (!_narrowsLiveValues(pl, liveValues)) continue;
    if (chosen == null ||
        pl.widest < chosen.widest ||
        (pl.widest == chosen.widest &&
            pl.figures.length < chosen.figures.length)) {
      chosen = pl;
    }
  }
  if (chosen == null) return null;

  final sorted = List<int>.from(chosen.figures)..sort();
  final answers = <WitnessAnswer>[];
  for (final f in sorted) {
    final a = _inCatalogueOrder(chosen.byFigure[f]!, rank);
    answers.add(a);
  }
  return Witness(
    dimension: dim,
    rows: probeRows(doc),
    ask: chosen.lineIndex < 0
        ? "the total row's ${fieldLabel(chosen.field)}"
        : "line ${doc.lines[chosen.lineIndex].number}'s ${fieldLabel(chosen.field)}",
    answers: answers,
    settles: chosen.widest == 1,
  );
}

/// Whether some answer on this place would leave at least one, but not all, of
/// the dimension's own values standing.
bool _narrowsLiveValues(_Place pl, int liveValues) {
  if (liveValues < 2) return false;
  for (final f in pl.figures) {
    var live = 0;
    for (final v in pl.byFigure[f]!.values) {
      if (v != inert) live++;
    }
    if (live > 0 && live < liveValues) return true;
  }
  return false;
}

/// One answer with its values put back into catalogue order.
WitnessAnswer _inCatalogueOrder(WitnessAnswer a, Map<String, int> rank) {
  final values = List<String>.from(a.values);
  values.sort((x, y) {
    final ax = rank[x];
    final ay = rank[y];
    if (ax != null && ay != null) return ax.compareTo(ay);
    if (ax != null) return -1;
    if (ay != null) return 1;
    return x.compareTo(y);
  });
  return WitnessAnswer(
      figure: a.figure, values: values, candidates: a.candidates);
}

/// Writes a probe document as a file, with the counterparty's three columns left
/// blank: those are the figures being asked for.
List<String> probeRows(Document doc) {
  final rows = <String>[headerLine];
  for (final l in doc.lines) {
    rows.add(<String>[
      doc.ref,
      '${l.number}',
      formatMicros(l.quantity, minPlaces: 0),
      formatMicros(l.unitPrice, minPlaces: 2),
      formatMicros(l.discountRatio, minPlaces: 0),
      formatMicros(l.taxRatio, minPlaces: 0),
      '',
      '',
      '',
    ].join(','));
  }
  rows.add('${doc.ref},$totalLineLabel,,,,,,,');
  return rows;
}

/// The reference a probe document carries. It is not a document anybody has: it
/// is the one being asked for.
const String probeDocName = 'WITNESS';

List<Document>? _probeCatalogue;
List<ExactDocument>? _probeExact;

/// The probe catalogue with each document's exact values worked out once. The
/// search replays every survivor over every probe, and the exact values do not
/// depend on the candidate.
List<ExactDocument> probeExactDocuments() {
  final cached = _probeExact;
  if (cached != null) return cached;
  final out = probeDocuments().map(ExactDocument.new).toList();
  _probeExact = out;
  return out;
}

/// The probe catalogue is fixed and ordered, so the same undetermined dimension
/// always produces the same witness.
///
/// The numbers in it are chosen, not random. A rounding mode only shows itself
/// at an exact midpoint, so the prices are the ones whose products land exactly
/// on one. A residual allocation only shows itself when a rounded total and the
/// sum of the rounded parts differ, which needs at least two lines.
List<Document> probeDocuments() {
  final cached = _probeCatalogue;
  if (cached != null) return cached;

  const prices = <String>[
    '0.005', '0.015', '0.025', '0.045', '0.125', '0.105',
    '1.005', '1.015', '2.675', '0.5', '5', '3.3333', '7.7777',
    '0.0005', '0.00005',
  ];
  const quantities = <String>['1', '2', '3', '7'];
  const discounts = <String>['0', '0.05', '0.1', '0.125', '0.3333'];
  const taxes = <String>['0', '0.05', '0.0825', '0.1', '0.19'];

  final docs = <Document>[];
  for (final price in prices) {
    for (final qty in quantities) {
      for (final d in discounts) {
        for (final t in taxes) {
          docs.add(_probeDoc(<List<String>>[
            <String>[qty, price, d, t]
          ]));
        }
      }
    }
  }
  const pairPrices = <List<String>>[
    <String>['0.005', '0.005'],
    <String>['0.005', '0.015'],
    <String>['0.015', '0.025'],
    <String>['1.005', '2.675'],
    <String>['0.125', '0.375'],
    <String>['3.3333', '7.7777'],
    <String>['0.045', '0.055'],
    <String>['0.105', '0.205'],
  ];
  for (final pair in pairPrices) {
    for (final d in discounts) {
      for (final t in taxes) {
        docs.add(_probeDoc(<List<String>>[
          <String>['1', pair[0], d, t],
          <String>['1', pair[1], d, t],
        ]));
        docs.add(_probeDoc(<List<String>>[
          <String>['1', pair[0], d, t],
          <String>['1', pair[1], d, t],
          <String>['1', pair[0], d, t],
        ]));
      }
    }
  }
  _probeCatalogue = docs;
  return docs;
}

Document _probeDoc(List<List<String>> lines) {
  final doc = Document(ref: probeDocName, rowNo: 0);
  for (var i = 0; i < lines.length; i++) {
    final l = lines[i];
    doc.lines.add(Line(
      number: i + 1,
      rowNo: 0,
      excerpt: '',
      quantity: parseMicros(l[0]),
      unitPrice: parseMicros(l[1]),
      discountRatio: parseMicros(l[2]),
      taxRatio: parseMicros(l[3]),
    ));
  }
  return doc;
}
