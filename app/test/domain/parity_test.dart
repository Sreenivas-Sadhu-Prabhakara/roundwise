import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/reference_seed.dart';
import 'package:roundwise_app/domain/models.dart';
import 'package:roundwise_app/domain/replay.dart' as engine;

/// The parity gate.
///
/// The browser demonstration has no Go binary behind it, so the replay exists
/// twice: once in backend/domain and once in lib/domain, ported line for line.
/// test/fixtures/parity.json is what stops the two drifting apart. It is a list
/// of input files and the report each one produces, and BOTH implementations are
/// asserted against it -- this test on the Dart side,
/// backend/domain/parity_test.go on the Go side.
///
/// A change to the arithmetic that reaches only one of them turns one of the two
/// red.
void main() {
  final fixture = File('test/fixtures/parity.json');

  test('the parity golden is where it is supposed to be', () {
    expect(fixture.existsSync(), isTrue,
        reason: 'expected ${fixture.absolute.path} to exist');
  });

  final cases = (jsonDecode(fixture.readAsStringSync()) as List<dynamic>)
      .cast<Map<String, dynamic>>();

  test('the golden covers more than a handful of shapes', () {
    expect(cases.length, greaterThanOrEqualTo(5));
  });

  final catalogue = Catalogue(referenceCatalogue);
  final settings = ReplaySettings.from(referenceSettings);

  for (final c in cases) {
    final name = c['name'] as String;
    final source = c['source'] as String;
    final want = c['expected'] as Map<String, dynamic>;

    group(name, () {
      final got = engine.evaluate(
          source, 'parity.csv', referenceRules, catalogue, settings);

      test('reads the same file', () {
        expect(got.rowCount, want['rowCount'], reason: 'rowCount');
        expect(got.documentCount, want['documentCount'], reason: 'documentCount');
        expect(got.observationCount, want['observationCount'],
            reason: 'observationCount');
        expect(got.tooLarge, want['tooLarge'], reason: 'tooLarge');
      });

      test('reaches the same verdict', () {
        expect(got.verdict.tuples, want['tuples'], reason: 'tuples');
        expect(got.verdict.behaviours, want['behaviours'], reason: 'behaviours');
        expect(got.verdict.observedBehaviours, want['observedBehaviours'],
            reason: 'observedBehaviours');
        expect(got.verdict.survivorCount, want['survivorCount'],
            reason: 'survivorCount');
        expect(got.verdict.eliminated, want['eliminated'], reason: 'eliminated');
        expect(got.verdict.named, want['named'], reason: 'named');
        expect(got.verdict.marginalCombinations, want['marginalCombinations'],
            reason: 'marginalCombinations');
        expect(got.clean, want['clean'], reason: 'clean');
        expect(got.openOrWrong, want['openOrWrong'], reason: 'openOrWrong');
      });

      test('leaves the same candidates standing', () {
        expect(got.verdict.survivors,
            (want['survivors'] as List<dynamic>).cast<String>());
      });

      test('settles the same dimensions', () {
        final wantDims = (want['dimensions'] as List<dynamic>)
            .cast<Map<String, dynamic>>();
        expect(got.verdict.dimensionVerdicts.length, wantDims.length);
        for (var i = 0; i < wantDims.length; i++) {
          final g = got.verdict.dimensionVerdicts[i];
          final w = wantDims[i];
          expect(g.dimension, w['dimension'], reason: 'dimension $i');
          expect(g.values, (w['values'] as List<dynamic>).cast<String>(),
              reason: '${g.dimension} values');
          expect(g.inertFor, (w['inertFor'] as List<dynamic>).cast<String>(),
              reason: '${g.dimension} inertFor');
          expect(g.determined, w['determined'],
              reason: '${g.dimension} determined');
          final wantWitness = (w['witness'] as List<dynamic>).cast<String>();
          expect(g.witness?.rows ?? <String>[], wantWitness,
              reason: '${g.dimension} witness');
          if (g.witness != null) {
            expect(g.witness!.ask, w['witnessAsk'],
                reason: '${g.dimension} witness ask');
            expect(g.witness!.settles, w['witnessSettles'],
                reason: '${g.dimension} witness settles');
            expect(g.witness!.answerText, w['witnessAnswers'],
                reason: '${g.dimension} witness answer key');
          }
        }
      });

      test('finds the same nearest candidate', () {
        final w = want['bestFit'] as Map<String, dynamic>?;
        if (w == null) {
          expect(got.verdict.bestFit, isNull);
          return;
        }
        final g = got.verdict.bestFit;
        expect(g, isNotNull);
        expect(g!.policy, w['policy']);
        expect(g.matched, w['matched']);
        expect(g.totalError, w['totalError']);
        expect(g.residuals, (w['residuals'] as List<dynamic>).cast<String>());
        expect(g.stepGcd, w['stepGcd']);
        expect(g.stepOutsideCatalogue, w['stepOutsideCatalogue']);
      });

      test('reports the same findings, in the same order', () {
        final wantFindings = (want['findings'] as List<dynamic>)
            .cast<Map<String, dynamic>>();
        expect(got.findings.length, wantFindings.length,
            reason: 'the Dart replay produced '
                '${got.findings.map((f) => f.ruleCode).toList()}');
        for (var i = 0; i < wantFindings.length; i++) {
          final g = got.findings[i];
          final w = wantFindings[i];
          expect(g.findingNo, w['findingNo'], reason: 'finding ${i + 1} number');
          expect(g.ruleCode, w['ruleCode'], reason: 'finding ${i + 1} code');
          expect(g.row, w['row'], reason: 'finding ${i + 1} row');
          expect(g.doc, w['doc'], reason: 'finding ${i + 1} doc');
          expect(g.line, w['line'], reason: 'finding ${i + 1} line');
          expect(g.field, w['field'], reason: 'finding ${i + 1} field');
          expect(g.excerpt, w['excerpt'], reason: 'finding ${i + 1} excerpt');
          expect(g.detail, w['detail'], reason: 'finding ${i + 1} detail');
          expect(g.tier.value, w['tier'], reason: 'finding ${i + 1} tier');
        }
      });
    });
  }
}
