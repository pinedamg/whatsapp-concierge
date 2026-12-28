import 'package:equatable/equatable.dart';

class DiscoveryTopicDto extends Equatable {
  const DiscoveryTopicDto({
    required this.name,
    required this.suggestedAction,
    required this.keywords,
    this.requiredFields = const [],
    this.extraInstructions = '',
    this.selected = true,
  });

  final String name;
  final String suggestedAction;
  final List<String> keywords;
  final List<String> requiredFields;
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
        requiredFields: (json['required_fields'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
        extraInstructions: json['extra_instructions'] as String? ?? '',
      );

  Map<String, dynamic> toApplyJson() => {
        'name': name,
        'action': suggestedAction,
        'keywords': keywords,
        'required_fields': requiredFields,
        'extra_instructions': extraInstructions,
      };

  DiscoveryTopicDto copyWith({
    String? name,
    String? suggestedAction,
    List<String>? keywords,
    List<String>? requiredFields,
    String? extraInstructions,
    bool? selected,
  }) =>
      DiscoveryTopicDto(
        name: name ?? this.name,
        suggestedAction: suggestedAction ?? this.suggestedAction,
        keywords: keywords ?? this.keywords,
        requiredFields: requiredFields ?? this.requiredFields,
        extraInstructions: extraInstructions ?? this.extraInstructions,
        selected: selected ?? this.selected,
      );

  @override
  List<Object?> get props => [
        name,
        suggestedAction,
        keywords,
        requiredFields,
        extraInstructions,
        selected,
      ];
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

class DiscoveryPreviewTopicDto extends Equatable {
  const DiscoveryPreviewTopicDto({
    required this.name,
    required this.matchedCount,
    this.conflicts = const [],
  });

  final String name;
  final int matchedCount;
  final List<String> conflicts;

  factory DiscoveryPreviewTopicDto.fromJson(Map<String, dynamic> json) =>
      DiscoveryPreviewTopicDto(
        name: json['name'] as String? ?? '',
        matchedCount: json['matched_count'] as int? ?? 0,
        conflicts: (json['conflicts'] as List<dynamic>? ?? const [])
            .map((e) => e.toString())
            .toList(),
      );

  @override
  List<Object?> get props => [name, matchedCount, conflicts];
}

class DiscoveryPreviewResultDto extends Equatable {
  const DiscoveryPreviewResultDto({
    required this.totalMessages,
    required this.noiseCount,
    this.topics = const [],
  });

  final int totalMessages;
  final int noiseCount;
  final List<DiscoveryPreviewTopicDto> topics;

  factory DiscoveryPreviewResultDto.fromJson(Map<String, dynamic> json) =>
      DiscoveryPreviewResultDto(
        totalMessages: json['total_messages'] as int? ?? 0,
        noiseCount: json['noise_count'] as int? ?? 0,
        topics: (json['topics'] as List<dynamic>? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(DiscoveryPreviewTopicDto.fromJson)
            .toList(),
      );

  @override
  List<Object?> get props => [totalMessages, noiseCount, topics];
}
