import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/data/demo_seed.dart';
import 'package:roundwise_app/domain/models.dart';

/// The demonstration carries the catalogue, the rule book and the sample files
/// in Dart, because a browser has no Go service behind it. Copied values drift.
/// This test reads db/seed/*.sql and asserts the Dart side carries exactly what
/// the seed carries, so a definition corrected in one place and not the other
/// fails here rather than shipping a demonstration that answers differently from
/// the product.
void main() {
  final referenceFile = File('../db/seed/reference.sql');
  final demoFile = File('../db/seed/demo.sql');

  test('the seeds are where the contract says they are', () {
    expect(referenceFile.existsSync(), isTrue,
        reason: 'expected ${referenceFile.absolute.path} to exist');
    expect(demoFile.existsSync(), isTrue,
        reason: 'expected ${demoFile.absolute.path} to exist');
  });

  test('every seeded catalogue value reaches the demonstration unchanged',
      () async {
    final sql = referenceFile.readAsStringSync();
    final seeded = _rowsFor(sql, 'policy_dimension_value');
    expect(seeded, isNotEmpty,
        reason: 'no policy_dimension_value rows found in the seed');

    final values = <String, CatalogueValue>{
      for (final v in await DemoApiClient().listCatalogue(includeRetired: true))
        '${v.dimension}/${v.code}': v,
    };
    expect(values.length, seeded.length,
        reason: 'the demonstration carries a different number of catalogue '
            'values than the seed does');

    for (final row in seeded) {
      // profile_id, dimension, code, label, ordinal, definition, source
      final key = '${row[1]}/${row[2]}';
      final value = values[key];
      expect(value, isNotNull, reason: 'the demonstration has no $key');
      expect(value!.label, row[3]);
      expect(value.ordinal, int.parse(row[4]));
      expect(value.definition, row[5]);
      expect(row[6], 'seed',
          reason: 'a reference row must be inserted as seed provenance');
      expect(value.source, 'seed',
          reason: 'an untouched seeded value must read as a shipped default');
      expect(value.active, isTrue,
          reason: 'a value that ships retired would narrow the space on a '
              'fresh install with nobody having asked');
    }
  });

  test('every seeded rule reaches the demonstration unchanged', () async {
    final sql = referenceFile.readAsStringSync();
    final seeded = _rowsFor(sql, 'replay_rule');
    expect(seeded, isNotEmpty);

    final rules = <String, Rule>{
      for (final r in await DemoApiClient().listRules(includeRetired: true))
        r.code: r,
    };
    expect(rules.length, seeded.length);

    for (final row in seeded) {
      // profile_id, code, title, tier, explanation, leaves_open, source
      final code = row[1];
      final rule = rules[code];
      expect(rule, isNotNull, reason: 'the demonstration has no rule $code');
      expect(rule!.title, row[2]);
      expect(rule.tier.value, int.parse(row[3]));
      expect(rule.tier.known, isTrue,
          reason: '$code ships at a tier off the four-way scale');
      expect(rule.explanation, row[4]);
      expect(rule.leavesOpen, row[5],
          reason: 'the sentence saying what $code does not settle is the one '
              'thing this app most needs to keep in front of a reader');
      expect(row[6], 'seed');
      expect(rule.source, Source.seed);
    }
  });

  test('every seeded setting reaches the demonstration unchanged', () async {
    final sql = referenceFile.readAsStringSync();
    final seeded = _rowsFor(sql, 'replay_setting');
    expect(seeded, isNotEmpty);

    final settings = <String, Setting>{
      for (final s in await DemoApiClient().listSettings()) s.key: s,
    };
    expect(settings.length, seeded.length);

    for (final row in seeded) {
      // profile_id, setting_key, label, unit, value_int, source
      final key = row[1];
      final setting = settings[key];
      expect(setting, isNotNull, reason: 'the demonstration has no setting $key');
      expect(setting!.label, row[2]);
      expect(setting.unit, row[3]);
      expect(setting.valueInt, int.parse(row[4]));
      expect(row[5], 'seed');
      expect(setting.source, Source.seed);
    }
  });

  test('every sample file reaches the demonstration byte for byte', () {
    final sql = demoFile.readAsStringSync();
    final seeded = _rowsFor(sql, 'replay_run');
    expect(seeded.length, demoRuns.length,
        reason: 'the demonstration carries a different number of sample runs '
            'than the demo seed does');

    final byReference = <String, DemoRun>{
      for (final r in demoRuns) r.reference: r,
    };
    for (final row in seeded) {
      // profile_id, reference, title, filename, run_date, source_text, ...
      final reference = row[1];
      final run = byReference[reference];
      expect(run, isNotNull,
          reason: 'the demonstration has no sample run $reference');
      expect(run!.title, row[2]);
      expect(run.filename, row[3]);
      expect(run.runDate, row[4]);
      // The SQL writes the file as its rows joined with char(13) || char(10),
      // so the text read back here is the rows with the joins between them.
      expect(_joinedText(row[5]), run.source,
          reason: 'the sample file $reference differs between the seed and the '
              'demonstration');
    }
  });

  test('every sample run is marked as a sample, in the data', () {
    for (final r in demoRuns) {
      expect(r.reference.toUpperCase().startsWith(sampleReferencePrefix), isTrue,
          reason: '${r.reference} does not carry the marker the SAMPLE banner '
              'keys off');
      expect(r.source, contains('SAMPLE-'),
          reason: 'the documents inside ${r.reference} should be as obviously '
              'made up as the run is');
    }
  });

  test('every statement in the reference seed is a guarded upsert', () {
    // Not "every INSERT": every STATEMENT. Filtering the file down to the
    // statements this test knows how to read means a blanket
    // `UPDATE replay_rule SET tier = 4;` appended to the seed is never seen at
    // all -- and that statement resets somebody's own grading on every start
    // while this test stays green.
    final statements = _statements(referenceFile.readAsStringSync());
    expect(statements, isNotEmpty);

    for (final statement in statements) {
      expect(statement.toUpperCase().startsWith('INSERT INTO'), isTrue,
          reason: 'the reference seed may only contain guarded upserts, and '
              'this is not one: '
              '${statement.substring(0, statement.length.clamp(0, 90))}');
    }

    for (final statement in statements) {
      final table = RegExp(r'INSERT\s+INTO\s+(\w+)').firstMatch(statement)![1]!;
      expect(statement, contains('ON CONFLICT'),
          reason: 'an insert into $table with no ON CONFLICT clause would fail '
              'on the second start');
      expect(statement, contains('DO UPDATE'),
          reason: 'DO NOTHING would freeze every install on the first shipped '
              'definition');
      expect(statement, contains("WHERE $table.source = 'seed'"),
          reason: "without the guard on the target table's own source, "
              're-applying the seed would overwrite a decision somebody made');
      // Only the SET list, not the guard that follows it: the guard is required
      // to name source and would otherwise be read as an assignment.
      final setList = statement.substring(
        statement.indexOf('DO UPDATE'),
        statement.lastIndexOf('WHERE'),
      );
      expect(RegExp(r'\bsource\s*=').hasMatch(setList), isFalse,
          reason: 'the DO UPDATE SET list must never assign source');
      expect(RegExp(r'\bactive\s*=').hasMatch(setList), isFalse,
          reason: 'the DO UPDATE SET list must never assign active, or the seed '
              'would switch a rounding mode back on that somebody switched off');
    }
  });
}

/// The text of a `'a' || char(13) || char(10) || 'b' || ...` expression, with
/// the joins already turned back into the two characters they are by the
/// splitter.
String _joinedText(String raw) => raw;

/// The file's statements, split on the semicolons that are not inside a string.
///
/// A naive split on every `;` cuts one of the rule book's own sentences in half
/// -- "not thereby likely; they are simply untested" -- and the fragment after
/// the cut does not start with INSERT, so the check below would fail for a
/// reason that has nothing to do with what it is checking.
List<String> _statements(String raw) {
  final sql = _withoutComments(raw);
  final out = <String>[];
  final buffer = StringBuffer();
  var inString = false;
  for (var i = 0; i < sql.length; i++) {
    final c = sql[i];
    if (inString) {
      buffer.write(c);
      if (c == "'") {
        if (i + 1 < sql.length && sql[i + 1] == "'") {
          buffer.write("'");
          i++;
          continue;
        }
        inString = false;
      }
      continue;
    }
    if (c == "'") {
      inString = true;
      buffer.write(c);
    } else if (c == ';') {
      final statement = buffer.toString().trim();
      if (statement.isNotEmpty) out.add(statement);
      buffer.clear();
    } else {
      buffer.write(c);
    }
  }
  final last = buffer.toString().trim();
  if (last.isNotEmpty) out.add(last);
  return out;
}

/// [sql] with every `--` comment removed, honouring single-quoted strings.
///
/// The seed's header comment spells the required statement shape out in SQL,
/// semicolon and all, so splitting the raw file on `;` produces fragments that
/// are pure comment.
String _withoutComments(String sql) {
  final out = StringBuffer();
  var inString = false;
  for (var i = 0; i < sql.length; i++) {
    final c = sql[i];
    if (inString) {
      out.write(c);
      if (c == "'") {
        inString = false;
      }
      continue;
    }
    if (c == "'") {
      inString = true;
      out.write(c);
    } else if (c == '-' && i + 1 < sql.length && sql[i + 1] == '-') {
      final nl = sql.indexOf('\n', i);
      if (nl < 0) break;
      i = nl - 1;
    } else {
      out.write(c);
    }
  }
  return out.toString();
}

/// Every VALUES tuple inserted into [table], as a list of raw column values with
/// the quotes stripped and `''` read back as one apostrophe.
List<List<String>> _rowsFor(String sql, String table) {
  final rows = <List<String>>[];
  final insert = RegExp('INSERT\\s+INTO\\s+$table\\s*\\(');
  for (final match in insert.allMatches(sql)) {
    final valuesIndex = sql.indexOf('VALUES', match.end);
    if (valuesIndex < 0) continue;
    final open = sql.indexOf('(', valuesIndex);
    if (open < 0) continue;
    rows.add(_splitTuple(_readBalanced(sql, open)));
  }
  return rows;
}

/// The text between the parenthesis at [open] and its match, honouring SQL
/// single-quoted strings and the doubled quote that escapes one.
String _readBalanced(String sql, int open) {
  var depth = 0;
  var inString = false;
  for (var i = open; i < sql.length; i++) {
    final c = sql[i];
    if (inString) {
      if (c == "'") {
        if (i + 1 < sql.length && sql[i + 1] == "'") {
          i++;
          continue;
        }
        inString = false;
      }
      continue;
    }
    if (c == "'") {
      inString = true;
    } else if (c == '(') {
      depth++;
    } else if (c == ')') {
      depth--;
      if (depth == 0) return sql.substring(open + 1, i);
    }
  }
  return '';
}

/// Splits one VALUES tuple on its top-level commas and strips the quotes.
///
/// It has to honour `''`, because half the sentences in this app's rule book
/// carry an apostrophe and a splitter that reads `''` as "string ends, string
/// begins" loses it -- and then this test compares a sentence against a subtly
/// different one and fails for a reason nobody can see.
///
/// It also joins a `'a' || char(13) || char(10) || 'b'` expression back into the
/// text it stands for, because that is how the demo seed writes a file whose
/// line endings have to survive an editor.
List<String> _splitTuple(String tuple) {
  final out = <String>[];
  final buffer = StringBuffer();
  var inString = false;
  var depth = 0;
  for (var i = 0; i < tuple.length; i++) {
    final c = tuple[i];
    if (inString) {
      if (c == "'") {
        if (i + 1 < tuple.length && tuple[i + 1] == "'") {
          buffer.write("'");
          i++;
          continue;
        }
        inString = false;
      } else {
        buffer.write(c);
      }
      continue;
    }
    if (c == "'") {
      inString = true;
    } else if (c == '(') {
      depth++;
      buffer.write(c);
    } else if (c == ')') {
      depth--;
      buffer.write(c);
    } else if (c == ',' && depth == 0) {
      out.add(_collapseConcat(buffer.toString()));
      buffer.clear();
    } else {
      buffer.write(c);
    }
  }
  out.add(_collapseConcat(buffer.toString()));
  return out;
}

/// Turns the leftovers of a `|| char(13) || char(10) ||` concatenation, which
/// the splitter above leaves outside the quotes, into the characters they mean.
String _collapseConcat(String raw) {
  // A sentinel first, because the replacement itself contains a newline and the
  // step that removes the SQL file's own line breaks would otherwise remove it
  // again -- which is how a file's line endings quietly disappear between the
  // seed and the thing that is supposed to match it.
  const sentinel = '\u0000';
  var s = raw;
  s = s.replaceAll(
      RegExp(r'\s*\|\|\s*char\(13\)\s*\|\|\s*char\(10\)\s*\|\|\s*'), sentinel);
  s = s.replaceAll(
      RegExp(r'\s*\|\|\s*char\(13\)\s*\|\|\s*char\(10\)\s*'), sentinel);
  s = s.replaceAll(RegExp(r'[ \t]*\r?\n[ \t]*'), '');
  return s.trim().replaceAll(sentinel, '\r\n');
}
