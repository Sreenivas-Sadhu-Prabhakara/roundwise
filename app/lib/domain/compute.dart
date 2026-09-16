/// The replay of one document under one policy, ported from
/// backend/domain/compute.go.
library;

import 'decimal.dart';
import 'policy.dart';
import 'round.dart';

/// The three figures a document can state, per line and in total.
const String fieldNet = 'net';
const String fieldTax = 'tax';
const String fieldGross = 'gross';

/// The fields in the order a report prints them.
const List<String> fields = <String>[fieldNet, fieldTax, fieldGross];

/// The field in the words the input file's header uses.
String fieldLabel(String field) {
  switch (field) {
    case fieldNet:
      return 'their_net';
    case fieldTax:
      return 'their_tax';
    case fieldGross:
      return 'their_gross';
  }
  return field;
}

/// One line of one document as the input file wrote it.
class Line {
  const Line({
    required this.number,
    required this.rowNo,
    required this.excerpt,
    required this.quantity,
    required this.unitPrice,
    required this.discountRatio,
    required this.taxRatio,
  });

  final int number;

  /// The physical row of the input file this line was read from, so a finding
  /// about it can be anchored where the reader can see it.
  final int rowNo;
  final String excerpt;

  final int quantity;
  final int unitPrice;
  final int discountRatio;
  final int taxRatio;
}

/// One figure the counterparty stated, and where in the input file it was
/// stated.
class Observation {
  const Observation({
    required this.lineIndex,
    required this.field,
    required this.value,
    required this.rowNo,
    required this.excerpt,
    required this.label,
  });

  /// The index into the document's lines, or -1 for a figure the document stated
  /// about itself.
  final int lineIndex;
  final String field;
  final int value;
  final int rowNo;
  final String excerpt;

  /// How a report names the place: "line 2", or "total".
  final String label;
}

/// One invoice, settlement or remittance: its lines, and the figures the
/// counterparty stated for it.
class Document {
  Document({required this.ref, required this.rowNo});

  final String ref;
  final int rowNo;
  final List<Line> lines = <Line>[];
  final List<Observation> observations = <Observation>[];
  int totalRowNo = 0;
  String totalExcerpt = '';
}

/// One line's exact values, as numerators over [exactDenominator]. They do not
/// depend on the policy, so they are worked out once per line and then reused by
/// every candidate.
class _ExactLine {
  const _ExactLine({
    required this.net,
    required this.gross,
    required this.taxed,
    required this.taxOnNet,
    required this.taxOnBase,
    required this.discountFactor,
    required this.taxFactor,
  });

  final BigInt net;
  final BigInt gross;
  final BigInt taxed;
  final BigInt taxOnNet;
  final BigInt taxOnBase;
  final BigInt discountFactor;
  final BigInt taxFactor;
}

/// A document with its lines' exact values and their sums already worked out.
class ExactDocument {
  ExactDocument(Document doc)
      : _lines = <_ExactLine>[],
        sumNet = BigInt.zero,
        sumGross = BigInt.zero,
        sumTax = BigInt.zero {
    for (final l in doc.lines) {
      final base = BigInt.from(l.quantity) * BigInt.from(l.unitPrice);
      final discountFactor = bigMicroScale - BigInt.from(l.discountRatio);
      final taxFactor = bigMicroScale + BigInt.from(l.taxRatio);

      final net = base * discountFactor * bigMicroScale;
      final gross = base * discountFactor * taxFactor;
      final taxed = base * taxFactor * bigMicroScale;
      final line = _ExactLine(
        net: net,
        gross: gross,
        taxed: taxed,
        taxOnNet: gross - net,
        taxOnBase: base * BigInt.from(l.taxRatio) * bigMicroScale,
        discountFactor: discountFactor,
        taxFactor: taxFactor,
      );
      _lines.add(line);
      sumNet += line.net;
      sumGross += line.gross;
      sumTax += line.taxOnNet;
    }
  }

  final List<_ExactLine> _lines;
  BigInt sumNet;
  BigInt sumGross;
  BigInt sumTax;

  int get lineCount => _lines.length;
}

/// What one candidate policy says a document's numbers are.
class Figures {
  Figures({
    required this.lineNet,
    required this.lineTax,
    required this.lineGross,
    required this.net,
    required this.tax,
    required this.gross,
    required this.overflowed,
  });

  final List<int> lineNet;
  final List<int> lineTax;
  final List<int> lineGross;
  final int net;
  final int tax;
  final int gross;

  /// True when a figure came out too large to hold. The replay then declines to
  /// compare it rather than comparing a number it had to damage to carry.
  final bool overflowed;

  /// One of the nine figures by field and line index, or null when the document
  /// does not have it.
  int? figure(int lineIndex, String field) {
    if (overflowed) return null;
    if (lineIndex < 0) {
      switch (field) {
        case fieldNet:
          return net;
        case fieldTax:
          return tax;
        case fieldGross:
          return gross;
      }
      return null;
    }
    List<int> from;
    switch (field) {
      case fieldNet:
        from = lineNet;
      case fieldTax:
        from = lineTax;
      case fieldGross:
        from = lineGross;
      default:
        return null;
    }
    if (lineIndex >= from.length) return null;
    return from[lineIndex];
  }
}

/// Computes what one policy says a document's figures are.
Figures replay(Policy policy, Document doc) =>
    replayExact(policy, ExactDocument(doc));

/// The five stages are five different places to put the rounding, and each one
/// is written out below rather than folded into a shared loop with flags,
/// because the difference between them is the whole subject.
Figures replayExact(Policy policy, ExactDocument ex) {
  final n = ex.lineCount;
  final divisor = BigInt.from(policy.quantum) * microToExact;
  final mode = policy.mode;

  var netSteps = List<BigInt>.filled(n, BigInt.zero);
  var taxSteps = List<BigInt>.filled(n, BigInt.zero);
  var grossSteps = List<BigInt>.filled(n, BigInt.zero);
  var totalNet = BigInt.zero;
  var totalTax = BigInt.zero;
  var totalGross = BigInt.zero;

  switch (policy.stage) {
    case stageAfterDiscount:
      // Rounding sits between the discount and the tax, so which of the two is
      // applied first changes what the second one is applied to.
      for (var i = 0; i < n; i++) {
        final e = ex._lines[i];
        if (policy.order == orderTaxFirst) {
          final taxed = quantise(e.taxed, divisor, mode);
          // The division by a million is exact: a rounded value is a whole
          // number of quanta and the finest quantum is a hundred micros.
          final grossExact = (taxed * e.discountFactor) ~/ bigMicroScale;
          grossSteps[i] = quantiseSteps(grossExact, divisor, mode);
        } else {
          final net = quantise(e.net, divisor, mode);
          final grossExact = (net * e.taxFactor) ~/ bigMicroScale;
          grossSteps[i] = quantiseSteps(grossExact, divisor, mode);
        }
        netSteps[i] = quantiseSteps(e.net, divisor, mode);
        taxSteps[i] = grossSteps[i] - netSteps[i];
      }
      totalNet = _sum(netSteps);
      totalTax = _sum(taxSteps);
      totalGross = _sum(grossSteps);

    case stagePerTaxComponent:
      // The tax is rounded on its own rather than fallen out of the difference
      // between two rounded figures, so what it is a percentage OF is visible.
      for (var i = 0; i < n; i++) {
        final e = ex._lines[i];
        netSteps[i] = quantiseSteps(e.net, divisor, mode);
        taxSteps[i] = policy.order == orderTaxFirst
            ? quantiseSteps(e.taxOnBase, divisor, mode)
            : quantiseSteps(e.taxOnNet, divisor, mode);
        grossSteps[i] = netSteps[i] + taxSteps[i];
      }
      totalNet = _sum(netSteps);
      totalTax = _sum(taxSteps);
      totalGross = _sum(grossSteps);

    case stageAtTotal:
      // Nothing is rounded per line. Each document figure is rounded once from
      // its own exact sum, and the line figures are what allocating those
      // document figures back over the lines produces.
      totalNet = quantiseSteps(ex.sumNet, divisor, mode);
      totalTax = quantiseSteps(ex.sumTax, divisor, mode);
      totalGross = quantiseSteps(ex.sumGross, divisor, mode);
      netSteps = allocate(totalNet, _fieldOf(ex, fieldNet), divisor, policy.alloc);
      taxSteps = allocate(totalTax, _fieldOf(ex, fieldTax), divisor, policy.alloc);
      grossSteps =
          allocate(totalGross, _fieldOf(ex, fieldGross), divisor, policy.alloc);

    case stageNoneUntilEnd:
      // One figure is rounded for the whole document: the grand total. The net
      // total and the tax total are what splitting that one rounded figure
      // between them gives.
      totalGross = quantiseSteps(ex.sumGross, divisor, mode);
      final split = allocate(
          totalGross, <BigInt>[ex.sumNet, ex.sumTax], divisor, policy.alloc);
      totalNet = split[0];
      totalTax = split[1];
      netSteps = allocate(totalNet, _fieldOf(ex, fieldNet), divisor, policy.alloc);
      taxSteps = allocate(totalTax, _fieldOf(ex, fieldTax), divisor, policy.alloc);
      grossSteps =
          allocate(totalGross, _fieldOf(ex, fieldGross), divisor, policy.alloc);

    default:
      // per_line. Each line is rounded once, from the complete product. The
      // discount and the tax are multiplied together before anything rounds,
      // which is why the operand order cannot be seen from a file produced this
      // way.
      for (var i = 0; i < n; i++) {
        final e = ex._lines[i];
        netSteps[i] = quantiseSteps(e.net, divisor, mode);
        grossSteps[i] = quantiseSteps(e.gross, divisor, mode);
        taxSteps[i] = grossSteps[i] - netSteps[i];
      }
      totalNet = _sum(netSteps);
      totalTax = _sum(taxSteps);
      totalGross = _sum(grossSteps);
  }

  final lineNet = <int>[];
  final lineTax = <int>[];
  final lineGross = <int>[];
  var ok = true;
  for (var i = 0; i < n; i++) {
    final a = stepsToMicros(netSteps[i], policy.quantum);
    final b = stepsToMicros(taxSteps[i], policy.quantum);
    final c = stepsToMicros(grossSteps[i], policy.quantum);
    if (a == null || b == null || c == null) {
      ok = false;
      break;
    }
    lineNet.add(a);
    lineTax.add(b);
    lineGross.add(c);
  }
  final net = stepsToMicros(totalNet, policy.quantum);
  final tax = stepsToMicros(totalTax, policy.quantum);
  final gross = stepsToMicros(totalGross, policy.quantum);
  if (net == null || tax == null || gross == null) ok = false;

  return Figures(
    lineNet: lineNet,
    lineTax: lineTax,
    lineGross: lineGross,
    net: net ?? 0,
    tax: tax ?? 0,
    gross: gross ?? 0,
    overflowed: !ok,
  );
}

BigInt _sum(List<BigInt> steps) =>
    steps.fold(BigInt.zero, (a, b) => a + b);

List<BigInt> _fieldOf(ExactDocument ex, String field) =>
    ex._lines.map((e) {
      switch (field) {
        case fieldNet:
          return e.net;
        case fieldTax:
          return e.taxOnNet;
        default:
          return e.gross;
      }
    }).toList();
