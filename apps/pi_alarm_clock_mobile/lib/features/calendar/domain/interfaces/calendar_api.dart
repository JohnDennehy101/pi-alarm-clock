import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_advent_reassignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_render.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

/// Typed calls for the server's calendar endpoints: the config
/// (themes, grid, advent image directory, pinned entries), the
/// resolved day view, per-date entries, the advent assignment
/// ledger, and the seasonal video render with its status.
abstract interface class CalendarApi {
  Future<CalendarConfigSettings> getConfig();

  /// Point the advent content at a new image directory.
  Future<CalendarConfigSettings> updateImages(String adventImages);

  /// The resolved view for one date (YYYY-MM-DD); the server
  /// defaults to today when no date is given.
  Future<CalendarDayStatus> getDay({String? date});

  /// Pin (or re-pin) the entry for a date; answers with the day's
  /// acknowledged status.
  Future<CalendarDayStatus> putEntry(String date, String image, String message);

  /// Unpin the entry for a date; the ledger resumes selection.
  Future<void> deleteEntry(String date);

  /// The season's date-to-image ledger; an empty map when the
  /// season has no ledger yet. Defaults to the current year.
  Future<Map<String, String>> listAdventAssignments({String? season});

  /// Swap the image assigned to a date; answers with the previous
  /// assignment, empty when there was none.
  Future<CalendarAdventReassignment> putAdventAssignment(
    String date,
    String image,
  );

  /// Start (or return the cached) video render for one calendar
  /// panel, defaulting to the reveal panel.
  /// Trigger the video render. Returns null when the server answers
  /// that the clip is already encoding; the status endpoint reports
  /// progress either way.
  Future<CalendarVideoRender?> renderVideo({String? panel, String? date});

  /// The cache state of one panel's clip, for polling a render.
  Future<CalendarVideoStatus> getVideoStatus({String? panel, String? date});
}
