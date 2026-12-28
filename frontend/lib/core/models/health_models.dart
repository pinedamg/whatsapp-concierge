import 'package:equatable/equatable.dart';

class HealthComponent extends Equatable {
  const HealthComponent({
    required this.status,
    this.session,
    this.provider,
    this.model,
    this.lastWebhookAt,
  });

  final String status;
  final String? session;
  final String? provider;
  final String? model;
  final DateTime? lastWebhookAt;

  factory HealthComponent.fromJson(Map<String, dynamic> json) {
    final lastRaw = json['last_webhook_at'] as String?;
    return HealthComponent(
      status: json['status'] as String? ?? 'unknown',
      session: json['session'] as String?,
      provider: json['provider'] as String?,
      model: json['model'] as String?,
      lastWebhookAt: lastRaw != null ? DateTime.tryParse(lastRaw) : null,
    );
  }

  @override
  List<Object?> get props => [status, session, provider, model, lastWebhookAt];
}

class SystemHealth extends Equatable {
  const SystemHealth({
    required this.waha,
    required this.llm,
    required this.calendar,
    required this.fcm,
  });

  final HealthComponent waha;
  final HealthComponent llm;
  final HealthComponent calendar;
  final HealthComponent fcm;

  bool get isWahaConnected => waha.status == 'connected';
  bool get isLlmOk => llm.status == 'ok';
  bool get isCalendarLinked => calendar.status == 'linked';
  bool get isFcmEnabled => fcm.status == 'enabled';

  bool get hasWarning =>
      isWahaConnected && (!isLlmOk || calendar.status == 'expired');

  factory SystemHealth.fromJson(Map<String, dynamic> json) => SystemHealth(
        waha: HealthComponent.fromJson(
          json['waha'] as Map<String, dynamic>? ?? const {},
        ),
        llm: HealthComponent.fromJson(
          json['llm'] as Map<String, dynamic>? ?? const {},
        ),
        calendar: HealthComponent.fromJson(
          json['calendar'] as Map<String, dynamic>? ?? const {},
        ),
        fcm: HealthComponent.fromJson(
          json['fcm'] as Map<String, dynamic>? ?? const {},
        ),
      );

  SystemHealth copyWith({
    HealthComponent? waha,
    HealthComponent? llm,
    HealthComponent? calendar,
    HealthComponent? fcm,
  }) =>
      SystemHealth(
        waha: waha ?? this.waha,
        llm: llm ?? this.llm,
        calendar: calendar ?? this.calendar,
        fcm: fcm ?? this.fcm,
      );

  @override
  List<Object?> get props => [waha, llm, calendar, fcm];
}

class LlmSettingsDto extends Equatable {
  const LlmSettingsDto({
    required this.provider,
    required this.model,
    this.baseUrl = '',
    this.configured = false,
    this.apiKeyMasked = '',
  });

  final String provider;
  final String model;
  final String baseUrl;
  final bool configured;
  final String apiKeyMasked;

  factory LlmSettingsDto.fromJson(Map<String, dynamic> json) => LlmSettingsDto(
        provider: json['provider'] as String? ?? 'gemini',
        model: json['model'] as String? ?? '',
        baseUrl: json['base_url'] as String? ?? '',
        configured: json['configured'] as bool? ?? false,
        apiKeyMasked: json['api_key_masked'] as String? ?? '',
      );

  @override
  List<Object?> get props => [provider, model, baseUrl, configured, apiKeyMasked];
}

class LlmTestResult extends Equatable {
  const LlmTestResult({required this.ok, required this.latencyMs});

  final bool ok;
  final int latencyMs;

  factory LlmTestResult.fromJson(Map<String, dynamic> json) => LlmTestResult(
        ok: json['ok'] as bool? ?? false,
        latencyMs: json['latency_ms'] as int? ?? 0,
      );

  @override
  List<Object?> get props => [ok, latencyMs];
}

class WahaQrDto extends Equatable {
  const WahaQrDto({
    required this.qrBase64,
    required this.status,
  });

  final String qrBase64;
  final String status;

  bool get isConnected => status == 'connected';

  factory WahaQrDto.fromJson(Map<String, dynamic> json) => WahaQrDto(
        qrBase64: json['qr_base64'] as String? ?? '',
        status: json['status'] as String? ?? 'scan_qr',
      );

  @override
  List<Object?> get props => [qrBase64, status];
}
