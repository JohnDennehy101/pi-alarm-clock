import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';

// The spinner animates forever, so these tests advance with fixed
// pumps and never pumpAndSettle while the indicator is on screen.

Future<void> _pumpIndicator(WidgetTester tester, LoadingIndicator indicator) {
  return tester.pumpWidget(MaterialApp(home: Scaffold(body: indicator)));
}

void main() {
  testWidgets('renders the progress spinner', (tester) async {
    await _pumpIndicator(tester, const LoadingIndicator());

    expect(find.byType(CircularProgressIndicator), findsOneWidget);
  });

  testWidgets('shows the message under the spinner', (tester) async {
    await _pumpIndicator(
      tester,
      const LoadingIndicator(message: 'Loading timeline'),
    );

    expect(find.byType(CircularProgressIndicator), findsOneWidget);
    expect(find.text('Loading timeline'), findsOneWidget);
  });

  testWidgets('omits the message when it is null', (tester) async {
    await _pumpIndicator(tester, const LoadingIndicator());

    expect(find.byType(Text), findsNothing);
  });
}
