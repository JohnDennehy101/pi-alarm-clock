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
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/calendar_section.dart';
import 'package:provider/provider.dart';

const _config = CalendarConfigSettings(
  themes: {},
  grid: 'doors',
  adventImages: 'media/images/advent_calendar',
  entries: [],
);

/// The day the fake loads with: the selected date shows nothing
/// and has no pinned entry.
const _bareDay = CalendarDayStatus(
  date: '2025-12-01',
  available: true,
  pinned: false,
);

/// The day the fake answers an entry put with. Its image and
/// message differ from the values the dialog requests so the tests
/// prove the screen settles on the server's state.
const _acknowledgedEntryDay = CalendarDayStatus(
  date: '2025-12-01',
  available: true,
  pinned: true,
  image: 'server-door.png',
  message: 'server acknowledged message',
);

/// A day for another date, used by the browse test.
const _otherDay = CalendarDayStatus(
  date: '2025-12-15',
  available: true,
  pinned: false,
  image: 'door15.png',
);

/// Fake [CalendarApi] with per-endpoint errors, call counters, the
/// last dispatched arguments, and stateful answers that mirror the
/// server: an entry put answers with the acknowledged day, an
/// entry delete clears it, and an assignment lands in the ledger.
class _FakeCalendarApi implements CalendarApi {
  CalendarConfigSettings config = _config;
  CalendarDayStatus day = _bareDay;
  Map<String, String> assignments = const {
    '2025-12-01': 'door01.png',
    '2025-12-24': 'door24.png',
  };

  /// The directory the fake answers an image update with.
  String acknowledgedImagesDirectory = 'server/confirmed/images';

  Object? configError;
  Object? dayError;
  Object? putEntryError;
  Object? deleteEntryError;
  Object? putAssignmentError;
  Object? updateImagesError;

  int configCalls = 0;
  int dayCalls = 0;
  int assignmentCalls = 0;
  int updateImagesCalls = 0;
  int putEntryCalls = 0;
  int deleteEntryCalls = 0;
  int putAssignmentCalls = 0;

  String? lastDayDate;
  String? lastEntryDate;
  String? lastEntryImage;
  String? lastEntryMessage;
  String? lastDeletedEntryDate;
  String? lastAssignmentDate;
  String? lastAssignmentImage;
  String? lastUpdateImages;

  @override
  Future<CalendarConfigSettings> getConfig() {
    configCalls++;
    if (configError != null) return Future.error(configError!);
    return Future.value(config);
  }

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
  Future<CalendarDayStatus> getDay({String? date}) {
    dayCalls++;
    lastDayDate = date;
    // The error targets explicit date browses; the initial load
    // passes no date and must succeed for the screen to render.
    if (dayError != null && date != null) return Future.error(dayError!);
    return Future.value(day);
  }

  @override
  Future<CalendarDayStatus> putEntry(
    String date,
    String image,
    String message,
  ) {
    putEntryCalls++;
    lastEntryDate = date;
    lastEntryImage = image;
    lastEntryMessage = message;
    if (putEntryError != null) return Future.error(putEntryError!);

    day = _acknowledgedEntryDay;

    return Future.value(day);
  }

  @override
  Future<void> deleteEntry(String date) {
    deleteEntryCalls++;
    lastDeletedEntryDate = date;
    if (deleteEntryError != null) return Future.error(deleteEntryError!);

    day = _bareDay;

    return Future.value();
  }

  @override
  Future<Map<String, String>> listAdventAssignments({String? season}) {
    assignmentCalls++;
    if (configError != null) return Future.error(configError!);
    return Future.value(Map.of(assignments));
  }

  @override
  Future<CalendarAdventReassignment> putAdventAssignment(
    String date,
    String image,
  ) {
    putAssignmentCalls++;
    lastAssignmentDate = date;
    lastAssignmentImage = image;
    if (putAssignmentError != null) return Future.error(putAssignmentError!);

    assignments = {...assignments, date: image};

    return Future.value(
      CalendarAdventReassignment(date: date, image: image, previous: ''),
    );
  }

  @override
  Future<CalendarVideoRender?> renderVideo({String? panel, String? date}) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus({String? panel, String? date}) {
    throw UnimplementedError();
  }
}

/// Pumps the calendar screen on a tall viewport so every section is
/// visible without scrolling.
Future<void> _pumpScreen(WidgetTester tester, CalendarApi api) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<CalendarController>.value(
      value: CalendarController(api),
      child: const MaterialApp(home: CalendarScreen()),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(CalendarSection, title);

/// Matches only plain [Text] widgets with [text], excluding the
/// text fields' EditableText and hint labels.
Finder _label(String text) =>
    find.byWidgetPredicate((widget) => widget is Text && widget.data == text);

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
  testWidgets('the screen renders the acknowledged day, ledger, and config', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeCalendarApi());

    expect(find.text('Calendar'), findsOneWidget);

    // The day view: the selected date shows nothing yet. The date
    // also appears as a ledger row, hence the two plain texts.
    expect(_label('2025-12-01'), findsNWidgets(2));
    expect(find.text('Nothing shows on this date'), findsOneWidget);
    expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);

    // The assignment ledger and the image directory.
    expect(find.text('door01.png'), findsOneWidget);
    expect(find.text('door24.png'), findsOneWidget);
    expect(find.text('media/images/advent_calendar'), findsOneWidget);
  });

  testWidgets('a failing load shows the error without breaking the screen', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..configError = const HttpException('server offline');
    await _pumpScreen(tester, api);

    expect(find.textContaining('server offline'), findsOneWidget);
    expect(find.text('Calendar'), findsOneWidget);
  });

  testWidgets(
    'browsing a date dispatches getDay with the entered date and renders the day',
    (tester) async {
      final api = _FakeCalendarApi()..day = _otherDay;
      await _pumpScreen(tester, api);

      await tester.enterText(
        find.descendant(of: _section('Day'), matching: find.byType(TextField)),
        '2025-12-15',
      );
      await _tapInSection(tester, 'Day', 'Go');

      expect(api.dayCalls, 2);
      expect(api.lastDayDate, '2025-12-15');

      // The screen settles on the day the server acknowledged. The
      // typed date lives in the text field (an EditableText), so
      // only the day header matches the plain-text finder.
      expect(_label('2025-12-15'), findsOneWidget);
      expect(find.text('door15.png'), findsOneWidget);
      expect(find.text('Nothing shows on this date'), findsNothing);
    },
  );

  testWidgets('a failing browse shows an inline error and keeps the last day', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..dayError = const HttpException(
        'API request failed (400): date must be YYYY-MM-DD',
      );
    await _pumpScreen(tester, api);

    await tester.enterText(
      find.descendant(of: _section('Day'), matching: find.byType(TextField)),
      'nope',
    );
    await _tapInSection(tester, 'Day', 'Go');

    expect(api.dayCalls, 2);
    expect(find.textContaining('400'), findsOneWidget);

    // The screen still renders the last acknowledged day: its
    // header plus the ledger row.
    expect(_label('2025-12-01'), findsNWidgets(2));
  });

  testWidgets(
    'setting an entry dispatches the dialog values for the selected date and settles on the acknowledged day',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Entry', 'Set entry');

      final dialog = find.byType(AlertDialog);
      final fields = find.descendant(
        of: dialog,
        matching: find.byType(TextField),
      );

      await tester.enterText(fields.first, 'my-door.png');
      await tester.enterText(fields.last, 'my message');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.putEntryCalls, 1);
      expect(api.lastEntryDate, '2025-12-01');
      expect(api.lastEntryImage, 'my-door.png');
      expect(api.lastEntryMessage, 'my message');

      // The screen settles on the day the server acknowledged, not
      // the requested values, and the action flips to re-pin.
      expect(find.text('server-door.png'), findsOneWidget);
      expect(find.text('server acknowledged message'), findsOneWidget);
      expect(find.text('my-door.png'), findsNothing);
      expect(find.text('Re-pin entry'), findsOneWidget);
    },
  );

  testWidgets(
    'a failing entry edit shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeCalendarApi()
        ..putEntryError = const HttpException(
          'API request failed (400): server rejected the entry',
        );
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Entry', 'Set entry');

      final dialog = find.byType(AlertDialog);
      await tester.enterText(
        find.descendant(of: dialog, matching: find.byType(TextField)).first,
        'my-door.png',
      );
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.putEntryCalls, 1);
      expect(find.textContaining('400'), findsOneWidget);

      // The screen still renders the last acknowledged state.
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
    },
  );

  testWidgets(
    'deleting an entry dispatches the date and reloads the day view',
    (tester) async {
      final api = _FakeCalendarApi()..day = _acknowledgedEntryDay;
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Entry', 'Delete entry');

      expect(api.deleteEntryCalls, 1);
      expect(api.lastDeletedEntryDate, '2025-12-01');

      // The delete answers with nothing, so the controller reloads
      // the day view; the entry is gone from the screen.
      expect(api.dayCalls, 2);
      expect(api.lastDayDate, '2025-12-01');
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
      expect(find.text('server-door.png'), findsNothing);
      expect(find.text('Delete entry'), findsNothing);
    },
  );

  testWidgets(
    'assigning an advent image dispatches date and image and refreshes the ledger',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, api);

      final fields = find.descendant(
        of: _section('Advent assignments'),
        matching: find.byType(TextField),
      );

      await tester.enterText(fields.first, '2025-12-25');
      await tester.enterText(fields.last, 'door25.png');
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentCalls, 1);
      expect(api.lastAssignmentDate, '2025-12-25');
      expect(api.lastAssignmentImage, 'door25.png');

      // The ledger reloads from the server and shows the new row.
      expect(api.assignmentCalls, 2);
      expect(find.text('2025-12-25'), findsOneWidget);
      expect(find.text('door25.png'), findsOneWidget);
    },
  );

  testWidgets(
    'a failing assignment shows an inline error and keeps the ledger',
    (tester) async {
      final api = _FakeCalendarApi()
        ..putAssignmentError = const HttpException(
          'API request failed (400): image is required',
        );
      await _pumpScreen(tester, api);

      final fields = find.descendant(
        of: _section('Advent assignments'),
        matching: find.byType(TextField),
      );

      await tester.enterText(fields.first, '2025-12-25');
      await tester.enterText(fields.last, 'door25.png');
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentCalls, 1);
      expect(find.textContaining('400'), findsOneWidget);

      // The screen still renders the last acknowledged ledger.
      expect(find.text('door01.png'), findsOneWidget);
      expect(find.text('door24.png'), findsOneWidget);
      expect(find.text('door25.png'), findsNothing);
    },
  );

  testWidgets(
    'editing the image config dispatches the new directory and settles on the acknowledged one',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, api);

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
      expect(find.text('server/confirmed/images'), findsOneWidget);
      expect(find.text('media/images/new_directory'), findsNothing);
    },
  );

  testWidgets(
    'a failing image config edit shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeCalendarApi()
        ..updateImagesError = const HttpException(
          'API request failed (400): adventImages is required',
        );
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Images', 'Edit');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateImagesCalls, 1);
      expect(find.textContaining('400'), findsOneWidget);

      // The screen still renders the last acknowledged config.
      expect(find.text('media/images/advent_calendar'), findsOneWidget);
    },
  );
}
