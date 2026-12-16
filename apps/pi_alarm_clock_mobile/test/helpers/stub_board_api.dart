import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

/// A [BoardApi] whose every endpoint throws [UnimplementedError], for
/// tests that construct a controller needing a board API but do not
/// exercise the board endpoints. Subclass and override only the
/// endpoints the test drives.
class StubBoardApi implements BoardApi {
  @override
  Future<BoardTimelineResponse> getTimeline() => throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) => throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views) =>
      throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) =>
      throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro) =>
      throw UnimplementedError();

  @override
  Future<BoardPresetListResponse> listPresets() => throw UnimplementedError();

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) => throw UnimplementedError();

  @override
  Future<BoardPreset> getPreset(String name) => throw UnimplementedError();

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) => throw UnimplementedError();

  @override
  Future<void> deletePreset(String name) => throw UnimplementedError();
}
