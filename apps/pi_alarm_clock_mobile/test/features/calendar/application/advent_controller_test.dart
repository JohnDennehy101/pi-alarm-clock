import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/advent_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

/// Fake [CalendarApi] for the advent view's content calls: the
/// ledger and proposal it answers with, per-endpoint failures, the
/// PUT body and call counters the apply flow asserts against, and
/// the acknowledged ledger the assignments PUT settles on.
class _FakeCalendarApi implements CalendarApi {
  CalendarDayStatus day = const CalendarDayStatus(
    date: '2025-12-24',
    available: true,
  );

  /// The ledger the listing answers with.
  List<CalendarAssignment> assignments = const [];

  /// The proposal the random-proposal call answers with.
  List<CalendarAssignment> proposal = const [];

  /// The ledger the assignments PUT acknowledges with.
  List<CalendarAssignment> acknowledgedLedger = const [];

  Object? proposalError;
  Object? putError;

  int proposeCalls = 0;
  int putCalls = 0;

  String? lastPutCalendarId;
  Map<String, String>? lastPutAssignments;

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) {
    return Future.value(day);
  }

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) {
    return Future.value(assignments);
  }

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) async {
    putCalls++;
    lastPutCalendarId = calendarId;
    lastPutAssignments = assignments;

    if (putError != null) throw putError!;

    return acknowledgedLedger;
  }

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(
    String calendarId,
  ) async {
    proposeCalls++;

    if (proposalError != null) throw proposalError!;

    return proposal;
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    return Future.value(
      const CalendarVideoStatus(
        panel: 'reveal',
        date: '2025-12-24',
        url: '',
        state: 'missing',
      ),
    );
  }

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) {
    throw UnimplementedError();
  }

  // Endpoints a test does not exercise throw UnimplementedError().
  @override
  Future<List<CalendarInfo>> listCalendars() {
    throw UnimplementedError();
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
  Future<void> deleteCalendar(String id) {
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
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    throw UnimplementedError();
  }
}

const _ledger = [
  CalendarAssignment(date: '2025-12-01', mediaId: 'media-1'),
  CalendarAssignment(date: '2025-12-02', mediaId: 'media-2'),
];

const _proposal = [
  CalendarAssignment(date: '2025-12-02', mediaId: 'media-9'),
  CalendarAssignment(date: '2025-12-03', mediaId: 'media-8'),
];

_FakeCalendarApi _loadedApi() {
  return _FakeCalendarApi()
    ..assignments = _ledger
    ..proposal = _proposal;
}

void main() {
  test('a proposal stays preview state and records nothing', () async {
    final api = _loadedApi();
    final controller = AdventController(api, calendarId: 'advent-1');
    await controller.load();

    final proposed = await controller.proposeAssignments();

    expect(proposed, isTrue);
    expect(api.proposeCalls, 1);
    expect(controller.proposal, _proposal);
    // The ledger is untouched and no assignments PUT went out.
    expect(controller.assignments, _ledger);
    expect(api.putCalls, 0);
    expect(controller.actionError, isNull);
  });

  test('apply overwrites only the covered dates and carries the '
      'uncovered assignments through', () async {
    final api = _loadedApi();
    final controller = AdventController(api, calendarId: 'advent-1');
    await controller.load();
    await controller.proposeAssignments();

    final applied = await controller.applyProposal();

    expect(applied, isTrue);
    expect(api.putCalls, 1);
    expect(api.lastPutCalendarId, 'advent-1');
    // 2025-12-02 takes the proposal's media, 2025-12-01 survives,
    // and 2025-12-03 joins as a new covered date.
    expect(api.lastPutAssignments, {
      '2025-12-01': 'media-1',
      '2025-12-02': 'media-9',
      '2025-12-03': 'media-8',
    });
  });

  test(
    'apply settles on the acknowledged ledger and clears the proposal',
    () async {
      const settled = [
        CalendarAssignment(date: '2025-12-01', mediaId: 'media-1'),
        CalendarAssignment(date: '2025-12-02', mediaId: 'media-9'),
        CalendarAssignment(date: '2025-12-03', mediaId: 'media-8'),
      ];
      final api = _loadedApi()..acknowledgedLedger = settled;
      final controller = AdventController(api, calendarId: 'advent-1');
      await controller.load();
      await controller.proposeAssignments();

      await controller.applyProposal();

      expect(controller.assignments, settled);
      expect(controller.proposal, isNull);
      expect(controller.actionError, isNull);
    },
  );

  test('a failed apply keeps the ledger and the proposal for retry', () async {
    final failure = HttpException('server offline');
    final api = _loadedApi()..putError = failure;
    final controller = AdventController(api, calendarId: 'advent-1');
    await controller.load();
    await controller.proposeAssignments();

    final applied = await controller.applyProposal();

    expect(applied, isFalse);
    // The last acknowledged ledger stands and the proposal
    // survives so the user can retry or discard it.
    expect(controller.assignments, _ledger);
    expect(controller.proposal, _proposal);
    expect(controller.actionError, same(failure));
  });

  test('discard clears the preview and leaves the ledger unchanged', () async {
    final api = _loadedApi();
    final controller = AdventController(api, calendarId: 'advent-1');
    await controller.load();
    await controller.proposeAssignments();
    expect(controller.proposal, isNotNull);

    controller.discardProposal();

    expect(controller.proposal, isNull);
    expect(controller.assignments, _ledger);
    expect(api.putCalls, 0);
  });

  test(
    'a failed proposal records the action error without a preview',
    () async {
      final failure = HttpException('server offline');
      final api = _loadedApi()..proposalError = failure;
      final controller = AdventController(api, calendarId: 'advent-1');
      await controller.load();

      final proposed = await controller.proposeAssignments();

      expect(proposed, isFalse);
      expect(controller.proposal, isNull);
      expect(controller.assignments, _ledger);
      expect(controller.actionError, same(failure));
    },
  );

  test('apply without a proposal is a no-op', () async {
    final api = _FakeCalendarApi()..assignments = _ledger;
    final controller = AdventController(api, calendarId: 'advent-1');
    await controller.load();

    final applied = await controller.applyProposal();

    expect(applied, isFalse);
    expect(api.putCalls, 0);
    expect(controller.assignments, _ledger);
    expect(controller.actionError, isNull);
  });

  test('the proposal flow is a no-op without an addressed calendar', () async {
    final api = _FakeCalendarApi();
    final controller = AdventController(api);

    expect(await controller.proposeAssignments(), isFalse);
    expect(await controller.applyProposal(), isFalse);
    controller.discardProposal();
    expect(api.proposeCalls, 0);
    expect(api.putCalls, 0);
  });
}
