import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

/// Typed calls for the server's board timeline endpoints: the
/// timeline state, per-view settings, order, intro, and the named
/// presets.
abstract interface class BoardApi {
  Future<BoardTimelineResponse> getTimeline();

  /// Update one view's timing. At least one field must be given.
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  });

  /// Set the timeline order to an explicit list of view names.
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views);

  /// Set the timeline order to a named preset.
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName);

  /// Replace the intro lines; an empty list clears them.
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro);

  Future<BoardPresetListResponse> listPresets();

  Future<BoardPreset> createPreset(String name, List<String> order);

  Future<BoardPreset> getPreset(String name);

  Future<BoardPreset> updatePreset(String name, List<String> order);

  Future<void> deletePreset(String name);
}
