import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/app/navigation/app_router.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/services_screen.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:provider/provider.dart';

import '../../helpers/fake_haptics_preferences_store.dart';

/// Tests for the Manage tab shell over the app's real route table:
/// the shell's single SafeArea insets the sub-view switch and every
/// sub-view exactly once, so nothing renders under the status bar or
/// display cutout and no sub-view double-pads.

/// Fake [HomeApi] with healthy statuses; every other endpoint is
/// unimplemented.
class _FakeHomeApi implements HomeApi {
  @override
  Future<HealthStatus> getHealth() async => const HealthStatus(status: 'ok');

  @override
  Future<HueStatus> getHue() async =>
      const HueStatus(available: true, connected: true);

  @override
  Future<SonosResponse> getSonos() async => const SonosResponse(
    status: SonosStatus(available: true, connected: true),
    speakers: [],
  );

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [AlarmApi] serving an empty alarm list; every other method is
/// unimplemented.
class _FakeAlarmApi implements AlarmApi {
  @override
  Future<List<Alarm>> getAlarms() async => [];

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Every services endpoint is unimplemented: the controller's load
/// catches the failures per service.
class _FakeServicesApi implements ServicesApi {
  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [BoardApi] serving an empty timeline; every other endpoint is
/// unimplemented.
class _FakeBoardApi implements BoardApi {
  @override
  Future<BoardTimelineResponse> getTimeline() async =>
      const BoardTimelineResponse(
        views: {},
        presets: [],
        order: [],
        intro: [],
        availableViews: [],
      );

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Every calendar endpoint is unimplemented: the controller's load
/// catches the failure, and the screen renders its error state.
class _FakeCalendarApi implements CalendarApi {
  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [DevicesApi] serving an empty Kasa plug list; every other
/// endpoint is unimplemented.
class _FakeDevicesApi implements DevicesApi {
  @override
  Future<KasaPlugsResponse> getKasaPlugs() async =>
      const KasaPlugsResponse(plugs: []);

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [PairedDevicesApi] with an empty device list; every other
/// method is unimplemented.
class _FakePairedDevicesApi implements PairedDevicesApi {
  @override
  Future<List<PairedDevice>> listDevices() async => [];

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Pumps the app over the fakes, same wiring the navigation tests
/// use, and opens the Manage tab. A tall single-density viewport so
/// FakeViewPadding values are logical pixels, matching the screen
/// tests' convention.
Future<void> _pumpManageTab(WidgetTester tester) async {
  tester.view.physicalSize = const Size(1000, 2200);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final homeApi = _FakeHomeApi();
  final alarmApi = _FakeAlarmApi();
  final servicesApi = _FakeServicesApi();
  final boardApi = _FakeBoardApi();
  final calendarApi = _FakeCalendarApi();

  final router = GoRouter(initialLocation: '/', routes: appRoutes());

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider(
          create: (_) => HomeController(
            homeApi,
            alarmApi,
            servicesApi,
            _FakeDevicesApi(),
            hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          ),
        ),
        ChangeNotifierProvider(
          create: (_) => AlarmController(AlarmRepository(api: alarmApi)),
        ),
        ChangeNotifierProvider(create: (_) => BoardController(boardApi)),
        Provider<CalendarApi>.value(value: calendarApi),
        ChangeNotifierProvider(create: (_) => CalendarController(calendarApi)),
        ChangeNotifierProvider(create: (_) => ServicesController(servicesApi)),
        ChangeNotifierProvider(
          create: (_) => PairedDevicesController(
            _FakePairedDevicesApi(),
            () async => 'own-device',
          ),
        ),
      ],
      child: MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();

  // The Manage tab is the third bottom destination; its outlined icon
  // is only present while the tab is unselected.
  await tester.tap(find.byIcon(Icons.tune_outlined));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the sub-view switch sits below the system bars', (tester) async {
    await _pumpManageTab(tester);

    final switchFinder = find.byKey(
      const ValueKey<String>('manage-subview-switch'),
    );
    expect(switchFinder, findsOneWidget);

    // The shell's single SafeArea wraps the switch, so a status bar or
    // display cutout pushes it down instead of overlapping it.
    expect(
      find.ancestor(of: switchFinder, matching: find.byType(SafeArea)),
      findsOneWidget,
    );

    final restingY = tester.getTopLeft(switchFinder).dy;

    tester.view.padding = FakeViewPadding(top: 24);
    await tester.pump();

    expect(tester.getTopLeft(switchFinder).dy, restingY + 24);
  });

  testWidgets('the services sub-view is inset exactly once by the shell', (
    tester,
  ) async {
    await _pumpManageTab(tester);

    // The Manage tab opens on the services sub-view.
    final headerFinder = find.descendant(
      of: find.byType(ServicesScreen),
      matching: find.text('Services'),
    );
    expect(headerFinder, findsOneWidget);

    // Exactly one SafeArea ancestors the sub-view — the shell's. The
    // screen carries no inset of its own now that its own SafeArea was
    // removed.
    expect(
      find.ancestor(
        of: find.byType(ServicesScreen),
        matching: find.byType(SafeArea),
      ),
      findsOneWidget,
    );

    final restingY = tester.getTopLeft(headerFinder).dy;

    tester.view.padding = FakeViewPadding(top: 24);
    await tester.pump();

    // One inset, not two: the header moves down by exactly the system
    // padding, so the shell's SafeArea and a screen-level one cannot
    // both be applying it.
    expect(tester.getTopLeft(headerFinder).dy, restingY + 24);
  });
}
