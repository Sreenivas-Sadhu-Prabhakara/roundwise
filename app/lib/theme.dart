import 'dart:math' as math;

import 'package:flutter/material.dart';

/// The one theme file. Light and dark are built from the same palette class, so
/// a colour that exists in one exists in the other and neither can quietly fall
/// behind.
///
/// The one visual idea is the ledger column: a monospace surface carrying rows
/// of figures exactly as the file wrote them, with everything the app says
/// pointing back into it. That is why there is a figure surface with its own
/// foreground rather than one flat card colour, and why the two states a
/// dimension can be in -- settled and still open -- carry a colour of their own.
///
/// No contrast ratio is written down anywhere in this app. The pairings below
/// are the input to [contrastRatio], and test/theme_contrast_test.dart computes
/// each one and asserts it against its threshold — a hand-authored ratio is a
/// claim, a computed one is a fact.
class AppPalette {
  const AppPalette({
    required this.brightness,
    required this.background,
    required this.surface,
    required this.onSurface,
    required this.mutedText,
    required this.primary,
    required this.onPrimary,
    required this.defaultChipBackground,
    required this.defaultChipText,
    required this.ownChipBackground,
    required this.ownChipText,
    required this.sampleBannerBackground,
    required this.sampleBannerText,
    required this.figureBackground,
    required this.figureText,
    required this.gutterText,
    required this.openText,
    required this.errorText,
    required this.border,
  });

  final Brightness brightness;
  final Color background;
  final Color surface;

  /// Body text on [surface] and on [background].
  final Color onSurface;

  /// Secondary text: captions, rule codes, the words under a figure.
  final Color mutedText;
  final Color primary;
  final Color onPrimary;

  /// The chip on a catalogue value or a rule that is still exactly as this app
  /// shipped it.
  final Color defaultChipBackground;
  final Color defaultChipText;

  /// The chip on a row somebody here has changed.
  final Color ownChipBackground;
  final Color ownChipText;

  /// The banner that stays up while sample runs are on screen.
  final Color sampleBannerBackground;
  final Color sampleBannerText;

  /// The rows of the file quoted back, and the row numbers beside them.
  final Color figureBackground;
  final Color figureText;
  final Color gutterText;

  /// The note on something the figures have not settled: a dimension with more
  /// than one value left, a file too thin to name anything from, a list that was
  /// cut.
  final Color openText;
  final Color errorText;

  /// Input outlines and dividers: a UI boundary, not text.
  final Color border;
}

/// The light palette.
const AppPalette lightPalette = AppPalette(
  brightness: Brightness.light,
  background: Color(0xFFF5F4EF),
  surface: Color(0xFFFFFFFF),
  onSurface: Color(0xFF1B1D1A),
  mutedText: Color(0xFF56605A),
  primary: Color(0xFF15574A),
  onPrimary: Color(0xFFFFFFFF),
  defaultChipBackground: Color(0xFFDCEAE4),
  defaultChipText: Color(0xFF134C40),
  ownChipBackground: Color(0xFFEDE3CF),
  ownChipText: Color(0xFF66490B),
  sampleBannerBackground: Color(0xFFF7E3CC),
  sampleBannerText: Color(0xFF6B3A05),
  figureBackground: Color(0xFFEFEEE7),
  figureText: Color(0xFF1F2320),
  gutterText: Color(0xFF5A635C),
  openText: Color(0xFF7A4600),
  errorText: Color(0xFF9B1C1C),
  border: Color(0xFF79837C),
);

/// The dark palette. Same names, same roles, independently checked.
const AppPalette darkPalette = AppPalette(
  brightness: Brightness.dark,
  background: Color(0xFF141715),
  surface: Color(0xFF1D2220),
  onSurface: Color(0xFFECF0ED),
  mutedText: Color(0xFFAFBAB3),
  primary: Color(0xFF86CEBA),
  onPrimary: Color(0xFF0E1A16),
  defaultChipBackground: Color(0xFF17352D),
  defaultChipText: Color(0xFF9CDCC8),
  ownChipBackground: Color(0xFF362D15),
  ownChipText: Color(0xFFEFCB8C),
  sampleBannerBackground: Color(0xFF3B2A17),
  sampleBannerText: Color(0xFFF5C795),
  figureBackground: Color(0xFF131715),
  figureText: Color(0xFFE2E8E4),
  gutterText: Color(0xFFA7B2AB),
  openText: Color(0xFFF0BE85),
  errorText: Color(0xFFF2A0A0),
  border: Color(0xFF6C7873),
);

/// One foreground/background pairing the theme actually renders, with the WCAG
/// threshold it has to clear. The contrast test walks this list for both
/// palettes; adding a colour to the theme without adding it here is the one way
/// to escape the check, so every new pairing goes in.
class ContrastPairing {
  const ContrastPairing(
    this.name,
    this.foreground,
    this.background,
    this.minimumRatio,
  );

  final String name;
  final Color foreground;
  final Color background;

  /// 4.5 for body text, 3.0 for large text and for UI boundaries.
  final double minimumRatio;
}

/// Threshold for ordinary text.
const double wcagAaBodyText = 4.5;

/// Threshold for large text and for non-text UI boundaries.
const double wcagAaLargeTextOrUi = 3.0;

/// Every pairing [palette] renders.
List<ContrastPairing> contrastPairings(AppPalette palette) => <ContrastPairing>[
      ContrastPairing(
          'body on surface', palette.onSurface, palette.surface, wcagAaBodyText),
      ContrastPairing('body on background', palette.onSurface,
          palette.background, wcagAaBodyText),
      ContrastPairing('muted on surface', palette.mutedText, palette.surface,
          wcagAaBodyText),
      ContrastPairing('muted on background', palette.mutedText,
          palette.background, wcagAaBodyText),
      ContrastPairing('primary on surface', palette.primary, palette.surface,
          wcagAaBodyText),
      ContrastPairing('primary on background', palette.primary,
          palette.background, wcagAaBodyText),
      ContrastPairing('on-primary on primary', palette.onPrimary,
          palette.primary, wcagAaBodyText),
      ContrastPairing('default chip text', palette.defaultChipText,
          palette.defaultChipBackground, wcagAaBodyText),
      ContrastPairing('own chip text', palette.ownChipText,
          palette.ownChipBackground, wcagAaBodyText),
      ContrastPairing('sample banner text', palette.sampleBannerText,
          palette.sampleBannerBackground, wcagAaBodyText),
      ContrastPairing('quoted row on the figure surface', palette.figureText,
          palette.figureBackground, wcagAaBodyText),
      ContrastPairing('row number on the figure surface', palette.gutterText,
          palette.figureBackground, wcagAaBodyText),
      ContrastPairing('still-open note on surface', palette.openText,
          palette.surface, wcagAaBodyText),
      ContrastPairing('error text on surface', palette.errorText,
          palette.surface, wcagAaBodyText),
      ContrastPairing(
          'border on surface', palette.border, palette.surface, wcagAaLargeTextOrUi),
      ContrastPairing('border on background', palette.border,
          palette.background, wcagAaLargeTextOrUi),
      // The chip's outline is what tells the two markers apart for a reader
      // who cannot separate the two fills, so it is the boundary that has to
      // clear the UI threshold, not the fill behind the words.
      ContrastPairing('default chip outline on surface', palette.defaultChipText,
          palette.surface, wcagAaLargeTextOrUi),
      ContrastPairing('own chip outline on surface', palette.ownChipText,
          palette.surface, wcagAaLargeTextOrUi),
      // The figure surface sits inside a card, so its own edge has to be visible
      // against the card behind it.
      ContrastPairing('figure surface against the card', palette.border,
          palette.figureBackground, wcagAaLargeTextOrUi),
    ];

/// The WCAG 2.x contrast ratio between two opaque colours, from 1.0 to 21.0.
double contrastRatio(Color foreground, Color background) {
  final lighter =
      math.max(_relativeLuminance(foreground), _relativeLuminance(background));
  final darker =
      math.min(_relativeLuminance(foreground), _relativeLuminance(background));
  return (lighter + 0.05) / (darker + 0.05);
}

/// WCAG relative luminance of an opaque colour.
double _relativeLuminance(Color c) {
  final r = _channel(c.r);
  final g = _channel(c.g);
  final b = _channel(c.b);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/// One sRGB channel, already normalised to 0..1, linearised.
double _channel(double value) =>
    value <= 0.03928 ? value / 12.92 : math.pow((value + 0.055) / 1.055, 2.4).toDouble();

/// The text style for any column of figures.
///
/// Tabular figures, so a column of amounts lines up on the decimal point and a
/// figure cannot be misread because its digits are different widths.
const TextStyle figureStyle = TextStyle(
  fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  fontWeight: FontWeight.w600,
);

/// The text style for a row quoted out of the file, and for a witness document.
///
/// Monospace, so what the reader sees on screen lines up column for column with
/// what is in the file they are about to open.
const TextStyle quotedRowStyle = TextStyle(
  fontFamily: 'monospace',
  fontFamilyFallback: <String>['Courier New', 'monospace'],
  fontSize: 13,
  height: 1.45,
);

/// Builds the Material theme from a palette.
ThemeData buildTheme(AppPalette palette) {
  final scheme = ColorScheme(
    brightness: palette.brightness,
    primary: palette.primary,
    onPrimary: palette.onPrimary,
    secondary: palette.primary,
    onSecondary: palette.onPrimary,
    error: palette.errorText,
    onError: palette.surface,
    surface: palette.surface,
    onSurface: palette.onSurface,
  );

  return ThemeData(
    useMaterial3: true,
    brightness: palette.brightness,
    colorScheme: scheme,
    scaffoldBackgroundColor: palette.background,
    dividerColor: palette.border,
    cardTheme: CardThemeData(
      color: palette.surface,
      elevation: 0,
      margin: const EdgeInsets.symmetric(vertical: 6),
      shape: RoundedRectangleBorder(
        side: BorderSide(color: palette.border),
        borderRadius: BorderRadius.circular(10),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      border: OutlineInputBorder(
        borderSide: BorderSide(color: palette.border),
      ),
      enabledBorder: OutlineInputBorder(
        borderSide: BorderSide(color: palette.border),
      ),
      labelStyle: TextStyle(color: palette.mutedText),
      helperStyle: TextStyle(color: palette.mutedText),
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: palette.surface,
      foregroundColor: palette.onSurface,
      elevation: 0,
    ),
  );
}

/// Makes the palette reachable from any widget without passing it down by hand.
class AppTheme extends InheritedWidget {
  const AppTheme({required this.palette, required super.child, super.key});

  final AppPalette palette;

  static AppPalette of(BuildContext context) {
    final inherited = context.dependOnInheritedWidgetOfExactType<AppTheme>();
    if (inherited != null) {
      return inherited.palette;
    }
    return Theme.of(context).brightness == Brightness.dark
        ? darkPalette
        : lightPalette;
  }

  @override
  bool updateShouldNotify(AppTheme oldWidget) => oldWidget.palette != palette;
}
