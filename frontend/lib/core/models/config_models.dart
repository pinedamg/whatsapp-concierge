import 'dart:convert';
import 'package:equatable/equatable.dart';
import '../constants/app_constants.dart';

class CategoryDto extends Equatable {
  const CategoryDto({
    required this.id,
    required this.name,
    required this.autonomyMode,
    this.extraInstructions = '',
  });

  final String id;
  final String name;
  final String autonomyMode;
  final String extraInstructions;

  factory CategoryDto.fromJson(Map<String, dynamic> json) => CategoryDto(
        id: json['id'] as String? ?? '',
        name: json['name'] as String? ?? '',
        autonomyMode: json['autonomy_mode'] as String? ?? 'approval',
        extraInstructions: json['extra_instructions'] as String? ?? '',
      );

  Map<String, dynamic> toJson() => {
        'name': name,
        'autonomy_mode': autonomyMode,
        'extra_instructions': extraInstructions,
      };

  @override
  List<Object?> get props => [id, name, autonomyMode, extraInstructions];
}

class DiscoveryTopicDto extends Equatable {
  const DiscoveryTopicDto({
    required this.name,
    required this.suggestedAction,
    required this.keywords,
    this.extraInstructions = '',
    this.selected = true,
  });

  final String name;
  final String suggestedAction;
  final List<String> keywords;
  final String extraInstructions;
  final bool selected;

  factory DiscoveryTopicDto.fromJson(Map<String, dynamic> json) =>
      DiscoveryTopicDto(
        name: json['name'] as String? ?? '',
        suggestedAction:
            (json['suggested_action'] ?? json['action']) as String? ??
                'approval',
        keywords: (json['keywords'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        extraInstructions: json['extra_instructions'] as String? ?? '',
      );

  Map<String, dynamic> toApplyJson() => {
        'name': name,
        'action': suggestedAction,
        'keywords': keywords,
        'extra_instructions': extraInstructions,
      };

  DiscoveryTopicDto copyWith({
    String? name,
    String? suggestedAction,
    List<String>? keywords,
    String? extraInstructions,
    bool? selected,
  }) =>
      DiscoveryTopicDto(
        name: name ?? this.name,
        suggestedAction: suggestedAction ?? this.suggestedAction,
        keywords: keywords ?? this.keywords,
        extraInstructions: extraInstructions ?? this.extraInstructions,
        selected: selected ?? this.selected,
      );

  @override
  List<Object?> get props =>
      [name, suggestedAction, keywords, extraInstructions, selected];
}

class DiscoveryProposalDto extends Equatable {
  const DiscoveryProposalDto({
    required this.groupSummary,
    required this.topics,
    required this.noiseExamples,
  });

  final String groupSummary;
  final List<DiscoveryTopicDto> topics;
  final List<String> noiseExamples;

  factory DiscoveryProposalDto.fromJson(Map<String, dynamic> json) =>
      DiscoveryProposalDto(
        groupSummary: json['group_summary'] as String? ?? '',
        topics: (json['topics'] as List<dynamic>? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(DiscoveryTopicDto.fromJson)
            .toList(),
        noiseExamples: (json['noise_examples'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
      );

  @override
  List<Object?> get props => [groupSummary, topics, noiseExamples];
}

class ChatDto extends Equatable {
  const ChatDto({
    required this.id,
    required this.wahaChatId,
    required this.categoryId,
    required this.name,
    this.autonomyOverride,
    required this.historyDays,
    this.discoveryStatus = 'idle',
    this.discoveryProposal,
    this.customNoise = const [],
  });

  final String id;
  final String wahaChatId;
  final String categoryId;
  final String name;
  final String? autonomyOverride;
  final int historyDays;
  final String discoveryStatus;
  final DiscoveryProposalDto? discoveryProposal;
  final List<String> customNoise;

  static DiscoveryProposalDto? _parseDiscoveryProposal(dynamic raw) {
    if (raw is Map<String, dynamic>) {
      return DiscoveryProposalDto.fromJson(raw);
    }
    if (raw is String && raw.trim().isNotEmpty) {
      try {
        final decoded = jsonDecode(raw);
        if (decoded is Map<String, dynamic>) {
          return DiscoveryProposalDto.fromJson(decoded);
        }
      } catch (_) {}
    }
    return null;
  }

  factory ChatDto.fromJson(Map<String, dynamic> json) {
    final rawProposal =
        json['discovery_proposal_json'] ?? json['discovery_proposal'];
    return ChatDto(
      id: json['id'] as String? ?? '',
      wahaChatId: json['waha_chat_id'] as String? ?? '',
      categoryId: json['category_id'] as String? ?? '',
      name: json['name'] as String? ?? '',
      autonomyOverride: json['autonomy_override'] as String?,
      historyDays:
          json['history_days'] as int? ?? AppConstants.historyDefaultDays,
      discoveryStatus: json['discovery_status'] as String? ?? 'idle',
      discoveryProposal: _parseDiscoveryProposal(rawProposal),
      customNoise: (json['custom_noise'] as List<dynamic>? ?? const [])
          .map((e) => e.toString())
          .toList(),
    );
  }

  ChatDto copyWith({
    String? discoveryStatus,
    DiscoveryProposalDto? discoveryProposal,
  }) =>
      ChatDto(
        id: id,
        wahaChatId: wahaChatId,
        categoryId: categoryId,
        name: name,
        autonomyOverride: autonomyOverride,
        historyDays: historyDays,
        discoveryStatus: discoveryStatus ?? this.discoveryStatus,
        discoveryProposal: discoveryProposal ?? this.discoveryProposal,
        customNoise: customNoise,
      );

  @override
  List<Object?> get props => [
        id,
        wahaChatId,
        categoryId,
        name,
        autonomyOverride,
        historyDays,
        discoveryStatus,
        discoveryProposal,
        customNoise,
      ];
}

class AvailableChatDto extends Equatable {
  const AvailableChatDto({
    required this.wahaChatId,
    required this.name,
    this.isGroup = false,
    this.avatarUrl = '',
    this.lastMessageAt,
    this.lastMessagePreview = '',
  });

  final String wahaChatId;
  final String name;
  final bool isGroup;
  final String avatarUrl;
  final DateTime? lastMessageAt;
  final String lastMessagePreview;

  factory AvailableChatDto.fromJson(Map<String, dynamic> json) {
    final tsRaw = json['last_message_at'] as String?;
    final id = json['waha_chat_id'] as String? ?? '';
    return AvailableChatDto(
      wahaChatId: id,
      name: json['name'] as String? ?? '',
      isGroup: json['is_group'] as bool? ?? id.endsWith('@g.us'),
      avatarUrl: json['avatar_url'] as String? ?? '',
      lastMessageAt: tsRaw != null ? DateTime.tryParse(tsRaw)?.toLocal() : null,
      lastMessagePreview: json['last_message_preview'] as String? ?? '',
    );
  }

  @override
  List<Object?> get props => [
        wahaChatId,
        name,
        isGroup,
        avatarUrl,
        lastMessageAt,
        lastMessagePreview,
      ];
}

class RuleDto extends Equatable {
  const RuleDto({
    required this.id,
    required this.categoryId,
    required this.name,
    this.enabled = true,
    this.keywords = const [],
    this.regexPatterns = const [],
    this.detectDatetime = false,
    required this.action,
    this.requiredFields = const [],
    this.confidenceThreshold = AppConstants.defaultConfidenceThreshold,
    this.extraInstructions = '',
  });

  final String id;
  final String categoryId;
  final String name;
  final bool enabled;
  final List<String> keywords;
  final List<String> regexPatterns;
  final bool detectDatetime;
  final String action;
  final List<String> requiredFields;
  final double confidenceThreshold;
  final String extraInstructions;

  factory RuleDto.fromJson(Map<String, dynamic> json) => RuleDto(
        id: json['id'] as String? ?? '',
        categoryId: json['category_id'] as String? ?? '',
        name: json['name'] as String? ?? '',
        enabled: json['enabled'] as bool? ?? true,
        keywords: (json['keywords'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        regexPatterns: (json['regex_patterns'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        detectDatetime: json['detect_datetime'] as bool? ?? false,
        action: json['action'] as String? ?? 'approval',
        requiredFields: (json['required_fields'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        confidenceThreshold:
            (json['confidence_threshold'] as num?)?.toDouble() ??
                AppConstants.defaultConfidenceThreshold,
        extraInstructions: json['extra_instructions'] as String? ?? '',
      );

  Map<String, dynamic> toJson() => {
        'category_id': categoryId,
        'name': name,
        'enabled': enabled,
        'keywords': keywords,
        'regex_patterns': regexPatterns,
        'detect_datetime': detectDatetime,
        'action': action,
        'required_fields': requiredFields,
        'confidence_threshold': confidenceThreshold,
        'extra_instructions': extraInstructions,
      };

  @override
  List<Object?> get props => [
        id,
        categoryId,
        name,
        enabled,
        keywords,
        regexPatterns,
        detectDatetime,
        action,
        requiredFields,
        confidenceThreshold,
        extraInstructions,
      ];
}

class DryRunFunnel extends Equatable {
  const DryRunFunnel({
    required this.total,
    required this.noise,
    required this.passed,
    required this.matched,
  });

  final int total;
  final int noise;
  final int passed;
  final int matched;

  factory DryRunFunnel.fromJson(Map<String, dynamic> json) => DryRunFunnel(
        total: json['total'] as int? ?? 0,
        noise: json['noise'] as int? ?? 0,
        passed: json['passed'] as int? ?? 0,
        matched: json['matched'] as int? ?? 0,
      );

  @override
  List<Object?> get props => [total, noise, passed, matched];
}

class DryRunMatch extends Equatable {
  const DryRunMatch({
    required this.messageId,
    required this.body,
    required this.weight,
  });

  final String messageId;
  final String body;
  final double weight;

  factory DryRunMatch.fromJson(Map<String, dynamic> json) => DryRunMatch(
        messageId: json['message_id'] as String? ?? '',
        body: json['body'] as String? ?? '',
        weight: (json['weight'] as num?)?.toDouble() ?? 0,
      );

  @override
  List<Object?> get props => [messageId, body, weight];
}

class DryRunResult extends Equatable {
  const DryRunResult({required this.funnel, required this.matches});

  final DryRunFunnel funnel;
  final List<DryRunMatch> matches;

  factory DryRunResult.fromJson(Map<String, dynamic> json) => DryRunResult(
        funnel: DryRunFunnel.fromJson(
          json['funnel'] as Map<String, dynamic>? ?? const {},
        ),
        matches: (json['matches'] as List<dynamic>? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(DryRunMatch.fromJson)
            .toList(),
      );

  @override
  List<Object?> get props => [funnel, matches];
}

class LlmModelInfoDto extends Equatable {
  const LlmModelInfoDto({
    required this.id,
    required this.displayName,
    this.inputTokenLimit = 0,
    this.outputTokenLimit = 0,
    this.rpm = 0,
    this.tpm = 0,
    this.rpd = 0,
    this.limitsNote = '',
  });

  final String id;
  final String displayName;
  final int inputTokenLimit;
  final int outputTokenLimit;
  final int rpm;
  final int tpm;
  final int rpd;
  final String limitsNote;

  factory LlmModelInfoDto.fromJson(Map<String, dynamic> json) =>
      LlmModelInfoDto(
        id: json['id'] as String? ?? '',
        displayName: json['display_name'] as String? ?? '',
        inputTokenLimit: json['input_token_limit'] as int? ?? 0,
        outputTokenLimit: json['output_token_limit'] as int? ?? 0,
        rpm: json['rpm'] as int? ?? 0,
        tpm: json['tpm'] as int? ?? 0,
        rpd: json['rpd'] as int? ?? 0,
        limitsNote: json['limits_note'] as String? ?? '',
      );

  String get limitsSummary {
    final parts = <String>[];
    if (rpm > 0) parts.add('$rpm RPM');
    if (tpm > 0) parts.add('${(tpm / 1000).round()}K TPM');
    if (rpd > 0) parts.add('$rpd RPD');
    if (parts.isNotEmpty) return parts.join(' · ');
    return limitsNote;
  }

  @override
  List<Object?> get props => [
        id,
        displayName,
        inputTokenLimit,
        outputTokenLimit,
        rpm,
        tpm,
        rpd,
        limitsNote,
      ];
}
