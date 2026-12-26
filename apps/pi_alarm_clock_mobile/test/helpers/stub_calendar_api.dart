import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

/// A [CalendarApi] whose every endpoint throws [UnimplementedError],
/// except [listCalendars], which answers an empty listing: calendar
/// pickers that load on mount (the alarm editor's Chromecast
/// settings, the board preset builder's preview-calendar choice)
/// settle on the no-calendar state instead of failing. Subclass and
/// override only the endpoints the test drives.
class StubCalendarApi implements CalendarApi {
  @override
  Future<List<CalendarInfo>> listCalendars() =>
      Future.value(const <CalendarInfo>[]);

  @override
  Future<CalendarInfo> getCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<void> deleteCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) =>
      throw UnimplementedError();

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) => throw UnimplementedError();

  @override
  Future<void> deleteEntry(String calendarId, String date) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) => throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(
    String calendarId,
  ) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) =>
      throw UnimplementedError();
}
