import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

void main() {
  test('the master switch defaults to on before any load', () {
    final controller = HapticsController(FakeHapticsPreferencesStore());

    expect(controller.masterEnabled, isTrue);
  });

  test('load reads the stored master switch', () async {
    final store = FakeHapticsPreferencesStore()..masterEnabled = false;
    final controller = HapticsController(store);

    await controller.load();

    expect(controller.masterEnabled, isFalse);
  });

  test('setMasterEnabled persists and applies the new value', () async {
    final store = FakeHapticsPreferencesStore();
    final controller = HapticsController(store);

    var notifications = 0;
    controller.addListener(() => notifications++);

    await controller.setMasterEnabled(false);

    expect(store.masterEnabled, isFalse);
    expect(controller.masterEnabled, isFalse);
    expect(notifications, 1);
  });

  test('feedback fires only when the master switch is on', () async {
    final store = FakeHapticsPreferencesStore();
    final controller = HapticsController(store);

    var fired = 0;
    controller.feedback(() => fired++);
    expect(fired, 1);

    await controller.setMasterEnabled(false);

    controller.feedback(() => fired++);
    expect(fired, 1);
  });

  test('hapticsForAlarm answers the stored entry for the alarm', () async {
    final store = FakeHapticsPreferencesStore()
      ..alarms['alarm-1'] = const AlarmHaptics(
        enabled: true,
        startDelayMinutes: 5,
      );
    final controller = HapticsController(store);

    expect(
      await controller.hapticsForAlarm('alarm-1'),
      const AlarmHaptics(enabled: true, startDelayMinutes: 5),
    );
  });

  test(
    'hapticsForAlarm answers the defaults for an alarm with no entry',
    () async {
      final controller = HapticsController(FakeHapticsPreferencesStore());

      expect(
        await controller.hapticsForAlarm('alarm-1'),
        AlarmHaptics.defaults,
      );
    },
  );

  test('hapticsForAlarm caches the store read per alarm', () async {
    final store = FakeHapticsPreferencesStore();
    final controller = HapticsController(store);

    await controller.hapticsForAlarm('alarm-1');
    await controller.hapticsForAlarm('alarm-1');
    await controller.hapticsForAlarm('alarm-2');

    expect(store.getForAlarmCalls, 2);
  });

  test('setHapticsForAlarm persists, applies, and notifies', () async {
    final store = FakeHapticsPreferencesStore();
    final controller = HapticsController(store);

    var notifications = 0;
    controller.addListener(() => notifications++);

    const haptics = AlarmHaptics(enabled: true, startDelayMinutes: 10);
    await controller.setHapticsForAlarm('alarm-1', haptics);

    expect(store.alarms['alarm-1'], haptics);
    expect(notifications, 1);

    // The applied value reads back from the cache without a store hit.
    expect(await controller.hapticsForAlarm('alarm-1'), haptics);
    expect(store.getForAlarmCalls, 0);
  });
}
