import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';

class ThreadMessagesView extends StatefulWidget {
  const ThreadMessagesView({
    super.key,
    required this.messages,
    required this.ruleName,
    required this.onQuickReply,
  });

  final List<ThreadMessageDto> messages;
  final String ruleName;
  final void Function(String text, String? replyToMessageId) onQuickReply;

  @override
  State<ThreadMessagesView> createState() => _ThreadMessagesViewState();
}

class _ThreadMessagesViewState extends State<ThreadMessagesView> {
  final TextEditingController _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  String? get _primaryMessageId {
    for (final msg in widget.messages) {
      if (msg.isKeyMessage) {
        return msg.wahaMessageId.isNotEmpty ? msg.wahaMessageId : msg.id;
      }
    }
    if (widget.messages.isEmpty) return null;
    final first = widget.messages.first;
    return first.wahaMessageId.isNotEmpty ? first.wahaMessageId : first.id;
  }

  void _send() {
    final text = _controller.text.trim();
    if (text.isEmpty) return;
    widget.onQuickReply(text, _primaryMessageId);
    _controller.clear();
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (widget.ruleName.isNotEmpty) ...[
          Row(
            children: [
              Icon(
                Icons.rule_folder_outlined,
                size: AppConstants.iconSizeSm,
                color: colors.primary,
              ),
              const SizedBox(width: AppConstants.spaceXs),
              Text(
                'Regla disparada: ${widget.ruleName}',
                style: textTheme.labelMedium?.copyWith(color: colors.primary),
              ),
            ],
          ),
          const SizedBox(height: AppConstants.spaceSm),
        ],
        if (widget.messages.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: AppConstants.spaceSm),
            child: Text(
              'Sin mensajes detallados.',
              style: textTheme.bodySmall?.copyWith(
                color: colors.onSurfaceVariant,
              ),
            ),
          )
        else
          for (final msg in widget.messages)
            Container(
              margin: const EdgeInsets.only(bottom: AppConstants.spaceSm),
              padding: const EdgeInsets.all(AppConstants.spaceMd),
              decoration: BoxDecoration(
                color: msg.isKeyMessage
                    ? colors.primaryContainer.withValues(alpha: 0.45)
                    : colors.surfaceContainerHighest.withValues(alpha: 0.5),
                borderRadius: BorderRadius.circular(AppConstants.radiusSm),
                border: msg.isKeyMessage
                    ? Border.all(
                        color: colors.primary.withValues(alpha: 0.5),
                        width: AppConstants.borderWidth,
                      )
                    : null,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          msg.isFromMe
                              ? 'Vos'
                              : (msg.senderName.isEmpty
                                  ? 'Contacto'
                                  : msg.senderName),
                          style: textTheme.labelMedium?.copyWith(
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      if (msg.isKeyMessage)
                        Padding(
                          padding: const EdgeInsets.only(
                            right: AppConstants.spaceSm,
                          ),
                          child: Icon(
                            Icons.star_rounded,
                            size: AppConstants.iconSizeSm,
                            color: colors.primary,
                          ),
                        ),
                      Text(
                        DateFormat('HH:mm').format(msg.timestamp.toLocal()),
                        style: textTheme.labelSmall?.copyWith(
                          color: colors.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppConstants.spaceXs),
                  Text(msg.body, style: textTheme.bodyMedium),
                ],
              ),
            ),
        const SizedBox(height: AppConstants.spaceSm),
        Row(
          children: [
            Expanded(
              child: TextField(
                controller: _controller,
                textInputAction: TextInputAction.send,
                onSubmitted: (_) => _send(),
                decoration: const InputDecoration(
                  hintText: 'Respuesta rápida (citada al mensaje clave)...',
                  isDense: true,
                ),
              ),
            ),
            const SizedBox(width: AppConstants.spaceSm),
            IconButton.filled(
              onPressed: _send,
              tooltip: 'Enviar respuesta',
              icon: const Icon(Icons.send_rounded),
            ),
          ],
        ),
      ],
    );
  }
}
