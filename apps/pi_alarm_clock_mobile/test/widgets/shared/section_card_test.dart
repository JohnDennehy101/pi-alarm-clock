import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

Future<void> _pumpCard(WidgetTester tester, SectionCard card) async {
  await tester.pumpWidget(MaterialApp(home: Scaffold(body: card)));
}

void main() {
  testWidgets('renders the icon, title, and child content', (tester) async {
    await _pumpCard(
      tester,
      const SectionCard(
        icon: Icons.lightbulb_outline,
        title: 'Philips Hue',
        child: Text('Brightness'),
      ),
    );

    expect(find.byIcon(Icons.lightbulb_outline), findsOneWidget);
    expect(find.text('Philips Hue'), findsOneWidget);
    expect(find.text('Brightness'), findsOneWidget);
  });

  group('trailing', () {
    testWidgets('renders when provided', (tester) async {
      var tapped = false;
      await _pumpCard(
        tester,
        SectionCard(
          icon: Icons.view_agenda_outlined,
          title: 'Views',
          trailing: TextButton(
            onPressed: () => tapped = true,
            child: const Text('Edit'),
          ),
          child: const Text('Content'),
        ),
      );

      expect(find.text('Edit'), findsOneWidget);
      await tester.tap(find.text('Edit'));
      expect(tapped, isTrue);
    });

    testWidgets('omits the slot when null', (tester) async {
      await _pumpCard(
        tester,
        const SectionCard(
          icon: Icons.subtitles_outlined,
          title: 'Intro',
          child: Text('Content'),
        ),
      );

      expect(find.text('Edit'), findsNothing);
    });
  });

  testWidgets('iconColor tints the icon', (tester) async {
    await _pumpCard(
      tester,
      const SectionCard(
        icon: Icons.lightbulb_outline,
        title: 'Philips Hue',
        iconColor: Colors.red,
        child: Text('Content'),
      ),
    );

    final icon = tester.widget<Icon>(find.byIcon(Icons.lightbulb_outline));
    expect(icon.color, Colors.red);
  });

  testWidgets('icon uses the theme default when iconColor is null', (
    tester,
  ) async {
    await _pumpCard(
      tester,
      const SectionCard(
        icon: Icons.lightbulb_outline,
        title: 'Philips Hue',
        child: Text('Content'),
      ),
    );

    final icon = tester.widget<Icon>(find.byIcon(Icons.lightbulb_outline));
    expect(icon.color, isNull);
  });
}
