import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';

/// Response of `GET /api/v1/board/timeline/presets`.
class BoardPresetListResponse {
  const BoardPresetListResponse({required this.presets});

  final List<BoardPreset> presets;

  factory BoardPresetListResponse.fromJson(Map<String, dynamic> json) {
    return BoardPresetListResponse(
      presets: (json['presets'] as List<dynamic>)
          .map((preset) => BoardPreset.fromJson(preset as Map<String, dynamic>))
          .toList(),
    );
  }
}
