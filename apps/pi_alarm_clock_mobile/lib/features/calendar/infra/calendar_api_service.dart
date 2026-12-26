import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class CalendarApiService implements CalendarApi {
  CalendarApiService(this._apiClient);

  final ApiClient _apiClient;

  // The cast handler holds the request through the Chromecast
  // connect-and-load, work that can outlast the client's default
  // request timeout. The dedicated timeout mirrors the display
  // board's, so a slow connect is waited out instead of reported as
  // a failure for a cast that still lands.
  static const _castVideoTimeout = Duration(seconds: 60);

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    final response = await _apiClient.get('/api/v1/calendars');

    return _parseCalendarList(response);
  }

  @override
  Future<CalendarInfo> getCalendar(String id) async {
    final response = await _apiClient.get(_calendarPath(id));

    return CalendarInfo.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) async {
    final response = await _apiClient.post('/api/v1/calendars', draft.toJson());

    return CalendarInfo.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) async {
    final response = await _apiClient.put(_calendarPath(id), draft.toJson());

    return CalendarInfo.fromJson(_parseObject(response));
  }

  @override
  Future<void> deleteCalendar(String id) async {
    final response = await _apiClient.delete(_calendarPath(id));

    // A successful delete answers 204 with no body; a refusal while
    // an alarm references the calendar answers 409 naming the
    // referencing alarms, which _ensureOk carries on the thrown
    // exception.
    _ensureOk(response);
  }

  @override
  Future<CalendarDayStatus> getDay(
    String calendarId, {
    required String date,
  }) async {
    final response = await _apiClient.get(
      _withQuery('${_calendarPath(calendarId)}/day', {'date': date}),
    );

    return CalendarDayStatus.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) async {
    final response = await _apiClient.post(
      '${_calendarPath(calendarId)}/entries/${Uri.encodeComponent(date)}',
      {
        // The server stores an empty mediaId as no media link.
        'mediaId': mediaId ?? '',
        'message': message,
      },
    );

    return CalendarEntry.fromJson(_parseObject(response));
  }

  @override
  Future<void> deleteEntry(String calendarId, String date) async {
    final response = await _apiClient.delete(
      '${_calendarPath(calendarId)}/entries/${Uri.encodeComponent(date)}',
    );

    _ensureOk(response);
  }

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) async {
    final response = await _apiClient.get(
      '${_calendarPath(calendarId)}/assignments',
    );

    return _parseAssignmentList(response);
  }

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) async {
    final response = await _apiClient.put(
      '${_calendarPath(calendarId)}/assignments',
      {'assignments': assignments},
    );

    return _parseAssignmentList(response);
  }

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(
    String calendarId,
  ) async {
    // The server answers the proposal in the assignments' list shape
    // and records nothing; the request body is unused.
    final response = await _apiClient.post(
      '${_calendarPath(calendarId)}/assignments/random',
      {},
    );

    return _parseAssignmentList(response);
  }

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) async {
    // The encode runs on a context detached from the request, so the
    // server answers 202 with the clip's status immediately instead
    // of holding the request for the encode.
    final response = await _apiClient.post(
      _withQuery('${_calendarPath(calendarId)}/video/render', {
        'panel': panel,
        'date': date,
      }),
      {},
    );

    return CalendarVideoStatus.fromJson(_parseObject(response));
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) async {
    final response = await _apiClient.get(
      _withQuery('${_calendarPath(calendarId)}/video/status', {
        'panel': panel,
        'date': date,
      }),
    );

    return CalendarVideoStatus.fromJson(_parseObject(response));
  }

  @override
  Future<void> castVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) async {
    final response = await _apiClient.post(
      _withQuery('${_calendarPath(calendarId)}/video/cast', {
        'panel': panel,
        'date': date,
      }),
      {},
      timeout: _castVideoTimeout,
    );

    // Only a ready clip casts; an encoding, failed, or missing clip
    // answers 409 naming the state, which _ensureOk carries on the
    // thrown exception.
    _ensureOk(response);
  }

  String _calendarPath(String id) {
    return '/api/v1/calendars/${Uri.encodeComponent(id)}';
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

  List<CalendarInfo> _parseCalendarList(http.Response response) {
    final items = _parseObject(response)['items'];

    if (items is! List) {
      throw const FormatException(
        'Expected the calendar listing to carry an items list.',
      );
    }

    return items
        .map(
          (calendar) => CalendarInfo.fromJson(calendar as Map<String, dynamic>),
        )
        .toList();
  }

  List<CalendarAssignment> _parseAssignmentList(http.Response response) {
    final assignments = _parseObject(response)['assignments'];

    if (assignments is! List) {
      throw const FormatException(
        'Expected the assignment listing to carry an assignments list.',
      );
    }

    return assignments
        .map(
          (assignment) =>
              CalendarAssignment.fromJson(assignment as Map<String, dynamic>),
        )
        .toList();
  }
}
