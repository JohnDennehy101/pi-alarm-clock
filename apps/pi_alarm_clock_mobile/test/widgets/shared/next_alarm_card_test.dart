import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/next_alarm_card.dart';

Future<void> _pumpCard(WidgetTester tester, NextAlarmCard card) async {
  await tester.pumpWidget(MaterialApp(home: Scaffold(body: card)));
}

void main() {
  group('with an upcoming alarm', () {
    testWidgets('renders the time and every provided label', (tester) async {
      await _pumpCard(
        tester,
        const NextAlarmCard(
          time: '07:30',
          name: 'Wake up',
          dayLabel: 'Monday',
          dateLabel: 'Dec 1',
          scheduleLabel: 'Every weekday',
        ),
      );

      expect(find.text('NEXT ALARM'), findsOneWidget);
      expect(find.text('07:30'), findsOneWidget);
      expect(find.text('Wake up'), findsOneWidget);
      expect(find.text('Monday'), findsOneWidget);
      expect(find.text('Dec 1'), findsOneWidget);
      expect(find.text('Every weekday'), findsOneWidget);
      expect(find.byIcon(Icons.alarm), findsOneWidget);
    });

    testWidgets('omits optional labels when null', (tester) async {
      await _pumpCard(tester, const NextAlarmCard(time: '07:30'));

      expect(find.text('07:30'), findsOneWidget);
      expect(find.text('NEXT ALARM'), findsOneWidget);
      expect(find.text('Wake up'), findsNothing);
      expect(find.text('Monday'), findsNothing);
    });
  });

  group('without an upcoming alarm', () {
    testWidgets('renders the empty state', (tester) async {
      await _pumpCard(tester, const NextAlarmCard());

      expect(find.text('No upcoming alarms'), findsOneWidget);
      expect(find.text('Create an alarm to get started.'), findsOneWidget);
      expect(find.byIcon(Icons.alarm_off), findsOneWidget);
      expect(find.text('07:30'), findsNothing);
    });
  });

  group('tap behavior', () {
    testWidgets('dispatches onTap and shows the footer when onTap is set', (
      tester,
    ) async {
      var tapped = 0;
      await _pumpCard(
        tester,
        NextAlarmCard(time: '07:30', onTap: () => tapped++),
      );

      expect(find.text('View all alarms'), findsOneWidget);
      await tester.tap(find.text('07:30'));
      expect(tapped, 1);
    });

    testWidgets('is not tappable and hides the footer when onTap is null', (
      tester,
    ) async {
      await _pumpCard(tester, const NextAlarmCard(time: '07:30'));

      expect(find.text('View all alarms'), findsNothing);
      final inkWell = tester.widget<InkWell>(find.byType(InkWell));
      expect(inkWell.onTap, isNull);
    });
  });
}
