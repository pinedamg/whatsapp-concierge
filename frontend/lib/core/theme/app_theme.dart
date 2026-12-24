import 'package:material_ui/material_ui.dart';
import '../constants/app_constants.dart';

abstract final class AppTheme {
  static const Color _seedColor = Color(0xFF0F766E); // Teal
  static const Color _errorColor = Color(0xFFDC2626);
  static const Color _warningColor = Color(0xFFD97706);
  static const Color _successColor = Color(0xFF15803D);

  static Color get warningColor => _warningColor;
  static Color get successColor => _successColor;
  static Color get errorColor => _errorColor;

  static ThemeData light() {
    final colorScheme = ColorScheme.fromSeed(
      seedColor: _seedColor,
      brightness: Brightness.light,
      error: _errorColor,
    );
    return _buildTheme(colorScheme);
  }

  static ThemeData dark() {
    final colorScheme = ColorScheme.fromSeed(
      seedColor: _seedColor,
      brightness: Brightness.dark,
      error: _errorColor,
    );
    return _buildTheme(colorScheme);
  }

  static ThemeData _buildTheme(ColorScheme colorScheme) {
    final roundedShape = RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(AppConstants.radiusMd),
      side: BorderSide(
        color: colorScheme.outlineVariant,
        width: AppConstants.borderWidth,
      ),
    );

    return ThemeData(
      useMaterial3: true,
      colorScheme: colorScheme,
      cardTheme: CardThemeData(
        elevation: AppConstants.cardElevation,
        shape: roundedShape,
        margin: EdgeInsets.zero,
      ),
      inputDecorationTheme: InputDecorationTheme(
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppConstants.radiusSm),
        ),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: AppConstants.spaceMd,
          vertical: AppConstants.spaceMd,
        ),
      ),
      chipTheme: ChipThemeData(
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppConstants.radiusPill),
        ),
      ),
      snackBarTheme: SnackBarThemeData(
        behavior: SnackBarBehavior.floating,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppConstants.radiusSm),
        ),
      ),
      appBarTheme: AppBarTheme(
        centerTitle: false,
        elevation: AppConstants.cardElevation,
        backgroundColor: colorScheme.surface,
        surfaceTintColor: colorScheme.surfaceTint,
      ),
    );
  }
}
