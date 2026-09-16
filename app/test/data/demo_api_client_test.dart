import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/api_client.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/data/demo_seed.dart';
import 'package:roundwise_app/domain/codes.dart';
import 'package:roundwise_app/domain/models.dart';

/// The in-browser implementation is the product with no service behind it, so
/// the things the product refuses it has to refuse too. A demonstration that
/// accepted what the real thing rejects would be a false claim about what the
/// app does.
void main() {
  test('it ships the whole catalogue in use', () async {
    final client = DemoApiClient();
    final values = await client.listCatalogue(includeRetired: true);
    expect(values.length, 24);
    expect(values.every((v) => v.active), isTrue);
    expect(values.every((v) => v.isDefault), isTrue);

    final catalogue = Catalogue(values);
    expect(catalogue.tupleCount, 1600);
    expect(catalogue.behaviourCount, 520,
        reason: 'the demonstration must describe the same space the product '
            'does, or its verdicts mean something else');
  });

  test('it ships every rule the replay can produce', () async {
    final rules = await DemoApiClient().listRules(includeRetired: true);
    final codes = rules.map((r) => r.code).toSet();
    for (final code in allRuleCodes) {
      expect(codes, contains(code),
          reason: 'the demonstration can produce $code and has no rule for it');
    }
    expect(codes.length, allRuleCodes.length);
    for (final r in rules) {
      expect(r.leavesOpen, isNotEmpty,
          reason: '${r.code} does not say what it leaves open');
      expect(r.tier.known, isTrue, reason: '${r.code} is off the scale');
    }
  });

  test('the three samples are the three shapes this app has to report', () async {
    final client = DemoApiClient();
    final runs = await client.listRuns();
    expect(runs.length, demoRuns.length);
    expect(runs.every((r) => r.isSample), isTrue,
        reason: 'a made-up run that does not carry the marker is a made-up run '
            'shown as somebody’s own');

    final byReference = <String, Run>{for (final r in runs) r.reference: r};
    final narrowing = await client.getRun(byReference['DEMO-0001']!.id);
    final narrowingReport =
        await client.replay(filename: 'x.csv', source: narrowing.sourceText);
    expect(narrowingReport.verdict.named, isTrue);
    expect(narrowingReport.verdict.survivorCount, greaterThan(0));

    final thin = await client.getRun(byReference['DEMO-0002']!.id);
    final thinReport =
        await client.replay(filename: 'x.csv', source: thin.sourceText);
    expect(thinReport.verdict.named, isFalse,
        reason: 'the thin sample is there to show a report refusing to name a '
            'policy');

    final outside = await client.getRun(byReference['DEMO-0003']!.id);
    final outsideReport =
        await client.replay(filename: 'x.csv', source: outside.sourceText);
    expect(outsideReport.verdict.bestFit, isNotNull);
    expect(outsideReport.verdict.bestFit!.stepOutsideCatalogue, isTrue);
    expect(outsideReport.verdict.bestFit!.stepGcd, '0.05');
  });

  test('a saved run keeps the findings it was produced with', () async {
    final client = DemoApiClient();
    final runs = await client.listRuns();
    final opened = await client.getRun(runs.first.id);
    expect(opened.findings, isNotEmpty);
    expect(opened.findingCount, opened.findings.length);
    expect(opened.sourceText, isNotEmpty);
  });

  test('retiring a catalogue value narrows the next run and says so', () async {
    final client = DemoApiClient();
    final before = await client.replay(
        filename: 'settlement.csv', source: _settlementFile);
    expect(before.verdict.narrowed, isFalse);
    expect(before.verdict.behaviours, 520);

    final retired =
        await client.setCatalogueActive(dimStage, 'at_total', active: false);
    expect(retired.active, isFalse);
    expect(retired.isDefault, isFalse,
        reason: 'retiring a value is somebody’s decision and the row has '
            'to say so');

    final after = await client.replay(
        filename: 'settlement.csv', source: _settlementFile);
    expect(after.verdict.narrowed, isTrue);
    expect(after.verdict.behaviours, lessThan(520));
    expect(after.findings.map((f) => f.ruleCode), contains(ruleSpaceNarrowed));
  });

  test('a retired rule stops its findings on the very next run', () async {
    final client = DemoApiClient();
    final before = await client.replay(
        filename: 'settlement.csv', source: _settlementFile);
    expect(before.findings.map((f) => f.ruleCode), contains(ruleRefuted));

    await client.setRuleActive(ruleRefuted, active: false);

    final after = await client.replay(
        filename: 'settlement.csv', source: _settlementFile);
    expect(after.findings.map((f) => f.ruleCode), isNot(contains(ruleRefuted)));
    expect(after.findings.length, lessThan(before.findings.length));
  });

  test('a write flips provenance and the reference seed never takes it back',
      () async {
    final client = DemoApiClient();
    final updated = await client.updateRule(
      ruleUndetermined,
      const RuleUpdate(
        title: 'my wording',
        tier: Tier.open,
        explanation: 'mine',
        leavesOpen: 'what is still open',
      ),
    );
    expect(updated.title, 'my wording');
    expect(updated.source, Source.user);
    expect(updated.isDefault, isFalse);

    final again = await client.listRules(includeRetired: true);
    final read = again.firstWhere((r) => r.code == ruleUndetermined);
    expect(read.title, 'my wording');
    expect(read.source, Source.user);
  });

  test('it refuses a rule edit that says nothing about what is left open',
      () async {
    final client = DemoApiClient();
    await expectLater(
      client.updateRule(
        ruleUndetermined,
        const RuleUpdate(
          title: 't',
          tier: Tier.open,
          explanation: 'e',
          leavesOpen: '',
        ),
      ),
      throwsA(isA<ApiException>()),
    );
  });

  test('it refuses a setting outside the range the app can honour', () async {
    final client = DemoApiClient();
    await expectLater(
      client.updateSetting(settingMaxBytes, maxSourceChars + 1),
      throwsA(isA<ApiException>()),
    );
    await expectLater(
      client.updateSetting(settingMinObservations, 0),
      throwsA(isA<ApiException>()),
    );
    final ok = await client.updateSetting(settingMinObservations, 12);
    expect(ok.valueInt, 12);
    expect(ok.source, Source.user);
  });

  test('a real run cannot wear the sample badge', () async {
    final client = DemoApiClient();
    await expectLater(
      client.createRun(RunDraft(
        reference: '${sampleReferencePrefix}9999',
        title: 'mine',
        filename: 'f.csv',
        runDate: '2026-02-09',
        source: _settlementFile,
      )),
      throwsA(isA<ApiException>()),
    );
  });

  test('a kept run comes back with what it was produced with', () async {
    final client = DemoApiClient();
    final saved = await client.createRun(RunDraft(
      reference: 'JAN-SETTLEMENT',
      title: 'January settlement',
      filename: 'settlement.csv',
      runDate: '2026-02-09',
      source: _settlementFile,
    ));
    expect(saved.isSample, isFalse);
    expect(saved.findings, isNotEmpty);

    final read = await client.getRun(saved.id);
    expect(read.reference, 'JAN-SETTLEMENT');
    expect(read.sourceText, _settlementFile);

    // The same reference twice is refused.
    await expectLater(
      client.createRun(RunDraft(
        reference: 'JAN-SETTLEMENT',
        title: 'again',
        filename: 'settlement.csv',
        runDate: '2026-02-09',
        source: _settlementFile,
      )),
      throwsA(isA<ApiException>()),
    );
  });

  test('a file with nothing in it is refused rather than replayed', () async {
    await expectLater(
      DemoApiClient().replay(filename: 'x.csv', source: ''),
      throwsA(isA<ApiException>()),
    );
  });
}

const String _settlementFile =
    'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n'
    'SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80\n'
    'SETTLE-1,2,7,4.255,0.05,0.0825,28.30,2.33,30.63\n'
    'SETTLE-1,total,,,,,80.77,6.66,87.43\n'
    'SETTLE-2,1,2,12.345,0.05,0.19,23.46,4.46,27.92\n'
    'SETTLE-2,2,5,0.335,0.125,0.19,1.47,0.28,1.75\n'
    'SETTLE-2,total,,,,,24.93,4.74,29.67\n';
