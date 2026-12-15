import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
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
}
