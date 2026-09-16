/// The policy space, ported from backend/domain/policy.go.
library;

import 'decimal.dart';

/// The five dimensions of the policy space. A policy is one value of each.
const String dimMode = 'mode';
const String dimQuantum = 'quantum';
const String dimStage = 'stage';
const String dimOrder = 'order';
const String dimAlloc = 'allocation';

/// The dimensions in the order every report prints them.
const List<String> dimensions = <String>[
  dimMode,
  dimQuantum,
  dimStage,
  dimOrder,
  dimAlloc,
];

/// The dimension in words, for a heading.
String dimensionLabel(String dim) {
  switch (dim) {
    case dimMode:
      return 'rounding mode';
    case dimQuantum:
      return 'rounding quantum';
    case dimStage:
      return 'quantisation stage';
    case dimOrder:
      return 'operand order';
    case dimAlloc:
      return 'residual allocation';
  }
  return dim;
}

/// The dimension in the plural, written out rather than made by adding an s,
/// because "rounding quantums" is not a phrase.
String dimensionLabelPlural(String dim) {
  switch (dim) {
    case dimMode:
      return 'rounding modes';
    case dimQuantum:
      return 'rounding quanta';
    case dimStage:
      return 'quantisation stages';
    case dimOrder:
      return 'operand orders';
    case dimAlloc:
      return 'residual allocations';
  }
  return dim;
}

// The eight rounding modes.
const String modeHalfUp = 'half_up';
const String modeHalfDown = 'half_down';
const String modeHalfEven = 'half_even';
const String modeHalfOdd = 'half_odd';
const String modeCeiling = 'ceiling';
const String modeFloor = 'floor';
const String modeAwayFromZero = 'away_from_zero';
const String modeTowardZero = 'toward_zero';

// The five quanta, as micros.
const int quantumTenThousandth = 100;
const int quantumThousandth = 1000;
const int quantumHundredth = 10000;
const int quantumTenth = 100000;
const int quantumUnit = 1000000;

// The five quantisation stages: where in the arithmetic the rounding happens.
const String stagePerLine = 'per_line';
const String stageAfterDiscount = 'after_discount';
const String stagePerTaxComponent = 'per_tax_component';
const String stageAtTotal = 'at_total';
const String stageNoneUntilEnd = 'none_until_end';

// The two operand orders.
const String orderDiscountFirst = 'discount_then_tax';
const String orderTaxFirst = 'tax_then_discount';

// The four residual allocations.
const String allocLargestRemainder = 'largest_remainder';
const String allocFirstRow = 'first_row';
const String allocLastRow = 'last_row';
const String allocRoundRobin = 'round_robin';

/// The value a dimension takes in a canonical policy when that dimension cannot
/// change anything for that policy's stage.
///
/// It is a value, not a missing field, on purpose. A report that leaves the
/// operand order blank invites the reader to supply their own idea of what it
/// was; one that says "inert" has said something, and the proof of why is
/// printed beside it.
const String inert = 'inert';

/// How a report renders an inert dimension in a column.
const String inertDisplay = '—';

/// Whether the operand order can change what a stage produces.
///
/// The discount and the tax are both multiplications by a scalar, and
/// multiplication commutes, so applying them in either order to the same
/// starting value gives the same result -- unless something rounds in between,
/// because rounding does not commute with multiplication.
bool orderIsLive(String stage) =>
    stage == stageAfterDiscount || stage == stagePerTaxComponent;

/// Whether the residual allocation can change what a stage produces.
///
/// A residual is what is left when a rounded total does not equal the sum of the
/// rounded parts. Under the three stages that round every line the document
/// figures ARE the sums of the rounded lines, so the two can never differ.
bool allocIsLive(String stage) =>
    stage == stageAtTotal || stage == stageNoneUntilEnd;

/// The dimensions that cannot change anything for a stage.
List<String> inertDimensions(String stage) {
  final out = <String>[];
  if (!orderIsLive(stage)) out.add(dimOrder);
  if (!allocIsLive(stage)) out.add(dimAlloc);
  return out;
}

/// The argument, in words, for why a dimension cannot matter under a stage.
String inertProof(String stage, String dim) {
  switch (dim) {
    case dimOrder:
      return 'the discount and the tax are both multiplications by a scalar, '
          'and this stage rounds nothing between them, so the two orders '
          'multiply the same numbers together and cannot give different answers';
    case dimAlloc:
      return 'this stage rounds every line, so each document figure is the sum '
          'of figures that are already whole numbers of the quantum; a rounded '
          'total and the sum of the rounded parts cannot differ, so no residual '
          'exists to allocate';
  }
  return '';
}

/// One candidate: one value of each of the five dimensions. A dimension that is
/// inert for the policy's stage carries [inert].
class Policy {
  const Policy({
    required this.mode,
    required this.quantum,
    required this.stage,
    required this.order,
    required this.alloc,
  });

  final String mode;
  final int quantum;
  final String stage;
  final String order;
  final String alloc;

  /// This policy's value on one dimension.
  String value(String dim) {
    switch (dim) {
      case dimMode:
        return mode;
      case dimQuantum:
        return plainMicros(quantum);
      case dimStage:
        return stage;
      case dimOrder:
        return order;
      case dimAlloc:
        return alloc;
    }
    return '';
  }

  /// The policy as one line, in dimension order.
  String get oneLine => dimensions
      .map((d) => value(d) == inert ? inertDisplay : value(d))
      .join(' / ');

  @override
  bool operator ==(Object other) =>
      other is Policy &&
      other.mode == mode &&
      other.quantum == quantum &&
      other.stage == stage &&
      other.order == order &&
      other.alloc == alloc;

  @override
  int get hashCode => Object.hash(mode, quantum, stage, order, alloc);

  @override
  String toString() => oneLine;
}

/// One row of the policy catalogue: one value of one dimension, with the words
/// the interface shows and whether it is still in use.
class CatalogueValue {
  const CatalogueValue({
    required this.dimension,
    required this.code,
    required this.label,
    required this.ordinal,
    required this.definition,
    required this.active,
    required this.source,
  });

  final String dimension;
  final String code;
  final String label;
  final int ordinal;
  final String definition;
  final bool active;

  /// Where the row's current values came from, as the wire spells it.
  final String source;

  bool get isDefault => source == 'seed';

  CatalogueValue copyWith({bool? active, String? source}) => CatalogueValue(
        dimension: dimension,
        code: code,
        label: label,
        ordinal: ordinal,
        definition: definition,
        active: active ?? this.active,
        source: source ?? this.source,
      );

  static CatalogueValue fromJson(Map<String, dynamic> json) => CatalogueValue(
        dimension: json['dimension'] as String? ?? '',
        code: json['code'] as String? ?? '',
        label: json['label'] as String? ?? '',
        ordinal: (json['ordinal'] as num?)?.toInt() ?? 0,
        definition: json['definition'] as String? ?? '',
        active: json['active'] as bool? ?? false,
        source: json['source'] as String? ?? 'user',
      );
}

/// One line of the inertness proof: a stage, and the dimensions that cannot
/// matter under it.
class InertSummary {
  const InertSummary({
    required this.stage,
    required this.inertFor,
    required this.tuples,
    required this.behaviours,
  });

  final String stage;
  final List<String> inertFor;
  final int tuples;
  final int behaviours;

  String get proof => inertFor.isEmpty ? '' : inertProof(stage, inertFor.first);
}

/// The policy space as the replay uses it: the active values of each dimension,
/// in catalogue order.
///
/// The catalogue is the product. The replay can enumerate anything, but it
/// enumerates only what this holds, so switching a rounding mode off takes it
/// out of every later run with no code change.
class Catalogue {
  Catalogue(List<CatalogueValue> values)
      : _values = List<CatalogueValue>.unmodifiable(
          List<CatalogueValue>.from(values)
            ..sort((a, b) {
              final byDim = a.dimension.compareTo(b.dimension);
              if (byDim != 0) return byDim;
              final byOrdinal = a.ordinal.compareTo(b.ordinal);
              if (byOrdinal != 0) return byOrdinal;
              return a.code.compareTo(b.code);
            }),
        );

  final List<CatalogueValue> _values;

  List<CatalogueValue> get all => _values;

  List<CatalogueValue> active(String dim) =>
      _values.where((v) => v.dimension == dim && v.active).toList();

  List<String> codes(String dim) => active(dim).map((v) => v.code).toList();

  int retired(String dim) =>
      _values.where((v) => v.dimension == dim && !v.active).length;

  /// The codes of one dimension as a report writes them: a quantum is an amount,
  /// and an amount is written one way everywhere in this app.
  List<String> displayValues(String dim) => codes(dim).map((code) {
        if (dim == dimQuantum) {
          try {
            return plainMicros(parseMicros(code));
          } on MicrosFormatException {
            return code;
          }
        }
        return code;
      }).toList();

  String labelOf(String dim, String code) {
    for (final v in _values) {
      if (v.dimension == dim && v.code == code) return v.label;
    }
    return code;
  }

  String definitionOf(String dim, String code) {
    for (final v in _values) {
      if (v.dimension == dim && v.code == code) return v.definition;
    }
    return '';
  }

  /// Whether every dimension has at least one value in use, and which do not.
  List<String> get missingDimensions =>
      dimensions.where((d) => codes(d).isEmpty).toList();

  bool get complete => missingDimensions.isEmpty;

  bool get narrowed => dimensions.any((d) => retired(d) > 0);

  /// The size of the raw cross product: every value of every dimension against
  /// every other, inert dimensions included.
  int get tupleCount {
    var n = 1;
    for (final d in dimensions) {
      n *= codes(d).length;
    }
    return n;
  }

  /// The proof, per stage, of which dimensions that stage cannot speak to.
  List<InertSummary> get inertSummaries {
    final orders = codes(dimOrder).length;
    final allocs = codes(dimAlloc).length;
    final perStage = codes(dimQuantum).length * codes(dimMode).length;
    return codes(dimStage).map((stage) {
      final liveOrders = orderIsLive(stage) ? orders : 1;
      final liveAllocs = allocIsLive(stage) ? allocs : 1;
      return InertSummary(
        stage: stage,
        inertFor: inertDimensions(stage),
        tuples: perStage * orders * allocs,
        behaviours: perStage * liveOrders * liveAllocs,
      );
    }).toList();
  }

  /// How many distinct functions the catalogue describes.
  int get behaviourCount =>
      inertSummaries.fold(0, (sum, s) => sum + s.behaviours);

  /// Every canonical policy the catalogue allows: the cross product with the
  /// inert dimensions collapsed, so each member is a distinct function.
  ///
  /// The order is fixed -- stage, then quantum, then mode, then order, then
  /// allocation -- so two runs over the same catalogue enumerate the same list.
  List<Policy> enumerate() {
    final out = <Policy>[];
    for (final stage in codes(dimStage)) {
      final orders = orderIsLive(stage) ? codes(dimOrder) : <String>[inert];
      final allocs = allocIsLive(stage) ? codes(dimAlloc) : <String>[inert];
      for (final q in codes(dimQuantum)) {
        int quantum;
        try {
          quantum = parseMicros(q);
        } on MicrosFormatException {
          continue;
        }
        if (quantum <= 0) continue;
        for (final mode in codes(dimMode)) {
          for (final order in orders) {
            for (final alloc in allocs) {
              out.add(Policy(
                mode: mode,
                quantum: quantum,
                stage: stage,
                order: order,
                alloc: alloc,
              ));
            }
          }
        }
      }
    }
    return out;
  }

  /// The catalogue in one line.
  String get spaceSummary => dimensions.map((dim) {
        final n = codes(dim).length;
        final label = n == 1 ? dimensionLabel(dim) : dimensionLabelPlural(dim);
        final r = retired(dim);
        return r > 0 ? '$n $label ($r retired)' : '$n $label';
      }).join(', ');
}
