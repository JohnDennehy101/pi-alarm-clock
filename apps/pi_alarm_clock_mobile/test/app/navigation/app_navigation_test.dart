import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/app/navigation/app_router.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_screen.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/board_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/home_screen.dart';
import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/services_screen.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/settings_screen.dart';
import 'package:provider/provider.dart';

/// Navigation tests over the app's real route table: the three
/// bottom tabs keep their state, the Manage sub-views keep theirs
/// without reloading, and settings is a pushed page.

/// Fake [HomeApi] with healthy statuses; the navigation tests do
/// not exercise home content, but the screen renders whatever the
/// controller holds.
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
}

/// Fake [AlarmApi] counting alarm-list fetches and serving a
/// seeded list; every other method is unimplemented.
class _FakeAlarmApi implements AlarmApi {
  List<Alarm> alarms = [];
  int getAlarmsCalls = 0;

  @override
  Future<List<Alarm>> getAlarms() async {
    getAlarmsCalls++;
    return alarms;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [BoardApi] counting timeline fetches; every other method is
/// unimplemented.
class _FakeBoardApi implements BoardApi {
  int getTimelineCalls = 0;

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    getTimelineCalls++;
    return const BoardTimelineResponse(
      views: {},
      presets: [],
      order: [],
      intro: [],
      availableViews: [],
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Every calendar endpoint is unimplemented: the controller's load
/// catches the failures, and the video polling never starts.
class _FakeCalendarApi implements CalendarApi {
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

/// Fake [PairedDevicesApi] with an empty device list; every other
/// method is unimplemented.
class _FakePairedDevicesApi implements PairedDevicesApi {
  @override
  Future<List<PairedDevice>> listDevices() async => [];

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// The fakes and controllers a navigation test inspects after the
/// app is pumped over them.
class _Harness {
  _Harness({
    required this.alarmApi,
    required this.boardApi,
    required this.alarmController,
  });

  final _FakeAlarmApi alarmApi;
  final _FakeBoardApi boardApi;
  final AlarmController alarmController;
}

Future<_Harness> _pumpNavigationApp(WidgetTester tester) async {
  final homeApi = _FakeHomeApi();
  final alarmApi = _FakeAlarmApi();
  final servicesApi = _FakeServicesApi();
  final boardApi = _FakeBoardApi();
  final calendarApi = _FakeCalendarApi();
  final devicesApi = _FakePairedDevicesApi();

  final alarmController = AlarmController(AlarmRepository(api: alarmApi));

  final router = GoRouter(initialLocation: '/', routes: appRoutes());

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider(
          create: (_) => HomeController(homeApi, alarmApi, servicesApi),
        ),
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider(create: (_) => BoardController(boardApi)),
        ChangeNotifierProvider(create: (_) => CalendarController(calendarApi)),
        ChangeNotifierProvider(create: (_) => ServicesController(servicesApi)),
        ChangeNotifierProvider(
          create: (_) =>
              PairedDevicesController(devicesApi, () async => 'own-device'),
        ),
      ],
      child: MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();

  return _Harness(
    alarmApi: alarmApi,
    boardApi: boardApi,
    alarmController: alarmController,
  );
}

/// Taps a bottom tab by its unselected icon; a selected tab shows
/// its filled icon instead, so the outlined icon is only present
/// while the tab is unselected.
Future<void> tapTab(WidgetTester tester, IconData unselectedIcon) async {
  await tester.tap(find.byIcon(unselectedIcon));
  await tester.pumpAndSettle();
}

double scrollOffsetOf(WidgetTester tester, Finder scrollable) =>
    tester.state<ScrollableState>(scrollable).position.pixels;

void main() {
  testWidgets('switching tabs preserves the state of each tab', (tester) async {
    final harness = await _pumpNavigationApp(tester);

    // The app loads the alarm list on startup; seed it so the
    // alarms tab has enough content to scroll.
    harness.alarmApi.alarms = [
      for (var i = 0; i < 8; i++) _alarm(id: 'alarm-$i'),
    ];
    await harness.alarmController.load();
    await tester.pumpAndSettle();

    final homeElement = tester.element(find.byType(HomeScreen));

    await tapTab(tester, Icons.alarm_outlined);

    final alarmsScrollable = find.descendant(
      of: find.byType(AlarmsScreen),
      matching: find.byType(Scrollable),
    );
    await tester.fling(find.byType(AlarmsScreen), const Offset(0, -250), 800);
    await tester.pumpAndSettle();
    final scrolledOffset = scrollOffsetOf(tester, alarmsScrollable);
    expect(scrolledOffset, greaterThan(0));

    await tapTab(tester, Icons.home_outlined);
    await tapTab(tester, Icons.alarm_outlined);

    // The alarms tab is where it was left, without reloading.
    expect(scrollOffsetOf(tester, alarmsScrollable), scrolledOffset);
    expect(harness.alarmApi.getAlarmsCalls, 1);

    // The home tab's page survived the round trip untouched. The
    // inactive branch is offstage, so the finder must not skip it.
    expect(
      tester.element(find.byType(HomeScreen, skipOffstage: false)),
      homeElement,
    );
  });

  testWidgets('switching Manage sub-views preserves state without reloading', (
    tester,
  ) async {
    final harness = await _pumpNavigationApp(tester);

    await tapTab(tester, Icons.tune_outlined);

    // The Manage tab opens on the services sub-view.
    expect(find.byType(ServicesScreen), findsOneWidget);

    // Segment labels share text with their sub-view's page header,
    // but the segmented control always precedes the sub-views in
    // the tree.
    await tester.tap(find.text('Board').first);
    await tester.pumpAndSettle();

    expect(find.byType(BoardScreen), findsOneWidget);
    expect(harness.boardApi.getTimelineCalls, 1);

    final boardState =
        (tester.element(find.byType(BoardScreen)) as StatefulElement).state;

    await tester.tap(find.text('Calendar').first);
    await tester.pumpAndSettle();
    expect(find.byType(CalendarScreen), findsOneWidget);

    await tester.tap(find.text('Board').first);
    await tester.pumpAndSettle();

    // The board sub-view is the same live view it was, and its
    // timeline was not fetched again.
    expect(
      (tester.element(find.byType(BoardScreen)) as StatefulElement).state,
      boardState,
    );
    expect(harness.boardApi.getTimelineCalls, 1);
  });

  testWidgets('the Manage tab returns to its last sub-view', (tester) async {
    final harness = await _pumpNavigationApp(tester);

    await tapTab(tester, Icons.tune_outlined);

    await tester.tap(find.text('Board').first);
    await tester.pumpAndSettle();
    expect(harness.boardApi.getTimelineCalls, 1);

    await tapTab(tester, Icons.home_outlined);
    await tapTab(tester, Icons.tune_outlined);

    // The Manage tab restores the board sub-view, still selected,
    // without reloading it.
    final segmented = tester.widget<SegmentedButton<int>>(
      find.byKey(const ValueKey<String>('manage-subview-switch')),
    );
    expect(segmented.selected, {1});
    expect(harness.boardApi.getTimelineCalls, 1);
  });

  testWidgets('settings opens over the current screen and pops back', (
    tester,
  ) async {
    await _pumpNavigationApp(tester);

    final homeElement = tester.element(find.byType(HomeScreen));

    await tester.tap(find.byTooltip('Settings'));
    await tester.pumpAndSettle();

    // Settings opens above the shell; the screen underneath is
    // still alive.
    expect(find.byType(SettingsScreen), findsOneWidget);
    expect(find.byType(HomeScreen, skipOffstage: false), findsOneWidget);

    await tester.tap(find.byTooltip('Back'));
    await tester.pumpAndSettle();

    // Back pops to the home screen, unchanged.
    expect(find.byType(SettingsScreen), findsNothing);
    expect(tester.element(find.byType(HomeScreen)), homeElement);
  });
}

Alarm _alarm({required String id}) {
  return Alarm(
    id: id,
    name: 'Alarm $id',
    time: '07:00',
    enabled: true,
    days: const ['monday'],
    sonos: const SonosSettings(
      target: SonosTarget(type: 'group', id: 'group-1'),
      source: AudioSource(type: 'radio', name: 'BBC'),
      volume: 40,
      gradualVolume: false,
      volumeDuration: 10,
    ),
    hue: const HueSettings(
      enabled: false,
      lightIds: [],
      startBrightness: 10,
      brightness: 80,
      gradualBrightness: false,
      brightnessDuration: 10,
    ),
    kasa: const KasaSettings(enabled: false, plugIds: []),
    chromecast: const ChromecastSettings(
      enabled: false,
      deviceId: '',
      displayOffsetMinutes: 0,
      displayDurationMinutes: 0,
      boardTimeline: '',
      boardIntro: '',
    ),
  );
}
