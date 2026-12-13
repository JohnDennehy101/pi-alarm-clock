/// Response of `POST /api/v1/devices/chromecast/stop`; `deviceId` is
/// the device that was stopped, which may be the server's selected
/// device when the request named none.
class ChromecastStopResponse {
  const ChromecastStopResponse({required this.message, required this.deviceId});

  final String message;
  final String deviceId;

  factory ChromecastStopResponse.fromJson(Map<String, dynamic> json) {
    return ChromecastStopResponse(
      message: json['message'] as String,
      deviceId: json['deviceId'] as String,
    );
  }
}
