import 'package:equatable/equatable.dart';

class AuditLogDto extends Equatable {
  const AuditLogDto({
    required this.id,
    required this.traceId,
    this.chatId,
    this.ruleId,
    required this.pipelineLevel,
    required this.status,
    required this.payloadJson,
    this.ocrText,
    this.weightsJson,
    this.confidence,
    this.llmOutputJson,
    this.actionTaken,
    this.errorMessage,
    required this.createdAt,
  });

  final String id;
  final String traceId;
  final String? chatId;
  final String? ruleId;
  final int pipelineLevel;
  final String status;
  final String payloadJson;
  final String? ocrText;
  final String? weightsJson;
  final double? confidence;
  final String? llmOutputJson;
  final String? actionTaken;
  final String? errorMessage;
  final DateTime createdAt;

  factory AuditLogDto.fromJson(Map<String, dynamic> json) => AuditLogDto(
        id: json['id'] as String? ?? '',
        traceId: json['trace_id'] as String? ?? '',
        chatId: json['chat_id'] as String?,
        ruleId: json['rule_id'] as String?,
        pipelineLevel: json['pipeline_level'] as int? ?? 0,
        status: json['status'] as String? ?? '',
        payloadJson: json['payload_json'] as String? ?? '{}',
        ocrText: json['ocr_text'] as String?,
        weightsJson: json['weights_json'] as String?,
        confidence: (json['confidence'] as num?)?.toDouble(),
        llmOutputJson: json['llm_output_json'] as String?,
        actionTaken: json['action_taken'] as String?,
        errorMessage: json['error_message'] as String?,
        createdAt: DateTime.tryParse(json['created_at'] as String? ?? '') ??
            DateTime.now(),
      );

  @override
  List<Object?> get props => [
        id,
        traceId,
        chatId,
        ruleId,
        pipelineLevel,
        status,
        payloadJson,
        ocrText,
        weightsJson,
        confidence,
        llmOutputJson,
        actionTaken,
        errorMessage,
        createdAt,
      ];
}

class CorrectionMemoryDto extends Equatable {
  const CorrectionMemoryDto({
    required this.id,
    this.categoryId,
    this.ruleId,
    required this.kind,
    required this.beforeJson,
    this.afterJson,
    this.rejectionReason,
    required this.createdAt,
  });

  final String id;
  final String? categoryId;
  final String? ruleId;
  final String kind;
  final String beforeJson;
  final String? afterJson;
  final String? rejectionReason;
  final DateTime createdAt;

  factory CorrectionMemoryDto.fromJson(Map<String, dynamic> json) =>
      CorrectionMemoryDto(
        id: json['id'] as String? ?? '',
        categoryId: json['category_id'] as String?,
        ruleId: json['rule_id'] as String?,
        kind: json['kind'] as String? ?? 'edit',
        beforeJson: json['before_json'] as String? ?? '{}',
        afterJson: json['after_json'] as String?,
        rejectionReason: json['rejection_reason'] as String?,
        createdAt: DateTime.tryParse(json['created_at'] as String? ?? '') ??
            DateTime.now(),
      );

  @override
  List<Object?> get props => [
        id,
        categoryId,
        ruleId,
        kind,
        beforeJson,
        afterJson,
        rejectionReason,
        createdAt,
      ];
}
