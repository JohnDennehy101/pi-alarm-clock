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
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:provider/provider.dart';

/// An advent calendar referenced by one alarm's board cast.
const _advent = CalendarInfo(
  id: 'advent',
  name: 'Christmas',
  type: 'advent',
  startDate: '2025-12-01',
  endDate: '2025-12-24',
  summary: CalendarContentSummary(poolItems: 24, entries: 2, assignments: 20),
  alarms: [CalendarAlarmRef(id: 'morning', name: 'Morning')],
);

/// A standard calendar no alarm references.
const _summer = CalendarInfo(
  id: 'summer',
  name: 'Summer',
  type: 'standard',
  startDate: '2026-06-01',
  endDate: '2026-08-31',
  summary: CalendarContentSummary(poolItems: 0, entries: 0, assignments: 0),
);

/// A standard calendar several alarms reference.
const _winter = CalendarInfo(
  id: 'winter',
  name: 'Winter',
  type: 'standard',
  startDate: '2026-12-01',
  endDate: '2026-12-31',
  summary: CalendarContentSummary(poolItems: 31, entries: 0, assignments: 0),
  alarms: [
    CalendarAlarmRef(id: 'noon', name: 'Noon'),
    CalendarAlarmRef(id: 'evening', name: 'Evening'),
  ],
);

/// A calendar whose summary counts are all one, exercising the
/// singular forms.
const _single = CalendarInfo(
  id: 'single',
  name: 'Single',
  type: 'standard',
  startDate: '2026-01-01',
  endDate: '2026-01-31',
  summary: CalendarContentSummary(poolItems: 1, entries: 1, assignments: 1),
);

/// Fake [CalendarApi] for the calendar list: the listing it answers
/// with, and the delete dispatch with an optional refusal. Every
/// other endpoint is unimplemented.
class _FakeCalendarApi implements CalendarApi {
  List<CalendarInfo> calendars = [_advent, _summer, _winter];

  /// When set, the load's answer is held until the completer
  /// completes, so a test can observe the screen's loading state.
  Completer<void>? hold;

  Object? listError;

  int listCalls = 0;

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
  Future<List<CalendarAssignment>> proposeRandomAssignments(String calendarId) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) {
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
  testWidgets('the screen lists the server\'s calendars', (tester) async {
    await _pumpScreen(tester, _FakeCalendarApi());

    expect(find.text('Calendar'), findsOneWidget);

    // Each tile shows its name, range, and content summary.
    expect(_section('Christmas'), findsOneWidget);
    expect(_section('Summer'), findsOneWidget);
    expect(_section('Winter'), findsOneWidget);
    expect(find.text('2025-12-01 → 2025-12-24'), findsOneWidget);
    expect(find.text('2026-06-01 → 2026-08-31'), findsOneWidget);
    expect(
      find.text('24 pool items · 2 entries · 20 assignments'),
      findsOneWidget,
    );
  });

  testWidgets('the content summary reads a count of one singular and keeps '
      'the plural otherwise', (tester) async {
    final api = _FakeCalendarApi()..calendars = [_single, _advent];
    await _pumpScreen(tester, api);

    // Every count of one reads singular...
    expect(find.text('1 pool item · 1 entry · 1 assignment'), findsOneWidget);

    // ...and the multi-item counts keep the plural.
    expect(
      find.text('24 pool items · 2 entries · 20 assignments'),
      findsOneWidget,
    );
  });

  testWidgets('each tile shows its type', (tester) async {
    await _pumpScreen(tester, _FakeCalendarApi());

    expect(
      find.descendant(of: _section('Christmas'), matching: find.text('Advent')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: _section('Summer'), matching: find.text('Standard')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: _section('Winter'), matching: find.text('Standard')),
      findsOneWidget,
    );
  });

  testWidgets('no tile carries an activation action or active badge', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeCalendarApi());

    // The active-calendar designation is gone: no tile marks one
    // calendar active and no action activates it.
    expect(find.text('Active'), findsNothing);
    expect(find.byTooltip('Activate'), findsNothing);
  });

  testWidgets('the association covers no, one, and several alarms', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeCalendarApi());

    // No referencing alarm, one alarm's name, and a count.
    expect(
      find.descendant(
        of: _section('Summer'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _section('Christmas'),
        matching: find.text('Used by Morning'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _section('Winter'),
        matching: find.text('Used by 2 alarms'),
      ),
      findsOneWidget,
    );
  });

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
    expect(_section('Christmas'), findsOneWidget);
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

  testWidgets('the per-date view action opens an advent calendar', (
    tester,
  ) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    await _tapTileAction(tester, 'Christmas', 'View dates');

    expect(find.text('Advent: advent'), findsOneWidget);
  });

  testWidgets('the per-date view action opens a standard calendar', (
    tester,
  ) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    // The per-date view entry point renders for every calendar,
    // regardless of its type.
    await _tapTileAction(tester, 'Summer', 'View dates');

    expect(find.text('Advent: summer'), findsOneWidget);
  });

  testWidgets('every calendar carries the delete action', (tester) async {
    await _pumpRoutedScreen(tester, _FakeCalendarApi());

    // Every tile offers the delete; the server refuses the delete
    // of a calendar an alarm references with a 409.
    expect(find.byTooltip('Delete calendar'), findsNWidgets(3));
    for (final name in ['Christmas', 'Summer', 'Winter']) {
      expect(
        find.descendant(
          of: _section(name),
          matching: find.byTooltip('Delete calendar'),
        ),
        findsOneWidget,
      );
    }
  });

  testWidgets('a calendar deletes after confirmation', (tester) async {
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
          '{"error":"the calendar cannot be deleted while alarms '
          'reference it: Morning"}',
          409,
        ),
      );
    await _pumpRoutedScreen(tester, api);

    // Christmas is the calendar the Morning alarm references.
    await _tapTileAction(tester, 'Christmas', 'Delete calendar');
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);

    // The 409's own explanation — naming the referencing alarms —
    // shows inline and the tile stays.
    expect(
      find.text(
        'the calendar cannot be deleted while alarms reference it: Morning',
      ),
      findsOneWidget,
    );
    expect(_section('Christmas'), findsOneWidget);
    expect(find.text('Calendar deleted'), findsNothing);
  });
}
