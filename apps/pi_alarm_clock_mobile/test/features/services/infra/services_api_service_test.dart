import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/services/infra/services_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';

class _RecordedRequest {
  const _RecordedRequest(this.method, this.endpoint, this.body, {this.timeout});

  final String method;
  final String endpoint;
  final Map<String, dynamic>? body;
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
  int get hashCode => Object.hash(
    method,
    endpoint,
    timeout,
    Object.hashAll(body?.entries ?? []),
  );

  static bool _bodiesEqual(
    Map<String, dynamic>? left,
    Map<String, dynamic>? right,
  ) {
    if (left == null || right == null) return left == null && right == null;
    if (left.length != right.length) return false;
    return left.entries.every(
      (entry) => jsonEncode(right[entry.key]) == jsonEncode(entry.value),
    );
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
}

void main() {
  group('ServicesApiService sonos calls', () {
    test(
      'getSonos calls GET /api/v1/devices/sonos and parses status',
      () async {
        final api = _RecordingApiClient(
          body: {
            'status': {
              'available': true,
              'connected': true,
              'selectedSpeaker': 'Kitchen',
            },
            'speakers': [],
          },
        );
        final service = ServicesApiService(api);

        final result = await service.getSonos();

        expect(api.requests, [
          const _RecordedRequest('GET', '/api/v1/devices/sonos', null),
        ]);
        expect(result.status.available, isTrue);
        expect(result.status.connected, isTrue);
        expect(result.status.selectedSpeaker, 'Kitchen');
        expect(result.speakers, isEmpty);
      },
    );

    test('getSonosGroups calls GET .../sonos/groups', () async {
      final api = _RecordingApiClient(
        body: {
          'groups': [
            {
              'id': 'Sonos_group_1',
              'coordinatorId': 'RINCON_1',
              'members': [
                {'speakerId': 'RINCON_1', 'name': 'Kitchen'},
              ],
            },
          ],
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getSonosGroups();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/sonos/groups', null),
      ]);
      expect(result.groups.single.id, 'Sonos_group_1');
      expect(result.groups.single.name, 'Kitchen');
    });

    test(
      'playSonosGroup POSTs uri and metadata to the group play path',
      () async {
        final api = _RecordingApiClient(body: {'message': 'playback started'});
        final service = ServicesApiService(api);

        final result = await service.playSonosGroup(
          'group-1',
          uri: 'https://example.com/stream',
          metadata: '<didl/>',
        );

        expect(api.requests, [
          const _RecordedRequest(
            'POST',
            '/api/v1/devices/sonos/groups/group-1/play',
            {'uri': 'https://example.com/stream', 'metadata': '<didl/>'},
          ),
        ]);
        expect(result.message, 'playback started');
      },
    );

    test('playSonosGroup sends empty metadata by default', () async {
      final api = _RecordingApiClient(body: {'message': 'playback started'});
      final service = ServicesApiService(api);

      await service.playSonosGroup(
        'group-1',
        uri: 'https://example.com/stream',
      );

      expect(api.requests.single.body, {
        'uri': 'https://example.com/stream',
        'metadata': '',
      });
    });

    test('stopSonosGroup POSTs an empty body to the group stop path', () async {
      final api = _RecordingApiClient(body: {'message': 'playback stopped'});
      final service = ServicesApiService(api);

      final result = await service.stopSonosGroup('group-1');

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/devices/sonos/groups/group-1/stop',
          {},
        ),
      ]);
      expect(result.message, 'playback stopped');
    });

    test(
      'setSonosGroupVolume PUTs volume and parses the acknowledgment',
      () async {
        final api = _RecordingApiClient(
          body: {'message': 'group volume updated', 'volume': 42},
        );
        final service = ServicesApiService(api);

        final result = await service.setSonosGroupVolume('group-1', 42);

        expect(api.requests, [
          const _RecordedRequest(
            'PUT',
            '/api/v1/devices/sonos/groups/group-1/volume',
            {'volume': 42},
          ),
        ]);
        expect(result.volume, 42);
        expect(result.message, 'group volume updated');
      },
    );

    test('playSonosGroupRadio POSTs the station name', () async {
      final api = _RecordingApiClient(
        body: {'message': 'radio playback started'},
      );
      final service = ServicesApiService(api);

      final result = await service.playSonosGroupRadio(
        'group-1',
        'BBC World Service',
      );

      expect(api.requests, [
        const _RecordedRequest(
          'POST',
          '/api/v1/devices/sonos/groups/group-1/radio',
          {'name': 'BBC World Service'},
        ),
      ]);
      expect(result.message, 'radio playback started');
    });

    test('getSonosGroupRadioStations percent-encodes the group id', () async {
      final api = _RecordingApiClient(
        body: {
          'stations': [
            {'Title': 'BBC', 'URI': 'http://example.com/bbc', 'Metadata': ''},
          ],
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getSonosGroupRadioStations('group 1');

      expect(api.requests, [
        const _RecordedRequest(
          'GET',
          '/api/v1/devices/sonos/groups/group%201/radio-stations',
          null,
        ),
      ]);
      expect(result.stations.single.title, 'BBC');
      expect(result.stations.single.uri, 'http://example.com/bbc');
    });
  });

  group('ServicesApiService hue calls', () {
    test('getHue calls GET /api/v1/devices/hue', () async {
      final api = _RecordingApiClient(
        body: {
          'available': true,
          'connected': true,
          'bridgeIP': '192.168.1.10',
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getHue();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/hue', null),
      ]);
      expect(result.connected, isTrue);
      expect(result.bridgeIP, '192.168.1.10');
    });

    test('getHueLights calls GET .../hue/lights', () async {
      final api = _RecordingApiClient(
        body: {
          '1': {
            'metadata': {'name': 'Bedside'},
            'on': {'on': true},
            'dimming': {'brightness': 60.0},
          },
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getHueLights();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/hue/lights', null),
      ]);
      expect(result.lights.single.id, '1');
      expect(result.lights.single.name, 'Bedside');
      expect(result.lights.single.isOn, isTrue);
      expect(result.lights.single.brightness, 60.0);
    });

    test('turnHueOn and turnHueOff POST empty bodies', () async {
      final api = _RecordingApiClient(
        body: {'message': 'Hue lights switched on'},
      );
      final service = ServicesApiService(api);

      final on = await service.turnHueOn();
      final off = await service.turnHueOff();

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/hue/lights/on', {}),
        const _RecordedRequest('POST', '/api/v1/devices/hue/lights/off', {}),
      ]);
      expect(on.message, 'Hue lights switched on');
      expect(off.message, 'Hue lights switched on');
    });

    test(
      'setHueBrightness PUTs brightness and parses the acknowledgment',
      () async {
        final api = _RecordingApiClient(
          body: {'message': 'Brightness updated', 'brightness': 80},
        );
        final service = ServicesApiService(api);

        final result = await service.setHueBrightness(80);

        expect(api.requests, [
          const _RecordedRequest(
            'PUT',
            '/api/v1/devices/hue/lights/brightness',
            {'brightness': 80},
          ),
        ]);
        expect(result.brightness, 80);
      },
    );
  });

  group('ServicesApiService kasa calls', () {
    test('getKasa calls GET /api/v1/devices/kasa', () async {
      final api = _RecordingApiClient(
        body: {
          'available': true,
          'connected': false,
          'error': 'no plugs found',
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getKasa();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/kasa', null),
      ]);
      expect(result.available, isTrue);
      expect(result.connected, isFalse);
      expect(result.error, 'no plugs found');
    });

    test('getKasaPlugs parses the bare array response', () async {
      final api = _RecordingApiClient(
        body: [
          {
            'id': 'plug-1',
            'alias': 'Lamp',
            'model': 'HS110',
            'ip': '192.168.1.50',
            'on': true,
          },
        ],
      );
      final service = ServicesApiService(api);

      final result = await service.getKasaPlugs();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/kasa/plugs', null),
      ]);
      expect(result.plugs.single.id, 'plug-1');
      expect(result.plugs.single.isOn, isTrue);
    });

    test('turnKasaPlugOn POSTs the plug id', () async {
      final api = _RecordingApiClient(
        body: {'message': 'Plug switched on', 'plugId': 'plug-1'},
      );
      final service = ServicesApiService(api);

      final result = await service.turnKasaPlugOn('plug-1');

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/kasa/plugs/on', {
          'plugId': 'plug-1',
        }),
      ]);
      expect(result.message, 'Plug switched on');
      expect(result.plugId, 'plug-1');
    });

    test('turnKasaPlugOff POSTs the plug id', () async {
      final api = _RecordingApiClient(
        body: {'message': 'Plug switched off', 'plugId': 'plug-1'},
      );
      final service = ServicesApiService(api);

      final result = await service.turnKasaPlugOff('plug-1');

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/kasa/plugs/off', {
          'plugId': 'plug-1',
        }),
      ]);
      expect(result.message, 'Plug switched off');
    });
  });

  group('ServicesApiService chromecast calls', () {
    test('getChromecast calls GET /api/v1/devices/chromecast', () async {
      final api = _RecordingApiClient(
        body: {
          'status': {
            'available': true,
            'connected': true,
            'selectedDeviceId': 'cc-1',
          },
          'devices': [
            {
              'id': 'cc-1',
              'name': 'Living room',
              'ip': '192.168.1.60',
              'port': 8009,
            },
          ],
        },
      );
      final service = ServicesApiService(api);

      final result = await service.getChromecast();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/devices/chromecast', null),
      ]);
      expect(result.status.selectedDeviceId, 'cc-1');
      expect(result.devices.single.id, 'cc-1');
    });

    test('displayChromecast POSTs the board payload', () async {
      final api = _RecordingApiClient(
        body: {
          'message': 'Board displayed on Chromecast',
          'deviceId': 'cc-1',
          'windowMinutes': 30,
          'sessionStart': '2026-02-14T07:00:00+00:00',
        },
      );
      final service = ServicesApiService(api);

      final result = await service.displayChromecast(
        deviceId: 'cc-1',
        windowMinutes: 30,
        stopNumber: '12',
        boardTimeline: 'timeline json',
        boardIntro: 'intro',
        sessionStart: '07:00',
      );

      expect(api.requests, [
        _RecordedRequest('POST', '/api/v1/devices/chromecast/display', {
          'deviceId': 'cc-1',
          'windowMinutes': 30,
          'stopNumber': '12',
          'boardTimeline': 'timeline json',
          'boardIntro': 'intro',
          'sessionStart': '07:00',
        }, timeout: const Duration(seconds: 60)),
      ]);
      expect(result.deviceId, 'cc-1');
      expect(result.windowMinutes, 30);
      expect(result.sessionStart, '2026-02-14T07:00:00+00:00');
    });

    test(
      'displayChromecast sends empty defaults when no options are given',
      () async {
        final api = _RecordingApiClient(
          body: {
            'message': 'Board displayed on Chromecast',
            'deviceId': 'cc-1',
            'windowMinutes': 1,
            'sessionStart': '',
          },
        );
        final service = ServicesApiService(api);

        final result = await service.displayChromecast();

        expect(api.requests.single.body, {
          'deviceId': '',
          'windowMinutes': 0,
          'stopNumber': '',
          'boardTimeline': '',
          'boardIntro': '',
          'sessionStart': '',
        });
        expect(result.sessionStart, '');
      },
    );

    test('displayChromecast outlives the default request timeout', () async {
      final api = _RecordingApiClient(
        body: {
          'message': 'Board displayed on Chromecast',
          'deviceId': 'cc-1',
          'windowMinutes': 1,
          'sessionStart': '',
        },
      );
      final service = ServicesApiService(api);

      await service.displayChromecast();

      expect(api.requests.single.timeout, const Duration(seconds: 60));
    });

    test('stopChromecast POSTs the device id', () async {
      final api = _RecordingApiClient(
        body: {'message': 'Chromecast board stopped', 'deviceId': 'cc-1'},
      );
      final service = ServicesApiService(api);

      final result = await service.stopChromecast(deviceId: 'cc-1');

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/chromecast/stop', {
          'deviceId': 'cc-1',
        }),
      ]);
      expect(result.message, 'Chromecast board stopped');
      expect(result.deviceId, 'cc-1');
    });
  });

  group('ServicesApiService audio calls', () {
    test('playAudioRadio POSTs type radio with the station', () async {
      final api = _RecordingApiClient(body: {'message': 'Playback started'});
      final service = ServicesApiService(api);

      final result = await service.playAudioRadio('BBC World Service');

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/audio/play', {
          'type': 'radio',
          'station': 'BBC World Service',
        }),
      ]);
      expect(result.message, 'Playback started');
    });

    test('playAudioFile POSTs type file with the filename', () async {
      final api = _RecordingApiClient(body: {'message': 'Playback started'});
      final service = ServicesApiService(api);

      await service.playAudioFile('alarm.mp3');

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/audio/play', {
          'type': 'file',
          'filename': 'alarm.mp3',
        }),
      ]);
    });

    test('stopAudio POSTs an empty body', () async {
      final api = _RecordingApiClient(body: {'message': 'Playback stopped'});
      final service = ServicesApiService(api);

      final result = await service.stopAudio();

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/audio/stop', {}),
      ]);
      expect(result.message, 'Playback stopped');
    });

    test('getVolume GETs the current volume', () async {
      final api = _RecordingApiClient(body: {'volume': 30});
      final service = ServicesApiService(api);

      final result = await service.getVolume();

      expect(api.requests, [
        const _RecordedRequest('GET', '/api/v1/audio/volume', null),
      ]);
      expect(result.volume, 30);
    });

    test('setVolume PUTs volume and parses the acknowledgment', () async {
      final api = _RecordingApiClient(body: {'volume': 30});
      final service = ServicesApiService(api);

      final result = await service.setVolume(30);

      expect(api.requests, [
        const _RecordedRequest('PUT', '/api/v1/audio/volume', {'volume': 30}),
      ]);
      expect(result.volume, 30);
    });

    test(
      'getAudioRadioStations parses the bare array with Go field names',
      () async {
        final api = _RecordingApiClient(
          body: [
            {
              'Title': 'BBC',
              'URI': 'http://example.com/bbc',
              'Metadata': 'meta',
            },
            {'Title': 'Radio 4', 'URI': ''},
          ],
        );
        final service = ServicesApiService(api);

        final result = await service.getAudioRadioStations();

        expect(api.requests, [
          const _RecordedRequest('GET', '/api/v1/audio/radio-stations', null),
        ]);
        expect(result.stations.length, 2);
        expect(result.stations.first.title, 'BBC');
        expect(result.stations.first.metadata, 'meta');
        expect(result.playableStations.length, 1);
      },
    );
  });

  group('ServicesApiService connect and rediscover calls', () {
    test('discoverSonos POSTs an empty body to the discover path', () async {
      final api = _RecordingApiClient(
        body: {
          'status': {'available': true, 'connected': false},
          'speakers': [],
        },
      );
      final service = ServicesApiService(api);

      final result = await service.discoverSonos();

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/sonos/discover', {}),
      ]);
      expect(result.status.available, isTrue);
      expect(result.status.connected, isFalse);
    });

    test('connectHue POSTs an empty body and parses the status', () async {
      final api = _RecordingApiClient(
        body: {
          'available': true,
          'connected': true,
          'bridgeIP': '192.168.1.50',
        },
      );
      final service = ServicesApiService(api);

      final result = await service.connectHue();

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/hue/connect', {}),
      ]);
      expect(result.connected, isTrue);
      expect(result.bridgeIP, '192.168.1.50');
    });

    test('connectKasa POSTs an empty body and parses the status', () async {
      final api = _RecordingApiClient(
        body: {'available': true, 'connected': true},
      );
      final service = ServicesApiService(api);

      final result = await service.connectKasa();

      expect(api.requests, [
        const _RecordedRequest('POST', '/api/v1/devices/kasa/connect', {}),
      ]);
      expect(result.connected, isTrue);
    });

    test(
      'discoverChromecast POSTs an empty body and parses status and devices',
      () async {
        final api = _RecordingApiClient(
          body: {
            'status': {'available': true, 'connected': false},
            'devices': [],
          },
        );
        final service = ServicesApiService(api);

        final result = await service.discoverChromecast();

        expect(api.requests, [
          const _RecordedRequest(
            'POST',
            '/api/v1/devices/chromecast/discover',
            {},
          ),
        ]);
        expect(result.status.available, isTrue);
        expect(result.devices, isEmpty);
      },
    );
  });

  group('ServicesApiService error handling', () {
    test('a non-2xx response throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"sonos unavailable"}',
        statusCode: 503,
      );
      final service = ServicesApiService(api);

      expect(
        service.getSonos(),
        throwsA(
          isA<HttpException>().having(
            (error) => error.message.toString(),
            'message',
            contains('sonos unavailable'),
          ),
        ),
      );
    });

    test(
      'an object where an array is expected throws a FormatException',
      () async {
        final api = _RecordingApiClient(body: {'plugs': []});
        final service = ServicesApiService(api);

        expect(service.getKasaPlugs(), throwsA(isA<FormatException>()));
      },
    );
  });
}
