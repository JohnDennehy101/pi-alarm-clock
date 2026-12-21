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
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/board_screen.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/preset_builder_screen.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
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
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/settings_screen.dart';
import 'package:provider/provider.dart';

import '../../helpers/fake_haptics_preferences_store.dart';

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

/// Fake [BoardApi] counting timeline fetches and serving a
/// configurable timeline response; every other method is
/// unimplemented.
class _FakeBoardApi implements BoardApi {
  int getTimelineCalls = 0;

  BoardTimelineResponse timelineResponse = const BoardTimelineResponse(
    views: {},
    presets: [],
    order: [],
    intro: [],
    availableViews: [],
  );

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    getTimelineCalls++;
    return timelineResponse;
  }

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

/// Every services endpoint is unimplemented: the controller's load
/// catches the failures per service.
class _FakeServicesApi implements ServicesApi {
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
          create: (_) => HomeController(
            homeApi,
            alarmApi,
            servicesApi,
            _FakeDevicesApi(),
            hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          ),
        ),
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider<HapticsController>(
          create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        ),
        ChangeNotifierProvider(create: (_) => BoardController(boardApi)),
        Provider<CalendarApi>.value(value: calendarApi),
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

Finder _serviceSection(String title) =>
    find.widgetWithText(ServiceSection, title);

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

  testWidgets(
    'a device status tile opens Manage with its service section expanded',
    (tester) async {
      // A tall viewport so the home tiles are on screen without
      // scrolling.
      tester.view.physicalSize = const Size(1000, 2200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      await _pumpNavigationApp(tester);

      await tester.tap(find.text('Sonos'));
      await tester.pumpAndSettle();

      // The Manage tab opens on the services sub-view.
      expect(find.byType(ServicesScreen), findsOneWidget);

      // Every service endpoint fails on the fake, so each section
      // reports Unavailable — including the collapsed ones, which
      // keep their status line.
      expect(find.text('Unavailable'), findsNWidgets(5));

      // The targeted section is expanded: its controls render.
      expect(
        find.descendant(
          of: _serviceSection('Sonos'),
          matching: find.text('No Sonos groups found.'),
        ),
        findsOneWidget,
      );

      // The others are collapsed: their controls are gone.
      expect(
        find.descendant(
          of: _serviceSection('Philips Hue'),
          matching: find.text('On'),
        ),
        findsNothing,
      );
      expect(
        find.descendant(
          of: _serviceSection('Kasa'),
          matching: find.text('No plugs found.'),
        ),
        findsNothing,
      );
      expect(
        find.descendant(
          of: _serviceSection('Chromecast'),
          matching: find.text('Display board'),
        ),
        findsNothing,
      );
      expect(
        find.descendant(
          of: _serviceSection('Audio'),
          matching: find.text('Radio stations'),
        ),
        findsNothing,
      );
    },
  );

  testWidgets(
    'the Raspberry Pi tile opens the services sub-view with every section collapsed',
    (tester) async {
      tester.view.physicalSize = const Size(1000, 2200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      await _pumpNavigationApp(tester);

      // The Pi has no service section, so the tile carries no
      // target and the screen opens with its default: every
      // section collapsed to its status line.
      await tester.tap(find.text('Raspberry Pi'));
      await tester.pumpAndSettle();

      expect(find.byType(ServicesScreen), findsOneWidget);
      expect(
        find.descendant(
          of: _serviceSection('Chromecast'),
          matching: find.text('Display board'),
        ),
        findsNothing,
      );
      expect(
        find.descendant(
          of: _serviceSection('Audio'),
          matching: find.text('Radio stations'),
        ),
        findsNothing,
      );
    },
  );

  testWidgets(
    'a tile tap re-targets the services screen while its state is alive',
    (tester) async {
      tester.view.physicalSize = const Size(1000, 2200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      await _pumpNavigationApp(tester);

      // Visit Manage first: the nested shell keeps the services
      // screen alive, so the tile tap re-enters it instead of
      // rebuilding it.
      await tapTab(tester, Icons.tune_outlined);
      await tapTab(tester, Icons.home_outlined);

      await tester.tap(find.text('Philips Hue'));
      await tester.pumpAndSettle();

      expect(find.byType(ServicesScreen), findsOneWidget);

      // Only the targeted section is expanded.
      expect(
        find.descendant(
          of: _serviceSection('Philips Hue'),
          matching: find.text('On'),
        ),
        findsOneWidget,
      );
      expect(
        find.descendant(
          of: _serviceSection('Sonos'),
          matching: find.text('No Sonos groups found.'),
        ),
        findsNothing,
      );
      expect(
        find.descendant(
          of: _serviceSection('Chromecast'),
          matching: find.text('Display board'),
        ),
        findsNothing,
      );
    },
  );

  testWidgets(
    'a tile tap lands on the services sub-view even when Manage is on another sub-view',
    (tester) async {
      tester.view.physicalSize = const Size(1000, 2200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      await _pumpNavigationApp(tester);

      // Park the nested Manage shell on the board sub-view.
      await tapTab(tester, Icons.tune_outlined);
      await tester.tap(find.text('Board').first);
      await tester.pumpAndSettle();
      await tapTab(tester, Icons.home_outlined);

      await tester.tap(find.text('Sonos'));
      await tester.pumpAndSettle();

      // The tile's target wins: the services sub-view is showing,
      // with the targeted section expanded.
      expect(find.byType(ServicesScreen), findsOneWidget);
      expect(find.byType(BoardScreen), findsNothing);
      expect(
        find.descendant(
          of: _serviceSection('Sonos'),
          matching: find.text('No Sonos groups found.'),
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'the board window\'s create and edit actions open the preset builder',
    (tester) async {
      tester.view.physicalSize = const Size(1000, 2200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      final harness = await _pumpNavigationApp(tester);
      harness.boardApi.timelineResponse = BoardTimelineResponse(
        views: const {},
        presets: const [
          BoardPreset(name: 'Morning', order: ['weather'], builtIn: true),
          BoardPreset(
            name: 'Evening',
            order: ['bus.map', 'calendar.grid'],
            builtIn: false,
          ),
        ],
        order: const ['weather'],
        intro: const [],
        availableViews: const ['weather', 'bus.map', 'calendar.grid'],
      );

      await tapTab(tester, Icons.tune_outlined);
      await tester.tap(find.text('Board').first);
      await tester.pumpAndSettle();

      // Create opens the builder empty, pushed above the shell.
      await tester.tap(find.text('New preset'));
      await tester.pumpAndSettle();

      expect(find.byType(PresetBuilderScreen), findsOneWidget);
      expect(
        find.text('Compose the views a preset cycles through'),
        findsOneWidget,
      );

      // The full catalog is offered, calendar views included, under
      // their source group.
      final builder = find.byType(PresetBuilderScreen);
      expect(
        find.descendant(of: builder, matching: find.text('Calendar')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: builder, matching: find.text('Grid')),
        findsOneWidget,
      );

      await tester.tap(find.byTooltip('Back'));
      await tester.pumpAndSettle();
      expect(find.byType(PresetBuilderScreen), findsNothing);

      // Edit opens the builder prefilled with the stored preset's
      // parsed segments.
      await tester.tap(
        find.descendant(
          of: find.widgetWithText(PresetTile, 'Evening'),
          matching: find.text('Edit'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Edit preset'), findsOneWidget);
      expect(
        find.descendant(of: builder, matching: find.text('bus.map')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: builder, matching: find.text('calendar.grid')),
        findsOneWidget,
      );
    },
  );
}

Alarm _alarm({required String id}) {
  return Alarm(
    id: id,
    name: 'Alarm $id',
    time: '07:00',
    enabled: true,
    days: const ['monday'],
    sonos: const SonosSettings(
      enabled: true,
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
