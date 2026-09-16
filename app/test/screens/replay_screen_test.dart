import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/screens/replay_screen.dart';

import '../support/harness.dart';

void main() {
  testWidgets('it shows the header the file has to carry', (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(harness(ReplayScreen(
      client: DemoApiClient(),
      catalogueRevision: 0,
      onRunSaved: () {},
    )));
    await tester.pumpAndSettle();

    expect(
      find.text('doc,line,qty,unit_price,discount,tax,'
          'their_net,their_tax,their_gross'),
      findsOneWidget,
    );
  });

  testWidgets('a replay shows what is settled, what is open, and a witness',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 8000));
    await tester.pumpWidget(harness(ReplayScreen(
      client: DemoApiClient(),
      catalogueRevision: 0,
      onRunSaved: () {},
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Use an example'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();

    // The verdict, with every dimension named.
    expect(find.text('What your figures settle'), findsOneWidget);
    expect(find.text('rounding mode'), findsWidgets);
    expect(find.text('rounding quantum'), findsWidgets);
    expect(find.text('quantisation stage'), findsWidgets);
    expect(find.text('operand order'), findsWidgets);
    expect(find.text('residual allocation'), findsWidgets);

    // Something settled, something still open, and a document that would
    // settle it.
    expect(find.text('settled'), findsWidgets);
    expect(find.textContaining('still standing'), findsWidgets);
    expect(find.textContaining('One document would settle'), findsWidgets);

    // And the honest counter: this file did not settle everything.
    expect(find.textContaining('still open or unread'), findsOneWidget);
  });

  testWidgets('every finding on screen says what it leaves open',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 8000));
    await tester.pumpWidget(harness(ReplayScreen(
      client: DemoApiClient(),
      catalogueRevision: 0,
      onRunSaved: () {},
    )));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use an example'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();

    expect(find.textContaining('Leaves open:'), findsWidgets);
  });

  testWidgets('a report is cleared when the space it was produced under changes',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 8000));
    final client = DemoApiClient();

    Widget build(int revision) => harness(ReplayScreen(
          client: client,
          catalogueRevision: revision,
          onRunSaved: () {},
        ));

    await tester.pumpWidget(build(0));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use an example'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();
    expect(find.text('What your figures settle'), findsOneWidget);

    await tester.pumpWidget(build(1));
    await tester.pumpAndSettle();
    expect(find.text('What your figures settle'), findsNothing,
        reason: 'a verdict shown beside a search space it was not produced '
            'under is a number nobody can check');
    expect(find.textContaining('changed, so this report was cleared'),
        findsOneWidget);
  });

  testWidgets('a file with nothing in it is refused with the field named',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(harness(ReplayScreen(
      client: DemoApiClient(),
      catalogueRevision: 0,
      onRunSaved: () {},
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();
    expect(find.textContaining('no file content to replay'), findsWidgets);
  });

  testWidgets('a run cannot be kept under a reference reserved for the samples',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 8000));
    await tester.pumpWidget(harness(ReplayScreen(
      client: DemoApiClient(),
      catalogueRevision: 0,
      onRunSaved: () {},
    )));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use an example'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'Your reference'), 'DEMO-9999');
    await tester.enterText(find.widgetWithText(TextField, 'A title'), 'mine');
    await tester.tap(find.text('Keep it'));
    await tester.pumpAndSettle();

    expect(find.textContaining('reserved for the sample runs'), findsWidgets);
  });
}
