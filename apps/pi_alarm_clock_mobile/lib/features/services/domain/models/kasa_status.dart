/// The Kasa service's state from `GET /api/v1/devices/kasa`,
/// mirroring the server's KasaStatus (no bridge-like field).
class KasaStatus {
  const KasaStatus({
    required this.available,
    required this.connected,
    this.error,
  });

  final bool available;
  final bool connected;
  final String? error;

  factory KasaStatus.fromJson(Map<String, dynamic> json) {
    return KasaStatus(
      available: json['available'] as bool,
      connected: json['connected'] as bool,
      error: json['error'] as String?,
    );
  }
}
