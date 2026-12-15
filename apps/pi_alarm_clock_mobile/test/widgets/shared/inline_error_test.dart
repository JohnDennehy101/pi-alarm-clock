import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';

Future<void> _pumpError(WidgetTester tester, InlineError error) async {
  await tester.pumpWidget(MaterialApp(home: Scaffold(body: error)));
}

void main() {
  testWidgets('renders the message', (tester) async {
    await _pumpError(
      tester,
      const InlineError(message: 'Could not reach the server'),
    );

    expect(find.text('Could not reach the server'), findsOneWidget);
  });

  group('retry', () {
    testWidgets('shows Retry and dispatches the callback when tapped', (
      tester,
    ) async {
      var retried = 0;
      await _pumpError(
        tester,
        InlineError(message: 'Load failed', onRetry: () => retried++),
      );

      await tester.tap(find.text('Retry'));
      expect(retried, 1);
    });

    testWidgets('omits Retry when onRetry is null', (tester) async {
      await _pumpError(tester, const InlineError(message: 'Load failed'));

      expect(find.text('Retry'), findsNothing);
    });
  });

  group('dismiss', () {
    testWidgets('shows the dismiss affordance and dispatches when tapped', (
      tester,
    ) async {
      var dismissed = 0;
      await _pumpError(
        tester,
        InlineError(message: 'Load failed', onDismiss: () => dismissed++),
      );

      await tester.tap(find.byTooltip('Dismiss'));
      expect(dismissed, 1);
    });

    testWidgets('omits the affordance when onDismiss is null', (tester) async {
      await _pumpError(tester, const InlineError(message: 'Load failed'));

      expect(find.byTooltip('Dismiss'), findsNothing);
    });

    testWidgets('the dismiss affordance meets the 48dp minimum', (
      tester,
    ) async {
      await _pumpError(
        tester,
        InlineError(message: 'Load failed', onDismiss: () {}),
      );

      final size = tester.getSize(find.byTooltip('Dismiss'));
      expect(size.width, greaterThanOrEqualTo(48));
      expect(size.height, greaterThanOrEqualTo(48));
    });
  });

  testWidgets('shows both actions together', (tester) async {
    await _pumpError(
      tester,
      InlineError(message: 'Load failed', onRetry: () {}, onDismiss: () {}),
    );

    expect(find.text('Retry'), findsOneWidget);
    expect(find.byTooltip('Dismiss'), findsOneWidget);
  });
}
