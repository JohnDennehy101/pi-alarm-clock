import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/preset_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';

import '../../../../helpers/mock_network_images.dart';

const _preset = BoardPreset(
  name: 'Morning',
  order: ['weather', 'clock:30s', 'news:2m:10m'],
  builtIn: false,
);

/// The catalog's timing settings; news is deliberately absent so a
/// step can carry neither an override nor a catalog entry, and the
/// countdown carries no refresh so a video step can be labeled.
const _views = {
  'weather': BoardViewSettings(
    durationSeconds: 60,
    refreshSeconds: 300,
    kind: 'weather',
  ),
  'clock': BoardViewSettings(
    durationSeconds: 60,
    refreshSeconds: 60,
    kind: 'clock',
  ),
  'calendar.countdown': BoardViewSettings(
    durationSeconds: 120,
    refreshSeconds: 0,
    kind: 'calendar',
  ),
};

const _previews = {
  'weather': 'http://board.local:8080/display/board.png?panel=weather',
  'clock': 'http://board.local:8080/display/board.png?panel=clock',
  'news': 'http://board.local:8080/display/board.png?panel=news',
};

Future<void> _pumpPreview(
  WidgetTester tester, {
  BoardPreset preset = _preset,
  Map<String, BoardViewSettings> views = _views,
  Map<String, String> viewPreviews = _previews,
  VoidCallback? onTestCast,
}) async {
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Center(
          child: SizedBox(
            width: 400,
            child: PresetPreview(
              preset: preset,
              viewPreviews: viewPreviews,
              views: views,
              onTestCast: onTestCast,
            ),
          ),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

TextButton _button(WidgetTester tester, String label) =>
    tester.widget<TextButton>(find.widgetWithText(TextButton, label));

void main() {
  testWidgets('steps through the composition with previous and next', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      expect(find.text('Step 1 of 3'), findsOneWidget);
      expect(find.text('Weather'), findsOneWidget);

      // Previous is inert on the first step.
      expect(_button(tester, 'Previous').onPressed, isNull);

      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      expect(find.text('Step 2 of 3'), findsOneWidget);
      expect(find.text('Clock'), findsOneWidget);

      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      expect(find.text('Step 3 of 3'), findsOneWidget);
      expect(find.text('News'), findsOneWidget);

      // Next is inert on the last step.
      expect(_button(tester, 'Next').onPressed, isNull);

      await tester.tap(find.text('Previous'));
      await tester.pumpAndSettle();

      expect(find.text('Step 2 of 3'), findsOneWidget);
      expect(find.text('Clock'), findsOneWidget);
    });
  });

  testWidgets('labels each step with its full timing from overrides '
      'and catalog defaults', (tester) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      // Weather carries no override: the catalog's default timing.
      expect(find.text('1m every 5m'), findsOneWidget);

      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      // Clock overrides only the duration; the refresh falls back to
      // the catalog default.
      expect(find.text('30s every 1m'), findsOneWidget);

      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      // News overrides both duration and refresh.
      expect(find.text('2m every 10m'), findsOneWidget);
    });
  });

  testWidgets('a panel with no refresh shows its duration alone', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(
        tester,
        preset: const BoardPreset(
          name: 'Intro',
          order: ['calendar.countdown'],
          builtIn: true,
        ),
      );

      // The countdown's catalog refresh is zero — no refresh — so
      // the label is the duration alone, never "every 0s".
      expect(find.text('2m'), findsOneWidget);
      expect(find.textContaining('every'), findsNothing);
    });
  });

  testWidgets('a step with no override and no catalog entry shows no timing', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(
        tester,
        preset: const BoardPreset(
          name: 'Lonely',
          order: ['news'],
          builtIn: false,
        ),
        views: const {},
      );

      // Only the view name, the step indicator, and the button
      // labels render — no timing line.
      final texts = tester
          .widgetList<Text>(find.byType(Text))
          .map((text) => text.data)
          .toList();
      expect(
        texts,
        unorderedMatches(['News', 'Step 1 of 1', 'Previous', 'Next']),
      );
    });
  });

  testWidgets('stored aliases resolve preview URLs and catalog timing', (
    tester,
  ) async {
    // The server keys preview URLs by offered names ("bus",
    // "schedule") and timing settings by the canonical name
    // ("bus.schedule"); a preset may store either form.
    const previews = {
      'bus': 'http://board.local:8080/display/board.png?panel=bus',
      'schedule': 'http://board.local:8080/display/board.png?panel=schedule',
    };
    const views = {
      'bus.schedule': BoardViewSettings(
        durationSeconds: 120,
        refreshSeconds: 60,
        kind: 'bus',
      ),
    };

    await withMockNetworkImages(() async {
      await _pumpPreview(
        tester,
        preset: const BoardPreset(
          name: 'Commute',
          order: ['bus.schedule', 'bus'],
          builtIn: true,
        ),
        views: views,
        viewPreviews: previews,
      );

      // The canonical stored name resolves through the offered aliases.
      expect(find.text('Schedule'), findsOneWidget);
      expect(find.text('2m every 1m'), findsOneWidget);
      Image image = tester.widget<Image>(find.byType(Image));
      expect((image.image as NetworkImage).url, previews['bus']);

      // The offered stored name resolves to the canonical timing.
      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      expect(find.text('2m every 1m'), findsOneWidget);
      image = tester.widget<Image>(find.byType(Image));
      expect((image.image as NetworkImage).url, previews['bus']);
    });
  });

  testWidgets('shows the live-rendered preview of the current step', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      Image image = tester.widget<Image>(find.byType(Image));
      expect((image.image as NetworkImage).url, _previews['weather']);

      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();

      image = tester.widget<Image>(find.byType(Image));
      expect((image.image as NetworkImage).url, _previews['clock']);
    });
  });

  testWidgets('the preview box keeps the board panel’s 16:9 aspect', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      // The pump width is 400, so the 16:9 box resolves to 400x225
      // and the whole panel shows without cropping.
      expect(tester.getSize(find.byType(Image)), const Size(400, 225));
    });
  });

  testWidgets('tapping the preview image opens the full-screen viewer', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      await tester.tap(find.byType(Image));
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsOneWidget);

      await tester.tap(find.byTooltip('Close preview'));
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsNothing);
    });
  });

  testWidgets('a step whose view has no preview URL shows a placeholder', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester, viewPreviews: const {});

      expect(find.byType(Image), findsNothing);
      expect(find.byIcon(Icons.image_outlined), findsOneWidget);

      // The placeholder is inert: tapping it opens nothing.
      await tester.tap(find.byIcon(Icons.image_outlined));
      await tester.pumpAndSettle();
      expect(find.byType(ExpandablePreview), findsNothing);
    });
  });

  testWidgets('a render that fails to load degrades to the placeholder', (
    tester,
  ) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      // The step still shows its name and timing around the
      // placeholder.
      expect(find.byIcon(Icons.image_outlined), findsOneWidget);
      expect(find.text('Weather'), findsOneWidget);
      expect(find.text('1m every 5m'), findsOneWidget);
    }, failUrls: {_previews['weather']!});
  });

  testWidgets('the test-cast action fires only from its explicit button', (
    tester,
  ) async {
    var casts = 0;

    await withMockNetworkImages(() async {
      await _pumpPreview(tester, onTestCast: () => casts++);

      // Browsing the preview — opening it and stepping through —
      // casts nothing.
      expect(casts, 0);
      await tester.tap(find.text('Next'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Previous'));
      await tester.pumpAndSettle();
      expect(casts, 0);

      await tester.tap(find.text('Test on Chromecast'));
      await tester.pumpAndSettle();

      expect(casts, 1);
    });
  });

  testWidgets('no test-cast action shows without a callback', (tester) async {
    await withMockNetworkImages(() async {
      await _pumpPreview(tester);

      expect(find.text('Test on Chromecast'), findsNothing);
    });
  });

  testWidgets('an empty preset shows a note instead of steps', (tester) async {
    await _pumpPreview(
      tester,
      preset: const BoardPreset(name: 'Empty', order: [], builtIn: false),
    );

    expect(find.text('This preset has no steps'), findsOneWidget);
    expect(find.text('Step 1 of 0'), findsNothing);
    expect(find.byType(Image), findsNothing);
  });
}
