import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

/// Typed calls for the server's board timeline endpoints: the
/// timeline state, preset activation, and the named presets. The
/// global per-view timing and intro endpoints stay on the server for
/// compatibility, but the app no longer calls them.
abstract interface class BoardApi {
  Future<BoardTimelineResponse> getTimeline();

  /// Set the timeline order to a named preset.
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName);

  Future<BoardPresetListResponse> listPresets();

  /// Creates a preset from an ordered segment list; each segment is
  /// posted through the server's view expression grammar.
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  );

  Future<BoardPreset> getPreset(String name);

  /// Saves an ordered segment list into an existing preset.
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  );

  Future<void> deletePreset(String name);
}
