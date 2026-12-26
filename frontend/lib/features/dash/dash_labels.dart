import 'package:intl/intl.dart';

abstract final class DateGrouping {
  static String labelFor(DateTime date, {DateTime? now}) {
    final reference = now ?? DateTime.now();
    final today = DateTime(reference.year, reference.month, reference.day);
    final target = DateTime(date.year, date.month, date.day);
    final diffDays = today.difference(target).inDays;

    if (diffDays <= 0) return 'Hoy';
    if (diffDays == 1) return 'Ayer';
    if (diffDays < 7) return 'Esta semana';
    return DateFormat('dd/MM/yyyy').format(target);
  }
}

abstract final class SpanishLabels {
  static String autonomy(String mode) => switch (mode) {
        'autonomous' => 'Autónomo',
        'approval' => 'Aprobación',
        'summary_only' => 'Solo resumen',
        _ => mode,
      };

  static String fallSafeReason(String? reason) => switch (reason) {
        'low_confidence' => 'Confianza baja',
        'missing_required_field' => 'Faltan datos obligatorios',
        'llm_refusal' => 'IA sin respuesta segura',
        'llm_truncated' => 'Respuesta de IA incompleta',
        'llm_error' => 'Error al consultar la IA',
        'llm_not_configured' => 'IA no configurada',
        'rule_discrepancy' || 'rule_conflict' => 'Conflicto entre reglas',
        'history_import' => 'Historial importado (requiere revisión)',
        'reconnect_backlog' => 'Mensaje acumulado al reconectar',
        'approval_mode' => 'Modo aprobación',
        'calendar_unavailable' => 'Google Calendar no disponible',
        null || '' => 'Requiere revisión',
        _ => reason,
      };

  static String executionBadge(String badge) => switch (badge) {
        'scheduled' => 'Agendado',
        'replied' => 'Respondido',
        'scheduled_and_replied' => 'Agendado y respondido',
        _ => badge,
      };

  static String rejectionReason(String reason) => switch (reason) {
        'not_an_event' => 'No es evento',
        'duplicate' => 'Duplicado',
        'noise' => 'Ruido',
        _ => reason,
      };

  static String proposedAction(String action) => switch (action) {
        'calendar' => 'Agendar en Calendar',
        'reply' => 'Responder en WhatsApp',
        'both' => 'Agendar y responder',
        _ => 'Solo aviso',
      };
}
