/// Response of `POST /api/v1/devices/chromecast/display`.
/// `sessionStart` is empty when the server had no session start to
/// anchor the board to.
class ChromecastDisplayResponse {
  const ChromecastDisplayResponse({
    required this.message,
    required this.deviceId,
    required this.windowMinutes,
    required this.sessionStart,
  });

  final String message;
  final String deviceId;
  final int windowMinutes;
  final String sessionStart;

  factory ChromecastDisplayResponse.fromJson(Map<String, dynamic> json) {
    return ChromecastDisplayResponse(
      message: json['message'] as String,
      deviceId: json['deviceId'] as String,
      windowMinutes: json['windowMinutes'] as int,
      sessionStart: json['sessionStart'] as String? ?? '',
    );
  }
}
