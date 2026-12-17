/// One item of the server's calendar listing: the stored calendar —
/// its name and inclusive date range — with the active flag and the
/// content summary the list surface reports.
class CalendarInfo {
  const CalendarInfo({
    required this.id,
    required this.name,
    required this.startDate,
    required this.endDate,
    required this.active,
    required this.summary,
  });

  final String id;
  final String name;

  /// The inclusive range, in YYYY-MM-DD form.
  final String startDate;
  final String endDate;

  /// Whether this is the calendar the board's panels render.
  final bool active;

  final CalendarContentSummary summary;

  factory CalendarInfo.fromJson(Map<String, dynamic> json) {
    // A missing content detail is empty, never a parse failure: a
    // freshly stored calendar reports zeros rather than omitting.
    final summary = json['summary'];

    return CalendarInfo(
      id: json['id'] as String,
      name: json['name'] as String,
      startDate: json['startDate'] as String,
      endDate: json['endDate'] as String,
      active: json['active'] as bool,
      summary: summary is Map<String, dynamic>
          ? CalendarContentSummary.fromJson(summary)
          : const CalendarContentSummary(
              poolItems: 0,
              entries: 0,
              assignments: 0,
            ),
    );
  }
}

/// The content a calendar holds, as counted by the list surface.
class CalendarContentSummary {
  const CalendarContentSummary({
    required this.poolItems,
    required this.entries,
    required this.assignments,
  });

  final int poolItems;
  final int entries;
  final int assignments;

  factory CalendarContentSummary.fromJson(Map<String, dynamic> json) {
    return CalendarContentSummary(
      poolItems: json['poolItems'] as int? ?? 0,
      entries: json['entries'] as int? ?? 0,
      assignments: json['assignments'] as int? ?? 0,
    );
  }
}
