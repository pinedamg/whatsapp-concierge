import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'settings_cubit.dart';

export 'add_chat_dialog.dart';
export 'discovery_dialog.dart';

Future<void> showNewCategoryDialog(
  BuildContext context,
  SettingsCubit cubit, {
  CategoryDto? existing,
}) async {
  final nameCtrl = TextEditingController(text: existing?.name ?? '');
  final extraCtrl =
      TextEditingController(text: existing?.extraInstructions ?? '');
  var autonomy = existing?.autonomyMode ?? 'approval';

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: Text(existing == null ? 'Nueva categoría' : 'Editar categoría'),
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
            child: Text(existing == null ? 'Crear' : 'Guardar'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    if (existing == null) {
      await cubit.createCategory(
        name: nameCtrl.text,
        autonomyMode: autonomy,
        extraInstructions: extraCtrl.text,
      );
    } else {
      await cubit.updateCategory(
        id: existing.id,
        name: nameCtrl.text,
        autonomyMode: autonomy,
        extraInstructions: extraCtrl.text,
      );
    }
  }
}

Future<void> showEditChatDialog(
  BuildContext context,
  SettingsCubit cubit,
  SettingsState state,
  ChatDto chat,
) async {
  final nameCtrl = TextEditingController(text: chat.name);
  final daysCtrl = TextEditingController(text: chat.historyDays.toString());
  var categoryId = chat.categoryId;
  String? autonomyOverride = chat.autonomyOverride;

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: const Text('Editar chat'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameCtrl,
              decoration: const InputDecoration(labelText: 'Nombre'),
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
              initialValue: autonomyOverride ?? '',
              decoration: const InputDecoration(
                labelText: 'Autonomía (opcional)',
              ),
              items: const [
                DropdownMenuItem(value: '', child: Text('Usar categoría')),
                DropdownMenuItem(value: 'approval', child: Text('Aprobación')),
                DropdownMenuItem(value: 'autonomous', child: Text('Autónomo')),
                DropdownMenuItem(
                  value: 'summary_only',
                  child: Text('Solo resumen'),
                ),
              ],
              onChanged: (v) => setState(
                () => autonomyOverride = (v == null || v.isEmpty) ? null : v,
              ),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            TextField(
              controller: daysCtrl,
              keyboardType: TextInputType.number,
              decoration: const InputDecoration(
                labelText: 'Días de historial (0–30)',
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
            child: const Text('Guardar'),
          ),
        ],
      ),
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    await cubit.updateChat(
      id: chat.id,
      name: nameCtrl.text,
      categoryId: categoryId,
      historyDays: int.tryParse(daysCtrl.text) ?? chat.historyDays,
      autonomyOverride: autonomyOverride,
    );
  }
}

Future<void> showNewRuleDialog(
  BuildContext context,
  SettingsCubit cubit,
  SettingsState state, {
  RuleDto? existing,
}) async {
  if (state.categories.isEmpty) return;

  final nameCtrl = TextEditingController(text: existing?.name ?? '');
  final keywordsCtrl =
      TextEditingController(text: existing?.keywords.join(', ') ?? '');
  final regexCtrl =
      TextEditingController(text: existing?.regexPatterns.join(', ') ?? '');
  final extraCtrl =
      TextEditingController(text: existing?.extraInstructions ?? '');
  final thresholdCtrl = TextEditingController(
    text: (existing?.confidenceThreshold ??
            AppConstants.defaultConfidenceThreshold)
        .toStringAsFixed(2),
  );
  var categoryId = existing?.categoryId ?? state.categories.first.id;
  var action = existing?.action ?? 'approval';
  var detectDatetime = existing?.detectDatetime ?? true;
  final requiredFields = List<String>.from(existing?.requiredFields ?? const []);

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: Text(existing == null ? 'Nueva regla' : 'Editar regla'),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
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
              TextField(
                controller: regexCtrl,
                decoration: const InputDecoration(
                  labelText: 'Patrones regex (separados por coma)',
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
                    child: Text('Autónomo'),
                  ),
                ],
                onChanged: (v) {
                  if (v != null) setState(() => action = v);
                },
              ),
              const SizedBox(height: AppConstants.spaceSm),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Detectar fecha/hora en español'),
                value: detectDatetime,
                onChanged: (v) => setState(() => detectDatetime = v),
              ),
              Wrap(
                spacing: AppConstants.spaceXs,
                children: [
                  for (final f in const [
                    ('date', 'Fecha'),
                    ('time', 'Hora'),
                    ('location', 'Lugar'),
                  ])
                    FilterChip(
                      label: Text('Req: ${f.$2}'),
                      selected: requiredFields.contains(f.$1),
                      onSelected: (sel) => setState(() {
                        if (sel) {
                          if (!requiredFields.contains(f.$1)) {
                            requiredFields.add(f.$1);
                          }
                        } else {
                          requiredFields.remove(f.$1);
                        }
                      }),
                    ),
                ],
              ),
              const SizedBox(height: AppConstants.spaceMd),
              TextField(
                controller: thresholdCtrl,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Umbral de confianza (0.00–1.00)',
                ),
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
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(existing == null ? 'Crear' : 'Guardar'),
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
    final regexes = regexCtrl.text
        .split(',')
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toList();
    final threshold = double.tryParse(thresholdCtrl.text) ??
        AppConstants.defaultConfidenceThreshold;
    final dto = RuleDto(
      id: existing?.id ?? '',
      categoryId: categoryId,
      name: nameCtrl.text.trim(),
      enabled: existing?.enabled ?? true,
      keywords: kws,
      regexPatterns: regexes,
      detectDatetime: detectDatetime,
      action: action,
      requiredFields: requiredFields,
      confidenceThreshold: threshold.clamp(0.0, 1.0),
      extraInstructions: extraCtrl.text.trim(),
    );
    if (existing == null) {
      await cubit.createRule(dto);
    } else {
      await cubit.updateRule(existing.id, dto);
    }
  }
}
