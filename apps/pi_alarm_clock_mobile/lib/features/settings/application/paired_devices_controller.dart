import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:pi_alarm_clock_mobile/services/api/unauthorized_exception.dart';

/// Holds the paired devices' latest acknowledged state and the last
/// load and revoke errors. A revoke settles by re-reading the
/// device list, so the section always reflects the server's state
/// after one. [readOwnDeviceId] resolves the id of the device the
/// app itself is running on, used to warn before revoking it.
/// [onUnauthorized] runs when the server rejects the stored device
/// token with a 401 — for example after revoking the device the app
/// itself runs on — so the app can clear the dead session and route
/// back to the pairing gate.
class PairedDevicesController extends ChangeNotifier {
  PairedDevicesController(
    this._api,
    this._readOwnDeviceId, {
    this.onUnauthorized,
  });

  final PairedDevicesApi _api;
  final Future<String?> Function() _readOwnDeviceId;

  /// Invoked on a 401 from the server. When null, a 401 falls back
  /// to the inline error.
  final Future<void> Function()? onUnauthorized;

  List<PairedDevice> _devices = const [];
  String? _ownDeviceId;
  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from a load or revoke, shown inline.
  Object? _actionError;

  List<PairedDevice> get devices => _devices;

  /// The id of the device the app itself is running on, or null
  /// when it is not known (for example, paired before the app
  /// recorded device ids).
  String? get ownDeviceId => _ownDeviceId;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from a load or revoke, if any.
  Object? get actionError => _actionError;

  /// Clears the last load error, dismissing its inline error line.
  void dismissError() {
    if (_error == null) return;

    _error = null;
    notifyListeners();
  }

  /// Clears the last action error, dismissing its inline error line.
  void dismissActionError() {
    if (_actionError == null) return;

    _actionError = null;
    notifyListeners();
  }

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
      if (await _handleUnauthorized(error)) return;
      _error = error;
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Revoke a device and settle on the refreshed device list.
  /// Returns true when the caller should confirm the revoke: the
  /// server acknowledged it, or a 401 ended the session and the app
  /// is on its way to pairing — the caller explains the sign-out.
  /// Any other failure returns false with the error left inline.
  Future<bool> revoke(String id) async {
    try {
      await _api.revokeDevice(id);
      _devices = await _api.listDevices();
      _actionError = null;

      notifyListeners();
      return true;
    } catch (error) {
      if (await _handleUnauthorized(error)) return true;

      _actionError = error;

      notifyListeners();
      return false;
    }
  }

  /// Routes a 401 to [onUnauthorized] and reports whether the call
  /// should stop, leaving state for the pairing screen to replace.
  /// Any other error returns false so the caller shows it inline.
  Future<bool> _handleUnauthorized(Object error) async {
    if (error is! UnauthorizedException || onUnauthorized == null) {
      return false;
    }

    _isLoading = false;

    await onUnauthorized!();

    return true;
  }
}
