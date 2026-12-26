import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/app/app.dart';
import 'package:pi_alarm_clock_mobile/app/startup/exceptions/startup_exceptions.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_api.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_device_discovery.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_gate.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_service.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/services/device_discovery/discovered_device.dart';

import '../../helpers/fake_haptics_preferences_store.dart';

/// Fake [StartupDeviceDiscovery] that throws [error] when set,
/// otherwise returns [devices]. Leaving both unset keeps [discover]
/// pending forever, holding the gate in its loading state.
class _FakeDiscovery implements StartupDeviceDiscovery {
  List<DiscoveredDevice> devices = const [];
  Object? error;
  Completer<List<DiscoveredDevice>>? completer;

  @override
  Future<List<DiscoveredDevice>> discover() async {
    if (completer != null) return completer!.future;
    if (error != null) throw error!;
    return devices;
  }
}

class _FakeStartupApi implements StartupApi {
  _FakeStartupApi({this.authToken});

  /// The token `readAuthToken` reports; null steers initialise()
  /// toward the pairing destination.
  final String? authToken;

  @override
  void configureServer(DiscoveredDevice device) {}

  @override
  Future<String?> readAuthToken() => Future.value(authToken);

  @override
  Future<int> checkHealth() => Future.value(200);

  @override
  Future<void> deleteAuthToken() => Future.value();

  @override
  Future<void> logout() => Future.value();
}

/// Fake [HomeApi] counting its three endpoint calls, so a test can
/// assert the overview destination fired the home dashboard load.
class _CountingHomeApi implements HomeApi {
  int getHealthCalls = 0;
  int getSonosCalls = 0;
  int getHueCalls = 0;

  @override
  Future<HealthStatus> getHealth() async {
    getHealthCalls++;
    return const HealthStatus(status: 'ok');
  }

  @override
  Future<HueStatus> getHue() async {
    getHueCalls++;
    return const HueStatus(available: true, connected: true);
  }

  @override
  Future<SonosResponse> getSonos() async {
    getSonosCalls++;
    return const SonosResponse(
      status: SonosStatus(available: true, connected: true),
      speakers: [],
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [ServicesApi] counting the two status endpoints
/// HomeController's load calls; every other method is unimplemented.
class _CountingServicesApi implements ServicesApi {
  int getKasaCalls = 0;
  int getChromecastCalls = 0;

  @override
  Future<KasaStatus> getKasa() async {
    getKasaCalls++;
    return const KasaStatus(available: true, connected: true);
  }

  @override
  Future<ChromecastStatusResponse> getChromecast() async {
    getChromecastCalls++;
    return const ChromecastStatusResponse(
      status: ChromecastStatus(available: true, connected: true),
      devices: [],
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [AlarmApi] counting list fetches. HomeController and
/// AlarmController each get their own instance, so a test tells the
/// two initial loads apart.
class _CountingAlarmApi implements AlarmApi {
  int getAlarmsCalls = 0;

  @override
  Future<List<Alarm>> getAlarms() async {
    getAlarmsCalls++;
    return const [];
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [DevicesApi] serving an empty Kasa plug list; every other
/// endpoint is unimplemented. No alarm fires in these tests, so the
/// plug list is never fetched.
class _FakeDevicesApi implements DevicesApi {
  @override
  Future<KasaPlugsResponse> getKasaPlugs() async =>
      const KasaPlugsResponse(plugs: []);

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// The counting fakes a gate load test inspects after the startup
/// resolves.
class _GateHarness {
  _GateHarness({
    required this.homeApi,
    required this.servicesApi,
    required this.homeAlarmApi,
    required this.controllerAlarmApi,
  });

  final _CountingHomeApi homeApi;
  final _CountingServicesApi servicesApi;
  final _CountingAlarmApi homeAlarmApi;
  final _CountingAlarmApi controllerAlarmApi;

  /// Every endpoint call the two controllers' loads make, summed.
  int get totalLoads =>
      homeApi.getHealthCalls +
      homeApi.getSonosCalls +
      homeApi.getHueCalls +
      servicesApi.getKasaCalls +
      servicesApi.getChromecastCalls +
      homeAlarmApi.getAlarmsCalls;
}

const _device = DiscoveredDevice(
  name: 'pi',
  host: 'raspberrypi.local',
  port: 8090,
);

/// Pumps the gate over the counting controllers with a minimal
/// router whose `/` and `/pairing` destinations are plain markers.
/// [authToken] null steers initialise() toward the pairing
/// destination.
Future<_GateHarness> _pumpGateWithControllers(
  WidgetTester tester, {
  required _FakeDiscovery discovery,
  String? authToken = 'token',
}) async {
  final homeApi = _CountingHomeApi();
  final servicesApi = _CountingServicesApi();
  final homeAlarmApi = _CountingAlarmApi();
  final controllerAlarmApi = _CountingAlarmApi();

  final router = GoRouter(
    initialLocation: '/startup',
    routes: [
      GoRoute(path: '/startup', builder: (_, _) => const StartupGate()),
      GoRoute(
        path: '/',
        builder: (_, _) =>
            const Scaffold(body: Center(child: Text('Overview destination'))),
      ),
      GoRoute(
        path: '/pairing',
        builder: (_, _) =>
            const Scaffold(body: Center(child: Text('Pairing destination'))),
      ),
    ],
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        Provider<StartupService>.value(
          value: StartupService(
            discovery: discovery,
            api: _FakeStartupApi(authToken: authToken),
          ),
        ),
        ChangeNotifierProvider(
          create: (_) => HomeController(
            homeApi,
            homeAlarmApi,
            servicesApi,
            _FakeDevicesApi(),
            hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          ),
        ),
        ChangeNotifierProvider(
          create: (_) =>
              AlarmController(AlarmRepository(api: controllerAlarmApi)),
        ),
      ],
      child: MaterialApp.router(routerConfig: router),
    ),
  );

  return _GateHarness(
    homeApi: homeApi,
    servicesApi: servicesApi,
    homeAlarmApi: homeAlarmApi,
    controllerAlarmApi: controllerAlarmApi,
  );
}

/// Unmounts the tree so the created controllers dispose and
/// HomeController's firing tick timer is cancelled; a pending timer
/// fails the test.
Future<void> _disposeGateTree(WidgetTester tester) =>
    tester.pumpWidget(const SizedBox.shrink());

Future<void> _pumpGate(
  WidgetTester tester, {
  required Brightness brightness,
  required _FakeDiscovery discovery,
}) async {
  await tester.pumpWidget(
    Provider<StartupService>.value(
      value: StartupService(discovery: discovery, api: _FakeStartupApi()),
      child: MaterialApp(
        theme: ThemeData(
          useMaterial3: true,
          colorScheme: ColorScheme.fromSeed(
            seedColor: appSeedColor,
            brightness: brightness,
          ),
        ),
        home: const StartupGate(),
      ),
    ),
  );
}

void main() {
  for (final brightness in Brightness.values) {
    testWidgets('startup gate renders its loading state under $brightness', (
      tester,
    ) async {
      await _pumpGate(
        tester,
        brightness: brightness,
        discovery: _FakeDiscovery()..completer = Completer(),
      );
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.text('Connecting to Raspberry Pi...'), findsOneWidget);
    });

    testWidgets('startup gate renders its error state under $brightness', (
      tester,
    ) async {
      await _pumpGate(
        tester,
        brightness: brightness,
        discovery: _FakeDiscovery()..error = PiNotFoundException(),
      );
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Could not find your Raspberry Pi'),
        findsOneWidget,
      );
      expect(find.text('Retry Connection'), findsOneWidget);
      expect(find.text('Enter Pairing Mode Manually'), findsOneWidget);
    });

    testWidgets(
      'startup gate colors its error icon from the theme, not a literal',
      (tester) async {
        await _pumpGate(
          tester,
          brightness: brightness,
          discovery: _FakeDiscovery()..error = PiNotFoundException(),
        );
        await tester.pumpAndSettle();

        final theme = tester
            .widget<MaterialApp>(find.byType(MaterialApp))
            .theme!;
        final icon = tester.widget<Icon>(find.byIcon(Icons.wifi_off));

        expect(icon.color, theme.colorScheme.error);
      },
    );
  }

  testWidgets('a startup that lands on overview triggers both initial loads', (
    tester,
  ) async {
    final harness = await _pumpGateWithControllers(
      tester,
      discovery: _FakeDiscovery()..devices = [_device],
    );
    await tester.pumpAndSettle();

    expect(find.text('Overview destination'), findsOneWidget);

    // The home dashboard load ran once: the three home endpoints,
    // the two service endpoints, and its own alarm fetch.
    expect(harness.homeApi.getHealthCalls, 1);
    expect(harness.homeApi.getSonosCalls, 1);
    expect(harness.homeApi.getHueCalls, 1);
    expect(harness.servicesApi.getKasaCalls, 1);
    expect(harness.servicesApi.getChromecastCalls, 1);
    expect(harness.homeAlarmApi.getAlarmsCalls, 1);

    // The alarm controller's own load ran once.
    expect(harness.controllerAlarmApi.getAlarmsCalls, 1);

    await _disposeGateTree(tester);
  });

  testWidgets('a startup that lands on pairing dispatches no loads', (
    tester,
  ) async {
    final harness = await _pumpGateWithControllers(
      tester,
      discovery: _FakeDiscovery()..devices = [_device],
      authToken: null,
    );
    await tester.pumpAndSettle();

    expect(find.text('Pairing destination'), findsOneWidget);
    expect(harness.totalLoads, 0);
    expect(harness.controllerAlarmApi.getAlarmsCalls, 0);

    await _disposeGateTree(tester);
  });

  testWidgets('no load is dispatched while the server is unconfigured', (
    tester,
  ) async {
    // Discovery never resolves: configureServer has not run, so no
    // request may fire.
    final harness = await _pumpGateWithControllers(
      tester,
      discovery: _FakeDiscovery()..completer = Completer(),
    );
    await tester.pump();

    expect(find.byType(CircularProgressIndicator), findsOneWidget);
    expect(harness.totalLoads, 0);
    expect(harness.controllerAlarmApi.getAlarmsCalls, 0);

    await _disposeGateTree(tester);
  });
}
