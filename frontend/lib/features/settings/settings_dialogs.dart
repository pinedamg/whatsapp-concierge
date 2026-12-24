import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'history_validator.dart';
import 'settings_cubit.dart';

Future<void> showNewCategoryDialog(
  BuildContext context,
  SettingsCubit cubit,
) async {
  final nameCtrl = TextEditingController();
  final extraCtrl = TextEditingController();
  var autonomy = 'approval';

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: const Text('Nueva categoría'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameCtrl,
              decoration: const InputDecoration(labelText: 'Nombre'),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            DropdownButtonFormField<String>(
              initialValue: autonomy,
              decoration: const InputDecoration(labelText: 'Autonomía'),
              items: const [
                DropdownMenuItem(value: 'approval', child: Text('Aprobación')),
                DropdownMenuItem(value: 'autonomous', child: Text('Autónomo')),
                DropdownMenuItem(
                  value: 'summary_only',
                  child: Text('Solo resumen'),
                ),
              ],
              onChanged: (v) {
                if (v != null) setState(() => autonomy = v);
              },
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: extraCtrl,
              maxLines: 2,
              decoration: const InputDecoration(
                labelText: 'Instrucciones adicionales (opcional)',
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Crear'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    await cubit.createCategory(
      name: nameCtrl.text,
      autonomyMode: autonomy,
      extraInstructions: extraCtrl.text,
    );
  }
}

Future<void> showAddChatDialog(
  BuildContext context,
  SettingsCubit cubit,
  SettingsState state,
) async {
  if (state.categories.isEmpty) {
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Creá una categoría primero.')),
    );
    return;
  }

  final nameCtrl = TextEditingController();
  final wahaCtrl = TextEditingController();
  final daysCtrl =
      TextEditingController(text: AppConstants.historyDefaultDays.toString());
  var categoryId = state.categories.first.id;
  String? validationMessage;

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: const Text('Agregar chat'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameCtrl,
              decoration: const InputDecoration(labelText: 'Nombre del grupo'),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: wahaCtrl,
              decoration: const InputDecoration(
                labelText: 'WAHA Chat ID (@g.us o @lid)',
              ),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            DropdownButtonFormField<String>(
              initialValue: categoryId,
              decoration: const InputDecoration(labelText: 'Categoría'),
              items: [
                for (final c in state.categories)
                  DropdownMenuItem(value: c.id, child: Text(c.name)),
              ],
              onChanged: (v) {
                if (v != null) setState(() => categoryId = v);
              },
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: daysCtrl,
              keyboardType: TextInputType.number,
              decoration: const InputDecoration(
                labelText: 'Días de historial (0–30)',
              ),
              onChanged: (v) {
                final parsed = int.tryParse(v) ?? -1;
                final res = validateHistoryDays(parsed);
                setState(() => validationMessage = res.message);
              },
            ),
            if (validationMessage != null) ...[
              const SizedBox(height: AppConstants.spaceXs),
              Text(
                validationMessage!,
                style: Theme.of(ctx).textTheme.bodySmall,
              ),
            ],
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Guardar'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    final days = int.tryParse(daysCtrl.text) ?? AppConstants.historyDefaultDays;
    await cubit.addChat(
      wahaChatId: wahaCtrl.text.trim(),
      categoryId: categoryId,
      name: nameCtrl.text.trim(),
      historyDays: days,
    );
  }
}

Future<void> showNewRuleDialog(
  BuildContext context,
  SettingsCubit cubit,
  SettingsState state,
) async {
  if (state.categories.isEmpty) return;

  final nameCtrl = TextEditingController();
  final keywordsCtrl = TextEditingController();
  final extraCtrl = TextEditingController();
  var categoryId = state.categories.first.id;
  var action = 'approval';

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: const Text('Nueva regla'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameCtrl,
              decoration: const InputDecoration(labelText: 'Nombre'),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: keywordsCtrl,
              decoration: const InputDecoration(
                labelText: 'Palabras clave (separadas por coma)',
              ),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            DropdownButtonFormField<String>(
              initialValue: categoryId,
              decoration: const InputDecoration(labelText: 'Categoría'),
              items: [
                for (final c in state.categories)
                  DropdownMenuItem(value: c.id, child: Text(c.name)),
              ],
              onChanged: (v) {
                if (v != null) setState(() => categoryId = v);
              },
            ),
            const SizedBox(height: AppConstants.spaceMd),
            DropdownButtonFormField<String>(
              initialValue: action,
              decoration: const InputDecoration(labelText: 'Acción'),
              items: const [
                DropdownMenuItem(value: 'approval', child: Text('Aprobación')),
                DropdownMenuItem(value: 'autonomous', child: Text('Autónomo')),
                DropdownMenuItem(
                  value: 'summary_only',
                  child: Text('Solo resumen'),
                ),
              ],
              onChanged: (v) {
                if (v != null) setState(() => action = v);
              },
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: extraCtrl,
              maxLines: 2,
              decoration: const InputDecoration(
                labelText: 'Instrucciones adicionales (opcional)',
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Crear'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    final kws = keywordsCtrl.text
        .split(',')
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toList();
    await cubit.createRule(
      RuleDto(
        id: '',
        categoryId: categoryId,
        name: nameCtrl.text.trim(),
        keywords: kws,
        action: action,
        extraInstructions: extraCtrl.text.trim(),
      ),
    );
  }
}

Future<void> showDiscoveryDialog(
  BuildContext context,
  SettingsCubit cubit,
  ChatDto chat,
) async {
  final proposal = chat.discoveryProposal;
  if (proposal == null) return;
  final topics = List<DiscoveryTopicDto>.from(proposal.topics);
  final noise = List<String>.from(proposal.noiseExamples);

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: Text('Propuesta: ${chat.name}'),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(proposal.groupSummary),
              const SizedBox(height: AppConstants.spaceMd),
              for (var i = 0; i < topics.length; i++)
                CheckboxListTile(
                  contentPadding: EdgeInsets.zero,
                  value: topics[i].selected,
                  title: Text(topics[i].name),
                  subtitle: Text(topics[i].keywords.join(', ')),
                  onChanged: (v) => setState(() {
                    topics[i] = topics[i].copyWith(selected: v ?? false);
                  }),
                ),
              const SizedBox(height: AppConstants.spaceSm),
              Wrap(
                spacing: AppConstants.spaceXs,
                children: [
                  for (final n in noise)
                    InputChip(
                      label: Text(n),
                      onDeleted: () => setState(() => noise.remove(n)),
                    ),
                ],
              ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Guardar y empezar'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true) {
    await cubit.applyDiscovery(
      chatId: chat.id,
      topics: topics,
      customNoise: noise,
    );
  }
}
