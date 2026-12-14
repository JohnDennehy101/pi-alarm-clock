/// The resolved content answer for one date, returned by `GET
/// /api/v1/calendar/day` and by the entry put. The content fields
/// are omitted by the server when the date shows nothing.
class CalendarDayStatus {
  const CalendarDayStatus({
    required this.date,
    required this.available,
    required this.pinned,
    this.title,
    this.image,
    this.message,
  });

  /// The date in YYYY-MM-DD form.
  final String date;

  /// Whether the date falls inside the advent season at all.
  final bool available;

  /// Whether a pinned entry overrides the ledger's selection.
  final bool pinned;

  final String? title;
  final String? image;
  final String? message;

  factory CalendarDayStatus.fromJson(Map<String, dynamic> json) {
    return CalendarDayStatus(
      date: json['date'] as String,
      available: json['available'] as bool,
      pinned: json['pinned'] as bool,
      title: json['title'] as String?,
      image: json['image'] as String?,
      message: json['message'] as String?,
    );
  }
}
