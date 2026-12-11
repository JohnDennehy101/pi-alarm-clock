import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';

/// Fake [AlarmApi] that records what the editor sent so save-path tests
/// can assert on the exact payload the server would receive.
class _FakeAlarmApi implements AlarmApi {
  List<Alarm> alarms = [];

  Alarm? createdAlarm;
  Alarm? updatedAlarm;

  @override
  Future<List<Alarm>> getAlarms() => Future.value(alarms);

  @override
  Future<Alarm> createAlarm(Alarm alarm) async {
    createdAlarm = alarm;
    return alarm;
  }

  @override
  Future<Alarm> updateAlarm(Alarm alarm) async {
    updatedAlarm = alarm;
    return alarm;
  }

  @override
  Future<void> deleteAlarm(String id) => Future.value();
}

/// Alarm shaped like one created in another client, with Kasa and
/// Chromecast settings the app's editor should preserve untouched.
Alarm _remoteAlarm() {
  return Alarm(
    id: 'alarm-1',
    name: 'Remote alarm',
    time: '06:45',
    enabled: true,
    days: const ['monday', 'tuesday'],
    sonos: const SonosSettings(
      target: SonosTarget(type: 'group', id: 'group-1'),
      source: AudioSource(type: 'radio', uri: 'radio-uri', name: 'BBC'),
      volume: 40,
      gradualVolume: true,
      volumeDuration: 15,
    ),
    hue: const HueSettings(
      enabled: true,
      lightIds: ['light-1'],
      startBrightness: 10,
      brightness: 80,
      gradualBrightness: true,
      brightnessDuration: 20,
    ),
    kasa: const KasaSettings(enabled: true, plugIds: ['plug-1', 'plug-2']),
    chromecast: const ChromecastSettings(
      enabled: true,
      deviceId: 'cast-1',
      displayOffsetMinutes: 30,
      displayDurationMinutes: 10,
      boardTimeline: '6:00 sunrise',
      boardIntro: 'Good morning!',
    ),
  );
}

void main() {
  group('AlarmEditorController save path', () {
    test('creating an alarm sends all four settings groups', () async {
      final api = _FakeAlarmApi();
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller)
        ..setName('Morning')
        ..setTime(6, 45)
        ..toggleDay('monday')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'BBC')
        ..setHueEnabled(true)
        ..toggleHueLight('light-1', true)
        ..setKasaEnabled(true)
        ..toggleKasaPlug('plug-1', true)
        ..setChromecastEnabled(true)
        ..setChromecastDevice('cast-1')
        ..setChromecastDisplayOffsetMinutes(30)
        ..setChromecastDisplayDurationMinutes(10)
        ..setChromecastBoardTimeline('6:00 sunrise')
        ..setChromecastBoardIntro('Good morning!');

      final success = await controller.create(editor.buildAlarm());

      expect(success, isTrue);
      final sent = api.createdAlarm!.toJson();
      expect(sent['id'], isNotNull);
      expect(sent['sonos'], isA<Map>());
      expect(sent['hue'], isA<Map>());
      expect(sent['kasa'], {
        'enabled': true,
        'plugIds': ['plug-1'],
      });
      expect(sent['chromecast'], {
        'enabled': true,
        'deviceId': 'cast-1',
        'displayOffsetMinutes': 30,
        'displayDurationMinutes': 10,
        'boardTimeline': '6:00 sunrise',
        'boardIntro': 'Good morning!',
      });
    });

    test('editing an alarm sends all four settings groups', () async {
      final api = _FakeAlarmApi()..alarms = [_remoteAlarm()];
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller);

      await editor.load('alarm-1');
      editor
        ..setTime(7, 15)
        ..setChromecastBoardIntro('Morning!');

      final success = await controller.update(editor.buildAlarm());

      expect(success, isTrue);
      final sent = api.updatedAlarm!.toJson();
      expect(sent['id'], 'alarm-1');
      expect(sent['time'], '07:15');
      expect(sent['sonos'], isA<Map>());
      expect(sent['hue'], isA<Map>());
      expect(sent['kasa'], {
        'enabled': true,
        'plugIds': ['plug-1', 'plug-2'],
      });
      expect((sent['chromecast'] as Map)['boardIntro'], 'Morning!');
      expect((sent['chromecast'] as Map)['deviceId'], 'cast-1');
    });

    test('editing preserves Kasa and Chromecast groups untouched', () async {
      final api = _FakeAlarmApi()..alarms = [_remoteAlarm()];
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller);

      await editor.load('alarm-1');

      final original = _remoteAlarm();
      editor.setSonosVolume(25);

      final success = await controller.update(editor.buildAlarm());

      expect(success, isTrue);
      final sent = api.updatedAlarm!;
      expect(sent.sonos.volume, 25);
      expect(sent.kasa.toJson(), original.kasa.toJson());
      expect(sent.chromecast.toJson(), original.chromecast.toJson());
      expect(sent.hue.toJson(), original.hue.toJson());
    });

    test('saving an alarm with no changes leaves it unchanged', () async {
      final api = _FakeAlarmApi()..alarms = [_remoteAlarm()];
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller);

      await editor.load('alarm-1');

      final success = await controller.update(editor.buildAlarm());

      expect(success, isTrue);
      expect(api.updatedAlarm!.toJson(), _remoteAlarm().toJson());
    });
  });
}
