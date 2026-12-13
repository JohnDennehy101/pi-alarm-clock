/// Acknowledged response of `PUT /api/v1/devices/sonos/groups/{id}/volume`.
class SonosGroupVolumeResponse {
  const SonosGroupVolumeResponse({required this.message, required this.volume});

  final String message;
  final int volume;

  factory SonosGroupVolumeResponse.fromJson(Map<String, dynamic> json) {
    return SonosGroupVolumeResponse(
      message: json['message'] as String,
      volume: json['volume'] as int,
    );
  }
}
