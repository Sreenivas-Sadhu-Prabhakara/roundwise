import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/finding_card.dart';
import '../widgets/verdict_panel.dart';

/// Paste a counterparty's figures and see what they settle.
///
/// The report on this screen is never left standing under a catalogue or a rule
/// book that has since changed: [catalogueRevision] is bumped whenever either is
/// written to, and the report is cleared. A verdict produced under one search
/// space, shown beside a different one, would be a number nobody could check.
class ReplayScreen extends StatefulWidget {
  const ReplayScreen({
    required this.client,
    required this.catalogueRevision,
    required this.onRunSaved,
    super.key,
  });

  final ApiClient client;
  final int catalogueRevision;
  final VoidCallback onRunSaved;

  @override
  State<ReplayScreen> createState() => _ReplayScreenState();
}

class _ReplayScreenState extends State<ReplayScreen> {
  final TextEditingController _source = TextEditingController();
  final TextEditingController _filename =
      TextEditingController(text: 'settlement.csv');
  final TextEditingController _reference = TextEditingController();
  final TextEditingController _title = TextEditingController();

  Report? _report;
  bool _running = false;
  bool _saving = false;
  String? _error;
  Map<String, String> _fieldErrors = <String, String>{};
  String? _saved;

  @override
  void didUpdateWidget(covariant ReplayScreen old) {
    super.didUpdateWidget(old);
    if (old.catalogueRevision != widget.catalogueRevision && _report != null) {
      setState(() {
        _report = null;
        _saved = null;
        _error = 'The catalogue or the rule book changed, so this report was '
            'cleared. Replay the file again to see what the new space settles.';
      });
    }
  }

  @override
  void dispose() {
    _source.dispose();
    _filename.dispose();
    _reference.dispose();
    _title.dispose();
    super.dispose();
  }

  Future<void> _replay() async {
    setState(() {
      _running = true;
      _error = null;
      _saved = null;
      _fieldErrors = <String, String>{};
    });
    try {
      final report = await widget.client
          .replay(filename: _filename.text, source: _source.text);
      if (!mounted) return;
      setState(() {
        _report = report;
        _running = false;
      });
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _running = false;
        _fieldErrors = e.fieldErrors;
        _error = e.toString();
      });
    }
  }

  Future<void> _save() async {
    final report = _report;
    if (report == null) return;
    setState(() {
      _saving = true;
      _error = null;
      _saved = null;
      _fieldErrors = <String, String>{};
    });
    final now = DateTime.now();
    final date = '${now.year.toString().padLeft(4, '0')}-'
        '${now.month.toString().padLeft(2, '0')}-'
        '${now.day.toString().padLeft(2, '0')}';
    try {
      final run = await widget.client.createRun(RunDraft(
        reference: _reference.text,
        title: _title.text,
        filename: _filename.text,
        runDate: date,
        source: _source.text,
      ));
      if (!mounted) return;
      setState(() {
        _saving = false;
        _saved = 'Kept as ${run.reference}.';
      });
      widget.onRunSaved();
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _fieldErrors = e.fieldErrors;
        _error = e.toString();
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final report = _report;

    return ListView(
      padding: const EdgeInsets.all(16),
      children: <Widget>[
        Text('Replay a counterparty’s figures',
            style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 6),
        Text(
          'Paste the rows: one per line of a document, plus a row whose line '
          'column says "$totalLineLabel" for what the document says about '
          'itself. The their_ columns are their numbers; leave one blank where '
          'they did not state it.',
          style: TextStyle(color: palette.mutedText),
        ),
        const SizedBox(height: 10),
        QuotedRow(text: headerLine),
        const SizedBox(height: 12),
        TextField(
          controller: _filename,
          decoration: InputDecoration(
            labelText: 'What the file is called',
            errorText: _fieldErrors['filename'],
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _source,
          minLines: 6,
          maxLines: 16,
          style: quotedRowStyle,
          decoration: InputDecoration(
            labelText: 'The rows',
            alignLabelWithHint: true,
            errorText: _fieldErrors['source'],
          ),
        ),
        const SizedBox(height: 12),
        Row(
          children: <Widget>[
            FilledButton(
              onPressed: _running ? null : _replay,
              child: Text(_running ? 'Replaying…' : 'Replay'),
            ),
            const SizedBox(width: 12),
            TextButton(
              onPressed: _running
                  ? null
                  : () {
                      setState(() {
                        _source.text = _exampleFile;
                        _filename.text = 'settlement.csv';
                      });
                    },
              child: const Text('Use an example'),
            ),
          ],
        ),
        if (_error != null) ...<Widget>[
          const SizedBox(height: 12),
          ErrorPanel(message: _error!, onRetry: _replay),
        ],
        if (report != null) ...<Widget>[
          const SizedBox(height: 16),
          _ReportHeader(report: report),
          const SizedBox(height: 12),
          VerdictPanel(report: report),
          const SizedBox(height: 12),
          if (report.findings.isEmpty)
            Text(
              'Nothing to report. Either the file could not be read at all or '
              'the rule book has every rule switched off.',
              style: TextStyle(color: palette.mutedText),
            ),
          for (final f in report.findings) FindingCard(finding: f),
          const SizedBox(height: 16),
          _SaveBlock(
            reference: _reference,
            title: _title,
            fieldErrors: _fieldErrors,
            saving: _saving,
            saved: _saved,
            onSave: report.tooLarge || report.truncated ? null : _save,
            report: report,
          ),
        ],
      ],
    );
  }
}

/// What the run read, and whether the answer is whole.
class _ReportHeader extends StatelessWidget {
  const _ReportHeader({required this.report});

  final Report report;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    if (report.tooLarge) {
      return Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text('Not read',
                  style: TextStyle(
                      color: palette.openText, fontWeight: FontWeight.w700)),
              const SizedBox(height: 4),
              Text(
                '${report.sizeBytes} bytes over ${report.rowCount} rows, and the '
                'limits are ${report.limitBytes} bytes and ${report.rowLimit} '
                'rows. Nothing was replayed, so nothing here says the figures '
                'agree.',
                style: TextStyle(color: palette.mutedText),
              ),
            ],
          ),
        ),
      );
    }
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(report.filename, style: figureStyle),
            const SizedBox(height: 4),
            Text(
              '${report.observationCount} figure'
              '${report.observationCount == 1 ? '' : 's'} over '
              '${report.rowCount} row${report.rowCount == 1 ? '' : 's'} in '
              '${report.documentCount} document'
              '${report.documentCount == 1 ? '' : 's'}, checked against '
              '${report.rulesConsidered} active rules',
              style: TextStyle(color: palette.mutedText),
            ),
            const SizedBox(height: 4),
            Text(
              report.clean
                  ? 'Every figure is reproduced and nothing is left open.'
                  : '${report.openOrWrong} finding'
                      '${report.openOrWrong == 1 ? ' is' : 's are'} still open '
                      'or unread.',
              style: TextStyle(
                color: report.clean ? palette.defaultChipText : palette.openText,
                fontWeight: FontWeight.w600,
              ),
            ),
            if (report.truncated)
              Text(
                'The list stops at ${report.truncatedAt} findings, which is '
                'where the setting is. There are more, and this run cannot be '
                'kept.',
                style: TextStyle(color: palette.openText),
              ),
          ],
        ),
      ),
    );
  }
}

/// Keeping a run: a reference of your own, and a title.
class _SaveBlock extends StatelessWidget {
  const _SaveBlock({
    required this.reference,
    required this.title,
    required this.fieldErrors,
    required this.saving,
    required this.saved,
    required this.onSave,
    required this.report,
  });

  final TextEditingController reference;
  final TextEditingController title;
  final Map<String, String> fieldErrors;
  final bool saving;
  final String? saved;
  final VoidCallback? onSave;
  final Report report;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text('Keep this run',
                style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 4),
            Text(
              'A saved run keeps the file and the words the rules had on the day '
              'it was made, so editing a rule changes what the next run says and '
              'never what this one said.',
              style: TextStyle(color: palette.mutedText, fontSize: 13),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: reference,
              decoration: InputDecoration(
                labelText: 'Your reference',
                helperText: 'Anything but a reference starting with '
                    '$sampleReferencePrefix, which is reserved for the samples.',
                errorText: fieldErrors['reference'],
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: title,
              decoration: InputDecoration(
                labelText: 'A title',
                errorText: fieldErrors['title'],
              ),
            ),
            const SizedBox(height: 12),
            Row(
              children: <Widget>[
                FilledButton(
                  onPressed: saving ? null : onSave,
                  child: Text(saving ? 'Keeping…' : 'Keep it'),
                ),
                if (saved != null) ...<Widget>[
                  const SizedBox(width: 12),
                  Text(saved!, style: TextStyle(color: palette.defaultChipText)),
                ],
              ],
            ),
            if (onSave == null)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(
                  'This report is not the whole story, so there is nothing '
                  'complete to keep.',
                  style: TextStyle(color: palette.openText, fontSize: 13),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// A small file somebody can replay without typing one out. Its figures were
/// produced by one policy, so the report on it has something to narrow.
const String _exampleFile =
    'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n'
    'SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80\n'
    'SETTLE-1,2,7,4.255,0.05,0.0825,28.30,2.33,30.63\n'
    'SETTLE-1,total,,,,,80.77,6.66,87.43\n'
    'SETTLE-2,1,2,12.345,0.05,0.19,23.46,4.46,27.92\n'
    'SETTLE-2,2,5,0.335,0.125,0.19,1.47,0.28,1.75\n'
    'SETTLE-2,total,,,,,24.93,4.74,29.67\n';
