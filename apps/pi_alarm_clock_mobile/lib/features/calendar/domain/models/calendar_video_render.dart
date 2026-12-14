/// The answer of `POST /api/v1/calendar/video/render`: the panel the
/// render ran for and the clip's URL.
class CalendarVideoRender {
  const CalendarVideoRender({required this.panel, required this.url});

  final String panel;
  final String url;

  factory CalendarVideoRender.fromJson(Map<String, dynamic> json) {
    return CalendarVideoRender(
      panel: json['panel'] as String,
      url: json['url'] as String,
    );
  }
}
