/// One theme entry within the calendar config's `themes` map. The
/// optional fields are omitted by the server when unset.
class CalendarThemeSettings {
  const CalendarThemeSettings({
    required this.name,
    this.active,
    this.background,
    this.accent,
    this.style,
  });

  final String name;

  final List<String>? active;
  final String? background;
  final String? accent;
  final String? style;

  factory CalendarThemeSettings.fromJson(Map<String, dynamic> json) {
    return CalendarThemeSettings(
      name: json['name'] as String,
      active: (json['active'] as List<dynamic>?)?.cast<String>(),
      background: json['background'] as String?,
      accent: json['accent'] as String?,
      style: json['style'] as String?,
    );
  }
}
