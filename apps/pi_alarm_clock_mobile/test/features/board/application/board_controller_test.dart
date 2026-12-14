import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

class _FakeBoardApi implements BoardApi {
  _FakeBoardApi({this.timeline, this.failure});

  final BoardTimelineResponse? timeline;
  final Object? failure;

  int timelineCalls = 0;

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    timelineCalls++;

    if (failure != null) throw failure!;

    return timeline!;
  }

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views) {
    throw UnimplementedError();
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) {
    throw UnimplementedError();
  }

  @override
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro) {
    throw UnimplementedError();
  }

  @override
  Future<BoardPresetListResponse> listPresets() {
    throw UnimplementedError();
  }

  @override
  Future<BoardPreset> createPreset(String name, List<String> order) {
    throw UnimplementedError();
  }

  @override
  Future<BoardPreset> getPreset(String name) {
    throw UnimplementedError();
  }

  @override
  Future<BoardPreset> updatePreset(String name, List<String> order) {
    throw UnimplementedError();
  }

  @override
  Future<void> deletePreset(String name) {
    throw UnimplementedError();
  }
}

const _timeline = BoardTimelineResponse(
  views: {},
  presets: [],
  order: ['weather'],
  intro: [],
  availableViews: ['weather'],
);

void main() {
  test('load adopts the acknowledged timeline', () async {
    final api = _FakeBoardApi(timeline: _timeline);
    final controller = BoardController(api);

    await controller.load();

    expect(api.timelineCalls, 1);
    expect(controller.timeline, same(_timeline));
    expect(controller.error, isNull);
    expect(controller.isLoading, isFalse);
  });

  test('a failed load records the error without a timeline', () async {
    final failure = HttpException('server offline');
    final api = _FakeBoardApi(failure: failure);
    final controller = BoardController(api);

    await controller.load();

    expect(controller.timeline, isNull);
    expect(controller.error, same(failure));
    expect(controller.isLoading, isFalse);
  });

  test('load notifies listeners while loading and when settled', () async {
    final api = _FakeBoardApi(timeline: _timeline);
    final controller = BoardController(api);

    var notifications = 0;
    controller.addListener(() => notifications++);

    await controller.load();

    expect(notifications, 2);
  });
}
