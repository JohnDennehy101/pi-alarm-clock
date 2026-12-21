import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_screen.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/alarm_list_item.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';
import '../../../helpers/haptic_feedback.dart';

const _alarm = Alarm(
  id: 'alarm-1',
  name: 'Wake up',
  time: '07:45',
  enabled: true,
  days: ['monday'],
  sonos: SonosSettings(
    enabled: true,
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

/// Fake [AlarmApi] with the alarm list, the last update and delete
/// dispatched, and a delete failure slot, so the tests assert what a
/// toggle and a delete dispatch and how the list settles on the
/// acknowledged response.
class _FakeAlarmApi implements AlarmApi {
  _FakeAlarmApi(this.alarms);

  List<Alarm> alarms;

  Alarm? lastUpdated;

  Object? deleteError;
  int deleteCalls = 0;
  String? lastDeletedId;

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
  Future<void> deleteAlarm(String id) {
    deleteCalls++;
    lastDeletedId = id;
    if (deleteError != null) return Future.error(deleteError!);
    return Future.value();
  }
}

/// Opens an alarm item's overflow menu and settles it.
Future<void> _openAlarmOverflow(WidgetTester tester) async {
  await tester.tap(find.byIcon(Icons.more_vert));
  await tester.pumpAndSettle();
}

/// Opens the alarm item's overflow menu and chooses its delete item,
/// settling the confirmation dialog.
Future<void> _tapAlarmDelete(WidgetTester tester) async {
  await _openAlarmOverflow(tester);
  await tester.tap(find.text('Delete alarm'));
  await tester.pumpAndSettle();
}

Future<void> _pumpScreen(WidgetTester tester, _FakeAlarmApi api) async {
  final controller = AlarmController(AlarmRepository(api: api));
  await controller.load();

  await tester.pumpWidget(
    ChangeNotifierProvider<AlarmController>.value(
      value: controller,
      child: ChangeNotifierProvider<HapticsController>(
        create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        child: const MaterialApp(home: AlarmsScreen()),
      ),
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

  testWidgets(
    'the row shows no standalone delete icon; the overflow menu offers '
    'delete',
    (tester) async {
      final api = _FakeAlarmApi([_alarm]);
      await _pumpScreen(tester, api);

      expect(find.byIcon(Icons.delete), findsNothing);

      await _openAlarmOverflow(tester);

      final deleteItem = find.text('Delete alarm');
      expect(deleteItem, findsOneWidget);

      // The menu opens below the button instead of covering it.
      expect(
        tester.getRect(deleteItem).top,
        greaterThanOrEqualTo(
          tester.getRect(find.byIcon(Icons.more_vert)).bottom,
        ),
      );
    },
  );

  testWidgets(
    'deleting an alarm asks confirmation naming the alarm; confirming sends '
    'the delete and removes the alarm from the list',
    (tester) async {
      final api = _FakeAlarmApi([_alarm]);
      await _pumpScreen(tester, api);

      await _tapAlarmDelete(tester);

      // The dialog names the alarm before any delete call is made.
      expect(find.text('Delete alarm "Wake up"?'), findsOneWidget);
      expect(api.deleteCalls, 0);

      await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
      await tester.pumpAndSettle();

      // The acknowledged delete removes the alarm from the list.
      expect(api.deleteCalls, 1);
      expect(api.lastDeletedId, 'alarm-1');
      expect(find.text('Wake up'), findsNothing);
    },
  );

  testWidgets('cancelling the delete confirmation sends no request', (
    tester,
  ) async {
    final api = _FakeAlarmApi([_alarm]);
    await _pumpScreen(tester, api);

    await _tapAlarmDelete(tester);

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 0);
    expect(
      find.descendant(
        of: find.byType(AlarmListItem),
        matching: find.text('Wake up'),
      ),
      findsOneWidget,
    );
  });

  testWidgets('a failing delete shows the error as a snackbar', (tester) async {
    final api = _FakeAlarmApi([_alarm])
      ..deleteError = 'server rejected the delete';
    await _pumpScreen(tester, api);

    await _tapAlarmDelete(tester);
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(
      find.descendant(
        of: find.byType(SnackBar),
        matching: find.text('server rejected the delete'),
      ),
      findsOneWidget,
    );

    // The alarm stays in the list when the delete fails.
    expect(
      find.descendant(
        of: find.byType(AlarmListItem),
        matching: find.text('Wake up'),
      ),
      findsOneWidget,
    );
  });

  testWidgets(
    'first entry shows the load in flight with no error state, then the '
    'alarms once the load completes',
    (tester) async {
      // The startup gate triggers the load once the server is
      // configured, so the view can appear while the request is
      // still in flight.
      final api = _FirstEntryAlarmApi()..gate = Completer();
      final controller = AlarmController(AlarmRepository(api: api));
      controller.load();

      await tester.pumpWidget(
        ChangeNotifierProvider<AlarmController>.value(
          value: controller,
          child: ChangeNotifierProvider<HapticsController>(
            create: (_) => HapticsController(FakeHapticsPreferencesStore()),
            child: const MaterialApp(home: AlarmsScreen()),
          ),
        ),
      );

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.text('Could not load alarms.'), findsNothing);

      api.gate!.complete([_alarm]);
      await tester.pumpAndSettle();

      expect(
        find.descendant(
          of: find.byType(AlarmListItem),
          matching: find.text('Wake up'),
        ),
        findsOneWidget,
      );
      expect(find.text('Could not load alarms.'), findsNothing);
    },
  );

  testWidgets(
    'a genuinely failing load shows the error state whose retry loads '
    'the alarms',
    (tester) async {
      final api = _FirstEntryAlarmApi()..failFirstLoad = true;
      final controller = AlarmController(AlarmRepository(api: api));

      await tester.pumpWidget(
        ChangeNotifierProvider<AlarmController>.value(
          value: controller,
          child: ChangeNotifierProvider<HapticsController>(
            create: (_) => HapticsController(FakeHapticsPreferencesStore()),
            child: const MaterialApp(home: AlarmsScreen()),
          ),
        ),
      );

      controller.load();
      await tester.pumpAndSettle();

      expect(api.getAlarmsCalls, 1);
      expect(find.text('Could not load alarms.'), findsOneWidget);
      expect(find.byType(AlarmListItem), findsNothing);

      await tester.tap(find.widgetWithText(FilledButton, 'Retry'));
      await tester.pumpAndSettle();

      expect(api.getAlarmsCalls, 2);
      expect(
        find.descendant(
          of: find.byType(AlarmListItem),
          matching: find.text('Wake up'),
        ),
        findsOneWidget,
      );
      expect(find.text('Could not load alarms.'), findsNothing);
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
        child: ChangeNotifierProvider<HapticsController>(
          create: (_) => HapticsController(FakeHapticsPreferencesStore()),
          child: const MaterialApp(home: AlarmsScreen()),
        ),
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

/// Fake [AlarmApi] for the first-entry tests. A [gate] future holds
/// [getAlarms] pending until the test completes it, so a load can be
/// observed mid-flight; [failFirstLoad] makes the first load fail and
/// later loads (a retry) succeed.
class _FirstEntryAlarmApi implements AlarmApi {
  Completer<List<Alarm>>? gate;
  bool failFirstLoad = false;

  int getAlarmsCalls = 0;

  @override
  Future<List<Alarm>> getAlarms() {
    getAlarmsCalls++;
    if (gate != null) return gate!.future;
    if (failFirstLoad && getAlarmsCalls == 1) {
      return Future.error('server unreachable');
    }
    return Future.value([_alarm]);
  }

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<Alarm> createAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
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
