import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';

/// Host widget that runs [confirmDestructive] from a button and
/// records the result, so the dialog's outcomes are observable.
class _Host extends StatefulWidget {
  const _Host({
    required this.what,
    this.title,
    this.message,
    this.confirmLabel,
  });

  final String what;
  final String? title;
  final String? message;
  final String? confirmLabel;

  @override
  State<_Host> createState() => _HostState();
}

class _HostState extends State<_Host> {
  bool? result;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            FilledButton(
              onPressed: () async {
                result = await confirmDestructive(
                  context,
                  widget.what,
                  title: widget.title,
                  message: widget.message,
                  confirmLabel: widget.confirmLabel ?? 'Delete',
                );
                setState(() {});
              },
              child: const Text('Act'),
            ),
            Text('result: $result'),
          ],
        ),
      ),
    );
  }
}

Future<void> _pumpHost(WidgetTester tester, String what) async {
  await tester.pumpWidget(MaterialApp(home: _Host(what: what)));
}

Future<void> _openDialog(WidgetTester tester) async {
  await tester.tap(find.text('Act'));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the dialog names the target', (tester) async {
    await _pumpHost(tester, 'preset "Evening"');
    await _openDialog(tester);

    expect(find.byType(AlertDialog), findsOneWidget);
    expect(find.text('Delete preset "Evening"?'), findsOneWidget);
  });

  testWidgets('confirming returns true', (tester) async {
    await _pumpHost(tester, 'preset "Evening"');
    await _openDialog(tester);

    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(find.text('result: true'), findsOneWidget);
  });

  testWidgets('cancelling returns false', (tester) async {
    await _pumpHost(tester, 'preset "Evening"');
    await _openDialog(tester);

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(find.byType(AlertDialog), findsNothing);
    expect(find.text('result: false'), findsOneWidget);
  });

  testWidgets('dismissing by tapping outside returns false', (tester) async {
    await _pumpHost(tester, 'preset "Evening"');
    await _openDialog(tester);

    // The barrier covers the top of the screen, outside the dialog.
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();

    expect(find.byType(AlertDialog), findsNothing);
    expect(find.text('result: false'), findsOneWidget);
  });

  testWidgets('a custom title and confirm label override the defaults', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        home: _Host(
          what: 'all services',
          title: 'Stop all services?',
          message: 'Every connected service will be stopped.',
          confirmLabel: 'Stop all',
        ),
      ),
    );
    await _openDialog(tester);

    expect(find.text('Stop all services?'), findsOneWidget);
    expect(
      find.text('Every connected service will be stopped.'),
      findsOneWidget,
    );
    expect(find.widgetWithText(FilledButton, 'Stop all'), findsOneWidget);
  });
}
