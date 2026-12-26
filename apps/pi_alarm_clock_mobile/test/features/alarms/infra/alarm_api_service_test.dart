import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

/// Answers every call with a canned response and records the endpoint
/// it was called with, so the delete tests assert the request the
/// service dispatches and how it settles on the response.
class _RecordingApiClient extends ApiClient {
  _RecordingApiClient(this.response);

  final http.Response response;

  String? lastEndpoint;

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) async {
    lastEndpoint = endpoint;
    return response;
  }

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) =>
      throw UnimplementedError();

  @override
  Future<http.Response> post(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) => throw UnimplementedError();

  @override
  Future<http.Response> put(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) => throw UnimplementedError();
}

/// Answers calls with a canned response and records the endpoint and
/// request body, so the create/update/list tests assert how the
/// service carries the chromecast calendar reference.
class _BodyRecordingApiClient extends ApiClient {
  _BodyRecordingApiClient(this.response);

  final http.Response response;

  String? lastEndpoint;
  Map<String, dynamic>? lastBody;

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) async {
    lastEndpoint = endpoint;
    return response;
  }

  @override
  Future<http.Response> post(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    lastEndpoint = endpoint;
    lastBody = body;
    return response;
  }

  @override
  Future<http.Response> put(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    lastEndpoint = endpoint;
    lastBody = body;
    return response;
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) =>
      throw UnimplementedError();
}

/// The alarm JSON the service tests exchange with the server, with an
/// optional chromecast calendar reference.
Map<String, dynamic> alarmJson({String? calendarId}) => Alarm(
  id: 'alarm-1',
  name: 'Wake-up',
  time: '06:45',
  enabled: true,
  days: const ['monday'],
  sonos: SonosSettings(
    enabled: true,
    target: const SonosTarget(type: 'group', id: 'RINCON_1'),
    source: const AudioSource(type: 'radio'),
    volume: 40,
    gradualVolume: true,
    volumeDuration: 15,
  ),
  hue: const HueSettings(
    enabled: false,
    lightIds: [],
    startBrightness: 0,
    brightness: 0,
    gradualBrightness: false,
    brightnessDuration: 0,
  ),
  kasa: const KasaSettings(enabled: false, plugIds: []),
  chromecast: ChromecastSettings(
    enabled: true,
    deviceId: '18a7e2c0',
    displayOffsetMinutes: 0,
    displayDurationMinutes: 10,
    boardTimeline: '',
    boardIntro: '',
    calendarId: calendarId,
  ),
).toJson();

void main() {
  group('AlarmApiService.deleteAlarm', () {
    test('a 204 with no body succeeds without parsing a body', () async {
      // The server answers a successful delete with 204 and an empty
      // body; parsing it as JSON would throw on the empty input.
      final api = _RecordingApiClient(http.Response('', 204));
      final service = AlarmApiService(api);

      await service.deleteAlarm('alarm-1');

      expect(api.lastEndpoint, '/api/v1/alarms/alarm-1');
    });

    test('a non-2xx response throws with the server error', () async {
      final api = _RecordingApiClient(
        http.Response('{"error":"alarm not found"}', 404),
      );
      final service = AlarmApiService(api);

      expect(
        service.deleteAlarm('gone'),
        throwsA(
          isA<ServerErrorException>().having(
            (error) => error.serverError,
            'serverError',
            'alarm not found',
          ),
        ),
      );
    });
  });

  group('AlarmApiService.createAlarm', () {
    test(
      'carries the chromecast calendar reference in the save body',
      () async {
        final api = _BodyRecordingApiClient(
          http.Response(
            jsonEncode({'alarm': alarmJson(calendarId: 'calendar-1')}),
            201,
          ),
        );
        final service = AlarmApiService(api);

        final alarm = await service.createAlarm(
          Alarm.fromJson(alarmJson()).copyWith(
            chromecast: ChromecastSettings(
              enabled: true,
              deviceId: '18a7e2c0',
              displayOffsetMinutes: 0,
              displayDurationMinutes: 10,
              boardTimeline: '',
              boardIntro: '',
              calendarId: 'calendar-1',
            ),
          ),
        );

        expect(api.lastEndpoint, '/api/v1/alarms');
        expect(api.lastBody?['chromecast']?['calendarId'], 'calendar-1');
        expect(alarm.chromecast.calendarId, 'calendar-1');
      },
    );
  });

  group('AlarmApiService.updateAlarm', () {
    test(
      'carries the chromecast calendar reference in the save body',
      () async {
        final api = _BodyRecordingApiClient(
          http.Response(
            jsonEncode({'alarm': alarmJson(calendarId: 'calendar-1')}),
            200,
          ),
        );
        final service = AlarmApiService(api);

        final alarm = await service.updateAlarm(
          Alarm.fromJson(alarmJson()).copyWith(
            chromecast: ChromecastSettings(
              enabled: true,
              deviceId: '18a7e2c0',
              displayOffsetMinutes: 0,
              displayDurationMinutes: 10,
              boardTimeline: '',
              boardIntro: '',
              calendarId: 'calendar-1',
            ),
          ),
        );

        expect(api.lastEndpoint, '/api/v1/alarms/alarm-1');
        expect(api.lastBody?['chromecast']?['calendarId'], 'calendar-1');
        expect(alarm.chromecast.calendarId, 'calendar-1');
      },
    );
  });

  group('AlarmApiService.getAlarms', () {
    test('parses the stored chromecast calendar reference', () async {
      final api = _BodyRecordingApiClient(
        http.Response(
          jsonEncode({
            'alarms': [alarmJson(calendarId: 'calendar-1')],
          }),
          200,
        ),
      );
      final service = AlarmApiService(api);

      final alarms = await service.getAlarms();

      expect(api.lastEndpoint, '/api/v1/alarms');
      expect(alarms.single.chromecast.calendarId, 'calendar-1');
    });

    test('parses an alarm without the reference as none', () async {
      final api = _BodyRecordingApiClient(
        http.Response(
          jsonEncode({
            'alarms': [alarmJson()],
          }),
          200,
        ),
      );
      final service = AlarmApiService(api);

      final alarms = await service.getAlarms();

      expect(alarms.single.chromecast.calendarId, isNull);
    });
  });
}
