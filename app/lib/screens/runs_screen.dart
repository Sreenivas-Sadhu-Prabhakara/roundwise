import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/finding_card.dart';
import '../widgets/provenance_chip.dart';

/// The runs that were kept.
///
/// A saved run is a snapshot: it keeps the file it was made from and the words
/// the rules had on the day, so editing a rule changes what the next run says
/// and never what an old one said.
class RunsScreen extends StatefulWidget {
  const RunsScreen({
    required this.client,
    required this.runsRevision,
    super.key,
  });

  final ApiClient client;
  final int runsRevision;

  @override
  State<RunsScreen> createState() => _RunsScreenState();
}

class _RunsScreenState extends State<RunsScreen> {
  late Future<List<Run>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.client.listRuns();
  }

  @override
  void didUpdateWidget(covariant RunsScreen old) {
    super.didUpdateWidget(old);
    if (old.runsRevision != widget.runsRevision) {
      _reload();
    }
  }

  void _reload() {
    setState(() {
      _future = widget.client.listRuns();
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return FutureBuilder<List<Run>>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return ErrorPanel(
            message: 'The saved runs could not be read: ${snapshot.error}',
            onRetry: _reload,
          );
        }
        if (!snapshot.hasData) {
          return const Center(child: CircularProgressIndicator());
        }
        final runs = snapshot.data!;
        final anySample = runs.any((r) => r.isSample);

        return Column(
          children: <Widget>[
            if (anySample) const SampleDataBanner(),
            Expanded(
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: <Widget>[
                  Text('Saved runs',
                      style: Theme.of(context).textTheme.headlineSmall),
                  const SizedBox(height: 6),
                  if (runs.isEmpty)
                    Text(
                      'Nothing kept yet. Replay a file and keep the run to see '
                      'it here.',
                      style: TextStyle(color: palette.mutedText),
                    ),
                  for (final r in runs)
                    _RunCard(run: r, client: widget.client),
                ],
              ),
            ),
          ],
        );
      },
    );
  }
}

class _RunCard extends StatelessWidget {
  const _RunCard({required this.run, required this.client});

  final Run run;
  final ApiClient client;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Row(
                        children: <Widget>[
                          Text(run.reference, style: figureStyle),
                          if (run.isSample) ...<Widget>[
                            const SizedBox(width: 8),
                            _SampleBadge(),
                          ],
                        ],
                      ),
                      const SizedBox(height: 2),
                      Text(run.title),
                      const SizedBox(height: 2),
                      Text('${run.filename} · ${run.runDate}',
                          style: TextStyle(
                              color: palette.mutedText, fontSize: 13)),
                    ],
                  ),
                ),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: <Widget>[
                    Text('${run.findingCount}', style: figureStyle),
                    Text(
                      run.findingCount == 1 ? 'finding' : 'findings',
                      style:
                          TextStyle(color: palette.mutedText, fontSize: 12),
                    ),
                  ],
                ),
              ],
            ),
            const SizedBox(height: 10),
            OutlinedButton(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => RunDetailScreen(client: client, id: run.id),
                ),
              ),
              child: const Text('Open it'),
            ),
          ],
        ),
      ),
    );
  }
}

class _SampleBadge extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: palette.sampleBannerBackground,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: palette.sampleBannerText),
      ),
      child: Text(
        'SAMPLE',
        style: TextStyle(
          color: palette.sampleBannerText,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
    );
  }
}

/// One saved run, with the file it was made from and the findings as they were
/// worded on the day.
class RunDetailScreen extends StatefulWidget {
  const RunDetailScreen({required this.client, required this.id, super.key});

  final ApiClient client;
  final int id;

  @override
  State<RunDetailScreen> createState() => _RunDetailScreenState();
}

class _RunDetailScreenState extends State<RunDetailScreen> {
  late Future<Run> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.client.getRun(widget.id);
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Scaffold(
      appBar: AppBar(title: const Text('A saved run')),
      body: FutureBuilder<Run>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.hasError) {
            return ErrorPanel(
              message: 'This run could not be read: ${snapshot.error}',
              onRetry: () => setState(() {
                _future = widget.client.getRun(widget.id);
              }),
            );
          }
          if (!snapshot.hasData) {
            return const Center(child: CircularProgressIndicator());
          }
          final run = snapshot.data!;
          final rows = run.sourceText
              .replaceAll('\r\n', '\n')
              .split('\n')
              .where((r) => r.isNotEmpty)
              .toList();

          return ListView(
            padding: const EdgeInsets.all(16),
            children: <Widget>[
              if (run.isSample) const SampleDataBanner(),
              const SizedBox(height: 8),
              Text(run.reference, style: figureStyle),
              Text(run.title,
                  style: Theme.of(context).textTheme.headlineSmall),
              const SizedBox(height: 4),
              Text('${run.filename} · replayed ${run.runDate}',
                  style: TextStyle(color: palette.mutedText)),
              const SizedBox(height: 12),
              Text('The file, as it was',
                  style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 6),
              QuotedDocument(rows: rows),
              const SizedBox(height: 16),
              Text('What it said on the day',
                  style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 6),
              Text(
                'These are the words the rules had when this run was made. '
                'Editing a rule changes what the next run says, never this one.',
                style: TextStyle(color: palette.mutedText, fontSize: 13),
              ),
              const SizedBox(height: 8),
              for (final f in run.findings) FindingCard(finding: f),
            ],
          );
        },
      ),
    );
  }
}
