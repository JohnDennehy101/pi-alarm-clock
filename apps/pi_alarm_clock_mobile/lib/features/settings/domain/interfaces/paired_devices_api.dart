import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';

/// The paired-devices endpoints: list the paired devices and revoke
/// one.
abstract interface class PairedDevicesApi {
  Future<List<PairedDevice>> listDevices();

  Future<void> revokeDevice(String id);
}
