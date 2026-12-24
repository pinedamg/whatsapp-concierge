import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:whatsapp_concierge/core/models/models.dart';
import 'package:whatsapp_concierge/core/repositories/config_repository.dart';
import 'package:whatsapp_concierge/features/settings/history_validator.dart';
import 'package:whatsapp_concierge/features/settings/settings_cubit.dart';

class _MockConfigRepo extends Mock implements ConfigRepository {}

void main() {
  group('validateHistoryDays', () {
    test('0 and 7 are ok', () {
      expect(validateHistoryDays(0).severity, HistoryValidationSeverity.ok);
      expect(validateHistoryDays(7).severity, HistoryValidationSeverity.ok);
    });

    test('8 to 30 return warning', () {
      final res = validateHistoryDays(8);
      expect(res.severity, HistoryValidationSeverity.warning);
      expect(res.isValid, isTrue);
      expect(
        validateHistoryDays(30).severity,
        HistoryValidationSeverity.warning,
      );
    });

    test('31 and negative return error', () {
      expect(
        validateHistoryDays(31).severity,
        HistoryValidationSeverity.error,
      );
      expect(
        validateHistoryDays(-1).severity,
        HistoryValidationSeverity.error,
      );
    });
  });

  blocTest<SettingsCubit, SettingsState>(
    'runDryRun stores funnel result',
    build: () {
      final repo = _MockConfigRepo();
      when(() => repo.runDryRun('rule-1', chatId: 'chat-1')).thenAnswer(
        (_) async => const DryRunResult(
          funnel: DryRunFunnel(total: 120, noise: 85, passed: 35, matched: 4),
          matches: [DryRunMatch(messageId: 'm1', body: 'cumple', weight: 0.82)],
        ),
      );
      return SettingsCubit(configRepository: repo);
    },
    act: (cubit) => cubit.runDryRun('rule-1', 'chat-1'),
    verify: (cubit) {
      expect(cubit.state.lastDryRun?.funnel.total, 120);
      expect(cubit.state.lastDryRun?.funnel.matched, 4);
      expect(cubit.state.lastDryRunRuleId, 'rule-1');
    },
  );
}
