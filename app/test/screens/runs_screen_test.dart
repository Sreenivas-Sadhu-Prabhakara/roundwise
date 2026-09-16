import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/domain/models.dart';
import 'package:roundwise_app/screens/runs_screen.dart';
import 'package:roundwise_app/widgets/provenance_chip.dart';

import '../support/harness.dart';

void main() {
  testWidgets('a made-up run is labelled as one, in the list and on the banner',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 6000));
    await tester.pumpWidget(harness(RunsScreen(
      client: DemoApiClient(),
      runsRevision: 0,
    )));
    await tester.pumpAndSettle();

    expect(find.text('Saved runs'), findsOneWidget);
    expect(find.text('DEMO-0001'), findsOneWidget);
    expect(find.text('SAMPLE'), findsWidgets);
    expect(find.text(SampleDataBanner.message), findsOneWidget);
  });

  testWidgets('opening a run shows the file and what it said on the day',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    await tester.pumpWidget(harness(RunsScreen(
      client: DemoApiClient(),
      runsRevision: 0,
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Open it').first);
    await tester.pumpAndSettle();

    expect(find.text('The file, as it was'), findsOneWidget);
    expect(find.text('What it said on the day'), findsOneWidget);
    expect(find.textContaining('Editing a rule changes what the next run says'),
        findsOneWidget);
    // The file is quoted back with its own header row.
    expect(
      find.text('doc,line,qty,unit_price,discount,tax,'
          'their_net,their_tax,their_gross'),
      findsOneWidget,
    );
    expect(find.textContaining('Leaves open:'), findsWidgets);
  });

  testWidgets('with nothing kept it says so rather than showing a blank',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(harness(RunsScreen(
      client: _EmptyClient(),
      runsRevision: 0,
    )));
    await tester.pumpAndSettle();

    expect(find.textContaining('Nothing kept yet'), findsOneWidget);
    expect(find.text(SampleDataBanner.message), findsNothing,
        reason: 'the banner is about sample rows, and there are none');
  });
}

/// A client with nothing in it, for the empty state.
class _EmptyClient extends DemoApiClient {
  @override
  Future<List<Run>> listRuns({int limit = 0}) async => <Run>[];
}
