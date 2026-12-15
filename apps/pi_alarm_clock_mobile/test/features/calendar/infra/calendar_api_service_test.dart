import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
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

const _configJson = {
  'themes': {
    'classic': {
      'name': 'classic',
      'active': ['door1'],
      'background': 'snow',
    },
  },
  'grid': 'doors',
  'adventImages': 'media/images/advent_calendar',
  'entries': [
    {'date': '2025-12-24', 'image': 'door24.png', 'message': 'Merry Christmas'},
  ],
};

const _dayJson = {
  'date': '2025-12-24',
  'available': true,
  'title': '24th',
  'image': 'door24.png',
  'message': 'Merry Christmas',
  'pinned': true,
};

void main() {
  group('CalendarApiService config calls', () {
    test('getConfig calls GET /api/v1/calendar/config and parses it', () async {
      final api = _RecordingApiClient(body: _configJson);
      final service = CalendarApiService(api);

      final result = await service.getConfig();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/calendar/config', null),
      ]);
      expect(result.grid, 'doors');
      expect(result.adventImages, 'media/images/advent_calendar');
      expect(result.adventActive, isNull);
      expect(result.themes['classic']!.name, 'classic');
      expect(result.themes['classic']!.active, ['door1']);
      expect(result.themes['classic']!.background, 'snow');
      expect(result.entries.single.date, '2025-12-24');
      expect(result.entries.single.image, 'door24.png');
    });

    test('getConfig parses the optional adventActive list', () async {
      final api = _RecordingApiClient(
        body: {
          ..._configJson,
          'adventActive': ['door1', 'door2'],
        },
      );
      final service = CalendarApiService(api);

      final result = await service.getConfig();

      expect(result.adventActive, ['door1', 'door2']);
    });

    test(
      'updateImages PUTs the adventImages field and parses the config',
      () async {
        final updated = {..._configJson, 'adventImages': 'media/images/new'};
        final api = _RecordingApiClient(body: updated);
        final service = CalendarApiService(api);

        final result = await service.updateImages('media/images/new');

        expect(api.requests, [
          const _RecordedRequest('PUT', '/api/v1/calendar/config/images', {
            'adventImages': 'media/images/new',
          }),
        ]);
        expect(result.adventImages, 'media/images/new');
      },
    );
  });

  group('CalendarApiService day and entry calls', () {
    test('getDay without a date calls the bare day path', () async {
      final api = _RecordingApiClient(body: _dayJson);
      final service = CalendarApiService(api);

      final result = await service.getDay();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/calendar/day', null),
      ]);
      expect(result.date, '2025-12-24');
      expect(result.available, isTrue);
      expect(result.pinned, isTrue);
      expect(result.image, 'door24.png');
    });

    test('getDay with a date appends the date query parameter', () async {
      final api = _RecordingApiClient(body: _dayJson);
      final service = CalendarApiService(api);

      await service.getDay(date: '2025-12-24');

      expect(
        api.requests.single.endpoint,
        '/api/v1/calendar/day?date=2025-12-24',
      );
    });

    test('getDay parses omitted content fields as null', () async {
      final api = _RecordingApiClient(
        body: {'date': '2025-11-01', 'available': false, 'pinned': false},
      );
      final service = CalendarApiService(api);

      final result = await service.getDay();

      expect(result.available, isFalse);
      expect(result.title, isNull);
      expect(result.image, isNull);
      expect(result.message, isNull);
    });

    test('putEntry POSTs the image and message and parses the day', () async {
      final api = _RecordingApiClient(body: _dayJson);
      final service = CalendarApiService(api);

      final result = await service.putEntry(
        '2025-12-24',
        'door24.png',
        'Merry Christmas',
      );

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/calendar/entries/2025-12-24', {
          'image': 'door24.png',
          'message': 'Merry Christmas',
        }),
      ]);
      expect(result.pinned, isTrue);
    });

    test(
      'deleteEntry calls DELETE .../entries/{date} and parses nothing',
      () async {
        final api = _RecordingApiClient(body: '', statusCode: 204);
        final service = CalendarApiService(api);

        await service.deleteEntry('2025-12-24');

        expect(api.requests, [
          const _RecordedRequest(
            'DELETE',
            '/api/v1/calendar/entries/2025-12-24',
            null,
          ),
        ]);
      },
    );
  });

  group('CalendarApiService advent assignment calls', () {
    test(
      'listAdventAssignments without a season calls the bare path',
      () async {
        final api = _RecordingApiClient(
          body: {'2025-12-24': 'door24.png', '2025-12-25': 'door25.png'},
        );
        final service = CalendarApiService(api);

        final result = await service.listAdventAssignments();

        expect(api.requests, [
          const _RecordedRequest(
            'GET',
            '/api/v1/calendar/advent/assignments',
            null,
          ),
        ]);
        expect(result, {
          '2025-12-24': 'door24.png',
          '2025-12-25': 'door25.png',
        });
      },
    );

    test(
      'listAdventAssignments with a season appends it to the query',
      () async {
        final api = _RecordingApiClient(body: <String, String>{});
        final service = CalendarApiService(api);

        final result = await service.listAdventAssignments(season: '2026');

        expect(
          api.requests.single.endpoint,
          '/api/v1/calendar/advent/assignments?season=2026',
        );
        expect(result, isEmpty);
      },
    );

    test(
      'putAdventAssignment PUTs the image and parses the reassignment',
      () async {
        final api = _RecordingApiClient(
          body: {
            'date': '2025-12-24',
            'image': 'door99.png',
            'previous': 'door24.png',
          },
        );
        final service = CalendarApiService(api);

        final result = await service.putAdventAssignment(
          '2025-12-24',
          'door99.png',
        );

        expect(api.requests, [
          const _RecordedRequest(
            'PUT',
            '/api/v1/calendar/advent/assignments/2025-12-24',
            {'image': 'door99.png'},
          ),
        ]);
        expect(result.date, '2025-12-24');
        expect(result.image, 'door99.png');
        expect(result.previous, 'door24.png');
      },
    );

    test('putAdventAssignment parses an empty previous assignment', () async {
      final api = _RecordingApiClient(
        body: {'date': '2025-12-01', 'image': 'door1.png', 'previous': ''},
      );
      final service = CalendarApiService(api);

      final result = await service.putAdventAssignment(
        '2025-12-01',
        'door1.png',
      );

      expect(result.previous, '');
    });
  });

  group('CalendarApiService video calls', () {
    test('renderVideo without parameters POSTs the bare render path', () async {
      final api = _RecordingApiClient(
        body: {
          'panel': 'calendar.reveal',
          'url': 'https://server/videos/a.mp4',
        },
      );
      final service = CalendarApiService(api);

      final result = await service.renderVideo();

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/calendar/video/render',
          <String, dynamic>{},
          timeout: Duration(minutes: 10),
        ),
      ]);
      expect(result, isNotNull);
      expect(result!.panel, 'calendar.reveal');
      expect(result.url, 'https://server/videos/a.mp4');
    });

    test('renderVideo returns null on a 202 warming-up answer', () async {
      final api = _RecordingApiClient(
        body: {'error': 'video is warming up: encode in flight'},
        statusCode: 202,
      );
      final service = CalendarApiService(api);

      expect(await service.renderVideo(), isNull);
    });

    test('renderVideo appends the panel and date query parameters', () async {
      final api = _RecordingApiClient(
        body: {
          'panel': 'calendar.countdown',
          'url': 'https://server/videos/b.mp4',
        },
      );
      final service = CalendarApiService(api);

      await service.renderVideo(
        panel: 'calendar.countdown',
        date: '2025-12-24',
      );

      expect(
        api.requests.single.endpoint,
        '/api/v1/calendar/video/render?panel=calendar.countdown&date=2025-12-24',
      );
    });

    test(
      'getVideoStatus calls GET .../video/status and parses the state',
      () async {
        final api = _RecordingApiClient(
          body: {
            'panel': 'calendar.reveal',
            'date': '2025-12-24',
            'url': 'https://server/videos/a.mp4',
            'state': 'encoding',
          },
        );
        final service = CalendarApiService(api);

        final result = await service.getVideoStatus(date: '2025-12-24');

        expect(
          api.requests.single.endpoint,
          '/api/v1/calendar/video/status?date=2025-12-24',
        );
        expect(result.panel, 'calendar.reveal');
        expect(result.date, '2025-12-24');
        expect(result.state, 'encoding');
      },
    );
  });

  group('CalendarApiService error handling', () {
    test('a non-2xx response throws an HttpException carrying the server\'s '
        'error field', () async {
      final api = _RecordingApiClient(
        body: '{"error":"image is required"}',
        statusCode: 400,
      );
      final service = CalendarApiService(api);

      expect(
        service.putAdventAssignment('2025-12-24', ''),
        throwsA(
          isA<ServerErrorException>()
              .having(
                (error) => error.message.toString(),
                'message',
                contains('image is required'),
              )
              .having(
                (error) => error.serverError,
                'serverError',
                'image is required',
              ),
        ),
      );
    });

    test('a failed delete throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"invalid date"}',
        statusCode: 400,
      );
      final service = CalendarApiService(api);

      expect(service.deleteEntry('nope'), throwsA(isA<HttpException>()));
    });

    test('a non-object response body throws a FormatException', () async {
      final api = _RecordingApiClient(body: '[]');
      final service = CalendarApiService(api);

      expect(service.getConfig(), throwsA(isA<FormatException>()));
    });
  });
}
