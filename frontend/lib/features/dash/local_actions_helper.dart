class LocalActionsHelper {
  static final RegExp _cbuRegex = RegExp(r'\b\d{22}\b');
  static final RegExp _aliasHintRegex = RegExp(
    r'(?:alias|cbu|transfer[ií]r|cvu)[\s:.-]*([a-zA-Z0-9._-]{4,40})',
    caseSensitive: false,
  );
  static final RegExp _dottedAliasRegex = RegExp(
    r'\b[a-z]{3,}\.[a-z]{3,}(?:\.[a-z0-9]{2,})?\b',
    caseSensitive: false,
  );

  /// Extracts a probable Argentine payment alias or CBU/CVU from message text.
  static String? extractPaymentHandle(String text) {
    final cbuMatch = _cbuRegex.firstMatch(text);
    if (cbuMatch != null) return cbuMatch.group(0);

    final hintMatch = _aliasHintRegex.firstMatch(text);
    if (hintMatch != null) {
      final candidate = hintMatch.group(1)?.trim() ?? '';
      if (candidate.contains('.') || RegExp(r'^\d{10,}$').hasMatch(candidate)) {
        return candidate;
      }
    }

    final lower = text.toLowerCase();
    if (lower.contains('alias') ||
        lower.contains('transfer') ||
        lower.contains('pag') ||
        lower.contains('mp') ||
        lower.contains('cbu')) {
      final dotted = _dottedAliasRegex.firstMatch(text);
      if (dotted != null) return dotted.group(0);
    }
    return null;
  }
}
