import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/theme/theme_cubit.dart';
import '../dash/dash_labels.dart';
import 'settings_cubit.dart';
import 'settings_dialogs.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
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
      },
      builder: (context, state) {
        final cubit = context.read<SettingsCubit>();
        if (state.isLoading) {
          return const Center(child: CircularProgressIndicator());
        }

        return Center(
          child: ConstrainedBox(
            constraints:
                const BoxConstraints(maxWidth: AppConstants.maxContentWidth),
            child: ListView(
              padding: const EdgeInsets.all(AppConstants.spaceLg),
              children: [
                Wrap(
                  spacing: AppConstants.spaceSm,
                  runSpacing: AppConstants.spaceSm,
                  children: [
                    OutlinedButton.icon(
                      onPressed: () =>
                          context.push(AppConstants.routeConnections),
                      icon: const Icon(Icons.link_rounded),
                      label: const Text('Conexiones'),
                    ),
                    OutlinedButton.icon(
                      onPressed: () => context.push(AppConstants.routeAudit),
                      icon: const Icon(Icons.history_rounded),
                      label: const Text('Auditoría y memoria'),
                    ),
                  ],
                ),
                const SizedBox(height: AppConstants.spaceLg),
                _ThemeSelectorCard(),
                const SizedBox(height: AppConstants.spaceLg),
                _SectionHeader(
                  title: 'Categorías',
                  actionLabel: '+ Nueva categoría',
                  onAction: () => showNewCategoryDialog(context, cubit),
                ),
                for (final cat in state.categories)
                  Card(
                    margin:
                        const EdgeInsets.only(bottom: AppConstants.spaceSm),
                    child: ListTile(
                      title: Text(cat.name),
                      subtitle: Text(SpanishLabels.autonomy(cat.autonomyMode)),
                      trailing: IconButton(
                        icon: const Icon(Icons.delete_outline),
                        onPressed: () => cubit.deleteCategory(cat.id),
                      ),
                    ),
                  ),
                const SizedBox(height: AppConstants.spaceLg),
                _SectionHeader(
                  title: 'Chats y grupos',
                  actionLabel: 'Agregar chat',
                  onAction: () => showAddChatDialog(context, cubit, state),
                ),
                Padding(
                  padding: const EdgeInsets.only(bottom: AppConstants.spaceSm),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: TextButton.icon(
                      onPressed: cubit.refreshAvailableChats,
                      icon: const Icon(Icons.refresh_rounded),
                      label: const Text('Refrescar lista de chats'),
                    ),
                  ),
                ),
                for (final chat in state.chats) ...[
                  Builder(
                    builder: (context) {
                      final hasProposal = chat.discoveryStatus == 'ready' &&
                          chat.discoveryProposal != null;
                      return Card(
                        margin:
                            const EdgeInsets.only(bottom: AppConstants.spaceSm),
                        child: ListTile(
                          onTap: hasProposal
                              ? () => showDiscoveryDialog(context, cubit, chat)
                              : null,
                          title: Text(chat.name),
                          subtitle: Text(
                            'Historial: ${chat.historyDays} días · ${_discoveryLabel(chat.discoveryStatus)}',
                          ),
                          trailing: Wrap(
                            spacing: AppConstants.spaceXs,
                            children: [
                              if (hasProposal)
                                FilledButton.tonal(
                                  onPressed: () => showDiscoveryDialog(
                                    context,
                                    cubit,
                                    chat,
                                  ),
                                  child: const Text('Ver propuesta'),
                                ),
                              if (chat.discoveryStatus == 'failed' ||
                                  (chat.discoveryStatus == 'idle' &&
                                      chat.historyDays > 0))
                                TextButton(
                                  onPressed: () =>
                                      cubit.retryDiscovery(chat.id),
                                  child: Text(
                                    chat.discoveryStatus == 'failed'
                                        ? 'Reintentar'
                                        : 'Analizar',
                                  ),
                                ),
                              IconButton(
                                icon: const Icon(Icons.delete_outline),
                                onPressed: () => cubit.deleteChat(chat.id),
                              ),
                            ],
                          ),
                        ),
                      );
                    },
                  ),
                ],
                const SizedBox(height: AppConstants.spaceLg),
                _SectionHeader(
                  title: 'Reglas',
                  actionLabel: '+ Nueva regla',
                  onAction: () => showNewRuleDialog(context, cubit, state),
                ),
                for (final rule in state.rules)
                  Card(
                    margin:
                        const EdgeInsets.only(bottom: AppConstants.spaceSm),
                    child: ListTile(
                      title: Text(rule.name),
                      subtitle: Text(
                        '${SpanishLabels.autonomy(rule.action)} · Umbral ${rule.confidenceThreshold.toStringAsFixed(2)}',
                      ),
                      trailing: Wrap(
                        spacing: AppConstants.spaceXs,
                        children: [
                          if (state.chats.isNotEmpty)
                            TextButton(
                              onPressed: () => cubit.runDryRun(
                                rule.id,
                                state.chats.first.id,
                              ),
                              child: const Text('Probar con historial'),
                            ),
                          IconButton(
                            icon: const Icon(Icons.delete_outline),
                            onPressed: () => cubit.deleteRule(rule.id),
                          ),
                        ],
                      ),
                    ),
                  ),
                if (state.lastDryRun != null) ...[
                  const SizedBox(height: AppConstants.spaceMd),
                  _DryRunCard(result: state.lastDryRun!),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

String _discoveryLabel(String status) {
  switch (status) {
    case 'analyzing':
      return 'Analizando historial...';
    case 'ready':
      return 'Propuesta lista';
    case 'failed':
      return 'Error al analizar';
    case 'idle':
      return 'Sin analizar';
    default:
      return status;
  }
}

class _ThemeSelectorCard extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final mode = context.watch<ThemeCubit>().state;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Tema', style: Theme.of(context).textTheme.titleSmall),
            const SizedBox(height: AppConstants.spaceSm),
            SegmentedButton<ThemeMode>(
              segments: const [
                ButtonSegment(value: ThemeMode.system, label: Text('Sistema')),
                ButtonSegment(value: ThemeMode.light, label: Text('Claro')),
                ButtonSegment(value: ThemeMode.dark, label: Text('Oscuro')),
              ],
              selected: {mode},
              onSelectionChanged: (selection) =>
                  context.read<ThemeCubit>().setThemeMode(selection.first),
            ),
          ],
        ),
      ),
    );
  }
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader({
    required this.title,
    required this.actionLabel,
    required this.onAction,
  });

  final String title;
  final String actionLabel;
  final VoidCallback onAction;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: AppConstants.spaceSm),
      child: Row(
        children: [
          Expanded(
            child: Text(title, style: Theme.of(context).textTheme.titleMedium),
          ),
          TextButton(onPressed: onAction, child: Text(actionLabel)),
        ],
      ),
    );
  }
}

class _DryRunCard extends StatelessWidget {
  const _DryRunCard({required this.result});

  final DryRunResult result;

  @override
  Widget build(BuildContext context) {
    final f = result.funnel;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Resultado Dry Run (\$0)',
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Text(
              'Total: ${f.total} → Ruido: ${f.noise} → Pasaron: ${f.passed} → Coincidencias: ${f.matched}',
            ),
            const SizedBox(height: AppConstants.spaceSm),
            for (final m in result.matches)
              Text('• [${m.weight.toStringAsFixed(2)}] ${m.body}'),
          ],
        ),
      ),
    );
  }
}
