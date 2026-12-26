import 'package:equatable/equatable.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/repositories/config_repository.dart';
import 'history_validator.dart';

class SettingsState extends Equatable {
  const SettingsState({
    this.isLoading = false,
    this.categories = const [],
    this.chats = const [],
    this.availableChats = const [],
    this.rules = const [],
    this.lastDryRun,
    this.lastDryRunRuleId,
    this.feedbackMessage,
    this.errorMessage,
    this.version = 0,
  });

  final bool isLoading;
  final List<CategoryDto> categories;
  final List<ChatDto> chats;
  final List<AvailableChatDto> availableChats;
  final List<RuleDto> rules;
  final DryRunResult? lastDryRun;
  final String? lastDryRunRuleId;
  final String? feedbackMessage;
  final String? errorMessage;
  final int version;

  SettingsState copyWith({
    bool? isLoading,
    List<CategoryDto>? categories,
    List<ChatDto>? chats,
    List<AvailableChatDto>? availableChats,
    List<RuleDto>? rules,
    DryRunResult? lastDryRun,
    String? lastDryRunRuleId,
    String? feedbackMessage,
    bool clearFeedback = false,
    String? errorMessage,
    bool clearError = false,
  }) =>
      SettingsState(
        isLoading: isLoading ?? this.isLoading,
        categories: categories ?? this.categories,
        chats: chats ?? this.chats,
        availableChats: availableChats ?? this.availableChats,
        rules: rules ?? this.rules,
        lastDryRun: lastDryRun ?? this.lastDryRun,
        lastDryRunRuleId: lastDryRunRuleId ?? this.lastDryRunRuleId,
        feedbackMessage:
            clearFeedback ? null : (feedbackMessage ?? this.feedbackMessage),
        errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
        version: version + 1,
      );

  @override
  List<Object?> get props => [
        isLoading,
        categories,
        chats,
        availableChats,
        rules,
        lastDryRun,
        lastDryRunRuleId,
        feedbackMessage,
        errorMessage,
        version,
      ];
}

class SettingsCubit extends Cubit<SettingsState> {
  SettingsCubit({required ConfigRepository configRepository})
      : _configRepo = configRepository,
        super(const SettingsState());

  final ConfigRepository _configRepo;

  Future<void> loadAll() async {
    emit(state.copyWith(isLoading: true, clearError: true));
    try {
      final results = await Future.wait([
        _configRepo.getCategories(),
        _configRepo.getChats(),
        _configRepo.getRules(),
      ]);
      emit(state.copyWith(
        isLoading: false,
        categories: results[0] as List<CategoryDto>,
        chats: results[1] as List<ChatDto>,
        rules: results[2] as List<RuleDto>,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, errorMessage: _msg(e)));
    }
  }

  Future<void> createCategory({
    required String name,
    required String autonomyMode,
    String extraInstructions = '',
  }) async {
    try {
      await _configRepo.createCategory(
        CategoryDto(
          id: '',
          name: name.trim(),
          autonomyMode: autonomyMode,
          extraInstructions: extraInstructions.trim(),
        ),
      );
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> updateCategory({
    required String id,
    required String name,
    required String autonomyMode,
    String extraInstructions = '',
  }) async {
    try {
      await _configRepo.updateCategory(
        id,
        CategoryDto(
          id: id,
          name: name.trim(),
          autonomyMode: autonomyMode,
          extraInstructions: extraInstructions.trim(),
        ),
      );
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> deleteCategory(String id) async {
    try {
      await _configRepo.deleteCategory(id);
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> refreshAvailableChats() async {
    try {
      final list = await _configRepo.refreshAvailableChats();
      emit(state.copyWith(
        availableChats: list,
        feedbackMessage: '${list.length} chats disponibles',
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> addChat({
    required String wahaChatId,
    required String categoryId,
    required String name,
    required int historyDays,
    String? autonomyOverride,
    bool autoDiscover = true,
  }) async {
    final validation = validateHistoryDays(historyDays);
    if (!validation.isValid) {
      emit(state.copyWith(errorMessage: validation.message));
      return;
    }
    try {
      await _configRepo.createChat(
        wahaChatId: wahaChatId,
        categoryId: categoryId,
        name: name,
        historyDays: historyDays,
        autonomyOverride: autonomyOverride,
        autoDiscover: autoDiscover,
      );
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> addChatsBatch({
    required String categoryId,
    required List<({String wahaChatId, String name})> chats,
    required int historyDays,
    String? autonomyOverride,
    required bool autoDiscover,
  }) async {
    final validation = validateHistoryDays(historyDays);
    if (!validation.isValid) {
      emit(state.copyWith(errorMessage: validation.message));
      return;
    }
    try {
      final res = await _configRepo.createChatsBatch(
        categoryId: categoryId,
        chats: chats,
        historyDays: historyDays,
        autonomyOverride: autonomyOverride,
        autoDiscover: autoDiscover,
      );
      await loadAll();
      final createdCount = res.created.length;
      final skippedCount = res.skipped.length;
      final base = createdCount == 1
          ? '1 chat agregado'
          : '$createdCount chats agregados';
      final feedback = skippedCount > 0
          ? '$base ($skippedCount omitidos por estar ya agregados)'
          : base;
      emit(state.copyWith(feedbackMessage: feedback));
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> updateChat({
    required String id,
    required String name,
    required String categoryId,
    required int historyDays,
    String? autonomyOverride,
  }) async {
    final validation = validateHistoryDays(historyDays);
    if (!validation.isValid) {
      emit(state.copyWith(errorMessage: validation.message));
      return;
    }
    try {
      await _configRepo.updateChat(
        id,
        name: name.trim(),
        categoryId: categoryId,
        historyDays: historyDays,
        autonomyOverride: autonomyOverride,
      );
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> deleteChat(String id) async {
    try {
      await _configRepo.deleteChat(id);
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  void updateDiscoveryStatus(String chatId, String status) {
    final updated = state.chats
        .map((c) => c.id == chatId ? c.copyWith(discoveryStatus: status) : c)
        .toList();
    emit(state.copyWith(chats: updated));
  }

  Future<void> applyDiscovery({
    required String chatId,
    required List<DiscoveryTopicDto> topics,
    required List<String> customNoise,
  }) async {
    try {
      await _configRepo.applyDiscovery(
        chatId,
        topics: topics,
        customNoise: customNoise,
      );
      emit(state.copyWith(
        feedbackMessage: 'Descubrimiento aplicado',
      ));
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> retryDiscovery(String chatId) async {
    try {
      updateDiscoveryStatus(chatId, 'analyzing');
      await _configRepo.retryDiscovery(chatId);
      emit(state.copyWith(feedbackMessage: 'Analizando historial del chat...'));
    } catch (e) {
      updateDiscoveryStatus(chatId, 'failed');
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<DiscoveryPreviewResultDto?> previewDiscovery({
    required String chatId,
    required List<DiscoveryTopicDto> topics,
    required List<String> customNoise,
  }) async {
    try {
      return await _configRepo.previewDiscovery(
        chatId,
        topics: topics,
        customNoise: customNoise,
      );
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
      return null;
    }
  }

  Future<void> createRule(RuleDto rule) async {
    try {
      await _configRepo.createRule(rule);
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> updateRule(String id, RuleDto rule) async {
    try {
      await _configRepo.updateRule(id, rule.toJson());
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> deleteRule(String id) async {
    try {
      await _configRepo.deleteRule(id);
      await loadAll();
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  Future<void> runDryRun(String ruleId, String chatId) async {
    try {
      final result = await _configRepo.runDryRun(ruleId, chatId: chatId);
      emit(state.copyWith(
        lastDryRun: result,
        lastDryRunRuleId: ruleId,
        clearError: true,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  void clearMessages() {
    emit(state.copyWith(clearFeedback: true, clearError: true));
  }

  String _msg(Object error) {
    if (error is ApiException) return error.message;
    return error.toString();
  }
}
