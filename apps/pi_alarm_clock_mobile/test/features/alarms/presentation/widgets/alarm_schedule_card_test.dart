import 'dart:ui' show Tristate;

import 'package:flutter/material.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/alarm_schedule_card.dart';

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

AlarmScheduleCard card({
  Set<String> selectedDays = const {'monday'},
  required ValueChanged<String> onDayToggle,
}) {
  return AlarmScheduleCard(
    isOneOff: false,
    selectedDays: selectedDays,
    date: null,
    scheduleDescription: 'Mondays',
    onToggleOneOff: (_) {},
    onDayToggle: onDayToggle,
    onDateTap: () {},
  );
}

void main() {
  testWidgets('every day circle meets the 48dp minimum tap target', (
    tester,
  ) async {
    await tester.pumpWidget(wrap(card(onDayToggle: (_) {})));

    // The circles are the InkWells wrapping the day circles' visual
    // containers; the segmented control's segments are also InkWells.
    final circles = find.ancestor(
      of: find.byType(AnimatedContainer),
      matching: find.byType(InkWell),
    );
    expect(circles, findsNWidgets(7));
    for (final element in circles.evaluate()) {
      final size = tester.getSize(find.byWidget(element.widget));
      expect(size.width, greaterThanOrEqualTo(48));
      expect(size.height, greaterThanOrEqualTo(48));
    }
  });

  testWidgets('the day row fits a narrow phone with 48dp targets', (
    tester,
  ) async {
    // A 360dp phone minus the form's and the card's padding leaves
    // 296dp — narrower than seven 48dp boxes. Overflow during pump
    // fails the test on its own.
    tester.view.physicalSize = const Size(360, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Padding(
            padding: const EdgeInsets.all(16),
            child: card(onDayToggle: (_) {}),
          ),
        ),
      ),
    );

    final circles = find.ancestor(
      of: find.byType(AnimatedContainer),
      matching: find.byType(InkWell),
    );
    expect(circles, findsNWidgets(7));
    for (final element in circles.evaluate()) {
      final size = tester.getSize(find.byWidget(element.widget));
      expect(size.width, greaterThanOrEqualTo(48));
      expect(size.height, greaterThanOrEqualTo(48));
    }
  });

  testWidgets(
    'every day circle names its weekday in full and flags its state',
    (tester) async {
      final semantics = tester.ensureSemantics();
      await tester.pumpWidget(
        wrap(card(selectedDays: {'monday'}, onDayToggle: (_) {})),
      );

      // The single-letter labels are ambiguous to a screen reader;
      // each circle's semantics label names the full weekday (the
      // visible letter joins it on the node), and the selection rides
      // on a semantics flag, not color alone.
      final mondayFinder = find.bySemanticsLabel(RegExp(r'^monday'));
      expect(mondayFinder, findsOneWidget);
      expect(find.bySemanticsLabel(RegExp(r'^sunday')), findsOneWidget);

      final mondayData = tester.getSemantics(mondayFinder).getSemanticsData();
      expect(mondayData.flagsCollection.isSelected, Tristate.isTrue);
      expect(mondayData.flagsCollection.isButton, isTrue);
      expect(mondayData.hasAction(SemanticsAction.tap), isTrue);

      final tuesdayData = tester
          .getSemantics(find.bySemanticsLabel(RegExp(r'^tuesday')))
          .getSemanticsData();
      // Unselected circles carry the selected state with an explicit
      // false, so the toggle's state is announced, not implied.
      expect(tuesdayData.flagsCollection.isSelected, Tristate.isFalse);
      semantics.dispose();
    },
  );

  testWidgets('tapping a day circle dispatches that weekday', (tester) async {
    final toggled = <String>[];
    final semantics = tester.ensureSemantics();
    await tester.pumpWidget(wrap(card(onDayToggle: toggled.add)));

    await tester.tap(find.bySemanticsLabel(RegExp(r'^wednesday')));
    await tester.pumpAndSettle();

    expect(toggled, ['wednesday']);
    semantics.dispose();
  });
}
