import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import '../constants/api_endpoints.dart';
import '../constants/app_constants.dart';

typedef TokenProvider = String? Function();
typedef BaseUrlProvider = String? Function();
typedef UnauthorizedCallback = void Function();

class ApiException implements Exception {
  const ApiException({
    required this.statusCode,
    required this.code,
    required this.message,
    this.traceId,
  });

  final int statusCode;
  final String code;
  final String message;
  final String? traceId;

  @override
  String toString() => 'ApiException($statusCode, $code): $message';
}

class ApiClient {
  ApiClient({
    required this._baseUrlProvider,
    required this._tokenProvider,
    required this._onUnauthorized,
    Dio? dio,
  }) : dio = dio ??
            Dio(
              BaseOptions(
                connectTimeout: AppConstants.apiConnectTimeout,
                receiveTimeout: AppConstants.apiReceiveTimeout,
                contentType: Headers.jsonContentType,
              ),
            ) {
    this.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: _onRequest,
        onResponse: _onResponse,
        onError: _onError,
      ),
    );
  }

  final Dio dio;
  final BaseUrlProvider _baseUrlProvider;
  final TokenProvider _tokenProvider;
  final UnauthorizedCallback _onUnauthorized;

  void _onRequest(RequestOptions options, RequestInterceptorHandler handler) {
    final baseUrl = _baseUrlProvider();
    if (baseUrl != null && baseUrl.isNotEmpty) {
      options.baseUrl = baseUrl;
    }
    final token = _tokenProvider();
    if (token != null && token.isNotEmpty) {
      options.headers[ApiEndpoints.headerAuthorization] =
          '${ApiEndpoints.bearerPrefix}$token';
    }
    handler.next(options);
  }

  void _onResponse(
    Response<dynamic> response,
    ResponseInterceptorHandler handler,
  ) {
    if (kDebugMode) {
      final traceId = response.headers.value(ApiEndpoints.headerTraceId);
      if (traceId != null && traceId.isNotEmpty) {
        debugPrint(
          '[API] ${response.requestOptions.method} ${response.requestOptions.path} '
          '-> ${response.statusCode} trace_id=$traceId',
        );
      }
    }
    handler.next(response);
  }

  void _onError(DioException error, ErrorInterceptorHandler handler) {
    final statusCode = error.response?.statusCode ?? 0;
    final traceId = error.response?.headers.value(ApiEndpoints.headerTraceId);
    if (kDebugMode && traceId != null && traceId.isNotEmpty) {
      debugPrint(
        '[API ERROR] ${error.requestOptions.method} ${error.requestOptions.path} '
        '-> $statusCode trace_id=$traceId',
      );
    }
    if (statusCode == 401) {
      _onUnauthorized();
    }
    handler.next(error);
  }

  ApiException mapError(Object error) {
    if (error is ApiException) return error;
    if (error is DioException) {
      final statusCode = error.response?.statusCode ?? 0;
      final data = error.response?.data;
      if (data is Map<String, dynamic> && data['error'] is Map<String, dynamic>) {
        final err = data['error'] as Map<String, dynamic>;
        return ApiException(
          statusCode: statusCode,
          code: err['code'] as String? ?? 'api_error',
          message: err['message'] as String? ?? error.message ?? 'Error de red',
          traceId: err['trace_id'] as String?,
        );
      }
      return ApiException(
        statusCode: statusCode,
        code: 'network_error',
        message: error.message ?? 'No se pudo conectar al servidor',
        traceId: error.response?.headers.value(ApiEndpoints.headerTraceId),
      );
    }
    return ApiException(
      statusCode: 0,
      code: 'unknown_error',
      message: error.toString(),
    );
  }
}
