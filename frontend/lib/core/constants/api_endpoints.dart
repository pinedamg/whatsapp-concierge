abstract final class ApiEndpoints {
  static const String apiPrefix = '/api/v1';

  // Health & events
  static const String healthz = '/healthz';
  static const String health = '$apiPrefix/health';
  static const String events = '$apiPrefix/events';

  // Dash & threads
  static const String dashPending = '$apiPrefix/dash/pending';
  static String categoryThreads(String categoryId) =>
      '$apiPrefix/dash/categories/$categoryId/threads';
  static String threadMessages(String threadId) =>
      '$apiPrefix/threads/$threadId/messages';
  static String threadReply(String threadId) =>
      '$apiPrefix/threads/$threadId/reply';
  static String threadRead(String threadId) =>
      '$apiPrefix/threads/$threadId/read';
  static String threadSchedule(String threadId) =>
      '$apiPrefix/threads/$threadId/schedule';

  // Approvals & server-backed Undo
  static String approvalApprove(String approvalId) =>
      '$apiPrefix/approvals/$approvalId/approve';
  static String approvalUndo(String approvalId) =>
      '$apiPrefix/approvals/$approvalId/undo';
  static String approvalPatch(String approvalId) =>
      '$apiPrefix/approvals/$approvalId';
  static String approvalReject(String approvalId) =>
      '$apiPrefix/approvals/$approvalId/reject';

  // Categories
  static const String categories = '$apiPrefix/categories';
  static String categoryById(String id) => '$apiPrefix/categories/$id';

  // Chats & discovery
  static const String chats = '$apiPrefix/chats';
  static const String chatsBatch = '$apiPrefix/chats/batch';
  static String chatById(String id) => '$apiPrefix/chats/$id';
  static const String chatsRefresh = '$apiPrefix/chats/refresh';
  static String chatDiscoveryApply(String id) =>
      '$apiPrefix/chats/$id/discovery/apply';
  static String chatDiscoveryRetry(String id) =>
      '$apiPrefix/chats/$id/discovery/retry';
  static String chatDiscoveryPreview(String id) =>
      '$apiPrefix/chats/$id/discovery/preview';
  static String chatMessages(String id) => '$apiPrefix/chats/$id/messages';
  static String chatSandboxSimulate(String id) =>
      '$apiPrefix/chats/$id/sandbox/simulate';

  // Rules & dry run
  static const String rules = '$apiPrefix/rules';
  static String ruleById(String id) => '$apiPrefix/rules/$id';
  static String ruleDryRun(String id) => '$apiPrefix/rules/$id/dry-run';

  // Settings LLM
  static const String settingsLlm = '$apiPrefix/settings/llm';
  static const String settingsLlmTest = '$apiPrefix/settings/llm/test';
  static const String settingsLlmModels = '$apiPrefix/settings/llm/models';

  // Connections
  static const String wahaQr = '$apiPrefix/connections/waha/qr';
  static const String calendarAuthUrl = '$apiPrefix/connections/calendar/auth-url';

  // FCM
  static const String fcmToken = '$apiPrefix/devices/fcm-token';

  // Audit & corrections
  static const String audit = '$apiPrefix/audit';
  static const String corrections = '$apiPrefix/corrections';
  static String correctionById(String id) => '$apiPrefix/corrections/$id';

  // Headers
  static const String headerAuthorization = 'Authorization';
  static const String headerTraceId = 'X-Trace-Id';
  static const String headerAccept = 'Accept';
  static const String headerLastEventId = 'Last-Event-ID';
  static const String bearerPrefix = 'Bearer ';
  static const String contentTypeEventStream = 'text/event-stream';

  // SSE Event Names
  static const String sseApprovalCreated = 'approval.created';
  static const String sseApprovalUpdated = 'approval.updated';
  static const String sseThreadCreated = 'thread.created';
  static const String sseDiscoveryStatus = 'discovery.status';
  static const String sseHealthChanged = 'health.changed';
}
