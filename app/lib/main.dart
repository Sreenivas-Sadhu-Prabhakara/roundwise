import 'package:flutter/material.dart';

import 'data/api_client.dart';
import 'data/demo_api_client.dart';
import 'data/http_api_client.dart';
import 'screens/policy_space_screen.dart';
import 'screens/replay_screen.dart';
import 'screens/rule_book_screen.dart';
import 'screens/runs_screen.dart';
import 'theme.dart';

/// Whether this build is the browser demonstration.
///
/// The published page is compiled with `--dart-define=DEMO=true` and runs
/// against [DemoApiClient]; every other build talks to the Go service. The
/// screens above this line are identical either way.
const bool isDemoBuild = bool.fromEnvironment('DEMO');

/// The client this build uses.
ApiClient defaultApiClient() => isDemoBuild ? DemoApiClient() : HttpApiClient();

void main() => runApp(RoundwiseApp(client: defaultApiClient()));

/// The app: a file to replay, the space it is replayed against, the rule book
/// that decides what a report may say, and the runs that were kept.
class RoundwiseApp extends StatelessWidget {
  const RoundwiseApp({required this.client, super.key});

  final ApiClient client;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'roundwise',
      debugShowCheckedModeBanner: false,
      theme: buildTheme(lightPalette),
      darkTheme: buildTheme(darkPalette),
      builder: (context, child) {
        final palette = Theme.of(context).brightness == Brightness.dark
            ? darkPalette
            : lightPalette;
        return AppTheme(
          palette: palette,
          child: child ?? const SizedBox.shrink(),
        );
      },
      home: HomePage(client: client),
    );
  }
}

/// The four screens, kept alive side by side so switching away from a
/// half-pasted file does not throw it away.
class HomePage extends StatefulWidget {
  const HomePage({required this.client, super.key});

  final ApiClient client;

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  int _tab = 0;

  /// Bumped whenever the catalogue, a rule or a setting is written. The replay
  /// screen watches it and clears any report on screen, so a verdict is never
  /// left standing beside a search space it was not produced under.
  int _catalogueRevision = 0;

  /// Bumped whenever a run is kept, so the list reloads.
  int _runsRevision = 0;

  @override
  Widget build(BuildContext context) {
    final screens = <Widget>[
      ReplayScreen(
        client: widget.client,
        catalogueRevision: _catalogueRevision,
        onRunSaved: () => setState(() => _runsRevision++),
      ),
      PolicySpaceScreen(
        client: widget.client,
        onChanged: () => setState(() => _catalogueRevision++),
      ),
      RuleBookScreen(
        client: widget.client,
        onChanged: () => setState(() => _catalogueRevision++),
      ),
      RunsScreen(client: widget.client, runsRevision: _runsRevision),
    ];

    return Scaffold(
      body: SafeArea(
        child: IndexedStack(index: _tab, children: screens),
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const <NavigationDestination>[
          NavigationDestination(
            icon: Icon(Icons.replay_outlined),
            selectedIcon: Icon(Icons.replay),
            label: 'Replay',
          ),
          NavigationDestination(
            icon: Icon(Icons.tune_outlined),
            selectedIcon: Icon(Icons.tune),
            label: 'Policy space',
          ),
          NavigationDestination(
            icon: Icon(Icons.menu_book_outlined),
            selectedIcon: Icon(Icons.menu_book),
            label: 'Rule book',
          ),
          NavigationDestination(
            icon: Icon(Icons.inventory_2_outlined),
            selectedIcon: Icon(Icons.inventory_2),
            label: 'Saved runs',
          ),
        ],
      ),
    );
  }
}
