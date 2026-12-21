import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/firing_alarm_panel.dart';
import 'package:provider/provider.dart';

import '../../../../helpers/fake_haptics_preferences_store.dart';
import '../../../../helpers/haptic_feedback.dart';

/// Hosts [FiringAlarmPanel] with mutable per-target state so the
/// tests can drive a stop, a failure, or a success and see the
/// panel update.
class _Harness extends StatefulWidget {
  const _Harness({
    required this.stopTargets,
    required this.hapticsController,
    this.onDispatch,
    this.onMainStop,
  });

  final List<AlarmStopTarget> stopTargets;
  final HapticsController hapticsController;
  final void Function(AlarmStopTarget target)? onDispatch;
  final VoidCallback? onMainStop;

  @override
  State<_Harness> createState() => _HarnessState();
}

class _HarnessState extends State<_Harness> {
  final Set<String> _stopped = {};
  final Map<String, Object> _errors = {};

  void _stop(AlarmStopTarget target) {
    widget.onDispatch?.call(target);
    setState(() => _stopped.add(target.key));
  }

  void fail(AlarmStopTarget target, Object error) {
    setState(() => _errors[target.key] = error);
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        body: ChangeNotifierProvider<HapticsController>.value(
          value: widget.hapticsController,
          child: FiringAlarmPanel(
            onStop: () => widget.onMainStop?.call(),
            stopTargets: widget.stopTargets,
            onStopTarget: _stop,
            isTargetStopping: (target) => false,
            isTargetStopped: (target) => _stopped.contains(target.key),
            targetError: (target) => _errors[target.key],
            alarmName: 'Wake up',
            alarmTime: '07:45',
          ),
        ),
      ),
    );
  }
}

Future<_HarnessState> _pumpHarness(
  WidgetTester tester, {
  required List<AlarmStopTarget> stopTargets,
  void Function(AlarmStopTarget target)? onDispatch,
  VoidCallback? onMainStop,
  HapticsController? hapticsController,
}) async {
  // A tall viewport: the panel renders above a scrolling dashboard
  // in the app, so its content is never height-constrained.
  tester.view.physicalSize = const Size(1000, 2200);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    _Harness(
      stopTargets: stopTargets,
      hapticsController:
          hapticsController ??
          await loadedHapticsController(FakeHapticsPreferencesStore()),
      onDispatch: onDispatch,
      onMainStop: onMainStop,
    ),
  );
  await tester.pump();

  return tester.state<_HarnessState>(find.byType(_Harness));
}

/// Taps the stop button of the row labeled [label].
Future<void> tapRowStop(WidgetTester tester, String label) async {
  final row = find.ancestor(of: find.text(label), matching: find.byType(Row));
  await tester.tap(
    find.descendant(of: row, matching: find.widgetWithText(TextButton, 'Stop')),
  );
  await tester.pump();
}

void main() {
  const audio = AlarmStopTarget(AlarmStopService.audio);
  const sonos = AlarmStopTarget(AlarmStopService.sonos);
  const hue = AlarmStopTarget(AlarmStopService.hue);
  const plug1 = AlarmStopTarget(
    AlarmStopService.kasa,
    plugId: 'plug-1',
    name: 'Christmas lights',
  );
  const plug2 = AlarmStopTarget(
    AlarmStopService.kasa,
    plugId: 'plug-2',
    name: 'Tree lights',
  );
  const chromecast = AlarmStopTarget(AlarmStopService.chromecast);

  const allTargets = [audio, sonos, hue, plug1, plug2, chromecast];

  testWidgets('the stop control is the dominant element: full-width', (
    tester,
  ) async {
    await _pumpHarness(tester, stopTargets: allTargets);

    final stopButton = tester.getRect(
      find.widgetWithText(FilledButton, 'Stop alarm'),
    );

    // Full width of the content area: as wide as the stretched header
    // row above it, and tall enough to hit half asleep.
    final headerRow = tester.getRect(find.byType(Row).first);

    expect(stopButton.width, headerRow.width);
    expect(stopButton.height, greaterThanOrEqualTo(48));
  });

  testWidgets('rows are hidden until the control is expanded', (tester) async {
    await _pumpHarness(tester, stopTargets: allTargets);

    expect(find.text('Stop individual services'), findsOneWidget);
    expect(find.text('Hue lights'), findsNothing);

    await tester.tap(find.text('Stop individual services'));
    await tester.pump();

    expect(find.text('Audio'), findsOneWidget);
    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Hue lights'), findsOneWidget);
    expect(find.text('Christmas lights'), findsOneWidget);
    expect(find.text('Tree lights'), findsOneWidget);
    expect(find.text('Chromecast'), findsOneWidget);
  });

  testWidgets('the expanded rows render the resolved target names', (
    tester,
  ) async {
    const namedTargets = [
      AlarmStopTarget(AlarmStopService.sonos, name: 'Kitchen + Patio'),
      AlarmStopTarget(AlarmStopService.hue, name: 'Hallway + Landing'),
      AlarmStopTarget(
        AlarmStopService.kasa,
        plugId: 'plug-1',
        name: 'Christmas lights',
      ),
      AlarmStopTarget(AlarmStopService.chromecast, name: 'Living room'),
    ];

    await _pumpHarness(tester, stopTargets: namedTargets);
    await tester.tap(find.text('Stop individual services'));
    await tester.pump();

    expect(find.text('Kitchen + Patio'), findsOneWidget);
    expect(find.text('Hallway + Landing'), findsOneWidget);
    expect(find.text('Christmas lights'), findsOneWidget);
    expect(find.text('Living room'), findsOneWidget);

    // Once names resolve, the generic service labels stay out.
    expect(find.text('Sonos'), findsNothing);
    expect(find.text('Hue lights'), findsNothing);
    expect(find.text('Chromecast'), findsNothing);
  });

  testWidgets('a named row still dispatches its own target', (tester) async {
    const namedTargets = [
      AlarmStopTarget(AlarmStopService.sonos, name: 'Kitchen + Patio'),
      AlarmStopTarget(AlarmStopService.hue, name: 'Hallway + Landing'),
      AlarmStopTarget(AlarmStopService.chromecast, name: 'Living room'),
    ];

    final dispatched = <AlarmStopTarget>[];
    await _pumpHarness(
      tester,
      stopTargets: namedTargets,
      onDispatch: dispatched.add,
    );
    await tester.tap(find.text('Stop individual services'));
    await tester.pump();
    await tapRowStop(tester, 'Kitchen + Patio');

    expect(dispatched, [namedTargets.first]);
    expect(find.text('Stopped'), findsOneWidget);
  });

  testWidgets('rows reflect which services the alarm actually enabled', (
    tester,
  ) async {
    // An alarm with audio and a Sonos group only, no Hue, Kasa, or
    // Chromecast.
    await _pumpHarness(tester, stopTargets: const [audio, sonos]);
    await tester.tap(find.text('Stop individual services'));
    await tester.pump();

    expect(find.text('Audio'), findsOneWidget);
    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Hue lights'), findsNothing);
    expect(find.text('Christmas lights'), findsNothing);
    expect(find.text('Tree lights'), findsNothing);
    expect(find.text('Chromecast'), findsNothing);
  });

  testWidgets('stopping one row leaves the other rows untouched', (
    tester,
  ) async {
    final dispatched = <AlarmStopTarget>[];
    await _pumpHarness(
      tester,
      stopTargets: allTargets,
      onDispatch: dispatched.add,
    );
    await tester.tap(find.text('Stop individual services'));
    await tester.pump();

    await tapRowStop(tester, 'Chromecast');

    expect(dispatched, [chromecast]);
    expect(find.text('Stopped'), findsOneWidget);

    // The other rows keep their stop actions available.
    expect(
      find.widgetWithText(TextButton, 'Stop'),
      findsNWidgets(allTargets.length - 1),
    );
  });

  testWidgets('a failing row shows its error and leaves the others usable', (
    tester,
  ) async {
    final dispatched = <AlarmStopTarget>[];
    final harness = await _pumpHarness(
      tester,
      stopTargets: allTargets,
      onDispatch: dispatched.add,
    );
    await tester.tap(find.text('Stop individual services'));
    await tester.pump();

    harness.fail(
      hue,
      const HttpException('API request failed (503): hue unreachable'),
    );
    await tester.pump();

    // The raw exception text stays out of the UI; the mapped
    // sentence shows against the failed row.
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );

    // The failed row keeps its stop action, and the others still work.
    await tapRowStop(tester, 'Audio');
    await tapRowStop(tester, 'Sonos');

    expect(dispatched, [audio, sonos]);
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
  });

  testWidgets(
    'the stop controls give haptic feedback as the stop calls dispatch',
    (tester) async {
      final haptics = recordHapticFeedback(tester);

      var mainStops = 0;
      final dispatched = <AlarmStopTarget>[];
      await _pumpHarness(
        tester,
        stopTargets: allTargets,
        onDispatch: dispatched.add,
        onMainStop: () => mainStops++,
      );

      await tester.tap(find.widgetWithText(FilledButton, 'Stop alarm'));
      await tester.pump();

      expect(mainStops, 1);
      expect(haptics, ['HapticFeedbackType.mediumImpact']);

      await tester.tap(find.text('Stop individual services'));
      await tester.pump();

      await tapRowStop(tester, 'Audio');

      // Every stop control gives the feedback as it dispatches.
      expect(haptics, [
        'HapticFeedbackType.mediumImpact',
        'HapticFeedbackType.mediumImpact',
      ]);
      expect(dispatched, [audio]);
    },
  );

  testWidgets('the master switch on keeps the stop-tap haptic', (tester) async {
    final haptics = recordHapticFeedback(tester);

    final store = FakeHapticsPreferencesStore()..masterEnabled = true;
    var mainStops = 0;
    await _pumpHarness(
      tester,
      stopTargets: allTargets,
      onMainStop: () => mainStops++,
      hapticsController: await loadedHapticsController(store),
    );

    await tester.tap(find.widgetWithText(FilledButton, 'Stop alarm'));
    await tester.pump();

    expect(mainStops, 1);
    expect(haptics, ['HapticFeedbackType.mediumImpact']);
  });

  testWidgets('the master switch off silences the stop-tap haptic', (
    tester,
  ) async {
    final haptics = recordHapticFeedback(tester);

    final store = FakeHapticsPreferencesStore()..masterEnabled = false;
    var mainStops = 0;
    await _pumpHarness(
      tester,
      stopTargets: allTargets,
      onMainStop: () => mainStops++,
      hapticsController: await loadedHapticsController(store),
    );

    await tester.tap(find.widgetWithText(FilledButton, 'Stop alarm'));
    await tester.pump();

    // The stop still dispatches; only the haptic is silenced.
    expect(mainStops, 1);
    expect(haptics, isEmpty);
  });
}
