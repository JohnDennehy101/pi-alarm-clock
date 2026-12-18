import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';

/// The resolved content answer for one date of a calendar, returned
/// by `GET /api/v1/calendars/{id}/day`. The content fields are
/// omitted by the server when the date shows nothing.
class CalendarDayStatus {
  const CalendarDayStatus({
    required this.date,
    required this.available,
    this.entry,
    this.assignment,
    this.wouldDraw,
  });

  /// The date in YYYY-MM-DD form.
  final String date;

  /// Whether the date falls inside the calendar's inclusive range.
  final bool available;

  /// The pinned entry, which wins over the assignment.
  final CalendarEntry? entry;

  /// The recorded assignment; the server reports it alongside the
  /// entry when both exist for the date.
  final CalendarAssignment? assignment;

  /// The transient would-draw for an in-range date with no entry and
  /// no assignment — the image the board would draw from the pool,
  /// reported without recording it. Null when the date resolves
  /// nothing.
  final CalendarAssignment? wouldDraw;

  factory CalendarDayStatus.fromJson(Map<String, dynamic> json) {
    return CalendarDayStatus(
      date: json['date'] as String,
      available: json['available'] as bool,
      entry: json['entry'] is Map<String, dynamic>
          ? CalendarEntry.fromJson(json['entry'] as Map<String, dynamic>)
          : null,
      assignment: json['assignment'] is Map<String, dynamic>
          ? CalendarAssignment.fromJson(
              json['assignment'] as Map<String, dynamic>,
            )
          : null,
      wouldDraw: json['wouldDraw'] is Map<String, dynamic>
          ? CalendarAssignment.fromJson(
              json['wouldDraw'] as Map<String, dynamic>,
            )
          : null,
    );
  }
}
