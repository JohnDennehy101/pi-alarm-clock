import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_advent_reassignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_render.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class CalendarApiService implements CalendarApi {
  CalendarApiService(this._apiClient);

  final ApiClient _apiClient;

  @override
  Future<CalendarConfigSettings> getConfig() async {
    final response = await _apiClient.get('/api/v1/calendar/config');

    return CalendarConfigSettings.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarConfigSettings> updateImages(String adventImages) async {
    final response = await _apiClient.put('/api/v1/calendar/config/images', {
      'adventImages': adventImages,
    });

    return CalendarConfigSettings.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarDayStatus> getDay({String? date}) async {
    final response = await _apiClient.get(
      _withQuery('/api/v1/calendar/day', {'date': date}),
    );

    return CalendarDayStatus.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarDayStatus> putEntry(
    String date,
    String image,
    String message,
  ) async {
    final response = await _apiClient.post(_entryPath(date), {
      'image': image,
      'message': message,
    });

    return CalendarDayStatus.fromJson(_parseObject(response));
  }

  @override
  Future<void> deleteEntry(String date) async {
    final response = await _apiClient.delete(_entryPath(date));

    // A successful delete answers 204 with no body, so there is
    // nothing to parse.
    _ensureOk(response);
  }

  @override
  Future<Map<String, String>> listAdventAssignments({String? season}) async {
    final response = await _apiClient.get(
      _withQuery('/api/v1/calendar/advent/assignments', {'season': season}),
    );

    // The ledger answers as a flat date-to-image map, not an
    // enveloped object.
    final decoded = _parseObject(response);

    return decoded.map((date, image) => MapEntry(date, image as String));
  }

  @override
  Future<CalendarAdventReassignment> putAdventAssignment(
    String date,
    String image,
  ) async {
    final response = await _apiClient.put(_assignmentPath(date), {
      'image': image,
    });

    return CalendarAdventReassignment.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarVideoRender?> renderVideo({
    String? panel,
    String? date,
  }) async {
    // The server encodes the clip inside this request, which takes far
    // longer than the client's default request timeout.
    final response = await _apiClient.post(
      _withQuery('/api/v1/calendar/video/render', {
        'panel': panel,
        'date': date,
      }),
      {},
      timeout: const Duration(minutes: 10),
    );

    // While another encode of the same clip is in flight the server
    // answers 202 with a plain error object instead of the render
    // result; the status endpoint reports the progress.
    if (response.statusCode == 202) {
      return null;
    }

    return CalendarVideoRender.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus({
    String? panel,
    String? date,
  }) async {
    final response = await _apiClient.get(
      _withQuery('/api/v1/calendar/video/status', {
        'panel': panel,
        'date': date,
      }),
    );

    return CalendarVideoStatus.fromJson(_parseObject(response));
  }

  String _entryPath(String date) {
    return '/api/v1/calendar/entries/${Uri.encodeComponent(date)}';
  }

  String _assignmentPath(String date) {
    return '/api/v1/calendar/advent/assignments/${Uri.encodeComponent(date)}';
  }

  /// Appends the given query parameters, dropping the null ones, so
  /// an unset parameter lets the server apply its default.
  String _withQuery(String path, Map<String, String?> params) {
    final query = <String, String>{
      for (final entry in params.entries)
        if (entry.value != null) entry.key: entry.value!,
    };

    if (query.isEmpty) return path;

    return Uri.parse(path).replace(queryParameters: query).toString();
  }

  void _ensureOk(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }
  }

  Map<String, dynamic> _parseObject(http.Response response) {
    _ensureOk(response);

    final decoded = jsonDecode(response.body);

    if (decoded is! Map<String, dynamic>) {
      throw const FormatException(
        'Expected the API response to be a JSON object.',
      );
    }

    return decoded;
  }
}
