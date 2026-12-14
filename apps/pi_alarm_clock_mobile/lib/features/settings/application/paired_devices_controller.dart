import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';

/// Holds the paired devices' latest acknowledged state and the last
/// load and revoke errors. A revoke settles by re-reading the
/// device list, so the section always reflects the server's state
/// after one. [readOwnDeviceId] resolves the id of the device the
/// app itself is running on, used to warn before revoking it.
class PairedDevicesController extends ChangeNotifier {
  PairedDevicesController(this._api, this._readOwnDeviceId);

  final PairedDevicesApi _api;
  final Future<String?> Function() _readOwnDeviceId;

  List<PairedDevice> _devices = const [];
  String? _ownDeviceId;
  bool _isLoading = false;
  String? _error;

  /// The last error from a load or revoke, shown inline.
  String? _actionError;

  List<PairedDevice> get devices => _devices;

  /// The id of the device the app itself is running on, or null
  /// when it is not known (for example, paired before the app
  /// recorded device ids).
  String? get ownDeviceId => _ownDeviceId;

  bool get isLoading => _isLoading;

  String? get error => _error;

  /// The last error from a load or revoke, if any.
  String? get actionError => _actionError;

  bool isOwnDevice(PairedDevice device) => device.id == _ownDeviceId;

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      _devices = await _api.listDevices();
      _ownDeviceId = await _readOwnDeviceId();
    } catch (error) {
      _error = error.toString();
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Revoke a device and settle on the refreshed device list.
  Future<void> revoke(String id) async {
    try {
      await _api.revokeDevice(id);
      _devices = await _api.listDevices();
      _actionError = null;
    } catch (error) {
      _actionError = error.toString();
    }

    notifyListeners();
  }
}
