import 'package:shared_preferences/shared_preferences.dart';

import 'package:pi_alarm_clock_mobile/features/haptics/domain/interfaces/haptics_preferences_store.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

/// [HapticsPreferencesStore] backed by the platform's shared
/// preferences: one key for the master switch and two per alarm,
/// keyed by alarm ID, so entries for different alarms stay isolated
/// and unset alarms read as defaults.
class SharedPreferencesHapticsStore implements HapticsPreferencesStore {
  SharedPreferencesHapticsStore(this._prefs);

  final SharedPreferences _prefs;

  static const _masterKey = 'haptics.master_enabled';

  static String _enabledKey(String alarmId) => 'haptics.alarm.$alarmId.enabled';

  static String _delayKey(String alarmId) =>
      'haptics.alarm.$alarmId.start_delay_minutes';

  @override
  Future<bool> getMasterEnabled() async => _prefs.getBool(_masterKey) ?? true;

  @override
  Future<void> setMasterEnabled(bool enabled) async {
    await _prefs.setBool(_masterKey, enabled);
  }

  @override
  Future<AlarmHaptics> getForAlarm(String alarmId) async {
    final enabled = _prefs.getBool(_enabledKey(alarmId));
    final delay = _prefs.getInt(_delayKey(alarmId));

    if (enabled == null && delay == null) return AlarmHaptics.defaults;

    return AlarmHaptics(
      enabled: enabled ?? AlarmHaptics.defaults.enabled,
      startDelayMinutes: delay ?? AlarmHaptics.defaults.startDelayMinutes,
    );
  }

  @override
  Future<void> setForAlarm(String alarmId, AlarmHaptics haptics) async {
    await _prefs.setBool(_enabledKey(alarmId), haptics.enabled);
    await _prefs.setInt(_delayKey(alarmId), haptics.startDelayMinutes);
  }
}
