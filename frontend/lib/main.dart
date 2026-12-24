import 'package:material_ui/material_ui.dart';
import 'app.dart';
import 'core/storage/auth_storage.dart';
import 'core/theme/theme_cubit.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final authStorage = AuthStorage();
  final themeCubit = ThemeCubit();
  await Future.wait([
    authStorage.load(),
    themeCubit.load(),
  ]);
  runApp(ConciergeApp(authStorage: authStorage, themeCubit: themeCubit));
}
