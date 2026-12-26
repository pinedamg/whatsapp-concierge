import 'package:equatable/equatable.dart';
import '../../core/models/models.dart';

class DashState extends Equatable {
  const DashState({
    this.isLoading = false,
    this.pendingApprovals = const [],
    this.promotionSuggestions = const [],
    this.categories = const [],
    this.chats = const [],
    this.rules = const [],
    this.health,
    this.selectedCategoryId,
    this.threads = const [],
    this.unreadOnly = false,
    this.expandedMessages = const {},
    this.expandedRuleNames = const {},
    this.lastUndoCard,
    this.undoConflictMessage,
    this.feedbackMessage,
    this.errorMessage,
    this.highlightedApprovalId,
    this.version = 0,
  });

  final bool isLoading;
  final List<ApprovalCardDto> pendingApprovals;
  final List<PromotionSuggestionDto> promotionSuggestions;
  final List<CategoryDto> categories;
  final List<ChatDto> chats;
  final List<RuleDto> rules;
  final SystemHealth? health;
  /// `null` means the fixed "Pendientes" tab is selected.
  final String? selectedCategoryId;
  final List<ThreadCardDto> threads;
  final bool unreadOnly;
  final Map<String, List<ThreadMessageDto>> expandedMessages;
  final Map<String, String> expandedRuleNames;
  final ApprovalCardDto? lastUndoCard;
  final String? undoConflictMessage;
  final String? feedbackMessage;
  final String? errorMessage;
  final String? highlightedApprovalId;
  final int version;

  int get pendingCount => pendingApprovals.length;

  DashState copyWith({
    bool? isLoading,
    List<ApprovalCardDto>? pendingApprovals,
    List<PromotionSuggestionDto>? promotionSuggestions,
    List<CategoryDto>? categories,
    List<ChatDto>? chats,
    List<RuleDto>? rules,
    SystemHealth? health,
    String? selectedCategoryId,
    bool clearSelectedCategory = false,
    List<ThreadCardDto>? threads,
    bool? unreadOnly,
    Map<String, List<ThreadMessageDto>>? expandedMessages,
    Map<String, String>? expandedRuleNames,
    ApprovalCardDto? lastUndoCard,
    bool clearLastUndoCard = false,
    String? undoConflictMessage,
    bool clearUndoConflict = false,
    String? feedbackMessage,
    bool clearFeedback = false,
    String? errorMessage,
    bool clearError = false,
    String? highlightedApprovalId,
    bool clearHighlight = false,
  }) {
    return DashState(
      isLoading: isLoading ?? this.isLoading,
      pendingApprovals: pendingApprovals ?? this.pendingApprovals,
      promotionSuggestions: promotionSuggestions ?? this.promotionSuggestions,
      categories: categories ?? this.categories,
      chats: chats ?? this.chats,
      rules: rules ?? this.rules,
      health: health ?? this.health,
      selectedCategoryId: clearSelectedCategory
          ? null
          : (selectedCategoryId ?? this.selectedCategoryId),
      threads: threads ?? this.threads,
      unreadOnly: unreadOnly ?? this.unreadOnly,
      expandedMessages: expandedMessages ?? this.expandedMessages,
      expandedRuleNames: expandedRuleNames ?? this.expandedRuleNames,
      lastUndoCard:
          clearLastUndoCard ? null : (lastUndoCard ?? this.lastUndoCard),
      undoConflictMessage: clearUndoConflict
          ? null
          : (undoConflictMessage ?? this.undoConflictMessage),
      feedbackMessage:
          clearFeedback ? null : (feedbackMessage ?? this.feedbackMessage),
      errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
      highlightedApprovalId: clearHighlight
          ? null
          : (highlightedApprovalId ?? this.highlightedApprovalId),
      version: version + 1,
    );
  }

  @override
  List<Object?> get props => [
        isLoading,
        pendingApprovals,
        promotionSuggestions,
        categories,
        chats,
        rules,
        health,
        selectedCategoryId,
        threads,
        unreadOnly,
        expandedMessages,
        expandedRuleNames,
        lastUndoCard,
        undoConflictMessage,
        feedbackMessage,
        errorMessage,
        highlightedApprovalId,
        version,
      ];
}
