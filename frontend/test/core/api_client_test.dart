import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:whatsapp_concierge/core/constants/api_endpoints.dart';
import 'package:whatsapp_concierge/core/network/api_client.dart';

void main() {
  test('attaches Authorization Bearer header and baseUrl', () async {
    RequestOptions? captured;
    final dio = Dio();
    dio.httpClientAdapter = _FakeAdapter((options) async {
      captured = options;
      return ResponseBody.fromString(
        '{"status":"ok"}',
        200,
        headers: {
          Headers.contentTypeHeader: ['application/json'],
          ApiEndpoints.headerTraceId: ['trace-123'],
        },
      );
    });

    var unauthorizedCalled = false;
    final client = ApiClient(
      baseUrlProvider: () => 'https://example.test',
      tokenProvider: () => 'secret-token',
      onUnauthorized: () => unauthorizedCalled = true,
      dio: dio,
    );

    final response = await client.dio.get<Map<String, dynamic>>('/healthz');
    expect(response.statusCode, 200);
    expect(captured?.baseUrl, 'https://example.test');
    expect(
      captured?.headers[ApiEndpoints.headerAuthorization],
      'Bearer secret-token',
    );
    expect(unauthorizedCalled, isFalse);
  });

  test('triggers onUnauthorized callback on HTTP 401', () async {
    final dio = Dio();
    dio.httpClientAdapter = _FakeAdapter((_) async {
      return ResponseBody.fromString(
        '{"error":{"code":"unauthorized","message":"invalid token"}}',
        401,
        headers: {
          Headers.contentTypeHeader: ['application/json'],
        },
      );
    });

    var unauthorizedCalled = false;
    final client = ApiClient(
      baseUrlProvider: () => 'https://example.test',
      tokenProvider: () => 'bad-token',
      onUnauthorized: () => unauthorizedCalled = true,
      dio: dio,
    );

    await expectLater(
      () => client.dio.get<Map<String, dynamic>>(ApiEndpoints.dashPending),
      throwsA(isA<DioException>()),
    );
    expect(unauthorizedCalled, isTrue);
  });
}

class _FakeAdapter implements HttpClientAdapter {
  _FakeAdapter(this._handler);

  final Future<ResponseBody> Function(RequestOptions options) _handler;

  @override
  void close({bool force = false}) {}

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<List<int>>? requestStream,
    Future<void>? cancelFuture,
  ) =>
      _handler(options);
}
