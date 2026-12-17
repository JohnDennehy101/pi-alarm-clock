import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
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
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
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
/// and the controller adopts it. Delete records its dispatch and can
/// be set to refuse. Every other endpoint is unimplemented.
class _FakeCalendarApi implements CalendarApi {
  List<CalendarInfo> calendars = [_advent, _summer];

  /// When set, the load's answer is held until the completer
  /// completes, so a test can observe the screen's loading state.
  Completer<void>? hold;

  Object? listError;

  int listCalls = 0;

  final activatedIds = <String>[];

  Object? deleteError;

  int deleteCalls = 0;

  String? lastDeletedId;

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
  Future<void> deleteCalendar(String id) async {
    deleteCalls++;
    lastDeletedId = id;

    if (deleteError != null) throw deleteError!;
  }

  @override
  Future<CalendarInfo> getCalendar(String id) {
    throw UnimplementedError();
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

/// Stand-in for the calendar builder route, whose screen lands with
/// the builder task: it renders the `calendar` query parameter it
/// was opened with, so a list test can assert where the create and
/// edit actions navigate.
class _BuilderStandIn extends StatelessWidget {
  const _BuilderStandIn();

  @override
  Widget build(BuildContext context) {
    final calendarId = GoRouterState.of(context)
        .uri
        .queryParameters['calendar'];

    return Scaffold(
      body: Center(child: Text('Builder: ${calendarId ?? 'new'}')),
    );
  }
}

/// Stand-in for the calendar's advent view route, whose screen lands
/// with the advent-view task: it renders the `calendar` query
/// parameter it was opened with, so a list test can assert where the
/// advent action navigates.
class _AdventStandIn extends StatelessWidget {
  const _AdventStandIn();

  @override
  Widget build(BuildContext context) {
    final calendarId = GoRouterState.of(context)
        .uri
        .queryParameters['calendar'];

    return Scaffold(body: Center(child: Text('Advent: $calendarId')));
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

/// Pumps the screen on the router the app will use once the builder
/// and advent-view routes land: the same calendar location with
/// stand-ins registered at the paths the screen navigates to.
Future<void> _pumpRoutedScreen(WidgetTester tester, CalendarApi api) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final router = GoRouter(
    initialLocation: '/manage/calendar',
    routes: [
      GoRoute(
        path: '/manage/calendar',
        builder: (context, state) => const Scaffold(body: CalendarScreen()),
        routes: [
          GoRoute(
            path: 'builder',
            builder: (context, state) => const _BuilderStandIn(),
          ),
          GoRoute(
            path: 'advent',
            builder: (context, state) => const _AdventStandIn(),
          ),
        ],
      ),
    ],
  );

  await tester.pumpWidget(
    ChangeNotifierProvider<CalendarController>.value(
      value: CalendarController(api),
      child: MaterialApp.router(routerConfig: router),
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

Future<void> _tapTileAction(
  WidgetTester tester,
  String calendarName,
  String tooltip,
) async {
  await tester.tap(
    find.descendant(
      of: _section(calendarName),
      matching: find.byTooltip(tooltip),
    ),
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

  testWidgets('the create action opens the builder', (tester) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    await tester.tap(find.byTooltip('New calendar'));
    await tester.pumpAndSettle();

    expect(find.text('Builder: new'), findsOneWidget);
  });

  testWidgets('the edit action opens the builder for that calendar', (
    tester,
  ) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    await _tapTileAction(tester, 'Summer', 'Edit calendar');

    expect(find.text('Builder: summer'), findsOneWidget);
  });

  testWidgets('the tile\'s advent action opens the calendar\'s advent view', (
    tester,
  ) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    await _tapTileAction(tester, 'Advent', 'Advent view');

    expect(find.text('Advent: advent'), findsOneWidget);
  });

  testWidgets('the active calendar offers no delete', (tester) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    // Only the inactive calendar carries the delete affordance.
    expect(find.byTooltip('Delete calendar'), findsOneWidget);
    expect(
      find.descendant(
        of: _section('Summer'),
        matching: find.byTooltip('Delete calendar'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _section('Advent'),
        matching: find.byTooltip('Delete calendar'),
      ),
      findsNothing,
    );
  });

  testWidgets('an inactive calendar deletes after confirmation', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpRoutedScreen(tester, api);

    await _tapTileAction(tester, 'Summer', 'Delete calendar');

    // The confirmation names the calendar and dispatches nothing
    // until it is given.
    expect(find.text('Delete calendar "Summer"?'), findsOneWidget);
    expect(api.deleteCalls, 0);

    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);
    expect(api.lastDeletedId, 'summer');

    // The acknowledged delete drops the tile, confirmed by a
    // transient message.
    expect(_section('Summer'), findsNothing);
    expect(find.text('Calendar deleted'), findsOneWidget);
  });

  testWidgets('a cancelled confirmation dispatches no delete', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpRoutedScreen(tester, api);

    await _tapTileAction(tester, 'Summer', 'Delete calendar');
    await tester.tap(find.widgetWithText(TextButton, 'Cancel'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 0);
    expect(_section('Summer'), findsOneWidget);
  });

  testWidgets('a refused delete is explained inline and keeps the calendar', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..deleteError = ServerErrorException.fromResponse(
        http.Response(
          '{"error":"delete refused: the calendar is still active"}',
          409,
        ),
      );
    await _pumpRoutedScreen(tester, api);

    await _tapTileAction(tester, 'Summer', 'Delete calendar');
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);

    // The 409's own explanation shows inline and the tile stays.
    expect(
      find.text('delete refused: the calendar is still active'),
      findsOneWidget,
    );
    expect(_section('Summer'), findsOneWidget);
    expect(find.text('Calendar deleted'), findsNothing);
  });
}
