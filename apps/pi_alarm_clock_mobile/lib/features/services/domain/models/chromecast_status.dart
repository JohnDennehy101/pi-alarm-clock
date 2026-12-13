/// The Chromecast service's state from the `status` object of
/// `GET /api/v1/devices/chromecast`.
class ChromecastStatus {
  const ChromecastStatus({
    required this.available,
    required this.connected,
    this.selectedDeviceId,
    this.error,
  });

  final bool available;
  final bool connected;
  final String? selectedDeviceId;
  final String? error;

  factory ChromecastStatus.fromJson(Map<String, dynamic> json) {
    return ChromecastStatus(
      available: json['available'] as bool,
      connected: json['connected'] as bool,
      selectedDeviceId: json['selectedDeviceId'] as String?,
      error: json['error'] as String?,
    );
  }
}
