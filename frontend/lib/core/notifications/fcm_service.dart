import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import '../constants/app_constants.dart';
import '../repositories/config_repository.dart';

typedef DeepLinkHandler = void Function(String location);

class FcmService {
  FcmService({
    required ConfigRepository configRepository,
    required this._onDeepLink,
  }) : _configRepo = configRepository;

  final ConfigRepository _configRepo;
  final DeepLinkHandler _onDeepLink;
  final FlutterLocalNotificationsPlugin _localNotifications =
      FlutterLocalNotificationsPlugin();
  bool _initialized = false;

  Future<bool> initialize() async {
    if (kIsWeb) return false;
    if (_initialized) return true;

    try {
      await Firebase.initializeApp();
      final messaging = FirebaseMessaging.instance;
      final settings = await messaging.requestPermission();
      if (settings.authorizationStatus == AuthorizationStatus.denied) {
        return false;
      }

      const androidInit = AndroidInitializationSettings('@mipmap/ic_launcher');
      await _localNotifications.initialize(
        const InitializationSettings(android: androidInit),
        onDidReceiveNotificationResponse: (response) {
          final payload = response.payload;
          if (payload != null && payload.isNotEmpty) {
            _onDeepLink(payload);
          }
        },
      );

      final androidPlugin = _localNotifications
          .resolvePlatformSpecificImplementation<
              AndroidFlutterLocalNotificationsPlugin>();
      await androidPlugin?.createNotificationChannel(
        const AndroidNotificationChannel(
          AppConstants.fcmChannelId,
          AppConstants.fcmChannelName,
          description: AppConstants.fcmChannelDescription,
          importance: Importance.high,
        ),
      );

      final token = await messaging.getToken();
      if (token != null && token.isNotEmpty) {
        await _configRepo.registerFcmToken(token: token, platform: 'android');
      }

      messaging.onTokenRefresh.listen((newToken) {
        _configRepo.registerFcmToken(token: newToken, platform: 'android');
      });

      final initial = await messaging.getInitialMessage();
      if (initial != null) {
        _handleMessageData(initial.data);
      }

      FirebaseMessaging.onMessageOpenedApp.listen((message) {
        _handleMessageData(message.data);
      });

      FirebaseMessaging.onMessage.listen(_showForegroundNotification);

      _initialized = true;
      return true;
    } catch (e) {
      if (kDebugMode) {
        debugPrint('[FCM] Disabled or not configured: $e');
      }
      return false;
    }
  }

  void _handleMessageData(Map<String, dynamic> data) {
    final route = resolveDeepLink(data);
    if (route != null) {
      _onDeepLink(route);
    }
  }

  Future<void> _showForegroundNotification(RemoteMessage message) async {
    if (kIsWeb) return;
    final route = resolveDeepLink(message.data);
    await _localNotifications.show(
      message.hashCode,
      message.notification?.title ?? AppConstants.appName,
      message.notification?.body ?? '',
      const NotificationDetails(
        android: AndroidNotificationDetails(
          AppConstants.fcmChannelId,
          AppConstants.fcmChannelName,
          channelDescription: AppConstants.fcmChannelDescription,
          importance: Importance.high,
          priority: Priority.high,
        ),
      ),
      payload: route,
    );
  }

  static String? resolveDeepLink(Map<String, dynamic> data) {
    final type = data['type'] as String?;
    if (type == AppConstants.fcmTypeApproval) {
      final approvalId = data['approval_id'] as String?;
      if (approvalId != null && approvalId.isNotEmpty) {
        return '${AppConstants.routeDash}?${AppConstants.queryHighlightId}=$approvalId';
      }
      return AppConstants.routeDash;
    }
    if (type == AppConstants.fcmTypeWahaDisconnected) {
      return AppConstants.routeConnections;
    }
    return null;
  }
}
