import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:roundwise_app/data/demo_api_client.dart';
import 'package:roundwise_app/main.dart';
import 'package:roundwise_app/screens/policy_space_screen.dart';
import 'package:roundwise_app/screens/replay_screen.dart';
import 'package:roundwise_app/screens/rule_book_screen.dart';
import 'package:roundwise_app/screens/runs_screen.dart';

/// The app itself: four screens, and nothing else.
void main() {
  testWidgets('it opens on the replay screen', (tester) async {
    tester.view.physicalSize = const Size(1200, 4000);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(RoundwiseApp(client: DemoApiClient()));
    await tester.pumpAndSettle();
    expect(find.byType(ReplayScreen), findsOneWidget);
  });

  testWidgets('the four screens are reachable and there are only four',
      (tester) async {
    tester.view.physicalSize = const Size(1200, 8000);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(RoundwiseApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    final bar = tester.widget<NavigationBar>(find.byType(NavigationBar));
    expect(bar.destinations.length, 4,
        reason: 'four screens, each with one purpose, and no nav-drawer sprawl');

    await tester.tap(find.text('Policy space'));
    await tester.pumpAndSettle();
    expect(find.byType(PolicySpaceScreen), findsOneWidget);

    await tester.tap(find.text('Rule book'));
    await tester.pumpAndSettle();
    expect(find.byType(RuleBookScreen), findsOneWidget);

    await tester.tap(find.text('Saved runs'));
    await tester.pumpAndSettle();
    expect(find.byType(RunsScreen), findsOneWidget);

    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();
    expect(find.byType(ReplayScreen), findsOneWidget);
  });

  testWidgets('half a pasted file survives a trip to another screen',
      (tester) async {
    tester.view.physicalSize = const Size(1200, 8000);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(RoundwiseApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'The rows'), 'doc,line\nX-1,1');
    await tester.pumpAndSettle();

    await tester.tap(find.text('Saved runs'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Replay'));
    await tester.pumpAndSettle();

    expect(find.text('doc,line\nX-1,1'), findsOneWidget,
        reason: 'the four screens are kept alive side by side so switching '
            'away from a half-pasted file does not throw it away');
  });

  testWidgets('the demonstration build is the one the page ships', (tester) async {
    // A guard on the switch itself: the published page is compiled with
    // --dart-define=DEMO=true and a build that lost the flag would try to reach
    // a Go service that is not there.
    expect(isDemoBuild, isFalse,
        reason: 'the test run has no DEMO define, so the switch must default '
            'to the real client');
  });
}
