import 'dart:convert';

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/settings/infra/paired_devices_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/unauthorized_exception.dart';

/// Records every call the service makes and answers with a canned
/// response, so tests can assert each call's method and path.
class _RecordingApiClient extends ApiClient {
  _RecordingApiClient({Object? body, int statusCode = 200})
    : response = http.Response(
        body is String ? body : jsonEncode(body ?? {}),
        statusCode,
      );

  final http.Response response;
  final requests = <String>[];

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) async {
    requests.add('GET $endpoint');
    return response;
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) async {
    requests.add('DELETE $endpoint');
    return response;
  }
}

const _devicesJson = [
  {
    'id': 'a1b2c3d4',
    'name': 'Kitchen speaker',
    'createdAt': '2026-01-01T00:00:00Z',
    'lastSeen': '2026-01-02T00:00:00Z',
  },
  {
    'id': 'e5f6a7b8',
    'name': 'Phone',
    'createdAt': '2026-01-03T00:00:00Z',
    'lastSeen': '2026-01-04T00:00:00Z',
  },
];

void main() {
  group('PairedDevicesApiService', () {
    test(
      'listDevices calls GET /api/v1/devices and parses the devices',
      () async {
        final api = _RecordingApiClient(body: _devicesJson);
        final service = PairedDevicesApiService(api);

        final result = await service.listDevices();

        expect(api.requests, ['GET /api/v1/devices']);
        expect(result.length, 2);
        expect(result.first.id, 'a1b2c3d4');
        expect(result.first.name, 'Kitchen speaker');
        expect(result.last.id, 'e5f6a7b8');
        expect(result.last.name, 'Phone');
      },
    );

    test('revokeDevice calls DELETE /api/v1/devices/{id}', () async {
      final api = _RecordingApiClient(body: {'message': 'device revoked'});
      final service = PairedDevicesApiService(api);

      await service.revokeDevice('a1b2c3d4');

      expect(api.requests, ['DELETE /api/v1/devices/a1b2c3d4']);
    });

    test('revokeDevice percent-encodes the id', () async {
      final api = _RecordingApiClient(body: {'message': 'device revoked'});
      final service = PairedDevicesApiService(api);

      await service.revokeDevice('odd id');

      expect(api.requests, ['DELETE /api/v1/devices/odd%20id']);
    });

    test('a non-2xx list response throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"forbidden"}',
        statusCode: 403,
      );
      final service = PairedDevicesApiService(api);

      expect(service.listDevices(), throwsA(isA<HttpException>()));
    });

    test('a 401 list response throws an UnauthorizedException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"token revoked"}',
        statusCode: 401,
      );
      final service = PairedDevicesApiService(api);

      expect(service.listDevices(), throwsA(isA<UnauthorizedException>()));
    });

    test('a 401 revoke throws an UnauthorizedException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"token revoked"}',
        statusCode: 401,
      );
      final service = PairedDevicesApiService(api);

      expect(
        service.revokeDevice('a1b2c3d4'),
        throwsA(isA<UnauthorizedException>()),
      );
    });

    test('a failed revoke throws an HttpException', () async {
      final api = _RecordingApiClient(
        body: '{"error":"unknown device"}',
        statusCode: 404,
      );
      final service = PairedDevicesApiService(api);

      expect(service.revokeDevice('missing'), throwsA(isA<HttpException>()));
    });

    test('a non-list response body throws a FormatException', () async {
      final api = _RecordingApiClient(body: '{}');
      final service = PairedDevicesApiService(api);

      expect(service.listDevices(), throwsA(isA<FormatException>()));
    });
  });
}
