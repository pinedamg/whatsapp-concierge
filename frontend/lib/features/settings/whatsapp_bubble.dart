import 'dart:convert';
import 'package:flutter/gestures.dart';
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';
import '../../core/models/models.dart';
import '../../core/theme/app_theme.dart';

const List<Color> _senderPalette = [
  Color(0xFF00A884),
  Color(0xFF34B7F1),
  Color(0xFFFF7043),
  Color(0xFFAB47BC),
  Color(0xFF26A69A),
  Color(0xFFEC407A),
  Color(0xFF5C6BC0),
  Color(0xFFD4A017),
];

Color _colorForSender(String name) {
  var hash = 0;
  for (final code in name.codeUnits) {
    hash = (hash * 31 + code) & 0x7fffffff;
  }
  return _senderPalette[hash % _senderPalette.length];
}

String _initialsFor(String name) {
  final parts =
      name.trim().split(RegExp(r'\s+')).where((p) => p.isNotEmpty).toList();
  if (parts.isEmpty) return '?';
  if (parts.length == 1) {
    return parts.first.characters.take(2).toString().toUpperCase();
  }
  return (parts.first.characters.first + parts.last.characters.first)
      .toUpperCase();
}

final RegExp _urlRegex = RegExp(r'https?://[^\s]+', caseSensitive: false);

class DateSeparatorPill extends StatelessWidget {
  const DateSeparatorPill({super.key, required this.label});
  final String label;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return Center(
      child: Container(
        margin: const EdgeInsets.symmetric(vertical: 10),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
        decoration: BoxDecoration(
          color: colors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(12),
        ),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelSmall?.copyWith(
                color: colors.onSurfaceVariant,
                fontWeight: FontWeight.w600,
              ),
        ),
      ),
    );
  }
}

class WhatsappMessageBubble extends StatelessWidget {
  const WhatsappMessageBubble({
    super.key,
    required this.msg,
    required this.inCustomNoise,
    required this.onToggleNoise,
  });

  final AnnotatedMessageDto msg;
  final bool inCustomNoise;
  final void Function(bool add) onToggleNoise;

  String _noiseLabel(String reason) => switch (reason) {
        'custom_noise' => 'Ruido propio',
        'default_noise' => 'Ruido común',
        'short_or_empty' => 'Corto / vacío',
        _ => 'Ruido',
      };

  Widget _buildBody(BuildContext context, String text) {
    final baseStyle = Theme.of(context).textTheme.bodyMedium!;
    final linkStyle = baseStyle.copyWith(
      color: Theme.of(context).colorScheme.primary,
      decoration: TextDecoration.underline,
    );

    final spans = <InlineSpan>[];
    var cursor = 0;
    for (final m in _urlRegex.allMatches(text)) {
      if (m.start > cursor) {
        spans.add(TextSpan(text: text.substring(cursor, m.start)));
      }
      final url = m.group(0)!;
      spans.add(
        TextSpan(
          text: url,
          style: linkStyle,
          recognizer: TapGestureRecognizer()
            ..onTap = () {
              final uri = Uri.tryParse(url);
              if (uri != null) {
                launchUrl(uri, mode: LaunchMode.externalApplication);
              }
            },
        ),
      );
      cursor = m.end;
    }
    if (cursor < text.length) {
      spans.add(TextSpan(text: text.substring(cursor)));
    }
    return Text.rich(TextSpan(style: baseStyle, children: spans));
  }

  Widget? _buildThumbnail(BuildContext context) {
    if (msg.mediaThumbBase64.isNotEmpty) {
      try {
        final bytes = base64Decode(msg.mediaThumbBase64);
        return Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(10),
            child: Image.memory(
              bytes,
              width: 220,
              fit: BoxFit.cover,
              errorBuilder: (_, _, _) => _mediaPlaceholder(context),
            ),
          ),
        );
      } catch (_) {}
    }
    if (msg.hasImage) return _mediaPlaceholder(context);
    return null;
  }

  Widget _mediaPlaceholder(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: 4),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.image_outlined,
              size: 16,
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
            const SizedBox(width: 4),
            Text(
              'Foto',
              style: Theme.of(context).textTheme.labelSmall,
            ),
          ],
        ),
      );

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final colors = Theme.of(context).colorScheme;
    final textTheme = Theme.of(context).textTheme;
    final sender = msg.isFromMe
        ? 'Vos'
        : (msg.senderName.isEmpty ? 'Contacto' : msg.senderName);
    final senderColor = _colorForSender(sender);

    final incomingBg = isDark ? const Color(0xFF1F2C34) : Colors.white;
    final outgoingBg =
        isDark ? const Color(0xFF005C4B) : const Color(0xFFD9FDD3);
    final bg = msg.isFromMe ? outgoingBg : incomingBg;

    final radius = BorderRadius.only(
      topLeft: Radius.circular(msg.isFromMe ? 14 : 4),
      topRight: Radius.circular(msg.isFromMe ? 4 : 14),
      bottomLeft: const Radius.circular(14),
      bottomRight: const Radius.circular(14),
    );

    final thumb = _buildThumbnail(context);

    final bubble = Opacity(
      opacity: msg.isNoise ? 0.58 : 1.0,
      child: Container(
        constraints: BoxConstraints(
          maxWidth: MediaQuery.sizeOf(context).width * 0.78,
        ),
        padding: const EdgeInsets.fromLTRB(10, 6, 6, 6),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: radius,
          border: msg.wouldTriggerLlm
              ? Border.all(color: AppTheme.successColor, width: 1.5)
              : null,
          boxShadow: [
            BoxShadow(
              color: Colors.black.withValues(alpha: isDark ? 0.25 : 0.06),
              blurRadius: 2,
              offset: const Offset(0, 1),
            ),
          ],
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (!msg.isFromMe)
                  Flexible(
                    child: Text(
                      sender,
                      style: textTheme.labelSmall?.copyWith(
                        color: senderColor,
                        fontWeight: FontWeight.w700,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                const SizedBox(width: 6),
                if (msg.body.trim().isNotEmpty)
                  PopupMenuButton<bool>(
                    iconSize: 15,
                    padding: EdgeInsets.zero,
                    constraints: const BoxConstraints(),
                    tooltip: 'Ajustar ruido',
                    onSelected: onToggleNoise,
                    itemBuilder: (_) => [
                      if (inCustomNoise)
                        const PopupMenuItem(
                          value: false,
                          child: Text('Quitar de ruido'),
                        )
                      else
                        const PopupMenuItem(
                          value: true,
                          child: Text('Marcar como ruido'),
                        ),
                    ],
                  ),
              ],
            ),
            ?thumb,
            if (msg.body.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(right: 6),
                child: _buildBody(context, msg.body),
              ),
            if (msg.ocrText.trim().isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 4, right: 6),
                child: Text(
                  'OCR: ${msg.ocrText.trim()}',
                  style: textTheme.labelSmall?.copyWith(
                    color: colors.onSurfaceVariant,
                    fontStyle: FontStyle.italic,
                  ),
                ),
              ),
            const SizedBox(height: 3),
            Padding(
              padding: const EdgeInsets.only(right: 4),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (msg.isNoise)
                    _MiniBadge(
                      label: _noiseLabel(msg.noiseReason),
                      bg: colors.surfaceContainerHighest,
                    ),
                  if (msg.wouldTriggerLlm)
                    _MiniBadge(
                      label:
                          '${msg.matchedRuleName.isNotEmpty ? msg.matchedRuleName : "Regla"} · ${msg.score.toStringAsFixed(2)}',
                      bg: AppTheme.successColor.withValues(alpha: 0.22),
                    ),
                  if (msg.isNoise || msg.wouldTriggerLlm)
                    const SizedBox(width: 6),
                  Text(
                    DateFormat('HH:mm').format(msg.timestamp.toLocal()),
                    style: textTheme.labelSmall?.copyWith(
                      fontSize: 10,
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                  if (msg.isFromMe) ...[
                    const SizedBox(width: 3),
                    const Icon(
                      Icons.done_all_rounded,
                      size: 13,
                      color: Color(0xFF53BDEB),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: Row(
        mainAxisAlignment:
            msg.isFromMe ? MainAxisAlignment.end : MainAxisAlignment.start,
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          if (!msg.isFromMe) ...[
            CircleAvatar(
              radius: 13,
              backgroundColor: senderColor.withValues(alpha: 0.2),
              child: Text(
                _initialsFor(sender),
                style: TextStyle(
                  fontSize: 10,
                  fontWeight: FontWeight.w700,
                  color: senderColor,
                ),
              ),
            ),
            const SizedBox(width: 6),
          ],
          Flexible(child: bubble),
        ],
      ),
    );
  }
}

class _MiniBadge extends StatelessWidget {
  const _MiniBadge({required this.label, required this.bg});
  final String label;
  final Color bg;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(8),
        ),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelSmall?.copyWith(fontSize: 10),
        ),
      );
}
