import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:roundwise_app/data/api_client.dart';
import 'package:roundwise_app/data/http_api_client.dart';
import 'package:roundwise_app/domain/models.dart';

/// The HTTP client is the other half of the interface, and its job is to turn
/// what the service says into the shapes the screens work in. These tests hand
/// it the service's own envelopes rather than a real server, so a change to the
/// wire shape shows up here rather than as a blank screen.
void main() {
  test('it sends the profile on every request and reads the catalogue back',
      () async {
    late http.Request seen;
    final client = HttpApiClient(
      client: MockClient((request) async {
        seen = request;
        return http.Response(
          jsonEncode(<String, dynamic>{
            'values': <dynamic>[
              <String, dynamic>{
                'dimension': 'mode',
                'code': 'half_up',
                'label': 'Half up',
                'ordinal': 1,
                'definition': 'a tie goes away from zero',
                'active': true,
                'source': 'seed',
              },
            ],
          }),
          200,
          headers: <String, String>{'content-type': 'application/json'},
        );
      }),
    );

    final values = await client.listCatalogue();
    expect(seen.headers['X-Profile-Id'], '1');
    expect(seen.url.path, '/api/catalogue');
    expect(values, hasLength(1));
    expect(values.first.code, 'half_up');
    expect(values.first.isDefault, isTrue);
  });

  test('it asks for the retired rows when it is told to', () async {
    late Uri seen;
    final client = HttpApiClient(
      client: MockClient((request) async {
        seen = request.url;
        return http.Response('{"rules":[]}', 200,
            headers: <String, String>{'content-type': 'application/json'});
      }),
    );
    await client.listRules(includeRetired: true);
    expect(seen.queryParameters['includeRetired'], 'true');
  });

  test('it reads a whole report, verdict and all', () async {
    final client = HttpApiClient(
      client: MockClient((request) async => http.Response(
            jsonEncode(<String, dynamic>{
              'report': <String, dynamic>{
                'filename': 'settlement.csv',
                'rowCount': 7,
                'documentCount': 2,
                'observationCount': 18,
                'tierCounts': <dynamic>[
                  <String, dynamic>{'tier': 1, 'count': 0},
                  <String, dynamic>{'tier': 2, 'count': 0},
                  <String, dynamic>{'tier': 3, 'count': 2},
                  <String, dynamic>{'tier': 4, 'count': 18},
                ],
                'findings': <dynamic>[
                  <String, dynamic>{
                    'findingNo': 1,
                    'ruleCode': 'RW-RP-REFUTED',
                    'row': 2,
                    'doc': 'SETTLE-1',
                    'line': 'line 1',
                    'field': 'their_net',
                    'excerpt': 'SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
                    'detail': 'no candidate with rounding quantum = 0.1 survives',
                    'tier': 4,
                    'ruleTitle': 'A catalogue value was ruled out',
                    'explanation': 'why',
                    'leavesOpen': 'what it does not settle',
                  },
                ],
                'verdict': <String, dynamic>{
                  'tuples': 1600,
                  'behaviours': 520,
                  'observedBehaviours': 132,
                  'survivorCount': 8,
                  'eliminated': 512,
                  'named': true,
                  'spaceComplete': true,
                  'narrowed': false,
                  'spaceSummary': '8 rounding modes, 5 rounding quanta',
                  'survivors': <dynamic>[
                    <String, dynamic>{'oneLine': 'half_up / 0.01 / per_line / — / —'},
                  ],
                  'dimensions': <dynamic>[
                    <String, dynamic>{
                      'dimension': 'mode',
                      'values': <dynamic>['half_up', 'half_down'],
                      'inertFor': <dynamic>[],
                      'determined': false,
                      'witness': <String, dynamic>{
                        'rows': <dynamic>['doc,line', 'WITNESS,1'],
                        'ask': "line 1's their_net",
                        'aValue': 'half_up',
                        'bValue': 'half_down',
                        'aFigure': '0.01',
                        'bFigure': '0.00',
                      },
                    },
                  ],
                  'bestFit': null,
                },
              },
            }),
            200,
            headers: <String, String>{'content-type': 'application/json'},
          )),
    );

    final report = await client.replay(filename: 'settlement.csv', source: 'x');
    expect(report.observationCount, 18);
    expect(report.verdict.behaviours, 520);
    expect(report.verdict.survivors.first, 'half_up / 0.01 / per_line / — / —');
    expect(report.findings.first.where, 'SETTLE-1 line 1 their_net');
    expect(report.findings.first.rowDisplay, '2');
    expect(report.verdict.dimensionVerdicts.first.witness, isNotNull);
    expect(report.verdict.dimensionVerdicts.first.witness!.ask,
        "line 1's their_net");
    // Two settled findings, nothing open: the report is clean.
    expect(report.clean, isFalse,
        reason: 'the fixture carries two open findings');
  });

  test('a refusal comes back with the field the service named', () async {
    final client = HttpApiClient(
      client: MockClient((request) async => http.Response(
            '{"errors":{"reference":"a reference is needed"}}',
            400,
            headers: <String, String>{'content-type': 'application/json'},
          )),
    );
    try {
      await client.createRun(const RunDraft(
        reference: '',
        title: 't',
        filename: 'f.csv',
        runDate: '2026-02-09',
        source: 'x',
      ));
      fail('an empty reference was accepted');
    } on ApiException catch (e) {
      expect(e.statusCode, 400);
      expect(e.forField('reference'), 'a reference is needed');
      expect(e.isUnreachable, isFalse);
    }
  });

  test('a service that is not there is reported as unreachable, not as a refusal',
      () async {
    final client = HttpApiClient(
      client: MockClient((request) async {
        throw http.ClientException('connection refused');
      }),
    );
    try {
      await client.listRules();
      fail('a dead service was read from');
    } on ApiException catch (e) {
      expect(e.isUnreachable, isTrue,
          reason: 'a refused request and a service that is not running mean '
              'different things to the person looking at the screen');
      expect(e.toString(), contains('connection refused'));
    }
  });

  test('a failure with no envelope still produces a message', () async {
    final client = HttpApiClient(
      client: MockClient((request) async => http.Response('', 500,
          headers: <String, String>{'content-type': 'application/json'})),
    );
    try {
      await client.listSettings();
      fail('a 500 was read as a success');
    } on ApiException catch (e) {
      expect(e.statusCode, 500);
      expect(e.toString(), isNotEmpty);
    }
  });

  test('it unwraps the envelope every single-row endpoint uses', () async {
    final client = HttpApiClient(
      client: MockClient((request) async {
        if (request.url.path.endsWith('/active')) {
          return http.Response(
              '{"rule":{"code":"RW-RP-WITNESS","title":"t","tier":4,'
              '"explanation":"e","leavesOpen":"o","active":false,"source":"user"}}',
              200,
              headers: <String, String>{'content-type': 'application/json'});
        }
        return http.Response(
            '{"setting":{"key":"excerpt_chars","label":"l","unit":"characters",'
            '"valueInt":40,"source":"user"}}',
            200,
            headers: <String, String>{'content-type': 'application/json'});
      }),
    );
    final rule = await client.setRuleActive('RW-RP-WITNESS', active: false);
    expect(rule.code, 'RW-RP-WITNESS');
    expect(rule.active, isFalse);
    expect(rule.source, Source.user);

    final setting = await client.updateSetting('excerpt_chars', 40);
    expect(setting.valueInt, 40);
    expect(setting.isDefault, isFalse);
  });
}
