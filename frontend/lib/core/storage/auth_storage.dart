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
    _token = await _secureStorage.read(key: StorageKeys.apiToken);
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
    await _prefs.setString(StorageKeys.baseUrl, normalized);
    await _secureStorage.write(key: StorageKeys.apiToken, value: token.trim());
    _baseUrl = normalized;
    _token = token.trim();
    _initialized = true;
    notifyListeners();
  }

  Future<void> setOnboardingCompleted(bool completed) async {
    await _prefs.setBool(StorageKeys.onboardingCompleted, completed);
    _onboardingCompleted = completed;
    notifyListeners();
  }

  Future<void> clearCredentials() async {
    await _secureStorage.delete(key: StorageKeys.apiToken);
    _token = null;
    notifyListeners();
  }

  String _normalizeBaseUrl(String raw) {
    final trimmed = raw.trim();
    if (trimmed.endsWith('/')) {
      return trimmed.substring(0, trimmed.length - 1);
    }
    return trimmed;
  }
}
