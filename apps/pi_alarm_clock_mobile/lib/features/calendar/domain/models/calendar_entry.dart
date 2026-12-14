/// A pinned per-date entry within the calendar config's `entries`
/// list, sorted by date.
class CalendarEntry {
  const CalendarEntry({
    required this.date,
    required this.image,
    required this.message,
  });

  /// The entry's date in YYYY-MM-DD form.
  final String date;

  final String image;
  final String message;

  factory CalendarEntry.fromJson(Map<String, dynamic> json) {
    return CalendarEntry(
      date: json['date'] as String,
      image: json['image'] as String,
      message: json['message'] as String,
    );
  }
}
