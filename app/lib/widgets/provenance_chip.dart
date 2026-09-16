import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// Says, on screen, whether a row is still exactly as this app shipped it or a
/// judgement somebody here has made.
///
/// This is the reference-seed provenance rule surfacing in the interface. A
/// rounding mode that is in use because it shipped that way and one somebody
/// deliberately kept are different things, and showing them side by side with no
/// way to tell them apart would let one be read as the other.
class ProvenanceChip extends StatelessWidget {
  const ProvenanceChip({required this.source, super.key});

  final Source source;

  /// The words on the chip. They are also what the tests look for, so the
  /// wording cannot drift without a test noticing.
  static const String defaultLabel = 'As shipped';
  static const String ownLabel = 'Your decision';

  /// The sentence under a shipped row, spelled out rather than implied.
  static const String defaultExplanation =
      'Editable default, uncited — change it and this app will never '
      'overwrite it.';

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final isDefault = source.isDefault;
    final background = isDefault
        ? palette.defaultChipBackground
        : palette.ownChipBackground;
    final foreground =
        isDefault ? palette.defaultChipText : palette.ownChipText;

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: foreground),
      ),
      child: Text(
        isDefault ? defaultLabel : ownLabel,
        style: TextStyle(
          color: foreground,
          fontSize: 12,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

/// The banner that stays up while made-up runs are on screen.
///
/// It goes away when the sample runs do, and not before: a demonstration that
/// looks like somebody's own settlement file is a false claim, whatever the copy
/// underneath says.
class SampleDataBanner extends StatelessWidget {
  const SampleDataBanner({super.key});

  /// What the banner says, and only what the app can actually do.
  ///
  /// There is no delete anywhere in this app and saving a real run does not
  /// clear the notice, because it is shown while ANY run is a sample. An
  /// instruction the product does not implement is a false claim in shipped
  /// copy, so the banner says where the rows came from and stops there.
  static const String message =
      'SAMPLE DATA — the runs marked $sampleReferencePrefix are made up, and so '
      'are the documents inside them. They are here because this copy was '
      'started with --seed=demo.';

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
      color: palette.sampleBannerBackground,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(Icons.info_outline, size: 18, color: palette.sampleBannerText),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: TextStyle(
                color: palette.sampleBannerText,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
