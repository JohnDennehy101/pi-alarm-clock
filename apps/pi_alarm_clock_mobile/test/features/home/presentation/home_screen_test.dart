import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_light.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/home_screen.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/clock_text.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/device_status_section.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/firing_alarm_panel.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/next_alarm_card.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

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
/// the home screen loads, plus the stop calls the firing panel
/// dispatches; every other method is unimplemented.
class _FakeServicesApi implements ServicesApi {
  int stopAudioCalls = 0;
  final List<String> stoppedGroupIds = [];
  int turnHueOffCalls = 0;
  final List<String> stoppedPlugIds = [];
  final List<String> stoppedChromecastDeviceIds = [];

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
  Future<ServiceMessageResponse> stopAudio() async {
    stopAudioCalls++;
    return const ServiceMessageResponse(message: 'stopped');
  }

  @override
  Future<ServiceMessageResponse> stopSonosGroup(String groupId) async {
    stoppedGroupIds.add(groupId);
    return const ServiceMessageResponse(message: 'stopped');
  }

  @override
  Future<ServiceMessageResponse> turnHueOff() async {
    turnHueOffCalls++;
    return const ServiceMessageResponse(message: 'off');
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) async {
    stoppedPlugIds.add(plugId);
    return KasaSwitchResponse(message: 'off', plugId: plugId);
  }

  @override
  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''}) async {
    stoppedChromecastDeviceIds.add(deviceId);
    return const ChromecastStopResponse(message: 'stopped', deviceId: '');
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [DevicesApi] with seedable device listings; unset listings
/// serve empty lists and each can fail independently, so a test
/// decides which target names resolve.
class _FakeDevicesApi implements DevicesApi {
  KasaPlugsResponse plugsResponse = const KasaPlugsResponse(plugs: []);
  Object? getKasaPlugsError;

  SonosGroupsResponse sonosGroupsResponse = const SonosGroupsResponse(
    groups: [],
  );
  Object? getSonosGroupsError;

  /// When set, the groups listing answers only once the completer
  /// completes, so a test can hold the name resolution back past the
  /// panel's first frame.
  Completer<SonosGroupsResponse>? sonosGroupsPending;

  HueLightsResponse hueLightsResponse = const HueLightsResponse(lights: []);
  Object? getHueLightsError;

  ChromecastDevicesResponse chromecastDevicesResponse =
      const ChromecastDevicesResponse(devices: []);
  Object? getChromecastDevicesError;

  @override
  Future<KasaPlugsResponse> getKasaPlugs() async {
    if (getKasaPlugsError != null) throw getKasaPlugsError!;
    return plugsResponse;
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() async {
    if (getSonosGroupsError != null) throw getSonosGroupsError!;
    final pending = sonosGroupsPending;
    if (pending != null) return pending.future;
    return sonosGroupsResponse;
  }

  @override
  Future<HueLightsResponse> getHueLights() async {
    if (getHueLightsError != null) throw getHueLightsError!;
    return hueLightsResponse;
  }

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() async {
    if (getChromecastDevicesError != null) throw getChromecastDevicesError!;
    return chromecastDevicesResponse;
  }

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
    required this.servicesApi,
    required this.alarmController,
    required this.homeController,
  });

  final _FakeHomeApi homeApi;
  final _FakeAlarmApi alarmApi;
  final _FakeServicesApi servicesApi;
  final AlarmController alarmController;
  final HomeController homeController;
}

/// A tall viewport so the whole home dashboard renders without
/// scrolling, keeping the section-order assertions on-screen.
Future<_Harness> _pumpHome(
  WidgetTester tester, {
  List<Alarm> alarms = const [],
  DateTime? now,
  DateTime Function()? clock,
  _FakeServicesApi? servicesApi,
  _FakeDevicesApi? devicesApi,
}) async {
  tester.view.physicalSize = const Size(1000, 2200);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final homeApi = _FakeHomeApi();
  final alarmApi = _FakeAlarmApi()..alarms = alarms;
  final services = servicesApi ?? _FakeServicesApi();

  final homeController = HomeController(
    homeApi,
    alarmApi,
    services,
    devicesApi ?? _FakeDevicesApi(),
    hapticsController: HapticsController(FakeHapticsPreferencesStore()),
    clock: clock ?? (now == null ? null : () => now),
  )..load();
  final alarmController = AlarmController(AlarmRepository(api: alarmApi))
    ..load();

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        // Created through the providers so the tree's teardown disposes
        // them: HomeController's firing tick must not outlive the test.
        ChangeNotifierProvider<HomeController>(create: (_) => homeController),
        ChangeNotifierProvider<AlarmController>(create: (_) => alarmController),
        ChangeNotifierProvider<HapticsController>(
          create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        ),
      ],
      child: const MaterialApp(home: HomeScreen()),
    ),
  );
  await tester.pumpAndSettle();

  return _Harness(
    homeApi: homeApi,
    alarmApi: alarmApi,
    servicesApi: services,
    alarmController: alarmController,
    homeController: homeController,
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

  testWidgets('content sits inside a SafeArea below the system bars', (
    tester,
  ) async {
    await _pumpHome(tester);

    // The whole dashboard renders inside one SafeArea, matching the
    // alarms tab, so a status bar or display cutout pushes the content
    // down instead of overlapping it.
    final safeArea = find.byType(SafeArea);
    expect(safeArea, findsOneWidget);
    expect(
      find.descendant(of: safeArea, matching: find.byType(ClockText)),
      findsOneWidget,
    );

    final clockY = tester.getTopLeft(find.byType(ClockText)).dy;

    tester.view.padding = FakeViewPadding(top: 24);
    await tester.pump();

    expect(tester.getTopLeft(find.byType(ClockText)).dy, clockY + 24);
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

  // 2025-06-09 is a Monday; 07:45 fires inside the 08:00 window.
  group('the firing alarm panel', () {
    Future<_Harness> pumpFiring(WidgetTester tester) => _pumpHome(
      tester,
      alarms: [_firingAlarm()],
      now: DateTime(2025, 6, 9, 8, 0),
    );

    /// Taps the stop button of the expanded row labeled [label].
    Future<void> tapRowStop(WidgetTester tester, String label) async {
      final row = find.ancestor(
        of: find.text(label),
        matching: find.byType(Row),
      );
      await tester.tap(
        find.descendant(
          of: row,
          matching: find.widgetWithText(TextButton, 'Stop'),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('the panel renders above the dashboard while the alarm '
        'fires, showing the alarm name and time with the dashboard '
        'still visible beneath it', (tester) async {
      await pumpFiring(tester);

      expect(find.byType(FiringAlarmPanel), findsOneWidget);
      expect(find.text('Wake up'), findsOneWidget);
      expect(find.text('ALARM FIRING — 07:45'), findsOneWidget);

      // The dashboard stays visible beneath the panel, not replaced.
      expect(find.byType(ClockText), findsOneWidget);
      expect(find.byType(NextAlarmCard), findsOneWidget);
      expect(find.text('Device status'), findsOneWidget);

      final panelY = tester.getTopLeft(find.byType(FiringAlarmPanel)).dy;
      final clockY = tester.getTopLeft(find.byType(ClockText)).dy;
      expect(panelY, lessThan(clockY));
    });

    testWidgets('the panel uses theme colors, not error colors', (
      tester,
    ) async {
      await pumpFiring(tester);

      final context = tester.element(find.byType(FiringAlarmPanel));
      final colors = Theme.of(context).colorScheme;

      // The panel's own surface is the primaryContainer role.
      final panel = find.descendant(
        of: find.byType(FiringAlarmPanel),
        matching: find.byType(Container),
      );
      // The root Container is the outermost match, painted with the
      // panel's background; no container inside it uses error colors.
      final containers = tester.widgetList<Container>(panel).toList();
      expect(containers.first.color, colors.primaryContainer);
      for (final container in containers.skip(1)) {
        expect(container.color, isNot(colors.errorContainer));
      }

      // The header text carries the onPrimaryContainer role.
      final header = tester.widget<Text>(find.text('ALARM FIRING — 07:45'));
      expect(header.style?.color, colors.onPrimaryContainer);
    });

    testWidgets('one tap dispatches every stop call the alarm controls', (
      tester,
    ) async {
      final harness = await pumpFiring(tester);

      await tester.tap(find.widgetWithText(FilledButton, 'Stop alarm'));
      await tester.pumpAndSettle();

      // The firing-alarm stop is exempt from confirmation: the stop
      // calls dispatch on the tap itself, with no dialog in between.
      expect(find.byType(AlertDialog), findsNothing);

      final services = harness.servicesApi;
      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.turnHueOffCalls, 1);
      expect(services.stoppedPlugIds, containsAll(['plug-1', 'plug-2']));
      expect(services.stoppedChromecastDeviceIds, ['cast-1']);
    });

    testWidgets('stopping everything dismisses the panel within the '
        'fire window, leaving the dashboard', (tester) async {
      await pumpFiring(tester);

      await tester.tap(find.widgetWithText(FilledButton, 'Stop alarm'));
      await tester.pumpAndSettle();

      // The clock is still 08:00 — inside the fire window — but the
      // panel is gone because nothing is running anymore, and the
      // dashboard it sat above is still there.
      expect(find.byType(FiringAlarmPanel), findsNothing);
      expect(find.byType(ClockText), findsOneWidget);
      expect(find.text('Device status'), findsOneWidget);
    });

    testWidgets('expanding still exposes per-service stops with their own '
        'outcomes', (tester) async {
      final harness = await pumpFiring(tester);

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();

      // Five targets: the Sonos group (with the audio backstop folded
      // into its call), Hue, two Kasa plugs, and the Chromecast board.
      expect(find.text('Stop'), findsNWidgets(5));

      await tapRowStop(tester, 'Chromecast');

      expect(harness.servicesApi.stoppedChromecastDeviceIds, ['cast-1']);
      expect(harness.servicesApi.stopAudioCalls, 0);
      expect(find.text('Stopped'), findsOneWidget);

      // The other rows keep their stop actions available.
      expect(find.text('Stop'), findsNWidgets(4));
    });

    testWidgets('a partial stop keeps the panel up and the dashboard up', (
      tester,
    ) async {
      final harness = await pumpFiring(tester);

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();
      await tapRowStop(tester, 'Sonos');

      // The Sonos row's call folds the audio backstop in with the
      // group stop.
      expect(harness.servicesApi.stopAudioCalls, 1);
      expect(harness.servicesApi.stoppedGroupIds, ['group-1']);
      expect(harness.servicesApi.turnHueOffCalls, 0);

      // The panel stays up with the dashboard still beneath it.
      expect(find.byType(FiringAlarmPanel), findsOneWidget);
      expect(find.byType(ClockText), findsOneWidget);
    });

    testWidgets('the expanded rows name the configured targets', (
      tester,
    ) async {
      final devices = _FakeDevicesApi()
        ..sonosGroupsResponse = const SonosGroupsResponse(
          groups: [
            SonosGroup(
              id: 'group-1',
              coordinatorId: 'speaker-1',
              members: [
                SonosGroupMember(speakerId: 'speaker-1', name: 'Kitchen'),
                SonosGroupMember(speakerId: 'speaker-2', name: 'Patio'),
              ],
            ),
          ],
        )
        ..hueLightsResponse = const HueLightsResponse(
          lights: [HueLight(id: 'light-1', name: 'Hallway', isOn: false)],
        )
        ..plugsResponse = const KasaPlugsResponse(
          plugs: [
            KasaPlug(
              id: 'plug-1',
              alias: 'Christmas lights',
              model: 'HS110',
              ip: '192.168.1.10',
              isOn: true,
            ),
            KasaPlug(
              id: 'plug-2',
              alias: 'Tree lights',
              model: 'HS110',
              ip: '192.168.1.11',
              isOn: false,
            ),
          ],
        )
        ..chromecastDevicesResponse = const ChromecastDevicesResponse(
          devices: [
            ChromecastDevice(
              id: 'cast-1',
              name: 'Living room',
              ip: '192.168.1.60',
              port: 8009,
            ),
          ],
        );

      await _pumpHome(
        tester,
        alarms: [_firingAlarm()],
        now: DateTime(2025, 6, 9, 8, 0),
        devicesApi: devices,
      );

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();

      final panel = find.byType(FiringAlarmPanel);
      expect(
        find.descendant(of: panel, matching: find.text('Kitchen + Patio')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Hallway')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Christmas lights')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Tree lights')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Living room')),
        findsOneWidget,
      );

      // The resolved names replace the generic service labels, and the
      // folded audio backstop shows no row of its own.
      expect(
        find.descendant(of: panel, matching: find.text('Sonos')),
        findsNothing,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Hue lights')),
        findsNothing,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Chromecast')),
        findsNothing,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Audio')),
        findsNothing,
      );
    });

    testWidgets('an unresolvable name falls back to a generic row that '
        'still stops', (tester) async {
      final devices = _FakeDevicesApi()
        ..getSonosGroupsError = Exception('lan unreachable')
        ..getHueLightsError = Exception('lan unreachable')
        ..getChromecastDevicesError = Exception('lan unreachable');

      final harness = await _pumpHome(
        tester,
        alarms: [_firingAlarm()],
        now: DateTime(2025, 6, 9, 8, 0),
        devicesApi: devices,
      );

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();

      final panel = find.byType(FiringAlarmPanel);
      expect(
        find.descendant(of: panel, matching: find.text('Sonos')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Hue lights')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Chromecast')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Kasa plug')),
        findsNWidgets(2),
      );

      // The generic row's stop call still works: the Sonos row folds
      // the group stop and the audio backstop.
      final sonosRow = find.ancestor(
        of: find.descendant(of: panel, matching: find.text('Sonos')),
        matching: find.byType(Row),
      );
      await tester.tap(
        find.descendant(
          of: sonosRow,
          matching: find.widgetWithText(TextButton, 'Stop'),
        ),
      );
      await tester.pumpAndSettle();

      expect(harness.servicesApi.stopAudioCalls, 1);
      expect(harness.servicesApi.stoppedGroupIds, ['group-1']);
    });

    testWidgets('rows update to the resolved names when the listings '
        'arrive after the panel appears', (tester) async {
      final sonosPending = Completer<SonosGroupsResponse>();
      final devices = _FakeDevicesApi()
        ..sonosGroupsPending = sonosPending
        ..hueLightsResponse = const HueLightsResponse(
          lights: [HueLight(id: 'light-1', name: 'Hallway', isOn: false)],
        );

      final harness = await _pumpHome(
        tester,
        alarms: const [],
        now: DateTime(2025, 6, 9, 8, 0),
        devicesApi: devices,
      );
      expect(find.byType(FiringAlarmPanel), findsNothing);

      // The alarm starts firing between loads: the panel appears at
      // once while the Sonos groups listing is still in flight.
      harness.homeController.replaceAlarms([_firingAlarm()]);
      await tester.pump();

      final panel = find.byType(FiringAlarmPanel);
      expect(panel, findsOneWidget);

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();

      // The in-flight listing leaves the Sonos row generic; the Hue
      // listing already answered, so its row is named.
      expect(
        find.descendant(of: panel, matching: find.text('Sonos')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Hallway')),
        findsOneWidget,
      );

      // The listing arrives: the row updates to the resolved name.
      sonosPending.complete(
        const SonosGroupsResponse(
          groups: [
            SonosGroup(
              id: 'group-1',
              coordinatorId: 'speaker-1',
              members: [
                SonosGroupMember(speakerId: 'speaker-1', name: 'Kitchen'),
                SonosGroupMember(speakerId: 'speaker-2', name: 'Patio'),
              ],
            ),
          ],
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(
        find.descendant(of: panel, matching: find.text('Kitchen + Patio')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: panel, matching: find.text('Sonos')),
        findsNothing,
      );
    });
  });

  group('the firing alarm appearing on its own', () {
    testWidgets(
      'a fire window opening while the screen is showing brings up the '
      'firing alarm with no load and no user action',
      (tester) async {
        // 2025-06-09 is a Monday; the alarm fires 07:45 and the screen
        // is showing at 07:30, before the window opens.
        var now = DateTime(2025, 6, 9, 7, 30);

        final harness = await _pumpHome(
          tester,
          alarms: [_firingAlarm()],
          clock: () => now,
        );

        expect(find.byType(FiringAlarmPanel), findsNothing);

        // Both the home and alarm controllers read the list on the
        // first load; the tick must add no reads of its own.
        final readsAtFirstLoad = harness.alarmApi.getAlarmsCalls;
        expect(readsAtFirstLoad, 2);

        now = DateTime(2025, 6, 9, 7, 45);

        await tester.pump(const Duration(seconds: 15));
        await tester.pumpAndSettle();

        expect(find.byType(FiringAlarmPanel), findsOneWidget);
        expect(find.text('Wake up'), findsOneWidget);

        // Re-evaluating the cached list is not a reload.
        expect(harness.alarmApi.getAlarmsCalls, readsAtFirstLoad);
      },
    );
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

/// An alarm firing at 07:45 on a Monday that controls every service:
/// a Sonos group, Hue, two Kasa plugs, and the Chromecast board.
Alarm _firingAlarm() {
  return Alarm(
    id: 'alarm-1',
    name: 'Wake up',
    time: '07:45',
    enabled: true,
    days: ['monday'],
    sonos: const SonosSettings(
      enabled: true,
      target: SonosTarget(type: 'group', id: 'group-1'),
      source: AudioSource(type: 'radio', name: 'BBC'),
      volume: 40,
      gradualVolume: false,
      volumeDuration: 10,
    ),
    hue: const HueSettings(
      enabled: true,
      lightIds: ['light-1'],
      startBrightness: 10,
      brightness: 80,
      gradualBrightness: false,
      brightnessDuration: 10,
    ),
    kasa: const KasaSettings(enabled: true, plugIds: ['plug-1', 'plug-2']),
    chromecast: const ChromecastSettings(
      enabled: true,
      deviceId: 'cast-1',
      displayOffsetMinutes: 0,
      displayDurationMinutes: 30,
      boardTimeline: '',
      boardIntro: '',
    ),
  );
}
