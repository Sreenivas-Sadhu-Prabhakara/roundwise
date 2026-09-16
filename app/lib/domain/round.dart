/// Quantisation and residual allocation, ported from backend/domain/round.go
/// and backend/domain/allocate.go.
library;

import 'decimal.dart';
import 'policy.dart';

final BigInt _one = BigInt.one;
final BigInt _zero = BigInt.zero;

/// Rounds an exact numerator to a whole number of quanta under one mode, and
/// returns that count of quanta.
///
/// The two candidate answers are always the two neighbours the value sits
/// between: `toward`, the one nearer zero, and `away`, the one further from it.
/// Every mode is a rule for picking one of those two, so an unknown mode cannot
/// silently produce a third answer.
BigInt quantiseSteps(BigInt numerator, BigInt divisor, String mode) {
  // Dart's ~/ and % truncate toward zero for BigInt, which is what the toward
  // neighbour needs.
  final toward = numerator ~/ divisor;
  final rem = numerator - toward * divisor;
  if (rem == _zero) return toward;

  final step = numerator.isNegative ? -_one : _one;
  final away = toward + step;

  switch (mode) {
    case modeTowardZero:
      return toward;
    case modeAwayFromZero:
      return away;
    case modeCeiling:
      return numerator.isNegative ? toward : away;
    case modeFloor:
      return numerator.isNegative ? away : toward;
  }

  // The four half-modes. Comparing twice the remainder against the quantum
  // answers "is this past the midpoint" in integers, with no division and no
  // halved quantum that might not be a whole number.
  final twice = rem.abs() * BigInt.two;
  final cmp = twice.compareTo(divisor);
  if (cmp > 0) return away;
  if (cmp < 0) return toward;

  // An exact half. The two neighbours differ by one, so exactly one of them is
  // an even number of quanta and exactly one is odd.
  final towardIsEven = toward.isEven;
  switch (mode) {
    case modeHalfUp:
      return away;
    case modeHalfDown:
      return toward;
    case modeHalfEven:
      return towardIsEven ? toward : away;
    case modeHalfOdd:
      return towardIsEven ? away : toward;
  }
  return toward;
}

/// Rounds an exact numerator to a whole number of quanta and returns the
/// numerator of that rounded value.
BigInt quantise(BigInt numerator, BigInt divisor, String mode) =>
    quantiseSteps(numerator, divisor, mode) * divisor;

/// The number of whole quanta at or below a value, and the part left over.
///
/// The remainder is always in [0, divisor), including for a negative value, so
/// the residual allocation can order lines by "how much of a quantum is left
/// over" without a sign making the order mean two different things in the same
/// document.
({BigInt steps, BigInt remainder}) floorSteps(BigInt numerator, BigInt divisor) {
  var steps = numerator ~/ divisor;
  var remainder = numerator - steps * divisor;
  if (remainder.isNegative) {
    steps -= _one;
    remainder += divisor;
  }
  return (steps: steps, remainder: remainder);
}

/// Splits a rounded total over parts whose exact values are known.
///
/// Every part first takes the whole quanta that fit inside its own exact value;
/// what is left of the total after that is a whole number of quanta that belongs
/// to nobody in particular, and the four rules are four answers to where it
/// goes. The counts always add up to [totalSteps] exactly.
List<BigInt> allocate(
  BigInt totalSteps,
  List<BigInt> weights,
  BigInt divisor,
  String rule,
) {
  final n = weights.length;
  final out = <BigInt>[];
  if (n == 0) return out;

  final remainders = <BigInt>[];
  var sum = _zero;
  for (final w in weights) {
    final f = floorSteps(w, divisor);
    out.add(f.steps);
    remainders.add(f.remainder);
    sum += f.steps;
  }

  final residual = totalSteps - sum;
  if (residual == _zero) return out;

  // A residual larger than the number of parts can only arise when parts carry
  // opposite signs. Everybody takes the same whole share first, and the rules
  // below place what is left, which is smaller than the number of parts.
  final parts = BigInt.from(n);
  var base = residual ~/ parts;
  var extra = residual - base * parts;
  if (extra.isNegative) {
    base -= _one;
    extra += parts;
  }
  if (base != _zero) {
    for (var i = 0; i < n; i++) {
      out[i] = out[i] + base;
    }
  }
  final spare = extra.toInt();
  if (spare == 0) return out;

  switch (rule) {
    case allocFirstRow:
      out[0] = out[0] + BigInt.from(spare);
    case allocLastRow:
      out[n - 1] = out[n - 1] + BigInt.from(spare);
    case allocRoundRobin:
      for (var i = 0; i < spare; i++) {
        out[i % n] = out[i % n] + _one;
      }
    default:
      final order = List<int>.generate(n, (i) => i);
      order.sort((a, b) {
        final cmp = remainders[b].compareTo(remainders[a]);
        if (cmp != 0) return cmp;
        return a.compareTo(b);
      });
      for (var i = 0; i < spare; i++) {
        out[order[i]] = out[order[i]] + _one;
      }
  }
  return out;
}

/// Turns a count of quanta into an amount, or null when the figure is too large
/// for this port to hold.
int? stepsToMicros(BigInt steps, int quantum) {
  final v = steps * BigInt.from(quantum);
  if (v.abs() > BigInt.from(maxSafeMicros)) return null;
  return v.toInt();
}
