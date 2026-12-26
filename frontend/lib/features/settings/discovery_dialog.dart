import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/theme/app_theme.dart';
import 'settings_cubit.dart';

String _norm(String s) => s.trim().toLowerCase();

Set<String> _findConflicts(
  List<DiscoveryTopicDto> topics,
  List<String> noise,
) {
  final noiseSet = noise.map(_norm).where((e) => e.isNotEmpty).toSet();
  final conflicts = <String>{};
  for (final t in topics) {
    if (!t.selected) continue;
    for (final kw in t.keywords) {
      final n = _norm(kw);
      if (n.isNotEmpty && noiseSet.contains(n)) {
        conflicts.add(kw);
      }
    }
  }
  return conflicts;
}

Future<void> showDiscoveryDialog(
  BuildContext context,
  SettingsCubit cubit,
  ChatDto chat,
) async {
  final proposal = chat.discoveryProposal;
  if (proposal == null) return;

  final result = await showDialog<String>(
    context: context,
    builder: (ctx) => _DiscoveryDialogContent(
      cubit: cubit,
      chat: chat,
      proposal: proposal,
    ),
  );

  if (result == 'retry') {
    await cubit.retryDiscovery(chat.id);
  }
}

class _DiscoveryDialogContent extends StatefulWidget {
  const _DiscoveryDialogContent({
    required this.cubit,
    required this.chat,
    required this.proposal,
  });

  final SettingsCubit cubit;
  final ChatDto chat;
  final DiscoveryProposalDto proposal;

  @override
  State<_DiscoveryDialogContent> createState() =>
      _DiscoveryDialogContentState();
}

class _DiscoveryDialogContentState extends State<_DiscoveryDialogContent> {
  late List<DiscoveryTopicDto> _topics;
  late List<String> _noise;
  final _addNoiseCtrl = TextEditingController();
  DiscoveryPreviewResultDto? _preview;
  bool _loadingPreview = false;

  @override
  void initState() {
    super.initState();
    _topics = List<DiscoveryTopicDto>.from(widget.proposal.topics);
    _noise = List<String>.from(widget.proposal.noiseExamples);
    _runPreview();
  }

  @override
  void dispose() {
    _addNoiseCtrl.dispose();
    super.dispose();
  }

  Future<void> _runPreview() async {
    setState(() => _loadingPreview = true);
    final res = await widget.cubit.previewDiscovery(
      chatId: widget.chat.id,
      topics: _topics,
      customNoise: _noise,
    );
    if (!mounted) return;
    setState(() {
      _preview = res;
      _loadingPreview = false;
    });
  }

  Future<void> _apply() async {
    await widget.cubit.applyDiscovery(
      chatId: widget.chat.id,
      topics: _topics,
      customNoise: _noise,
    );
    if (mounted) Navigator.pop(context, 'applied');
  }

  void _removeConflictingNoise(Set<String> conflicts) {
    final lower = conflicts.map(_norm).toSet();
    setState(() {
      _noise.removeWhere((n) => lower.contains(_norm(n)));
    });
    _runPreview();
  }

  @override
  Widget build(BuildContext context) {
    final conflicts = _findConflicts(_topics, _noise);
    final textTheme = Theme.of(context).textTheme;

    return AlertDialog(
      title: Text('Propuesta: ${widget.chat.name}'),
      content: SizedBox(
        width: 580,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(widget.proposal.groupSummary),
              const SizedBox(height: AppConstants.spaceMd),
              if (conflicts.isNotEmpty) ...[
                Container(
                  padding: const EdgeInsets.all(AppConstants.spaceSm),
                  decoration: BoxDecoration(
                    color: AppTheme.warningColor.withValues(alpha: 0.14),
                    borderRadius: BorderRadius.circular(AppConstants.radiusSm),
                  ),
                  child: Row(
                    children: [
                      Icon(
                        Icons.warning_amber_rounded,
                        color: AppTheme.warningColor,
                        size: AppConstants.iconSizeSm,
                      ),
                      const SizedBox(width: AppConstants.spaceXs),
                      Expanded(
                        child: Text(
                          'Conflicto keyword/ruido: ${conflicts.join(', ')}',
                          style: textTheme.bodySmall,
                        ),
                      ),
                      TextButton(
                        onPressed: () => _removeConflictingNoise(conflicts),
                        child: const Text('Quitar de ruido'),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: AppConstants.spaceMd),
              ],
              Row(
                children: [
                  Expanded(
                    child: Text(
                      'Tópicos detectados (se crearán como reglas)',
                      style: textTheme.titleSmall,
                    ),
                  ),
                  TextButton.icon(
                    onPressed: _loadingPreview ? null : _runPreview,
                    icon: const Icon(Icons.play_arrow_rounded, size: 18),
                    label: const Text('Previsualizar (\$0)'),
                  ),
                ],
              ),
              if (_loadingPreview)
                const LinearProgressIndicator()
              else if (_preview != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: AppConstants.spaceSm),
                  child: Text(
                    'Historial: ${_preview!.totalMessages} msgs · Ruido filtrado: ${_preview!.noiseCount}',
                    style: textTheme.bodySmall?.copyWith(
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                  ),
                ),
              for (var i = 0; i < _topics.length; i++)
                _TopicEditorCard(
                  topic: _topics[i],
                  matchedCount: _preview?.topics
                      .where((p) => p.name == _topics[i].name)
                      .map((p) => p.matchedCount)
                      .firstOrNull,
                  onChanged: (next) => setState(() => _topics[i] = next),
                ),
              const SizedBox(height: AppConstants.spaceMd),
              Text('Frases de ruido a ignorar', style: textTheme.titleSmall),
              const SizedBox(height: AppConstants.spaceXs),
              Wrap(
                spacing: AppConstants.spaceXs,
                runSpacing: AppConstants.spaceXs,
                children: [
                  for (final n in _noise)
                    InputChip(
                      label: Text(n),
                      onDeleted: () => setState(() => _noise.remove(n)),
                    ),
                ],
              ),
              const SizedBox(height: AppConstants.spaceSm),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: _addNoiseCtrl,
                      decoration: const InputDecoration(
                        hintText: 'Agregar frase de ruido...',
                        isDense: true,
                      ),
                      onSubmitted: (v) {
                        final trimmed = v.trim();
                        if (trimmed.isEmpty) return;
                        setState(() => _noise.add(trimmed));
                        _addNoiseCtrl.clear();
                      },
                    ),
                  ),
                  IconButton(
                    icon: const Icon(Icons.add_rounded),
                    onPressed: () {
                      final trimmed = _addNoiseCtrl.text.trim();
                      if (trimmed.isEmpty) return;
                      setState(() => _noise.add(trimmed));
                      _addNoiseCtrl.clear();
                    },
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context, 'retry'),
          child: const Text('Re-analizar'),
        ),
        TextButton(
          onPressed: () => Navigator.pop(context, 'cancel'),
          child: const Text('Cancelar'),
        ),
        FilledButton(
          onPressed: _apply,
          child: const Text('Guardar y empezar'),
        ),
      ],
    );
  }
}

class _TopicEditorCard extends StatelessWidget {
  const _TopicEditorCard({
    required this.topic,
    required this.matchedCount,
    required this.onChanged,
  });

  final DiscoveryTopicDto topic;
  final int? matchedCount;
  final ValueChanged<DiscoveryTopicDto> onChanged;

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.only(bottom: AppConstants.spaceSm),
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceSm),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Checkbox(
                  value: topic.selected,
                  onChanged: (v) => onChanged(
                    topic.copyWith(selected: v ?? false),
                  ),
                ),
                Expanded(
                  child: Text(
                    topic.name,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ),
                if (matchedCount != null)
                  Chip(
                    visualDensity: VisualDensity.compact,
                    label: Text('$matchedCount coincid.'),
                  ),
              ],
            ),
            if (topic.selected) ...[
              const SizedBox(height: AppConstants.spaceXs),
              DropdownButtonFormField<String>(
                initialValue: topic.suggestedAction,
                decoration: const InputDecoration(
                  labelText: 'Acción',
                  isDense: true,
                ),
                items: const [
                  DropdownMenuItem(
                    value: 'summary_only',
                    child: Text('Solo resumen'),
                  ),
                  DropdownMenuItem(
                    value: 'approval',
                    child: Text('Aprobación'),
                  ),
                  DropdownMenuItem(
                    value: 'autonomous',
                    child: Text('Autónomo (riesgo alto)'),
                  ),
                ],
                onChanged: (v) {
                  if (v != null) onChanged(topic.copyWith(suggestedAction: v));
                },
              ),
              const SizedBox(height: AppConstants.spaceXs),
              TextFormField(
                initialValue: topic.keywords.join(', '),
                decoration: const InputDecoration(
                  labelText: 'Palabras clave (separadas por coma)',
                  isDense: true,
                ),
                onChanged: (v) => onChanged(
                  topic.copyWith(
                    keywords: v
                        .split(',')
                        .map((e) => e.trim())
                        .where((e) => e.isNotEmpty)
                        .toList(),
                  ),
                ),
              ),
              const SizedBox(height: AppConstants.spaceXs),
              TextFormField(
                initialValue: topic.extraInstructions,
                maxLines: 2,
                decoration: const InputDecoration(
                  labelText: 'Instrucciones adicionales',
                  isDense: true,
                ),
                onChanged: (v) => onChanged(
                  topic.copyWith(extraInstructions: v),
                ),
              ),
              const SizedBox(height: AppConstants.spaceXs),
              Wrap(
                spacing: AppConstants.spaceXs,
                children: [
                  for (final f in const [
                    ('date', 'Fecha'),
                    ('time', 'Hora'),
                    ('location', 'Lugar'),
                  ])
                    FilterChip(
                      label: Text(f.$2),
                      selected: topic.requiredFields.contains(f.$1),
                      onSelected: (sel) {
                        final next = List<String>.from(topic.requiredFields);
                        if (sel) {
                          if (!next.contains(f.$1)) next.add(f.$1);
                        } else {
                          next.remove(f.$1);
                        }
                        onChanged(topic.copyWith(requiredFields: next));
                      },
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}
