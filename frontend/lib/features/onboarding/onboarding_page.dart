import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/storage/auth_storage.dart';
import '../../core/theme/app_theme.dart';
import 'onboarding_cubit.dart';

class OnboardingPage extends StatefulWidget {
  const OnboardingPage({
    super.key,
    required this.authStorage,
    required this.onFinish,
    this.onRequestFcm,
  });

  final AuthStorage authStorage;
  final VoidCallback onFinish;
  final Future<bool> Function()? onRequestFcm;

  @override
  State<OnboardingPage> createState() => _OnboardingPageState();
}

class _OnboardingPageState extends State<OnboardingPage> {
  String _provider = 'gemini';
  final _modelCtrl = TextEditingController(text: 'gemini-3.5-flash-lite');
  final _apiKeyCtrl = TextEditingController();
  final _baseUrlCtrl = TextEditingController();

  @override
  void initState() {
    super.initState();
    final cubit = context.read<OnboardingCubit>();
    cubit.loadWahaQr();
    cubit.startQrPolling();
  }

  @override
  void dispose() {
    _modelCtrl.dispose();
    _apiKeyCtrl.dispose();
    _baseUrlCtrl.dispose();
    super.dispose();
  }

  Future<void> _finish() async {
    await widget.authStorage.setOnboardingCompleted(true);
    if (mounted) widget.onFinish();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Configuración inicial')),
      body: BlocConsumer<OnboardingCubit, OnboardingState>(
        listener: (context, state) {
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text(state.errorMessage!)),
            );
          } else if (state.infoMessage != null) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text(state.infoMessage!)),
            );
          }
        },
        builder: (context, state) {
          final cubit = context.read<OnboardingCubit>();
          return Center(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(AppConstants.spaceLg),
              child: ConstrainedBox(
                constraints: const BoxConstraints(
                  maxWidth: AppConstants.maxContentWidth,
                ),
                child: Stepper(
                  currentStep: state.step,
                  onStepTapped: cubit.goToStep,
                  controlsBuilder: (context, details) => const SizedBox.shrink(),
                  steps: [
                    Step(
                      title: const Text('1. WhatsApp (obligatorio)'),
                      isActive: state.step >= 0,
                      state: state.isWahaConnected
                          ? StepState.complete
                          : StepState.indexed,
                      content: _WahaQrStep(state: state, cubit: cubit),
                    ),
                    Step(
                      title: const Text('2. Proveedor de IA (opcional)'),
                      isActive: state.step >= 1,
                      content: _LlmStep(
                        state: state,
                        provider: _provider,
                        onProviderChanged: (p) => setState(() => _provider = p),
                        modelCtrl: _modelCtrl,
                        apiKeyCtrl: _apiKeyCtrl,
                        baseUrlCtrl: _baseUrlCtrl,
                        onListModels: () => cubit.loadAvailableModels(
                          provider: _provider,
                          apiKey: _apiKeyCtrl.text.trim(),
                          baseUrl: _baseUrlCtrl.text.trim(),
                        ),
                        onModelSelected: (m) => setState(() => _modelCtrl.text = m),
                        onTest: () => cubit.saveAndTestLlm(
                          provider: _provider,
                          model: _modelCtrl.text.trim(),
                          apiKey: _apiKeyCtrl.text.trim(),
                          baseUrl: _baseUrlCtrl.text.trim(),
                        ),
                        onNext: cubit.nextStep,
                        onSkip: cubit.skipStep,
                      ),
                    ),
                    Step(
                      title: const Text('3. Google Calendar (opcional)'),
                      isActive: state.step >= 2,
                      content: _CalendarStep(
                        state: state,
                        onLink: cubit.fetchCalendarAuthUrl,
                        onNext: kIsWeb ? _finish : cubit.nextStep,
                        onSkip: kIsWeb ? _finish : cubit.skipStep,
                      ),
                    ),
                    Step(
                      title: const Text('4. Notificaciones Push (Android)'),
                      isActive: state.step >= 3,
                      content: _FcmStep(
                        onActivate: () async {
                          final ok =
                              await (widget.onRequestFcm?.call() ?? Future.value(false));
                          cubit.markFcmEnabled(ok);
                          await _finish();
                        },
                        onLater: _finish,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _WahaQrStep extends StatelessWidget {
  const _WahaQrStep({required this.state, required this.cubit});

  final OnboardingState state;
  final OnboardingCubit cubit;

  @override
  Widget build(BuildContext context) {
    final qr = state.wahaQr;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Escaneá el código QR desde WhatsApp → Dispositivos vinculados.',
        ),
        const SizedBox(height: AppConstants.spaceMd),
        if (state.isBusy)
          const CircularProgressIndicator()
        else if (qr != null && qr.isConnected)
          Row(
            children: [
              Icon(Icons.check_circle, color: AppTheme.successColor),
              const SizedBox(width: AppConstants.spaceSm),
              const Text('Conectado'),
            ],
          )
        else if (qr != null && qr.qrBase64.isNotEmpty)
          Image.memory(
            base64Decode(qr.qrBase64),
            width: AppConstants.qrSize,
            height: AppConstants.qrSize,
            errorBuilder: (_, _, _) => const Text('No se pudo renderizar el QR.'),
          )
        else
          const Text('Esperando código QR de WAHA...'),
        const SizedBox(height: AppConstants.spaceMd),
        Wrap(
          spacing: AppConstants.spaceSm,
          children: [
            OutlinedButton.icon(
              onPressed: state.isBusy ? null : cubit.loadWahaQr,
              icon: const Icon(Icons.refresh_rounded),
              label: const Text('Generar nuevo QR'),
            ),
            if (state.isWahaConnected)
              FilledButton(
                onPressed: cubit.nextStep,
                child: const Text('Continuar'),
              ),
          ],
        ),
      ],
    );
  }
}

class _LlmStep extends StatelessWidget {
  const _LlmStep({
    required this.state,
    required this.provider,
    required this.onProviderChanged,
    required this.modelCtrl,
    required this.apiKeyCtrl,
    required this.baseUrlCtrl,
    required this.onListModels,
    required this.onModelSelected,
    required this.onTest,
    required this.onNext,
    required this.onSkip,
  });

  final OnboardingState state;
  final String provider;
  final ValueChanged<String> onProviderChanged;
  final TextEditingController modelCtrl;
  final TextEditingController apiKeyCtrl;
  final TextEditingController baseUrlCtrl;
  final VoidCallback onListModels;
  final ValueChanged<String> onModelSelected;
  final VoidCallback onTest;
  final VoidCallback onNext;
  final VoidCallback onSkip;

  @override
  Widget build(BuildContext context) {
    final models = state.availableModels;
    final currentModel = models.any((m) => m.id == modelCtrl.text)
        ? modelCtrl.text
        : (models.isNotEmpty ? models.first.id : null);
    final selectedInfo = models
        .where((m) => m.id == modelCtrl.text)
        .firstOrNull;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        DropdownButtonFormField<String>(
          initialValue: provider,
          decoration: const InputDecoration(labelText: 'Proveedor'),
          items: const [
            DropdownMenuItem(value: 'gemini', child: Text('Gemini')),
            DropdownMenuItem(value: 'openai', child: Text('OpenAI')),
            DropdownMenuItem(value: 'anthropic', child: Text('Anthropic')),
            DropdownMenuItem(value: 'ollama', child: Text('Ollama')),
          ],
          onChanged: (v) {
            if (v != null) onProviderChanged(v);
          },
        ),
        const SizedBox(height: AppConstants.spaceMd),
        TextField(
          controller: apiKeyCtrl,
          obscureText: true,
          decoration: const InputDecoration(labelText: 'API Key'),
        ),
        const SizedBox(height: AppConstants.spaceMd),
        TextField(
          controller: baseUrlCtrl,
          decoration: const InputDecoration(
            labelText: 'Base URL (opcional, ej. Ollama)',
          ),
        ),
        const SizedBox(height: AppConstants.spaceSm),
        Align(
          alignment: Alignment.centerLeft,
          child: OutlinedButton.icon(
            onPressed: state.isLoadingModels ? null : onListModels,
            icon: state.isLoadingModels
                ? const SizedBox(
                    width: AppConstants.iconSizeSm,
                    height: AppConstants.iconSizeSm,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.list_alt_rounded),
            label: Text(
              state.isLoadingModels
                  ? 'Consultando modelos...'
                  : 'Listar modelos',
            ),
          ),
        ),
        if (models.isNotEmpty) ...[
          const SizedBox(height: AppConstants.spaceMd),
          DropdownButtonFormField<String>(
            initialValue: currentModel,
            isExpanded: true,
            decoration: const InputDecoration(
              labelText: 'Seleccionar modelo disponible',
            ),
            items: models
                .map(
                  (m) => DropdownMenuItem<String>(
                    value: m.id,
                    child: Text(
                      m.limitsSummary.isNotEmpty
                          ? '${m.id} (${m.limitsSummary})'
                          : m.id,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                )
                .toList(),
            onChanged: (v) {
              if (v != null) onModelSelected(v);
            },
          ),
        ],
        const SizedBox(height: AppConstants.spaceMd),
        TextField(
          controller: modelCtrl,
          decoration: const InputDecoration(labelText: 'Modelo'),
        ),
        if (selectedInfo != null) ...[
          const SizedBox(height: AppConstants.spaceXs),
          Text(
            'Límites: ${selectedInfo.limitsSummary}'
            '${selectedInfo.inputTokenLimit > 0 ? ' · In: ${(selectedInfo.inputTokenLimit / 1000).round()}K' : ''}'
            '${selectedInfo.outputTokenLimit > 0 ? ' / Out: ${(selectedInfo.outputTokenLimit / 1000).round()}K' : ''}'
            '${selectedInfo.limitsNote.isNotEmpty ? ' · ${selectedInfo.limitsNote}' : ''}',
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
        const SizedBox(height: AppConstants.spaceMd),
        Wrap(
          spacing: AppConstants.spaceSm,
          runSpacing: AppConstants.spaceSm,
          children: [
            OutlinedButton.icon(
              onPressed: state.isBusy ? null : onTest,
              icon: const Icon(Icons.bolt_rounded),
              label: const Text('Probar conexión'),
            ),
            FilledButton(onPressed: onNext, child: const Text('Continuar')),
            TextButton(
              onPressed: onSkip,
              child: const Text('Omitir por ahora'),
            ),
          ],
        ),
      ],
    );
  }
}

class _CalendarStep extends StatelessWidget {
  const _CalendarStep({
    required this.state,
    required this.onLink,
    required this.onNext,
    required this.onSkip,
  });

  final OnboardingState state;
  final VoidCallback onLink;
  final VoidCallback onNext;
  final VoidCallback onSkip;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Vinculá tu cuenta de Google para agendar eventos detectados.',
        ),
        if (state.calendarAuthUrl != null) ...[
          const SizedBox(height: AppConstants.spaceSm),
          SelectableText(state.calendarAuthUrl!),
        ],
        const SizedBox(height: AppConstants.spaceMd),
        Wrap(
          spacing: AppConstants.spaceSm,
          children: [
            FilledButton.icon(
              onPressed: state.isBusy ? null : onLink,
              icon: const Icon(Icons.calendar_month_outlined),
              label: const Text('Vincular con Google'),
            ),
            OutlinedButton(
              onPressed: onNext,
              child: const Text('Continuar'),
            ),
            TextButton(
              onPressed: onSkip,
              child: const Text('Omitir por ahora'),
            ),
          ],
        ),
      ],
    );
  }
}

class _FcmStep extends StatelessWidget {
  const _FcmStep({required this.onActivate, required this.onLater});

  final VoidCallback onActivate;
  final VoidCallback onLater;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Solo enviamos alertas cuando algo espera aprobación o se desconecta WhatsApp.',
        ),
        const SizedBox(height: AppConstants.spaceMd),
        Wrap(
          spacing: AppConstants.spaceSm,
          children: [
            FilledButton.icon(
              onPressed: onActivate,
              icon: const Icon(Icons.notifications_active_outlined),
              label: const Text('Activar'),
            ),
            TextButton(onPressed: onLater, child: const Text('Después')),
          ],
        ),
      ],
    );
  }
}
