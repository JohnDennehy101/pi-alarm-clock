import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_light.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

/// Fake [HomeApi] returning healthy statuses; the fire-window tests
/// only care about the alarm list, but `load()` fetches everything.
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

class _FakeAlarmApi implements AlarmApi {
  List<Alarm> alarms = [];
  int getAlarmsCalls = 0;

  @override
  Future<List<Alarm>> getAlarms() {
    getAlarmsCalls++;
    return Future.value(alarms);
  }

  @override
  Future<Alarm> createAlarm(Alarm alarm) => Future.error(UnimplementedError());

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => Future.error(UnimplementedError());

  @override
  Future<void> deleteAlarm(String id) => Future.error(UnimplementedError());
}

/// Fake [ServicesApi] exercising only the stop calls the composed
/// alarm stop makes; every other method is unimplemented.
class _FakeServicesApi implements ServicesApi {
  int stopAudioCalls = 0;
  final List<String> stoppedGroupIds = [];
  int turnHueOffCalls = 0;
  final List<String> stoppedPlugIds = [];
  final List<String> stoppedChromecastDeviceIds = [];

  KasaStatus? kasaStatus;
  ChromecastStatusResponse? chromecastResponse;

  Object? stopAudioError;
  Object? stopSonosGroupError;
  Object? turnHueOffError;
  Object? turnKasaPlugOffError;
  Object? stopChromecastError;
  Object? getKasaError;
  Object? getChromecastError;

  @override
  Future<KasaStatus> getKasa() async {
    if (getKasaError != null) throw getKasaError!;
    return kasaStatus ?? const KasaStatus(available: true, connected: true);
  }

  @override
  Future<ChromecastStatusResponse> getChromecast() async {
    if (getChromecastError != null) throw getChromecastError!;
    return chromecastResponse ??
        const ChromecastStatusResponse(
          status: ChromecastStatus(available: true, connected: true),
          devices: [],
        );
  }

  @override
  Future<ServiceMessageResponse> stopAudio() async {
    stopAudioCalls++;
    if (stopAudioError != null) throw stopAudioError!;
    return const ServiceMessageResponse(message: 'stopped');
  }

  @override
  Future<ServiceMessageResponse> stopSonosGroup(String groupId) async {
    stoppedGroupIds.add(groupId);
    if (stopSonosGroupError != null) throw stopSonosGroupError!;
    return const ServiceMessageResponse(message: 'stopped');
  }

  @override
  Future<ServiceMessageResponse> turnHueOff() async {
    turnHueOffCalls++;
    if (turnHueOffError != null) throw turnHueOffError!;
    return const ServiceMessageResponse(message: 'off');
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) async {
    stoppedPlugIds.add(plugId);
    if (turnKasaPlugOffError != null) throw turnKasaPlugOffError!;
    return KasaSwitchResponse(message: 'off', plugId: plugId);
  }

  @override
  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''}) async {
    stoppedChromecastDeviceIds.add(deviceId);
    if (stopChromecastError != null) throw stopChromecastError!;
    return const ChromecastStopResponse(message: 'stopped', deviceId: '');
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

/// Fake [DevicesApi] serving the Kasa plug list the controller
/// resolves stop-row names from; every other endpoint is
/// unimplemented.
class _FakeDevicesApi implements DevicesApi {
  KasaPlugsResponse plugsResponse = const KasaPlugsResponse(plugs: []);
  Object? getKasaPlugsError;
  int getKasaPlugsCalls = 0;

  SonosGroupsResponse sonosGroupsResponse = const SonosGroupsResponse(
    groups: [],
  );
  Object? getSonosGroupsError;
  int getSonosGroupsCalls = 0;

  HueLightsResponse hueLightsResponse = const HueLightsResponse(lights: []);
  Object? getHueLightsError;
  int getHueLightsCalls = 0;

  ChromecastDevicesResponse chromecastDevicesResponse =
      const ChromecastDevicesResponse(devices: []);
  Object? getChromecastDevicesError;
  int getChromecastDevicesCalls = 0;

  @override
  Future<KasaPlugsResponse> getKasaPlugs() async {
    getKasaPlugsCalls++;
    if (getKasaPlugsError != null) throw getKasaPlugsError!;
    return plugsResponse;
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() async {
    getSonosGroupsCalls++;
    if (getSonosGroupsError != null) throw getSonosGroupsError!;
    return sonosGroupsResponse;
  }

  @override
  Future<HueLightsResponse> getHueLights() async {
    getHueLightsCalls++;
    if (getHueLightsError != null) throw getHueLightsError!;
    return hueLightsResponse;
  }

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() async {
    getChromecastDevicesCalls++;
    if (getChromecastDevicesError != null) throw getChromecastDevicesError!;
    return chromecastDevicesResponse;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError(invocation.memberName.toString());
}

const _defaultSonos = SonosSettings(
  enabled: true,
  target: SonosTarget(type: 'group', id: 'group-1'),
  source: AudioSource(type: 'radio', name: 'BBC'),
  volume: 40,
  gradualVolume: false,
  volumeDuration: 10,
);

const _defaultHue = HueSettings(
  enabled: false,
  lightIds: [],
  startBrightness: 10,
  brightness: 80,
  gradualBrightness: false,
  brightnessDuration: 10,
);

const _defaultKasa = KasaSettings(enabled: false, plugIds: []);

const _defaultChromecast = ChromecastSettings(
  enabled: false,
  deviceId: '',
  displayOffsetMinutes: 0,
  displayDurationMinutes: 0,
  boardTimeline: '',
  boardIntro: '',
);

Alarm _alarm({
  String id = 'alarm-1',
  String time = '07:00',
  bool enabled = true,
  List<String> days = const ['monday'],
  DateTime? date,
  SonosSettings sonos = _defaultSonos,
  HueSettings hue = _defaultHue,
  KasaSettings kasa = _defaultKasa,
  ChromecastSettings chromecast = _defaultChromecast,
}) {
  return Alarm(
    id: id,
    name: 'Alarm $id',
    time: time,
    enabled: enabled,
    days: days,
    date: date,
    sonos: sonos,
    hue: hue,
    kasa: kasa,
    chromecast: chromecast,
  );
}

/// Loads the controller with the given alarms at a fixed "now".
Future<HomeController> _load({
  required List<Alarm> alarms,
  required DateTime now,
}) async {
  final loaded = _controller(alarms, now: () => now);

  await loaded.controller.load();

  return loaded.controller;
}

/// A controller over [alarms] whose "now" is whatever [now] holds at
/// the moment it is read. The caller loads it.
({HomeController controller, _FakeAlarmApi api, _FakeDevicesApi devices})
_controller(List<Alarm> alarms, {required DateTime Function() now}) {
  final api = _FakeAlarmApi()..alarms = alarms;
  final devices = _FakeDevicesApi();

  return (
    controller: HomeController(
      _FakeHomeApi(),
      api,
      _FakeServicesApi(),
      devices,
      hapticsController: HapticsController(FakeHapticsPreferencesStore()),
      clock: now,
    ),
    api: api,
    devices: devices,
  );
}

/// A controller over one alarm at a fixed now, with a haptics store
/// the caller seeds and a callback standing in for the firing haptic
/// so a test counts dispatches. Construct inside a fakeAsync zone
/// when timers matter; the caller loads the controller.
({
  HomeController controller,
  FakeHapticsPreferencesStore hapticsStore,
  HapticsController haptics,
})
_hapticController(
  Alarm alarm,
  DateTime now, {
  required void Function() firingHaptic,
}) {
  final hapticsStore = FakeHapticsPreferencesStore();
  final haptics = HapticsController(hapticsStore);

  return (
    controller: HomeController(
      _FakeHomeApi(),
      _FakeAlarmApi()..alarms = [alarm],
      _FakeServicesApi(),
      _FakeDevicesApi(),
      hapticsController: haptics,
      firingHaptic: firingHaptic,
      clock: () => now,
    ),
    hapticsStore: hapticsStore,
    haptics: haptics,
  );
}

const fullAlarm = Alarm(
  id: 'alarm-1',
  name: 'Wake up',
  time: '07:45',
  enabled: true,
  days: ['monday'],
  sonos: _defaultSonos,
  hue: HueSettings(
    enabled: true,
    lightIds: ['light-1'],
    startBrightness: 10,
    brightness: 80,
    gradualBrightness: false,
    brightnessDuration: 10,
  ),
  kasa: KasaSettings(enabled: true, plugIds: ['plug-1', 'plug-2']),
  chromecast: ChromecastSettings(
    enabled: true,
    deviceId: 'cast-1',
    displayOffsetMinutes: 0,
    displayDurationMinutes: 30,
    boardTimeline: '',
    boardIntro: '',
  ),
);

void main() {
  // 2025-06-09 is a Monday.
  final mondayMorning = DateTime(2025, 6, 9, 8, 0);

  group('HomeController firing alarm', () {
    test('an alarm inside its fire window is firing', () async {
      // Fires 07:45, window runs to 08:15 (30-minute floor).
      final controller = await _load(
        alarms: [_alarm(time: '07:45')],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isTrue);
      expect(controller.firingAlarm?.id, 'alarm-1');
    });

    test('an alarm before its fire window is not firing', () async {
      final controller = await _load(
        alarms: [_alarm(time: '08:30')],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });

    test('an alarm after its fire window is not firing', () async {
      // Fired at 07:00; the 30-minute window ended at 07:30.
      final controller = await _load(
        alarms: [_alarm(time: '07:00')],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });

    test('a disabled alarm is never firing', () async {
      final controller = await _load(
        alarms: [_alarm(time: '07:45', enabled: false)],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });

    test('the fire window extends to the longest action duration', () async {
      // Fires 06:45 with a 90-minute board display: the window runs
      // to 08:15, past what the 30-minute floor would give.
      final controller = await _load(
        alarms: [
          _alarm(
            time: '06:45',
            chromecast: const ChromecastSettings(
              enabled: true,
              deviceId: 'cast-1',
              displayOffsetMinutes: 0,
              displayDurationMinutes: 90,
              boardTimeline: '',
              boardIntro: '',
            ),
          ),
        ],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isTrue);
    });

    test('a one-off alarm fires on its date within the window', () async {
      final controller = await _load(
        alarms: [_alarm(time: '07:50', date: DateTime(2025, 6, 9))],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isTrue);
    });

    test('a one-off alarm on a past date is not firing', () async {
      final controller = await _load(
        alarms: [_alarm(time: '07:50', date: DateTime(2025, 6, 8))],
        now: mondayMorning,
      );

      expect(controller.isAlarmFiring, isFalse);
    });

    test(
      'a fire window crossing midnight is still firing after midnight',
      () async {
        // Sunday 23:45 fire, 30-minute window runs into Monday 00:15.
        final controller = await _load(
          alarms: [
            _alarm(time: '23:45', days: const ['sunday']),
          ],
          now: DateTime(2025, 6, 9, 0, 5),
        );

        expect(controller.isAlarmFiring, isTrue);
      },
    );

    test('an alarm stops being firing once its window passes', () async {
      var now = mondayMorning;
      final api = _FakeAlarmApi()..alarms = [_alarm(time: '07:45')];

      final controller = HomeController(
        _FakeHomeApi(),
        api,
        _FakeServicesApi(),
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => now,
      );

      await controller.load();
      expect(controller.isAlarmFiring, isTrue);

      now = DateTime(2025, 6, 9, 8, 30);
      await controller.load();

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });
  });

  group('HomeController firing tick', () {
    // 2025-06-09 is a Monday; 07:45 opens a 30-minute fire window,
    // so the controller runs from 07:30, before the window opens.
    test('a fire window opening between ticks starts firing', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([_alarm(time: '07:45')], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isFalse);
        expect(loaded.api.getAlarmsCalls, 1);

        now = DateTime(2025, 6, 9, 7, 45);
        async.elapse(const Duration(seconds: 15));

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(loaded.controller.firingAlarm?.id, 'alarm-1');

        // The tick re-evaluates the cached list; it is not a reload.
        expect(loaded.api.getAlarmsCalls, 1);

        loaded.controller.dispose();
      });
    });

    test('a fire window passing between ticks ends the firing state', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([_alarm(time: '07:45')], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        now = DateTime(2025, 6, 9, 7, 45);
        async.elapse(const Duration(seconds: 15));
        expect(loaded.controller.isAlarmFiring, isTrue);

        now = DateTime(2025, 6, 9, 8, 30);
        async.elapse(const Duration(seconds: 15));

        expect(loaded.controller.isAlarmFiring, isFalse);
        expect(loaded.controller.firingAlarm, isNull);

        loaded.controller.dispose();
      });
    });

    test('a tick that changes nothing notifies no one', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([_alarm(time: '07:45')], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        var notifications = 0;
        loaded.controller.addListener(() => notifications++);

        async.elapse(const Duration(seconds: 30));

        expect(notifications, 0);

        loaded.controller.dispose();
      });
    });

    test('a tick does not bring back a window the user stopped', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 8, 0);
        final loaded = _controller([fullAlarm], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);

        loaded.controller.stopFiringAlarm();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isFalse);

        // Still inside the fire window: only a reload or a tick could
        // put the presentation back.
        now = DateTime(2025, 6, 9, 8, 10);
        async.elapse(const Duration(minutes: 10));

        expect(loaded.controller.isAlarmFiring, isFalse);

        loaded.controller.dispose();
      });
    });

    test('dispose stops the tick', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([_alarm(time: '07:45')], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        var notifications = 0;
        loaded.controller.addListener(() => notifications++);

        // The window opens: the live tick reports it.
        now = DateTime(2025, 6, 9, 7, 45);
        async.elapse(const Duration(seconds: 15));
        expect(loaded.controller.isAlarmFiring, isTrue);

        loaded.controller.dispose();
        final notificationsAfterDispose = notifications;

        // The window passes: a live tick would report the change.
        now = DateTime(2025, 6, 9, 8, 30);
        async.elapse(const Duration(minutes: 1));

        expect(notifications, notificationsAfterDispose);
      });
    });
  });

  group('HomeController alarm list updates', () {
    // 2025-06-09 is a Monday; 07:45 opens a 30-minute fire window.
    test('an alarm pushed after load starts firing without a reload', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isFalse);

        // The alarm is saved on the alarms tab; the bootstrap
        // listener pushes the fresh list into the home cache.
        loaded.api.alarms = [_alarm(time: '07:45')];
        now = DateTime(2025, 6, 9, 7, 45);
        loaded.controller.replaceAlarms(loaded.api.alarms);

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(loaded.controller.firingAlarm?.id, 'alarm-1');

        // The push replaced the cache; no fetch happened.
        expect(loaded.api.getAlarmsCalls, 1);

        loaded.controller.dispose();
      });
    });

    test('a pushed alarm outside its window fires on a later tick', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final loaded = _controller([], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        loaded.controller.replaceAlarms([_alarm(time: '07:45')]);
        expect(loaded.controller.isAlarmFiring, isFalse);

        now = DateTime(2025, 6, 9, 7, 45);
        async.elapse(const Duration(seconds: 15));
        expect(loaded.controller.isAlarmFiring, isTrue);

        loaded.controller.dispose();
      });
    });

    test('removing a firing alarm ends the firing state', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 8, 0);
        final loaded = _controller([fullAlarm], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);

        loaded.controller.replaceAlarms([]);

        expect(loaded.controller.isAlarmFiring, isFalse);
        expect(loaded.controller.firingAlarm, isNull);

        loaded.controller.dispose();
      });
    });

    test('a push notifies listeners only when the firing state changes', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 45);
        final loaded = _controller([], now: () => now);
        loaded.controller.load();
        async.flushMicrotasks();

        var notifications = 0;
        loaded.controller.addListener(() => notifications++);

        final alarm = _alarm(time: '07:45');
        loaded.controller.replaceAlarms([alarm]);
        expect(notifications, 1);

        // A push carrying the same instance and no firing change
        // rebuilds nothing.
        loaded.controller.replaceAlarms([alarm]);
        expect(notifications, 1);

        // An edited alarm arrives as a new instance while firing:
        // the panel must rebuild to show its new name and time.
        loaded.controller.replaceAlarms([alarm.copyWith(name: 'Renamed')]);
        expect(notifications, 2);
        expect(loaded.controller.firingAlarm?.name, 'Renamed');

        loaded.controller.dispose();
      });
    });
  });

  group('HomeController stop firing alarm', () {
    // 2025-06-09 is a Monday; 07:45 fires inside the 08:00 window.
    final mondayMorning = DateTime(2025, 6, 9, 8, 0);

    Future<({HomeController controller, _FakeServicesApi services})>
    loadForStop(Alarm alarm, {bool firing = true}) async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()
          ..alarms = firing ? [alarm] : [alarm.copyWith(enabled: false)],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();

      return (controller: controller, services: services);
    }

    test('stop dispatches every stop the firing alarm controls', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.turnHueOffCalls, 1);
      expect(services.stoppedPlugIds, ['plug-1', 'plug-2']);
      expect(services.stoppedChromecastDeviceIds, ['cast-1']);
      expect(controller.stopErrors, isEmpty);
      expect(controller.isStopping, isFalse);
    });

    test('one failing service does not block the others', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;
      final failure = Exception('hue unreachable');
      services.turnHueOffError = failure;

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.stoppedPlugIds, ['plug-1', 'plug-2']);
      expect(services.stoppedChromecastDeviceIds, ['cast-1']);

      expect(controller.stopErrors, hasLength(1));
      expect(controller.stopErrors.single.label, 'Hue lights');
      expect(controller.stopErrors.single.error, same(failure));
    });

    test('a failing plug does not block the other plug or the rest', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;
      services.turnKasaPlugOffError = Exception('plug offline');

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.turnHueOffCalls, 1);
      expect(services.stoppedPlugIds, ['plug-1', 'plug-2']);
      expect(services.stoppedChromecastDeviceIds, ['cast-1']);

      expect(controller.stopErrors, hasLength(2));
      expect(
        controller.stopErrors.map((failure) => failure.label),
        everyElement('Kasa plug'),
      );
      for (final failure in controller.stopErrors) {
        expect(failure.error, same(services.turnKasaPlugOffError));
      }
    });

    test('services the alarm does not enable are not stopped', () async {
      final loaded = await loadForStop(_alarm(time: '07:45'));
      final controller = loaded.controller;
      final services = loaded.services;

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.turnHueOffCalls, 0);
      expect(services.stoppedPlugIds, isEmpty);
      expect(services.stoppedChromecastDeviceIds, isEmpty);
      expect(controller.stopErrors, isEmpty);
    });

    test('a speaker-target alarm skips the group stop', () async {
      final alarm = _alarm(
        time: '07:45',
        sonos: const SonosSettings(
          enabled: true,
          target: SonosTarget(type: 'speaker', id: 'R:2'),
          source: AudioSource(type: 'radio', name: 'BBC'),
          volume: 40,
          gradualVolume: false,
          volumeDuration: 10,
        ),
      );
      final loaded = await loadForStop(alarm);
      final controller = loaded.controller;
      final services = loaded.services;

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, isEmpty);
    });

    test('stop does nothing when no alarm is firing', () async {
      final loaded = await loadForStop(fullAlarm, firing: false);
      final controller = loaded.controller;
      final services = loaded.services;

      expect(controller.isAlarmFiring, isFalse);

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 0);
      expect(services.stoppedGroupIds, isEmpty);
      expect(services.turnHueOffCalls, 0);
      expect(services.stoppedPlugIds, isEmpty);
      expect(services.stoppedChromecastDeviceIds, isEmpty);
      expect(controller.stopErrors, isEmpty);
    });
  });

  group('HomeController per-service alarm stops', () {
    // 2025-06-09 is a Monday; 07:45 fires inside the 08:00 window.
    final mondayMorning = DateTime(2025, 6, 9, 8, 0);

    Future<({HomeController controller, _FakeServicesApi services})>
    loadForStop(Alarm alarm) async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [alarm],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();

      return (controller: controller, services: services);
    }

    const fullAlarm = Alarm(
      id: 'alarm-1',
      name: 'Wake up',
      time: '07:45',
      enabled: true,
      days: ['monday'],
      sonos: _defaultSonos,
      hue: HueSettings(
        enabled: true,
        lightIds: ['light-1'],
        startBrightness: 10,
        brightness: 80,
        gradualBrightness: false,
        brightnessDuration: 10,
      ),
      kasa: KasaSettings(enabled: true, plugIds: ['plug-1', 'plug-2']),
      chromecast: ChromecastSettings(
        enabled: true,
        deviceId: 'cast-1',
        displayOffsetMinutes: 0,
        displayDurationMinutes: 30,
        boardTimeline: '',
        boardIntro: '',
      ),
    );

    test('stop targets cover exactly the services the alarm enables', () async {
      final loaded = await loadForStop(fullAlarm);

      // The audio backstop folds into the Sonos row's call, so no
      // separate audio row shows for a Sonos-configured alarm.
      expect(loaded.controller.alarmStopTargets.map((t) => t.key), [
        'sonos',
        'hue',
        'kasa:plug-1',
        'kasa:plug-2',
        'chromecast',
      ]);
    });

    test(
      'a minimal alarm folds the audio backstop into its Sonos row',
      () async {
        final loaded = await loadForStop(_alarm(time: '07:45'));

        expect(loaded.controller.alarmStopTargets.map((t) => t.key), ['sonos']);
      },
    );

    test(
      'a speaker-target alarm gets a Sonos row carrying the backstop',
      () async {
        final alarm = _alarm(
          time: '07:45',
          sonos: const SonosSettings(
            enabled: true,
            target: SonosTarget(type: 'speaker', id: 'R:2'),
            source: AudioSource(type: 'radio', name: 'BBC'),
            volume: 40,
            gradualVolume: false,
            volumeDuration: 10,
          ),
        );
        final loaded = await loadForStop(alarm);

        expect(loaded.controller.alarmStopTargets.map((t) => t.key), ['sonos']);
      },
    );

    test('no alarm firing means no stop targets', () async {
      final loaded = await loadForStop(fullAlarm.copyWith(enabled: false));

      expect(loaded.controller.isAlarmFiring, isFalse);
      expect(loaded.controller.alarmStopTargets, isEmpty);
    });

    const sonosDisabled = SonosSettings(
      enabled: false,
      target: SonosTarget(type: '', id: ''),
      source: AudioSource(type: ''),
      volume: 15,
      gradualVolume: false,
      volumeDuration: 2,
    );

    const hueEnabled = HueSettings(
      enabled: true,
      lightIds: ['light-1'],
      startBrightness: 10,
      brightness: 80,
      gradualBrightness: false,
      brightnessDuration: 10,
    );

    const kasaEnabled = KasaSettings(enabled: true, plugIds: ['plug-1']);

    const castEnabled = ChromecastSettings(
      enabled: true,
      deviceId: 'cast-1',
      displayOffsetMinutes: 0,
      displayDurationMinutes: 30,
      boardTimeline: '',
      boardIntro: '',
    );

    test('a Sonos-disabled alarm keeps the audio row', () async {
      final loaded = await loadForStop(
        _alarm(time: '07:45', sonos: sonosDisabled),
      );

      expect(loaded.controller.alarmStopTargets.map((t) => t.key), ['audio']);
    });

    test('unconfigured services get no row', () async {
      final hueOnly = await loadForStop(
        _alarm(time: '07:45', sonos: sonosDisabled, hue: hueEnabled),
      );
      expect(hueOnly.controller.alarmStopTargets.map((t) => t.key), [
        'audio',
        'hue',
      ]);

      final kasaOnly = await loadForStop(
        _alarm(time: '07:45', sonos: sonosDisabled, kasa: kasaEnabled),
      );
      expect(kasaOnly.controller.alarmStopTargets.map((t) => t.key), [
        'audio',
        'kasa:plug-1',
      ]);

      final castOnly = await loadForStop(
        _alarm(time: '07:45', sonos: sonosDisabled, chromecast: castEnabled),
      );
      expect(castOnly.controller.alarmStopTargets.map((t) => t.key), [
        'audio',
        'chromecast',
      ]);
    });

    test('rows are named as the alarm settings name them', () async {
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

      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        _FakeServicesApi(),
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );
      await controller.load();

      expect(controller.alarmStopTargets.map((t) => t.label), [
        'Kitchen + Patio',
        'Hallway',
        'Christmas lights',
        'Tree lights',
        'Living room',
      ]);

      controller.dispose();
    });

    test('the Hue row names every configured light', () async {
      final devices = _FakeDevicesApi()
        ..hueLightsResponse = const HueLightsResponse(
          lights: [
            HueLight(id: 'light-1', name: 'Hallway', isOn: false),
            HueLight(id: 'light-2', name: 'Landing', isOn: true),
          ],
        );

      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()
          ..alarms = [
            _alarm(
              time: '07:45',
              sonos: sonosDisabled,
              hue: const HueSettings(
                enabled: true,
                lightIds: ['light-1', 'light-2'],
                startBrightness: 10,
                brightness: 80,
                gradualBrightness: false,
                brightnessDuration: 10,
              ),
            ),
          ],
        _FakeServicesApi(),
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );
      await controller.load();

      final hue = controller.alarmStopTargets.firstWhere(
        (t) => t.service == AlarmStopService.hue,
      );
      expect(hue.label, 'Hallway + Landing');

      controller.dispose();
    });

    test('unresolved names keep the generic labels', () async {
      // The default fake listings are empty, so no name resolves.
      final loaded = await loadForStop(fullAlarm);

      expect(loaded.controller.alarmStopTargets.map((t) => t.label), [
        'Sonos',
        'Hue lights',
        'Kasa plug',
        'Kasa plug',
        'Chromecast',
      ]);
    });

    test('stop-all calls exactly the shown rows calls', () async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()
          ..alarms = [
            _alarm(
              time: '07:45',
              sonos: sonosDisabled,
              hue: hueEnabled,
              kasa: kasaEnabled,
            ),
          ],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );
      await controller.load();

      expect(controller.alarmStopTargets.map((t) => t.key), [
        'audio',
        'hue',
        'kasa:plug-1',
      ]);

      await controller.stopFiringAlarm();

      // Exactly the rows' calls: the audio backstop, the Hue off, and
      // the one plug — no group stop for the disabled Sonos, no
      // Chromecast call for the unconfigured board.
      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, isEmpty);
      expect(services.turnHueOffCalls, 1);
      expect(services.stoppedPlugIds, ['plug-1']);
      expect(services.stoppedChromecastDeviceIds, isEmpty);

      controller.dispose();
    });

    test('stopping the Sonos row dispatches its folded calls only', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;

      final sonos = controller.alarmStopTargets.firstWhere(
        (t) => t.service == AlarmStopService.sonos,
      );
      await controller.stopAlarmService(sonos);

      // The row's call folds the audio backstop in with the group stop.
      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.turnHueOffCalls, 0);
      expect(services.stoppedPlugIds, isEmpty);
      expect(services.stoppedChromecastDeviceIds, isEmpty);

      expect(controller.isAlarmServiceStopped(sonos), isTrue);
      expect(controller.alarmServiceError(sonos), isNull);
    });

    test('a per-plug stop dispatches only that plug', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;

      final plug = controller.alarmStopTargets.firstWhere(
        (t) => t.key == 'kasa:plug-2',
      );
      await controller.stopAlarmService(plug);

      expect(services.stoppedPlugIds, ['plug-2']);
      expect(services.stopAudioCalls, 0);
      expect(services.turnHueOffCalls, 0);
      expect(controller.isAlarmServiceStopped(plug), isTrue);
    });

    test(
      'a failing row reports its error without touching the others',
      () async {
        final loaded = await loadForStop(fullAlarm);
        final controller = loaded.controller;
        final services = loaded.services;
        final failure = Exception('hue unreachable');
        services.turnHueOffError = failure;

        final hue = controller.alarmStopTargets.firstWhere(
          (t) => t.service == AlarmStopService.hue,
        );
        final sonos = controller.alarmStopTargets.firstWhere(
          (t) => t.service == AlarmStopService.sonos,
        );

        await controller.stopAlarmService(hue);
        await controller.stopAlarmService(sonos);

        expect(controller.alarmServiceError(hue), same(failure));
        expect(controller.isAlarmServiceStopped(hue), isFalse);
        expect(controller.alarmServiceError(sonos), isNull);
        expect(controller.isAlarmServiceStopped(sonos), isTrue);

        // The others' stop actions remain available and still work.
        final plug = controller.alarmStopTargets.firstWhere(
          (t) => t.key == 'kasa:plug-1',
        );
        await controller.stopAlarmService(plug);

        expect(services.stoppedPlugIds, ['plug-1']);
        expect(controller.isAlarmServiceStopped(plug), isTrue);
      },
    );

    test('a failed row can be retried', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;

      services.turnHueOffError = Exception('hue unreachable');

      final hue = controller.alarmStopTargets.firstWhere(
        (t) => t.service == AlarmStopService.hue,
      );
      await controller.stopAlarmService(hue);
      expect(controller.alarmServiceError(hue), isNotNull);

      services.turnHueOffError = null;
      await controller.stopAlarmService(hue);

      expect(services.turnHueOffCalls, 2);
      expect(controller.alarmServiceError(hue), isNull);
      expect(controller.isAlarmServiceStopped(hue), isTrue);
    });

    test('the composed stop records each row outcome', () async {
      final loaded = await loadForStop(fullAlarm);
      final controller = loaded.controller;
      final services = loaded.services;
      services.turnHueOffError = Exception('hue unreachable');

      await controller.stopFiringAlarm();

      for (final target in controller.alarmStopTargets) {
        if (target.service == AlarmStopService.hue) {
          expect(controller.alarmServiceError(target), isNotNull);
          expect(controller.isAlarmServiceStopped(target), isFalse);
        } else {
          expect(controller.alarmServiceError(target), isNull);
          expect(controller.isAlarmServiceStopped(target), isTrue);
        }
      }

      expect(controller.stopErrors.single.label, 'Hue lights');
      expect(controller.stopErrors.single.error, isNotNull);
    });

    test('an individual stop does nothing when no alarm is firing', () async {
      final loaded = await loadForStop(fullAlarm.copyWith(enabled: false));
      final controller = loaded.controller;
      final services = loaded.services;

      await controller.stopAlarmService(
        const AlarmStopTarget(AlarmStopService.audio),
      );

      expect(services.stopAudioCalls, 0);
    });
  });

  group('HomeController firing dismissal', () {
    // 2025-06-09 is a Monday; 07:45 fires inside the 08:00 window.
    final mondayMorning = DateTime(2025, 6, 9, 8, 0);

    test('stopping everything ends the firing presentation', () async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();
      expect(controller.isAlarmFiring, isTrue);

      await controller.stopFiringAlarm();

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });

    test('a dismissed window stays dismissed on reload', () async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();
      await controller.stopFiringAlarm();
      await controller.load();

      expect(controller.isAlarmFiring, isFalse);
    });

    test('a failed stop keeps the firing presentation up', () async {
      final services = _FakeServicesApi()..stopChromecastError = 'nope';
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();
      await controller.stopFiringAlarm();

      expect(controller.isAlarmFiring, isTrue);

      services.stopChromecastError = null;
      await controller.stopFiringAlarm();

      expect(controller.isAlarmFiring, isFalse);
    });

    test('a partial stop keeps the firing presentation up', () async {
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        services,
        _FakeDevicesApi(),
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();
      await controller.stopAlarmService(
        const AlarmStopTarget(AlarmStopService.audio),
      );

      expect(controller.isAlarmFiring, isTrue);
    });

    test(
      'stopping one row at a time ends the presentation on the last',
      () async {
        final services = _FakeServicesApi();
        final controller = HomeController(
          _FakeHomeApi(),
          _FakeAlarmApi()..alarms = [fullAlarm],
          services,
          _FakeDevicesApi(),
          hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          clock: () => mondayMorning,
        );

        await controller.load();

        final targets = controller.alarmStopTargets;
        expect(targets, isNotEmpty);

        for (final target in targets.take(targets.length - 1)) {
          await controller.stopAlarmService(target);
          expect(controller.isAlarmFiring, isTrue);
        }

        await controller.stopAlarmService(targets.last);

        expect(controller.isAlarmFiring, isFalse);
      },
    );
  });

  group('HomeController Kasa plug names', () {
    // 2025-06-09 is a Monday; fullAlarm's 07:45 fire opens a window
    // that contains 08:00.
    final mondayMorning = DateTime(2025, 6, 9, 8, 0);

    const plugs = KasaPlugsResponse(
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
    );

    List<String> kasaLabels(HomeController controller) => controller
        .alarmStopTargets
        .where((target) => target.service == AlarmStopService.kasa)
        .map((target) => target.label)
        .toList();

    test('stop rows name the firing plugs by their aliases', () async {
      final devices = _FakeDevicesApi()..plugsResponse = plugs;
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        _FakeServicesApi(),
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();

      expect(kasaLabels(controller), ['Christmas lights', 'Tree lights']);
      expect(devices.getKasaPlugsCalls, 1);

      controller.dispose();
    });

    test(
      'a plug missing from the discovered list keeps the generic label',
      () async {
        final devices = _FakeDevicesApi()
          ..plugsResponse = const KasaPlugsResponse(
            plugs: [
              KasaPlug(
                id: 'plug-1',
                alias: 'Christmas lights',
                model: 'HS110',
                ip: '192.168.1.10',
                isOn: true,
              ),
            ],
          );
        final controller = HomeController(
          _FakeHomeApi(),
          _FakeAlarmApi()..alarms = [fullAlarm],
          _FakeServicesApi(),
          devices,
          hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          clock: () => mondayMorning,
        );

        await controller.load();

        expect(kasaLabels(controller), ['Christmas lights', 'Kasa plug']);

        controller.dispose();
      },
    );

    test('a failed plug-list fetch leaves the generic labels', () async {
      final devices = _FakeDevicesApi()
        ..getKasaPlugsError = Exception('lan unreachable');
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        _FakeServicesApi(),
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();

      expect(kasaLabels(controller), ['Kasa plug', 'Kasa plug']);

      controller.dispose();
    });

    test('stopping a named plug still dispatches its plug id', () async {
      final devices = _FakeDevicesApi()..plugsResponse = plugs;
      final services = _FakeServicesApi();
      final controller = HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = [fullAlarm],
        services,
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );

      await controller.load();

      final plugTarget = controller.alarmStopTargets.firstWhere(
        (target) => target.service == AlarmStopService.kasa,
      );
      expect(plugTarget.label, 'Christmas lights');

      await controller.stopAlarmService(plugTarget);

      expect(services.stoppedPlugIds, ['plug-1']);

      controller.dispose();
    });

    test('a fire window opening on a tick resolves the plug names', () {
      fakeAsync((async) {
        var now = DateTime(2025, 6, 9, 7, 30);
        final devices = _FakeDevicesApi()..plugsResponse = plugs;
        final controller = HomeController(
          _FakeHomeApi(),
          _FakeAlarmApi()..alarms = [fullAlarm],
          _FakeServicesApi(),
          devices,
          hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          clock: () => now,
        );
        controller.load();
        async.flushMicrotasks();

        // Nothing is firing yet, so no plug list has been fetched.
        expect(controller.isAlarmFiring, isFalse);
        expect(devices.getKasaPlugsCalls, 0);

        now = DateTime(2025, 6, 9, 8, 0);
        async.elapse(const Duration(seconds: 15));
        async.flushMicrotasks();

        expect(controller.isAlarmFiring, isTrue);
        expect(devices.getKasaPlugsCalls, 1);
        expect(kasaLabels(controller), ['Christmas lights', 'Tree lights']);

        controller.dispose();
      });
    });
  });

  group('HomeController device statuses', () {
    test('load fetches the Kasa and Chromecast statuses', () async {
      final controller = await _load(
        alarms: [],
        now: DateTime(2025, 6, 9, 8, 0),
      );

      expect(controller.kasaStatus?.connected, isTrue);
      expect(controller.chromecastResponse?.status.connected, isTrue);
      expect(controller.kasaError, isNull);
      expect(controller.chromecastError, isNull);
    });

    test(
      'failing Kasa and Chromecast status calls record their errors',
      () async {
        final services = _FakeServicesApi()
          ..getKasaError = 'kasa down'
          ..getChromecastError = 'cast down';
        final controller = HomeController(
          _FakeHomeApi(),
          _FakeAlarmApi(),
          services,
          _FakeDevicesApi(),
          hapticsController: HapticsController(FakeHapticsPreferencesStore()),
          clock: () => DateTime(2025, 6, 9, 8, 0),
        );

        await controller.load();

        expect(controller.kasaStatus, isNull);
        expect(controller.kasaError, isNotNull);
        expect(controller.chromecastResponse, isNull);
        expect(controller.chromecastError, isNotNull);
      },
    );
  });

  group('HomeController firing haptic', () {
    // 2025-06-09 is a Monday; an 07:45 alarm's 30-minute fire window
    // contains 08:00.
    final firingTime = DateTime(2025, 6, 9, 8, 0);

    test('fires once when the master is on and the alarm override is on', () {
      fakeAsync((async) {
        var fired = 0;
        final loaded = _hapticController(
          _alarm(time: '07:45'),
          firingTime,
          firingHaptic: () => fired++,
        );
        loaded.hapticsStore.alarms['alarm-1'] = const AlarmHaptics(
          enabled: true,
          startDelayMinutes: 0,
        );

        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(fired, 1);

        // Later ticks re-evaluate the window without re-firing.
        async.elapse(const Duration(seconds: 15));
        async.elapse(const Duration(seconds: 15));
        expect(fired, 1);

        loaded.controller.dispose();
      });
    });

    test('stays silent when the master switch is off', () {
      fakeAsync((async) {
        var fired = 0;
        final loaded = _hapticController(
          _alarm(time: '07:45'),
          firingTime,
          firingHaptic: () => fired++,
        );
        loaded.hapticsStore
          ..masterEnabled = false
          ..alarms['alarm-1'] = const AlarmHaptics(
            enabled: true,
            startDelayMinutes: 0,
          );
        loaded.haptics.load();
        async.flushMicrotasks();

        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(fired, 0);

        loaded.controller.dispose();
      });
    });

    test('stays silent when the alarm override is off', () {
      fakeAsync((async) {
        var fired = 0;
        final loaded = _hapticController(
          _alarm(time: '07:45'),
          firingTime,
          firingHaptic: () => fired++,
        );
        loaded.hapticsStore.alarms['alarm-1'] = const AlarmHaptics(
          enabled: false,
          startDelayMinutes: 0,
        );

        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(fired, 0);

        loaded.controller.dispose();
      });
    });

    test('waits the alarm start delay before firing', () {
      fakeAsync((async) {
        var fired = 0;
        final loaded = _hapticController(
          _alarm(time: '07:45'),
          firingTime,
          firingHaptic: () => fired++,
        );
        loaded.hapticsStore.alarms['alarm-1'] = const AlarmHaptics(
          enabled: true,
          startDelayMinutes: 5,
        );

        loaded.controller.load();
        async.flushMicrotasks();

        expect(loaded.controller.isAlarmFiring, isTrue);
        expect(fired, 0);

        async.elapse(const Duration(minutes: 4));
        expect(fired, 0);

        async.elapse(const Duration(minutes: 1));
        expect(fired, 1);

        loaded.controller.dispose();
      });
    });

    test('a dispose during the start delay cancels the haptic', () {
      fakeAsync((async) {
        var fired = 0;
        final loaded = _hapticController(
          _alarm(time: '07:45'),
          firingTime,
          firingHaptic: () => fired++,
        );
        loaded.hapticsStore.alarms['alarm-1'] = const AlarmHaptics(
          enabled: true,
          startDelayMinutes: 5,
        );

        loaded.controller.load();
        async.flushMicrotasks();

        loaded.controller.dispose();
        async.elapse(const Duration(minutes: 5));

        expect(fired, 0);
      });
    });
  });

  group('HomeController target names', () {
    // 2025-06-09 is a Monday; fullAlarm's 07:45 fire opens a window
    // that contains 08:00. fullAlarm targets Sonos group-1, Hue
    // light-1, Kasa plug-1/plug-2 and Chromecast cast-1.
    final mondayMorning = DateTime(2025, 6, 9, 8, 0);

    const sonosGroups = SonosGroupsResponse(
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
    );

    const hueLights = HueLightsResponse(
      lights: [
        HueLight(id: 'light-1', name: 'Hallway', isOn: false),
        HueLight(id: 'light-2', name: 'Landing', isOn: true),
      ],
    );

    const chromecastDevices = ChromecastDevicesResponse(
      devices: [
        ChromecastDevice(
          id: 'cast-1',
          name: 'Living room',
          ip: '192.168.1.60',
          port: 8009,
        ),
      ],
    );

    HomeController controllerWithDevices(
      _FakeDevicesApi devices, {
      List<Alarm> alarms = const [fullAlarm],
    }) {
      return HomeController(
        _FakeHomeApi(),
        _FakeAlarmApi()..alarms = alarms,
        _FakeServicesApi(),
        devices,
        hapticsController: HapticsController(FakeHapticsPreferencesStore()),
        clock: () => mondayMorning,
      );
    }

    test('resolves the firing alarm target names from the listings', () async {
      final devices = _FakeDevicesApi()
        ..sonosGroupsResponse = sonosGroups
        ..hueLightsResponse = hueLights
        ..chromecastDevicesResponse = chromecastDevices;

      final controller = controllerWithDevices(devices);
      await controller.load();

      expect(controller.sonosTargetName('group-1'), 'Kitchen + Patio');
      expect(controller.sonosTargetName('speaker-1'), 'Kitchen');
      expect(controller.hueLightName('light-1'), 'Hallway');
      expect(controller.chromecastDeviceName('cast-1'), 'Living room');

      expect(devices.getSonosGroupsCalls, 1);
      expect(devices.getHueLightsCalls, 1);
      expect(devices.getChromecastDevicesCalls, 1);

      controller.dispose();
    });

    test('resolves a speaker target by its member name', () async {
      final devices = _FakeDevicesApi()..sonosGroupsResponse = sonosGroups;
      final controller = controllerWithDevices(
        devices,
        alarms: [
          _alarm(
            time: '07:45',
            sonos: const SonosSettings(
              enabled: true,
              target: SonosTarget(type: 'speaker', id: 'speaker-2'),
              source: AudioSource(type: 'radio', name: 'BBC'),
              volume: 40,
              gradualVolume: false,
              volumeDuration: 10,
            ),
          ),
        ],
      );
      await controller.load();

      expect(controller.sonosTargetName('speaker-2'), 'Patio');

      controller.dispose();
    });

    test('a target missing from the listing stays unresolved', () async {
      final devices = _FakeDevicesApi()
        ..hueLightsResponse = hueLights
        ..chromecastDevicesResponse = chromecastDevices;

      final controller = controllerWithDevices(devices);
      await controller.load();

      expect(controller.sonosTargetName('group-1'), isNull);
      expect(controller.hueLightName('light-1'), 'Hallway');

      controller.dispose();
    });

    test(
      'a failed Sonos groups fetch leaves the target name unresolved',
      () async {
        final devices = _FakeDevicesApi()
          ..getSonosGroupsError = Exception('lan unreachable')
          ..hueLightsResponse = hueLights
          ..chromecastDevicesResponse = chromecastDevices;

        final controller = controllerWithDevices(devices);
        await controller.load();

        expect(controller.sonosTargetName('group-1'), isNull);
        // The other listings still resolve.
        expect(controller.hueLightName('light-1'), 'Hallway');
        expect(controller.chromecastDeviceName('cast-1'), 'Living room');

        controller.dispose();
      },
    );

    test(
      'a failed Hue lights fetch leaves the light names unresolved',
      () async {
        final devices = _FakeDevicesApi()
          ..sonosGroupsResponse = sonosGroups
          ..getHueLightsError = Exception('lan unreachable')
          ..chromecastDevicesResponse = chromecastDevices;

        final controller = controllerWithDevices(devices);
        await controller.load();

        expect(controller.hueLightName('light-1'), isNull);
        expect(controller.sonosTargetName('group-1'), 'Kitchen + Patio');

        controller.dispose();
      },
    );

    test(
      'a failed Chromecast devices fetch leaves the device name unresolved',
      () async {
        final devices = _FakeDevicesApi()
          ..sonosGroupsResponse = sonosGroups
          ..hueLightsResponse = hueLights
          ..getChromecastDevicesError = Exception('lan unreachable');

        final controller = controllerWithDevices(devices);
        await controller.load();

        expect(controller.chromecastDeviceName('cast-1'), isNull);
        expect(controller.sonosTargetName('group-1'), 'Kitchen + Patio');

        controller.dispose();
      },
    );

    test('a failed refresh keeps the previously resolved names', () {
      fakeAsync((async) {
        final devices = _FakeDevicesApi()
          ..sonosGroupsResponse = sonosGroups
          ..hueLightsResponse = hueLights
          ..chromecastDevicesResponse = chromecastDevices;

        final controller = controllerWithDevices(devices);
        controller.load();
        async.flushMicrotasks();

        expect(controller.sonosTargetName('group-1'), 'Kitchen + Patio');

        // A later firing transition whose listings all fail keeps the
        // names the first refresh resolved.
        devices
          ..getSonosGroupsError = Exception('lan unreachable')
          ..getHueLightsError = Exception('lan unreachable')
          ..getChromecastDevicesError = Exception('lan unreachable');

        controller.replaceAlarms(const []);
        async.flushMicrotasks();
        expect(controller.isAlarmFiring, isFalse);

        controller.replaceAlarms(const [fullAlarm]);
        async.flushMicrotasks();

        expect(controller.isAlarmFiring, isTrue);
        expect(controller.sonosTargetName('group-1'), 'Kitchen + Patio');
        expect(controller.hueLightName('light-1'), 'Hallway');
        expect(controller.chromecastDeviceName('cast-1'), 'Living room');

        controller.dispose();
      });
    });
  });
}
