import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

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
      enabled: true,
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

    test('the board timeline selection is mutually exclusive', () {
      final api = _FakeAlarmApi();
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller)
        ..setName('Morning')
        ..toggleDay('monday')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'BBC')
        ..setChromecastEnabled(true)
        ..setChromecastBoardTimeline('board.weather,board.bus');

      // A preset selection drops the custom order...
      editor.setChromecastBoardTimelinePreset('Sunrise');
      var chromecast = editor.buildAlarm().chromecast;
      expect(chromecast.boardTimelinePreset, 'Sunrise');
      expect(chromecast.boardTimeline, '');

      // ...and a custom order drops the reference.
      editor.setChromecastBoardTimeline('board.weather');
      chromecast = editor.buildAlarm().chromecast;
      expect(chromecast.boardTimeline, 'board.weather');
      expect(chromecast.boardTimelinePreset, isNull);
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

    test('an alarm saves with Sonos disabled and round-trips', () async {
      final api = _FakeAlarmApi();
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller)
        ..setName('Quiet morning')
        ..setTime(6, 45)
        ..toggleDay('monday')
        ..setSonosEnabled(false);

      // Disabled Sonos removes the group and station requirement.
      expect(editor.validate(), isNull);

      final success = await controller.create(editor.buildAlarm());
      expect(success, isTrue);

      final sent = api.createdAlarm!.toJson();
      expect(sent['sonos'], {
        'enabled': false,
        'target': {'type': '', 'id': ''},
        'source': {'type': ''},
        'volume': 15,
        'gradualVolume': false,
        'volumeDuration': 2,
      });

      // The saved alarm reopens with Sonos still disabled, and a
      // round-trip update keeps it disabled with an empty target.
      api.alarms = [api.createdAlarm!];
      final reopened = AlarmEditorController(controller);
      await reopened.load(api.createdAlarm!.id);

      expect(reopened.sonosEnabled, isFalse);
      expect(reopened.validate(), isNull);

      final updated = await controller.update(reopened.buildAlarm());
      expect(updated, isTrue);
      expect(api.updatedAlarm!.sonos.enabled, isFalse);
      expect(api.updatedAlarm!.sonos.target.id, '');
      expect(api.updatedAlarm!.sonos.source.uri, isNull);
    });

    test('the one-off save payload carries the RFC3339 date', () async {
      final api = _FakeAlarmApi();
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller)
        ..setName('One-off')
        ..setTime(6, 45)
        ..setOneOff(true)
        ..setDate(DateTime(2026, 3, 1))
        ..setSonosEnabled(false);

      expect(editor.validate(), isNull);

      final success = await controller.create(editor.buildAlarm());
      expect(success, isTrue);

      expect(api.createdAlarm!.toJson()['date'], '2026-03-01T00:00:00Z');
    });

    test('an enabled Sonos still requires a group and station', () {
      final api = _FakeAlarmApi();
      final controller = AlarmController(AlarmRepository(api: api));
      final editor = AlarmEditorController(controller)
        ..setName('Morning')
        ..setTime(6, 45)
        ..toggleDay('monday');

      expect(editor.validate(), 'Select a Sonos group and radio station.');

      editor.setSonosEnabled(false);
      expect(editor.validate(), isNull);

      editor.setSonosEnabled(true);
      expect(editor.validate(), 'Select a Sonos group and radio station.');
    });
  });

  group('AlarmEditorController haptics', () {
    test('a new alarm starts from the haptics defaults', () {
      final editor = AlarmEditorController(
        AlarmController(AlarmRepository(api: _FakeAlarmApi())),
      );

      expect(editor.haptics, AlarmHaptics.defaults);
    });

    test('setHapticsEnabled flips the override and keeps the delay', () {
      final editor = AlarmEditorController(
        AlarmController(AlarmRepository(api: _FakeAlarmApi())),
      )..setHapticsStartDelayMinutes(5);

      editor.setHapticsEnabled(true);

      expect(
        editor.haptics,
        const AlarmHaptics(enabled: true, startDelayMinutes: 5),
      );
    });

    test(
      'setHapticsStartDelayMinutes sets the delay and keeps the override',
      () {
        final editor = AlarmEditorController(
          AlarmController(AlarmRepository(api: _FakeAlarmApi())),
        )..setHapticsEnabled(true);

        editor.setHapticsStartDelayMinutes(10);

        expect(
          editor.haptics,
          const AlarmHaptics(enabled: true, startDelayMinutes: 10),
        );
      },
    );

    test('setHaptics replaces the whole value', () {
      final editor = AlarmEditorController(
        AlarmController(AlarmRepository(api: _FakeAlarmApi())),
      );

      editor.setHaptics(
        const AlarmHaptics(enabled: true, startDelayMinutes: 15),
      );

      expect(
        editor.haptics,
        const AlarmHaptics(enabled: true, startDelayMinutes: 15),
      );
    });
  });
}
