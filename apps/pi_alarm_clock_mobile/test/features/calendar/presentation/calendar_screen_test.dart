import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_render.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:provider/provider.dart';

const _advent = CalendarInfo(
  id: 'advent',
  name: 'Advent',
  startDate: '2025-12-01',
  endDate: '2025-12-24',
  active: true,
  summary: CalendarContentSummary(poolItems: 24, entries: 2, assignments: 20),
);

const _summer = CalendarInfo(
  id: 'summer',
  name: 'Summer',
  startDate: '2026-06-01',
  endDate: '2026-08-31',
  active: false,
  summary: CalendarContentSummary(poolItems: 0, entries: 0, assignments: 0),
);

/// Fake [CalendarApi] whose activation mirrors the server: the
/// activate call answers with the list carrying the new active flag,
/// and the controller adopts it. Every other endpoint is
/// unimplemented.
class _FakeCalendarApi implements CalendarApi {
  List<CalendarInfo> calendars = [_advent, _summer];

  /// When set, the load's answer is held until the completer
  /// completes, so a test can observe the screen's loading state.
  Completer<void>? hold;

  Object? listError;

  int listCalls = 0;

  final activatedIds = <String>[];

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    listCalls++;

    if (hold != null) await hold!.future;
    if (listError != null) return Future.error(listError!);

    return Future.value(calendars);
  }

  @override
  Future<List<CalendarInfo>> activateCalendar(String id) async {
    activatedIds.add(id);

    calendars = [
      for (final calendar in calendars)
        CalendarInfo(
          id: calendar.id,
          name: calendar.name,
          startDate: calendar.startDate,
          endDate: calendar.endDate,
          active: calendar.id == id,
          summary: calendar.summary,
        ),
    ];

    return Future.value(calendars);
  }

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) {
    throw UnimplementedError();
  }

  @override
  Future<void> deleteCalendar(String id) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<void> deleteEntry(String calendarId, String date) {
    throw UnimplementedError();
  }

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) {
    throw UnimplementedError();
  }

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) {
    throw UnimplementedError();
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

/// Pumps the calendar screen on a tall viewport so every tile is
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

Future<void> _tapTile(WidgetTester tester, String name) async {
  await tester.tap(
    find.descendant(of: _section(name), matching: find.text(name)),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    'the screen lists the server\'s calendars with the active one identified',
    (tester) async {
      await _pumpScreen(tester, _FakeCalendarApi());

      expect(find.text('Calendar'), findsOneWidget);

      // Each tile shows its name, range, and content summary.
      expect(_section('Advent'), findsOneWidget);
      expect(_section('Summer'), findsOneWidget);
      expect(find.text('2025-12-01 → 2025-12-24'), findsOneWidget);
      expect(find.text('2026-06-01 → 2026-08-31'), findsOneWidget);
      expect(
        find.text('24 pool items · 2 entries · 20 assignments'),
        findsOneWidget,
      );

      // Exactly one tile carries the active indicator.
      expect(find.text('Active'), findsOneWidget);
      expect(
        find.descendant(of: _section('Advent'), matching: find.text('Active')),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'tapping a calendar activates it and the active indicator follows the '
    'acknowledged list',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, api);

      await _tapTile(tester, 'Summer');

      expect(api.activatedIds, ['summer']);

      // The acknowledged list moved the active flag to Summer.
      expect(find.text('Active'), findsOneWidget);
      expect(
        find.descendant(of: _section('Summer'), matching: find.text('Active')),
        findsOneWidget,
      );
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
    expect(find.text('Loading calendars'), findsOneWidget);

    api.hold!.complete();
    await tester.pumpAndSettle();

    expect(find.byType(LoadingIndicator), findsNothing);
    expect(_section('Advent'), findsOneWidget);
  });

  testWidgets('a failing load shows the error without breaking the screen', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..listError = const HttpException('server offline');
    await _pumpScreen(tester, api);

    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Calendar'), findsOneWidget);
  });

  testWidgets(
    'an empty server renders the empty state on first load with no error',
    (tester) async {
      final api = _FakeCalendarApi()..calendars = [];
      await _pumpScreen(tester, api);

      expect(find.text('No calendars yet'), findsOneWidget);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsNothing,
      );
    },
  );
}
