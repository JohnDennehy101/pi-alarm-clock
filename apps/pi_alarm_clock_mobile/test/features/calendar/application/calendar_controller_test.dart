import 'dart:io';

import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_advent_reassignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_render.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

class _FakeCalendarApi implements CalendarApi {
  _FakeCalendarApi({this.config, this.day, this.assignments, this.failure});

  final CalendarConfigSettings? config;
  final CalendarDayStatus? day;
  final Map<String, String>? assignments;
  final Object? failure;

  int configCalls = 0;
  int dayCalls = 0;
  int assignmentCalls = 0;

  final requestedDates = <String?>[];

  /// The statuses the fake answers render-status polls with, in
  /// order; the last one repeats once the list runs out.
  List<CalendarVideoStatus> videoStatuses = const [];

  Object? videoRenderError;
  Object? videoStatusError;

  int videoRenderCalls = 0;
  int videoStatusCalls = 0;

  String? lastVideoPanel;
  String? lastVideoDate;

  @override
  Future<CalendarConfigSettings> getConfig() async {
    configCalls++;

    if (failure != null) throw failure!;

    return config!;
  }

  @override
  Future<CalendarConfigSettings> updateImages(String adventImages) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarDayStatus> getDay({String? date}) async {
    dayCalls++;
    requestedDates.add(date);

    if (failure != null) throw failure!;

    return day!;
  }

  @override
  Future<CalendarDayStatus> putEntry(
    String date,
    String image,
    String message,
  ) {
    throw UnimplementedError();
  }

  @override
  Future<void> deleteEntry(String date) {
    throw UnimplementedError();
  }

  @override
  Future<Map<String, String>> listAdventAssignments({String? season}) async {
    assignmentCalls++;

    if (failure != null) throw failure!;

    return assignments!;
  }

  @override
  Future<CalendarAdventReassignment> putAdventAssignment(
    String date,
    String image,
  ) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoRender?> renderVideo({String? panel, String? date}) {
    videoRenderCalls++;
    lastVideoPanel = panel;
    lastVideoDate = date;

    if (videoRenderError != null) return Future.error(videoRenderError!);

    return Future.value(
      const CalendarVideoRender(
        panel: 'calendar.reveal',
        url: 'http://server/videos/clip.mp4',
      ),
    );
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus({String? panel, String? date}) {
    videoStatusCalls++;
    lastVideoPanel = panel;
    lastVideoDate = date;

    if (videoStatusError != null) return Future.error(videoStatusError!);

    if (videoStatuses.isEmpty) throw UnimplementedError();

    final index = videoStatusCalls <= videoStatuses.length
        ? videoStatusCalls - 1
        : videoStatuses.length - 1;

    return Future.value(videoStatuses[index]);
  }
}

CalendarVideoStatus _videoStatus(String state) {
  return CalendarVideoStatus(
    panel: 'calendar.reveal',
    date: '2025-12-24',
    url: 'http://server/videos/clip.mp4',
    state: state,
  );
}

const _config = CalendarConfigSettings(
  themes: {},
  grid: 'doors',
  adventImages: 'media/images/advent_calendar',
  entries: [],
);

const _day = CalendarDayStatus(
  date: '2025-12-24',
  available: true,
  pinned: false,
  image: 'door24.png',
);

void main() {
  test('load adopts the acknowledged config, day, and assignments', () async {
    final api = _FakeCalendarApi(
      config: _config,
      day: _day,
      assignments: {'2025-12-24': 'door24.png'},
    );
    final controller = CalendarController(api);

    await controller.load(date: '2025-12-24');

    expect(api.configCalls, 1);
    expect(api.dayCalls, 1);
    expect(api.assignmentCalls, 1);
    expect(api.requestedDates, ['2025-12-24']);
    expect(controller.config, same(_config));
    expect(controller.day, same(_day));
    expect(controller.assignments, {'2025-12-24': 'door24.png'});
    expect(controller.error, isNull);
    expect(controller.isLoading, isFalse);
  });

  test('a failed load records the error without state', () async {
    final failure = HttpException('server offline');
    final api = _FakeCalendarApi(failure: failure);
    final controller = CalendarController(api);

    await controller.load();

    expect(controller.config, isNull);
    expect(controller.day, isNull);
    expect(controller.assignments, isEmpty);
    expect(controller.error, same(failure));
    expect(controller.isLoading, isFalse);
  });

  test('load notifies listeners while loading and when settled', () async {
    final api = _FakeCalendarApi(
      config: _config,
      day: _day,
      assignments: const {},
    );
    final controller = CalendarController(api);

    var notifications = 0;
    controller.addListener(() => notifications++);

    await controller.load();

    expect(notifications, 2);
  });

  test('selectDate adopts the acknowledged day', () async {
    final api = _FakeCalendarApi(day: _day);
    final controller = CalendarController(api);

    await controller.selectDate('2025-12-24');

    expect(controller.day, same(_day));
    expect(controller.actionError, isNull);
  });

  test('a failed selectDate records the action error', () async {
    final failure = HttpException('bad date');
    final api = _FakeCalendarApi(failure: failure);
    final controller = CalendarController(api);

    await controller.selectDate('nope');

    expect(controller.day, isNull);
    expect(controller.actionError, same(failure));
  });

  group('video render', () {
    const interval = Duration(seconds: 5);

    test(
      'triggering the render dispatches it and polls the status endpoint',
      () {
        fakeAsync((async) {
          final api = _FakeCalendarApi()
            ..videoStatuses = [_videoStatus('encoding')];
          final controller = CalendarController(
            api,
            videoPollInterval: interval,
          );

          controller.renderVideo(panel: 'calendar.reveal', date: '2025-12-24');
          async.flushMicrotasks();

          expect(api.videoRenderCalls, 1);
          expect(api.lastVideoPanel, 'calendar.reveal');
          expect(api.lastVideoDate, '2025-12-24');
          expect(api.videoStatusCalls, 1);
          expect(api.lastVideoPanel, 'calendar.reveal');
          expect(api.lastVideoDate, '2025-12-24');
          expect(controller.videoStatus?.state, 'encoding');
          expect(controller.isPollingVideoStatus, isTrue);

          async.elapse(interval);

          expect(api.videoStatusCalls, 2);
          expect(controller.isPollingVideoStatus, isTrue);
        });
      },
    );

    test('polling stops once the status reports the clip ready', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()..videoStatuses = [_videoStatus('ready')];
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.renderVideo();
        async.flushMicrotasks();

        expect(api.videoStatusCalls, 1);
        expect(controller.videoStatus?.state, 'ready');
        expect(controller.isPollingVideoStatus, isFalse);

        async.elapse(const Duration(minutes: 1));

        expect(api.videoStatusCalls, 1);
      });
    });

    test('a failing status poll records the error and stops polling', () {
      fakeAsync((async) {
        final statusError = const HttpException('server offline');
        final api = _FakeCalendarApi()..videoStatusError = statusError;
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.renderVideo();
        async.flushMicrotasks();

        expect(api.videoStatusCalls, 1);
        expect(controller.videoError, same(statusError));
        expect(controller.isPollingVideoStatus, isFalse);

        async.elapse(const Duration(minutes: 1));

        expect(api.videoStatusCalls, 1);
      });
    });

    test('a failing trigger records the error and never polls', () {
      fakeAsync((async) {
        final renderError = const HttpException(
          'API request failed (400): bogus panel',
        );
        final api = _FakeCalendarApi()..videoRenderError = renderError;
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.renderVideo();
        async.flushMicrotasks();

        expect(api.videoRenderCalls, 1);
        expect(api.videoStatusCalls, 0);
        expect(controller.videoError, same(renderError));
        expect(controller.isPollingVideoStatus, isFalse);
      });
    });

    test(
      'pausing stops the polling and resuming restarts it from the status',
      () {
        fakeAsync((async) {
          final api = _FakeCalendarApi()
            ..videoStatuses = [_videoStatus('encoding'), _videoStatus('ready')];
          final controller = CalendarController(
            api,
            videoPollInterval: interval,
          );

          controller.renderVideo();
          async.flushMicrotasks();
          expect(api.videoStatusCalls, 1);

          controller.pauseVideoPolling();
          expect(controller.isPollingVideoStatus, isFalse);

          async.elapse(const Duration(minutes: 1));
          expect(api.videoStatusCalls, 1);

          // The resumed poll reads the status endpoint afresh, and the
          // clip finished while the screen was away.
          controller.resumeVideoPolling();
          async.flushMicrotasks();

          expect(api.videoStatusCalls, 2);
          expect(controller.videoStatus?.state, 'ready');
          expect(controller.isPollingVideoStatus, isFalse);
        });
      },
    );

    test('resuming does nothing once the clip is ready or never triggered', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi()..videoStatuses = [_videoStatus('ready')];
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.resumeVideoPolling();
        async.flushMicrotasks();
        expect(api.videoStatusCalls, 0);

        controller.renderVideo();
        async.flushMicrotasks();
        expect(controller.videoStatus?.state, 'ready');

        controller.resumeVideoPolling();
        async.flushMicrotasks();
        expect(api.videoStatusCalls, 1);
      });
    });

    test('load adopts an in-flight render and keeps polling it', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi(
          config: _config,
          day: _day,
          assignments: const {},
        )..videoStatuses = [_videoStatus('encoding')];
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.load();
        async.flushMicrotasks();

        expect(controller.config, same(_config));
        expect(controller.videoStatus?.state, 'encoding');
        expect(controller.isPollingVideoStatus, isTrue);

        async.elapse(interval);

        expect(api.videoStatusCalls, 2);
      });
    });

    test('load adopts a finished render without polling it', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi(
          config: _config,
          day: _day,
          assignments: const {},
        )..videoStatuses = [_videoStatus('ready')];
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.load();
        async.flushMicrotasks();

        expect(controller.videoStatus?.state, 'ready');
        expect(controller.isPollingVideoStatus, isFalse);

        async.elapse(const Duration(minutes: 1));

        expect(api.videoStatusCalls, 1);
      });
    });

    test('a failing render status check does not taint the load', () {
      fakeAsync((async) {
        final api = _FakeCalendarApi(
          config: _config,
          day: _day,
          assignments: const {},
        )..videoStatusError = const HttpException('server offline');
        final controller = CalendarController(api, videoPollInterval: interval);

        controller.load();
        async.flushMicrotasks();

        expect(controller.error, isNull);
        expect(controller.config, same(_config));
        expect(controller.videoStatus, isNull);
        expect(controller.videoError, isNull);
        expect(controller.isPollingVideoStatus, isFalse);
      });
    });
  });
}
