import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

/// Typed calls for the server's calendar endpoints: the calendar
/// list surface (listing, create, update, delete), the
/// calendar-scoped content reads (the day view, entries, and the
/// assignment ledger), and the seasonal video render with its
/// status.
abstract interface class CalendarApi {
  /// Every calendar the server holds, each with its type, its
  /// referencing alarms, and its content summary.
  Future<List<CalendarInfo>> listCalendars();

  /// The addressed stored calendar with its ordered pool — the only
  /// read that exposes pool membership, which the builder's edit
  /// variant prefills from.
  Future<CalendarInfo> getCalendar(String id);

  /// Store a new calendar; answers with the acknowledged calendar.
  Future<CalendarInfo> createCalendar(CalendarDraft draft);

  /// Replace the addressed calendar's name, type, range, and pool;
  /// answers with the acknowledged calendar.
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft);

  /// Delete the addressed calendar; the server refuses the delete
  /// while an alarm references it, with 409 naming the referencing
  /// alarms.
  Future<void> deleteCalendar(String id);

  /// The addressed calendar's content for one date (YYYY-MM-DD).
  Future<CalendarDayStatus> getDay(String calendarId, {required String date});

  /// Pin (or re-pin) the addressed calendar's entry for a date; a
  /// null [mediaId] stores the entry with no media link.
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  });

  /// Unpin the addressed calendar's entry for a date.
  Future<void> deleteEntry(String calendarId, String date);

  /// The addressed calendar's date-to-media assignment ledger.
  Future<List<CalendarAssignment>> listAssignments(String calendarId);

  /// Replace the addressed calendar's whole assignment set (date to
  /// media ID) in one write; answers with the resulting ledger.
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  );

  /// A proposed random date-to-media mapping for the addressed
  /// calendar's range, in the assignments' list shape. Nothing is
  /// recorded server-side; applying the proposal goes through
  /// [putAssignments]. An unknown calendar throws carrying the
  /// server's refusal.
  Future<List<CalendarAssignment>> proposeRandomAssignments(String calendarId);

  /// Trigger the addressed calendar's clip render for one panel and
  /// date. The encode runs server-side on a detached context and the
  /// call answers immediately with the clip's status; the status
  /// endpoint reports progress from there.
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  });

  /// The cache state of the addressed calendar's clip for one panel
  /// and date, for polling a render. Resolves in the cast namespace
  /// first, so a clip an alarm's board cast already rendered answers
  /// ready.
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  });

  /// Cast the addressed calendar's finished clip for one panel and
  /// date to the paired Chromecast device. Only a ready clip casts:
  /// a clip that is encoding, failed, or missing throws carrying the
  /// server's refusal.
  Future<void> castVideo(String calendarId, {String? panel, String? date});
}
