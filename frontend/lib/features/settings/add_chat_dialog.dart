import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'history_validator.dart';
import 'settings_cubit.dart';

String _formatChatTime(DateTime? dt) {
  if (dt == null) return '';
  final now = DateTime.now();
  final today = DateTime(now.year, now.month, now.day);
  final target = DateTime(dt.year, dt.month, dt.day);
  final diff = today.difference(target).inDays;
  if (diff == 0) {
    final hh = dt.hour.toString().padLeft(2, '0');
    final mm = dt.minute.toString().padLeft(2, '0');
    return '$hh:$mm';
  }
  if (diff == 1) return 'Ayer';
  final dd = dt.day.toString().padLeft(2, '0');
  final mo = dt.month.toString().padLeft(2, '0');
  return '$dd/$mo';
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

  var available = state.availableChats;
  if (available.isEmpty) {
    await cubit.refreshAvailableChats();
    available = cubit.state.availableChats;
  }
  if (!context.mounted) return;

  final existingIds = state.chats.map((c) => c.wahaChatId).toSet();
  final selectable =
      available.where((c) => !existingIds.contains(c.wahaChatId)).toList();

  final groupCount = selectable.where((c) => c.isGroup).length;
  final directCount = selectable.length - groupCount;

  var showGroups = groupCount > 0;
  final searchCtrl = TextEditingController();
  final nameCtrl = TextEditingController();
  final daysCtrl =
      TextEditingController(text: AppConstants.historyDefaultDays.toString());
  final selectedChats = <String, AvailableChatDto>{};
  var categoryId = state.categories.first.id;
  String? autonomyOverride;
  String? validationMessage;
  bool hasHistoryError = false;
  bool autoDiscover = true;
  bool userTouchedAutoDiscover = false;

  void syncSelectionState() {
    if (selectedChats.length == 1) {
      nameCtrl.text = selectedChats.values.first.name;
    }
    if (!userTouchedAutoDiscover) {
      autoDiscover = selectedChats.length <= 3;
    }
  }

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) {
        final query = searchCtrl.text.trim().toLowerCase();
        final filtered = selectable.where((c) {
          if (c.isGroup != showGroups) return false;
          if (query.isEmpty) return true;
          return c.name.toLowerCase().contains(query) ||
              c.lastMessagePreview.toLowerCase().contains(query);
        }).toList();
        final parsedDays = int.tryParse(daysCtrl.text) ?? -1;
        final canAutoDiscover = !hasHistoryError && parsedDays > 0;
        final canSave = !hasHistoryError &&
            selectedChats.isNotEmpty &&
            (selectedChats.length > 1 || nameCtrl.text.trim().isNotEmpty);
        final primaryLabel = selectedChats.length > 1
            ? 'Agregar (${selectedChats.length})'
            : 'Guardar';

        return AlertDialog(
          title: const Text('Agregar chats'),
          content: SizedBox(
            width: 500,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (selectable.isNotEmpty) ...[
                    Wrap(
                      spacing: AppConstants.spaceSm,
                      children: [
                        ChoiceChip(
                          label: Text('Grupos ($groupCount)'),
                          selected: showGroups,
                          onSelected: (_) => setState(() => showGroups = true),
                        ),
                        ChoiceChip(
                          label: Text('Directos ($directCount)'),
                          selected: !showGroups,
                          onSelected: (_) => setState(() => showGroups = false),
                        ),
                      ],
                    ),
                    const SizedBox(height: AppConstants.spaceSm),
                    TextField(
                      controller: searchCtrl,
                      decoration: const InputDecoration(
                        labelText: 'Buscar por nombre...',
                        prefixIcon: Icon(Icons.search_rounded),
                      ),
                      onChanged: (_) => setState(() {}),
                    ),
                    if (selectedChats.isNotEmpty) ...[
                      const SizedBox(height: AppConstants.spaceXs),
                      Row(
                        children: [
                          Text(
                            selectedChats.length == 1
                                ? '1 seleccionado'
                                : '${selectedChats.length} seleccionados',
                            style: Theme.of(ctx).textTheme.labelMedium,
                          ),
                          const Spacer(),
                          TextButton(
                            onPressed: () => setState(() {
                              selectedChats.clear();
                              nameCtrl.clear();
                              syncSelectionState();
                            }),
                            child: const Text('Limpiar'),
                          ),
                        ],
                      ),
                    ],
                    const SizedBox(height: AppConstants.spaceSm),
                    Container(
                      constraints: const BoxConstraints(maxHeight: 260),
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
                              child: Text('No hay chats en esta sección.'),
                            )
                          : ListView.separated(
                              shrinkWrap: true,
                              itemCount: filtered.length,
                              separatorBuilder: (_, _) =>
                                  const Divider(height: 1),
                              itemBuilder: (_, i) {
                                final chat = filtered[i];
                                final selected =
                                    selectedChats.containsKey(chat.wahaChatId);
                                final timeLabel =
                                    _formatChatTime(chat.lastMessageAt);
                                return ListTile(
                                  dense: true,
                                  selected: selected,
                                  leading: CircleAvatar(
                                    radius: 18,
                                    child: chat.avatarUrl.isNotEmpty
                                        ? ClipOval(
                                            child: Image.network(
                                              chat.avatarUrl,
                                              width: 36,
                                              height: 36,
                                              fit: BoxFit.cover,
                                              errorBuilder: (_, _, _) => Icon(
                                                chat.isGroup
                                                    ? Icons.group_outlined
                                                    : Icons.person_outline,
                                                size: 18,
                                              ),
                                            ),
                                          )
                                        : Icon(
                                            chat.isGroup
                                                ? Icons.group_outlined
                                                : Icons.person_outline,
                                            size: 18,
                                          ),
                                  ),
                                  title: Text(
                                    chat.name,
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                  subtitle: chat.lastMessagePreview.isNotEmpty
                                      ? Text(
                                          chat.lastMessagePreview,
                                          maxLines: 1,
                                          overflow: TextOverflow.ellipsis,
                                        )
                                      : null,
                                  trailing: Row(
                                    mainAxisSize: MainAxisSize.min,
                                    children: [
                                      if (timeLabel.isNotEmpty)
                                        Text(
                                          timeLabel,
                                          style: Theme.of(ctx)
                                              .textTheme
                                              .labelSmall,
                                        ),
                                      const SizedBox(width: 6),
                                      Icon(
                                        selected
                                            ? Icons.check_box_rounded
                                            : Icons.check_box_outline_blank,
                                        size: 20,
                                      ),
                                    ],
                                  ),
                                  onTap: () => setState(() {
                                    if (selected) {
                                      selectedChats.remove(chat.wahaChatId);
                                    } else {
                                      selectedChats[chat.wahaChatId] = chat;
                                    }
                                    syncSelectionState();
                                  }),
                                );
                              },
                            ),
                    ),
                    const SizedBox(height: AppConstants.spaceMd),
                  ] else
                    const Padding(
                      padding: EdgeInsets.only(bottom: AppConstants.spaceMd),
                      child: Text(
                        'No hay chats nuevos disponibles. Tocá "Refrescar lista de chats".',
                      ),
                    ),
                  if (selectedChats.length == 1) ...[
                    TextField(
                      controller: nameCtrl,
                      decoration: const InputDecoration(labelText: 'Nombre'),
                      onChanged: (_) => setState(() {}),
                    ),
                    const SizedBox(height: AppConstants.spaceMd),
                  ] else if (selectedChats.length > 1) ...[
                    Text(
                      'Cada chat usará su nombre de WhatsApp (podés editarlo después).',
                      style: Theme.of(ctx).textTheme.bodySmall,
                    ),
                    const SizedBox(height: AppConstants.spaceMd),
                  ],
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
                      () =>
                          autonomyOverride = (v == null || v.isEmpty) ? null : v,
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
                  const SizedBox(height: AppConstants.spaceSm),
                  CheckboxListTile(
                    contentPadding: EdgeInsets.zero,
                    controlAffinity: ListTileControlAffinity.leading,
                    value: canAutoDiscover && autoDiscover,
                    title: const Text('Analizar historial automáticamente'),
                    subtitle: Text(
                      !canAutoDiscover
                          ? 'Requiere días de historial > 0'
                          : selectedChats.length > 3
                              ? 'Desactivado por defecto para más de 3 chats (podés analizarlo luego por chat).'
                              : 'Genera propuesta inicial de reglas y ruido.',
                    ),
                    onChanged: canAutoDiscover
                        ? (v) => setState(() {
                              userTouchedAutoDiscover = true;
                              autoDiscover = v ?? false;
                            })
                        : null,
                  ),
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
              child: Text(primaryLabel),
            ),
          ],
        );
      },
    ),
  );

  if (confirmed != true || selectedChats.isEmpty) return;

  final days = int.tryParse(daysCtrl.text) ?? AppConstants.historyDefaultDays;
  final effectiveAutoDiscover = days > 0 && autoDiscover;

  if (selectedChats.length == 1) {
    final only = selectedChats.values.first;
    final name = nameCtrl.text.trim();
    if (name.isEmpty) return;
    await cubit.addChat(
      wahaChatId: only.wahaChatId,
      categoryId: categoryId,
      name: name,
      historyDays: days,
      autonomyOverride: autonomyOverride,
      autoDiscover: effectiveAutoDiscover,
    );
  } else {
    await cubit.addChatsBatch(
      categoryId: categoryId,
      chats: [
        for (final c in selectedChats.values)
          (wahaChatId: c.wahaChatId, name: c.name),
      ],
      historyDays: days,
      autonomyOverride: autonomyOverride,
      autoDiscover: effectiveAutoDiscover,
    );
  }
}
