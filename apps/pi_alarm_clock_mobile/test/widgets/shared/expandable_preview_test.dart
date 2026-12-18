import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';

/// Pumps a screen whose button opens the full-screen preview and
/// taps it, so the preview dialog is up and settled.
Future<void> _openPreview(WidgetTester tester) async {
  await tester.pumpWidget(
    MaterialApp(
      home: Builder(
        builder: (context) => Scaffold(
          body: Center(
            child: TextButton(
              onPressed: () => showExpandablePreview(
                context,
                originalUrl: 'http://10.0.0.2:9000/media/door24.png',
              ),
              child: const Text('Open preview'),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Open preview'));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    'the preview shows the original full-size with a close affordance',
    (tester) async {
      await _openPreview(tester);

      expect(find.byType(ExpandablePreview), findsOneWidget);
      expect(find.byTooltip('Close preview'), findsOneWidget);

      // The test environment cannot fetch the image, so the tile's
      // placeholder stands in for the original.
      expect(find.byIcon(Icons.image_outlined), findsOneWidget);
    },
  );

  testWidgets('the close button dismisses the preview', (tester) async {
    await _openPreview(tester);

    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsNothing);
  });
}
