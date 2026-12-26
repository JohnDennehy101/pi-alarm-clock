import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/app/navigation/unauthorized_handler.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/infra/paired_devices_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/settings_screen.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/widgets/paired_devices_section.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

/// Fake [ApiClient] answering canned responses: GETs consume
/// [getResponses] in order (the last one repeats), DELETEs answer
/// [deleteResponse]. Records token deletions instead of touching
/// secure storage.
class _FakeApiClient extends ApiClient {
  _FakeApiClient({required this.getResponses});

  final List<http.Response> getResponses;

  int deleteAuthTokenCalls = 0;

  int _getResponseIndex = 0;

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) {
    final response =
        getResponses[_getResponseIndex < getResponses.length - 1
            ? _getResponseIndex++
            : getResponses.length - 1];
    return Future.value(response);
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) =>
      Future.value(_ok('{"message":"device revoked"}'));

  @override
  Future<void> deleteAuthToken() async {
    deleteAuthTokenCalls++;
  }
}

http.Response _ok(String body) => http.Response(body, 200);

http.Response _unauthorized() =>
    http.Response('{"error":"token revoked"}', 401);

const _devicesJson = [
  {
    'id': 'phone-id',
    'name': 'Pixel phone',
    'createdAt': '2026-01-01T00:00:00Z',
    'lastSeen': '2026-01-02T00:00:00Z',
  },
  {
    'id': 'tablet-id',
    'name': 'Kitchen tablet',
    'createdAt': '2026-01-01T00:00:00Z',
    'lastSeen': '2026-01-02T00:00:00Z',
  },
];

/// Pumps the settings screen on a router with a pairing screen, and
/// returns the pieces the tests assert against. The controller runs
/// the real service over the fake client and the real
/// [UnauthorizedHandler], wired to the test router exactly as the
/// app wires it.
Future<
  ({
    GoRouter router,
    _FakeApiClient apiClient,
    PairedDevicesController controller,
  })
>
_pumpSettings(WidgetTester tester, _FakeApiClient apiClient) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final router = GoRouter(
    initialLocation: '/settings',
    routes: [
      GoRoute(path: '/settings', builder: (context, state) => SettingsScreen()),
      GoRoute(
        path: '/pairing',
        builder: (context, state) =>
            const Scaffold(body: Center(child: Text('Pairing gate'))),
      ),
    ],
  );

  final controller = PairedDevicesController(
    PairedDevicesApiService(apiClient),
    () async => 'phone-id',
    onUnauthorized: UnauthorizedHandler(
      apiClient,
      navigateToPairing: () => router.go('/pairing'),
    ).handle,
  );

  await tester.pumpWidget(
    ChangeNotifierProvider<PairedDevicesController>.value(
      value: controller,
      child: ChangeNotifierProvider<HapticsController>(
        create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        child: MaterialApp.router(routerConfig: router),
      ),
    ),
  );
  await tester.pumpAndSettle();

  return (router: router, apiClient: apiClient, controller: controller);
}

void main() {
  testWidgets('a 401 on the device list clears the token and routes to the '
      'pairing gate', (tester) async {
    final apiClient = _FakeApiClient(getResponses: [_unauthorized()]);

    final pieces = await _pumpSettings(tester, apiClient);

    // The dead token is cleared and the app lands on pairing.
    expect(apiClient.deleteAuthTokenCalls, 1);
    expect(find.text('Pairing gate'), findsOneWidget);
    expect(find.text('Settings'), findsNothing);

    // A 401 routes out; it is not an inline error on the screen.
    expect(pieces.controller.error, isNull);
    expect(pieces.controller.actionError, isNull);
  });

  testWidgets('revoking the device the app runs on settles into a 401 on the '
      'refreshed list and routes to the pairing gate', (tester) async {
    final apiClient = _FakeApiClient(
      getResponses: [_ok(jsonEncode(_devicesJson)), _unauthorized()],
    );

    await _pumpSettings(tester, apiClient);
    expect(find.text('Pixel phone'), findsOneWidget);

    // Revoke the app's own device: the revoke succeeds, then the
    // list refresh is rejected because the token is dead.
    await tester.tap(
      find.descendant(
        of: find.widgetWithText(PairedDeviceTile, 'Pixel phone'),
        matching: find.text('Revoke'),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Revoke'),
      ),
    );
    await tester.pumpAndSettle();

    expect(apiClient.deleteAuthTokenCalls, 1);
    expect(find.text('Pairing gate'), findsOneWidget);

    // The sign-out is explained on the way to pairing, not silent.
    expect(find.textContaining('the app is signed out'), findsOneWidget);
  });
}
