/// One pinned per-date entry of a calendar. The media link is
/// optional, so an entry naming no media item carries only its
/// message.
class CalendarEntry {
  const CalendarEntry({
    required this.date,
    required this.message,
    this.mediaId,
  });

  /// The entry's date in YYYY-MM-DD form.
  final String date;

  /// The library item the entry shows; null when the entry is
  /// message-only.
  final String? mediaId;

  final String message;

  factory CalendarEntry.fromJson(Map<String, dynamic> json) {
    return CalendarEntry(
      date: json['date'] as String,
      // The server omits the media link when the entry has none.
      mediaId: json['mediaId'] as String?,
      message: json['message'] as String,
    );
  }
}
