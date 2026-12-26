/// One segment of a preset composition: a board view with optional
/// duration and refresh overrides, in whole seconds. Segments
/// serialize through the server's `view:duration:refresh` expression
/// grammar, so stored compositions round-trip unchanged.
class BoardPresetSegment {
  const BoardPresetSegment({
    required this.view,
    this.durationSeconds,
    this.refreshSeconds,
  });

  /// The view's name in the server's catalog.
  final String view;

  /// How long the view plays before moving on, or null for the
  /// server's default duration for the view.
  final int? durationSeconds;

  /// How often the view refreshes, or null for the server's default
  /// refresh for the view.
  final int? refreshSeconds;

  /// Parses one stored expression (`view`, `view:duration`, or
  /// `view:duration:refresh`) back into its segment.
  factory BoardPresetSegment.fromExpression(String expression) {
    final parts = expression.split(':');

    if (parts.length > 3) {
      throw FormatException(
        'Invalid view expression "$expression": expected '
        'view[:duration[:refresh]].',
      );
    }

    final view = parts.first.trim();
    if (view.isEmpty) {
      throw FormatException(
        'Invalid view expression "$expression": view name is empty.',
      );
    }

    return BoardPresetSegment(
      view: view,
      durationSeconds: parts.length >= 2
          ? _parseDurationSeconds('duration', parts[1])
          : null,
      refreshSeconds: parts.length == 3
          ? _parseDurationSeconds('refresh', parts[2])
          : null,
    );
  }

  /// Renders the segment as its expression. A refresh without a
  /// duration has no expression form — the grammar places refresh
  /// after duration — so it is rejected here instead of producing an
  /// expression the server would refuse.
  String toExpression() {
    if (refreshSeconds != null && durationSeconds == null) {
      throw ArgumentError(
        'A refresh without a duration cannot be expressed; set '
        'durationSeconds first.',
      );
    }

    final buffer = StringBuffer(view);

    if (durationSeconds != null) {
      buffer.write(':${formatSeconds(durationSeconds!)}');
    }

    if (refreshSeconds != null) {
      buffer.write(':${formatSeconds(refreshSeconds!)}');
    }

    return buffer.toString();
  }

  /// Renders [seconds] the way the server renders durations: whole
  /// minutes as "Xm", anything else as "Xs".
  static String formatSeconds(int seconds) {
    return seconds % 60 == 0 ? '${seconds ~/ 60}m' : '${seconds}s';
  }

  /// The segment's stored timing as a display label ("30s", "2m
  /// every 10m"), or null when it plays with the server's default
  /// timing for its view.
  String? timingLabel() {
    final duration = durationSeconds;
    if (duration == null) return null;

    final refresh = refreshSeconds;
    return refresh == null
        ? formatSeconds(duration)
        : '${formatSeconds(duration)} every ${formatSeconds(refresh)}';
  }

  /// Parses one duration field ("30s", "2m", "1m30s") into whole
  /// seconds. The components must tile the field with no leftover
  /// characters, mirroring the server's rejection of malformed
  /// durations.
  static int _parseDurationSeconds(String field, String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) {
      throw FormatException('Invalid $field "$raw": missing value.');
    }

    var consumed = 0;
    var millis = 0;

    for (final match in _durationComponent.allMatches(trimmed)) {
      if (match.start != consumed) {
        throw FormatException('Invalid $field "$raw".');
      }

      consumed = match.end;

      final value = int.parse(match.group(1)!);
      switch (match.group(2)) {
        case 'ms':
          millis += value;
        case 's':
          millis += value * 1000;
        case 'm':
          millis += value * 60000;
        case 'h':
          millis += value * 3600000;
      }
    }

    if (consumed != trimmed.length) {
      throw FormatException('Invalid $field "$raw".');
    }

    return millis ~/ 1000;
  }

  static final _durationComponent = RegExp(r'(\d+)(ms|s|m|h)');
}
