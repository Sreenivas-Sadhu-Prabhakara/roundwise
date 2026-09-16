import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/domain/codes.dart';
import 'package:roundwise_app/screens/rule_book_screen.dart';
import 'package:roundwise_app/widgets/provenance_chip.dart';

import '../support/harness.dart';

void main() {
  testWidgets('it shows every rule, its provenance, and what it leaves open',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    await tester.pumpWidget(harness(RuleBookScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    expect(find.text('The rule book'), findsOneWidget);
    expect(find.textContaining('${allRuleCodes.length} of '
        '${allRuleCodes.length} rules in use'), findsOneWidget);
    expect(find.text(ruleUndetermined), findsOneWidget);
    expect(find.text(ruleRefuted), findsOneWidget);
    expect(find.textContaining('Leaves open:'), findsWidgets);
    expect(find.text(ProvenanceChip.defaultLabel), findsWidgets);
  });

  testWidgets('the four-way scale is on the screen, in words', (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    await tester.pumpWidget(harness(RuleBookScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    expect(find.text('The four-way scale'), findsOneWidget);
    expect(find.text('1  nothing in the catalogue reproduces these figures'),
        findsOneWidget);
    expect(find.text('4  settled, and here is why'), findsOneWidget);
    expect(find.textContaining('runs from most serious to least'), findsOneWidget);
  });

  testWidgets('switching a rule off marks the row as somebody’s decision',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    var changed = 0;
    await tester.pumpWidget(harness(RuleBookScreen(
      client: DemoApiClient(),
      onChanged: () => changed++,
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.byType(Switch).first);
    await tester.pumpAndSettle();

    expect(changed, 1);
    expect(find.textContaining('${allRuleCodes.length - 1} of '
        '${allRuleCodes.length} rules in use'), findsOneWidget);
    expect(find.text(ProvenanceChip.ownLabel), findsWidgets);
  });

  testWidgets('re-grading a rule keeps the row and marks it as a decision',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    await tester.pumpWidget(harness(RuleBookScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.byType(DropdownButton<int>).first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('3 — the figures do not settle this').last);
    await tester.pumpAndSettle();

    expect(find.text(ProvenanceChip.ownLabel), findsWidgets);
  });
}
