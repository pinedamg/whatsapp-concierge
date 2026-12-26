import '../constants/api_endpoints.dart';
import '../models/models.dart';
import '../network/api_client.dart';

class DashRepository {
  DashRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  Future<DashPendingResponse> getPendingApprovalsWithSuggestions() async {
    try {
      final res =
          await _api.dio.get<Map<String, dynamic>>(ApiEndpoints.dashPending);
      final items = (res.data?['items'] as List<dynamic>? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(ApprovalCardDto.fromJson)
          .toList();
      final promotions =
          (res.data?['promotion_suggestions'] as List<dynamic>? ?? const [])
              .whereType<Map<String, dynamic>>()
              .map(PromotionSuggestionDto.fromJson)
              .toList();
      return DashPendingResponse(
        items: items,
        promotionSuggestions: promotions,
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<List<ApprovalCardDto>> getPendingApprovals() async {
    final res = await getPendingApprovalsWithSuggestions();
    return res.items;
  }

  Future<ApproveResult> approveApproval(String id) async {
    try {
      final res = await _api.dio
          .post<Map<String, dynamic>>(ApiEndpoints.approvalApprove(id));
      return ApproveResult.fromJson(res.data ?? const {});
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> undoApproval(String id) async {
    try {
      await _api.dio.post<Map<String, dynamic>>(ApiEndpoints.approvalUndo(id));
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> editAndApproveApproval(
    String id,
    ProposedPayloadDto payload,
  ) async {
    try {
      await _api.dio.patch<Map<String, dynamic>>(
        ApiEndpoints.approvalPatch(id),
        data: payload.toJson(),
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> rejectApproval(String id, {String? reason}) async {
    try {
      await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.approvalReject(id),
        data: reason != null ? {'reason': reason} : <String, dynamic>{},
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<List<ThreadCardDto>> getCategoryThreads(
    String categoryId, {
    bool unreadOnly = false,
  }) async {
    try {
      final res = await _api.dio.get<Map<String, dynamic>>(
        ApiEndpoints.categoryThreads(categoryId),
        queryParameters: {'unread_only': unreadOnly},
      );
      final items = res.data?['items'] as List<dynamic>? ?? const [];
      return items
          .whereType<Map<String, dynamic>>()
          .map(ThreadCardDto.fromJson)
          .toList();
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<ThreadMessagesResult> getThreadMessages(String threadId) async {
    try {
      final res = await _api.dio
          .get<Map<String, dynamic>>(ApiEndpoints.threadMessages(threadId));
      final items = (res.data?['items'] as List<dynamic>? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(ThreadMessageDto.fromJson)
          .toList();
      final ruleName = res.data?['rule_name'] as String? ?? '';
      return ThreadMessagesResult(items: items, ruleName: ruleName);
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> replyToThread(
    String threadId, {
    required String text,
    String? replyToMessageId,
  }) async {
    try {
      await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.threadReply(threadId),
        data: {
          'text': text,
          'reply_to_message_id': ?replyToMessageId,
        },
      );
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<void> markThreadRead(String threadId) async {
    try {
      await _api.dio.post<void>(ApiEndpoints.threadRead(threadId));
    } catch (e) {
      throw _api.mapError(e);
    }
  }

  Future<String> scheduleThread(
    String threadId, {
    required String date,
    required String time,
    required String location,
  }) async {
    try {
      final res = await _api.dio.post<Map<String, dynamic>>(
        ApiEndpoints.threadSchedule(threadId),
        data: {'date': date, 'time': time, 'location': location},
      );
      return res.data?['calendar_event_id'] as String? ?? '';
    } catch (e) {
      throw _api.mapError(e);
    }
  }
}
