import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/provenance_chip.dart';

/// The policy catalogue and the six settings.
///
/// This screen is the product as much as the replay is. The catalogue IS the
/// search space: switch a rounding mode off here and every later run stops
/// considering it, which is how somebody who knows their counterparty never
/// rounds toward zero narrows the answer without a new version of this program.
/// Every row says whether it is in use because this app shipped it that way or
/// because somebody decided.
class PolicySpaceScreen extends StatefulWidget {
  const PolicySpaceScreen({
    required this.client,
    required this.onChanged,
    super.key,
  });

  final ApiClient client;
  final VoidCallback onChanged;

  @override
  State<PolicySpaceScreen> createState() => _PolicySpaceScreenState();
}

class _PolicySpaceScreenState extends State<PolicySpaceScreen> {
  late Future<_SpaceData> _future;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  Future<_SpaceData> _load() async {
    final values = await widget.client.listCatalogue(includeRetired: true);
    final settings = await widget.client.listSettings();
    return _SpaceData(values, settings);
  }

  void _reload() {
    setState(() {
      _future = _load();
    });
  }

  Future<void> _setActive(
      CatalogueValue value, {required bool active}) async {
    try {
      await widget.client
          .setCatalogueActive(value.dimension, value.code, active: active);
      widget.onChanged();
      _reload();
    } on ApiException catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  Future<void> _setSetting(Setting setting, int value) async {
    try {
      await widget.client.updateSetting(setting.key, value);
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
    return FutureBuilder<_SpaceData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return ErrorPanel(
            message: 'The catalogue could not be read: ${snapshot.error}',
            onRetry: _reload,
          );
        }
        if (!snapshot.hasData) {
          return const Center(child: CircularProgressIndicator());
        }
        final data = snapshot.data!;
        final catalogue = Catalogue(data.values);

        return ListView(
          padding: const EdgeInsets.all(16),
          children: <Widget>[
            Text('The policy space',
                style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 6),
            Text(
              'Five dimensions. Every run replays the cross product of the values '
              'still in use and nothing else, so switching one off narrows every '
              'later answer — and the report says it was narrowed, because an '
              'answer found in a smaller space is conditional on the narrowing.',
              style: TextStyle(color: palette.mutedText),
            ),
            const SizedBox(height: 10),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(14),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(catalogue.spaceSummary, style: figureStyle),
                    const SizedBox(height: 4),
                    Text(
                      '${catalogue.tupleCount} tuples, '
                      '${catalogue.behaviourCount} of them distinct arithmetic.',
                      style: TextStyle(color: palette.mutedText),
                    ),
                    const SizedBox(height: 8),
                    for (final s in catalogue.inertSummaries)
                      if (s.inertFor.isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 4),
                          child: Text(
                            'Under ${s.stage}, the '
                            '${s.inertFor.map(dimensionLabel).join(' and the ')} '
                            'cannot change anything: ${s.proof}',
                            style: TextStyle(
                                color: palette.mutedText,
                                fontSize: 12,
                                height: 1.4),
                          ),
                        ),
                  ],
                ),
              ),
            ),
            for (final dim in dimensions)
              _DimensionSection(
                dimension: dim,
                values: data.values
                    .where((v) => v.dimension == dim)
                    .toList(),
                onSetActive: _setActive,
              ),
            const SizedBox(height: 16),
            Text('Settings', style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 6),
            Text(
              'Six round numbers, drawn from nothing. They keep a report readable '
              'and keep it from speaking with more certainty than the number of '
              'figures behind it warrants.',
              style: TextStyle(color: palette.mutedText),
            ),
            for (final s in data.settings)
              _SettingRow(setting: s, onSave: _setSetting),
          ],
        );
      },
    );
  }
}

class _SpaceData {
  const _SpaceData(this.values, this.settings);
  final List<CatalogueValue> values;
  final List<Setting> settings;
}

class _DimensionSection extends StatelessWidget {
  const _DimensionSection({
    required this.dimension,
    required this.values,
    required this.onSetActive,
  });

  final String dimension;
  final List<CatalogueValue> values;
  final Future<void> Function(CatalogueValue, {required bool active}) onSetActive;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final inUse = values.where((v) => v.active).length;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              children: <Widget>[
                Expanded(
                  child: Text(dimensionLabelPlural(dimension),
                      style: Theme.of(context).textTheme.titleMedium),
                ),
                Text('$inUse of ${values.length} in use',
                    style: figureStyle.copyWith(color: palette.mutedText)),
              ],
            ),
            const SizedBox(height: 8),
            for (final v in values) ...<Widget>[
              const Divider(height: 18),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Row(
                          children: <Widget>[
                            Flexible(
                              child: Text(v.label,
                                  style: const TextStyle(
                                      fontWeight: FontWeight.w600)),
                            ),
                            const SizedBox(width: 8),
                            ProvenanceChip(
                                source: Source.fromWire(v.source)),
                          ],
                        ),
                        const SizedBox(height: 2),
                        Text(v.code,
                            style: quotedRowStyle.copyWith(
                                color: palette.mutedText, fontSize: 12)),
                        const SizedBox(height: 4),
                        Text(v.definition,
                            style: TextStyle(
                                color: palette.mutedText,
                                fontSize: 13,
                                height: 1.4)),
                        if (v.isDefault)
                          Padding(
                            padding: const EdgeInsets.only(top: 4),
                            child: Text(
                              ProvenanceChip.defaultExplanation,
                              style: TextStyle(
                                  color: palette.mutedText, fontSize: 12),
                            ),
                          ),
                      ],
                    ),
                  ),
                  Switch(
                    value: v.active,
                    onChanged: (next) => onSetActive(v, active: next),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _SettingRow extends StatefulWidget {
  const _SettingRow({required this.setting, required this.onSave});

  final Setting setting;
  final Future<void> Function(Setting, int) onSave;

  @override
  State<_SettingRow> createState() => _SettingRowState();
}

class _SettingRowState extends State<_SettingRow> {
  late final TextEditingController _controller =
      TextEditingController(text: '${widget.setting.valueInt}');
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _save() {
    final value = int.tryParse(_controller.text.trim());
    if (value == null) {
      setState(() => _error = 'that is not a whole number');
      return;
    }
    final problem = validateSettingValue(widget.setting.key, value);
    if (problem != null) {
      setState(() => _error = problem);
      return;
    }
    setState(() => _error = null);
    widget.onSave(widget.setting, value);
  }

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
              children: <Widget>[
                Expanded(
                  child: Text(widget.setting.label,
                      style: const TextStyle(fontWeight: FontWeight.w600)),
                ),
                ProvenanceChip(source: widget.setting.source),
              ],
            ),
            const SizedBox(height: 2),
            Text(widget.setting.key,
                style: quotedRowStyle.copyWith(
                    color: palette.mutedText, fontSize: 12)),
            const SizedBox(height: 8),
            Row(
              children: <Widget>[
                SizedBox(
                  width: 160,
                  child: TextField(
                    controller: _controller,
                    keyboardType: TextInputType.number,
                    style: figureStyle,
                    decoration: InputDecoration(
                      suffixText: widget.setting.unit,
                      errorText: _error,
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                OutlinedButton(onPressed: _save, child: const Text('Save')),
              ],
            ),
            if (widget.setting.isDefault)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  ProvenanceChip.defaultExplanation,
                  style: TextStyle(color: palette.mutedText, fontSize: 12),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
