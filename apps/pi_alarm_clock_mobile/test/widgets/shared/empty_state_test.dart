import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';

Future<void> _pumpEmpty(WidgetTester tester, EmptyState empty) {
  return tester.pumpWidget(MaterialApp(home: Scaffold(body: empty)));
}

void main() {
  testWidgets('renders the message in place of the list', (tester) async {
    await _pumpEmpty(tester, const EmptyState(message: 'No presets saved yet'));

    expect(find.text('No presets saved yet'), findsOneWidget);
  });

  testWidgets('renders an icon above the message', (tester) async {
    await _pumpEmpty(tester, const EmptyState(message: 'No presets saved yet'));

    expect(find.byIcon(Icons.inbox_outlined), findsOneWidget);
  });

  testWidgets('accepts a custom icon', (tester) async {
    await _pumpEmpty(
      tester,
      const EmptyState(
        message: 'No paired devices',
        icon: Icons.devices_outlined,
      ),
    );

    expect(find.byIcon(Icons.devices_outlined), findsOneWidget);
  });
}
