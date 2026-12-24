import 'package:flutter_test/flutter_test.dart';
import 'package:whatsapp_concierge/core/notifications/fcm_service.dart';

void main() {
  test('resolves approval deep link with highlightId', () {
    final route = FcmService.resolveDeepLink({
      'type': 'approval',
      'approval_id': 'app-42',
    });
    expect(route, '/dash?highlightId=app-42');
  });

  test('resolves waha_disconnected deep link to connections', () {
    final route = FcmService.resolveDeepLink({
      'type': 'waha_disconnected',
    });
    expect(route, '/settings/connections');
  });

  test('returns null for unknown type', () {
    expect(FcmService.resolveDeepLink({'type': 'other'}), isNull);
  });
}
