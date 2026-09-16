import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';
import 'finding_card.dart';

/// The verdict: how large the space was, what is left of it, and why.
///
/// Five rows, one per dimension, and each one says which of four things it is:
/// settled, settled only where it can matter, still open, or inert -- and the
/// inert rows carry the argument for why, because "we could not tell" and "it
/// cannot make a difference" are different answers and only one of them lets a
/// reader stop thinking about it.
class VerdictPanel extends StatelessWidget {
  const VerdictPanel({required this.report, super.key});

  final Report report;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final v = report.verdict;

    if (v.tuples == 0) {
      return const SizedBox.shrink();
    }

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text('What your figures settle',
                style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            _SpaceSummary(verdict: v),
            if (!v.spaceComplete) ...<Widget>[
              const SizedBox(height: 10),
              Text(
                'The catalogue has no ${v.missingDimensions.map(dimensionLabel).join(' and no ')} '
                'left in use, so the space this run searched was empty. Nothing '
                'here is a verdict about your figures.',
                style: TextStyle(color: palette.openText),
              ),
            ] else if (report.observationCount == 0) ...<Widget>[
              const SizedBox(height: 10),
              Text(
                "This file states none of the counterparty's own figures, so "
                'nothing was replayed against anything.',
                style: TextStyle(color: palette.openText),
              ),
            ] else ...<Widget>[
              const SizedBox(height: 12),
              for (final d in v.dimensionVerdicts) _DimensionRow(dimension: d),
              if (v.marginalCombinations > 0 && v.survivorCount > 0)
                // The rows above are marginals, one per dimension. A reader who
                // multiplies them is reading combinations this file may have
                // refuted, so the panel says which of the two cases this is
                // rather than leaving the arithmetic to the reader.
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Text(
                    v.marginalCombinations > v.survivorCount
                        ? 'These lists do not combine: they imply '
                            '${v.marginalCombinations} policies, and '
                            '${v.marginalCombinations - v.survivorCount} of '
                            'those were refuted. Reading one value out of each '
                            'row gives a policy your own figures may have ruled '
                            'out.'
                        : 'These lists do combine: the '
                            '${v.marginalCombinations} policies they imply are '
                            'the ${v.survivorCount} that survived.',
                    style: TextStyle(
                        color: v.marginalCombinations > v.survivorCount
                            ? palette.openText
                            : palette.mutedText,
                        fontSize: 13,
                        height: 1.4),
                  ),
                ),
              const SizedBox(height: 8),
              for (final d in v.dimensionVerdicts)
                if (d.witness != null) _WitnessBlock(dimension: d),
              if (v.bestFit != null) _BestFitBlock(fit: v.bestFit!, verdict: v),
            ],
          ],
        ),
      ),
    );
  }
}

class _SpaceSummary extends StatelessWidget {
  const _SpaceSummary({required this.verdict});

  final Verdict verdict;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final v = verdict;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Text(v.spaceSummary, style: TextStyle(color: palette.mutedText)),
        Text(
          '${v.tuples} tuples, ${v.behaviours} of them distinct arithmetic'
          '${v.observedBehaviours > 0 ? ', ${v.observedBehaviours} distinct '
              'answer${v.observedBehaviours == 1 ? '' : 's'} on this file' : ''}',
          style: TextStyle(color: palette.mutedText),
        ),
        if (v.observations > 0)
          Text(
            '${v.survivorCount} of ${v.behaviours} candidates survive '
            '${v.observations} figure${v.observations == 1 ? '' : 's'} '
            '(${v.eliminated} refuted)',
            style: figureStyle,
          ),
        if (!v.named && v.observations > 0)
          Text(
            'Not enough here to name a policy: this app wants '
            '${v.minObservations} figures and a file that eliminates something.',
            style: TextStyle(color: palette.openText),
          ),
      ],
    );
  }
}

/// One dimension: what is left of it, and why that is what is left.
class _DimensionRow extends StatelessWidget {
  const _DimensionRow({required this.dimension});

  final DimensionVerdict dimension;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final d = dimension;

    String value;
    String note;
    Color colour;
    if (d.values.isEmpty) {
      value = inertDisplay;
      note = 'cannot matter under ${_joinAnd(d.inertFor)}';
      colour = palette.mutedText;
    } else if (d.determined) {
      value = d.values.first;
      note = 'settled';
      colour = palette.defaultChipText;
    } else if (d.determinedWhereLive) {
      value = d.values.first;
      note = 'the only one left where it matters; inert under '
          '${_joinAnd(d.inertFor)}';
      colour = palette.mutedText;
    } else if (d.values.length == 1) {
      value = d.values.first;
      note = 'the only one left, but not named';
      colour = palette.openText;
    } else {
      value = d.values.join(', ');
      note = '${d.values.length} still standing';
      colour = palette.openText;
    }

    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              SizedBox(
                width: 160,
                child: Text(d.label,
                    style: TextStyle(color: palette.mutedText)),
              ),
              Expanded(
                child: Text(value, style: figureStyle),
              ),
            ],
          ),
          Padding(
            padding: const EdgeInsets.only(left: 160, top: 2),
            child: Text(note, style: TextStyle(color: colour, fontSize: 13)),
          ),
          if (d.inertFor.isNotEmpty && d.values.isEmpty)
            Padding(
              padding: const EdgeInsets.only(left: 160, top: 2),
              child: Text(
                d.inertProofText,
                style: TextStyle(color: palette.mutedText, fontSize: 12, height: 1.4),
              ),
            ),
        ],
      ),
    );
  }
}

/// The document that would settle a dimension the figures left open.
class _WitnessBlock extends StatelessWidget {
  const _WitnessBlock({required this.dimension});

  final DimensionVerdict dimension;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final w = dimension.witness!;
    return Padding(
      padding: const EdgeInsets.only(top: 6, bottom: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            'One document would ${w.verb} the ${dimension.label}',
            style: const TextStyle(fontWeight: FontWeight.w600),
          ),
          const SizedBox(height: 6),
          QuotedDocument(rows: w.rows),
          const SizedBox(height: 6),
          Text(
            '${w.ask}: ${w.answerText}.',
            style: TextStyle(color: palette.mutedText, fontSize: 13),
          ),
          Text(
            w.settles
                ? 'Send it to them and compare what comes back. Every answer '
                    'above names one value, and any other figure refutes every '
                    'candidate still standing.'
                : 'Send it to them and compare what comes back. It narrows the '
                    'list and does not settle it: an answer above leaves more '
                    'than one value standing.',
            style: TextStyle(color: palette.mutedText, fontSize: 12, height: 1.4),
          ),
        ],
      ),
    );
  }
}

/// The nearest candidate when nothing matched, and the shape of its error.
class _BestFitBlock extends StatelessWidget {
  const _BestFitBlock({required this.fit, required this.verdict});

  final BestFit fit;
  final Verdict verdict;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            'Nothing in the catalogue reproduces these figures',
            style: TextStyle(
                color: palette.openText, fontWeight: FontWeight.w700),
          ),
          const SizedBox(height: 6),
          Text('The nearest is ${fit.policy}', style: figureStyle),
          Text(
            'It reproduced ${fit.matched} of ${verdict.observations} figures and '
            'is out by ${fit.totalError} in all.',
            style: TextStyle(color: palette.mutedText, fontSize: 13),
          ),
          const SizedBox(height: 6),
          Text(
            'Its differences take the values {${fit.residuals.join(', ')}}'
            '${fit.residualsTruncated ? ', and there are more than that' : ''}.',
            style: TextStyle(color: palette.mutedText, fontSize: 13),
          ),
          if (fit.stepOutsideCatalogue) ...<Widget>[
            const SizedBox(height: 6),
            Text(
              'Every figure in this file is an exact multiple of ${fit.stepGcd}, '
              'and no quantum in the catalogue is ${fit.stepGcd}. That is '
              'consistent with a counterparty who rounds to ${fit.stepGcd}. It '
              'is not a proof: a small file can be full of multiples of it by '
              'chance.',
              style: TextStyle(color: palette.openText, fontSize: 13, height: 1.4),
            ),
          ],
        ],
      ),
    );
  }
}

String _joinAnd(List<String> items) {
  switch (items.length) {
    case 0:
      return '';
    case 1:
      return items.first;
    case 2:
      return '${items[0]} and ${items[1]}';
  }
  return '${items.sublist(0, items.length - 1).join(', ')} and ${items.last}';
}
