import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/board/infra/board_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';

class _RecordedRequest {
  const _RecordedRequest(this.method, this.endpoint, this.body);

  final String method;
  final String endpoint;
  final Object? body;

  @override
  bool operator ==(Object other) {
    return other is _RecordedRequest &&
        other.method == method &&
        other.endpoint == endpoint &&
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
        jsonEncode({for (final key in keys) key: currentBody[key]}),
      );
    }

    return Object.hash(method, endpoint, jsonEncode(currentBody));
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
    requests.add(_RecordedRequest('GET', endpoint, null));
    return response;
  }

  @override
  Future<http.Response> post(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    requests.add(_RecordedRequest('POST', endpoint, body));
    return response;
  }

  @override
  Future<http.Response> put(
    String endpoint,
    Map<String, dynamic> body, {
    Duration? timeout,
  }) async {
    requests.add(_RecordedRequest('PUT', endpoint, body));
    return response;
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) async {
    requests.add(_RecordedRequest('DELETE', endpoint, null));
    return response;
  }
}

const _timelineJson = {
  'views': {
    'weather': {
      'durationSeconds': 30,
      'refreshSeconds': 600,
      'kind': 'weather',
    },
  },
  'presets': [
    {
      'name': 'morning',
      'order': ['weather', 'bus'],
      'builtIn': true,
    },
  ],
  'order': ['weather', 'bus'],
  'intro': ['Good morning'],
  'availableViews': ['weather', 'bus', 'schedule'],
  'activePreset': 'morning',
};

void main() {
  group('BoardApiService timeline calls', () {
    test(
      'getTimeline calls GET /api/v1/board/timeline and parses the state',
      () async {
        final api = _RecordingApiClient(body: _timelineJson);
        final service = BoardApiService(api);

        final result = await service.getTimeline();

        expect(api.requests, [
          const _RecordedRequest('GET', '/api/v1/board/timeline', null),
        ]);
        expect(result.views['weather']!.durationSeconds, 30);
        expect(result.views['weather']!.refreshSeconds, 600);
        expect(result.views['weather']!.kind, 'weather');
        expect(result.presets.single.name, 'morning');
        expect(result.presets.single.builtIn, isTrue);
        expect(result.order, ['weather', 'bus']);
        expect(result.intro, ['Good morning']);
        expect(result.availableViews, contains('schedule'));
        expect(result.activePreset, 'morning');
      },
    );

    test('a timeline without activePreset parses as empty', () async {
      final json = Map<String, dynamic>.from(_timelineJson)
        ..remove('activePreset');
      final api = _RecordingApiClient(body: json);
      final service = BoardApiService(api);

      final result = await service.getTimeline();

      expect(result.activePreset, '');
    });

    test('updateTimelineView PUTs only the changed fields', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      final result = await service.updateTimelineView(
        'weather',
        durationSeconds: 45,
      );

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/board/timeline/views/weather', {
          'durationSeconds': 45,
        }),
      ]);
      expect(result.order, ['weather', 'bus']);
    });

    test('updateTimelineView percent-encodes the view name', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      await service.updateTimelineView('bus.map', refreshSeconds: 300);

      expect(
        api.requests.single.endpoint,
        '/api/v1/board/timeline/views/bus.map',
      );
      expect(api.requests.single.body, {'refreshSeconds': 300});
    });

    test('setTimelineOrder PUTs the view list', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      final result = await service.setTimelineOrder(['bus', 'weather']);

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/board/timeline/order', {
          'order': ['bus', 'weather'],
        }),
      ]);
      expect(result.order, ['weather', 'bus']);
    });

    test('setTimelinePresetOrder PUTs the preset name as the order', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      await service.setTimelinePresetOrder('morning');

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/board/timeline/order', {
          'order': 'morning',
        }),
      ]);
    });

    test('setTimelineIntro PUTs the intro lines', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      final result = await service.setTimelineIntro(['Line one', 'Line two']);

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/board/timeline/intro', {
          'intro': ['Line one', 'Line two'],
        }),
      ]);
      expect(result.intro, ['Good morning']);
    });

    test('setTimelineIntro sends an empty list to clear the intro', () async {
      final api = _RecordingApiClient(body: _timelineJson);
      final service = BoardApiService(api);

      await service.setTimelineIntro([]);

      expect(api.requests.single.body, {'intro': <String>[]});
    });
  });

  group('BoardApiService preset calls', () {
    test('listPresets calls GET /api/v1/board/timeline/presets', () async {
      final api = _RecordingApiClient(
        body: {
          'presets': [
            {
              'name': 'morning',
              'order': ['weather'],
              'builtIn': true,
            },
            {
              'name': 'evening',
              'order': ['bus'],
              'builtIn': false,
            },
          ],
        },
      );
      final service = BoardApiService(api);

      final result = await service.listPresets();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/board/timeline/presets', null),
      ]);
      expect(result.presets.length, 2);
      expect(result.presets[1].name, 'evening');
      expect(result.presets[1].builtIn, isFalse);
    });

    test('createPreset POSTs the name and the serialized segments', () async {
      final api = _RecordingApiClient(
        body: {
          'name': 'holiday',
          'order': ['calendar.grid', 'weather:1m', 'bus.map:2m:5m'],
          'builtIn': false,
        },
      );
      final service = BoardApiService(api);

      final result = await service.createPreset('holiday', const [
        BoardPresetSegment(view: 'calendar.grid'),
        BoardPresetSegment(view: 'weather', durationSeconds: 60),
        BoardPresetSegment(
          view: 'bus.map',
          durationSeconds: 120,
          refreshSeconds: 300,
        ),
      ]);

      // Untimed segments post as bare view names; timed ones carry
      // their duration and refresh through the expression grammar.
      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/board/timeline/presets', {
          'name': 'holiday',
          'order': ['calendar.grid', 'weather:1m', 'bus.map:2m:5m'],
        }),
      ]);
      expect(result.name, 'holiday');
      expect(result.builtIn, isFalse);
    });

    test('getPreset calls GET .../presets/{name}', () async {
      final api = _RecordingApiClient(
        body: {
          'name': 'morning',
          'order': ['weather', 'bus'],
          'builtIn': true,
        },
      );
      final service = BoardApiService(api);

      final result = await service.getPreset('morning');

      expect(api.requests, [
        const _RecordedRequest(
          'GET',
          '/api/v1/board/timeline/presets/morning',
          null,
        ),
      ]);
      expect(result.name, 'morning');
      expect(result.builtIn, isTrue);
    });

    test('getPreset percent-encodes the preset name', () async {
      final api = _RecordingApiClient(
        body: {
          'name': 'my preset',
          'order': ['weather'],
          'builtIn': false,
        },
      );
      final service = BoardApiService(api);

      await service.getPreset('my preset');

      expect(
        api.requests.single.endpoint,
        '/api/v1/board/timeline/presets/my%20preset',
      );
    });

    test('updatePreset PUTs the serialized segments', () async {
      final api = _RecordingApiClient(
        body: {
          'name': 'holiday',
          'order': ['weather:45s'],
          'builtIn': false,
        },
      );
      final service = BoardApiService(api);

      final result = await service.updatePreset('holiday', const [
        BoardPresetSegment(view: 'weather', durationSeconds: 45),
      ]);

      expect(api.requests, [
        const _RecordedRequest(
          'PUT',
          '/api/v1/board/timeline/presets/holiday',
          {
            'order': ['weather:45s'],
          },
        ),
      ]);
      expect(result.order, ['weather:45s']);
    });

    test(
      "a stored preset's composition parses back into timed segments",
      () async {
        final api = _RecordingApiClient(
          body: {
            'name': 'morning',
            'order': ['weather', 'bus.map:2m:30s', 'calendar.grid:90s'],
            'builtIn': false,
          },
        );
        final service = BoardApiService(api);

        final result = await service.getPreset('morning');

        expect(result.segments.map((segment) => segment.view), [
          'weather',
          'bus.map',
          'calendar.grid',
        ]);
        expect(result.segments[0].durationSeconds, isNull);
        expect(result.segments[0].refreshSeconds, isNull);
        expect(result.segments[1].durationSeconds, 120);
        expect(result.segments[1].refreshSeconds, 30);
        expect(result.segments[2].durationSeconds, 90);
        expect(result.segments[2].refreshSeconds, isNull);

        // Re-serializing the parsed segments recovers the stored
        // expressions unchanged.
        expect(result.segments.map((segment) => segment.toExpression()), [
          'weather',
          'bus.map:2m:30s',
          'calendar.grid:90s',
        ]);
      },
    );

    test('an expression with an empty duration field is rejected', () {
      // The server refuses a missing duration, so a stored expression
      // carrying an empty field must not parse into a silent zero.
      expect(
        () => BoardPresetSegment.fromExpression('weather:'),
        throwsFormatException,
      );
      expect(
        () => BoardPresetSegment.fromExpression('weather::30s'),
        throwsFormatException,
      );
    });

    test(
      'deletePreset calls DELETE .../presets/{name} and parses nothing',
      () async {
        final api = _RecordingApiClient(body: '', statusCode: 204);
        final service = BoardApiService(api);

        await service.deletePreset('holiday');

        expect(api.requests, [
          const _RecordedRequest(
            'DELETE',
            '/api/v1/board/timeline/presets/holiday',
            null,
          ),
        ]);
      },
    );
  });

  group('BoardApiService error handling', () {
    test('a non-2xx response throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"board timeline preset not found"}',
        statusCode: 404,
      );
      final service = BoardApiService(api);

      expect(
        service.getPreset('missing'),
        throwsA(
          isA<HttpException>().having(
            (error) => error.message.toString(),
            'message',
            contains('preset not found'),
          ),
        ),
      );
    });

    test('a failed delete throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"built-in board timeline preset cannot be deleted"}',
        statusCode: 400,
      );
      final service = BoardApiService(api);

      expect(service.deletePreset('morning'), throwsA(isA<HttpException>()));
    });

    test('a non-object response body throws a FormatException', () async {
      final api = _RecordingApiClient(body: '[]');
      final service = BoardApiService(api);

      expect(service.getTimeline(), throwsA(isA<FormatException>()));
    });
  });
}
