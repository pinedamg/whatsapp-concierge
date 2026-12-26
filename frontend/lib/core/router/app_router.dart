import 'package:flutter/foundation.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import '../../features/audit/audit_page.dart';
import '../../features/dash/dash_page.dart';
import '../../features/onboarding/connections_page.dart';
import '../../features/onboarding/onboarding_cubit.dart';
import '../../features/onboarding/onboarding_page.dart';
import '../../features/onboarding/server_setup_page.dart';
import '../../features/settings/chat_inspector_page.dart';
import '../../features/settings/settings_page.dart';
import '../constants/app_constants.dart';
import '../models/models.dart';
import '../repositories/config_repository.dart';
import '../storage/auth_storage.dart';
import '../widgets/app_shell.dart';

GoRouter buildAppRouter({
  required AuthStorage authStorage,
  required ConfigRepository configRepository,
  required ValueNotifier<SystemHealth?> healthNotifier,
  required Future<bool> Function() onRequestFcm,
}) {
  return GoRouter(
    initialLocation: AppConstants.routeDash,
    refreshListenable: authStorage,
    redirect: (context, state) {
      if (!authStorage.isInitialized) return null;
      final location = state.matchedLocation;
      final isSetup = location == AppConstants.routeSetup;
      final isOnboarding = location == AppConstants.routeOnboarding;

      if (!authStorage.isAuthenticated) {
        return isSetup ? null : AppConstants.routeSetup;
      }
      if (!authStorage.onboardingCompleted && !isOnboarding) {
        return AppConstants.routeOnboarding;
      }
      if (authStorage.isAuthenticated &&
          authStorage.onboardingCompleted &&
          isSetup) {
        return AppConstants.routeDash;
      }
      return null;
    },
    routes: [
      GoRoute(
        path: AppConstants.routeSetup,
        builder: (context, state) => ServerSetupPage(
          authStorage: authStorage,
          onConfigured: () => context.go(AppConstants.routeOnboarding),
        ),
      ),
      GoRoute(
        path: AppConstants.routeOnboarding,
        builder: (context, state) => BlocProvider(
          create: (_) => OnboardingCubit(configRepository: configRepository),
          child: OnboardingPage(
            authStorage: authStorage,
            onFinish: () => context.go(AppConstants.routeSettings),
            onRequestFcm: onRequestFcm,
          ),
        ),
      ),
      ShellRoute(
        builder: (context, state, child) => AppShell(
          currentLocation: state.matchedLocation,
          healthNotifier: healthNotifier,
          child: child,
        ),
        routes: [
          GoRoute(
            path: AppConstants.routeDash,
            builder: (context, state) => DashPage(
              highlightId: state.uri.queryParameters[AppConstants.queryHighlightId],
            ),
          ),
          GoRoute(
            path: AppConstants.routeSettings,
            builder: (context, state) => const SettingsPage(),
          ),
          GoRoute(
            path: '/settings/chats/:id/inspector',
            builder: (context, state) => ChatInspectorPage(
              chatId: state.pathParameters['id'] ?? '',
              configRepository: configRepository,
            ),
          ),
          GoRoute(
            path: AppConstants.routeConnections,
            builder: (context, state) => ConnectionsPage(
              configRepository: configRepository,
            ),
          ),
          GoRoute(
            path: AppConstants.routeAudit,
            builder: (context, state) => const AuditPage(),
          ),
        ],
      ),
    ],
  );
}
