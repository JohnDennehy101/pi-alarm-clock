/// A discovered Chromecast, mirroring the server's device entry from
/// `GET /api/v1/devices/chromecast`. `id` is the device id alarms
/// reference in `chromecast.deviceId`.
class ChromecastDevice {
  const ChromecastDevice({
    required this.id,
    required this.name,
    required this.ip,
    required this.port,
  });

  final String id;
  final String name;
  final String ip;
  final int port;

  factory ChromecastDevice.fromJson(Map<String, dynamic> json) {
    return ChromecastDevice(
      id: json['id'] as String,
      name: json['name'] as String,
      ip: json['ip'] as String,
      port: json['port'] as int,
    );
  }
}
