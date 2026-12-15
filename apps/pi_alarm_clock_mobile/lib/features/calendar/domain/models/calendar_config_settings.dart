import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_theme_settings.dart';

/// Acknowledged calendar config state returned by `GET
/// /api/v1/calendar/config` and by the image config update.
class CalendarConfigSettings {
  const CalendarConfigSettings({
    required this.themes,
    required this.grid,
    required this.adventImages,
    required this.entries,
    this.adventActive,
  });

  /// Theme settings keyed by theme name.
  final Map<String, CalendarThemeSettings> themes;

  final String grid;

  /// The advent image directory the content is drawn from.
  final String adventImages;

  final List<CalendarEntry> entries;

  /// The two advent images picked for the active calendar; omitted
  /// by the server when unset.
  final List<String>? adventActive;

  factory CalendarConfigSettings.fromJson(Map<String, dynamic> json) {
    return CalendarConfigSettings(
      themes: (json['themes'] as Map<String, dynamic>).map(
        (name, theme) => MapEntry(
          name,
          CalendarThemeSettings.fromJson(theme as Map<String, dynamic>),
        ),
      ),
      grid: json['grid'] as String,
      adventImages: json['adventImages'] as String,
      // Older servers omit `entries` entirely; treat that as empty.
      entries: (json['entries'] as List<dynamic>? ?? const <dynamic>[])
          .map((entry) => CalendarEntry.fromJson(entry as Map<String, dynamic>))
          .toList(),
      adventActive: (json['adventActive'] as List<dynamic>?)?.cast<String>(),
    );
  }
}
