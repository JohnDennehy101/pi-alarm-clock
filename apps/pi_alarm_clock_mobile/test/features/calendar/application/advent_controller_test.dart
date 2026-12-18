import 'dart:io';

import 'package:fake_async/fake_async.dart';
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

  /// The statuses the video-status polls answer with, consumed in
  /// order; once exhausted the last answer repeats, so a scripted
  /// sequence settles and stays settled.
  List<CalendarVideoStatus> videoStatuses = const [];

  int _videoStatusIndex = 0;

  Object? proposalError;
  Object? putError;
  Object? renderError;
  Object? castError;

  int proposeCalls = 0;
  int putCalls = 0;
  int renderCalls = 0;
  int castCalls = 0;
  int videoStatusCalls = 0;

  String? lastPutCalendarId;
  Map<String, String>? lastPutAssignments;

  String? lastRenderPanel;
  String? lastRenderDate;
  String? lastCastCalendarId;
  String? lastCastPanel;
  String? lastCastDate;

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
    videoStatusCalls++;

    if (videoStatuses.isEmpty) {
      return Future.value(
        const CalendarVideoStatus(
          panel: 'reveal',
          date: '2025-12-24',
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
  Future<void> castVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) async {
    castCalls++;
    lastCastCalendarId = calendarId;
    lastCastPanel = panel;
    lastCastDate = date;

    if (castError != null) throw castError!;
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
  }) async {
    renderCalls++;
    lastRenderPanel = panel;
    lastRenderDate = date;

    if (renderError != null) throw renderError!;

    return Future.value(
      const CalendarVideoStatus(
        panel: 'reveal',
        date: '2025-12-24',
        url: '',
        state: 'encoding',
      ),
    );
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

const _encodingStatus = CalendarVideoStatus(
  panel: 'reveal',
  date: '2025-12-24',
  url: '',
  state: 'encoding',
);

const _readyStatus = CalendarVideoStatus(
  panel: 'reveal',
  date: '2025-12-24',
  url: 'http://pi:8080/clips/reveal-2025-12-24.mp4',
  state: 'ready',
);

const _failedStatus = CalendarVideoStatus(
  panel: 'reveal',
  date: '2025-12-24',
  url: '',
  state: 'failed',
);

const _unavailableStatus = CalendarVideoStatus(
  panel: 'reveal',
  date: '2025-12-24',
  url: '',
  state: 'unavailable',
);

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

  group('the render workbench state', () {
    AdventController makeController(_FakeCalendarApi api) {
      return AdventController(
        api,
        calendarId: 'advent-1',
        videoPollInterval: const Duration(seconds: 5),
      );
    }

    test('triggering starts the poll with the picked panel and date', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()..videoStatuses = const [_encodingStatus];
        final controller = makeController(api);
        controller.selectVideoPanel('reveal');
        controller.selectVideoDate('2025-12-24');

        controller.renderVideo();
        async.flushMicrotasks();

        expect(api.renderCalls, 1);
        expect(api.lastRenderPanel, 'reveal');
        expect(api.lastRenderDate, '2025-12-24');
        expect(controller.videoStatus?.state, 'encoding');
        expect(controller.isPollingVideoStatus, isTrue);

        controller.dispose();
      });
    });

    test('a ready status stops the poll and shows the finished clip', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()
          ..videoStatuses = const [_encodingStatus, _readyStatus];
        final controller = makeController(api);

        controller.renderVideo();
        async.flushMicrotasks();
        expect(controller.isPollingVideoStatus, isTrue);

        async.elapse(const Duration(seconds: 5));
        async.flushMicrotasks();

        expect(controller.videoStatus, _readyStatus);
        expect(controller.isPollingVideoStatus, isFalse);
        expect(api.videoStatusCalls, 2);

        // The settled poll does not fire again.
        async.elapse(const Duration(seconds: 30));
        async.flushMicrotasks();
        expect(api.videoStatusCalls, 2);

        controller.dispose();
      });
    });

    test('a failed status stops the poll and shows the failure', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()
          ..videoStatuses = const [_encodingStatus, _failedStatus];
        final controller = makeController(api);

        controller.renderVideo();
        async.flushMicrotasks();

        async.elapse(const Duration(seconds: 5));
        async.flushMicrotasks();

        expect(controller.videoStatus, _failedStatus);
        expect(controller.isPollingVideoStatus, isFalse);
        expect(api.videoStatusCalls, 2);

        controller.dispose();
      });
    });

    test('an unavailable status stops the poll without retrying', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()
          ..videoStatuses = const [_unavailableStatus];
        final controller = makeController(api);

        controller.renderVideo();
        async.flushMicrotasks();

        expect(controller.videoStatus, _unavailableStatus);
        expect(controller.isPollingVideoStatus, isFalse);
        expect(api.videoStatusCalls, 1);

        async.elapse(const Duration(seconds: 30));
        async.flushMicrotasks();
        expect(api.videoStatusCalls, 1);

        controller.dispose();
      });
    });

    test('changing the panel or date resets the shown status and '
        'stops the poll', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()..videoStatuses = const [_encodingStatus];
        final controller = makeController(api);

        controller.renderVideo();
        async.flushMicrotasks();
        expect(controller.videoStatus?.state, 'encoding');
        expect(controller.isPollingVideoStatus, isTrue);

        controller.selectVideoDate('2025-12-25');

        expect(controller.videoDate, '2025-12-25');
        expect(controller.videoStatus, isNull);
        expect(controller.videoError, isNull);
        expect(controller.isPollingVideoStatus, isFalse);

        // Polls for the previous target stop with the reset.
        async.elapse(const Duration(seconds: 30));
        async.flushMicrotasks();
        expect(api.videoStatusCalls, 1);

        controller.dispose();
      });
    });

    test('re-picking the shown panel keeps the shown status', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()
          ..videoStatuses = const [_encodingStatus, _readyStatus];
        final controller = makeController(api)..selectVideoPanel('reveal');

        controller.renderVideo();
        async.flushMicrotasks();
        async.elapse(const Duration(seconds: 5));
        async.flushMicrotasks();
        expect(controller.videoStatus, _readyStatus);

        controller.selectVideoPanel('reveal');

        expect(controller.videoStatus, _readyStatus);

        controller.selectVideoPanel('countdown');

        expect(controller.videoPanel, 'countdown');
        expect(controller.videoStatus, isNull);

        controller.dispose();
      });
    });

    test('cast carries the picked panel and date and surfaces the '
        'acknowledged answer', () async {
      final api = _FakeCalendarApi();
      final controller = makeController(api)
        ..selectVideoPanel('countdown')
        ..selectVideoDate('2025-12-25');

      final cast = await controller.castVideo();

      expect(cast, isTrue);
      expect(api.castCalls, 1);
      expect(api.lastCastCalendarId, 'advent-1');
      expect(api.lastCastPanel, 'countdown');
      expect(api.lastCastDate, '2025-12-25');
      expect(controller.videoError, isNull);

      controller.dispose();
    });

    test('a cast refusal surfaces as the video error', () async {
      final refusal = HttpException('clip is encoding');
      final api = _FakeCalendarApi()..castError = refusal;
      final controller = makeController(api);

      final cast = await controller.castVideo();

      expect(cast, isFalse);
      expect(api.castCalls, 1);
      expect(controller.videoError, same(refusal));

      controller.dispose();
    });

    test('the render and cast calls are no-ops without an addressed '
        'calendar', () async {
      final api = _FakeCalendarApi();
      final controller = AdventController(api);

      await controller.renderVideo();
      expect(await controller.castVideo(), isFalse);

      expect(api.renderCalls, 0);
      expect(api.castCalls, 0);
      expect(api.videoStatusCalls, 0);

      controller.dispose();
    });
  });
}
