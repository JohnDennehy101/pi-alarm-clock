/// The acknowledged answer of `PUT
/// /api/v1/calendar/advent/assignments/{date}`.
class CalendarAdventReassignment {
  const CalendarAdventReassignment({
    required this.date,
    required this.image,
    required this.previous,
  });

  /// The reassigned date in YYYY-MM-DD form.
  final String date;

  final String image;

  /// The image the date was assigned before, empty when there was
  /// no previous assignment.
  final String previous;

  factory CalendarAdventReassignment.fromJson(Map<String, dynamic> json) {
    return CalendarAdventReassignment(
      date: json['date'] as String,
      image: json['image'] as String,
      previous: json['previous'] as String,
    );
  }
}
