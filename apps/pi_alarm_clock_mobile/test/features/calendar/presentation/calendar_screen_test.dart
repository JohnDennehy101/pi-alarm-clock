import 'dart:async';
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
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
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

  /// When set, every endpoint the load awaits holds its answer
  /// until the completer completes, so a test can observe the
  /// screen's loading state.
  Completer<void>? hold;

  Map<String, String> assignments = const {
    '2025-12-01': 'door01.png',
    '2025-12-24': 'door24.png',
  };

  Object? configError;
  Object? dayError;
  Object? putEntryError;
  Object? deleteEntryError;
  Object? putAssignmentError;

  int configCalls = 0;
  int dayCalls = 0;
  int assignmentCalls = 0;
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

  @override
  Future<CalendarConfigSettings> getConfig() async {
    configCalls++;
    if (hold != null) await hold!.future;
    if (configError != null) return Future.error(configError!);
    return Future.value(config);
  }

  @override
  Future<CalendarConfigSettings> updateImages(String adventImages) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarDayStatus> getDay({String? date}) async {
    dayCalls++;
    lastDayDate = date;
    if (hold != null) await hold!.future;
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
  Future<Map<String, String>> listAdventAssignments({String? season}) async {
    assignmentCalls++;
    if (hold != null) await hold!.future;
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
/// visible without scrolling, inside a Scaffold like the app shell
/// hosts it in.
Future<void> _pumpScreen(WidgetTester tester, CalendarApi api) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<CalendarController>.value(
      value: CalendarController(api),
      child: MaterialApp(home: Scaffold(body: CalendarScreen())),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(SectionCard, title);

/// Matches plain [Text] widgets with [text]. The date field's
/// displayed value is a plain [Text], so it matches too.
Finder _label(String text) =>
    find.byWidgetPredicate((widget) => widget is Text && widget.data == text);

/// Opens the date field inside [section] and commits [compactDate]
/// (the picker's US m/d/yyyy input format) through its input mode,
/// which is exact regardless of the day the calendar grid opens on.
Future<void> _pickDate(
  WidgetTester tester,
  Finder section,
  String compactDate,
) async {
  await tester.tap(
    find.descendant(of: section, matching: find.byType(DateField)),
  );
  await tester.pumpAndSettle();

  final dialog = find.byType(DatePickerDialog);
  expect(dialog, findsOneWidget);

  // Switch from the calendar grid to the input field.
  await tester.tap(
    find.descendant(of: dialog, matching: find.byIcon(Icons.edit_outlined)),
  );
  await tester.pumpAndSettle();

  await tester.enterText(
    find.descendant(of: dialog, matching: find.byType(TextField)),
    compactDate,
  );
  await tester.tap(find.text('OK'));
  await tester.pumpAndSettle();
}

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
  testWidgets(
    'the main screen shows only the day, entry, and ledger sections',
    (tester) async {
      await _pumpScreen(tester, _FakeCalendarApi());

      expect(find.text('Calendar'), findsOneWidget);

      // The day view: the selected date shows nothing yet. The date
      // appears as the date field's value, the day header, and a
      // ledger row, hence the three plain texts.
      expect(_label('2025-12-01'), findsNWidgets(3));
      expect(find.text('Nothing shows on this date'), findsOneWidget);
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);

      // The assignment ledger stays on the main screen.
      expect(find.text('door01.png'), findsOneWidget);
      expect(find.text('door24.png'), findsOneWidget);

      // The image config and the video render moved to the media
      // subpage; only a link to it remains here.
      expect(_section('Day'), findsOneWidget);
      expect(_section('Entry'), findsOneWidget);
      expect(_section('Advent assignments'), findsOneWidget);
      expect(_section('Images'), findsNothing);
      expect(_section('Video render'), findsNothing);
    },
  );

  testWidgets('a pending load shows the shared loading indicator', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..hold = Completer<void>();
    tester.view.physicalSize = const Size(1000, 2400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      ChangeNotifierProvider<CalendarController>.value(
        value: CalendarController(api),
        child: MaterialApp(home: Scaffold(body: CalendarScreen())),
      ),
    );
    await tester.pump();

    // The spinner animates forever, so the test advances with a
    // plain pump while the screen waits on the load.
    expect(find.byType(LoadingIndicator), findsOneWidget);
    expect(find.text('Loading calendar'), findsOneWidget);

    api.hold!.complete();
    await tester.pumpAndSettle();

    expect(find.byType(LoadingIndicator), findsNothing);
    expect(find.text('Advent assignments'), findsOneWidget);
  });

  testWidgets('an assignment ledger with nothing in it shows the empty state', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..assignments = {};
    await _pumpScreen(tester, api);

    expect(find.text('No advent assignments yet'), findsOneWidget);
  });

  testWidgets('a failing load shows the error without breaking the screen', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..configError = const HttpException('server offline');
    await _pumpScreen(tester, api);

    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Calendar'), findsOneWidget);
  });

  testWidgets(
    'picking a date dispatches getDay with that date and renders the day',
    (tester) async {
      final api = _FakeCalendarApi()..day = _otherDay;
      await _pumpScreen(tester, api);

      await _pickDate(tester, _section('Day'), '12/15/2025');

      expect(api.dayCalls, 2);
      expect(api.lastDayDate, '2025-12-15');

      // The screen settles on the day the server acknowledged: the
      // date field's value plus the day header match.
      expect(_label('2025-12-15'), findsNWidgets(2));
      expect(find.text('door15.png'), findsOneWidget);
      expect(find.text('Nothing shows on this date'), findsNothing);
    },
  );

  testWidgets('cancelling the picker dispatches nothing', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, api);

    await tester.tap(
      find.descendant(of: _section('Day'), matching: find.byType(DateField)),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.dayCalls, 1);
    expect(find.byType(DatePickerDialog), findsNothing);
  });

  testWidgets('a failing browse shows an inline error and keeps the last day', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..dayError = const HttpException(
        'API request failed (400): date must be YYYY-MM-DD',
      );
    await _pumpScreen(tester, api);

    await _pickDate(tester, _section('Day'), '12/15/2025');

    expect(api.dayCalls, 2);
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );

    // The screen still renders the last acknowledged day: the date
    // field's value, its header, and the ledger row.
    expect(_label('2025-12-01'), findsNWidgets(3));
  });

  testWidgets('an invalid date cannot be entered', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, api);

    // The day browser offers no free-text field at all — the date
    // is picked, so there is nothing to type an invalid date into.
    expect(
      find.descendant(of: _section('Day'), matching: find.byType(TextField)),
      findsNothing,
    );
    // The assignment row keeps only its image field.
    expect(
      find.descendant(
        of: _section('Advent assignments'),
        matching: find.byType(TextField),
      ),
      findsOneWidget,
    );

    // Even inside the picker, garbage is rejected: the dialog stays
    // open and nothing dispatches.
    await tester.tap(
      find.descendant(of: _section('Day'), matching: find.byType(DateField)),
    );
    await tester.pumpAndSettle();

    final dialog = find.byType(DatePickerDialog);
    await tester.tap(
      find.descendant(of: dialog, matching: find.byIcon(Icons.edit_outlined)),
    );
    await tester.pumpAndSettle();

    await tester.enterText(
      find.descendant(of: dialog, matching: find.byType(TextField)),
      'nope',
    );
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    expect(dialog, findsOneWidget);
    expect(api.dayCalls, 1);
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

      // The acknowledged edit is confirmed by a transient message.
      expect(find.text('Entry saved'), findsOneWidget);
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
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged state.
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
    },
  );

  testWidgets(
    'deleting an entry asks confirmation naming the date, then dispatches '
    'the date and reloads the day view',
    (tester) async {
      final api = _FakeCalendarApi()..day = _acknowledgedEntryDay;
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Entry', 'Delete entry');

      // The dialog names the entry's date before any delete call.
      expect(find.text('Delete the entry for 2025-12-01?'), findsOneWidget);
      expect(api.deleteEntryCalls, 0);

      await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
      await tester.pumpAndSettle();

      expect(api.deleteEntryCalls, 1);
      expect(api.lastDeletedEntryDate, '2025-12-01');

      // The delete answers with nothing, so the controller reloads
      // the day view; the entry is gone from the screen.
      expect(api.dayCalls, 2);
      expect(api.lastDayDate, '2025-12-01');
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
      expect(find.text('server-door.png'), findsNothing);
      expect(find.text('Delete entry'), findsNothing);

      // The acknowledged delete is confirmed by a transient message.
      expect(find.text('Entry deleted'), findsOneWidget);
    },
  );

  testWidgets('cancelling the entry delete confirmation sends no request', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..day = _acknowledgedEntryDay;
    await _pumpScreen(tester, api);

    await _tapInSection(tester, 'Entry', 'Delete entry');

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.deleteEntryCalls, 0);
    expect(api.dayCalls, 1);
    expect(find.text('Delete entry'), findsOneWidget);
  });

  testWidgets(
    'assigning an advent image dispatches date and image and refreshes the ledger',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, api);

      await _pickDate(tester, _section('Advent assignments'), '12/25/2025');
      await tester.enterText(
        find.descendant(
          of: _section('Advent assignments'),
          matching: find.byType(TextField),
        ),
        'door25.png',
      );
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentCalls, 1);
      expect(api.lastAssignmentDate, '2025-12-25');
      expect(api.lastAssignmentImage, 'door25.png');

      // The ledger reloads from the server and shows the new row.
      expect(api.assignmentCalls, 2);
      expect(find.text('2025-12-25'), findsOneWidget);
      expect(find.text('door25.png'), findsOneWidget);

      // The acknowledged assignment is confirmed by a transient
      // message.
      expect(find.text('Assignment updated'), findsOneWidget);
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

      await _pickDate(tester, _section('Advent assignments'), '12/25/2025');
      await tester.enterText(
        find.descendant(
          of: _section('Advent assignments'),
          matching: find.byType(TextField),
        ),
        'door25.png',
      );
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged ledger.
      expect(find.text('door01.png'), findsOneWidget);
      expect(find.text('door24.png'), findsOneWidget);
      expect(find.text('door25.png'), findsNothing);
    },
  );
}
