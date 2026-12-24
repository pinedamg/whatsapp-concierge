import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'core/constants/api_endpoints.dart';
import 'core/constants/app_constants.dart';
import 'core/models/models.dart';
import 'core/network/api_client.dart';
import 'core/network/sse_client.dart';
import 'core/notifications/fcm_service.dart';
import 'core/repositories/config_repository.dart';
import 'core/repositories/dash_repository.dart';
import 'core/router/app_router.dart';
import 'core/storage/auth_storage.dart';
import 'core/theme/app_theme.dart';
import 'core/theme/theme_cubit.dart';
import 'features/audit/audit_cubit.dart';
import 'features/dash/dash_cubit.dart';
import 'features/settings/settings_cubit.dart';

class ConciergeApp extends StatefulWidget {
  const ConciergeApp({
    super.key,
    required this.authStorage,
    required this.themeCubit,
  });

  final AuthStorage authStorage;
  final ThemeCubit themeCubit;

  @override
  State<ConciergeApp> createState() => _ConciergeAppState();
}

class _ConciergeAppState extends State<ConciergeApp> {
  late final ApiClient _apiClient;
  late final ConfigRepository _configRepo;
  late final DashRepository _dashRepo;
  late final DashCubit _dashCubit;
  late final SettingsCubit _settingsCubit;
  late final AuditCubit _auditCubit;
  late final SseClient _sseClient;
  late final FcmService _fcmService;
  late final GoRouter _router;
  final ValueNotifier<SystemHealth?> _healthNotifier = ValueNotifier(null);
  StreamSubscription<SseEvent>? _sseSub;

  @override
  void initState() {
    super.initState();
    _apiClient = ApiClient(
      baseUrlProvider: () => widget.authStorage.baseUrl,
      tokenProvider: () => widget.authStorage.token,
      onUnauthorized: () {
        widget.authStorage.clearCredentials();
      },
    );
    _configRepo = ConfigRepository(apiClient: _apiClient);
    _dashRepo = DashRepository(apiClient: _apiClient);
    _dashCubit = DashCubit(
      dashRepository: _dashRepo,
      configRepository: _configRepo,
    );
    _settingsCubit = SettingsCubit(configRepository: _configRepo);
    _auditCubit = AuditCubit(configRepository: _configRepo);

    _sseClient = SseClient(
      baseUrlProvider: () => widget.authStorage.baseUrl,
      tokenProvider: () => widget.authStorage.token,
    );

    _fcmService = FcmService(
      configRepository: _configRepo,
      onDeepLink: (location) => _router.go(location),
    );

    _router = buildAppRouter(
      authStorage: widget.authStorage,
      configRepository: _configRepo,
      healthNotifier: _healthNotifier,
      onRequestFcm: _fcmService.initialize,
    );

    widget.authStorage.addListener(_onAuthChanged);
    _sseSub = _sseClient.events.listen(_handleSseEvent);
    if (widget.authStorage.isAuthenticated) {
      _startRealtime();
    }
  }

  void _onAuthChanged() {
    if (widget.authStorage.isAuthenticated) {
      _startRealtime();
    } else {
      _sseClient.disconnect();
    }
  }

  void _startRealtime() {
    _sseClient.connect();
    _refreshHealth();
    unawaited(_fcmService.initialize());
  }

  Future<void> _refreshHealth() async {
    try {
      final health = await _configRepo.getHealth();
      _healthNotifier.value = health;
    } catch (_) {
      // Health badge remains in Atención state until reachable.
    }
  }

  void _handleSseEvent(SseEvent event) {
    final data = event.jsonData;
    switch (event.event) {
      case ApiEndpoints.sseApprovalCreated:
      case ApiEndpoints.sseApprovalUpdated:
        _dashCubit.refreshPending();
      case ApiEndpoints.sseThreadCreated:
        final categoryId = data?['category_id'] as String?;
        if (categoryId != null &&
            categoryId == _dashCubit.state.selectedCategoryId) {
          _dashCubit.selectTab(categoryId);
        }
      case ApiEndpoints.sseDiscoveryStatus:
        final chatId = data?['chat_id'] as String?;
        final status = data?['status'] as String?;
        if (chatId != null && status != null) {
          _settingsCubit.updateDiscoveryStatus(chatId, status);
          if (status == 'ready') {
            _settingsCubit.loadAll();
          }
        }
      case ApiEndpoints.sseHealthChanged:
        _refreshHealth();
    }
  }

  @override
  void dispose() {
    widget.authStorage.removeListener(_onAuthChanged);
    _sseSub?.cancel();
    _sseClient.dispose();
    _healthNotifier.dispose();
    _dashCubit.close();
    _settingsCubit.close();
    _auditCubit.close();
    _router.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider.value(value: widget.themeCubit),
        BlocProvider.value(value: _dashCubit),
        BlocProvider.value(value: _settingsCubit),
        BlocProvider.value(value: _auditCubit),
      ],
      child: BlocBuilder<ThemeCubit, ThemeMode>(
        builder: (context, themeMode) {
          return MaterialApp.router(
            title: AppConstants.appName,
            debugShowCheckedModeBanner: false,
            theme: AppTheme.light(),
            darkTheme: AppTheme.dark(),
            themeMode: themeMode,
            routerConfig: _router,
          );
        },
      ),
    );
  }
}
