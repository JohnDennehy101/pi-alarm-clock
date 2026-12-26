import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';

/// Acknowledged board timeline state returned by `GET
/// /api/v1/board/timeline` and by every timeline mutation.
class BoardTimelineResponse {
  const BoardTimelineResponse({
    required this.views,
    required this.presets,
    required this.order,
    required this.intro,
    required this.availableViews,
    this.activePreset = '',
    this.viewPreviews = const {},
  });

  /// Per-view timing settings, keyed by view name.
  final Map<String, BoardViewSettings> views;

  final List<BoardPreset> presets;

  /// The current view order.
  final List<String> order;

  final List<String> intro;

  /// Every view name the server knows how to render.
  final List<String> availableViews;

  /// Each view's preview URL for a live render of its board panel,
  /// keyed by view name. Empty when the server has no media base
  /// URL to build preview URLs from.
  final Map<String, String> viewPreviews;

  /// The name of the last applied preset, or empty when the live
  /// timeline matches no preset.
  final String activePreset;

  factory BoardTimelineResponse.fromJson(Map<String, dynamic> json) {
    return BoardTimelineResponse(
      views: (json['views'] as Map<String, dynamic>).map(
        (name, view) => MapEntry(
          name,
          BoardViewSettings.fromJson(view as Map<String, dynamic>),
        ),
      ),
      presets: (json['presets'] as List<dynamic>)
          .map((preset) => BoardPreset.fromJson(preset as Map<String, dynamic>))
          .toList(),
      order: (json['order'] as List<dynamic>).cast<String>(),
      intro: (json['intro'] as List<dynamic>).cast<String>(),
      availableViews: (json['availableViews'] as List<dynamic>).cast<String>(),
      activePreset: json['activePreset'] as String? ?? '',
      viewPreviews:
          (json['viewPreviews'] as Map<String, dynamic>?)?.map(
            (name, url) => MapEntry(name, url as String),
          ) ??
          const {},
    );
  }
}
