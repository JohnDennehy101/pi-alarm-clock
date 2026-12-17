import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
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
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

/// Fake [CalendarApi] for the calendar list surface: the listing it
/// answers with, a per-operation failure, and the ids and drafts the
/// mutations dispatched with.
class _FakeCalendarApi implements CalendarApi {
  List<CalendarInfo> calendars = const [];

  /// The list the activate call answers with; defaults to the
  /// listing with the activated calendar flagged active.
  List<CalendarInfo>? activatedList;

  Object? listError;
  Object? activateError;
  Object? createError;
  Object? deleteError;
  Object? fetchError;

  /// The acknowledged calendar create and update answer with.
  CalendarInfo? created;
  CalendarInfo? updated;

  /// The stored calendar the single-calendar read answers with.
  CalendarInfo? fetched;

  int listCalls = 0;
  int fetchCalls = 0;

  final fetchedIds = <String>[];

  final activatedIds = <String>[];
  final deletedIds = <String>[];
  final createdDrafts = <CalendarDraft>[];
  final updatedIds = <String>[];
  final updatedDrafts = <CalendarDraft>[];

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    listCalls++;

    if (listError != null) throw listError!;

    return calendars;
  }

  @override
  Future<List<CalendarInfo>> activateCalendar(String id) async {
    activatedIds.add(id);

    if (activateError != null) throw activateError!;

    return activatedList ??
        [
          for (final calendar in calendars)
            calendar.id == id
                ? CalendarInfo(
                    id: calendar.id,
                    name: calendar.name,
                    startDate: calendar.startDate,
                    endDate: calendar.endDate,
                    active: true,
                    summary: calendar.summary,
                  )
                : CalendarInfo(
                    id: calendar.id,
                    name: calendar.name,
                    startDate: calendar.startDate,
                    endDate: calendar.endDate,
                    active: false,
                    summary: calendar.summary,
                  ),
        ];
  }

  @override
  Future<CalendarInfo> getCalendar(String id) async {
    fetchedIds.add(id);
    fetchCalls++;

    if (fetchError != null) throw fetchError!;

    return fetched!;
  }

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) async {
    createdDrafts.add(draft);

    if (createError != null) throw createError!;

    return created!;
  }

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) async {
    updatedIds.add(id);
    updatedDrafts.add(draft);

    return updated!;
  }

  @override
  Future<void> deleteCalendar(String id) async {
    deletedIds.add(id);

    if (deleteError != null) throw deleteError!;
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

const _draft = CalendarDraft(
  name: 'Summer',
  startDate: '2026-06-01',
  endDate: '2026-08-31',
  pool: ['media-1', 'media-2'],
);

void main() {
  test('load adopts the acknowledged list with the active flag', () async {
    final api = _FakeCalendarApi()..calendars = [_advent, _summer];
    final controller = CalendarController(api);

    await controller.load();

    expect(api.listCalls, 1);
    expect(controller.calendars, [_advent, _summer]);
    expect(controller.calendars.first.active, isTrue);
    expect(controller.calendars.last.active, isFalse);
    expect(controller.error, isNull);
    expect(controller.isLoading, isFalse);
  });

  test('fetchCalendar reads the addressed calendar with its pool', () async {
    final stored = CalendarInfo(
      id: 'summer',
      name: 'Summer',
      startDate: '2026-06-01',
      endDate: '2026-08-31',
      active: false,
      summary: const CalendarContentSummary(
        poolItems: 2,
        entries: 0,
        assignments: 0,
      ),
      pool: const ['media-1', 'media-2'],
    );
    final api = _FakeCalendarApi()..fetched = stored;
    final controller = CalendarController(api);

    final result = await controller.fetchCalendar('summer');

    expect(api.fetchedIds, ['summer']);
    expect(result, same(stored));
    // The read leaves the list state untouched.
    expect(controller.calendars, isEmpty);
    expect(controller.error, isNull);
  });

  test('a failed fetchCalendar propagates the failure', () async {
    final failure = HttpException('server offline');
    final api = _FakeCalendarApi()..fetchError = failure;
    final controller = CalendarController(api);

    await expectLater(
      controller.fetchCalendar('summer'),
      throwsA(same(failure)),
    );
  });

  test('a failed load records the error without state', () async {
    final failure = HttpException('server offline');
    final api = _FakeCalendarApi()..listError = failure;
    final controller = CalendarController(api);

    await controller.load();

    expect(controller.calendars, isEmpty);
    expect(controller.error, same(failure));
    expect(controller.isLoading, isFalse);
  });

  test('load notifies listeners while loading and when settled', () async {
    final api = _FakeCalendarApi()..calendars = const [];
    final controller = CalendarController(api);

    var notifications = 0;
    controller.addListener(() => notifications++);

    await controller.load();

    expect(notifications, 2);
  });

  test('a concurrent load is ignored while one is in flight', () async {
    final api = _FakeCalendarApi()..calendars = [_advent];
    final controller = CalendarController(api);

    await Future.wait([controller.load(), controller.load()]);

    expect(api.listCalls, 1);
  });

  test('activation adopts the acknowledged list', () async {
    final api = _FakeCalendarApi()..calendars = [_advent, _summer];
    final controller = CalendarController(api);
    await controller.load();

    final acknowledged = await controller.activate('summer');

    expect(acknowledged, isTrue);
    expect(api.activatedIds, ['summer']);
    // The fake flips the active flag the way the server's list
    // answer does.
    expect(controller.calendars.first.active, isFalse);
    expect(controller.calendars.last.active, isTrue);
    expect(controller.actionError, isNull);
  });

  test('activation adopts the list the call answers with', () async {
    const renumbered = CalendarInfo(
      id: 'summer',
      name: 'Summer',
      startDate: '2026-06-01',
      endDate: '2026-08-31',
      active: true,
      summary: CalendarContentSummary(poolItems: 5, entries: 0, assignments: 0),
    );
    final api = _FakeCalendarApi()
      ..calendars = [_advent, _summer]
      ..activatedList = [renumbered];
    final controller = CalendarController(api);
    await controller.load();

    await controller.activate('summer');

    expect(controller.calendars, [renumbered]);
  });

  test(
    'a failed activation records the action error and keeps the list',
    () async {
      final failure = HttpException(
        'API request failed (404): calendar not found',
      );
      final api = _FakeCalendarApi()
        ..calendars = [_advent, _summer]
        ..activateError = failure;
      final controller = CalendarController(api);
      await controller.load();

      final acknowledged = await controller.activate('summer');

      expect(acknowledged, isFalse);
      expect(controller.calendars, [_advent, _summer]);
      expect(controller.actionError, same(failure));
    },
  );

  test(
    'create posts the composed draft and adopts the acknowledged calendar',
    () async {
      final acknowledged = CalendarInfo(
        id: 'summer-new',
        name: 'Summer',
        startDate: '2026-06-01',
        endDate: '2026-08-31',
        active: false,
        summary: const CalendarContentSummary(
          poolItems: 2,
          entries: 0,
          assignments: 0,
        ),
      );
      final api = _FakeCalendarApi()
        ..calendars = [_advent]
        ..created = acknowledged;
      final controller = CalendarController(api);
      await controller.load();

      final created = await controller.createCalendar(_draft);

      expect(created, isTrue);
      expect(api.createdDrafts, [_draft]);
      expect(api.createdDrafts.single.name, 'Summer');
      expect(api.createdDrafts.single.pool, ['media-1', 'media-2']);
      // The acknowledged calendar leads the list.
      expect(controller.calendars.first, same(acknowledged));
      expect(controller.calendars.length, 2);
      expect(controller.actionError, isNull);
    },
  );

  test('update posts the draft for the addressed calendar and adopts the '
      'acknowledged calendar in place', () async {
    final acknowledged = CalendarInfo(
      id: 'advent',
      name: 'Advent Renamed',
      startDate: '2025-12-01',
      endDate: '2025-12-25',
      active: true,
      summary: const CalendarContentSummary(
        poolItems: 24,
        entries: 2,
        assignments: 20,
      ),
    );
    final api = _FakeCalendarApi()
      ..calendars = [_advent, _summer]
      ..updated = acknowledged;
    final controller = CalendarController(api);
    await controller.load();

    final updated = await controller.updateCalendar('advent', _draft);

    expect(updated, isTrue);
    expect(api.updatedIds, ['advent']);
    expect(api.updatedDrafts, [_draft]);
    // The acknowledged calendar replaces the old one in its slot.
    expect(controller.calendars, [acknowledged, _summer]);
    expect(controller.actionError, isNull);
  });

  test('a failed create records the action error and keeps the list', () async {
    final failure = HttpException(
      'API request failed (400): name cannot be empty',
    );
    final api = _FakeCalendarApi()
      ..calendars = [_advent]
      ..createError = failure;
    final controller = CalendarController(api);
    await controller.load();

    final created = await controller.createCalendar(_draft);

    expect(created, isFalse);
    expect(controller.calendars, [_advent]);
    expect(controller.actionError, same(failure));
  });

  test('an acknowledged delete drops the calendar from the list', () async {
    final api = _FakeCalendarApi()..calendars = [_advent, _summer];
    final controller = CalendarController(api);
    await controller.load();

    final deleted = await controller.deleteCalendar('summer');

    expect(deleted, isTrue);
    expect(api.deletedIds, ['summer']);
    expect(controller.calendars, [_advent]);
    expect(controller.actionError, isNull);
  });

  test(
    'a refused delete of the active calendar surfaces as an actionable error',
    () async {
      final refusal = ServerErrorException.fromResponse(
        http.Response('{"error":"the active calendar cannot be deleted"}', 409),
      );
      final api = _FakeCalendarApi()
        ..calendars = [_advent, _summer]
        ..deleteError = refusal;
      final controller = CalendarController(api);
      await controller.load();

      final deleted = await controller.deleteCalendar('advent');

      expect(deleted, isFalse);
      // The list is untouched and the error carries the server's
      // own explanation for the screen to show.
      expect(controller.calendars, [_advent, _summer]);
      expect(controller.actionError, same(refusal));
      expect(refusal.serverError, 'the active calendar cannot be deleted');
    },
  );

  test('dismissActionError clears the edit error', () async {
    final api = _FakeCalendarApi()
      ..calendars = [_advent]
      ..deleteError = const HttpException('server offline');
    final controller = CalendarController(api);
    await controller.load();

    await controller.deleteCalendar('advent');
    expect(controller.actionError, isNotNull);

    controller.dismissActionError();

    expect(controller.actionError, isNull);
  });
}
