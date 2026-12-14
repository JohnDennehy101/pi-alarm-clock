/// Per-view timing settings within the board timeline, one entry of
/// the timeline's `views` map keyed by view name.
class BoardViewSettings {
  const BoardViewSettings({
    required this.durationSeconds,
    required this.refreshSeconds,
    required this.kind,
  });

  final int durationSeconds;
  final int refreshSeconds;

  /// The view's panel kind, e.g. "bus" or "calendar".
  final String kind;

  factory BoardViewSettings.fromJson(Map<String, dynamic> json) {
    return BoardViewSettings(
      durationSeconds: json['durationSeconds'] as int,
      refreshSeconds: json['refreshSeconds'] as int,
      kind: json['kind'] as String,
    );
  }
}
