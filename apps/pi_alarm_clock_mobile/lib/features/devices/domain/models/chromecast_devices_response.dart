import 'chromecast_device.dart';

/// The `devices` array of the server's `GET /api/v1/devices/chromecast`
/// response; the sibling `status` object is not modeled here.
class ChromecastDevicesResponse {
  const ChromecastDevicesResponse({required this.devices});

  final List<ChromecastDevice> devices;

  factory ChromecastDevicesResponse.fromJson(Map<String, dynamic> json) {
    return ChromecastDevicesResponse(
      devices: (json['devices'] as List<dynamic>? ?? [])
          .map(
            (item) => ChromecastDevice.fromJson(item as Map<String, dynamic>),
          )
          .toList(),
    );
  }
}
