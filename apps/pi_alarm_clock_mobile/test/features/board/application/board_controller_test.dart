import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

class _FakeBoardApi implements BoardApi {
  _FakeBoardApi({this.timeline = _timeline});

  /// What getTimeline answers with; tests replace it to model the
  /// server's acknowledged state after a mutation.
  BoardTimelineResponse timeline;

  /// What the preset-order endpoint answers with.
  BoardTimelineResponse presetOrderResponse = _timeline;

  /// When set, the preset-order endpoint fails with it.
  Object? presetOrderError;

  /// What create and update preset answer with.
  BoardPreset presetResponse = const BoardPreset(
    name: 'holiday',
    order: ['weather'],
    builtIn: false,
  );

  /// When set, create and update preset fail with it.
  Object? presetError;

  int timelineCalls = 0;

  String? lastPresetOrderName;
  String? lastCreateName;
  List<BoardPresetSegment>? lastCreateSegments;
  String? lastUpdateName;
  List<BoardPresetSegment>? lastUpdateSegments;

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    timelineCalls++;
    return timeline;
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) {
    lastPresetOrderName = presetName;
    if (presetOrderError != null) return Future.error(presetOrderError!);
    return Future.value(presetOrderResponse);
  }

  @override
  Future<BoardPresetListResponse> listPresets() {
    throw UnimplementedError();
  }

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) {
    lastCreateName = name;
    lastCreateSegments = segments;
    if (presetError != null) return Future.error(presetError!);
    return Future.value(presetResponse);
  }

  @override
  Future<BoardPreset> getPreset(String name) {
    throw UnimplementedError();
  }

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) {
    lastUpdateName = name;
    lastUpdateSegments = segments;
    return Future.value(presetResponse);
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

/// A timeline whose server hands preview URLs: the offered views
/// (weather, bus.map) each carry one, so a composed segment looks
/// its preview up by view name.
const _previewTimeline = BoardTimelineResponse(
  views: {},
  presets: [],
  order: ['weather'],
  intro: [],
  availableViews: ['weather', 'bus.map'],
  viewPreviews: {
    'weather': 'http://board.local:8080/display/board.png?panel=weather',
    'bus.map': 'http://board.local:8080/display/board.png?panel=bus-map',
  },
);

/// The timeline the server acknowledges after a preset is created or
/// updated: the preset list carries the preset and the server names
/// it as active.
const _presetTimeline = BoardTimelineResponse(
  views: {},
  presets: [
    BoardPreset(name: 'holiday', order: ['weather'], builtIn: false),
  ],
  order: ['weather'],
  intro: [],
  availableViews: ['weather'],
  activePreset: 'holiday',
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

  test('viewPreviews carries a preview URL per view once loaded', () async {
    final api = _FakeBoardApi(timeline: _previewTimeline);
    final controller = BoardController(api);

    // No timeline yet, so no preview URLs.
    expect(controller.viewPreviews, isEmpty);

    await controller.load();

    expect(
      controller.viewPreviews['weather'],
      'http://board.local:8080/display/board.png?panel=weather',
    );
    // A composed bus.map segment looks its preview up the same way.
    expect(
      controller.viewPreviews['bus.map'],
      'http://board.local:8080/display/board.png?panel=bus-map',
    );
  });

  test('a timeline without preview URLs leaves viewPreviews empty', () async {
    final api = _FakeBoardApi(timeline: _timeline);
    final controller = BoardController(api);

    await controller.load();

    expect(controller.viewPreviews, isEmpty);
  });

  test('a failed load records the error without a timeline', () async {
    final failure = HttpException('server offline');
    final api = _FailingApi(failure);
    final controller = BoardController(api);

    await controller.load();

    expect(controller.timeline, isNull);
    expect(controller.error, same(failure));
    expect(controller.isLoading, isFalse);
  });

  test('load notifies listeners while loading and when settled', () async {
    final api = _FakeBoardApi();
    final controller = BoardController(api);

    var notifications = 0;
    controller.addListener(() => notifications++);

    await controller.load();

    expect(notifications, 2);
  });

  test(
    'castPreset sets the order and adopts the acknowledged timeline',
    () async {
      final api = _FakeBoardApi()..presetOrderResponse = _presetTimeline;
      final controller = BoardController(api);

      final acknowledged = await controller.castPreset('holiday');

      expect(acknowledged, isTrue);
      expect(api.lastPresetOrderName, 'holiday');
      expect(controller.timeline, same(_presetTimeline));
      expect(controller.actionError, isNull);
    },
  );

  test('a failed cast keeps the last timeline and records its error', () async {
    final api = _FakeBoardApi()
      ..presetOrderError = const HttpException('server rejected the order');
    final controller = BoardController(api);
    await controller.load();
    final before = controller.timeline;

    final acknowledged = await controller.castPreset('holiday');

    expect(acknowledged, isFalse);
    expect(controller.timeline, same(before));
    expect(controller.actionError, isNotNull);
  });

  test('createPreset posts the segments and adopts the acknowledged '
      'preset list', () async {
    final api = _FakeBoardApi()..timeline = _presetTimeline;
    final controller = BoardController(api);

    final acknowledged = await controller.createPreset('holiday', const [
      BoardPresetSegment(view: 'weather'),
      BoardPresetSegment(
        view: 'bus.map',
        durationSeconds: 120,
        refreshSeconds: 300,
      ),
    ]);

    expect(acknowledged, isTrue);
    expect(api.lastCreateName, 'holiday');
    expect(api.lastCreateSegments!.map((segment) => segment.toExpression()), [
      'weather',
      'bus.map:2m:5m',
    ]);

    // The create reloads the timeline so the preset list reflects the
    // server's acknowledged state.
    expect(api.timelineCalls, 1);
    expect(controller.timeline, same(_presetTimeline));
  });

  test('updatePreset posts the segments and adopts the acknowledged '
      'preset list', () async {
    final api = _FakeBoardApi()..timeline = _presetTimeline;
    final controller = BoardController(api);

    final acknowledged = await controller.updatePreset('holiday', const [
      BoardPresetSegment(view: 'weather', durationSeconds: 45),
    ]);

    expect(acknowledged, isTrue);
    expect(api.lastUpdateName, 'holiday');
    expect(api.lastUpdateSegments!.map((segment) => segment.toExpression()), [
      'weather:45s',
    ]);
    expect(api.timelineCalls, 1);
    expect(controller.timeline, same(_presetTimeline));
  });

  test(
    'a failed create keeps the last timeline and records its error',
    () async {
      final api = _FakeBoardApi()
        ..presetError = const HttpException('preset already exists');
      final controller = BoardController(api);
      await controller.load();
      final before = controller.timeline;

      final acknowledged = await controller.createPreset('holiday', const [
        BoardPresetSegment(view: 'weather'),
      ]);

      expect(acknowledged, isFalse);
      expect(controller.timeline, same(before));
      expect(controller.actionError, isNotNull);
    },
  );
}

/// A board API whose only call — the timeline load — fails with
/// [failure].
class _FailingApi implements BoardApi {
  _FailingApi(this.failure);

  final Object failure;

  @override
  Future<BoardTimelineResponse> getTimeline() => Future.error(failure);

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) =>
      throw UnimplementedError();

  @override
  Future<BoardPresetListResponse> listPresets() => throw UnimplementedError();

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) => throw UnimplementedError();

  @override
  Future<BoardPreset> getPreset(String name) => throw UnimplementedError();

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) => throw UnimplementedError();

  @override
  Future<void> deletePreset(String name) => throw UnimplementedError();
}
