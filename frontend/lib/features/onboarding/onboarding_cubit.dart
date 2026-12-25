import 'dart:async';
import 'package:equatable/equatable.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/repositories/config_repository.dart';

class OnboardingState extends Equatable {
  const OnboardingState({
    this.step = 0,
    this.isBusy = false,
    this.wahaQr,
    this.llmTestOk,
    this.llmLatencyMs,
    this.availableModels = const [],
    this.isLoadingModels = false,
    this.calendarAuthUrl,
    this.fcmEnabled = false,
    this.errorMessage,
    this.infoMessage,
  });

  /// 0: WhatsApp QR, 1: LLM (optional), 2: Google Calendar (optional), 3: FCM (Android only, optional)
  final int step;
  final bool isBusy;
  final WahaQrDto? wahaQr;
  final bool? llmTestOk;
  final int? llmLatencyMs;
  final List<LlmModelInfoDto> availableModels;
  final bool isLoadingModels;
  final String? calendarAuthUrl;
  final bool fcmEnabled;
  final String? errorMessage;
  final String? infoMessage;

  bool get isWahaConnected => wahaQr?.isConnected ?? false;

  OnboardingState copyWith({
    int? step,
    bool? isBusy,
    WahaQrDto? wahaQr,
    bool? llmTestOk,
    int? llmLatencyMs,
    List<LlmModelInfoDto>? availableModels,
    bool? isLoadingModels,
    String? calendarAuthUrl,
    bool? fcmEnabled,
    String? errorMessage,
    bool clearError = false,
    String? infoMessage,
    bool clearInfo = false,
  }) =>
      OnboardingState(
        step: step ?? this.step,
        isBusy: isBusy ?? this.isBusy,
        wahaQr: wahaQr ?? this.wahaQr,
        llmTestOk: llmTestOk ?? this.llmTestOk,
        llmLatencyMs: llmLatencyMs ?? this.llmLatencyMs,
        availableModels: availableModels ?? this.availableModels,
        isLoadingModels: isLoadingModels ?? this.isLoadingModels,
        calendarAuthUrl: calendarAuthUrl ?? this.calendarAuthUrl,
        fcmEnabled: fcmEnabled ?? this.fcmEnabled,
        errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
        infoMessage: clearInfo ? null : (infoMessage ?? this.infoMessage),
      );

  @override
  List<Object?> get props => [
        step,
        isBusy,
        wahaQr,
        llmTestOk,
        llmLatencyMs,
        availableModels,
        isLoadingModels,
        calendarAuthUrl,
        fcmEnabled,
        errorMessage,
        infoMessage,
      ];
}

class OnboardingCubit extends Cubit<OnboardingState> {
  OnboardingCubit({required ConfigRepository configRepository})
      : _configRepo = configRepository,
        super(const OnboardingState());

  final ConfigRepository _configRepo;
  Timer? _pollTimer;
  bool _checkingHealth = false;

  void startQrPolling({Duration interval = const Duration(seconds: 3)}) {
    _pollTimer?.cancel();
    _pollTimer = Timer.periodic(interval, (_) {
      unawaited(_pollWahaConnection());
    });
  }

  void stopQrPolling() {
    _pollTimer?.cancel();
    _pollTimer = null;
  }

  Future<void> _pollWahaConnection() async {
    if (isClosed || state.step != 0 || state.isWahaConnected || _checkingHealth) {
      return;
    }
    _checkingHealth = true;
    try {
      final health = await _configRepo.getHealth();
      if (isClosed) return;
      if (health.waha.status == 'connected') {
        stopQrPolling();
        emit(state.copyWith(
          isBusy: false,
          wahaQr: const WahaQrDto(qrBase64: '', status: 'connected'),
          step: state.step == 0 ? 1 : state.step,
          infoMessage: 'WhatsApp conectado.',
          clearError: true,
        ));
      }
    } catch (_) {
      // Transient health poll failure; next tick will retry.
    } finally {
      _checkingHealth = false;
    }
  }

  Future<void> loadWahaQr({bool autoAdvance = true}) async {
    emit(state.copyWith(isBusy: true, clearError: true));
    try {
      final qr = await _configRepo.getWahaQr();
      if (qr.isConnected) {
        stopQrPolling();
      }
      final nextStep = (autoAdvance && state.step == 0 && qr.isConnected)
          ? 1
          : state.step;
      emit(state.copyWith(
        isBusy: false,
        wahaQr: qr,
        step: nextStep,
        infoMessage: qr.isConnected ? 'WhatsApp conectado.' : null,
      ));
    } catch (e) {
      emit(state.copyWith(isBusy: false, errorMessage: _msg(e)));
    }
  }

  Future<void> loadAvailableModels({
    required String provider,
    required String apiKey,
    String baseUrl = '',
  }) async {
    emit(state.copyWith(
      isLoadingModels: true,
      clearError: true,
      clearInfo: true,
    ));
    try {
      final models = await _configRepo.listLlmModels(
        provider: provider,
        apiKey: apiKey,
        baseUrl: baseUrl,
      );
      emit(state.copyWith(
        isLoadingModels: false,
        availableModels: models,
        infoMessage: 'API Key válida · ${models.length} modelos disponibles',
      ));
    } catch (e) {
      emit(state.copyWith(
        isLoadingModels: false,
        errorMessage: _msg(e),
      ));
    }
  }

  Future<void> saveAndContinueLlm({
    required String provider,
    required String model,
    required String apiKey,
    String baseUrl = '',
  }) async {
    if (state.llmTestOk == true && apiKey.trim().isEmpty) {
      nextStep();
      return;
    }
    emit(state.copyWith(isBusy: true, clearError: true, clearInfo: true));
    try {
      await _configRepo.saveLlmSettings(
        provider: provider,
        model: model,
        apiKey: apiKey,
        baseUrl: baseUrl,
      );
      emit(state.copyWith(
        isBusy: false,
        step: state.step == 1 ? 2 : state.step,
        infoMessage: 'Proveedor de IA guardado.',
      ));
    } catch (e) {
      emit(state.copyWith(isBusy: false, errorMessage: _msg(e)));
    }
  }

  Future<void> saveAndTestLlm({
    required String provider,
    required String model,
    required String apiKey,
    String baseUrl = '',
  }) async {
    emit(state.copyWith(isBusy: true, clearError: true, clearInfo: true));
    try {
      await _configRepo.saveLlmSettings(
        provider: provider,
        model: model,
        apiKey: apiKey,
        baseUrl: baseUrl,
      );
      final test = await _configRepo.testLlmConnection();
      emit(state.copyWith(
        isBusy: false,
        llmTestOk: test.ok,
        llmLatencyMs: test.latencyMs,
        infoMessage: test.ok
            ? 'Conexión exitosa (${test.latencyMs} ms)'
            : 'No se pudo validar el proveedor de IA',
      ));
    } catch (e) {
      emit(state.copyWith(
        isBusy: false,
        llmTestOk: false,
        errorMessage: _msg(e),
      ));
    }
  }

  Future<void> fetchCalendarAuthUrl() async {
    emit(state.copyWith(isBusy: true, clearError: true));
    try {
      final url = await _configRepo.getCalendarAuthUrl();
      emit(state.copyWith(
        isBusy: false,
        calendarAuthUrl: url,
        infoMessage: 'Enlace OAuth listo para vincular Google Calendar.',
      ));
    } catch (e) {
      emit(state.copyWith(isBusy: false, errorMessage: _msg(e)));
    }
  }

  void markFcmEnabled(bool enabled) {
    emit(state.copyWith(fcmEnabled: enabled));
  }

  void nextStep() {
    if (state.step == 0) {
      stopQrPolling();
    }
    if (state.step < 3) {
      emit(state.copyWith(
        step: state.step + 1,
        clearError: true,
        clearInfo: true,
      ));
    }
  }

  void skipStep() => nextStep();

  void goToStep(int target) {
    if (target >= 0 && target <= 3) {
      if (target != 0) {
        stopQrPolling();
      }
      emit(state.copyWith(step: target, clearError: true, clearInfo: true));
    }
  }

  @override
  Future<void> close() {
    stopQrPolling();
    return super.close();
  }

  String _msg(Object error) {
    if (error is ApiException) return error.message;
    return error.toString();
  }
}
