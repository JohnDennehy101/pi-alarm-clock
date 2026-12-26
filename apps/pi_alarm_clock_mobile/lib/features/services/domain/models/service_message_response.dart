/// The `message`-only response shared by the server's action
/// endpoints (Sonos play/stop/radio, Hue on/off, audio play/stop).
class ServiceMessageResponse {
  const ServiceMessageResponse({required this.message});

  final String message;

  factory ServiceMessageResponse.fromJson(Map<String, dynamic> json) {
    return ServiceMessageResponse(message: json['message'] as String);
  }
}
