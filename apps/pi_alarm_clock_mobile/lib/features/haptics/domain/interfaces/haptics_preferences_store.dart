import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

/// The device-local haptics preferences: a device-level master switch
/// that gates every haptic on the device, plus per-alarm overrides
/// and start delays keyed by alarm ID. Implementations persist the
/// values on the device; the store itself holds no state, so every
/// read reflects what is stored.
abstract interface class HapticsPreferencesStore {
  /// The device-level master switch. Defaults to on when unset, so
  /// existing key-action haptics keep working until turned off.
  Future<bool> getMasterEnabled();

  Future<void> setMasterEnabled(bool enabled);

  /// The alarm's haptic override and start delay. An alarm with no
  /// stored entry answers [AlarmHaptics.defaults].
  Future<AlarmHaptics> getForAlarm(String alarmId);

  Future<void> setForAlarm(String alarmId, AlarmHaptics haptics);
}
