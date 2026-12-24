import 'dart:async';
import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:whatsapp_concierge/core/network/sse_client.dart';

void main() {
  test('parseChunks ignores keepalive comments and parses event + data', () {
    const raw = '''
: keepalive

event: approval.created
id: evt-1
data: {"approval_id":"a1","pending_count":2}

event: thread.created
data: {"thread_id":"t1"}

''';
    final events = SseClient.parseChunks(raw);
    expect(events, hasLength(2));
    expect(events[0].event, 'approval.created');
    expect(events[0].id, 'evt-1');
    expect(events[0].jsonData?['approval_id'], 'a1');
    expect(events[1].event, 'thread.created');
    expect(events[1].jsonData?['thread_id'], 't1');
  });

  test('reconnects with backoff and does not duplicate listeners', () async {
    var attempts = 0;
    final received = <SseEvent>[];
    final client = SseClient(
      baseUrlProvider: () => 'https://example.test',
      tokenProvider: () => 'tok',
      initialBackoff: const Duration(milliseconds: 20),
      maxBackoff: const Duration(milliseconds: 80),
      clientFactory: () {
        attempts++;
        return _FakeHttpClient((req) async {
          expect(req.headers['Authorization'], 'Bearer tok');
          if (attempts == 1) {
            throw Exception('drop');
          }
          final controller = StreamController<List<int>>();
          controller.add(
            utf8.encode('event: health.changed\ndata: {"status":"connected"}\n\n'),
          );
          unawaited(controller.close());
          return http.StreamedResponse(controller.stream, 200);
        });
      },
    );

    final sub = client.events.listen(received.add);
    client.connect();
    await Future<void>.delayed(const Duration(milliseconds: 120));
    client.disconnect();
    await sub.cancel();
    await client.dispose();

    expect(attempts, greaterThanOrEqualTo(2));
    expect(received.where((e) => e.event == 'health.changed'), isNotEmpty);
  });
}

class _FakeHttpClient extends http.BaseClient {
  _FakeHttpClient(this._handler);

  final Future<http.StreamedResponse> Function(http.BaseRequest request) _handler;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) =>
      _handler(request);
}
