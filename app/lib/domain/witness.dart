/// The witness search, ported from backend/domain/witness.go.
library;

import 'compute.dart';
import 'decimal.dart';
import 'models.dart' show Witness, headerLine, totalLineLabel;
import 'policy.dart';

/// The result of one search: the document it found, and how many it tried.
typedef WitnessSearch = ({Witness? witness, int probes, Document? doc});

/// Looks for a document that tells two of the surviving values of one dimension
/// apart.
///
/// What it does NOT do is search forever. It tries a fixed, ordered catalogue of
/// probe documents -- built to land exactly on the midpoints and to leave
/// residuals, which is where candidates differ if they differ anywhere -- and
/// stops at the first one that separates the pair or when the budget runs out.
/// If it finds nothing it says "this search did not find one", not "none
/// exists": those are different claims and only the first is true.
WitnessSearch findWitness(List<Policy> survivors, String dim, int budget) {
  final pair = _pickPair(survivors, dim);
  if (pair == null) return (witness: null, probes: 0, doc: null);
  var remaining = budget <= 0 ? 20000 : budget;

  final probes = probeDocuments();
  var tried = 0;
  for (final doc in probes) {
    if (tried >= remaining) break;
    tried++;
    final fa = replay(pair.a, doc);
    final fb = replay(pair.b, doc);
    if (fa.overflowed || fb.overflowed) continue;
    final diff = firstDifference(doc, fa, fb);
    if (diff != null) {
      return (
        witness: Witness(
          rows: probeRows(doc),
          ask: diff.where,
          aValue: pair.a.value(dim),
          bValue: pair.b.value(dim),
          aFigure: micros(diff.a),
          bFigure: micros(diff.b),
          aPolicy: pair.a.oneLine,
          bPolicy: pair.b.oneLine,
        ),
        probes: tried,
        doc: doc,
      );
    }
  }
  return (witness: null, probes: tried, doc: null);
}

/// Chooses which two survivors to separate: two that take different values on
/// the dimension and agree on as much else as possible, so that the witness is
/// about that dimension and not about four things at once.
({Policy a, Policy b})? _pickPair(List<Policy> survivors, String dim) {
  Policy? bestA;
  Policy? bestB;
  var bestDistance = -1;
  for (var i = 0; i < survivors.length; i++) {
    for (var j = i + 1; j < survivors.length; j++) {
      final a = survivors[i];
      final b = survivors[j];
      if (a.value(dim) == b.value(dim) ||
          a.value(dim) == inert ||
          b.value(dim) == inert) {
        continue;
      }
      var d = 0;
      for (final other in dimensions) {
        if (other != dim && a.value(other) != b.value(other)) d++;
      }
      if (bestDistance < 0 || d < bestDistance) {
        bestA = a;
        bestB = b;
        bestDistance = d;
        if (d == 0) return (a: a, b: b);
      }
    }
  }
  if (bestDistance < 0) return null;
  return (a: bestA!, b: bestB!);
}

/// The first figure, in reading order, that two candidates disagree about.
({String where, int a, int b})? firstDifference(
    Document doc, Figures a, Figures b) {
  for (var i = 0; i < doc.lines.length; i++) {
    for (final field in fields) {
      final av = a.figure(i, field);
      final bv = b.figure(i, field);
      if (av != null && bv != null && av != bv) {
        return (
          where: "line ${doc.lines[i].number}'s ${fieldLabel(field)}",
          a: av,
          b: bv
        );
      }
    }
  }
  for (final field in fields) {
    final av = a.figure(-1, field);
    final bv = b.figure(-1, field);
    if (av != null && bv != null && av != bv) {
      return (where: "the total row's ${fieldLabel(field)}", a: av, b: bv);
    }
  }
  return null;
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
