import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';

/// Hosts two buttons confirming with different messages, so the
/// tests can check the snackbar shows, replaces a previous message,
/// and dismisses itself.
Future<void> _pumpScreen(WidgetTester tester) async {
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => Column(
            children: [
              TextButton(
                onPressed: () => showSuccessSnack(context, 'Preset saved'),
                child: const Text('Save'),
              ),
              TextButton(
                onPressed: () => showSuccessSnack(context, 'Preset deleted'),
                child: const Text('Delete'),
              ),
            ],
          ),
        ),
      ),
    ),
  );
}

void main() {
  testWidgets('a confirmed action shows its message as a snackbar', (
    tester,
  ) async {
    await _pumpScreen(tester);

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final snack = find.byType(SnackBar);
    expect(snack, findsOneWidget);
    expect(
      find.descendant(of: snack, matching: find.text('Preset saved')),
      findsOneWidget,
    );
  });

  testWidgets('a second confirmation replaces the first', (tester) async {
    await _pumpScreen(tester);

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    final snack = find.byType(SnackBar);
    expect(snack, findsOneWidget);
    expect(
      find.descendant(of: snack, matching: find.text('Preset deleted')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: snack, matching: find.text('Preset saved')),
      findsNothing,
    );
  });

  testWidgets('the message is transient', (tester) async {
    await _pumpScreen(tester);

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(find.byType(SnackBar), findsOneWidget);

    // Past the snackbar's duration it dismisses itself.
    await tester.pump(const Duration(seconds: 5));
    await tester.pumpAndSettle();
    expect(find.byType(SnackBar), findsNothing);
  });
}
