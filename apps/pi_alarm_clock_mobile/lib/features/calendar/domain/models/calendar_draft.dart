/// The create/update request body: the calendar's name, its
/// inclusive date range, and the target content as an ordered pool
/// of media IDs.
class CalendarDraft {
  const CalendarDraft({
    required this.name,
    required this.startDate,
    required this.endDate,
    required this.pool,
  });

  final String name;

  /// The inclusive range, in YYYY-MM-DD form.
  final String startDate;
  final String endDate;

  /// The ordered media IDs the calendar's content is drawn from.
  final List<String> pool;

  Map<String, dynamic> toJson() => {
    'name': name,
    'startDate': startDate,
    'endDate': endDate,
    'pool': pool,
  };
}
