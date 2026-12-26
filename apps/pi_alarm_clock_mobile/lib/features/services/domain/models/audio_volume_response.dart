/// Acknowledged response of the audio volume read and update
/// (`GET`/`PUT /api/v1/audio/volume`).
class AudioVolumeResponse {
  const AudioVolumeResponse({required this.volume});

  final int volume;

  factory AudioVolumeResponse.fromJson(Map<String, dynamic> json) {
    return AudioVolumeResponse(volume: json['volume'] as int);
  }
}
