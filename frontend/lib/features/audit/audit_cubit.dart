import 'package:equatable/equatable.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/repositories/config_repository.dart';

class AuditState extends Equatable {
  const AuditState({
    this.isLoading = false,
    this.logs = const [],
    this.corrections = const [],
    this.includeNoise = false,
    this.statusFilter = '',
    this.chatIdFilter = '',
    this.chats = const [],
    this.errorMessage,
  });

  final bool isLoading;
  final List<AuditLogDto> logs;
  final List<CorrectionMemoryDto> corrections;
  final bool includeNoise;
  final String statusFilter;
  final String chatIdFilter;
  final List<ChatDto> chats;
  final String? errorMessage;

  AuditState copyWith({
    bool? isLoading,
    List<AuditLogDto>? logs,
    List<CorrectionMemoryDto>? corrections,
    bool? includeNoise,
    String? statusFilter,
    String? chatIdFilter,
    List<ChatDto>? chats,
    String? errorMessage,
    bool clearError = false,
  }) =>
      AuditState(
        isLoading: isLoading ?? this.isLoading,
        logs: logs ?? this.logs,
        corrections: corrections ?? this.corrections,
        includeNoise: includeNoise ?? this.includeNoise,
        statusFilter: statusFilter ?? this.statusFilter,
        chatIdFilter: chatIdFilter ?? this.chatIdFilter,
        chats: chats ?? this.chats,
        errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
      );

  @override
  List<Object?> get props => [
        isLoading,
        logs,
        corrections,
        includeNoise,
        statusFilter,
        chatIdFilter,
        chats,
        errorMessage,
      ];
}

class AuditCubit extends Cubit<AuditState> {
  AuditCubit({required ConfigRepository configRepository})
      : _configRepo = configRepository,
        super(const AuditState());

  final ConfigRepository _configRepo;

  Future<void> loadAll() async {
    emit(state.copyWith(isLoading: true, clearError: true));
    try {
      final results = await Future.wait([
        _configRepo.getAuditLogs(
          includeNoise: state.includeNoise,
          chatId: state.chatIdFilter,
          status: state.statusFilter,
        ),
        _configRepo.getCorrections(),
        _configRepo.getChats(),
      ]);
      emit(state.copyWith(
        isLoading: false,
        logs: results[0] as List<AuditLogDto>,
        corrections: results[1] as List<CorrectionMemoryDto>,
        chats: results[2] as List<ChatDto>,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, errorMessage: _msg(e)));
    }
  }

  Future<void> toggleIncludeNoise(bool value) async {
    emit(state.copyWith(includeNoise: value));
    await loadAll();
  }

  Future<void> setStatusFilter(String status) async {
    emit(state.copyWith(statusFilter: status));
    await loadAll();
  }

  Future<void> setChatFilter(String chatId) async {
    emit(state.copyWith(chatIdFilter: chatId));
    await loadAll();
  }

  Future<void> deleteCorrection(String id) async {
    try {
      await _configRepo.deleteCorrection(id);
      emit(state.copyWith(
        corrections: state.corrections.where((c) => c.id != id).toList(),
      ));
    } catch (e) {
      emit(state.copyWith(errorMessage: _msg(e)));
    }
  }

  String _msg(Object error) {
    if (error is ApiException) return error.message;
    return error.toString();
  }
}
