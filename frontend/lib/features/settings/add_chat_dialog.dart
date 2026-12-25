import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import 'history_validator.dart';
import 'settings_cubit.dart';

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

  var available = state.availableChats;
  if (available.isEmpty) {
    await cubit.refreshAvailableChats();
    available = cubit.state.availableChats;
  }
  if (!context.mounted) return;

  final existingIds = state.chats.map((c) => c.wahaChatId).toSet();
  final selectable = available
      .where((c) => !existingIds.contains(c.wahaChatId))
      .toList();

  final searchCtrl = TextEditingController();
  final nameCtrl = TextEditingController();
  final wahaCtrl = TextEditingController();
  final daysCtrl =
      TextEditingController(text: AppConstants.historyDefaultDays.toString());
  var categoryId = state.categories.first.id;
  String? autonomyOverride;
  String? validationMessage;
  bool hasHistoryError = false;

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) {
        final query = searchCtrl.text.trim().toLowerCase();
        final filtered = selectable.where((c) {
          if (query.isEmpty) return true;
          return c.name.toLowerCase().contains(query) ||
              c.wahaChatId.toLowerCase().contains(query);
        }).toList();
        final canSave = !hasHistoryError &&
            wahaCtrl.text.trim().isNotEmpty &&
            nameCtrl.text.trim().isNotEmpty;

        return AlertDialog(
          title: const Text('Agregar chat'),
          content: SizedBox(
            width: 480,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (selectable.isNotEmpty) ...[
                    TextField(
                      controller: searchCtrl,
                      decoration: const InputDecoration(
                        labelText: 'Buscar chat o grupo',
                        prefixIcon: Icon(Icons.search_rounded),
                      ),
                      onChanged: (_) => setState(() {}),
                    ),
                    const SizedBox(height: AppConstants.spaceSm),
                    Container(
                      constraints: const BoxConstraints(maxHeight: 220),
                      decoration: BoxDecoration(
                        border: Border.all(
                          color: Theme.of(ctx).colorScheme.outlineVariant,
                        ),
                        borderRadius:
                            BorderRadius.circular(AppConstants.radiusSm),
                      ),
                      child: filtered.isEmpty
                          ? const Padding(
                              padding: EdgeInsets.all(AppConstants.spaceMd),
                              child: Text('No hay chats que coincidan.'),
                            )
                          : ListView.builder(
                              shrinkWrap: true,
                              itemCount: filtered.length,
                              itemBuilder: (_, i) {
                                final chat = filtered[i];
                                final isGroup =
                                    chat.wahaChatId.endsWith('@g.us');
                                final displayName = chat.name.trim().isNotEmpty
                                    ? chat.name.trim()
                                    : chat.wahaChatId;
                                final selected =
                                    wahaCtrl.text.trim() == chat.wahaChatId;
                                return ListTile(
                                  dense: true,
                                  selected: selected,
                                  leading: Icon(
                                    isGroup
                                        ? Icons.group_outlined
                                        : Icons.person_outline,
                                  ),
                                  title: Text(
                                    displayName,
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                  subtitle: Text(
                                    chat.wahaChatId,
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                  trailing: selected
                                      ? const Icon(Icons.check_circle)
                                      : null,
                                  onTap: () => setState(() {
                                    wahaCtrl.text = chat.wahaChatId;
                                    nameCtrl.text = displayName;
                                  }),
                                );
                              },
                            ),
                    ),
                    const SizedBox(height: AppConstants.spaceMd),
                  ],
                  TextField(
                    controller: nameCtrl,
                    decoration: const InputDecoration(labelText: 'Nombre'),
                    onChanged: (_) => setState(() {}),
                  ),
                  const SizedBox(height: AppConstants.spaceMd),
                  TextField(
                    controller: wahaCtrl,
                    decoration: const InputDecoration(
                      labelText: 'WAHA Chat ID (@g.us o @lid)',
                    ),
                    onChanged: (_) => setState(() {}),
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
                      DropdownMenuItem(
                        value: '',
                        child: Text('Usar la de categoría'),
                      ),
                      DropdownMenuItem(
                        value: 'approval',
                        child: Text('Aprobación'),
                      ),
                      DropdownMenuItem(
                        value: 'autonomous',
                        child: Text('Autónomo'),
                      ),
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
                    onChanged: (v) {
                      final parsed = int.tryParse(v) ?? -1;
                      final res = validateHistoryDays(parsed);
                      setState(() {
                        validationMessage = res.message;
                        hasHistoryError = !res.isValid;
                      });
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
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Cancelar'),
            ),
            FilledButton(
              onPressed: canSave ? () => Navigator.pop(ctx, true) : null,
              child: const Text('Guardar'),
            ),
          ],
        );
      },
    ),
  );

  if (confirmed == true && nameCtrl.text.trim().isNotEmpty) {
    final days = int.tryParse(daysCtrl.text) ?? AppConstants.historyDefaultDays;
    await cubit.addChat(
      wahaChatId: wahaCtrl.text.trim(),
      categoryId: categoryId,
      name: nameCtrl.text.trim(),
      historyDays: days,
      autonomyOverride: autonomyOverride,
    );
  }
}
