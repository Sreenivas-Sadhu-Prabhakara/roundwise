import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/provenance_chip.dart';

/// The rule book: everything a report is allowed to say.
///
/// A code with no active row here produces no finding at all, on the very next
/// run. That is what makes these rows load-bearing rather than documentation:
/// switch one off and the findings it explained stop, with no new version of
/// this program.
class RuleBookScreen extends StatefulWidget {
  const RuleBookScreen({
    required this.client,
    required this.onChanged,
    super.key,
  });

  final ApiClient client;
  final VoidCallback onChanged;

  @override
  State<RuleBookScreen> createState() => _RuleBookScreenState();
}

class _RuleBookScreenState extends State<RuleBookScreen> {
  late Future<List<Rule>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.client.listRules(includeRetired: true);
  }

  void _reload() {
    setState(() {
      _future = widget.client.listRules(includeRetired: true);
    });
  }

  Future<void> _setActive(Rule rule, {required bool active}) async {
    try {
      await widget.client.setRuleActive(rule.code, active: active);
      widget.onChanged();
      _reload();
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  Future<void> _regrade(Rule rule, Tier tier) async {
    try {
      await widget.client.updateRule(
        rule.code,
        RuleUpdate(
          title: rule.title,
          tier: tier,
          explanation: rule.explanation,
          leavesOpen: rule.leavesOpen,
        ),
      );
      widget.onChanged();
      _reload();
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return FutureBuilder<List<Rule>>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return ErrorPanel(
            message: 'The rule book could not be read: ${snapshot.error}',
            onRetry: _reload,
          );
        }
        if (!snapshot.hasData) {
          return const Center(child: CircularProgressIndicator());
        }
        final rules = snapshot.data!;
        final inUse = rules.where((r) => r.active).length;

        return ListView(
          padding: const EdgeInsets.all(16),
          children: <Widget>[
            Text('The rule book',
                style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 6),
            Text(
              '$inUse of ${rules.length} rules in use. A report can only say what '
              'this book carries a rule for, so a rule switched off stops the '
              'findings it explained on the very next run.',
              style: TextStyle(color: palette.mutedText),
            ),
            const SizedBox(height: 10),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(14),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text('The four-way scale',
                        style: Theme.of(context).textTheme.titleMedium),
                    const SizedBox(height: 6),
                    for (final t in Tier.all)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 2),
                        child: Text('${t.value}  ${t.label}',
                            style: TextStyle(color: palette.mutedText)),
                      ),
                    const SizedBox(height: 6),
                    Text(
                      'It runs from most serious to least, so the worst thing in '
                      'a report is the lowest number in it.',
                      style: TextStyle(
                          color: palette.mutedText, fontSize: 12, height: 1.4),
                    ),
                  ],
                ),
              ),
            ),
            for (final r in rules)
              _RuleCard(rule: r, onSetActive: _setActive, onRegrade: _regrade),
          ],
        );
      },
    );
  }
}

class _RuleCard extends StatelessWidget {
  const _RuleCard({
    required this.rule,
    required this.onSetActive,
    required this.onRegrade,
  });

  final Rule rule;
  final Future<void> Function(Rule, {required bool active}) onSetActive;
  final Future<void> Function(Rule, Tier) onRegrade;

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
                      Text(rule.code,
                          style: quotedRowStyle.copyWith(
                              color: palette.mutedText,
                              fontWeight: FontWeight.w700)),
                      const SizedBox(height: 2),
                      Text(rule.title,
                          style: const TextStyle(fontWeight: FontWeight.w600)),
                    ],
                  ),
                ),
                ProvenanceChip(source: rule.source),
                const SizedBox(width: 8),
                Switch(
                  value: rule.active,
                  onChanged: (next) => onSetActive(rule, active: next),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(rule.explanation,
                style: TextStyle(color: palette.mutedText, height: 1.4)),
            const SizedBox(height: 8),
            Text('Leaves open: ${rule.leavesOpen}',
                style: TextStyle(
                    color: palette.openText, fontSize: 13, height: 1.4)),
            const SizedBox(height: 10),
            Row(
              children: <Widget>[
                Text('Severity',
                    style: TextStyle(color: palette.mutedText, fontSize: 13)),
                const SizedBox(width: 10),
                DropdownButton<int>(
                  value: rule.tier.known ? rule.tier.value : null,
                  hint: Text(rule.tier.label),
                  items: <DropdownMenuItem<int>>[
                    for (final t in Tier.all)
                      DropdownMenuItem<int>(
                        value: t.value,
                        child: Text('${t.value} — ${t.label}'),
                      ),
                  ],
                  onChanged: (next) {
                    if (next != null) onRegrade(rule, Tier(next));
                  },
                ),
              ],
            ),
            if (rule.isDefault)
              Text(
                ProvenanceChip.defaultExplanation,
                style: TextStyle(color: palette.mutedText, fontSize: 12),
              ),
          ],
        ),
      ),
    );
  }
}
