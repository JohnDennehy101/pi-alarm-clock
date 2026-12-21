import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/minutes_options_field.dart';

/// A stateful parent holding the field's value, like the editor
/// does in production: every reported change rebuilds the field
/// with the new value.
class _Harness extends StatefulWidget {
  const _Harness({required this.initialValue, required this.onChanged});

  final int initialValue;
  final ValueChanged<int> onChanged;

  @override
  State<_Harness> createState() => _HarnessState();
}

class _HarnessState extends State<_Harness> {
  late int value = widget.initialValue;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        body: MinutesOptionsField(
          label: 'Start delay (minutes)',
          options: const [0, 1, 2, 5, 10, 15],
          value: value,
          onChanged: (minutes) {
            setState(() => value = minutes);
            widget.onChanged(minutes);
          },
        ),
      ),
    );
  }
}

Future<void> _pumpField(
  WidgetTester tester, {
  required int value,
  required ValueChanged<int> onChanged,
}) async {
  await tester.pumpWidget(_Harness(initialValue: value, onChanged: onChanged));
  await tester.pumpAndSettle();
}

Finder _dropdown() => find.ancestor(
  of: find.text('Start delay (minutes)'),
  matching: find.byType(DropdownButtonFormField<String>),
);

void main() {
  testWidgets('an offered value renders as a dropdown showing the value', (
    tester,
  ) async {
    await _pumpField(tester, value: 5, onChanged: (_) {});

    expect(_dropdown(), findsOneWidget);
    expect(
      tester.widget<DropdownButtonFormField<String>>(_dropdown()).initialValue,
      '5',
    );
    expect(find.byType(TextFormField), findsNothing);
  });

  testWidgets('picking an offered option reports the minutes', (tester) async {
    var picked = -1;
    await _pumpField(
      tester,
      value: 0,
      onChanged: (minutes) => picked = minutes,
    );

    await tester.tap(_dropdown());
    await tester.pumpAndSettle();
    await tester.tap(find.text('10').last);
    await tester.pumpAndSettle();

    expect(picked, 10);
    expect(
      tester.widget<DropdownButtonFormField<String>>(_dropdown()).initialValue,
      '10',
    );
  });

  testWidgets('picking Custom… turns the field into a text input', (
    tester,
  ) async {
    await _pumpField(tester, value: 0, onChanged: (_) {});

    await tester.tap(_dropdown());
    await tester.pumpAndSettle();
    await tester.tap(find.text('Custom…').last);
    await tester.pumpAndSettle();

    expect(_dropdown(), findsNothing);
    final field = find.byType(TextFormField);
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '0');
  });

  testWidgets('a value outside the options starts in editable mode', (
    tester,
  ) async {
    await _pumpField(tester, value: 7, onChanged: (_) {});

    expect(_dropdown(), findsNothing);
    final field = find.byType(TextFormField);
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '7');
  });

  testWidgets('typing reports the parsed minutes and latches editable mode', (
    tester,
  ) async {
    final picked = <int>[];
    await _pumpField(tester, value: 7, onChanged: picked.add);

    await tester.enterText(find.byType(TextFormField), '12');
    await tester.pumpAndSettle();

    expect(picked, [12]);

    // Typing a value that lands inside the options must not swap the
    // field back to a dropdown mid-edit.
    await tester.enterText(find.byType(TextFormField), '1');
    await tester.pumpAndSettle();

    expect(picked, [12, 1]);
    expect(find.byType(TextFormField), findsOneWidget);
    expect(_dropdown(), findsNothing);
  });

  testWidgets('the suffix menu switches back to an offered option', (
    tester,
  ) async {
    var picked = -1;
    await _pumpField(
      tester,
      value: 7,
      onChanged: (minutes) => picked = minutes,
    );

    await tester.tap(find.byIcon(Icons.arrow_drop_down));
    await tester.pumpAndSettle();
    await tester.tap(find.text('5').last);
    await tester.pumpAndSettle();

    expect(picked, 5);
    expect(_dropdown(), findsOneWidget);
    expect(
      tester.widget<DropdownButtonFormField<String>>(_dropdown()).initialValue,
      '5',
    );
  });
}
