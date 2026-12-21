import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/alarm_haptics_card.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

/// A stateful parent holding the haptics value, like the editor
/// does in production: every reported change rebuilds the card.
class _Harness extends StatefulWidget {
  const _Harness({required this.initialHaptics, required this.onChanged});

  final AlarmHaptics initialHaptics;
  final ValueChanged<AlarmHaptics> onChanged;

  @override
  State<_Harness> createState() => _HarnessState();
}

class _HarnessState extends State<_Harness> {
  late AlarmHaptics haptics = widget.initialHaptics;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        body: AlarmHapticsCard(
          haptics: haptics,
          onEnabledChanged: (enabled) {
            final updated = AlarmHaptics(
              enabled: enabled,
              startDelayMinutes: haptics.startDelayMinutes,
            );
            setState(() => haptics = updated);
            widget.onChanged(updated);
          },
          onStartDelayMinutesChanged: (minutes) {
            final updated = AlarmHaptics(
              enabled: haptics.enabled,
              startDelayMinutes: minutes,
            );
            setState(() => haptics = updated);
            widget.onChanged(updated);
          },
        ),
      ),
    );
  }
}

Future<void> _pumpCard(
  WidgetTester tester, {
  required AlarmHaptics haptics,
  required ValueChanged<AlarmHaptics> onChanged,
}) async {
  await tester.pumpWidget(
    _Harness(initialHaptics: haptics, onChanged: onChanged),
  );
  await tester.pumpAndSettle();
}

Finder _delayDropdown() => find.ancestor(
  of: find.text('Start delay (minutes)'),
  matching: find.byType(DropdownButtonFormField<String>),
);

void main() {
  testWidgets('the card renders the override off with no delay', (
    tester,
  ) async {
    await _pumpCard(tester, haptics: AlarmHaptics.defaults, onChanged: (_) {});

    expect(find.text('Haptics'), findsOneWidget);
    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isFalse);
    expect(
      tester
          .widget<DropdownButtonFormField<String>>(_delayDropdown())
          .initialValue,
      '0',
    );
  });

  testWidgets('the card renders a stored override and delay', (tester) async {
    await _pumpCard(
      tester,
      haptics: const AlarmHaptics(enabled: true, startDelayMinutes: 10),
      onChanged: (_) {},
    );

    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isTrue);
    expect(
      tester
          .widget<DropdownButtonFormField<String>>(_delayDropdown())
          .initialValue,
      '10',
    );
  });

  testWidgets('flipping the switch reports the new override', (tester) async {
    AlarmHaptics? reported;
    await _pumpCard(
      tester,
      haptics: const AlarmHaptics(enabled: false, startDelayMinutes: 5),
      onChanged: (haptics) => reported = haptics,
    );

    await tester.tap(find.text('Vibrate when this alarm fires'));
    await tester.pumpAndSettle();

    expect(reported, const AlarmHaptics(enabled: true, startDelayMinutes: 5));
    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isTrue);
  });

  testWidgets('picking a delay option reports the minutes', (tester) async {
    AlarmHaptics? reported;
    await _pumpCard(
      tester,
      haptics: const AlarmHaptics(enabled: true, startDelayMinutes: 0),
      onChanged: (haptics) => reported = haptics,
    );

    await tester.tap(_delayDropdown());
    await tester.pumpAndSettle();
    await tester.tap(find.text('15').last);
    await tester.pumpAndSettle();

    expect(reported, const AlarmHaptics(enabled: true, startDelayMinutes: 15));
  });

  testWidgets('the delay field offers a custom entry for other counts', (
    tester,
  ) async {
    AlarmHaptics? reported;
    await _pumpCard(
      tester,
      haptics: const AlarmHaptics(enabled: true, startDelayMinutes: 0),
      onChanged: (haptics) => reported = haptics,
    );

    await tester.tap(_delayDropdown());
    await tester.pumpAndSettle();
    await tester.tap(find.text('Custom…').last);
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextFormField), '20');
    await tester.pumpAndSettle();

    expect(reported, const AlarmHaptics(enabled: true, startDelayMinutes: 20));
  });
}
