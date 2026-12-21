import 'package:flutter/widgets.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/haptics/domain/interfaces/haptics_preferences_store.dart';

/// The device's haptics state: the master switch that gates every
/// haptic on the device, held in memory for synchronous reads at call
/// sites and persisted through the store on change.
class HapticsController extends ChangeNotifier {
  HapticsController(this._store);

  final HapticsPreferencesStore _store;

  /// The master switch's current value; on until [load] reads the
  /// stored value, matching the store's own default.
  bool _masterEnabled = true;

  bool get masterEnabled => _masterEnabled;

  /// Reads the stored master switch into memory; call once at
  /// startup before the first frame, so no haptic fires against the
  /// unset default.
  Future<void> load() async {
    _masterEnabled = await _store.getMasterEnabled();
    notifyListeners();
  }

  /// Persists a new master switch value and applies it once the
  /// store acknowledges the write.
  Future<void> setMasterEnabled(bool enabled) async {
    await _store.setMasterEnabled(enabled);
    _masterEnabled = enabled;
    notifyListeners();
  }

  /// Fires [feedback] only when the master switch is on — the single
  /// gate every haptic call site passes through.
  void feedback(VoidCallback feedback) {
    if (_masterEnabled) feedback();
  }
}

/// Fires [feedback] through the device's master haptics switch — the
/// one gate every haptic call site passes through, so turning the
/// master off silences the whole device.
extension HapticContext on BuildContext {
  void haptic(VoidCallback feedback) =>
      read<HapticsController>().feedback(feedback);
}
