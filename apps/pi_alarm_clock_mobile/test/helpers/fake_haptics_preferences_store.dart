import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/interfaces/haptics_preferences_store.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

/// A hand-written [HapticsPreferencesStore] fake with mutable state,
/// so a test decides the master switch and the per-alarm entries.
class FakeHapticsPreferencesStore implements HapticsPreferencesStore {
  bool masterEnabled = true;

  final Map<String, AlarmHaptics> alarms = {};

  /// How many times [getForAlarm] ran, so a test can assert the
  /// controller's cache spares the store repeat reads.
  int getForAlarmCalls = 0;

  @override
  Future<bool> getMasterEnabled() => Future.value(masterEnabled);

  @override
  Future<void> setMasterEnabled(bool enabled) async {
    masterEnabled = enabled;
  }

  @override
  Future<AlarmHaptics> getForAlarm(String alarmId) {
    getForAlarmCalls++;
    return Future.value(alarms[alarmId] ?? AlarmHaptics.defaults);
  }

  @override
  Future<void> setForAlarm(String alarmId, AlarmHaptics haptics) async {
    alarms[alarmId] = haptics;
  }
}

/// A [HapticsController] over [store], already loaded so its master
/// switch reads the fake's value from the first frame.
Future<HapticsController> loadedHapticsController(
  FakeHapticsPreferencesStore store,
) async {
  final controller = HapticsController(store);
  await controller.load();
  return controller;
}
