import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:whatsapp_concierge/core/models/models.dart';
import 'package:whatsapp_concierge/core/network/api_client.dart';
import 'package:whatsapp_concierge/core/repositories/config_repository.dart';
import 'package:whatsapp_concierge/core/repositories/dash_repository.dart';
import 'package:whatsapp_concierge/features/dash/dash_cubit.dart';
import 'package:whatsapp_concierge/features/dash/dash_state.dart';

class _MockDashRepo extends Mock implements DashRepository {}

class _MockConfigRepo extends Mock implements ConfigRepository {}

void main() {
  late _MockDashRepo dashRepo;
  late _MockConfigRepo configRepo;

  const sampleCard = ApprovalCardDto(
    id: 'app-1',
    threadId: 'thr-1',
    chatName: 'Mamás 3ro A',
    categoryName: 'Colegio',
    title: 'Cumpleaños de Santi',
    summary: 'Sábado 28 a las 16hs',
    status: 'pending',
    proposedAction: 'calendar',
    proposedPayload: ProposedPayloadDto(
      date: '2026-12-28',
      time: '16:00',
      calendarEnabled: true,
    ),
    confidence: 0.88,
  );

  setUpAll(() {
    registerFallbackValue(const ProposedPayloadDto());
  });

  setUp(() {
    dashRepo = _MockDashRepo();
    configRepo = _MockConfigRepo();
  });

  blocTest<DashCubit, DashState>(
    'approve removes card and sets lastUndoCard; undo restores card',
    build: () {
      when(() => dashRepo.approveApproval('app-1')).thenAnswer(
        (_) async => const ApproveResult(id: 'app-1', status: 'undo_pending'),
      );
      when(() => dashRepo.undoApproval('app-1')).thenAnswer((_) async {});
      return DashCubit(dashRepository: dashRepo, configRepository: configRepo);
    },
    seed: () => const DashState(pendingApprovals: [sampleCard]),
    act: (cubit) async {
      await cubit.approve('app-1');
      await cubit.undo('app-1');
    },
    verify: (cubit) {
      expect(cubit.state.pendingApprovals, hasLength(1));
      expect(cubit.state.pendingApprovals.first.id, 'app-1');
      expect(cubit.state.lastUndoCard, isNull);
    },
  );

  blocTest<DashCubit, DashState>(
    'undo handles 409 conflict with user-friendly message',
    build: () {
      when(() => dashRepo.undoApproval('app-1')).thenThrow(
        const ApiException(
          statusCode: 409,
          code: 'conflict',
          message: 'already executed',
        ),
      );
      return DashCubit(dashRepository: dashRepo, configRepository: configRepo);
    },
    seed: () => const DashState(
      pendingApprovals: [],
      lastUndoCard: sampleCard,
    ),
    act: (cubit) => cubit.undo('app-1'),
    verify: (cubit) {
      expect(cubit.state.undoConflictMessage, contains('ya se ejecutó'));
      expect(cubit.state.lastUndoCard, isNull);
    },
  );

  blocTest<DashCubit, DashState>(
    'editAndApprove patches payload and removes card',
    build: () {
      when(() => dashRepo.editAndApproveApproval('app-1', any()))
          .thenAnswer((_) async {});
      return DashCubit(dashRepository: dashRepo, configRepository: configRepo);
    },
    seed: () => const DashState(pendingApprovals: [sampleCard]),
    act: (cubit) => cubit.editAndApprove(
      'app-1',
      const ProposedPayloadDto(date: '2026-12-29', calendarEnabled: true),
    ),
    verify: (cubit) {
      expect(cubit.state.pendingApprovals, isEmpty);
      verify(() => dashRepo.editAndApproveApproval('app-1', any())).called(1);
    },
  );

  blocTest<DashCubit, DashState>(
    'reject sends reason and removes card',
    build: () {
      when(() => dashRepo.rejectApproval('app-1', reason: 'noise'))
          .thenAnswer((_) async {});
      return DashCubit(dashRepository: dashRepo, configRepository: configRepo);
    },
    seed: () => const DashState(pendingApprovals: [sampleCard]),
    act: (cubit) => cubit.reject('app-1', reason: 'noise'),
    verify: (cubit) {
      expect(cubit.state.pendingApprovals, isEmpty);
      verify(() => dashRepo.rejectApproval('app-1', reason: 'noise')).called(1);
    },
  );

  blocTest<DashCubit, DashState>(
    'selectTab switches to category and loads threads',
    build: () {
      when(() => dashRepo.getCategoryThreads('cat-1', unreadOnly: false))
          .thenAnswer(
        (_) async => [
          ThreadCardDto(
            id: 't-1',
            chatId: 'c-1',
            chatName: 'Colegio',
            categoryId: 'cat-1',
            title: 'Aviso',
            summary: 'Mañana no hay clases',
            status: 'summary',
            createdAt: DateTime(2026, 12, 24),
          ),
        ],
      );
      return DashCubit(dashRepository: dashRepo, configRepository: configRepo);
    },
    act: (cubit) => cubit.selectTab('cat-1'),
    verify: (cubit) {
      expect(cubit.state.selectedCategoryId, 'cat-1');
      expect(cubit.state.threads, hasLength(1));
    },
  );
}
