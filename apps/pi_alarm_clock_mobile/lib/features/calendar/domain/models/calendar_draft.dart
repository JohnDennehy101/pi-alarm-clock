/// The create/update request body: the calendar's name, its type,
/// its inclusive date range, and the target content as an ordered
/// pool of media IDs.
class CalendarDraft {
  const CalendarDraft({
    required this.name,
    this.type,
    required this.startDate,
    required this.endDate,
    required this.pool,
  });

  final String name;

  /// The calendar's type, `advent` or `standard`; null omits the
  /// field, which the server refuses by naming it.
  final String? type;

  /// The inclusive range, in YYYY-MM-DD form.
  final String startDate;
  final String endDate;

  /// The ordered media IDs the calendar's content is drawn from.
  final List<String> pool;

  Map<String, dynamic> toJson() => {
    'name': name,
    if (type != null) 'type': type,
    'startDate': startDate,
    'endDate': endDate,
    'pool': pool,
  };
}
