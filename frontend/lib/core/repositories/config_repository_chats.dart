part of 'config_repository.dart';

mixin _ConfigRepositoryBatchChats {
  ApiClient get _api;

  Future<BatchCreateChatsResult> createChatsBatch({
    required String categoryId,
    required List<({String wahaChatId, String name})> chats,
    required int historyDays,
    String? autonomyOverride,
    required bool autoDiscover,
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.chatsBatch,
        data: {
          'category_id': categoryId,
          'chats': [
            for (final c in chats)
              {
                'waha_chat_id': c.wahaChatId,
                'name': c.name,
              },
          ],
          'history_days': historyDays,
          'autonomy_override': autonomyOverride,
          'auto_discover': autoDiscover,
        },
      );
      return BatchCreateChatsResult.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }
}
