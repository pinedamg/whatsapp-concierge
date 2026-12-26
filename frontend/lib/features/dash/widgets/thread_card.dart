import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';
import '../dash_labels.dart';
import '../local_actions_helper.dart';
import 'thread_messages_view.dart';

class ThreadCard extends StatefulWidget {
  const ThreadCard({
    super.key,
    required this.thread,
    required this.messages,
    required this.ruleName,
    required this.onExpand,
    required this.onMarkRead,
    required this.onSchedule,
    required this.onQuickReply,
  });

  final ThreadCardDto thread;
  final List<ThreadMessageDto>? messages;
  final String ruleName;
  final VoidCallback onExpand;
  final VoidCallback onMarkRead;
  final VoidCallback onSchedule;
  final void Function(String text, String? replyToMessageId) onQuickReply;

  @override
  State<ThreadCard> createState() => _ThreadCardState();
}

class _ThreadCardState extends State<ThreadCard> {
  bool _expanded = false;

  void _toggleExpand() {
    setState(() => _expanded = !_expanded);
    if (_expanded) {
      widget.onExpand();
    }
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;
    final thread = widget.thread;
    final badge = thread.executionBadge;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                if (!thread.isRead)
                  Container(
                    width: AppConstants.statusDotSize,
                    height: AppConstants.statusDotSize,
                    margin: const EdgeInsets.only(right: AppConstants.spaceSm),
                    decoration: BoxDecoration(
                      color: colors.primary,
                      shape: BoxShape.circle,
                    ),
                  ),
                Expanded(
                  child: Text(
                    thread.chatName,
                    style: textTheme.labelMedium?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                if (badge != null && badge.isNotEmpty)
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppConstants.spaceSm,
                      vertical: AppConstants.spaceXs,
                    ),
                    decoration: BoxDecoration(
                      color: colors.tertiaryContainer,
                      borderRadius:
                          BorderRadius.circular(AppConstants.radiusPill),
                    ),
                    child: Text(
                      SpanishLabels.executionBadge(badge),
                      style: textTheme.labelSmall?.copyWith(
                        color: colors.onTertiaryContainer,
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Text(
              thread.title,
              style: textTheme.titleMedium?.copyWith(
                fontWeight: thread.isRead ? FontWeight.normal : FontWeight.w600,
              ),
            ),
            const SizedBox(height: AppConstants.spaceXs),
            Text(thread.summary, style: textTheme.bodyMedium),
            Builder(
              builder: (context) {
                final paymentHandle =
                    LocalActionsHelper.extractPaymentHandle(thread.summary);
                if (paymentHandle == null) return const SizedBox.shrink();
                return Padding(
                  padding: const EdgeInsets.only(top: AppConstants.spaceSm),
                  child: ActionChip(
                    avatar: const Icon(Icons.copy_rounded, size: 16),
                    label: Text('Copiar alias: $paymentHandle'),
                    onPressed: () {
                      Clipboard.setData(ClipboardData(text: paymentHandle));
                      ScaffoldMessenger.of(context).showSnackBar(
                        SnackBar(content: Text('Copiado: $paymentHandle')),
                      );
                    },
                  ),
                );
              },
            ),
            const SizedBox(height: AppConstants.spaceMd),
            Wrap(
              spacing: AppConstants.spaceSm,
              runSpacing: AppConstants.spaceSm,
              children: [
                if (!thread.isRead)
                  TextButton.icon(
                    onPressed: widget.onMarkRead,
                    icon: const Icon(
                      Icons.mark_email_read_outlined,
                      size: AppConstants.iconSizeSm,
                    ),
                    label: const Text('Marcar como leído'),
                  ),
                if (thread.calendarEventId == null ||
                    thread.calendarEventId!.isEmpty)
                  OutlinedButton.icon(
                    onPressed: widget.onSchedule,
                    icon: const Icon(
                      Icons.calendar_today_outlined,
                      size: AppConstants.iconSizeSm,
                    ),
                    label: const Text('Agendar igual'),
                  ),
                TextButton.icon(
                  onPressed: _toggleExpand,
                  icon: Icon(
                    _expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: AppConstants.iconSizeSm,
                  ),
                  label: Text(_expanded ? 'Ocultar hilo' : 'Ver hilo'),
                ),
              ],
            ),
            if (_expanded) ...[
              const Divider(height: AppConstants.spaceXl),
              if (widget.messages == null)
                const Center(
                  child: Padding(
                    padding: EdgeInsets.all(AppConstants.spaceMd),
                    child: CircularProgressIndicator(),
                  ),
                )
              else
                ThreadMessagesView(
                  messages: widget.messages!,
                  ruleName: widget.ruleName,
                  onQuickReply: widget.onQuickReply,
                ),
            ],
          ],
        ),
      ),
    );
  }
}
