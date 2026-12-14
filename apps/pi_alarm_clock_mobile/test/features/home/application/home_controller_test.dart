import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';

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

  @override
  Future<List<Alarm>> getAlarms() => Future.value(alarms);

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

  Object? stopAudioError;
  Object? stopSonosGroupError;
  Object? turnHueOffError;
  Object? turnKasaPlugOffError;
  Object? stopChromecastError;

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

const _defaultSonos = SonosSettings(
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
  final api = _FakeAlarmApi()..alarms = alarms;

  final controller = HomeController(
    _FakeHomeApi(),
    api,
    _FakeServicesApi(),
    clock: () => now,
  );

  await controller.load();

  return controller;
}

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
      services.turnHueOffError = Exception('hue unreachable');

      await controller.stopFiringAlarm();

      expect(services.stopAudioCalls, 1);
      expect(services.stoppedGroupIds, ['group-1']);
      expect(services.stoppedPlugIds, ['plug-1', 'plug-2']);
      expect(services.stoppedChromecastDeviceIds, ['cast-1']);

      expect(controller.stopErrors, hasLength(1));
      expect(controller.stopErrors.single, contains('Hue'));
      expect(controller.stopErrors.single, contains('hue unreachable'));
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
        controller.stopErrors.join('\n'),
        allOf(contains('Kasa plug plug-1'), contains('plug offline')),
      );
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
}
