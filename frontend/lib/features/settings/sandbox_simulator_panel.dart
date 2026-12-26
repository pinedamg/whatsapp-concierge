import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/theme/app_theme.dart';
import '../dash/dash_labels.dart';
import '../dash/local_actions_helper.dart';

class SandboxSimulatorPanel extends StatefulWidget {
  const SandboxSimulatorPanel({
    super.key,
    required this.isSimulating,
    required this.result,
    required this.onSimulate,
  });

  final bool isSimulating;
  final SandboxSimulateResultDto? result;
  final void Function({required String messageText, required bool useLlm})
      onSimulate;

  @override
  State<SandboxSimulatorPanel> createState() => _SandboxSimulatorPanelState();
}

class _SandboxSimulatorPanelState extends State<SandboxSimulatorPanel> {
  final TextEditingController _ctrl = TextEditingController();

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;
    final res = widget.result;

    return Card(
      margin: const EdgeInsets.fromLTRB(
        AppConstants.spaceLg,
        AppConstants.spaceSm,
        AppConstants.spaceLg,
        AppConstants.spaceLg,
      ),
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceMd),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(
                  Icons.science_outlined,
                  size: AppConstants.iconSizeSm,
                  color: colors.primary,
                ),
                const SizedBox(width: AppConstants.spaceXs),
                Text(
                  'Simulador Sandbox (no guarda ni envía nada)',
                  style: textTheme.titleSmall,
                ),
              ],
            ),
            const SizedBox(height: AppConstants.spaceSm),
            TextField(
              controller: _ctrl,
              decoration: const InputDecoration(
                hintText:
                    '¿Qué pasaría si...? Ej: Mañana 21hs cancha 4 Remeros, 30k alias juan.padel',
                isDense: true,
              ),
              onSubmitted: (v) =>
                  widget.onSimulate(messageText: v.trim(), useLlm: false),
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Wrap(
              spacing: AppConstants.spaceSm,
              runSpacing: AppConstants.spaceXs,
              children: [
                OutlinedButton.icon(
                  onPressed: widget.isSimulating
                      ? null
                      : () => widget.onSimulate(
                            messageText: _ctrl.text.trim(),
                            useLlm: false,
                          ),
                  icon: const Icon(Icons.bolt_rounded, size: 18),
                  label: const Text('Probar (\$0)'),
                ),
                FilledButton.tonalIcon(
                  onPressed: widget.isSimulating
                      ? null
                      : () => widget.onSimulate(
                            messageText: _ctrl.text.trim(),
                            useLlm: true,
                          ),
                  icon: const Icon(Icons.auto_awesome_outlined, size: 18),
                  label: const Text('Simular tarjeta con IA'),
                ),
              ],
            ),
            if (widget.isSimulating) ...[
              const SizedBox(height: AppConstants.spaceSm),
              const LinearProgressIndicator(),
            ],
            if (res != null) ...[
              const SizedBox(height: AppConstants.spaceSm),
              _DeterministicBanner(result: res),
              if (res.llmError.isNotEmpty) ...[
                const SizedBox(height: AppConstants.spaceXs),
                Text(
                  'Error IA: ${res.llmError}',
                  style: textTheme.bodySmall?.copyWith(
                    color: AppTheme.errorColor,
                  ),
                ),
              ],
              if (res.previewCard != null) ...[
                const SizedBox(height: AppConstants.spaceSm),
                _SimulatedCardPreview(
                  card: res.previewCard!,
                  effectiveAutonomy: res.effectiveAutonomy,
                ),
              ],
            ],
          ],
        ),
      ),
    );
  }
}

class _DeterministicBanner extends StatelessWidget {
  const _DeterministicBanner({required this.result});

  final SandboxSimulateResultDto result;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    final label = result.isNoise
        ? 'Descartado en Nivel 0 (${result.noiseReason})'
        : result.wouldTriggerLlm
            ? 'Pasa a IA · Regla: ${result.matchedRuleName.isNotEmpty ? result.matchedRuleName : "General"} · Peso ${result.score.toStringAsFixed(2)}'
            : 'No alcanza umbral IA · Peso ${result.score.toStringAsFixed(2)}';
    final color = result.wouldTriggerLlm
        ? AppTheme.successColor
        : AppTheme.warningColor;

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppConstants.spaceSm,
        vertical: AppConstants.spaceXs,
      ),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(AppConstants.radiusSm),
      ),
      child: Text(
        '$label · Modo: ${SpanishLabels.autonomy(result.effectiveAutonomy)}',
        style: textTheme.bodySmall?.copyWith(fontWeight: FontWeight.w600),
      ),
    );
  }
}

class _SimulatedCardPreview extends StatelessWidget {
  const _SimulatedCardPreview({
    required this.card,
    required this.effectiveAutonomy,
  });

  final SandboxPreviewCardDto card;
  final String effectiveAutonomy;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;
    final dest = card.wouldRequireApproval
        ? 'Iría a Pendientes'
        : effectiveAutonomy == 'autonomous'
            ? 'Se ejecutaría Autónomo'
            : 'Iría a Resumen';
    final paymentHandle = LocalActionsHelper.extractPaymentHandle(
      '${card.summary} ${card.suggestedReply}',
    );

    return Container(
      padding: const EdgeInsets.all(AppConstants.spaceMd),
      decoration: BoxDecoration(
        color: colors.surfaceContainerHighest.withValues(alpha: 0.55),
        borderRadius: BorderRadius.circular(AppConstants.radiusSm),
        border: Border.all(color: colors.primary.withValues(alpha: 0.5)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(child: Text(card.title, style: textTheme.titleSmall)),
              Chip(
                visualDensity: VisualDensity.compact,
                label: Text(dest),
              ),
            ],
          ),
          const SizedBox(height: AppConstants.spaceXs),
          Text(card.summary, style: textTheme.bodySmall),
          if (card.date.isNotEmpty || card.location.isNotEmpty) ...[
            const SizedBox(height: AppConstants.spaceXs),
            Text(
              [
                if (card.date.isNotEmpty) card.date,
                if (card.time.isNotEmpty) card.time,
                if (card.location.isNotEmpty) card.location,
              ].join(' · '),
              style: textTheme.labelSmall,
            ),
          ],
          if (card.suggestedReply.trim().isNotEmpty) ...[
            const SizedBox(height: AppConstants.spaceXs),
            Text(
              'Respuesta sugerida: "${card.suggestedReply.trim()}"',
              style: textTheme.labelSmall,
            ),
          ],
          if (paymentHandle != null) ...[
            const SizedBox(height: AppConstants.spaceXs),
            ActionChip(
              avatar: const Icon(Icons.copy_rounded, size: 16),
              label: Text('Copiar alias: $paymentHandle'),
              onPressed: () {
                Clipboard.setData(ClipboardData(text: paymentHandle));
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(content: Text('Copiado: $paymentHandle')),
                );
              },
            ),
          ],
        ],
      ),
    );
  }
}
