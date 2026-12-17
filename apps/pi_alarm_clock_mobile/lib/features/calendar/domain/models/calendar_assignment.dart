/// One date-to-media-item row of a calendar's assignment ledger.
class CalendarAssignment {
  const CalendarAssignment({required this.date, required this.mediaId});

  /// The assigned date in YYYY-MM-DD form.
  final String date;

  final String mediaId;

  factory CalendarAssignment.fromJson(Map<String, dynamic> json) {
    return CalendarAssignment(
      date: json['date'] as String,
      mediaId: json['mediaId'] as String,
    );
  }
}
