/// Acknowledged response of `PUT /api/v1/devices/hue/lights/brightness`.
class HueBrightnessResponse {
  const HueBrightnessResponse({
    required this.message,
    required this.brightness,
  });

  final String message;
  final int brightness;

  factory HueBrightnessResponse.fromJson(Map<String, dynamic> json) {
    return HueBrightnessResponse(
      message: json['message'] as String,
      brightness: json['brightness'] as int,
    );
  }
}
