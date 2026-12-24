import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';
import '../../../core/theme/app_theme.dart';
import '../dash_labels.dart';
import 'thread_messages_view.dart';

class ApprovalCard extends StatefulWidget {
  const ApprovalCard({
    super.key,
    required this.card,
    required this.highlighted,
    required this.messages,
    required this.ruleName,
    required this.onExpand,
    required this.onApprove,
    required this.onEdit,
    required this.onReject,
    required this.onQuickReply,
  });

  final ApprovalCardDto card;
  final bool highlighted;
  final List<ThreadMessageDto>? messages;
  final String ruleName;
  final VoidCallback onExpand;
  final VoidCallback onApprove;
  final VoidCallback onEdit;
  final void Function(String? reason) onReject;
  final void Function(String text, String? replyToMessageId) onQuickReply;

  @override
  State<ApprovalCard> createState() => _ApprovalCardState();
}

class _ApprovalCardState extends State<ApprovalCard> {
  bool _expanded = false;
  bool _showRejectChips = false;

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
    final card = widget.card;

    return Card(
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppConstants.radiusMd),
        side: BorderSide(
          color: widget.highlighted ? colors.primary : colors.outlineVariant,
          width: widget.highlighted
              ? AppConstants.highlightBorderWidth
              : AppConstants.borderWidth,
        ),
      ),
      child: Padding(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Flexible(
                  child: Text(
                    '${card.chatName} · ${card.categoryName}',
                    style: textTheme.labelMedium?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                const SizedBox(width: AppConstants.spaceSm),
                _ActionBadge(
                  action: card.proposedAction,
                  calendarEnabled: card.proposedPayload.calendarEnabled,
                ),
              ],
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Text(card.title, style: textTheme.titleMedium),
            const SizedBox(height: AppConstants.spaceXs),
            Text(card.summary, style: textTheme.bodyMedium),
            if (card.fallSafeReason != null &&
                card.fallSafeReason!.isNotEmpty) ...[
              const SizedBox(height: AppConstants.spaceSm),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppConstants.spaceSm,
                  vertical: AppConstants.spaceXs,
                ),
                decoration: BoxDecoration(
                  color: AppTheme.warningColor.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(AppConstants.radiusSm),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.warning_amber_rounded,
                      size: AppConstants.iconSizeSm,
                      color: AppTheme.warningColor,
                    ),
                    const SizedBox(width: AppConstants.spaceXs),
                    Text(
                      SpanishLabels.fallSafeReason(card.fallSafeReason),
                      style: textTheme.labelSmall?.copyWith(
                        color: AppTheme.warningColor,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: AppConstants.spaceMd),
            Wrap(
              spacing: AppConstants.spaceSm,
              runSpacing: AppConstants.spaceSm,
              children: [
                FilledButton.icon(
                  onPressed: widget.onApprove,
                  icon: const Icon(
                    Icons.check_rounded,
                    size: AppConstants.iconSizeSm,
                  ),
                  label: const Text('Aprobar'),
                ),
                OutlinedButton.icon(
                  onPressed: widget.onEdit,
                  icon: const Icon(
                    Icons.edit_outlined,
                    size: AppConstants.iconSizeSm,
                  ),
                  label: const Text('Editar'),
                ),
                TextButton.icon(
                  onPressed: () {
                    if (_showRejectChips) {
                      widget.onReject(null);
                    } else {
                      setState(() => _showRejectChips = true);
                    }
                  },
                  icon: const Icon(
                    Icons.close_rounded,
                    size: AppConstants.iconSizeSm,
                  ),
                  label: Text(_showRejectChips ? 'Descartar' : 'Rechazar'),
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
            if (_showRejectChips) ...[
              const SizedBox(height: AppConstants.spaceSm),
              Wrap(
                spacing: AppConstants.spaceSm,
                runSpacing: AppConstants.spaceXs,
                children: [
                  for (final reason in const [
                    'not_an_event',
                    'duplicate',
                    'noise',
                  ])
                    ActionChip(
                      label: Text(SpanishLabels.rejectionReason(reason)),
                      onPressed: () => widget.onReject(reason),
                    ),
                ],
              ),
            ],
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
                  ruleName: widget.ruleName.isNotEmpty
                      ? widget.ruleName
                      : card.ruleName,
                  onQuickReply: widget.onQuickReply,
                ),
            ],
          ],
        ),
      ),
    );
  }
}

class _ActionBadge extends StatelessWidget {
  const _ActionBadge({required this.action, required this.calendarEnabled});

  final String action;
  final bool calendarEnabled;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final label = calendarEnabled
        ? 'Calendar'
        : SpanishLabels.proposedAction(action);

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppConstants.spaceSm,
        vertical: AppConstants.spaceXs,
      ),
      decoration: BoxDecoration(
        color: colors.secondaryContainer,
        borderRadius: BorderRadius.circular(AppConstants.radiusPill),
      ),
      child: Text(
        label,
        style: Theme.of(context).textTheme.labelSmall?.copyWith(
              color: colors.onSecondaryContainer,
            ),
      ),
    );
  }
}
