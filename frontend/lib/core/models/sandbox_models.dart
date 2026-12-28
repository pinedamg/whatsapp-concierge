import 'package:equatable/equatable.dart';

class AnnotatedMessageDto extends Equatable {
  const AnnotatedMessageDto({
    required this.id,
    required this.senderName,
    required this.body,
    this.hasImage = false,
    this.ocrText = '',
    this.mediaThumbBase64 = '',
    this.isFromMe = false,
    required this.timestamp,
    this.isNoise = false,
    this.noiseReason = '',
    this.matchedRuleName = '',
    this.score = 0,
    this.wouldTriggerLlm = false,
  });

  final String id;
  final String senderName;
  final String body;
  final bool hasImage;
  final String ocrText;
  final String mediaThumbBase64;
  final bool isFromMe;
  final DateTime timestamp;
  final bool isNoise;
  final String noiseReason;
  final String matchedRuleName;
  final double score;
  final bool wouldTriggerLlm;

  factory AnnotatedMessageDto.fromJson(Map<String, dynamic> json) =>
      AnnotatedMessageDto(
        id: json['id'] as String? ?? '',
        senderName: json['sender_name'] as String? ?? '',
        body: json['body'] as String? ?? '',
        hasImage: json['has_image'] as bool? ?? false,
        ocrText: json['ocr_text'] as String? ?? '',
        mediaThumbBase64: json['media_thumb_base64'] as String? ?? '',
        isFromMe: json['is_from_me'] as bool? ?? false,
        timestamp: DateTime.tryParse(json['timestamp'] as String? ?? '') ??
            DateTime.now(),
        isNoise: json['is_noise'] as bool? ?? false,
        noiseReason: json['noise_reason'] as String? ?? '',
        matchedRuleName: json['matched_rule_name'] as String? ?? '',
        score: (json['score'] as num?)?.toDouble() ?? 0,
        wouldTriggerLlm: json['would_trigger_llm'] as bool? ?? false,
      );

  @override
  List<Object?> get props => [
        id,
        senderName,
        body,
        hasImage,
        ocrText,
        mediaThumbBase64,
        isFromMe,
        timestamp,
        isNoise,
        noiseReason,
        matchedRuleName,
        score,
        wouldTriggerLlm,
      ];
}

class ChatHistoryInspectDto extends Equatable {
  const ChatHistoryInspectDto({
    required this.chatId,
    required this.chatName,
    this.chatAvatarUrl = '',
    required this.categoryName,
    required this.effectiveAutonomy,
    this.customNoise = const [],
    required this.total,
    required this.noiseCount,
    required this.matchedCount,
    this.items = const [],
  });

  final String chatId;
  final String chatName;
  final String chatAvatarUrl;
  final String categoryName;
  final String effectiveAutonomy;
  final List<String> customNoise;
  final int total;
  final int noiseCount;
  final int matchedCount;
  final List<AnnotatedMessageDto> items;

  factory ChatHistoryInspectDto.fromJson(Map<String, dynamic> json) =>
      ChatHistoryInspectDto(
        chatId: json['chat_id'] as String? ?? '',
        chatName: json['chat_name'] as String? ?? '',
        chatAvatarUrl: json['chat_avatar_url'] as String? ?? '',
        categoryName: json['category_name'] as String? ?? '',
        effectiveAutonomy: json['effective_autonomy'] as String? ?? 'approval',
        customNoise: (json['custom_noise'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        total: json['total'] as int? ?? 0,
        noiseCount: json['noise_count'] as int? ?? 0,
        matchedCount: json['matched_count'] as int? ?? 0,
        items: (json['items'] as List<dynamic>? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(AnnotatedMessageDto.fromJson)
            .toList(),
      );

  @override
  List<Object?> get props => [
        chatId,
        chatName,
        chatAvatarUrl,
        categoryName,
        effectiveAutonomy,
        customNoise,
        total,
        noiseCount,
        matchedCount,
        items,
      ];
}

class SandboxPreviewCardDto extends Equatable {
  const SandboxPreviewCardDto({
    required this.title,
    required this.summary,
    this.isEvent = false,
    this.date = '',
    this.time = '',
    this.location = '',
    this.suggestedReply = '',
    this.confidence = 0,
    this.reasoning = '',
    this.proposedAction = 'none',
    this.wouldRequireApproval = false,
  });

  final String title;
  final String summary;
  final bool isEvent;
  final String date;
  final String time;
  final String location;
  final String suggestedReply;
  final double confidence;
  final String reasoning;
  final String proposedAction;
  final bool wouldRequireApproval;

  factory SandboxPreviewCardDto.fromJson(Map<String, dynamic> json) =>
      SandboxPreviewCardDto(
        title: json['title'] as String? ?? '',
        summary: json['summary'] as String? ?? '',
        isEvent: json['is_event'] as bool? ?? false,
        date: json['date'] as String? ?? '',
        time: json['time'] as String? ?? '',
        location: json['location'] as String? ?? '',
        suggestedReply: json['suggested_reply'] as String? ?? '',
        confidence: (json['confidence'] as num?)?.toDouble() ?? 0,
        reasoning: json['reasoning'] as String? ?? '',
        proposedAction: json['proposed_action'] as String? ?? 'none',
        wouldRequireApproval: json['would_require_approval'] as bool? ?? false,
      );

  @override
  List<Object?> get props => [
        title,
        summary,
        isEvent,
        date,
        time,
        location,
        suggestedReply,
        confidence,
        reasoning,
        proposedAction,
        wouldRequireApproval,
      ];
}

class SandboxSimulateResultDto extends Equatable {
  const SandboxSimulateResultDto({
    required this.isNoise,
    required this.noiseReason,
    required this.matchedRuleName,
    required this.score,
    required this.wouldTriggerLlm,
    required this.effectiveAutonomy,
    this.usedMessages = const [],
    this.previewCard,
    this.llmError = '',
  });

  final bool isNoise;
  final String noiseReason;
  final String matchedRuleName;
  final double score;
  final bool wouldTriggerLlm;
  final String effectiveAutonomy;
  final List<String> usedMessages;
  final SandboxPreviewCardDto? previewCard;
  final String llmError;

  factory SandboxSimulateResultDto.fromJson(Map<String, dynamic> json) {
    final previewRaw = json['preview_card'];
    return SandboxSimulateResultDto(
      isNoise: json['is_noise'] as bool? ?? false,
      noiseReason: json['noise_reason'] as String? ?? '',
      matchedRuleName: json['matched_rule_name'] as String? ?? '',
      score: (json['score'] as num?)?.toDouble() ?? 0,
      wouldTriggerLlm: json['would_trigger_llm'] as bool? ?? false,
      effectiveAutonomy: json['effective_autonomy'] as String? ?? 'approval',
      usedMessages: (json['used_messages'] as List<dynamic>? ?? const [])
          .map((e) => e.toString())
          .toList(),
      previewCard: previewRaw is Map<String, dynamic>
          ? SandboxPreviewCardDto.fromJson(previewRaw)
          : null,
      llmError: json['llm_error'] as String? ?? '',
    );
  }

  @override
  List<Object?> get props => [
        isNoise,
        noiseReason,
        matchedRuleName,
        score,
        wouldTriggerLlm,
        effectiveAutonomy,
        usedMessages,
        previewCard,
        llmError,
      ];
}
