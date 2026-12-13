/// Response of the Kasa plug on/off endpoints; `plugId` echoes the
/// plug the server switched.
class KasaSwitchResponse {
  const KasaSwitchResponse({required this.message, required this.plugId});

  final String message;
  final String plugId;

  factory KasaSwitchResponse.fromJson(Map<String, dynamic> json) {
    return KasaSwitchResponse(
      message: json['message'] as String,
      plugId: json['plugId'] as String,
    );
  }
}
