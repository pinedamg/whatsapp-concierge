import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../constants/storage_keys.dart';

class ThemeCubit extends Cubit<ThemeMode> {
  ThemeCubit({SharedPreferencesAsync? prefs})
      : _prefs = prefs ?? SharedPreferencesAsync(),
        super(ThemeMode.system);

  final SharedPreferencesAsync _prefs;

  Future<void> load() async {
    final stored = await _prefs.getString(StorageKeys.themeMode);
    emit(_parseMode(stored));
  }

  Future<void> setThemeMode(ThemeMode mode) async {
    emit(mode);
    await _prefs.setString(StorageKeys.themeMode, mode.name);
  }

  ThemeMode _parseMode(String? raw) {
    return switch (raw) {
      'light' => ThemeMode.light,
      'dark' => ThemeMode.dark,
      _ => ThemeMode.system,
    };
  }
}
