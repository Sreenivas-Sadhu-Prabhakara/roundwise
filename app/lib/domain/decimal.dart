/// Exact decimal amounts, ported from backend/domain/decimal.go.
///
/// This file and the four beside it are the one deliberate duplication in this
/// app: the browser demonstration has no Go binary behind it, so the replay has
/// to exist in Dart too. app/test/domain carries the parity tests that hold the
/// two to the same answers, figure for figure, against the same fixtures the Go
/// tests use.
///
/// Every amount is an integer count of MILLIONTHS of one accounting unit.
/// Nothing here is a float, and nothing here is a fixed count of the smallest
/// unit of some currency: which unit a counterparty settles in is the question
/// this app is trying to answer from their figures.
library;

/// How many micros make one accounting unit.
const int microScale = 1000000;

/// How many decimal places a micro can carry.
const int microPlaces = 6;

/// How many digits a number may have before the decimal point.
const int maxMicroDigits = 15;

/// The largest amount this port can hold.
///
/// Dart's `int` is a 64-bit integer when this code runs on a machine and a
/// 53-bit one when it runs in a browser, so the browser is the binding case and
/// the bound is written for it. A figure past it is reported as too large,
/// exactly as the Go side reports a figure past its own bound, rather than being
/// carried as a number that has quietly lost its last digits.
const int maxSafeMicros = 9007199254740991;

/// A number this app could not read, with the reason in the words the interface
/// shows.
class MicrosFormatException implements Exception {
  MicrosFormatException(this.message, {this.tooManyPlaces = false});

  final String message;

  /// Whether the number had more decimal places than a micro carries, which the
  /// reader turns into its own rule code.
  final bool tooManyPlaces;

  @override
  String toString() => message;
}

/// Reads a plain decimal number into micros.
///
/// It accepts an optional sign, digits, an optional decimal point and up to six
/// places after it. It does not accept exponents, thousands separators, currency
/// symbols or spaces inside the number: every one of those is a place where two
/// readers could disagree about what the file said.
int parseMicros(String input) {
  var t = input.trim();
  if (t.isEmpty) {
    throw MicrosFormatException('there is no number here');
  }

  var negative = false;
  if (t.startsWith('+')) {
    t = t.substring(1);
  } else if (t.startsWith('-')) {
    negative = true;
    t = t.substring(1);
  }
  if (t.isEmpty) {
    throw MicrosFormatException('a sign with no number after it');
  }

  final point = t.indexOf('.');
  String intPart;
  String fracPart;
  if (point < 0) {
    intPart = t;
    fracPart = '';
  } else {
    intPart = t.substring(0, point);
    fracPart = t.substring(point + 1);
    if (fracPart.contains('.')) {
      throw MicrosFormatException('more than one decimal point');
    }
  }
  if (intPart.isEmpty && fracPart.isEmpty) {
    throw MicrosFormatException('a decimal point with no digits around it');
  }
  _requireDigits(intPart);
  _requireDigits(fracPart);
  if (fracPart.length > microPlaces) {
    throw MicrosFormatException(
      'more decimal places than this app carries: ${fracPart.length} places, '
      'and this app carries $microPlaces',
      tooManyPlaces: true,
    );
  }
  final trimmed = intPart.replaceFirst(RegExp(r'^0+'), '');
  if (trimmed.length > maxMicroDigits) {
    throw MicrosFormatException(
      'more than $maxMicroDigits digits before the decimal point',
    );
  }

  var whole = 0;
  for (var i = 0; i < intPart.length; i++) {
    whole = whole * 10 + (intPart.codeUnitAt(i) - 0x30);
  }
  var frac = 0;
  for (var i = 0; i < microPlaces; i++) {
    frac *= 10;
    if (i < fracPart.length) {
      frac += fracPart.codeUnitAt(i) - 0x30;
    }
  }

  final out = whole * microScale + frac;
  return negative ? -out : out;
}

void _requireDigits(String s) {
  for (var i = 0; i < s.length; i++) {
    final c = s.codeUnitAt(i);
    if (c < 0x30 || c > 0x39) {
      throw MicrosFormatException('"${s[i]}" is not a digit');
    }
  }
}

/// Renders micros as a plain decimal with at least [minPlaces] places and no
/// trailing zeros beyond that. It never rounds: every micro is shown.
String formatMicros(int value, {int minPlaces = 2}) {
  var places = minPlaces;
  if (places < 0) places = 0;
  if (places > microPlaces) places = microPlaces;

  var n = value;
  final sign = n < 0 ? '-' : '';
  if (n < 0) n = -n;

  final whole = n ~/ microScale;
  final frac = n % microScale;
  var digits = frac.toString().padLeft(microPlaces, '0');
  var end = digits.length;
  while (end > places && digits.codeUnitAt(end - 1) == 0x30) {
    end--;
  }
  if (end == 0) {
    return '$sign$whole';
  }
  return '$sign$whole.${digits.substring(0, end)}';
}

/// The two-place form every figure in this app is printed in.
String micros(int value) => formatMicros(value);

/// How many decimal places a figure actually uses, trailing zeros ignored.
int microsPlaces(int value) {
  var n = value < 0 ? -value : value;
  var frac = n % microScale;
  if (frac == 0) return 0;
  var places = microPlaces;
  while (frac % 10 == 0) {
    frac = frac ~/ 10;
    places--;
  }
  return places;
}

/// Micros with exactly the places the figure uses and no more: a quantum of a
/// hundredth prints as "0.01" and a quantum of a whole unit as "1".
String plainMicros(int value) => formatMicros(value, minPlaces: microsPlaces(value));

/// The fixed denominator every exact numerator is taken over.
///
/// A line's value is a quantity times a unit price times one minus a discount
/// ratio times one plus a tax ratio. Each of those four is an integer count of
/// millionths, so the product of the four numerators sits over ten to the
/// twenty-fourth.
final BigInt exactDenominator = BigInt.from(10).pow(24);

/// The factor that turns a figure in micros into a numerator over
/// [exactDenominator].
final BigInt microToExact = BigInt.from(10).pow(18);

/// One million, as a big integer, which is every scalar's denominator.
final BigInt bigMicroScale = BigInt.from(microScale);
