import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/home_screen.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/clock_text.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/device_status_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/next_alarm_card.dart';
import 'package:provider/provider.dart';

/// Fake [HomeApi] with healthy statuses, counting health fetches.
class _FakeHomeApi implements HomeApi {
  int getHealthCalls = 0;

  @override
  Future<HealthStatus> getHealth() async {
    getHealthCalls++;
    return const HealthStatus(status: 'ok');
  }

  @override
  Future<HueStatus> getHue() async =>
      const HueStatus(available: true, connected: true);

  @override
  Future<SonosResponse> getSonos() async => const SonosResponse(
    status: SonosStatus(available: true, connected: true),
    speakers: [],
  );
}

/// Fake [ServicesApi] serving only the Kasa and Chromecast statuses
/// the home screen loads; every other method is unimplemented.
class _FakeServicesApi implements ServicesApi {
  @override
  Future<KasaStatus> getKasa() async =>
      const KasaStatus(available: true, connected: true);

  @override
  Future<ChromecastStatusResponse> getChromecast() async =>
      const ChromecastStatusResponse(
        status: ChromecastStatus(available: true, connected: true),
        devices: [],
      );

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [AlarmApi] counting alarm-list fetches and serving a seeded
/// list; every other method is unimplemented.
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

/// The fakes and controllers a home test inspects after the screen
/// is pumped over them.
class _Harness {
  _Harness({
    required this.homeApi,
    required this.alarmApi,
    required this.alarmController,
  });

  final _FakeHomeApi homeApi;
  final _FakeAlarmApi alarmApi;
  final AlarmController alarmController;
}

/// A tall viewport so the whole home dashboard renders without
/// scrolling, keeping the section-order assertions on-screen.
Future<_Harness> _pumpHome(WidgetTester tester) async {
  tester.view.physicalSize = const Size(1000, 2200);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final homeApi = _FakeHomeApi();
  final alarmApi = _FakeAlarmApi();

  final homeController = HomeController(homeApi, alarmApi, _FakeServicesApi())
    ..load();
  final alarmController = AlarmController(AlarmRepository(api: alarmApi))
    ..load();

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<HomeController>.value(value: homeController),
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
      ],
      child: const MaterialApp(home: HomeScreen()),
    ),
  );
  await tester.pumpAndSettle();

  return _Harness(
    homeApi: homeApi,
    alarmApi: alarmApi,
    alarmController: alarmController,
  );
}

void main() {
  testWidgets('the clock is the dominant element, with the remaining '
      'sections in descending prominence', (tester) async {
    final harness = await _pumpHome(tester);

    // One schedulable alarm so the next-alarm card has content.
    harness.alarmApi.alarms = [_alarm(scheduledOn: _todayWeekdayName())];
    await harness.alarmController.load();
    await tester.pumpAndSettle();

    final context = tester.element(find.byType(HomeScreen));
    final theme = Theme.of(context);

    // The "Overview" title is gone: the clock is the title.
    expect(find.text('Overview'), findsNothing);

    // The clock renders at the displayLarge scale and is the single
    // largest text on the screen.
    final clock = find.descendant(
      of: find.byType(ClockText),
      matching: find.byType(Text),
    );
    final clockStyle = tester.widget<Text>(clock).style!;
    expect(clockStyle.fontSize, theme.textTheme.displayLarge!.fontSize);

    final otherTexts = tester
        .widgetList<Text>(
          find.descendant(
            of: find.byType(HomeScreen),
            matching: find.byType(Text),
          ),
        )
        .where((text) => text != tester.widget<Text>(clock));
    for (final text in otherTexts) {
      expect(
        text.style?.fontSize ?? theme.textTheme.bodyMedium!.fontSize!,
        lessThan(clockStyle.fontSize!),
        reason: '"${text.data}" must stay smaller than the clock',
      );
    }

    // Beneath the clock: the date line, the next alarm, and the
    // device status, in that order.
    final dateText = MaterialLocalizations.of(context)
        .formatFullDate(DateTime.now());
    expect(find.text(dateText), findsOneWidget);
    expect(find.byType(NextAlarmCard), findsOneWidget);
    expect(find.text('Device status'), findsOneWidget);

    final clockY = tester.getTopLeft(find.byType(ClockText)).dy;
    final dateY = tester.getTopLeft(find.text(dateText)).dy;
    final nextAlarmY = tester.getTopLeft(find.byType(NextAlarmCard)).dy;
    final statusY = tester.getTopLeft(find.byType(DeviceStatusSection)).dy;

    expect(clockY, lessThan(dateY));
    expect(dateY, lessThan(nextAlarmY));
    expect(nextAlarmY, lessThan(statusY));
  });

  testWidgets('the device status shows a tile for every service', (
    tester,
  ) async {
    await _pumpHome(tester);

    expect(find.text('Raspberry Pi'), findsOneWidget);
    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Philips Hue'), findsOneWidget);
    expect(find.text('Kasa'), findsOneWidget);
    expect(find.text('Chromecast'), findsOneWidget);

    // Every fake service reports connected.
    expect(find.text('Connected'), findsNWidgets(5));
  });

  testWidgets('pull-to-refresh reloads the home status and the alarms', (
    tester,
  ) async {
    final harness = await _pumpHome(tester);

    // The alarm list is fetched twice at startup: once by the alarm
    // controller and once by the home controller for its firing logic.
    expect(harness.homeApi.getHealthCalls, 1);
    expect(harness.alarmApi.getAlarmsCalls, 2);

    await tester.fling(find.byType(Scrollable), const Offset(0, 400), 1000);
    await tester.pumpAndSettle();

    expect(harness.homeApi.getHealthCalls, 2);
    expect(harness.alarmApi.getAlarmsCalls, 4);
  });
}

String _todayWeekdayName() {
  const names = [
    'monday',
    'tuesday',
    'wednesday',
    'thursday',
    'friday',
    'saturday',
    'sunday',
  ];

  return names[DateTime.now().weekday - 1];
}

Alarm _alarm({required String scheduledOn}) {
  return Alarm(
    id: 'alarm-1',
    name: 'Morning',
    time: '07:00',
    enabled: true,
    days: [scheduledOn],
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
