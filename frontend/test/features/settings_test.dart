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

  group('ChatDto.fromJson discovery proposal parsing', () {
    test('parses discovery_proposal_json string', () {
      final dto = ChatDto.fromJson({
        'id': 'c1',
        'waha_chat_id': '123@g.us',
        'category_id': 'cat1',
        'name': 'Padel San Ramon',
        'history_days': 10,
        'discovery_status': 'ready',
        'discovery_proposal_json':
            '{"group_summary":"Partidos","topics":[{"name":"Reserva","suggested_action":"autonomous","keywords":["cancha"],"extra_instructions":"Extra"}],"noise_examples":["ok"]}',
      });
      expect(dto.discoveryProposal, isNotNull);
      expect(dto.discoveryProposal!.groupSummary, 'Partidos');
      expect(dto.discoveryProposal!.topics.length, 1);
      expect(dto.discoveryProposal!.topics.first.name, 'Reserva');
      expect(dto.discoveryProposal!.topics.first.suggestedAction, 'autonomous');
      expect(dto.discoveryProposal!.noiseExamples, ['ok']);
    });

    test('parses discovery_proposal map fallback', () {
      final dto = ChatDto.fromJson({
        'id': 'c2',
        'discovery_status': 'ready',
        'discovery_proposal': {
          'group_summary': 'Map summary',
          'topics': [],
          'noise_examples': ['hola'],
        },
      });
      expect(dto.discoveryProposal, isNotNull);
      expect(dto.discoveryProposal!.groupSummary, 'Map summary');
      expect(dto.discoveryProposal!.noiseExamples, ['hola']);
    });

    test('returns null on null, empty string, or invalid JSON', () {
      for (final raw in [null, '', '   ', '{invalid']) {
        final dto = ChatDto.fromJson({
          'id': 'c3',
          'discovery_status': 'ready',
          'discovery_proposal_json': raw,
        });
        expect(dto.discoveryProposal, isNull);
      }
    });
  });

  group('SettingsCubit.addChatsBatch', () {
    ChatDto chat(String id, String wahaId) => ChatDto(
          id: id,
          wahaChatId: wahaId,
          categoryId: 'cat-1',
          name: 'Chat $id',
          historyDays: 7,
        );

    blocTest<SettingsCubit, SettingsState>(
      'creates 3 chats, reloads, and emits feedback',
      build: () {
        final repo = _MockConfigRepo();
        when(() => repo.getCategories()).thenAnswer((_) async => const []);
        when(() => repo.getChats()).thenAnswer((_) async => const []);
        when(() => repo.getRules()).thenAnswer((_) async => const []);
        when(
          () => repo.createChatsBatch(
            categoryId: 'cat-1',
            chats: any(named: 'chats'),
            historyDays: 7,
            autonomyOverride: null,
            autoDiscover: true,
          ),
        ).thenAnswer(
          (_) async => BatchCreateChatsResult(
            created: [
              chat('1', '1@g.us'),
              chat('2', '2@g.us'),
              chat('3', '3@g.us'),
            ],
            skipped: const [],
            discoveryEnqueued: 3,
          ),
        );
        return SettingsCubit(configRepository: repo);
      },
      act: (cubit) => cubit.addChatsBatch(
        categoryId: 'cat-1',
        chats: const [
          (wahaChatId: '1@g.us', name: 'Chat 1'),
          (wahaChatId: '2@g.us', name: 'Chat 2'),
          (wahaChatId: '3@g.us', name: 'Chat 3'),
        ],
        historyDays: 7,
        autoDiscover: true,
      ),
      verify: (cubit) {
        expect(cubit.state.feedbackMessage, '3 chats agregados');
        expect(cubit.state.errorMessage, isNull);
      },
    );

    blocTest<SettingsCubit, SettingsState>(
      'includes skipped count in feedback',
      build: () {
        final repo = _MockConfigRepo();
        when(() => repo.getCategories()).thenAnswer((_) async => const []);
        when(() => repo.getChats()).thenAnswer((_) async => const []);
        when(() => repo.getRules()).thenAnswer((_) async => const []);
        when(
          () => repo.createChatsBatch(
            categoryId: 'cat-1',
            chats: any(named: 'chats'),
            historyDays: 7,
            autonomyOverride: null,
            autoDiscover: false,
          ),
        ).thenAnswer(
          (_) async => BatchCreateChatsResult(
            created: [chat('1', '1@g.us'), chat('2', '2@g.us')],
            skipped: const ['3@g.us'],
            discoveryEnqueued: 0,
          ),
        );
        return SettingsCubit(configRepository: repo);
      },
      act: (cubit) => cubit.addChatsBatch(
        categoryId: 'cat-1',
        chats: const [
          (wahaChatId: '1@g.us', name: 'Chat 1'),
          (wahaChatId: '2@g.us', name: 'Chat 2'),
          (wahaChatId: '3@g.us', name: 'Chat 3'),
        ],
        historyDays: 7,
        autoDiscover: false,
      ),
      verify: (cubit) {
        expect(
          cubit.state.feedbackMessage,
          '2 chats agregados (1 omitidos por estar ya agregados)',
        );
      },
    );

    blocTest<SettingsCubit, SettingsState>(
      'rejects invalid historyDays without calling repo',
      build: () => SettingsCubit(configRepository: _MockConfigRepo()),
      act: (cubit) => cubit.addChatsBatch(
        categoryId: 'cat-1',
        chats: const [(wahaChatId: '1@g.us', name: 'Chat 1')],
        historyDays: 31,
        autoDiscover: false,
      ),
      verify: (cubit) {
        expect(cubit.state.errorMessage, isNotNull);
      },
    );
  });
}
