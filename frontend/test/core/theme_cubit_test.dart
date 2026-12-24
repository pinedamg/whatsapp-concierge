import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:mocktail/mocktail.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:whatsapp_concierge/core/constants/storage_keys.dart';
import 'package:whatsapp_concierge/core/theme/theme_cubit.dart';

class _MockPrefs extends Mock implements SharedPreferencesAsync {}

void main() {
  late _MockPrefs prefs;
  late ThemeCubit cubit;

  setUp(() {
    prefs = _MockPrefs();
    cubit = ThemeCubit(prefs: prefs);
  });

  tearDown(() => cubit.close());

  test('defaults to ThemeMode.system', () {
    expect(cubit.state, ThemeMode.system);
  });

  test('loads persisted dark theme mode', () async {
    when(() => prefs.getString(StorageKeys.themeMode))
        .thenAnswer((_) async => 'dark');
    await cubit.load();
    expect(cubit.state, ThemeMode.dark);
  });

  test('loads persisted light theme mode', () async {
    when(() => prefs.getString(StorageKeys.themeMode))
        .thenAnswer((_) async => 'light');
    await cubit.load();
    expect(cubit.state, ThemeMode.light);
  });

  test('persists theme mode when updated', () async {
    when(() => prefs.setString(StorageKeys.themeMode, 'dark'))
        .thenAnswer((_) async {});
    await cubit.setThemeMode(ThemeMode.dark);
    expect(cubit.state, ThemeMode.dark);
    verify(() => prefs.setString(StorageKeys.themeMode, 'dark')).called(1);
  });
}
