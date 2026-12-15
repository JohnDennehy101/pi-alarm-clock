import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_advent_reassignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_render.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_media_screen.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:provider/provider.dart';

const _config = CalendarConfigSettings(
  themes: {},
  grid: 'doors',
  adventImages: 'media/images/advent_calendar',
  entries: [],
);

/// The day the fake's load answers with; the subpage never shows it.
const _day = CalendarDayStatus(
  date: '2025-12-01',
  available: true,
  pinned: false,
);

/// The directory the fake answers an image update with.
const _acknowledgedDirectory = 'server/confirmed/images';

/// Fake [CalendarApi] covering the config load (to seed the shared
/// controller's state) and the endpoints the media subpage touches.
class _FakeCalendarApi implements CalendarApi {
  CalendarConfigSettings config = _config;

  String acknowledgedImagesDirectory = _acknowledgedDirectory;

  /// The statuses the fake answers status polls with, in order; the
  /// last one repeats once the list runs out. Empty means nothing
  /// is rendering, the way the status endpoint answers a cold start.
  List<CalendarVideoStatus> videoStatuses = const [];

  Object? updateImagesError;

  int updateImagesCalls = 0;
  int renderVideoCalls = 0;

  /// How many times a non-empty [videoStatuses] list was consumed,
  /// so the load's adoption call (which sees the empty list) does
  /// not shift the answers the render test lines up.
  int _videoStatusIndex = 0;

  String? lastUpdateImages;

  @override
  Future<CalendarConfigSettings> getConfig() => Future.value(config);

  @override
  Future<CalendarConfigSettings> updateImages(String adventImages) {
    updateImagesCalls++;
    lastUpdateImages = adventImages;
    if (updateImagesError != null) return Future.error(updateImagesError!);

    config = CalendarConfigSettings(
      themes: config.themes,
      grid: config.grid,
      adventImages: acknowledgedImagesDirectory,
      entries: config.entries,
    );

    return Future.value(config);
  }

  @override
  Future<CalendarDayStatus> getDay({String? date}) => Future.value(_day);

  @override
  Future<Map<String, String>> listAdventAssignments({String? season}) =>
      Future.value(const {});

  @override
  Future<CalendarVideoRender?> renderVideo({String? panel, String? date}) {
    renderVideoCalls++;
    return Future.value(null);
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus({String? panel, String? date}) {
    if (videoStatuses.isEmpty) {
      return Future.value(
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-01',
          url: '',
          state: 'missing',
        ),
      );
    }

    final index = _videoStatusIndex.clamp(0, videoStatuses.length - 1);
    _videoStatusIndex++;
    return Future.value(videoStatuses[index]);
  }

  @override
  Future<CalendarDayStatus> putEntry(
    String date,
    String image,
    String message,
  ) => throw UnimplementedError();

  @override
  Future<void> deleteEntry(String date) => throw UnimplementedError();

  @override
  Future<CalendarAdventReassignment> putAdventAssignment(
    String date,
    String image,
  ) => throw UnimplementedError();
}

/// Loads the controller the way the calendar screen's load would, so
/// the subpage renders the acknowledged state it inherits.
Future<CalendarController> _loadController(_FakeCalendarApi api) async {
  final controller = CalendarController(
    api,
    videoPollInterval: const Duration(milliseconds: 50),
  );
  await controller.load();
  return controller;
}

/// Pumps the media subpage on a tall viewport so both sections are
/// visible without scrolling.
Future<void> _pumpScreen(
  WidgetTester tester,
  CalendarController controller,
) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<CalendarController>.value(
      value: controller,
      child: const MaterialApp(home: CalendarMediaScreen()),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(SectionCard, title);

Future<void> _tapInSection(
  WidgetTester tester,
  String title,
  String label,
) async {
  await tester.tap(
    find.descendant(of: _section(title), matching: find.text(label)),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the subpage renders the image directory and video sections', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, await _loadController(api));

    expect(find.text('Calendar media'), findsOneWidget);
    expect(find.text('media/images/advent_calendar'), findsOneWidget);
    expect(_section('Images'), findsOneWidget);
    expect(_section('Video render'), findsOneWidget);
    expect(find.text('Render video'), findsOneWidget);
  });

  testWidgets(
    'editing the image config dispatches the new directory and settles on the acknowledged one',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, await _loadController(api));

      await _tapInSection(tester, 'Images', 'Edit');

      await tester.enterText(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.byType(TextField),
        ),
        'media/images/new_directory',
      );
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateImagesCalls, 1);
      expect(api.lastUpdateImages, 'media/images/new_directory');

      // The section settles on the directory the server
      // acknowledged, not the requested one.
      expect(find.text(_acknowledgedDirectory), findsOneWidget);
      expect(find.text('media/images/new_directory'), findsNothing);

      // The acknowledged edit is confirmed by a transient message.
      expect(find.text('Image directory updated'), findsOneWidget);
    },
  );

  testWidgets(
    'a failing image config edit shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeCalendarApi()
        ..updateImagesError = const HttpException(
          'API request failed (400): adventImages is required',
        );
      await _pumpScreen(tester, await _loadController(api));

      await _tapInSection(tester, 'Images', 'Edit');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateImagesCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged config.
      expect(find.text('media/images/advent_calendar'), findsOneWidget);
    },
  );

  testWidgets(
    'triggering the render dispatches it and shows the polled status',
    (tester) async {
      final api = _FakeCalendarApi();
      final controller = await _loadController(api);
      await _pumpScreen(tester, controller);

      // Set after the load so the in-flight adoption at load time
      // sees nothing rendering.
      api.videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: '',
          state: 'encoding',
        ),
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: 'https://pi/video/2025-12-24.mp4',
          state: 'ready',
        ),
      ];

      await _tapInSection(tester, 'Video render', 'Render video');

      expect(api.renderVideoCalls, 1);

      // The trigger is gone and the section shows the polled status;
      // the loop runs until the clip is ready, then stops.
      expect(find.text('Render video'), findsNothing);
      expect(find.text('Clip ready for 2025-12-24'), findsOneWidget);
      expect(find.text('https://pi/video/2025-12-24.mp4'), findsOneWidget);
      expect(controller.isPollingVideoStatus, isFalse);
    },
  );
}
