import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/theme/app_theme.dart';
import '../onboarding_cubit.dart';

class LlmStep extends StatelessWidget {
  const LlmStep({
    super.key,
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
    final selectedInfo =
        models.where((m) => m.id == modelCtrl.text).firstOrNull;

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
        if (state.llmTestOk == true) ...[
          const SizedBox(height: AppConstants.spaceMd),
          Container(
            padding: const EdgeInsets.all(AppConstants.spaceSm),
            decoration: BoxDecoration(
              color: AppTheme.successColor.withValues(alpha: 0.12),
              borderRadius: BorderRadius.circular(AppConstants.radiusSm),
              border: Border.all(
                color: AppTheme.successColor.withValues(alpha: 0.4),
              ),
            ),
            child: Row(
              children: [
                Icon(Icons.check_circle, color: AppTheme.successColor),
                const SizedBox(width: AppConstants.spaceSm),
                Expanded(
                  child: Text(
                    'Proveedor IA conectado y verificado'
                    '${state.llmLatencyMs != null ? ' (${state.llmLatencyMs} ms)' : ''}'
                    ' — listo para continuar.',
                  ),
                ),
              ],
            ),
          ),
        ] else if (models.isNotEmpty) ...[
          const SizedBox(height: AppConstants.spaceMd),
          Container(
            padding: const EdgeInsets.all(AppConstants.spaceSm),
            decoration: BoxDecoration(
              color: AppTheme.successColor.withValues(alpha: 0.08),
              borderRadius: BorderRadius.circular(AppConstants.radiusSm),
            ),
            child: Row(
              children: [
                Icon(
                  Icons.verified_outlined,
                  color: AppTheme.successColor,
                  size: AppConstants.iconSizeMd,
                ),
                const SizedBox(width: AppConstants.spaceSm),
                Expanded(
                  child: Text(
                    'API Key válida · ${models.length} modelos cargados. '
                    'Elegí un modelo y tocá "Guardar y continuar" o "Probar conexión".',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              ],
            ),
          ),
        ],
        const SizedBox(height: AppConstants.spaceMd),
        Wrap(
          spacing: AppConstants.spaceSm,
          runSpacing: AppConstants.spaceSm,
          children: [
            if (state.llmTestOk == true) ...[
              FilledButton.icon(
                onPressed: onNext,
                icon: const Icon(Icons.arrow_forward_rounded),
                label: const Text('Continuar'),
              ),
              OutlinedButton.icon(
                onPressed: state.isBusy ? null : onTest,
                icon: const Icon(Icons.refresh_rounded),
                label: const Text('Volver a probar'),
              ),
            ] else ...[
              OutlinedButton.icon(
                onPressed: state.isBusy ? null : onTest,
                icon: const Icon(Icons.bolt_rounded),
                label: const Text('Probar conexión'),
              ),
              FilledButton(
                onPressed: state.isBusy ? null : onNext,
                child: Text(
                  models.isNotEmpty ? 'Guardar y continuar' : 'Continuar',
                ),
              ),
              TextButton(
                onPressed: onSkip,
                child: const Text('Omitir por ahora'),
              ),
            ],
          ],
        ),
      ],
    );
  }
}
