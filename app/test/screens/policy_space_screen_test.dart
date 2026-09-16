import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/screens/policy_space_screen.dart';
import 'package:roundwise_app/widgets/provenance_chip.dart';

import '../support/harness.dart';

void main() {
  testWidgets('it shows the space, the proof of what is inert, and every value',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 12000));
    await tester.pumpWidget(harness(PolicySpaceScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    expect(find.text('The policy space'), findsOneWidget);
    expect(find.textContaining('1600 tuples, 520 of them distinct arithmetic'),
        findsOneWidget);

    // Every dimension has a section, and every shipped value is on screen with
    // its provenance showing.
    expect(find.text('rounding modes'), findsOneWidget);
    expect(find.text('rounding quanta'), findsOneWidget);
    expect(find.text('quantisation stages'), findsOneWidget);
    expect(find.text('operand orders'), findsOneWidget);
    expect(find.text('residual allocations'), findsOneWidget);
    expect(find.text('8 of 8 in use'), findsOneWidget);
    expect(find.text(ProvenanceChip.defaultLabel), findsWidgets);
    expect(find.text(ProvenanceChip.ownLabel), findsNothing);

    // The inert dimensions are proved here, before any file is replayed.
    expect(find.textContaining('cannot change anything'), findsWidgets);
  });

  testWidgets('retiring a value marks the row as somebody’s decision',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 12000));
    var changed = 0;
    await tester.pumpWidget(harness(PolicySpaceScreen(
      client: DemoApiClient(),
      onChanged: () => changed++,
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.byType(Switch).first);
    await tester.pumpAndSettle();

    expect(changed, 1,
        reason: 'the replay screen has to hear about it, or a report would be '
            'left standing under a space that no longer exists');
    expect(find.text('7 of 8 in use'), findsOneWidget);
    expect(find.text(ProvenanceChip.ownLabel), findsWidgets);
  });

  testWidgets('every setting says it is an editable default with no source',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 12000));
    await tester.pumpWidget(harness(PolicySpaceScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    expect(find.text('Settings'), findsOneWidget);
    expect(find.text('Figures needed before a policy is named'), findsOneWidget);
    expect(find.text(ProvenanceChip.defaultExplanation), findsWidgets);
  });

  testWidgets('a setting outside what the app can honour is refused on the field',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 12000));
    await tester.pumpWidget(harness(PolicySpaceScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    final field = find.widgetWithText(TextField, 'bytes');
    await tester.enterText(field, '99999999');
    await tester.pumpAndSettle();
    await tester.tap(find.descendant(
      of: find.ancestor(of: field, matching: find.byType(Card)),
      matching: find.text('Save'),
    ));
    await tester.pumpAndSettle();

    expect(find.textContaining('does not read files larger than'), findsWidgets);
  });
}
