import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../constants/storage_keys.dart';

class AuthStorage extends ChangeNotifier {
  AuthStorage({
    FlutterSecureStorage? secureStorage,
    SharedPreferencesAsync? prefs,
  })  : _secureStorage = secureStorage ?? const FlutterSecureStorage(),
        _prefs = prefs ?? SharedPreferencesAsync();

  final FlutterSecureStorage _secureStorage;
  final SharedPreferencesAsync _prefs;

  String? _baseUrl;
  String? _token;
  bool _onboardingCompleted = false;
  bool _initialized = false;

  String? get baseUrl => _baseUrl;
  String? get token => _token;
  bool get onboardingCompleted => _onboardingCompleted;
  bool get isInitialized => _initialized;
  bool get isAuthenticated =>
      _baseUrl != null &&
      _baseUrl!.trim().isNotEmpty &&
      _token != null &&
      _token!.trim().isNotEmpty;

  Future<void> load() async {
    _baseUrl = await _prefs.getString(StorageKeys.baseUrl);
    _token = await _readToken();
    _onboardingCompleted =
        await _prefs.getBool(StorageKeys.onboardingCompleted) ?? false;
    _initialized = true;
    notifyListeners();
  }

  Future<void> saveCredentials({
    required String baseUrl,
    required String token,
  }) async {
    final normalized = _normalizeBaseUrl(baseUrl);
    final trimmedToken = token.trim();
    await _prefs.setString(StorageKeys.baseUrl, normalized);
    await _writeToken(trimmedToken);
    _baseUrl = normalized;
    _token = trimmedToken;
    _initialized = true;
    notifyListeners();
  }

  Future<void> setOnboardingCompleted(bool completed) async {
    await _prefs.setBool(StorageKeys.onboardingCompleted, completed);
    _onboardingCompleted = completed;
    notifyListeners();
  }

  Future<void> clearCredentials() async {
    try {
      await _secureStorage.delete(key: StorageKeys.apiToken);
    } catch (_) {
      // Fallback below handles non-secure HTTP Web origins where crypto.subtle is unavailable.
    }
    await _prefs.remove(StorageKeys.apiToken);
    _token = null;
    notifyListeners();
  }

  Future<String?> _readToken() async {
    try {
      final secure = await _secureStorage.read(key: StorageKeys.apiToken);
      if (secure != null && secure.isNotEmpty) return secure;
    } catch (_) {
      // Web Crypto API (crypto.subtle) is unavailable on plain HTTP LAN origins.
    }
    return _prefs.getString(StorageKeys.apiToken);
  }

  Future<void> _writeToken(String token) async {
    try {
      await _secureStorage.write(key: StorageKeys.apiToken, value: token);
      return;
    } catch (_) {
      // Fallback to SharedPreferencesAsync on plain HTTP LAN origins.
    }
    await _prefs.setString(StorageKeys.apiToken, token);
  }

  String _normalizeBaseUrl(String raw) {
    final trimmed = raw.trim();
    if (trimmed.endsWith('/')) {
      return trimmed.substring(0, trimmed.length - 1);
    }
    return trimmed;
  }
}
