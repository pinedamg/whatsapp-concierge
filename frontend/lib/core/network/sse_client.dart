import 'dart:async';
import 'dart:convert';
import 'package:equatable/equatable.dart';
import 'package:fetch_client/fetch_client.dart';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import '../constants/api_endpoints.dart';
import '../constants/app_constants.dart';

class SseEvent extends Equatable {
  const SseEvent({
    required this.event,
    required this.data,
    this.id,
  });

  final String event;
  final String data;
  final String? id;

  Map<String, dynamic>? get jsonData {
    try {
      final decoded = jsonDecode(data);
      return decoded is Map<String, dynamic> ? decoded : null;
    } catch (_) {
      return null;
    }
  }

  @override
  List<Object?> get props => [event, data, id];
}

typedef SseHttpClientFactory = http.Client Function();

class SseClient {
  SseClient({
    required this._baseUrlProvider,
    required this._tokenProvider,
    SseHttpClientFactory? clientFactory,
    this._initialBackoff = AppConstants.sseInitialBackoff,
    this._maxBackoff = AppConstants.sseMaxBackoff,
  }) : _clientFactory = clientFactory ?? _defaultClientFactory;

  static http.Client _defaultClientFactory() {
    if (kIsWeb) {
      return FetchClient(mode: RequestMode.cors);
    }
    return http.Client();
  }

  final String? Function() _baseUrlProvider;
  final String? Function() _tokenProvider;
  final SseHttpClientFactory _clientFactory;
  final Duration _initialBackoff;
  final Duration _maxBackoff;

  final StreamController<SseEvent> _controller =
      StreamController<SseEvent>.broadcast();

  StreamSubscription<String>? _lineSubscription;
  http.Client? _httpClient;
  Timer? _reconnectTimer;
  String? _lastEventId;
  bool _shouldRun = false;
  int _attempt = 0;

  Stream<SseEvent> get events => _controller.stream;
  bool get isConnected => _lineSubscription != null;

  void connect() {
    _shouldRun = true;
    _attempt = 0;
    _cancelActiveConnection();
    unawaited(_openStream());
  }

  void disconnect() {
    _shouldRun = false;
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    _cancelActiveConnection();
  }

  Future<void> dispose() async {
    disconnect();
    await _controller.close();
  }

  void _cancelActiveConnection() {
    _lineSubscription?.cancel();
    _lineSubscription = null;
    _httpClient?.close();
    _httpClient = null;
  }

  Future<void> _openStream() async {
    if (!_shouldRun) return;
    final baseUrl = _baseUrlProvider();
    final token = _tokenProvider();
    if (baseUrl == null || baseUrl.isEmpty || token == null || token.isEmpty) {
      return;
    }

    _cancelActiveConnection();
    final client = _clientFactory();
    _httpClient = client;

    try {
      final request = http.Request(
        'GET',
        Uri.parse('$baseUrl${ApiEndpoints.events}'),
      );
      request.headers[ApiEndpoints.headerAccept] =
          ApiEndpoints.contentTypeEventStream;
      request.headers[ApiEndpoints.headerAuthorization] =
          '${ApiEndpoints.bearerPrefix}$token';
      if (_lastEventId != null && _lastEventId!.isNotEmpty) {
        request.headers[ApiEndpoints.headerLastEventId] = _lastEventId!;
      }

      final response = await client.send(request);
      if (!_shouldRun) {
        client.close();
        return;
      }
      if (response.statusCode != 200) {
        _scheduleReconnect();
        return;
      }

      _attempt = 0;
      String? currentEvent;
      String? currentId;
      final dataLines = <String>[];

      void flushEvent() {
        if (dataLines.isEmpty) {
          currentEvent = null;
          return;
        }
        final eventName = currentEvent ?? 'message';
        final payload = dataLines.join('\n');
        dataLines.clear();
        currentEvent = null;
        if (currentId != null && currentId!.isNotEmpty) {
          _lastEventId = currentId;
        }
        if (!_controller.isClosed) {
          _controller.add(
            SseEvent(event: eventName, data: payload, id: currentId),
          );
        }
        currentId = null;
      }

      _lineSubscription = response.stream
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .listen(
        (line) {
          if (line.isEmpty) {
            flushEvent();
            return;
          }
          if (line.startsWith(':')) {
            return; // Keepalive comment
          }
          if (line.startsWith('event:')) {
            currentEvent = line.substring(6).trim();
          } else if (line.startsWith('id:')) {
            currentId = line.substring(3).trim();
          } else if (line.startsWith('data:')) {
            dataLines.add(line.substring(5).trimLeft());
          }
        },
        onError: (_) {
          _cancelActiveConnection();
          _scheduleReconnect();
        },
        onDone: () {
          flushEvent();
          _cancelActiveConnection();
          _scheduleReconnect();
        },
        cancelOnError: true,
      );
    } catch (_) {
      _cancelActiveConnection();
      _scheduleReconnect();
    }
  }

  void _scheduleReconnect() {
    if (!_shouldRun) return;
    _reconnectTimer?.cancel();
    final factor = _pow(_attempt);
    final delayMs = (_initialBackoff.inMilliseconds * factor)
        .clamp(0, _maxBackoff.inMilliseconds);
    _attempt++;
    _reconnectTimer = Timer(Duration(milliseconds: delayMs), () {
      unawaited(_openStream());
    });
  }

  int _pow(int exp) {
    var result = 1;
    for (var i = 0; i < exp; i++) {
      result *= AppConstants.sseBackoffMultiplier;
      if (result > 1024) break;
    }
    return result;
  }

  /// Exposed helper for unit tests to parse raw SSE chunks cleanly.
  static List<SseEvent> parseChunks(String raw) {
    final events = <SseEvent>[];
    String? currentEvent;
    String? currentId;
    final dataLines = <String>[];

    void flush() {
      if (dataLines.isEmpty) {
        currentEvent = null;
        return;
      }
      events.add(
        SseEvent(
          event: currentEvent ?? 'message',
          data: dataLines.join('\n'),
          id: currentId,
        ),
      );
      dataLines.clear();
      currentEvent = null;
      currentId = null;
    }

    for (final line in const LineSplitter().convert(raw)) {
      if (line.isEmpty) {
        flush();
      } else if (line.startsWith(':')) {
        continue;
      } else if (line.startsWith('event:')) {
        currentEvent = line.substring(6).trim();
      } else if (line.startsWith('id:')) {
        currentId = line.substring(3).trim();
      } else if (line.startsWith('data:')) {
        dataLines.add(line.substring(5).trimLeft());
      }
    }
    flush();
    return events;
  }
}
