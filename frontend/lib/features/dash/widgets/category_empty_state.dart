import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';
import '../../../core/theme/app_theme.dart';
import '../dash_labels.dart';
import '../dash_state.dart';

class CategoryEmptyState extends StatelessWidget {
  const CategoryEmptyState({super.key, required this.state});

  final DashState state;

  String _pulseText(SystemHealth? health) {
    if (health == null) return 'Verificando estado de WhatsApp...';
    if (!health.isWahaConnected) return 'WhatsApp desconectado';
    final last = health.waha.lastWebhookAt;
    if (last == null) {
      return 'WAHA conectado · Esperando primer mensaje en vivo';
    }
    final mins = DateTime.now().toUtc().difference(last.toUtc()).inMinutes;
    if (mins < 1) return 'WAHA conectado · Último mensaje en vivo: recién';
    if (mins < 60) {
      return 'WAHA conectado · Último mensaje en vivo: hace $mins min';
    }
    final hours = mins ~/ 60;
    return 'WAHA conectado · Último mensaje en vivo: hace $hours h';
  }

  @override
  Widget build(BuildContext context) {
    if (state.unreadOnly) {
      return Center(
        child: Text(
          'No hay hilos sin leer.',
          style: Theme.of(context).textTheme.bodyLarge,
        ),
      );
    }

    final catId = state.selectedCategoryId;
    final category = state.categories.where((c) => c.id == catId).firstOrNull;
    final catChats = state.chats.where((c) => c.categoryId == catId).toList();
    final activeRules = state.rules
        .where((r) => r.categoryId == catId && r.enabled)
        .toList();
    final health = state.health;
    final isConnected = health?.isWahaConnected ?? false;

    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;

    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 520),
        child: Card(
          margin: const EdgeInsets.all(AppConstants.spaceLg),
          child: Padding(
            padding: const EdgeInsets.all(AppConstants.spaceXl),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Icon(Icons.radar_rounded, color: colors.primary),
                    const SizedBox(width: AppConstants.spaceSm),
                    Expanded(
                      child: Text(
                        category != null
                            ? 'Escuchando ${category.name}'
                            : 'Escuchando en tiempo real',
                        style: textTheme.titleMedium,
                      ),
                    ),
                    if (category != null)
                      Chip(
                        visualDensity: VisualDensity.compact,
                        label: Text(
                          SpanishLabels.autonomy(category.autonomyMode),
                        ),
                      ),
                  ],
                ),
                const SizedBox(height: AppConstants.spaceMd),
                Row(
                  children: [
                    Container(
                      width: AppConstants.statusDotSize,
                      height: AppConstants.statusDotSize,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        color: isConnected
                            ? AppTheme.successColor
                            : AppTheme.warningColor,
                      ),
                    ),
                    const SizedBox(width: AppConstants.spaceSm),
                    Expanded(
                      child: Text(
                        _pulseText(health),
                        style: textTheme.bodySmall,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: AppConstants.spaceSm),
                Text(
                  catChats.isEmpty
                      ? 'Todavía no hay chats asignados a esta categoría.'
                      : 'Chats: ${catChats.map((c) => c.name).join(', ')} · ${activeRules.length} ${activeRules.length == 1 ? 'regla activa' : 'reglas activas'}',
                  style: textTheme.bodyMedium?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: AppConstants.spaceSm),
                Text(
                  'El historial importado no genera tarjetas viejas. Las nuevas tarjetas aparecerán acá cuando entren mensajes que coincidan con tus reglas.',
                  style: textTheme.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: AppConstants.spaceLg),
                Wrap(
                  spacing: AppConstants.spaceSm,
                  runSpacing: AppConstants.spaceSm,
                  children: [
                    if (catChats.isNotEmpty)
                      FilledButton.icon(
                        onPressed: () => context.push(
                          '/settings/chats/${catChats.first.id}/inspector',
                        ),
                        icon: const Icon(Icons.chat_bubble_outline_rounded),
                        label: const Text('Ver historial y simular'),
                      ),
                    OutlinedButton.icon(
                      onPressed: () => context.go(AppConstants.routeSettings),
                      icon: const Icon(Icons.settings_outlined),
                      label: const Text('Ir a Settings'),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
