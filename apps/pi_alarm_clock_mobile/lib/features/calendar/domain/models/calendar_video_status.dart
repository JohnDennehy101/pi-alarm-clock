/// The answer of the calendar video status endpoint: the cache
/// state of the addressed calendar's clip for one panel and date.
class CalendarVideoStatus {
  const CalendarVideoStatus({
    required this.panel,
    required this.date,
    required this.url,
    required this.state,
  });

  final String panel;

  /// The render date in YYYY-MM-DD form.
  final String date;

  final String url;

  /// The clip's cache state: "missing", "encoding", "ready",
  /// "failed", or "unavailable".
  final String state;

  factory CalendarVideoStatus.fromJson(Map<String, dynamic> json) {
    return CalendarVideoStatus(
      panel: json['panel'] as String,
      date: json['date'] as String,
      url: json['url'] as String,
      state: json['state'] as String,
    );
  }
}
