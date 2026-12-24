import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:whatsapp_concierge/core/models/models.dart';
import 'package:whatsapp_concierge/core/repositories/config_repository.dart';
import 'package:whatsapp_concierge/features/onboarding/onboarding_cubit.dart';

class _MockConfigRepo extends Mock implements ConfigRepository {}

void main() {
  late _MockConfigRepo configRepo;

  setUp(() {
    configRepo = _MockConfigRepo();
  });

  blocTest<OnboardingCubit, OnboardingState>(
    'auto-advances from step 0 to 1 when WAHA is connected',
    build: () {
      when(() => configRepo.getWahaQr()).thenAnswer(
        (_) async => const WahaQrDto(qrBase64: '', status: 'connected'),
      );
      return OnboardingCubit(configRepository: configRepo);
    },
    act: (cubit) => cubit.loadWahaQr(),
    verify: (cubit) {
      expect(cubit.state.isWahaConnected, isTrue);
      expect(cubit.state.step, 1);
    },
  );

  blocTest<OnboardingCubit, OnboardingState>(
    'skipStep advances through optional steps',
    build: () => OnboardingCubit(configRepository: configRepo),
    seed: () => const OnboardingState(step: 1),
    act: (cubit) {
      cubit.skipStep();
      cubit.skipStep();
    },
    verify: (cubit) {
      expect(cubit.state.step, 3);
    },
  );
}
