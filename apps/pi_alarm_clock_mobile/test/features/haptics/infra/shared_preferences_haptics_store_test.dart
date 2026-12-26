import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/infra/shared_preferences_haptics_store.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late SharedPreferences prefs;
  late SharedPreferencesHapticsStore store;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    prefs = await SharedPreferences.getInstance();
    store = SharedPreferencesHapticsStore(prefs);
  });

  test('defaults to master on and per-alarm opt-in with no delay', () async {
    expect(await store.getMasterEnabled(), isTrue);

    final haptics = await store.getForAlarm('alarm-1');
    expect(haptics, AlarmHaptics.defaults);
    expect(haptics.enabled, isFalse);
    expect(haptics.startDelayMinutes, 0);
  });

  test('a missing alarm lookup returns the defaults', () async {
    await store.setForAlarm(
      'alarm-1',
      const AlarmHaptics(enabled: true, startDelayMinutes: 5),
    );

    // A different alarm with no stored entry reads as defaults...
    expect(await store.getForAlarm('alarm-2'), AlarmHaptics.defaults);

    // ...and the stored alarm is unaffected.
    expect(
      await store.getForAlarm('alarm-1'),
      const AlarmHaptics(enabled: true, startDelayMinutes: 5),
    );
  });

  test(
    'a partially stored entry fills the missing field from defaults',
    () async {
      await prefs.setInt('haptics.alarm.alarm-1.start_delay_minutes', 3);

      final haptics = await store.getForAlarm('alarm-1');
      expect(haptics.enabled, isFalse);
      expect(haptics.startDelayMinutes, 3);
    },
  );

  test('the master switch persists across store instances', () async {
    await store.setMasterEnabled(false);

    // A fresh store over the same preferences reads what the first
    // wrote — the value lives in the backend, not in store memory.
    final reloaded = SharedPreferencesHapticsStore(prefs);
    expect(await reloaded.getMasterEnabled(), isFalse);
    expect(prefs.getBool('haptics.master_enabled'), isFalse);
  });

  test(
    'per-alarm settings persist across store instances and stay isolated',
    () async {
      await store.setForAlarm(
        'alarm-1',
        const AlarmHaptics(enabled: true, startDelayMinutes: 5),
      );

      final reloaded = SharedPreferencesHapticsStore(prefs);
      expect(
        await reloaded.getForAlarm('alarm-1'),
        const AlarmHaptics(enabled: true, startDelayMinutes: 5),
      );
      expect(await reloaded.getForAlarm('alarm-2'), AlarmHaptics.defaults);
      expect(prefs.getBool('haptics.alarm.alarm-1.enabled'), isTrue);
      expect(prefs.getInt('haptics.alarm.alarm-1.start_delay_minutes'), 5);
    },
  );

  test('turning an alarm override back off persists', () async {
    await store.setForAlarm(
      'alarm-1',
      const AlarmHaptics(enabled: true, startDelayMinutes: 5),
    );
    await store.setForAlarm(
      'alarm-1',
      const AlarmHaptics(enabled: false, startDelayMinutes: 5),
    );

    expect(
      await store.getForAlarm('alarm-1'),
      const AlarmHaptics(enabled: false, startDelayMinutes: 5),
    );
  });
}
