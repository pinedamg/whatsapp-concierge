import 'package:equatable/equatable.dart';

class ProposedPayloadDto extends Equatable {
  const ProposedPayloadDto({
    this.date = '',
    this.time = '',
    this.location = '',
    this.replyText = '',
    this.calendarEnabled = false,
  });

  final String date;
  final String time;
  final String location;
  final String replyText;
  final bool calendarEnabled;

  factory ProposedPayloadDto.fromJson(Map<String, dynamic> json) =>
      ProposedPayloadDto(
        date: json['date'] as String? ?? '',
        time: json['time'] as String? ?? '',
        location: json['location'] as String? ?? '',
        replyText: json['reply_text'] as String? ?? '',
        calendarEnabled: json['calendar_enabled'] as bool? ?? false,
      );

  ProposedPayloadDto copyWith({
    String? date,
    String? time,
    String? location,
    String? replyText,
    bool? calendarEnabled,
  }) =>
      ProposedPayloadDto(
        date: date ?? this.date,
        time: time ?? this.time,
        location: location ?? this.location,
        replyText: replyText ?? this.replyText,
        calendarEnabled: calendarEnabled ?? this.calendarEnabled,
      );

  Map<String, dynamic> toJson() => {
        'date': date,
        'time': time,
        'location': location,
        'reply_text': replyText,
        'calendar_enabled': calendarEnabled,
      };

  @override
  List<Object?> get props => [date, time, location, replyText, calendarEnabled];
}

class ApprovalCardDto extends Equatable {
  const ApprovalCardDto({
    required this.id,
    required this.threadId,
    this.ruleId,
    this.ruleName = '',
    required this.chatName,
    required this.categoryName,
    required this.title,
    required this.summary,
    required this.status,
    this.fallSafeReason,
    required this.proposedAction,
    required this.proposedPayload,
    required this.confidence,
    this.createdAt,
  });

  final String id;
  final String threadId;
  final String? ruleId;
  final String ruleName;
  final String chatName;
  final String categoryName;
  final String title;
  final String summary;
  final String status;
  final String? fallSafeReason;
  final String proposedAction;
  final ProposedPayloadDto proposedPayload;
  final double confidence;
  final DateTime? createdAt;

  factory ApprovalCardDto.fromJson(Map<String, dynamic> json) {
    final payloadJson = json['proposed_payload'];
    final createdRaw = json['created_at'] as String?;
    return ApprovalCardDto(
      id: json['id'] as String? ?? '',
      threadId: json['thread_id'] as String? ?? '',
      ruleId: json['rule_id'] as String?,
      ruleName: json['rule_name'] as String? ?? '',
      chatName: json['chat_name'] as String? ?? '',
      categoryName: json['category_name'] as String? ?? '',
      title: json['title'] as String? ?? '',
      summary: json['summary'] as String? ?? '',
      status: json['status'] as String? ?? 'pending',
      fallSafeReason: json['fall_safe_reason'] as String?,
      proposedAction: json['proposed_action'] as String? ?? 'none',
      proposedPayload: payloadJson is Map<String, dynamic>
          ? ProposedPayloadDto.fromJson(payloadJson)
          : const ProposedPayloadDto(),
      confidence: (json['confidence'] as num?)?.toDouble() ?? 0,
      createdAt: createdRaw != null ? DateTime.tryParse(createdRaw) : null,
    );
  }

  @override
  List<Object?> get props => [
        id,
        threadId,
        ruleId,
        ruleName,
        chatName,
        categoryName,
        title,
        summary,
        status,
        fallSafeReason,
        proposedAction,
        proposedPayload,
        confidence,
        createdAt,
      ];
}

class ApproveResult extends Equatable {
  const ApproveResult({
    required this.id,
    required this.status,
    this.undoDeadline,
  });

  final String id;
  final String status;
  final DateTime? undoDeadline;

  factory ApproveResult.fromJson(Map<String, dynamic> json) {
    final deadlineRaw = json['undo_deadline'] as String?;
    return ApproveResult(
      id: json['id'] as String? ?? '',
      status: json['status'] as String? ?? 'undo_pending',
      undoDeadline: deadlineRaw != null ? DateTime.tryParse(deadlineRaw) : null,
    );
  }

  @override
  List<Object?> get props => [id, status, undoDeadline];
}

class ThreadCardDto extends Equatable {
  const ThreadCardDto({
    required this.id,
    required this.chatId,
    required this.chatName,
    required this.categoryId,
    required this.title,
    required this.summary,
    required this.status,
    this.executionBadge,
    this.isRead = false,
    this.eventDate,
    this.eventTime,
    this.eventLocation,
    this.calendarEventId,
    required this.createdAt,
  });

  final String id;
  final String chatId;
  final String chatName;
  final String categoryId;
  final String title;
  final String summary;
  final String status;
  final String? executionBadge;
  final bool isRead;
  final String? eventDate;
  final String? eventTime;
  final String? eventLocation;
  final String? calendarEventId;
  final DateTime createdAt;

  factory ThreadCardDto.fromJson(Map<String, dynamic> json) => ThreadCardDto(
        id: json['id'] as String? ?? '',
        chatId: json['chat_id'] as String? ?? '',
        chatName: json['chat_name'] as String? ?? '',
        categoryId: json['category_id'] as String? ?? '',
        title: json['title'] as String? ?? '',
        summary: json['summary'] as String? ?? '',
        status: json['status'] as String? ?? 'summary',
        executionBadge: json['execution_badge'] as String?,
        isRead: json['is_read'] as bool? ?? false,
        eventDate: json['event_date'] as String?,
        eventTime: json['event_time'] as String?,
        eventLocation: json['event_location'] as String?,
        calendarEventId: json['calendar_event_id'] as String?,
        createdAt: DateTime.tryParse(json['created_at'] as String? ?? '') ??
            DateTime.now(),
      );

  ThreadCardDto copyWith({bool? isRead, String? calendarEventId}) =>
      ThreadCardDto(
        id: id,
        chatId: chatId,
        chatName: chatName,
        categoryId: categoryId,
        title: title,
        summary: summary,
        status: status,
        executionBadge: executionBadge,
        isRead: isRead ?? this.isRead,
        eventDate: eventDate,
        eventTime: eventTime,
        eventLocation: eventLocation,
        calendarEventId: calendarEventId ?? this.calendarEventId,
        createdAt: createdAt,
      );

  @override
  List<Object?> get props => [
        id,
        chatId,
        chatName,
        categoryId,
        title,
        summary,
        status,
        executionBadge,
        isRead,
        eventDate,
        eventTime,
        eventLocation,
        calendarEventId,
        createdAt,
      ];
}

class ThreadMessageDto extends Equatable {
  const ThreadMessageDto({
    required this.id,
    this.wahaMessageId = '',
    required this.senderName,
    required this.body,
    this.isKeyMessage = false,
    this.isFromMe = false,
    this.weight = 0,
    required this.timestamp,
  });

  final String id;
  final String wahaMessageId;
  final String senderName;
  final String body;
  final bool isKeyMessage;
  final bool isFromMe;
  final double weight;
  final DateTime timestamp;

  factory ThreadMessageDto.fromJson(Map<String, dynamic> json) =>
      ThreadMessageDto(
        id: json['id'] as String? ?? '',
        wahaMessageId: json['waha_message_id'] as String? ?? '',
        senderName: json['sender_name'] as String? ?? '',
        body: json['body'] as String? ?? '',
        isKeyMessage: json['is_key_message'] as bool? ?? false,
        isFromMe: json['is_from_me'] as bool? ?? false,
        weight: (json['weight'] as num?)?.toDouble() ?? 0,
        timestamp: DateTime.tryParse(json['timestamp'] as String? ?? '') ??
            DateTime.now(),
      );

  @override
  List<Object?> get props => [
        id,
        wahaMessageId,
        senderName,
        body,
        isKeyMessage,
        isFromMe,
        weight,
        timestamp,
      ];
}

class PromotionSuggestionDto extends Equatable {
  const PromotionSuggestionDto({
    required this.ruleId,
    required this.ruleName,
    required this.consecutiveApprovals,
  });

  final String ruleId;
  final String ruleName;
  final int consecutiveApprovals;

  factory PromotionSuggestionDto.fromJson(Map<String, dynamic> json) =>
      PromotionSuggestionDto(
        ruleId: json['rule_id'] as String? ?? '',
        ruleName: json['rule_name'] as String? ?? '',
        consecutiveApprovals: json['consecutive_approvals'] as int? ?? 0,
      );

  @override
  List<Object?> get props => [ruleId, ruleName, consecutiveApprovals];
}

class DashPendingResponse extends Equatable {
  const DashPendingResponse({
    required this.items,
    this.promotionSuggestions = const [],
  });

  final List<ApprovalCardDto> items;
  final List<PromotionSuggestionDto> promotionSuggestions;

  @override
  List<Object?> get props => [items, promotionSuggestions];
}

class ThreadMessagesResult extends Equatable {
  const ThreadMessagesResult({required this.items, this.ruleName = ''});

  final List<ThreadMessageDto> items;
  final String ruleName;

  @override
  List<Object?> get props => [items, ruleName];
}
