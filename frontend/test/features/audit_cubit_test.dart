import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:whatsapp_concierge/core/models/models.dart';
import 'package:whatsapp_concierge/core/repositories/config_repository.dart';
import 'package:whatsapp_concierge/features/audit/audit_cubit.dart';

class _MockConfigRepo extends Mock implements ConfigRepository {}

void main() {
  late _MockConfigRepo repo;

  setUp(() {
    repo = _MockConfigRepo();
  });

  test('includeNoise defaults to false', () {
    final cubit = AuditCubit(configRepository: repo);
    expect(cubit.state.includeNoise, isFalse);
    cubit.close();
  });

  blocTest<AuditCubit, AuditState>(
    'deleteCorrection removes item from state',
    build: () {
      when(() => repo.deleteCorrection('cor-1')).thenAnswer((_) async {});
      return AuditCubit(configRepository: repo);
    },
    seed: () => AuditState(
      corrections: [
        CorrectionMemoryDto(
          id: 'cor-1',
          kind: 'edit',
          beforeJson: '{"time":"16:00"}',
          afterJson: '{"time":"16:30"}',
          createdAt: DateTime(2026, 12, 24),
        ),
      ],
    ),
    act: (cubit) => cubit.deleteCorrection('cor-1'),
    verify: (cubit) {
      expect(cubit.state.corrections, isEmpty);
      verify(() => repo.deleteCorrection('cor-1')).called(1);
    },
  );
}
