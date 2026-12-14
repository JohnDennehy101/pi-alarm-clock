import 'dart:io';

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
  Future<CalendarVideoRender> renderVideo({String? panel, String? date}) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus({String? panel, String? date}) {
    throw UnimplementedError();
  }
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
    final api = _FakeCalendarApi(failure: HttpException('server offline'));
    final controller = CalendarController(api);

    await controller.load();

    expect(controller.config, isNull);
    expect(controller.day, isNull);
    expect(controller.assignments, isEmpty);
    expect(controller.error, contains('server offline'));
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
    final api = _FakeCalendarApi(failure: HttpException('bad date'));
    final controller = CalendarController(api);

    await controller.selectDate('nope');

    expect(controller.day, isNull);
    expect(controller.actionError, contains('bad date'));
  });
}
