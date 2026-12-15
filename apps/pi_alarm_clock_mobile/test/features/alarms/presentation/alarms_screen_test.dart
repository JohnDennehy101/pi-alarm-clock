import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_screen.dart';
import 'package:provider/provider.dart';

import '../../../helpers/haptic_feedback.dart';

const _alarm = Alarm(
  id: 'alarm-1',
  name: 'Wake up',
  time: '07:45',
  enabled: true,
  days: ['monday'],
  sonos: SonosSettings(
    target: SonosTarget(type: 'group', id: 'group-1'),
    source: AudioSource(
      type: 'radio',
      uri: 'http://example.com/r1',
      name: 'Radio 1',
    ),
    volume: 40,
    gradualVolume: false,
    volumeDuration: 0,
  ),
  hue: HueSettings(
    enabled: false,
    lightIds: [],
    startBrightness: 0,
    brightness: 50,
    gradualBrightness: false,
    brightnessDuration: 0,
  ),
  kasa: KasaSettings(enabled: false, plugIds: []),
  chromecast: ChromecastSettings(
    enabled: false,
    deviceId: '',
    displayOffsetMinutes: 0,
    displayDurationMinutes: 0,
    boardTimeline: '',
    boardIntro: '',
  ),
);

/// Fake [AlarmApi] with the alarm list and the last update
/// dispatched, so the tests assert what a toggle dispatches and how
/// the list settles on the acknowledged alarm.
class _FakeAlarmApi implements AlarmApi {
  _FakeAlarmApi(this.alarms);

  List<Alarm> alarms;

  Alarm? lastUpdated;

  @override
  Future<List<Alarm>> getAlarms() => Future.value(alarms);

  @override
  Future<Alarm> updateAlarm(Alarm alarm) async {
    lastUpdated = alarm;
    return alarm;
  }

  @override
  Future<Alarm> createAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

Future<void> _pumpScreen(WidgetTester tester, _FakeAlarmApi api) async {
  final controller = AlarmController(AlarmRepository(api: api));
  await controller.load();

  await tester.pumpWidget(
    ChangeNotifierProvider<AlarmController>.value(
      value: controller,
      child: const MaterialApp(home: AlarmsScreen()),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    'toggling an alarm gives haptic feedback and dispatches the new state',
    (tester) async {
      final api = _FakeAlarmApi([_alarm]);
      await _pumpScreen(tester, api);

      final haptics = recordHapticFeedback(tester);

      await tester.tap(find.byType(Switch));
      await tester.pumpAndSettle();

      // The toggle dispatches with the new enabled state, and the
      // list settles on the acknowledged alarm.
      expect(api.lastUpdated?.enabled, isFalse);
      expect(tester.widget<Switch>(find.byType(Switch)).value, isFalse);

      // The haptic fires as the toggle dispatches.
      expect(haptics, ['HapticFeedbackType.selectionClick']);
    },
  );

  testWidgets('a failing toggle shows the error as a snackbar', (tester) async {
    final controller = AlarmController(
      AlarmRepository(api: _FailingAlarmApi()),
    );
    await controller.load();

    await tester.pumpWidget(
      ChangeNotifierProvider<AlarmController>.value(
        value: controller,
        child: const MaterialApp(home: AlarmsScreen()),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byType(Switch));
    await tester.pumpAndSettle();

    expect(
      find.descendant(
        of: find.byType(SnackBar),
        matching: find.text('server rejected the update'),
      ),
      findsOneWidget,
    );
  });
}

/// Fake [AlarmApi] whose only exercised call — the update — fails,
/// so the toggle's failure path shows its error snackbar.
class _FailingAlarmApi implements AlarmApi {
  @override
  Future<List<Alarm>> getAlarms() => Future.value([_alarm]);

  @override
  Future<Alarm> updateAlarm(Alarm alarm) =>
      Future.error('server rejected the update');

  @override
  Future<Alarm> createAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}
