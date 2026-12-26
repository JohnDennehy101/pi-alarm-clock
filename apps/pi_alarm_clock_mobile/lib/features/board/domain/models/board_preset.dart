import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';

/// A named preset of the board timeline's view order. Built-in
/// presets ship with the server and cannot be deleted.
class BoardPreset {
  const BoardPreset({
    required this.name,
    required this.order,
    required this.builtIn,
  });

  final String name;
  final List<String> order;

  /// The composition parsed into segments, recovering each view's
  /// stored duration and refresh overrides.
  List<BoardPresetSegment> get segments =>
      order.map(BoardPresetSegment.fromExpression).toList();

  /// Whether the preset ships with the server and cannot be deleted.
  final bool builtIn;

  factory BoardPreset.fromJson(Map<String, dynamic> json) {
    return BoardPreset(
      name: json['name'] as String,
      order: (json['order'] as List<dynamic>).cast<String>(),
      builtIn: json['builtIn'] as bool,
    );
  }
}
