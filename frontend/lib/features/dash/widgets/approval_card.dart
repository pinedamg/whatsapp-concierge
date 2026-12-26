import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';
import '../../../core/theme/app_theme.dart';
import '../dash_labels.dart';
import '../local_actions_helper.dart';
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
    this.onApproveWithPayload,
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
  final void Function(ProposedPayloadDto payload)? onApproveWithPayload;
  final VoidCallback onEdit;
  final void Function(String? reason) onReject;
  final void Function(String text, String? replyToMessageId) onQuickReply;

  @override
  State<ApprovalCard> createState() => _ApprovalCardState();
}

class _ApprovalCardState extends State<ApprovalCard> {
  bool _expanded = false;
  bool _showRejectChips = false;
  late bool _calendarEnabled;

  @override
  void initState() {
    super.initState();
    _calendarEnabled = widget.card.proposedPayload.calendarEnabled;
  }

  @override
  void didUpdateWidget(covariant ApprovalCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.card.id != widget.card.id ||
        oldWidget.card.proposedPayload.calendarEnabled !=
            widget.card.proposedPayload.calendarEnabled) {
      _calendarEnabled = widget.card.proposedPayload.calendarEnabled;
    }
  }

  void _toggleExpand() {
    setState(() => _expanded = !_expanded);
    if (_expanded) widget.onExpand();
  }

  void _handleApprove() {
    final original = widget.card.proposedPayload;
    if (_calendarEnabled != original.calendarEnabled &&
        widget.onApproveWithPayload != null) {
      widget.onApproveWithPayload!(
        original.copyWith(calendarEnabled: _calendarEnabled),
      );
      return;
    }
    widget.onApprove();
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;
    final card = widget.card;
    final payload = card.proposedPayload;
    final paymentHandle = LocalActionsHelper.extractPaymentHandle(
      '${card.summary} ${payload.replyText}',
    );
    final hasCalendarPreview =
        payload.date.isNotEmpty || payload.location.isNotEmpty;
    final hasReplyPreview = payload.replyText.trim().isNotEmpty;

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
                  calendarEnabled: _calendarEnabled,
                ),
              ],
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Text(card.title, style: textTheme.titleMedium),
            const SizedBox(height: AppConstants.spaceXs),
            Text(card.summary, style: textTheme.bodyMedium),
            if (card.ruleName.isNotEmpty) ...[
              const SizedBox(height: AppConstants.spaceXs),
              Text(
                'Regla: ${card.ruleName}',
                style: textTheme.labelSmall?.copyWith(
                  color: colors.onSurfaceVariant,
                ),
              ),
            ],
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
                    Flexible(
                      child: Text(
                        SpanishLabels.fallSafeReason(card.fallSafeReason),
                        style: textTheme.labelSmall?.copyWith(
                          color: AppTheme.warningColor,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
            if (hasCalendarPreview || hasReplyPreview) ...[
              const SizedBox(height: AppConstants.spaceMd),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(AppConstants.spaceMd),
                decoration: BoxDecoration(
                  color: colors.surfaceContainerHighest.withValues(alpha: 0.45),
                  borderRadius: BorderRadius.circular(AppConstants.radiusSm),
                  border: Border.all(
                    color: colors.outlineVariant,
                    width: AppConstants.borderWidth,
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (hasCalendarPreview)
                      Row(
                        children: [
                          const Icon(
                            Icons.event_outlined,
                            size: AppConstants.iconSizeSm,
                          ),
                          const SizedBox(width: AppConstants.spaceXs),
                          Expanded(
                            child: Text(
                              [
                                if (payload.date.isNotEmpty) payload.date,
                                if (payload.time.isNotEmpty) payload.time,
                                if (payload.location.isNotEmpty)
                                  payload.location,
                              ].join(' · '),
                              style: textTheme.bodySmall,
                            ),
                          ),
                          Switch.adaptive(
                            value: _calendarEnabled,
                            onChanged: (v) =>
                                setState(() => _calendarEnabled = v),
                          ),
                        ],
                      ),
                    if (hasCalendarPreview && hasReplyPreview)
                      const SizedBox(height: AppConstants.spaceXs),
                    if (hasReplyPreview)
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Icon(
                            Icons.reply_rounded,
                            size: AppConstants.iconSizeSm,
                          ),
                          const SizedBox(width: AppConstants.spaceXs),
                          Expanded(
                            child: Text(
                              'Enviará al grupo: "${payload.replyText.trim()}"',
                              style: textTheme.bodySmall,
                            ),
                          ),
                        ],
                      ),
                  ],
                ),
              ),
            ],
            if (paymentHandle != null) ...[
              const SizedBox(height: AppConstants.spaceSm),
              ActionChip(
                avatar: const Icon(Icons.copy_rounded, size: 16),
                label: Text('Copiar alias: $paymentHandle'),
                onPressed: () {
                  Clipboard.setData(ClipboardData(text: paymentHandle));
                  ScaffoldMessenger.of(context).showSnackBar(
                    SnackBar(content: Text('Copiado: $paymentHandle')),
                  );
                },
              ),
            ],
            const SizedBox(height: AppConstants.spaceMd),
            Wrap(
              spacing: AppConstants.spaceSm,
              runSpacing: AppConstants.spaceSm,
              children: [
                FilledButton.icon(
                  onPressed: _handleApprove,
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
