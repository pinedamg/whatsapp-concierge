import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'settings_cubit.dart';
import 'settings_dialogs.dart';
import 'settings_tiles.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  bool _showDryRun = true;

  @override
  void initState() {
    super.initState();
    context.read<SettingsCubit>().loadAll();
  }

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<SettingsCubit, SettingsState>(
      listener: (context, state) {
        final messenger = ScaffoldMessenger.of(context);
        if (state.errorMessage != null) {
          messenger.showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          context.read<SettingsCubit>().clearMessages();
        } else if (state.feedbackMessage != null) {
          messenger
              .showSnackBar(SnackBar(content: Text(state.feedbackMessage!)));
          context.read<SettingsCubit>().clearMessages();
        }
        if (state.lastDryRun != null && !_showDryRun) {
          setState(() => _showDryRun = true);
        }
      },
      builder: (context, state) {
        final cubit = context.read<SettingsCubit>();
        if (state.isLoading) {
          return const Center(child: CircularProgressIndicator());
        }

        final catNames = {for (final c in state.categories) c.id: c.name};

        return Center(
          child: ConstrainedBox(
            constraints:
                const BoxConstraints(maxWidth: AppConstants.maxContentWidth),
            child: ListView(
              padding: const EdgeInsets.fromLTRB(
                AppConstants.spaceLg,
                AppConstants.spaceMd,
                AppConstants.spaceLg,
                AppConstants.spaceXl,
              ),
              children: [
                const SettingsSectionLabel(title: 'Sistema'),
                Card(
                  clipBehavior: Clip.antiAlias,
                  child: Column(
                    children: [
                      ListTile(
                        leading: const Icon(Icons.link_rounded),
                        title: const Text('Conexiones'),
                        subtitle: const Text('WhatsApp, IA, Calendar y Push'),
                        trailing: const Icon(Icons.chevron_right_rounded),
                        onTap: () =>
                            context.push(AppConstants.routeConnections),
                      ),
                      const Divider(height: 1),
                      ListTile(
                        leading: const Icon(Icons.history_rounded),
                        title: const Text('Auditoría y memoria'),
                        subtitle: const Text('Logs del pipeline y correcciones'),
                        trailing: const Icon(Icons.chevron_right_rounded),
                        onTap: () => context.push(AppConstants.routeAudit),
                      ),
                      const Divider(height: 1),
                      const ThemeInlineRow(),
                    ],
                  ),
                ),
                const SizedBox(height: AppConstants.spaceLg),
                SettingsSectionHeader(
                  title: 'Categorías',
                  actionLabel: 'Nueva',
                  icon: Icons.add_rounded,
                  onAction: () => showNewCategoryDialog(context, cubit),
                ),
                if (state.categories.isEmpty)
                  const EmptySectionTile(text: 'Sin categorías todavía.')
                else
                  Card(
                    clipBehavior: Clip.antiAlias,
                    child: Column(
                      children: [
                        for (var i = 0; i < state.categories.length; i++) ...[
                          if (i > 0) const Divider(height: 1),
                          CategorySettingsTile(
                            cat: state.categories[i],
                            onEdit: () => showNewCategoryDialog(
                              context,
                              cubit,
                              existing: state.categories[i],
                            ),
                            onDelete: () =>
                                cubit.deleteCategory(state.categories[i].id),
                          ),
                        ],
                      ],
                    ),
                  ),
                const SizedBox(height: AppConstants.spaceLg),
                SettingsSectionHeader(
                  title: 'Chats monitoreados',
                  actionLabel: 'Agregar',
                  icon: Icons.add_rounded,
                  extraAction: IconButton(
                    icon: const Icon(Icons.refresh_rounded, size: 20),
                    tooltip: 'Refrescar lista de chats',
                    onPressed: cubit.refreshAvailableChats,
                  ),
                  onAction: () => showAddChatDialog(context, cubit, state),
                ),
                if (state.chats.isEmpty)
                  const EmptySectionTile(text: 'Sin chats monitoreados.')
                else
                  Card(
                    clipBehavior: Clip.antiAlias,
                    child: Column(
                      children: [
                        for (var i = 0; i < state.chats.length; i++) ...[
                          if (i > 0) const Divider(height: 1),
                          ChatSettingsTile(
                            chat: state.chats[i],
                            categoryName:
                                catNames[state.chats[i].categoryId] ?? '',
                            onInspect: () => context.push(
                              '/settings/chats/${state.chats[i].id}/inspector',
                            ),
                            onProposal: () => showDiscoveryDialog(
                              context,
                              cubit,
                              state.chats[i],
                            ),
                            onRetry: () =>
                                cubit.retryDiscovery(state.chats[i].id),
                            onEdit: () => showEditChatDialog(
                              context,
                              cubit,
                              state,
                              state.chats[i],
                            ),
                            onDelete: () =>
                                cubit.deleteChat(state.chats[i].id),
                          ),
                        ],
                      ],
                    ),
                  ),
                const SizedBox(height: AppConstants.spaceLg),
                SettingsSectionHeader(
                  title: 'Reglas',
                  actionLabel: 'Nueva',
                  icon: Icons.add_rounded,
                  onAction: () => showNewRuleDialog(context, cubit, state),
                ),
                if (state.rules.isEmpty)
                  const EmptySectionTile(text: 'Sin reglas configuradas.')
                else
                  Card(
                    clipBehavior: Clip.antiAlias,
                    child: Column(
                      children: [
                        for (var i = 0; i < state.rules.length; i++) ...[
                          if (i > 0) const Divider(height: 1),
                          RuleSettingsTile(
                            rule: state.rules[i],
                            categoryName:
                                catNames[state.rules[i].categoryId] ?? '',
                            onDryRun: () => _runRuleDryRun(
                              context,
                              cubit,
                              state,
                              state.rules[i],
                            ),
                            onEdit: () => showNewRuleDialog(
                              context,
                              cubit,
                              state,
                              existing: state.rules[i],
                            ),
                            onDelete: () =>
                                cubit.deleteRule(state.rules[i].id),
                          ),
                        ],
                      ],
                    ),
                  ),
                if (state.lastDryRun != null && _showDryRun) ...[
                  const SizedBox(height: AppConstants.spaceMd),
                  DryRunResultCard(
                    result: state.lastDryRun!,
                    onClose: () => setState(() => _showDryRun = false),
                  ),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

Future<void> _runRuleDryRun(
  BuildContext context,
  SettingsCubit cubit,
  SettingsState state,
  RuleDto rule,
) async {
  final matches =
      state.chats.where((c) => c.categoryId == rule.categoryId).toList();
  if (matches.isEmpty) {
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('No hay chats en esta categoría.')),
    );
    return;
  }
  if (matches.length == 1) {
    await cubit.runDryRun(rule.id, matches.first.id);
    return;
  }
  final chosen = await showDialog<String>(
    context: context,
    builder: (ctx) => SimpleDialog(
      title: Text('Probar "${rule.name}" en chat'),
      children: [
        for (final c in matches)
          SimpleDialogOption(
            onPressed: () => Navigator.pop(ctx, c.id),
            child: Text(c.name),
          ),
      ],
    ),
  );
  if (chosen != null) {
    await cubit.runDryRun(rule.id, chosen);
  }
}
