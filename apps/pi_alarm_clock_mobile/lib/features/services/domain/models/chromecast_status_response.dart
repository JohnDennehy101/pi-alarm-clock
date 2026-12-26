import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';

/// The full `GET /api/v1/devices/chromecast` response: the service
/// status plus the discovered devices.
class ChromecastStatusResponse {
  const ChromecastStatusResponse({required this.status, required this.devices});

  final ChromecastStatus status;
  final List<ChromecastDevice> devices;

  factory ChromecastStatusResponse.fromJson(Map<String, dynamic> json) {
    return ChromecastStatusResponse(
      status: ChromecastStatus.fromJson(json['status'] as Map<String, dynamic>),
      devices: (json['devices'] as List<dynamic>? ?? [])
          .map(
            (device) =>
                ChromecastDevice.fromJson(device as Map<String, dynamic>),
          )
          .toList(),
    );
  }
}
