import '../constants/api_endpoints.dart';
import '../models/models.dart';
import '../network/api_client.dart';

part 'config_repository_chats.dart';

class ConfigRepository with _ConfigRepositoryBatchChats {
  ConfigRepository({required ApiClient apiClient}) : _api = apiClient;

  @override
  final ApiClient _api;

  Future<SystemHealth> getHealth() async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.health);
      return SystemHealth.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  // Categories
  Future<List<CategoryDto>> getCategories() async {
    try {
      final res =
          await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.categories);
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(CategoryDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<CategoryDto> createCategory(CategoryDto category) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.categories,
        data: category.toJson(),
      );
      return CategoryDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<CategoryDto> updateCategory(String id, CategoryDto category) async {
    try {
      final res = await _api.dio.patch<Map<String, dynamic>>(
        ApiEndpoints.categoryById(id),
        data: category.toJson(),
      );
      return CategoryDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> deleteCategory(String id) async {
    try {
      await _api.dio.delete<void>(ApiEndpoints.categoryById(id));
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  // Chats & discovery
  Future<List<ChatDto>> getChats() async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.chats);
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(ChatDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<List<AvailableChatDto>> refreshAvailableChats() async {
    try {
      final res = await _api.dio
          .post<Map<String, dynamic>>(ApiEndpoints.chatsRefresh);
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(AvailableChatDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<ChatDto> createChat({
    required String wahaChatId,
    required String categoryId,
    required String name,
    required int historyDays,
    String? autonomyOverride,
    bool? autoDiscover,
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chats,
        data: {
          'waha_chat_id': wahaChatId,
          'category_id': categoryId,
          'name': name,
          'history_days': historyDays,
          'autonomy_override': autonomyOverride,
          'auto_discover': ?autoDiscover,
        },
      );
      return ChatDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<ChatDto> updateChat(
    String id, {
    String? name,
    String? categoryId,
    int? historyDays,
    String? autonomyOverride,
    List<String>? customNoise,
  }) async {
    try {
      final res = await _api.dio.patch<Map<String, dynamic>>(
        ApiEndpoints.chatById(id),
        data: {
          'name': ?name,
          'category_id': ?categoryId,
          'history_days': ?historyDays,
          'autonomy_override': ?autonomyOverride,
          'custom_noise': ?customNoise,
        },
      );
      return ChatDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> deleteChat(String id) async {
    try {
      await _api.dio.delete<void>(ApiEndpoints.chatById(id));
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> applyDiscovery(
    String chatId, {
    required List<DiscoveryTopicDto> topics,
    required List<String> customNoise,
  }) async {
    try {
      await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chatDiscoveryApply(chatId),
        data: {
          'topics': topics
              .where((t) => t.selected)
              .map((t) => t.toApplyJson())
              .toList(),
          'custom_noise': customNoise,
        },
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<DiscoveryPreviewResultDto> previewDiscovery(
    String chatId, {
    required List<DiscoveryTopicDto> topics,
    required List<String> customNoise,
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chatDiscoveryPreview(chatId),
        data: {
          'topics': topics
              .where((t) => t.selected)
              .map((t) => t.toApplyJson())
              .toList(),
          'custom_noise': customNoise,
        },
      );
      return DiscoveryPreviewResultDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<ChatHistoryInspectDto> getChatHistory(
    String chatId, {
    int limit = 100,
  }) async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(
        ApiEndpoints.chatMessages(chatId),
        queryParameters: {'limit': limit},
      );
      return ChatHistoryInspectDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<SandboxSimulateResultDto> simulateChatSandbox(
    String chatId, {
    String messageText = '',
    bool useLlm = false,
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chatSandboxSimulate(chatId),
        data: {
          'message_text': messageText,
          'use_llm': useLlm,
        },
      );
      return SandboxSimulateResultDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> retryDiscovery(String chatId) async {
    try {
      await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chatDiscoveryRetry(chatId),
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  // Rules
  Future<List<RuleDto>> getRules() async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.rules);
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(RuleDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<RuleDto> createRule(RuleDto rule) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.rules,
        data: rule.toJson(),
      );
      return RuleDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<RuleDto> updateRule(String id, Map<String, dynamic> patch) async {
    try {
      final res = await _api.dio.patch<Map<String, dynamic>>(
        ApiEndpoints.ruleById(id),
        data: patch,
      );
      return RuleDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> deleteRule(String id) async {
    try {
      await _api.dio.delete<void>(ApiEndpoints.ruleById(id));
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<DryRunResult> runDryRun(String ruleId, {required String chatId}) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.ruleDryRun(ruleId),
        data: {'chat_id': chatId},
      );
      return DryRunResult.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  // Settings LLM & Connections
  Future<LlmSettingsDto> getLlmSettings() async {
    try {
      final res =
          await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.settingsLlm);
      return LlmSettingsDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> saveLlmSettings({
    required String provider,
    required String model,
    required String apiKey,
    String baseUrl = '',
  }) async {
    try {
      await _api.dio.put<Map<String, dynamic>>(
        ApiEndpoints.settingsLlm,
        data: {
          'provider': provider,
          'model': model,
          'api_key': apiKey,
          'base_url': baseUrl,
        },
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<LlmTestResult> testLlmConnection() async {
    try {
      final res = await _api.dio
          .post<Map<String, dynamic>>(ApiEndpoints.settingsLlmTest);
      return LlmTestResult.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<List<LlmModelInfoDto>> listLlmModels({
    required String provider,
    required String apiKey,
    String baseUrl = '',
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.settingsLlmModels,
        data: {
          'provider': provider,
          'api_key': apiKey,
          'base_url': baseUrl,
        },
      );
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(LlmModelInfoDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<WahaQrDto> getWahaQr() async {
    try {
      final res =
          await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.wahaQr);
      return WahaQrDto.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<String> getCalendarAuthUrl() async {
    try {
      final res = await _api.dio
          .get<Map<String, dynamic>>(ApiEndpoints.calendarAuthUrl);
      return res.data?['url'] as String? ?? '';
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> registerFcmToken({
    required String token,
    required String platform,
  }) async {
    try {
      await _api.dio.post<void>(
        ApiEndpoints.fcmToken,
        data: {'token': token, 'platform': platform},
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  // Audit & corrections
  Future<List<AuditLogDto>> getAuditLogs({
    bool includeNoise = false,
    String? chatId,
    String? status,
  }) async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(
        ApiEndpoints.audit,
        queryParameters: {
          'include_noise': includeNoise,
          if (chatId != null && chatId.isNotEmpty) 'chat_id': chatId,
          if (status != null && status.isNotEmpty) 'status': status,
        },
      );
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(AuditLogDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<List<CorrectionMemoryDto>> getCorrections() async {
    try {
      final res =
          await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.corrections);
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(CorrectionMemoryDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> deleteCorrection(String id) async {
    try {
      await _api.dio.delete<void>(ApiEndpoints.correctionById(id));
    } catch (e) {
      throw _api.mapError(e);
    }
  }
}
