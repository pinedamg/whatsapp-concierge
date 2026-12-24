abstract final class AppConstants {
  static const String appName = 'WhatsApp Concierge';

  // Responsive breakpoints (px)
  static const double desktopBreakpoint = 600;
  static const double maxContentWidth = 1040;
  static const double editPanelWidth = 420;

  // History limits (days)
  static const int historyDefaultDays = 7;
  static const int historyWarningDays = 7;
  static const int historyMaxDays = 30;
  static const int historyMinDays = 0;

  // Default confidence threshold
  static const double defaultConfidenceThreshold = 0.75;

  // Timing
  static const Duration undoWindowDuration = Duration(seconds: 5);
  static const Duration apiConnectTimeout = Duration(seconds: 15);
  static const Duration apiReceiveTimeout = Duration(seconds: 30);
  static const Duration sseInitialBackoff = Duration(seconds: 1);
  static const Duration sseMaxBackoff = Duration(seconds: 30);
  static const int sseBackoffMultiplier = 2;

  // Spacing & layout
  static const double spaceXs = 4;
  static const double spaceSm = 8;
  static const double spaceMd = 12;
  static const double spaceLg = 16;
  static const double spaceXl = 24;
  static const double spaceXxl = 32;
  static const double radiusSm = 8;
  static const double radiusMd = 12;
  static const double radiusLg = 16;
  static const double radiusPill = 999;
  static const double cardElevation = 0;
  static const double borderWidth = 1;
  static const double highlightBorderWidth = 2;
  static const double qrSize = 220;
  static const double iconSizeSm = 16;
  static const double iconSizeMd = 20;
  static const double iconSizeLg = 28;
  static const double emptyStateIconSize = 48;
  static const double statusDotSize = 10;

  // Notification channel (Android)
  static const String fcmChannelId = 'concierge_alerts';
  static const String fcmChannelName = 'Alertas de Concierge';
  static const String fcmChannelDescription =
      'Notificaciones de aprobaciones pendientes y desconexiones de WhatsApp.';
  static const String fcmTypeApproval = 'approval';
  static const String fcmTypeWahaDisconnected = 'waha_disconnected';

  // Route paths
  static const String routeSetup = '/setup';
  static const String routeOnboarding = '/onboarding';
  static const String routeDash = '/dash';
  static const String routeSettings = '/settings';
  static const String routeConnections = '/settings/connections';
  static const String routeAudit = '/settings/audit';
  static const String queryHighlightId = 'highlightId';
}
