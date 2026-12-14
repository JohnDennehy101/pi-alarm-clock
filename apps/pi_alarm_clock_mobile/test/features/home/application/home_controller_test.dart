import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';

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

  final controller = HomeController(_FakeHomeApi(), api, clock: () => now);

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

      final controller = HomeController(_FakeHomeApi(), api, clock: () => now);

      await controller.load();
      expect(controller.isAlarmFiring, isTrue);

      now = DateTime(2025, 6, 9, 8, 30);
      await controller.load();

      expect(controller.isAlarmFiring, isFalse);
      expect(controller.firingAlarm, isNull);
    });
  });
}
