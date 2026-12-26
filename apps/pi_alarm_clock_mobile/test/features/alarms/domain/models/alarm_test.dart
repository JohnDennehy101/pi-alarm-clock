import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';

/// Alarm JSON shaped exactly like `GET /api/v1/alarms` on the server
/// (see server/internal/alarm): settings groups in struct-field order,
/// weekly alarm with no `date`, Kasa and Chromecast configured. Note the
/// server's `startVolume`/`startOffsetMinutes` fields on Sonos and Hue,
/// which the Dart model does not yet carry — tracked separately.
const capturedAlarmJson = {
  'id': 'b1a4c2f0-9e3d-4a6b-8c5f-1d2e3f4a5b6c',
  'name': 'Weekday wake-up',
  'time': '06:45',
  'enabled': true,
  'days': ['monday', 'tuesday', 'wednesday', 'thursday', 'friday'],
  'sonos': {
    'target': {'type': 'group', 'id': 'RINCON_18A7E2000000014:14'},
    'source': {
      'type': 'radio',
      'uri': 'x-sonosapi-radio:0',
      'name': 'BBC Radio 4',
    },
    'volume': 40,
    'startVolume': 5,
    'gradualVolume': true,
    'volumeDuration': 15,
    'startOffsetMinutes': 10,
  },
  'hue': {
    'enabled': true,
    'lightIds': ['light-1', 'light-2'],
    'startOffsetMinutes': 20,
    'startBrightness': 10,
    'brightness': 80,
    'gradualBrightness': true,
    'brightnessDuration': 20,
    'colourTemperature': 370,
  },
  'kasa': {
    'enabled': true,
    'plugIds': ['plug-1', 'plug-2'],
  },
  'chromecast': {
    'enabled': true,
    'deviceId': '18a7e2c0',
    'displayOffsetMinutes': 30,
    'displayDurationMinutes': 10,
    'boardTimeline': '6:00 sunrise\n7:00 breakfast',
    'boardIntro': 'Good morning!',
  },
  'createdAt': '2026-01-15T08:00:00Z',
  'updatedAt': '2026-02-01T19:30:00Z',
};

void main() {
  group('Alarm.fromJson', () {
    test('defaults an absent Sonos enabled flag to enabled', () {
      // capturedAlarmJson predates the enabled flag; an absent flag
      // must decode as enabled, matching the server.
      final alarm = Alarm.fromJson(capturedAlarmJson);

      expect(alarm.sonos.enabled, isTrue);
    });

    test('decodes a Sonos group disabled on the server', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'sonos': {
          'enabled': false,
          'target': {'type': '', 'id': ''},
          'source': {'type': ''},
          'volume': 40,
          'gradualVolume': false,
          'volumeDuration': 0,
        },
      });

      expect(alarm.sonos.enabled, isFalse);
      expect(alarm.sonos.target.id, '');
      expect(alarm.sonos.source.uri, isNull);
    });

    test('decodes every settings group the server sends', () {
      final alarm = Alarm.fromJson(capturedAlarmJson);

      expect(alarm.kasa.enabled, isTrue);
      expect(alarm.kasa.plugIds, ['plug-1', 'plug-2']);

      expect(alarm.chromecast.enabled, isTrue);
      expect(alarm.chromecast.deviceId, '18a7e2c0');
      expect(alarm.chromecast.displayOffsetMinutes, 30);
      expect(alarm.chromecast.displayDurationMinutes, 10);
      expect(alarm.chromecast.boardTimeline, '6:00 sunrise\n7:00 breakfast');
      expect(alarm.chromecast.boardIntro, 'Good morning!');
      expect(alarm.chromecast.boardTimelinePreset, isNull);
      expect(alarm.chromecast.boardIntroDuration, isNull);
    });

    test('decodes a stored board intro duration', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'boardIntro': 'Sunrise',
          'boardIntroDuration': 45,
        },
      });

      expect(alarm.chromecast.boardIntroDuration, 45);
    });

    test('decodes a stored chromecast calendar reference', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'calendarId': 'calendar-1',
        },
      });

      expect(alarm.chromecast.calendarId, 'calendar-1');
    });

    test('decodes a stored board timeline preset reference', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'boardTimelinePreset': 'Morning',
        },
      });

      expect(alarm.chromecast.boardTimelinePreset, 'Morning');
      expect(alarm.chromecast.boardTimeline, '');
    });

    test('re-encodes a captured payload without losing or renaming '
        'Kasa/Chromecast fields', () {
      final reEncoded = Alarm.fromJson(capturedAlarmJson).toJson();

      expect(reEncoded['kasa'], capturedAlarmJson['kasa']);
      expect(reEncoded['chromecast'], capturedAlarmJson['chromecast']);

      // Field names survive: the settings groups carry exactly the keys
      // the server schema uses, nothing renamed or dropped.
      expect((reEncoded['kasa'] as Map).keys.toSet(), {'enabled', 'plugIds'});
      expect((reEncoded['chromecast'] as Map).keys.toSet(), {
        'enabled',
        'deviceId',
        'displayOffsetMinutes',
        'displayDurationMinutes',
        'boardTimeline',
        'boardIntro',
      });
    });

    test('defaults omitted omitempty fields to empty values', () {
      // The server omits empty plugIds/deviceId/board text (omitempty),
      // so a disabled-service alarm arrives without those keys.
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'kasa': {'enabled': false},
        'chromecast': {
          'enabled': false,
          'displayOffsetMinutes': 0,
          'displayDurationMinutes': 0,
        },
      });

      expect(alarm.kasa.plugIds, isEmpty);
      expect(alarm.chromecast.deviceId, '');
      expect(alarm.chromecast.boardTimeline, '');
      expect(alarm.chromecast.boardIntro, '');
      expect(alarm.chromecast.boardTimelinePreset, isNull);
      expect(alarm.chromecast.calendarId, isNull);
      expect(alarm.chromecast.boardIntroDuration, isNull);
    });
  });

  group('Alarm.toJson', () {
    test('round trips a server alarm with Kasa/Chromecast settings '
        'byte-for-byte on the settings groups', () {
      final reEncoded = Alarm.fromJson(capturedAlarmJson).toJson();

      // Compare each group as encoded JSON: same keys, same values, same
      // order — nothing the server sent is lost on save.
      for (final group in ['kasa', 'chromecast']) {
        expect(
          jsonEncode(reEncoded[group]),
          jsonEncode(capturedAlarmJson[group]),
          reason: 'settings group $group must round trip unchanged',
        );
      }
    });

    test('encodes a one-off alarm date as RFC3339 UTC', () {
      // The server's date field is a time.Time, which rejects a bare
      // YYYY-MM-DD; the save must carry a full RFC3339 timestamp.
      final alarm = Alarm.fromJson(capturedAlarmJson)
          .copyWith(date: DateTime.utc(2026, 3, 1));

      expect(alarm.toJson()['date'], '2026-03-01T00:00:00Z');
    });

    test('round trips a one-off alarm with its date intact', () {
      final alarm = Alarm.fromJson(capturedAlarmJson)
          .copyWith(date: DateTime.utc(2026, 3, 1));

      final reopened = Alarm.fromJson(alarm.toJson());
      expect(reopened.date, DateTime.utc(2026, 3, 1));
      expect(reopened.toJson()['date'], '2026-03-01T00:00:00Z');
    });

    test('always emits the sonos enabled flag', () {
      // The server reads an absent flag as enabled, so a save must
      // never drop the flag the app holds.
      final alarm = Alarm.fromJson(capturedAlarmJson);
      expect((alarm.toJson()['sonos'] as Map)['enabled'], isTrue);
    });

    test('always emits the kasa and chromecast groups', () {
      // A save must never omit a settings group: the server decodes an
      // absent group to zero values, which would wipe saved settings.
      final alarm = Alarm.fromJson(capturedAlarmJson).copyWith(enabled: false);
      final json = alarm.toJson();

      expect(json.containsKey('kasa'), isTrue);
      expect(json.containsKey('chromecast'), isTrue);
    });

    test('preserves a preset reference through a save that does not '
        'touch it', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'boardTimelinePreset': 'Morning',
        },
      });

      final reopened = Alarm.fromJson(alarm.toJson());

      expect(reopened.chromecast.boardTimelinePreset, 'Morning');
    });

    test('omits the preset reference key when no preset is set', () {
      // The server omits the empty reference (omitempty), so a save
      // without one must not add the key.
      final alarm = Alarm.fromJson(capturedAlarmJson);
      final chromecast = alarm.toJson()['chromecast'] as Map;

      expect(chromecast.containsKey('boardTimelinePreset'), isFalse);
    });

    test('preserves the calendar reference through a save that does '
        'not touch it', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'calendarId': 'calendar-1',
        },
      });

      final reopened = Alarm.fromJson(alarm.toJson());

      expect(reopened.chromecast.calendarId, 'calendar-1');
    });

    test('omits the calendar reference key when no calendar is set', () {
      // The server omits the empty reference (omitempty), so a save
      // without one must not add the key.
      final alarm = Alarm.fromJson(capturedAlarmJson);
      final chromecast = alarm.toJson()['chromecast'] as Map;

      expect(chromecast.containsKey('calendarId'), isFalse);
    });

    test('preserves the intro duration through a save that does not '
        'touch it', () {
      final alarm = Alarm.fromJson({
        ...capturedAlarmJson,
        'chromecast': {
          'enabled': true,
          'deviceId': '18a7e2c0',
          'displayOffsetMinutes': 30,
          'displayDurationMinutes': 10,
          'boardIntro': 'Sunrise',
          'boardIntroDuration': 45,
        },
      });

      final reopened = Alarm.fromJson(alarm.toJson());

      expect(reopened.chromecast.boardIntroDuration, 45);
    });

    test('omits the intro duration key when it is unset', () {
      // The server omits the unset override (omitempty), so a save
      // without one must not add the key.
      final alarm = Alarm.fromJson(capturedAlarmJson);
      final chromecast = alarm.toJson()['chromecast'] as Map;

      expect(chromecast.containsKey('boardIntroDuration'), isFalse);
    });
  });

  group('Alarm.copyWith', () {
    test('preserves Kasa and Chromecast settings when other fields change', () {
      final alarm = Alarm.fromJson(capturedAlarmJson);

      final edited = alarm.copyWith(
        enabled: false,
        time: '07:00',
        hue: const HueSettings(
          enabled: false,
          lightIds: [],
          startBrightness: 0,
          brightness: 0,
          gradualBrightness: false,
          brightnessDuration: 0,
        ),
      );

      expect(edited.enabled, isFalse);
      expect(edited.time, '07:00');
      expect(edited.kasa, alarm.kasa);
      expect(edited.chromecast, alarm.chromecast);
    });
  });
}
