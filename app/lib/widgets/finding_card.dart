import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// One finding, with the four things a reader needs: which rule, what was found,
/// where in their file, and what it does not settle.
///
/// The last of those is not an afterthought and is never collapsed behind a
/// disclosure: the single largest way a tool like this misleads is by sounding
/// as though it has answered a question it has only narrowed, and the sentence
/// that says what is still open is the one thing standing between the two.
class FindingCard extends StatelessWidget {
  const FindingCard({required this.finding, super.key});

  final Finding finding;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final settled = finding.tier == Tier.proof;
    final accent = settled ? palette.mutedText : palette.openText;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                _TierBadge(tier: finding.tier),
                const SizedBox(width: 8),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        finding.ruleCode,
                        style: TextStyle(
                          color: palette.mutedText,
                          fontWeight: FontWeight.w700,
                          fontSize: 12,
                          letterSpacing: 0.4,
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        finding.ruleTitle,
                        style: const TextStyle(fontWeight: FontWeight.w600),
                      ),
                    ],
                  ),
                ),
                _RowAnchor(finding: finding),
              ],
            ),
            const SizedBox(height: 10),
            Text(finding.detail),
            if (finding.excerpt.isNotEmpty) ...<Widget>[
              const SizedBox(height: 10),
              QuotedRow(text: finding.excerpt, rowLabel: finding.rowDisplay),
            ],
            const SizedBox(height: 10),
            Text(
              'Leaves open: ${finding.leavesOpen}',
              style: TextStyle(color: accent, fontSize: 13, height: 1.4),
            ),
          ],
        ),
      ),
    );
  }
}

/// The tier, as one word, in the colour the rest of the screen uses for it.
class _TierBadge extends StatelessWidget {
  const _TierBadge({required this.tier});

  final Tier tier;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final settled = tier == Tier.proof;
    final foreground = settled ? palette.defaultChipText : palette.openText;
    final background =
        settled ? palette.defaultChipBackground : palette.sampleBannerBackground;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: foreground),
      ),
      child: Text(
        tier.short,
        style: TextStyle(
          color: foreground,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
    );
  }
}

/// Where in the file the finding points, or a dash when it is about the run as a
/// whole. A dash is printed rather than nothing, so an anchor is never missing
/// by accident.
class _RowAnchor extends StatelessWidget {
  const _RowAnchor({required this.finding});

  final Finding finding;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: <Widget>[
        Text(
          'row ${finding.rowDisplay}',
          style: figureStyle.copyWith(color: palette.mutedText, fontSize: 12),
        ),
        if (finding.where.isNotEmpty)
          Text(
            finding.where,
            style: TextStyle(color: palette.mutedText, fontSize: 12),
          ),
      ],
    );
  }
}

/// A row of the file quoted back, in monospace, with its row number beside it.
///
/// It is the ledger column this app's whole look is built around: what is on
/// screen lines up column for column with what is in the file the reader is
/// about to open.
class QuotedRow extends StatelessWidget {
  const QuotedRow({required this.text, this.rowLabel, super.key});

  final String text;
  final String? rowLabel;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: palette.figureBackground,
        borderRadius: BorderRadius.circular(6),
        border: Border.all(color: palette.border),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          if (rowLabel != null) ...<Widget>[
            SizedBox(
              width: 28,
              child: Text(
                rowLabel!,
                textAlign: TextAlign.right,
                style: quotedRowStyle.copyWith(color: palette.gutterText),
              ),
            ),
            const SizedBox(width: 10),
          ],
          Expanded(
            child: SelectionArea(
              child: Text(
                text,
                style: quotedRowStyle.copyWith(color: palette.figureText),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// A whole document quoted back, one row per line.
class QuotedDocument extends StatelessWidget {
  const QuotedDocument({required this.rows, super.key});

  final List<String> rows;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: palette.figureBackground,
        borderRadius: BorderRadius.circular(6),
        border: Border.all(color: palette.border),
      ),
      child: SelectionArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            for (final row in rows)
              Text(
                row,
                style: quotedRowStyle.copyWith(color: palette.figureText),
              ),
          ],
        ),
      ),
    );
  }
}
