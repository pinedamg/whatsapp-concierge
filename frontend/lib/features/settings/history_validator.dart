import 'package:equatable/equatable.dart';
import '../../core/constants/app_constants.dart';

enum HistoryValidationSeverity { ok, warning, error }

class HistoryValidationResult extends Equatable {
  const HistoryValidationResult({
    required this.severity,
    this.message,
  });

  final HistoryValidationSeverity severity;
  final String? message;

  bool get isValid => severity != HistoryValidationSeverity.error;
  bool get isWarning => severity == HistoryValidationSeverity.warning;

  @override
  List<Object?> get props => [severity, message];
}

HistoryValidationResult validateHistoryDays(int days) {
  if (days < AppConstants.historyMinDays || days > AppConstants.historyMaxDays) {
    return const HistoryValidationResult(
      severity: HistoryValidationSeverity.error,
      message: 'El historial debe estar entre 0 y 30 días.',
    );
  }
  if (days > AppConstants.historyWarningDays) {
    return const HistoryValidationResult(
      severity: HistoryValidationSeverity.warning,
      message:
          'Más de 7 días puede demorar el análisis inicial (nunca ejecuta acciones autónomas).',
    );
  }
  return const HistoryValidationResult(severity: HistoryValidationSeverity.ok);
}
