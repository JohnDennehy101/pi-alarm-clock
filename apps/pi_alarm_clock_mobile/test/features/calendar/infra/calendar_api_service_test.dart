import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/infra/calendar_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class _RecordedRequest {
  const _RecordedRequest(this.method, this.endpoint, this.body, {this.timeout});

  final String method;
  final String endpoint;
  final Object? body;
  final Duration? timeout;

  @override
  bool operator ==(Object other) {
    return other is _RecordedRequest &&
        other.method == method &&
        other.endpoint == endpoint &&
        other.timeout == timeout &&
        _bodiesEqual(other.body, body);
  }

  @override
  int get hashCode {
    // Hash a canonical encoding of the body so map bodies hash the
    // same regardless of key insertion order, matching operator ==.
    final currentBody = body;

    if (currentBody is Map) {
      final keys = currentBody.keys.cast<String>().toList()..sort();

      return Object.hash(
        method,
        endpoint,
        timeout,
        jsonEncode({for (final key in keys) key: currentBody[key]}),
      );
    }

    return Object.hash(method, endpoint, timeout, jsonEncode(currentBody));
  }

  static bool _bodiesEqual(Object? left, Object? right) {
    if (left is Map && right is Map) {
      if (left.length != right.length) return false;
      return left.entries.every(
        (entry) => jsonEncode(right[entry.key]) == jsonEncode(entry.value),
      );
    }

    if (left is List || right is List) {
      if (left is! List || right is! List) return false;
      if (left.length != right.length) return false;
      for (var i = 0; i < left.length; i++) {
        if (jsonEncode(right[i]) != jsonEncode(left[i])) return false;
      }
      return true;
    }

    return jsonEncode(left) == jsonEncode(right);
  }
}

/// Records every call the service makes and answers with a canned
/// response, so tests can assert each call's method, path, and body.
class _RecordingApiClient extends ApiClient {
  _RecordingApiClient({Object? body, int statusCode = 200})
    : response = http.Response(
        body is String ? body : jsonEncode(body ?? {}),
        statusCode,
      );

  final http.Response response;
  final requests = <_RecordedRequest>[];

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) async {
    requests.add(_RecordedRequest('GET', endpoint, null, timeout: timeout));
    return response;
  }

  @override
  Future<http.Response> post(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    requests.add(_RecordedRequest('POST', endpoint, body, timeout: timeout));
    return response;
  }

  @override
  Future<http.Response> put(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    requests.add(_RecordedRequest('PUT', endpoint, body, timeout: timeout));
    return response;
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) async {
    requests.add(_RecordedRequest('DELETE', endpoint, null, timeout: timeout));
    return response;
  }
}

const _adventJson = {
  'id': 'advent-1',
  'name': 'Advent',
  'type': 'advent',
  'startDate': '2025-12-01',
  'endDate': '2025-12-24',
  'alarms': [
    {'id': 'alarm-1', 'name': 'Morning'},
  ],
  'summary': {'poolItems': 24, 'entries': 2, 'assignments': 20},
};

const _summerJson = {
  'id': 'summer-1',
  'name': 'Summer',
  'type': 'standard',
  'startDate': '2026-06-01',
  'endDate': '2026-08-31',
  'alarms': <Object>[],
  'summary': {'poolItems': 0, 'entries': 0, 'assignments': 0},
};

const _draft = CalendarDraft(
  name: 'Summer',
  type: 'standard',
  startDate: '2026-06-01',
  endDate: '2026-08-31',
  pool: ['media-1', 'media-2'],
);

const _draftJson = {
  'name': 'Summer',
  'type': 'standard',
  'startDate': '2026-06-01',
  'endDate': '2026-08-31',
  'pool': ['media-1', 'media-2'],
};

const _dayJson = {
  'date': '2025-12-24',
  'available': true,
  'entry': {
    'date': '2025-12-24',
    'mediaId': 'media-24',
    'message': 'Merry Christmas',
  },
  'assignment': {'date': '2025-12-24', 'mediaId': 'media-7'},
};

const _assignmentsJson = {
  'assignments': [
    {'date': '2025-12-24', 'mediaId': 'media-24'},
    {'date': '2025-12-25', 'mediaId': 'media-25'},
  ],
};

const _proposalJson = {
  'assignments': [
    {'date': '2025-12-01', 'mediaId': 'media-3'},
    {'date': '2025-12-24', 'mediaId': 'media-17'},
  ],
};

void main() {
  group('CalendarApiService calendar list calls', () {
    test(
      'listCalendars calls GET /api/v1/calendars and parses the items',
      () async {
        final api = _RecordingApiClient(
          body: {
            'items': [_adventJson, _summerJson],
          },
        );
        final service = CalendarApiService(api);

        final result = await service.listCalendars();

        expect(api.requests, [
          const _RecordedRequest('GET', '/api/v1/calendars', null),
        ]);
        expect(result.first.id, 'advent-1');
        expect(result.first.name, 'Advent');
        expect(result.first.type, 'advent');
        expect(result.first.startDate, '2025-12-01');
        expect(result.first.endDate, '2025-12-24');
        expect(result.first.alarms.length, 1);
        expect(result.first.alarms.first.id, 'alarm-1');
        expect(result.first.alarms.first.name, 'Morning');
        expect(result.first.summary.poolItems, 24);
        expect(result.first.summary.entries, 2);
        expect(result.first.summary.assignments, 20);
        expect(result.last.type, 'standard');
        expect(result.last.alarms, isEmpty);
      },
    );

    test('an absent alarm association list parses as no alarms', () async {
      final api = _RecordingApiClient(
        body: {
          'items': [
            {
              'id': 'bare-1',
              'name': 'Bare',
              'type': 'standard',
              'startDate': '2026-01-01',
              'endDate': '2026-01-31',
            },
          ],
        },
      );
      final service = CalendarApiService(api);

      final result = await service.listCalendars();

      expect(result.single.alarms, isEmpty);
    });

    test('an active field in a response is ignored', () async {
      final api = _RecordingApiClient(
        body: {
          'items': [
            {..._summerJson, 'active': true},
          ],
        },
      );
      final service = CalendarApiService(api);

      final result = await service.listCalendars();

      expect(result.single.id, 'summer-1');
      expect(result.single.type, 'standard');
    });

    test('listCalendars parses a missing summary as empty content', () async {
      final api = _RecordingApiClient(
        body: {
          'items': [
            {
              'id': 'bare-1',
              'name': 'Bare',
              'type': 'standard',
              'startDate': '2026-01-01',
              'endDate': '2026-01-31',
              'active': false,
            },
          ],
        },
      );
      final service = CalendarApiService(api);

      final result = await service.listCalendars();

      expect(result.single.summary.poolItems, 0);
      expect(result.single.summary.entries, 0);
      expect(result.single.summary.assignments, 0);
    });

    test(
      'getCalendar GETs the addressed calendar and parses its pool',
      () async {
        final api = _RecordingApiClient(
          body: {
            ..._summerJson,
            'pool': ['media-2', 'media-1'],
          },
        );
        final service = CalendarApiService(api);

        final result = await service.getCalendar('summer-1');

        expect(api.requests, [
          const _RecordedRequest('GET', '/api/v1/calendars/summer-1', null),
        ]);
        expect(result.id, 'summer-1');
        expect(result.name, 'Summer');
        expect(result.type, 'standard');
        expect(result.pool, ['media-2', 'media-1']);
      },
    );

    test('a listing calendar parses its missing pool as empty', () async {
      final api = _RecordingApiClient(body: _summerJson);
      final service = CalendarApiService(api);

      final result = await service.getCalendar('summer-1');

      expect(result.pool, isEmpty);
    });

    test(
      'createCalendar POSTs the composed payload and parses the calendar',
      () async {
        final api = _RecordingApiClient(body: _summerJson, statusCode: 201);
        final service = CalendarApiService(api);

        final result = await service.createCalendar(_draft);

        expect(api.requests, [
          const _RecordedRequest('POST', '/api/v1/calendars', _draftJson),
        ]);
        expect(result.id, 'summer-1');
        expect(result.name, 'Summer');
        expect(result.type, 'standard');
      },
    );

    test('a draft without a type omits the field from the payload', () async {
      final api = _RecordingApiClient(body: _summerJson, statusCode: 201);
      final service = CalendarApiService(api);

      await service.createCalendar(
        const CalendarDraft(
          name: 'Summer',
          startDate: '2026-06-01',
          endDate: '2026-08-31',
          pool: ['media-1'],
        ),
      );

      expect(api.requests.single.body, {
        'name': 'Summer',
        'startDate': '2026-06-01',
        'endDate': '2026-08-31',
        'pool': ['media-1'],
      });
    });

    test('updateCalendar PUTs the payload to the addressed calendar', () async {
      final api = _RecordingApiClient(body: _summerJson);
      final service = CalendarApiService(api);

      final result = await service.updateCalendar('summer-1', _draft);

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/calendars/summer-1', _draftJson),
      ]);
      expect(result.id, 'summer-1');
    });

    test(
      'deleteCalendar calls DELETE /api/v1/calendars/{id} and parses nothing',
      () async {
        final api = _RecordingApiClient(body: '', statusCode: 204);
        final service = CalendarApiService(api);

        await service.deleteCalendar('summer-1');

        expect(api.requests, [
          const _RecordedRequest('DELETE', '/api/v1/calendars/summer-1', null),
        ]);
      },
    );
  });

  group('CalendarApiService day and entry calls', () {
    test(
      'getDay appends the date query and parses entry and assignment',
      () async {
        final api = _RecordingApiClient(body: _dayJson);
        final service = CalendarApiService(api);

        final result = await service.getDay('advent-1', date: '2025-12-24');

        expect(api.requests, [
          const _RecordedRequest(
            'GET',
            '/api/v1/calendars/advent-1/day?date=2025-12-24',
            null,
          ),
        ]);
        expect(result.date, '2025-12-24');
        expect(result.available, isTrue);
        expect(result.entry, isNotNull);
        expect(result.entry!.date, '2025-12-24');
        expect(result.entry!.mediaId, 'media-24');
        expect(result.entry!.message, 'Merry Christmas');
        expect(result.assignment, isNotNull);
        expect(result.assignment!.date, '2025-12-24');
        expect(result.assignment!.mediaId, 'media-7');
      },
    );

    test('getDay parses an out-of-range date as no content', () async {
      final api = _RecordingApiClient(
        body: {'date': '2026-07-04', 'available': false},
      );
      final service = CalendarApiService(api);

      final result = await service.getDay('advent-1', date: '2026-07-04');

      expect(result.available, isFalse);
      expect(result.entry, isNull);
      expect(result.assignment, isNull);
    });

    test(
      'putEntry POSTs the mediaId and message and parses the entry',
      () async {
        final api = _RecordingApiClient(
          body: {
            'date': '2025-12-24',
            'mediaId': 'media-24',
            'message': 'Merry Christmas',
          },
        );
        final service = CalendarApiService(api);

        final result = await service.putEntry(
          'advent-1',
          '2025-12-24',
          message: 'Merry Christmas',
          mediaId: 'media-24',
        );

        expect(api.requests, [
          const _RecordedRequest(
            'POST',
            '/api/v1/calendars/advent-1/entries/2025-12-24',
            {'mediaId': 'media-24', 'message': 'Merry Christmas'},
          ),
        ]);
        expect(result.date, '2025-12-24');
        expect(result.mediaId, 'media-24');
        expect(result.message, 'Merry Christmas');
      },
    );

    test(
      'putEntry sends an empty mediaId when the entry is message-only',
      () async {
        final api = _RecordingApiClient(
          body: {'date': '2025-12-24', 'message': 'No image'},
        );
        final service = CalendarApiService(api);

        final result = await service.putEntry(
          'advent-1',
          '2025-12-24',
          message: 'No image',
        );

        expect(api.requests, [
          const _RecordedRequest(
            'POST',
            '/api/v1/calendars/advent-1/entries/2025-12-24',
            {'mediaId': '', 'message': 'No image'},
          ),
        ]);
        expect(result.mediaId, isNull);
      },
    );

    test(
      'deleteEntry calls DELETE .../entries/{date} and parses nothing',
      () async {
        final api = _RecordingApiClient(body: '', statusCode: 204);
        final service = CalendarApiService(api);

        await service.deleteEntry('advent-1', '2025-12-24');

        expect(api.requests, [
          const _RecordedRequest(
            'DELETE',
            '/api/v1/calendars/advent-1/entries/2025-12-24',
            null,
          ),
        ]);
      },
    );
  });

  group('CalendarApiService assignment calls', () {
    test(
      'listAssignments calls GET .../assignments and parses the ledger',
      () async {
        final api = _RecordingApiClient(body: _assignmentsJson);
        final service = CalendarApiService(api);

        final result = await service.listAssignments('advent-1');

        expect(api.requests, [
          const _RecordedRequest(
            'GET',
            '/api/v1/calendars/advent-1/assignments',
            null,
          ),
        ]);
        expect(result.length, 2);
        expect(result.first.date, '2025-12-24');
        expect(result.first.mediaId, 'media-24');
        expect(result.last.date, '2025-12-25');
        expect(result.last.mediaId, 'media-25');
      },
    );

    test(
      'putAssignments PUTs the whole set and parses the resulting ledger',
      () async {
        final api = _RecordingApiClient(body: _assignmentsJson);
        final service = CalendarApiService(api);

        final result = await service.putAssignments('advent-1', {
          '2025-12-24': 'media-24',
          '2025-12-25': 'media-25',
        });

        expect(api.requests, [
          const _RecordedRequest(
            'PUT',
            '/api/v1/calendars/advent-1/assignments',
            {
              'assignments': {
                '2025-12-24': 'media-24',
                '2025-12-25': 'media-25',
              },
            },
          ),
        ]);
        expect(result.length, 2);
      },
    );

    test('an empty ledger parses as an empty list', () async {
      final api = _RecordingApiClient(body: {'assignments': <Object>[]});
      final service = CalendarApiService(api);

      expect(await service.listAssignments('advent-1'), isEmpty);
    });

    test('proposeRandomAssignments POSTs .../assignments/random and parses '
        'the proposal', () async {
      final api = _RecordingApiClient(body: _proposalJson);
      final service = CalendarApiService(api);

      final result = await service.proposeRandomAssignments('advent-1');

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/calendars/advent-1/assignments/random',
          <String, dynamic>{},
        ),
      ]);
      expect(result.length, 2);
      expect(result.first.date, '2025-12-01');
      expect(result.first.mediaId, 'media-3');
      expect(result.last.date, '2025-12-24');
      expect(result.last.mediaId, 'media-17');
    });

    test('a proposal without covered dates parses as an empty list', () async {
      final api = _RecordingApiClient(body: {'assignments': <Object>[]});
      final service = CalendarApiService(api);

      expect(await service.proposeRandomAssignments('advent-1'), isEmpty);
    });
  });

  group('CalendarApiService video calls', () {
    test('renderVideo POSTs the addressed calendar\'s render path and parses '
        'the immediate status', () async {
      final api = _RecordingApiClient(
        statusCode: 202,
        body: {
          'panel': 'calendar.reveal',
          'date': '2025-12-24',
          'url': 'https://server/videos/a.mp4',
          'state': 'encoding',
        },
      );
      final service = CalendarApiService(api);

      final result = await service.renderVideo('advent-1');

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/calendars/advent-1/video/render',
          <String, dynamic>{},
        ),
      ]);
      expect(result.panel, 'calendar.reveal');
      expect(result.date, '2025-12-24');
      expect(result.url, 'https://server/videos/a.mp4');
      expect(result.state, 'encoding');
    });

    test('renderVideo appends the panel and date query parameters', () async {
      final api = _RecordingApiClient(
        statusCode: 202,
        body: {
          'panel': 'calendar.countdown',
          'date': '2025-12-24',
          'url': 'https://server/videos/b.mp4',
          'state': 'encoding',
        },
      );
      final service = CalendarApiService(api);

      await service.renderVideo(
        'advent-1',
        panel: 'calendar.countdown',
        date: '2025-12-24',
      );

      expect(
        api.requests.single.endpoint,
        '/api/v1/calendars/advent-1/video/render'
        '?panel=calendar.countdown&date=2025-12-24',
      );
    });

    test('getVideoStatus calls GET the addressed calendar\'s video/status '
        'and parses the state', () async {
      final api = _RecordingApiClient(
        body: {
          'panel': 'calendar.reveal',
          'date': '2025-12-24',
          'url': 'https://server/videos/a.mp4',
          'state': 'encoding',
        },
      );
      final service = CalendarApiService(api);

      final result = await service.getVideoStatus(
        'advent-1',
        date: '2025-12-24',
      );

      expect(
        api.requests.single.endpoint,
        '/api/v1/calendars/advent-1/video/status?date=2025-12-24',
      );
      expect(result.panel, 'calendar.reveal');
      expect(result.date, '2025-12-24');
      expect(result.state, 'encoding');
    });

    test('getVideoStatus parses every clip state', () async {
      for (final state in const [
        'missing',
        'encoding',
        'ready',
        'failed',
        'unavailable',
      ]) {
        final api = _RecordingApiClient(
          body: {
            'panel': 'calendar.reveal',
            'date': '2025-12-24',
            'url': 'https://server/videos/a.mp4',
            'state': state,
          },
        );
        final service = CalendarApiService(api);

        final result = await service.getVideoStatus('advent-1');

        expect(result.state, state);
      }
    });

    test('castVideo POSTs the addressed calendar\'s cast path carrying the '
        'panel and date over the dedicated connect timeout', () async {
      final api = _RecordingApiClient(
        body: {
          'message': 'Clip cast to Chromecast',
          'deviceId': 'group:chromecast',
          'url': 'https://server/videos/a.mp4',
        },
      );
      final service = CalendarApiService(api);

      await service.castVideo(
        'advent-1',
        panel: 'calendar.countdown',
        date: '2025-12-24',
      );

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/calendars/advent-1/video/cast'
              '?panel=calendar.countdown&date=2025-12-24',
          <String, dynamic>{},
          // The connect-and-load outlasts the client's default
          // request timeout, so the cast carries its own.
          timeout: Duration(seconds: 60),
        ),
      ]);
    });

    test(
      'a cast refusal throws carrying the server\'s not-ready explanation',
      () async {
        const refusal = 'the clip is encoding; only a ready clip can be cast';
        final api = _RecordingApiClient(
          body: '{"error":"$refusal"}',
          statusCode: 409,
        );
        final service = CalendarApiService(api);

        expect(
          service.castVideo('advent-1'),
          throwsA(
            isA<ServerErrorException>()
                .having(
                  (error) => error.message.toString(),
                  'message',
                  contains(refusal),
                )
                .having((error) => error.serverError, 'serverError', refusal),
          ),
        );
      },
    );
  });

  group('CalendarApiService error handling', () {
    test(
      'a refused delete throws carrying the server\'s 409 explanation',
      () async {
        const refusal =
            'the calendar cannot be deleted while alarms reference it: '
            'Morning';
        final api = _RecordingApiClient(
          body: '{"error":"$refusal"}',
          statusCode: 409,
        );
        final service = CalendarApiService(api);

        expect(
          service.deleteCalendar('advent-1'),
          throwsA(
            isA<ServerErrorException>()
                .having(
                  (error) => error.message.toString(),
                  'message',
                  contains(refusal),
                )
                .having((error) => error.serverError, 'serverError', refusal),
          ),
        );
      },
    );

    test('a failed entry delete throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"no entry pinned for that date"}',
        statusCode: 404,
      );
      final service = CalendarApiService(api);

      expect(
        service.deleteEntry('advent-1', '2026-01-01'),
        throwsA(isA<HttpException>()),
      );
    });

    test('a proposal for an unknown calendar throws carrying the server\'s '
        '404 explanation', () async {
      final api = _RecordingApiClient(
        body: '{"error":"calendar not found"}',
        statusCode: 404,
      );
      final service = CalendarApiService(api);

      expect(
        service.proposeRandomAssignments('does-not-exist'),
        throwsA(
          isA<ServerErrorException>()
              .having(
                (error) => error.message.toString(),
                'message',
                contains('calendar not found'),
              )
              .having(
                (error) => error.serverError,
                'serverError',
                'calendar not found',
              ),
        ),
      );
    });

    test('a non-object response body throws a FormatException', () async {
      final api = _RecordingApiClient(body: '[]');
      final service = CalendarApiService(api);

      expect(service.listCalendars(), throwsA(isA<FormatException>()));
    });
  });
}
