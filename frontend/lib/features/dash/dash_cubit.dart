import 'package:flutter_bloc/flutter_bloc.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/repositories/config_repository.dart';
import '../../core/repositories/dash_repository.dart';
import 'dash_state.dart';

class DashCubit extends Cubit<DashState> {
  DashCubit({
    required DashRepository dashRepository,
    required ConfigRepository configRepository,
  })  : _dashRepo = dashRepository,
        _configRepo = configRepository,
        super(const DashState());

  final DashRepository _dashRepo;
  final ConfigRepository _configRepo;

  Future<void> loadInitial({String? highlightId}) async {
    emit(state.copyWith(
      isLoading: true,
      clearError: true,
      highlightedApprovalId: highlightId,
    ));
    try {
      final results = await Future.wait([
        _dashRepo.getPendingApprovals(),
        _configRepo.getCategories(),
      ]);
      final approvals = results[0] as List<ApprovalCardDto>;
      final categories = results[1] as List<CategoryDto>;
      emit(state.copyWith(
        isLoading: false,
        pendingApprovals: _sortWithHighlight(approvals, highlightId),
        categories: categories,
        clearSelectedCategory: highlightId != null,
      ));
    } catch (e) {
      emit(state.copyWith(
        isLoading: false,
        errorMessage: _errorText(e),
      ));
    }
  }

  Future<void> refreshPending({String? highlightId}) async {
    try {
      final approvals = await _dashRepo.getPendingApprovals();
      final effectiveHighlight = highlightId ?? state.highlightedApprovalId;
      emit(state.copyWith(
        pendingApprovals: _sortWithHighlight(approvals, effectiveHighlight),
        highlightedApprovalId: effectiveHighlight,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> selectTab(String? categoryId) async {
    if (categoryId == null) {
      emit(state.copyWith(clearSelectedCategory: true, clearError: true));
      await refreshPending();
      return;
    }
    emit(state.copyWith(
      selectedCategoryId: categoryId,
      isLoading: true,
      clearError: true,
    ));
    try {
      final threads = await _dashRepo.getCategoryThreads(
        categoryId,
        unreadOnly: state.unreadOnly,
      );
      emit(state.copyWith(isLoading: false, threads: threads));
    } catch (e) {
      emit(state.copyWith(isLoading: false, errorMessage: _errorText(e)));
    }
  }

  Future<void> toggleUnreadOnly(bool unreadOnly) async {
    emit(state.copyWith(unreadOnly: unreadOnly));
    final catId = state.selectedCategoryId;
    if (catId != null) {
      await selectTab(catId);
    }
  }

  Future<void> approve(String approvalId) async {
    final index = state.pendingApprovals.indexWhere((a) => a.id == approvalId);
    if (index == -1) return;
    final card = state.pendingApprovals[index];

    try {
      await _dashRepo.approveApproval(approvalId);
      final updated = List<ApprovalCardDto>.from(state.pendingApprovals)
        ..removeAt(index);
      emit(state.copyWith(
        pendingApprovals: updated,
        lastUndoCard: card,
        clearUndoConflict: true,
        clearError: true,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> undo(String approvalId) async {
    final card = state.lastUndoCard;
    try {
      await _dashRepo.undoApproval(approvalId);
      final restored = List<ApprovalCardDto>.from(state.pendingApprovals);
      if (card != null && card.id == approvalId) {
        if (!restored.any((a) => a.id == approvalId)) {
          restored.insert(0, card);
        }
      }
      emit(state.copyWith(
        pendingApprovals: restored,
        clearLastUndoCard: true,
        clearUndoConflict: true,
        feedbackMessage: 'Acción deshecha',
      ));
    } on ApiException catch (e) {
      if (e.statusCode == 409) {
        emit(state.copyWith(
          clearLastUndoCard: true,
          undoConflictMessage:
              'La acción ya se ejecutó y no se puede deshacer.',
        ));
      } else {
        emit(state.copyWith(errorMessage: e.message));
      }
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> editAndApprove(
    String approvalId,
    ProposedPayloadDto payload,
  ) async {
    try {
      await _dashRepo.editAndApproveApproval(approvalId, payload);
      final updated =
          state.pendingApprovals.where((a) => a.id != approvalId).toList();
      emit(state.copyWith(
        pendingApprovals: updated,
        feedbackMessage: 'Cambios guardados y acción aprobada',
        clearError: true,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> reject(String approvalId, {String? reason}) async {
    try {
      await _dashRepo.rejectApproval(approvalId, reason: reason);
      final updated =
          state.pendingApprovals.where((a) => a.id != approvalId).toList();
      emit(state.copyWith(
        pendingApprovals: updated,
        feedbackMessage: 'Tarjeta rechazada',
        clearError: true,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> loadThreadMessages(String threadId) async {
    if (state.expandedMessages.containsKey(threadId)) return;
    try {
      final result = await _dashRepo.getThreadMessages(threadId);
      final messagesMap =
          Map<String, List<ThreadMessageDto>>.from(state.expandedMessages)
            ..[threadId] = result.items;
      final rulesMap = Map<String, String>.from(state.expandedRuleNames)
        ..[threadId] = result.ruleName;
      emit(state.copyWith(
        expandedMessages: messagesMap,
        expandedRuleNames: rulesMap,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> sendQuickReply(
    String threadId, {
    required String text,
    String? replyToMessageId,
  }) async {
    final trimmed = text.trim();
    if (trimmed.isEmpty) return;
    try {
      await _dashRepo.replyToThread(
        threadId,
        text: trimmed,
        replyToMessageId: replyToMessageId,
      );
      emit(state.copyWith(feedbackMessage: 'Respuesta enviada'));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> markThreadRead(String threadId) async {
    try {
      await _dashRepo.markThreadRead(threadId);
      final updated = state.threads
          .map((t) => t.id == threadId ? t.copyWith(isRead: true) : t)
          .toList();
      emit(state.copyWith(
        threads: state.unreadOnly
            ? updated.where((t) => !t.isRead).toList()
            : updated,
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  Future<void> scheduleThread(
    String threadId, {
    required String date,
    required String time,
    required String location,
  }) async {
    try {
      final eventId = await _dashRepo.scheduleThread(
        threadId,
        date: date,
        time: time,
        location: location,
      );
      final updated = state.threads
          .map(
            (t) => t.id == threadId ? t.copyWith(calendarEventId: eventId) : t,
          )
          .toList();
      emit(state.copyWith(
        threads: updated,
        feedbackMessage: 'Evento agendado en Google Calendar',
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _errorText(e)));
    }
  }

  void clearTransientMessages() {
    emit(state.copyWith(
      clearFeedback: true,
      clearError: true,
      clearUndoConflict: true,
    ));
  }

  List<ApprovalCardDto> _sortWithHighlight(
    List<ApprovalCardDto> list,
    String? highlightId,
  ) {
    if (highlightId == null || highlightId.isEmpty) return list;
    final copy = List<ApprovalCardDto>.from(list);
    copy.sort((a, b) {
      if (a.id == highlightId) return -1;
      if (b.id == highlightId) return 1;
      return 0;
    });
    return copy;
  }

  String _errorText(Object error) {
    if (error is ApiException) return error.message;
    return error.toString();
  }
}
