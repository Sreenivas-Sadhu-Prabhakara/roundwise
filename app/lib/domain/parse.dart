/// The reader for the input file, ported from backend/domain/case.go.
library;

import 'codes.dart';
import 'compute.dart';
import 'decimal.dart';
import 'models.dart' show requiredColumns, headerLine, totalLineLabel;

// The nine columns.
const String colDoc = 'doc';
const String colLine = 'line';
const String colQty = 'qty';
const String colUnitPrice = 'unit_price';
const String colDiscount = 'discount';
const String colTax = 'tax';
const String colTheirNet = 'their_net';
const String colTheirTax = 'their_tax';
const String colTheirGross = 'their_gross';

/// A discount of 1 is everything off; more than that is money flowing the other
/// way. A tax ratio above 2 is more than two hundred per cent, which in practice
/// is a percentage somebody wrote where a ratio was expected.
const int maxDiscountRatio = 1000000;
const int maxTaxRatio = 2000000;

/// A finding before the rule book has been consulted: what was found, and where.
class RawFinding {
  const RawFinding({
    required this.code,
    this.row = 0,
    this.doc = '',
    this.line = '',
    this.field = '',
    this.excerpt = '',
    required this.detail,
  });

  final String code;
  final int row;
  final String doc;
  final String line;
  final String field;
  final String excerpt;
  final String detail;
}

/// A readable file: the documents it holds and how much of it was read.
class ParsedCase {
  ParsedCase({
    required this.documents,
    required this.rowCount,
    required this.observationCount,
    required this.findings,
  });

  final List<Document> documents;
  final int rowCount;
  final int observationCount;
  final List<RawFinding> findings;
}

/// Reads the input file into documents and observations.
///
/// It reports what it could not read as findings anchored at the row, and
/// carries on: a file with one unreadable row still has an answer in the rest of
/// it. What it does NOT do is guess -- a row it could not read takes no part in
/// the replay.
ParsedCase parseCase(String src, {int excerptChars = 160}) {
  final findings = <RawFinding>[];
  final rows = splitRows(src);

  var headerRow = -1;
  Map<String, int>? header;
  for (var i = 0; i < rows.length; i++) {
    if (_skippable(rows[i])) continue;
    headerRow = i;
    final split = splitCsvLine(rows[i]);
    if (split.unterminated) {
      findings.add(RawFinding(
        code: ruleUnterminatedQuote,
        row: i + 1,
        excerpt: excerptOf(rows[i], excerptChars),
        detail: 'a double quote on this row is never closed, so where one '
            'column ends and the next starts is not decided by the file',
      ));
    }
    header = _readHeader(split.fields, i + 1, rows[i], excerptChars, findings);
    break;
  }
  if (headerRow < 0) {
    findings.add(RawFinding(
      code: ruleNoHeader,
      detail: 'this file has no header row, so nothing here says which column '
          'is which; the header is $headerLine',
    ));
    return ParsedCase(
        documents: <Document>[],
        rowCount: rows.length,
        observationCount: 0,
        findings: findings);
  }
  if (header == null) {
    return ParsedCase(
        documents: <Document>[],
        rowCount: rows.length,
        observationCount: 0,
        findings: findings);
  }

  final docs = <String, Document>{};
  final order = <String>[];
  final seenLines = <String, Map<int, int>>{};
  final seenTotal = <String, int>{};
  final emptyTotal = <String>{};

  for (var i = headerRow + 1; i < rows.length; i++) {
    final row = rows[i];
    if (_skippable(row)) continue;
    final rowNo = i + 1;
    final excerpt = excerptOf(row, excerptChars);

    final split = splitCsvLine(row);
    if (split.unterminated) {
      findings.add(RawFinding(
        code: ruleUnterminatedQuote,
        row: rowNo,
        excerpt: excerpt,
        detail: 'a double quote on this row is never closed, so where one '
            'column ends and the next starts is not decided by the file',
      ));
      continue;
    }
    if (split.fields.length != header.length) {
      findings.add(RawFinding(
        code: ruleFieldCount,
        row: rowNo,
        excerpt: excerpt,
        detail: 'this row has ${split.fields.length} columns and the header has '
            '${header.length}, so which value belongs to which column is not '
            'decided by the file',
      ));
      continue;
    }
    String get(String name) => split.fields[header![name]!].trim();

    final docRef = get(colDoc);
    if (docRef.isEmpty) {
      findings.add(RawFinding(
        code: ruleDocMissing,
        row: rowNo,
        excerpt: excerpt,
        detail: 'the doc column is empty, so this row belongs to no document '
            'and cannot be added up with anything',
      ));
      continue;
    }

    var doc = docs[docRef];
    if (doc == null) {
      doc = Document(ref: docRef, rowNo: rowNo);
      docs[docRef] = doc;
      order.add(docRef);
      seenLines[docRef] = <int, int>{};
    }

    final label = get(colLine).toLowerCase();
    if (label == totalLineLabel) {
      findings.addAll(_readTotalRow(
          doc, get, rowNo, excerpt, seenTotal, emptyTotal));
      continue;
    }
    findings.addAll(
        _readLineRow(doc, get, label, rowNo, excerpt, seenLines[docRef]!));
  }

  final out = <Document>[];
  var observations = 0;
  for (final ref in order) {
    final doc = docs[ref]!;
    if (doc.lines.isEmpty) {
      findings.add(RawFinding(
        code: ruleNoLines,
        row: doc.rowNo,
        doc: ref,
        excerpt: doc.totalExcerpt,
        detail: 'this document states figures but has no lines, so there is no '
            'arithmetic to replay against them',
      ));
      continue;
    }
    if (doc.observations.isEmpty) {
      if (!emptyTotal.contains(ref)) {
        findings.add(RawFinding(
          code: ruleNoFigures,
          row: doc.rowNo,
          doc: ref,
          detail: 'this document has lines but states none of the '
              "counterparty's own figures, so there is nothing for a candidate "
              'policy to be right or wrong about',
        ));
      }
      continue;
    }
    out.add(doc);
    observations += doc.observations.length;
  }

  return ParsedCase(
    documents: out,
    rowCount: rows.length,
    observationCount: observations,
    findings: findings,
  );
}

List<RawFinding> _readLineRow(
  Document doc,
  String Function(String) get,
  String label,
  int rowNo,
  String excerpt,
  Map<int, int> seen,
) {
  final findings = <RawFinding>[];

  final number = int.tryParse(label) ?? 0;
  if (number < 1) {
    findings.add(RawFinding(
      code: ruleLineLabel,
      row: rowNo,
      doc: doc.ref,
      field: colLine,
      excerpt: excerpt,
      detail: 'the line column says "${get(colLine)}", and it has to be a whole '
          'number of 1 or more, or the word "$totalLineLabel"',
    ));
    return findings;
  }
  final first = seen[number];
  if (first != null) {
    findings.add(RawFinding(
      code: ruleLineRepeated,
      row: rowNo,
      doc: doc.ref,
      line: _lineLabel(number),
      excerpt: excerpt,
      detail: 'line $number of ${doc.ref} was already given on row $first, and '
          'two rows claiming the same line cannot both be replayed',
    ));
    return findings;
  }

  var quantity = 0;
  var unitPrice = 0;
  var discount = 0;
  var tax = 0;
  var bad = false;
  final inputs = <({String col, bool required})>[
    (col: colQty, required: true),
    (col: colUnitPrice, required: true),
    (col: colDiscount, required: false),
    (col: colTax, required: false),
  ];
  for (final f in inputs) {
    final raw = get(f.col);
    if (raw.isEmpty) {
      if (f.required) {
        findings.add(RawFinding(
          code: ruleLineMissingInput,
          row: rowNo,
          doc: doc.ref,
          line: _lineLabel(number),
          field: f.col,
          excerpt: excerpt,
          detail: 'the ${f.col} column is empty on a line row, and the '
              'arithmetic starts from it',
        ));
        bad = true;
      }
      continue;
    }
    try {
      final v = parseMicros(raw);
      switch (f.col) {
        case colQty:
          quantity = v;
        case colUnitPrice:
          unitPrice = v;
        case colDiscount:
          discount = v;
        case colTax:
          tax = v;
      }
    } on MicrosFormatException catch (e) {
      findings.add(_numberFinding(
          e, rowNo, doc.ref, _lineLabel(number), f.col, raw, excerpt));
      bad = true;
    }
  }
  if (bad) return findings;

  if (discount < 0 || discount > maxDiscountRatio) {
    findings.add(RawFinding(
      code: ruleRatioRange,
      row: rowNo,
      doc: doc.ref,
      line: _lineLabel(number),
      field: colDiscount,
      excerpt: excerpt,
      detail: 'the discount is ${plainMicros(discount)}, and a discount ratio '
          'is between 0 and 1; 10% is written 0.1, not 10',
    ));
    return findings;
  }
  if (tax < 0 || tax > maxTaxRatio) {
    findings.add(RawFinding(
      code: ruleRatioRange,
      row: rowNo,
      doc: doc.ref,
      line: _lineLabel(number),
      field: colTax,
      excerpt: excerpt,
      detail: 'the tax is ${plainMicros(tax)}, and a tax ratio is between 0 '
          'and 2; 8.25% is written 0.0825, not 8.25',
    ));
    return findings;
  }

  seen[number] = rowNo;
  doc.lines.add(Line(
    number: number,
    rowNo: rowNo,
    excerpt: excerpt,
    quantity: quantity,
    unitPrice: unitPrice,
    discountRatio: discount,
    taxRatio: tax,
  ));
  final index = doc.lines.length - 1;

  for (final o in <({String col, String field})>[
    (col: colTheirNet, field: fieldNet),
    (col: colTheirTax, field: fieldTax),
    (col: colTheirGross, field: fieldGross),
  ]) {
    final raw = get(o.col);
    if (raw.isEmpty) continue;
    try {
      doc.observations.add(Observation(
        lineIndex: index,
        field: o.field,
        value: parseMicros(raw),
        rowNo: rowNo,
        excerpt: excerpt,
        label: _lineLabel(number),
      ));
    } on MicrosFormatException catch (e) {
      findings.add(_numberFinding(
          e, rowNo, doc.ref, _lineLabel(number), o.col, raw, excerpt));
    }
  }
  return findings;
}

List<RawFinding> _readTotalRow(
  Document doc,
  String Function(String) get,
  int rowNo,
  String excerpt,
  Map<String, int> seenTotal,
  Set<String> emptyTotal,
) {
  final findings = <RawFinding>[];

  final first = seenTotal[doc.ref];
  if (first != null) {
    findings.add(RawFinding(
      code: ruleTotalRepeated,
      row: rowNo,
      doc: doc.ref,
      line: totalLineLabel,
      excerpt: excerpt,
      detail: '${doc.ref} already had a total row on row $first, and two of '
          'them cannot both be what the document says',
    ));
    return findings;
  }
  for (final col in <String>[colQty, colUnitPrice, colDiscount, colTax]) {
    if (get(col).isNotEmpty) {
      findings.add(RawFinding(
        code: ruleTotalHasInputs,
        row: rowNo,
        doc: doc.ref,
        line: totalLineLabel,
        field: col,
        excerpt: excerpt,
        detail: 'a total row carries the figures the counterparty stated, not '
            'the ones the arithmetic starts from, and the $col column is '
            'filled in',
      ));
      return findings;
    }
  }

  seenTotal[doc.ref] = rowNo;
  doc.totalRowNo = rowNo;
  doc.totalExcerpt = excerpt;

  var stated = 0;
  for (final o in <({String col, String field})>[
    (col: colTheirNet, field: fieldNet),
    (col: colTheirTax, field: fieldTax),
    (col: colTheirGross, field: fieldGross),
  ]) {
    final raw = get(o.col);
    if (raw.isEmpty) continue;
    try {
      final v = parseMicros(raw);
      stated++;
      doc.observations.add(Observation(
        lineIndex: -1,
        field: o.field,
        value: v,
        rowNo: rowNo,
        excerpt: excerpt,
        label: totalLineLabel,
      ));
    } on MicrosFormatException catch (e) {
      findings.add(_numberFinding(
          e, rowNo, doc.ref, totalLineLabel, o.col, raw, excerpt));
    }
  }
  if (stated == 0) {
    findings.add(RawFinding(
      code: ruleNoFigures,
      row: rowNo,
      doc: doc.ref,
      line: totalLineLabel,
      excerpt: excerpt,
      detail: 'this total row states no figure at all, so it says nothing a '
          'candidate policy could be tested against',
    ));
    emptyTotal.add(doc.ref);
  }
  return findings;
}

RawFinding _numberFinding(MicrosFormatException e, int rowNo, String doc,
    String line, String col, String raw, String excerpt) {
  return RawFinding(
    code: e.tooManyPlaces ? ruleTooManyPlaces : ruleNotANumber,
    row: rowNo,
    doc: doc,
    line: line,
    field: col,
    excerpt: excerpt,
    detail: 'the $col column says "$raw": ${e.message}',
  );
}

String _lineLabel(int n) => 'line $n';

Map<String, int>? _readHeader(List<String> fields, int rowNo, String row,
    int excerptChars, List<RawFinding> findings) {
  final excerpt = excerptOf(row, excerptChars);
  final known = requiredColumns.toSet();
  final at = <String, int>{};

  for (var i = 0; i < fields.length; i++) {
    final name = fields[i].trim().toLowerCase();
    if (!known.contains(name)) {
      findings.add(RawFinding(
        code: ruleColumnUnknown,
        row: rowNo,
        field: name,
        excerpt: excerpt,
        detail: 'the header names a column "$name", and this app reads '
            '$headerLine',
      ));
      continue;
    }
    final first = at[name];
    if (first != null) {
      findings.add(RawFinding(
        code: ruleColumnRepeated,
        row: rowNo,
        field: name,
        excerpt: excerpt,
        detail: 'the header names "$name" twice, at column ${first + 1} and '
            'column ${i + 1}, and nothing says which one a value belongs to',
      ));
      continue;
    }
    at[name] = i;
  }

  final missing = requiredColumns.where((c) => !at.containsKey(c)).toList()
    ..sort();
  if (missing.isNotEmpty) {
    findings.add(RawFinding(
      code: ruleColumnMissing,
      row: rowNo,
      excerpt: excerpt,
      detail: 'the header has no ${missing.join(', no ')} column; this app '
          'reads $headerLine',
    ));
    return null;
  }
  return at;
}

/// Splits on any of the three line endings a file arrives with, and keeps the
/// physical row numbers an editor would show.
List<String> splitRows(String src) {
  var s = src.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
  if (s.endsWith('\n')) s = s.substring(0, s.length - 1);
  if (s.isEmpty) return <String>[];
  return s.split('\n');
}

bool _skippable(String row) {
  final t = row.trim();
  return t.isEmpty || t.startsWith('#');
}

/// Truncates a row for display, counting characters rather than bytes so a
/// multi-byte character is never cut in half.
String excerptOf(String text, int limit) {
  var l = limit;
  if (l <= 0) l = 160;
  var s = text.replaceFirst(RegExp(r'[ \t]+$'), '');
  final runes = s.runes.toList();
  if (runes.length <= l) return s;
  return '${String.fromCharCodes(runes.take(l))}…';
}

/// Splits one row into fields, handling double-quoted fields with a doubled
/// quote inside them, and reports whether a quote was left open.
({List<String> fields, bool unterminated}) splitCsvLine(String row) {
  final fields = <String>[];
  final buffer = StringBuffer();
  var inQuotes = false;

  for (var i = 0; i < row.length; i++) {
    final c = row[i];
    if (inQuotes && c == '"') {
      if (i + 1 < row.length && row[i + 1] == '"') {
        buffer.write('"');
        i++;
        continue;
      }
      inQuotes = false;
    } else if (inQuotes) {
      buffer.write(c);
    } else if (c == '"' && buffer.toString().trim().isEmpty) {
      buffer.clear();
      inQuotes = true;
    } else if (c == ',') {
      fields.add(buffer.toString());
      buffer.clear();
    } else {
      buffer.write(c);
    }
  }
  fields.add(buffer.toString());
  return (fields: fields, unterminated: inQuotes);
}
