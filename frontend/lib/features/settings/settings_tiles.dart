import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/theme/theme_cubit.dart';
import '../dash/dash_labels.dart';

class SettingsSectionLabel extends StatelessWidget {
  const SettingsSectionLabel({super.key, required this.title});
  final String title;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(
          left: AppConstants.spaceXs,
          bottom: AppConstants.spaceXs,
        ),
        child: Text(
          title,
          style: Theme.of(context).textTheme.labelLarge?.copyWith(
                color: Theme.of(context).colorScheme.primary,
              ),
        ),
      );
}

class SettingsSectionHeader extends StatelessWidget {
  const SettingsSectionHeader({
    super.key,
    required this.title,
    required this.actionLabel,
    required this.icon,
    required this.onAction,
    this.extraAction,
  });

  final String title;
  final String actionLabel;
  final IconData icon;
  final VoidCallback onAction;
  final Widget? extraAction;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: AppConstants.spaceXs),
        child: Row(
          children: [
            Expanded(
              child: Padding(
                padding: const EdgeInsets.only(left: AppConstants.spaceXs),
                child: Text(
                  title,
                  style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: Theme.of(context).colorScheme.primary,
                      ),
                ),
              ),
            ),
            ?extraAction,
            FilledButton.tonalIcon(
              style: FilledButton.styleFrom(
                visualDensity: VisualDensity.compact,
              ),
              onPressed: onAction,
              icon: Icon(icon, size: 18),
              label: Text(actionLabel),
            ),
          ],
        ),
      );
}

class ThemeInlineRow extends StatelessWidget {
  const ThemeInlineRow({super.key});

  @override
  Widget build(BuildContext context) {
    final mode = context.watch<ThemeCubit>().state;
    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppConstants.spaceLg,
        vertical: AppConstants.spaceMd,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Icon(Icons.palette_outlined, size: 22),
              const SizedBox(width: AppConstants.spaceMd),
              Text('Apariencia', style: Theme.of(context).textTheme.bodyLarge),
            ],
          ),
          const SizedBox(height: AppConstants.spaceSm),
          SizedBox(
            width: double.infinity,
            child: SegmentedButton<ThemeMode>(
              segments: const [
                ButtonSegment(value: ThemeMode.system, label: Text('Sistema')),
                ButtonSegment(value: ThemeMode.light, label: Text('Claro')),
                ButtonSegment(value: ThemeMode.dark, label: Text('Oscuro')),
              ],
              selected: {mode},
              onSelectionChanged: (s) =>
                  context.read<ThemeCubit>().setThemeMode(s.first),
            ),
          ),
        ],
      ),
    );
  }
}

class CategorySettingsTile extends StatelessWidget {
  const CategorySettingsTile({
    super.key,
    required this.cat,
    required this.onEdit,
    required this.onDelete,
  });

  final CategoryDto cat;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) => ListTile(
        leading: const CircleAvatar(
          child: Icon(Icons.folder_outlined, size: 20),
        ),
        title: Text(cat.name),
        subtitle: Text(SpanishLabels.autonomy(cat.autonomyMode)),
        onTap: onEdit,
        trailing: PopupMenuButton<String>(
          onSelected: (v) {
            if (v == 'edit') onEdit();
            if (v == 'delete') onDelete();
          },
          itemBuilder: (_) => const [
            PopupMenuItem(value: 'edit', child: Text('Editar')),
            PopupMenuItem(value: 'delete', child: Text('Eliminar')),
          ],
        ),
      );
}

class ChatSettingsTile extends StatelessWidget {
  const ChatSettingsTile({
    super.key,
    required this.chat,
    required this.categoryName,
    required this.onInspect,
    required this.onProposal,
    required this.onRetry,
    required this.onEdit,
    required this.onDelete,
  });

  final ChatDto chat;
  final String categoryName;
  final VoidCallback onInspect;
  final VoidCallback onProposal;
  final VoidCallback onRetry;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  String _discoveryLabel(String status) => switch (status) {
        'analyzing' => 'Analizando...',
        'ready' => 'Propuesta lista',
        'failed' => 'Error al analizar',
        'idle' => 'Listo',
        _ => status,
      };

  @override
  Widget build(BuildContext context) {
    final hasProposal =
        chat.discoveryStatus == 'ready' && chat.discoveryProposal != null;
    final isGroup = chat.wahaChatId.endsWith('@g.us');

    return ListTile(
      leading: CircleAvatar(
        child: Icon(
          isGroup ? Icons.group_outlined : Icons.person_outline,
          size: 20,
        ),
      ),
      title: Text(chat.name, overflow: TextOverflow.ellipsis),
      subtitle: Text(
        '$categoryName · ${chat.historyDays}d · ${_discoveryLabel(chat.discoveryStatus)}',
        overflow: TextOverflow.ellipsis,
      ),
      onTap: hasProposal ? onProposal : onInspect,
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (hasProposal)
            FilledButton.tonal(
              style: FilledButton.styleFrom(
                visualDensity: VisualDensity.compact,
              ),
              onPressed: onProposal,
              child: const Text('Propuesta'),
            ),
          PopupMenuButton<String>(
            onSelected: (v) {
              switch (v) {
                case 'inspect':
                  onInspect();
                case 'proposal':
                  onProposal();
                case 'retry':
                  onRetry();
                case 'edit':
                  onEdit();
                case 'delete':
                  onDelete();
              }
            },
            itemBuilder: (_) => [
              const PopupMenuItem(
                value: 'inspect',
                child: Text('Ver historial y simular'),
              ),
              if (hasProposal)
                const PopupMenuItem(
                  value: 'proposal',
                  child: Text('Ver propuesta'),
                ),
              const PopupMenuItem(
                value: 'retry',
                child: Text('Re-analizar historial'),
              ),
              const PopupMenuItem(value: 'edit', child: Text('Editar')),
              const PopupMenuItem(value: 'delete', child: Text('Eliminar')),
            ],
          ),
        ],
      ),
    );
  }
}

class RuleSettingsTile extends StatelessWidget {
  const RuleSettingsTile({
    super.key,
    required this.rule,
    required this.categoryName,
    required this.onDryRun,
    required this.onEdit,
    required this.onDelete,
  });

  final RuleDto rule;
  final String categoryName;
  final VoidCallback onDryRun;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) => ListTile(
        leading: const CircleAvatar(
          child: Icon(Icons.rule_rounded, size: 20),
        ),
        title: Text(rule.name, overflow: TextOverflow.ellipsis),
        subtitle: Text(
          '$categoryName · ${SpanishLabels.autonomy(rule.action)} · Umbral ${rule.confidenceThreshold.toStringAsFixed(2)}',
          overflow: TextOverflow.ellipsis,
        ),
        onTap: onEdit,
        trailing: PopupMenuButton<String>(
          onSelected: (v) {
            if (v == 'dry') onDryRun();
            if (v == 'edit') onEdit();
            if (v == 'delete') onDelete();
          },
          itemBuilder: (_) => const [
            PopupMenuItem(
              value: 'dry',
              child: Text('Probar con historial (\$0)'),
            ),
            PopupMenuItem(value: 'edit', child: Text('Editar')),
            PopupMenuItem(value: 'delete', child: Text('Eliminar')),
          ],
        ),
      );
}

class EmptySectionTile extends StatelessWidget {
  const EmptySectionTile({super.key, required this.text});
  final String text;

  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.all(AppConstants.spaceLg),
          child: Text(
            text,
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                ),
          ),
        ),
      );
}

class DryRunResultCard extends StatelessWidget {
  const DryRunResultCard({
    super.key,
    required this.result,
    required this.onClose,
  });

  final DryRunResult result;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    final f = result.funnel;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Resultado Dry Run (\$0)',
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ),
                IconButton(
                  icon: const Icon(Icons.close_rounded, size: 18),
                  onPressed: onClose,
                ),
              ],
            ),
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
