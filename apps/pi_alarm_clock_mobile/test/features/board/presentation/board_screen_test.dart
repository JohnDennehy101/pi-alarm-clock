import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/board_screen.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/timeline_views_section.dart';
import 'package:provider/provider.dart';

const _weather = BoardViewSettings(
  durationSeconds: 30,
  refreshSeconds: 60,
  kind: 'weather',
);

const _clock = BoardViewSettings(
  durationSeconds: 10,
  refreshSeconds: 30,
  kind: 'clock',
);

const _news = BoardViewSettings(
  durationSeconds: 45,
  refreshSeconds: 120,
  kind: 'news',
);

const _presetMorning = BoardPreset(
  name: 'Morning',
  order: ['weather', 'clock', 'news'],
  builtIn: true,
);

const _presetEvening = BoardPreset(
  name: 'Evening',
  order: ['news', 'clock'],
  builtIn: false,
);

/// Builds a timeline response with the given pieces replaced.
BoardTimelineResponse _timeline({
  Map<String, BoardViewSettings>? views,
  List<BoardPreset>? presets,
  List<String>? order,
  List<String>? intro,
}) {
  return BoardTimelineResponse(
    views: views ?? const {'weather': _weather, 'clock': _clock, 'news': _news},
    presets: presets ?? const [_presetMorning, _presetEvening],
    order: order ?? const ['weather', 'clock', 'news'],
    intro: intro ?? const ['Good morning'],
    availableViews: const ['weather', 'clock', 'news'],
  );
}

/// Fake [BoardApi] with per-endpoint errors, call counters, and the
/// last dispatched arguments, so the screen tests can assert what
/// each edit dispatches and how the screen settles on the
/// acknowledged response.
class _FakeBoardApi implements BoardApi {
  BoardTimelineResponse timelineResponse = _timeline();

  /// When set, the timeline load holds its answer until the
  /// completer completes, so a test can observe the screen's
  /// loading state.
  Completer<void>? hold;

  Object? updateViewError;
  Object? setOrderError;
  Object? presetOrderError;
  Object? introError;
  Object? createPresetError;
  Object? updatePresetError;
  Object? deletePresetError;

  int getTimelineCalls = 0;
  int updateViewCalls = 0;
  int setOrderCalls = 0;
  int presetOrderCalls = 0;
  int introCalls = 0;
  int createPresetCalls = 0;
  int updatePresetCalls = 0;
  int deletePresetCalls = 0;

  String? lastUpdatedView;
  int? lastDurationRequested;
  int? lastRefreshRequested;
  List<String>? lastOrder;
  String? lastPresetOrderName;
  List<String>? lastIntro;
  String? lastCreateName;
  List<String>? lastCreateOrder;
  String? lastUpdateName;
  List<String>? lastUpdateOrder;
  String? lastDeleteName;

  /// The timeline the fake answers a view update with; the
  /// acknowledged values differ from the requested ones so the
  /// tests prove the screen settles on the server's state.
  BoardTimelineResponse acknowledgedViewUpdate = _timeline(
    views: {
      'weather': BoardViewSettings(
        durationSeconds: 40,
        refreshSeconds: 90,
        kind: 'weather',
      ),
      'clock': _clock,
      'news': _news,
    },
  );

  /// The timeline the fake answers a reorder with.
  BoardTimelineResponse acknowledgedOrder = _timeline(
    order: ['news', 'clock', 'weather'],
  );

  /// The timeline the fake answers an intro update with.
  BoardTimelineResponse acknowledgedIntro = _timeline(
    intro: const ['hello', 'world'],
  );

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    getTimelineCalls++;
    if (hold != null) await hold!.future;
    return timelineResponse;
  }

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) {
    updateViewCalls++;
    lastUpdatedView = view;
    lastDurationRequested = durationSeconds;
    lastRefreshRequested = refreshSeconds;
    if (updateViewError != null) return Future.error(updateViewError!);
    return Future.value(acknowledgedViewUpdate);
  }

  @override
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views) {
    setOrderCalls++;
    lastOrder = views;
    if (setOrderError != null) return Future.error(setOrderError!);
    return Future.value(acknowledgedOrder);
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) {
    presetOrderCalls++;
    lastPresetOrderName = presetName;
    if (presetOrderError != null) return Future.error(presetOrderError!);
    return Future.value(timelineResponse);
  }

  @override
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro) {
    introCalls++;
    lastIntro = intro;
    if (introError != null) return Future.error(introError!);
    return Future.value(acknowledgedIntro);
  }

  @override
  Future<BoardPresetListResponse> listPresets() => throw UnimplementedError();

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) {
    createPresetCalls++;
    lastCreateName = name;
    lastCreateOrder = segments
        .map((segment) => segment.toExpression())
        .toList();
    if (createPresetError != null) return Future.error(createPresetError!);
    return Future.value(
      BoardPreset(name: name, order: lastCreateOrder!, builtIn: false),
    );
  }

  @override
  Future<BoardPreset> getPreset(String name) => throw UnimplementedError();

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) {
    updatePresetCalls++;
    lastUpdateName = name;
    lastUpdateOrder = segments
        .map((segment) => segment.toExpression())
        .toList();
    if (updatePresetError != null) return Future.error(updatePresetError!);
    return Future.value(
      BoardPreset(name: name, order: lastUpdateOrder!, builtIn: false),
    );
  }

  @override
  Future<void> deletePreset(String name) {
    deletePresetCalls++;
    lastDeleteName = name;
    if (deletePresetError != null) return Future.error(deletePresetError!);
    return Future.value();
  }
}

/// An alarm with overridable Chromecast settings, so a test decides
/// whether it references a preset.
Alarm _alarm({
  required String id,
  required String name,
  bool chromecastEnabled = false,
  String boardTimeline = '',
}) {
  return Alarm(
    id: id,
    name: name,
    time: '07:00',
    enabled: true,
    days: const ['monday'],
    sonos: const SonosSettings(
      enabled: false,
      target: SonosTarget(type: 'group', id: ''),
      source: AudioSource(type: 'radio'),
      volume: 0,
      gradualVolume: false,
      volumeDuration: 0,
    ),
    hue: const HueSettings(
      enabled: false,
      lightIds: [],
      startBrightness: 0,
      brightness: 50,
      gradualBrightness: false,
      brightnessDuration: 0,
    ),
    kasa: const KasaSettings(enabled: false, plugIds: []),
    chromecast: ChromecastSettings(
      enabled: chromecastEnabled,
      deviceId: '',
      displayOffsetMinutes: 0,
      displayDurationMinutes: 0,
      boardTimeline: boardTimeline,
      boardIntro: '',
    ),
  );
}

/// Fake [AlarmApi] with a mutable alarm list, so a test changes what
/// the shared alarm controller sees and asserts how the preset
/// annotations settle. Unused endpoints throw [UnimplementedError].
class _FakeAlarmApi implements AlarmApi {
  _FakeAlarmApi(this.alarms);

  List<Alarm> alarms;

  @override
  Future<List<Alarm>> getAlarms() => Future.value(alarms);

  @override
  Future<Alarm> createAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

AlarmController _alarmController(AlarmApi api) =>
    AlarmController(AlarmRepository(api: api));

/// Pumps the board screen on a tall viewport so every section is
/// visible without scrolling, inside a Scaffold like the app shell
/// hosts it in. The alarm controller defaults to an empty list; pass
/// one to control which alarms reference the presets.
Future<void> _pumpScreen(
  WidgetTester tester,
  BoardApi api, {
  AlarmController? alarmController,
}) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final alarms = alarmController ?? _alarmController(_FakeAlarmApi(const []));
  await alarms.load();

  await tester.pumpWidget(
    ChangeNotifierProvider<BoardController>.value(
      value: BoardController(api),
      child: ChangeNotifierProvider<AlarmController>.value(
        value: alarms,
        child: MaterialApp(home: Scaffold(body: BoardScreen())),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(SectionCard, title);

Finder _presetTile(String name) => find.widgetWithText(PresetTile, name);

/// Taps one of a named preset's actions, scoping to that preset's
/// tile so the shared action labels stay unambiguous.
Future<void> _tapPresetAction(
  WidgetTester tester,
  String presetName,
  String action,
) async {
  await tester.tap(
    find.descendant(of: _presetTile(presetName), matching: find.text(action)),
  );
  await tester.pumpAndSettle();
}

Finder _viewTile(String view) => find.descendant(
  of: find.byType(TimelineViewsSection),
  matching: find.byKey(ValueKey(view)),
);

/// The view names in the rendered order, top to bottom.
List<String> _renderedOrder(WidgetTester tester) {
  final tiles = [
    for (final view in const ['weather', 'clock', 'news'])
      (y: tester.getTopLeft(_viewTile(view)).dy, view: view),
  ];
  tiles.sort((a, b) => a.y.compareTo(b.y));
  return [for (final tile in tiles) tile.view];
}

Future<void> _tapInSection(
  WidgetTester tester,
  String title,
  String label,
) async {
  await tester.tap(
    find.descendant(of: _section(title), matching: find.text(label)),
  );
  await tester.pumpAndSettle();
}

/// Opens the [index]-th dropdown inside [dialog] and picks the
/// menu item labeled [item].
Future<void> _pickDropdown(
  WidgetTester tester,
  Finder dialog,
  int index,
  String item,
) async {
  await tester.tap(
    find
        .descendant(
          of: dialog,
          matching: find.byType(DropdownButtonFormField<String>),
        )
        .at(index),
  );
  await tester.pumpAndSettle();
  await tester.tap(find.text(item).last);
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the screen renders the acknowledged timeline', (tester) async {
    await _pumpScreen(tester, _FakeBoardApi());

    expect(find.text('weather'), findsOneWidget);
    expect(find.text('clock'), findsOneWidget);
    expect(find.text('news'), findsOneWidget);
    expect(find.text('weather · 30s every 60s'), findsOneWidget);
    expect(find.text('Good morning'), findsOneWidget);
    expect(find.text('Morning'), findsOneWidget);
    expect(find.text('Evening'), findsOneWidget);
  });

  testWidgets('a pending load shows the shared loading indicator', (
    tester,
  ) async {
    final api = _FakeBoardApi()..hold = Completer<void>();
    tester.view.physicalSize = const Size(1000, 2400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      ChangeNotifierProvider<BoardController>.value(
        value: BoardController(api),
        child: ChangeNotifierProvider<AlarmController>.value(
          value: _alarmController(_FakeAlarmApi(const [])),
          child: MaterialApp(home: Scaffold(body: BoardScreen())),
        ),
      ),
    );
    await tester.pump();

    // The spinner animates forever, so the test advances with a
    // plain pump while the screen waits on the load.
    expect(find.byType(LoadingIndicator), findsOneWidget);
    expect(find.text('Loading timeline'), findsOneWidget);

    api.hold!.complete();
    await tester.pumpAndSettle();

    expect(find.byType(LoadingIndicator), findsNothing);
    expect(find.text('weather'), findsOneWidget);
  });

  testWidgets('a board with no presets shows the empty state', (tester) async {
    final api = _FakeBoardApi()..timelineResponse = _timeline(presets: []);
    await _pumpScreen(tester, api);

    expect(find.text('No presets saved yet'), findsOneWidget);
    expect(find.byType(PresetTile), findsNothing);
  });

  testWidgets('a failing load shows a friendly error with Retry and dismiss', (
    tester,
  ) async {
    final api = _FailingLoadApi();
    await _pumpScreen(tester, api);

    // The raw exception text stays out of the UI; the mapped
    // sentence shows with a Retry action.
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Retry'), findsOneWidget);
    expect(find.text('Board'), findsOneWidget);

    // Retry dispatches the reload; the load fails again, so the
    // error line stays.
    await tester.tap(find.text('Retry'));
    await tester.pumpAndSettle();
    expect(api.loadCalls, 2);
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );

    // Dismiss clears the error line without breaking the screen.
    await tester.tap(find.byTooltip('Dismiss'));
    await tester.pumpAndSettle();
    expect(
      find.text('The alarm clock server returned an error.'),
      findsNothing,
    );
    expect(find.text('Board'), findsOneWidget);
  });

  testWidgets(
    'picking a common timing dispatches it and settles on the acknowledged values',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpScreen(tester, api);

      await tester.tap(find.byTooltip('Edit weather'));
      await tester.pumpAndSettle();

      // weather's 30s/60s timing opens on the matching common
      // values, so the dialog needs no typing.
      final dialog = find.byType(AlertDialog);
      expect(find.text('30 seconds'), findsOneWidget);
      expect(find.text('1 minute'), findsOneWidget);

      await _pickDropdown(tester, dialog, 0, '5 minutes');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateViewCalls, 1);
      expect(api.lastUpdatedView, 'weather');
      expect(api.lastDurationRequested, 300);
      expect(api.lastRefreshRequested, 60);

      // The tile settles on the values the server acknowledged, not
      // the requested ones.
      expect(find.text('weather · 40s every 90s'), findsOneWidget);
      expect(find.text('weather · 300s every 60s'), findsNothing);

      // The acknowledged edit is confirmed by a transient message.
      expect(find.text('weather updated'), findsOneWidget);
    },
  );

  testWidgets(
    'editing a grouped view opens the dialog per full view name and dispatches the acknowledged timing',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(
          views: const {
            'bus.map': BoardViewSettings(
              durationSeconds: 60,
              refreshSeconds: 120,
              kind: 'bus',
            ),
            'weather': _weather,
          },
          order: const ['bus.map', 'weather'],
        )
        ..acknowledgedViewUpdate = _timeline(
          views: const {
            'bus.map': BoardViewSettings(
              durationSeconds: 45,
              refreshSeconds: 150,
              kind: 'bus',
            ),
            'weather': _weather,
          },
          order: const ['bus.map', 'weather'],
        );
      await _pumpScreen(tester, api);

      // The grouped list shows the short tile name, but the edit
      // action is still per full view.
      expect(find.text('Map'), findsOneWidget);
      expect(find.text('Bus'), findsOneWidget);
      await tester.tap(find.byTooltip('Edit bus.map'));
      await tester.pumpAndSettle();

      // The dialog names the full view, not the tile's short name.
      expect(find.text('Edit bus.map'), findsOneWidget);
      expect(find.text('Edit Map'), findsNothing);

      // The 60s/120s timing opens on the matching common values;
      // changing only the duration dispatches the dialog's
      // acknowledged timing under the full view name.
      final dialog = find.byType(AlertDialog);
      expect(find.text('1 minute'), findsOneWidget);
      expect(find.text('2 minutes'), findsOneWidget);
      await _pickDropdown(tester, dialog, 0, '5 minutes');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateViewCalls, 1);
      expect(api.lastUpdatedView, 'bus.map');
      expect(api.lastDurationRequested, 300);
      expect(api.lastRefreshRequested, 120);

      // The tile settles on the values the server acknowledged, and
      // the acknowledged edit is confirmed by a transient message.
      expect(find.text('bus · 45s every 150s'), findsOneWidget);
      expect(find.text('bus.map updated'), findsOneWidget);
    },
  );

  testWidgets('a custom timing saves when valid', (tester) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    await tester.tap(find.byTooltip('Edit weather'));
    await tester.pumpAndSettle();

    final dialog = find.byType(AlertDialog);
    await _pickDropdown(tester, dialog, 0, 'Custom…');
    await tester.enterText(
      find.descendant(of: dialog, matching: find.byType(TextFormField)),
      '45',
    );
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    // The custom duration dispatches; the refresh keeps its
    // common value.
    expect(api.updateViewCalls, 1);
    expect(api.lastDurationRequested, 45);
    expect(api.lastRefreshRequested, 60);
    expect(find.text('weather · 40s every 90s'), findsOneWidget);
  });

  testWidgets('an invalid custom timing shows a message and sends no request', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    await tester.tap(find.byTooltip('Edit weather'));
    await tester.pumpAndSettle();

    final dialog = find.byType(AlertDialog);
    await _pickDropdown(tester, dialog, 0, 'Custom…');
    await tester.enterText(
      find.descendant(of: dialog, matching: find.byType(TextFormField)),
      'abc',
    );
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    // The field explains the rejection and the dialog stays
    // open; no update was dispatched.
    expect(
      find.text('Enter a whole number of seconds above 0'),
      findsOneWidget,
    );
    expect(api.updateViewCalls, 0);
    expect(find.byType(AlertDialog), findsOneWidget);
  });

  testWidgets(
    'a failing view edit shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeBoardApi()
        ..updateViewError = const HttpException(
          'API request failed (500): server rejected the update',
        );
      await _pumpScreen(tester, api);

      await tester.tap(find.byTooltip('Edit weather'));
      await tester.pumpAndSettle();

      final dialog = find.byType(AlertDialog);
      await _pickDropdown(tester, dialog, 0, '2 minutes');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.updateViewCalls, 1);
      expect(api.lastDurationRequested, 120);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged timeline.
      expect(find.text('weather · 30s every 60s'), findsOneWidget);
      expect(find.text('Good morning'), findsOneWidget);
    },
  );

  testWidgets(
    'drag-to-reorder dispatches the dragged order and settles on the acknowledged one',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpScreen(tester, api);

      expect(_renderedOrder(tester), ['weather', 'clock', 'news']);

      // Drag the first tile's handle past the last tile, across the
      // group header rows the list interleaves. The drag needs
      // pumped steps between the moves so the list tracks the
      // gesture and commits the reorder on release.
      final start = tester.getCenter(
        find.descendant(
          of: _viewTile('weather'),
          matching: find.byIcon(Icons.drag_handle),
        ),
      );
      final endY = tester.getBottomLeft(_viewTile('news')).dy + 40;
      final gesture = await tester.startGesture(start);
      await tester.pump();
      // Move in small pumped steps so the list tracks the drag and
      // settles the proxy before the release commits the reorder.
      for (var step = 0; step < 8; step++) {
        await gesture.moveBy(Offset(0, (endY - start.dy) / 8));
        await tester.pump(const Duration(milliseconds: 50));
      }
      await tester.pumpAndSettle();
      await gesture.up();
      await tester.pumpAndSettle();

      expect(api.setOrderCalls, 1);
      expect(api.lastOrder, ['clock', 'news', 'weather']);

      // The list settles on the order the server acknowledged, and
      // the acknowledged edit is confirmed by a transient message.
      expect(_renderedOrder(tester), ['news', 'clock', 'weather']);
      expect(find.text('Order updated'), findsOneWidget);
    },
  );

  testWidgets(
    'editing the intro dispatches the lines and settles on the acknowledged ones',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpScreen(tester, api);

      await _tapInSection(tester, 'Intro', 'Edit');

      await tester.enterText(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.byType(TextField),
        ),
        'please\nand thanks',
      );
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.introCalls, 1);
      expect(api.lastIntro, ['please', 'and thanks']);

      // The section settles on the lines the server acknowledged, and
      // the acknowledged edit is confirmed by a transient message.
      expect(find.text('hello'), findsOneWidget);
      expect(find.text('world'), findsOneWidget);
      expect(find.text('Good morning'), findsNothing);
      expect(find.text('Intro updated'), findsOneWidget);
    },
  );

  testWidgets(
    'saving the current order as a preset dispatches with the current order',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpScreen(tester, api);

      await tester.enterText(
        find.descendant(
          of: _section('Presets'),
          matching: find.byType(TextField),
        ),
        'Evening vibes',
      );
      await _tapInSection(tester, 'Presets', 'Save current as preset');

      expect(api.createPresetCalls, 1);
      expect(api.lastCreateName, 'Evening vibes');
      expect(api.lastCreateOrder, ['weather', 'clock', 'news']);

      // The acknowledged save is confirmed by a transient message.
      expect(find.text('Preset saved'), findsOneWidget);
    },
  );

  testWidgets('applying a preset dispatches its name', (tester) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    await _tapPresetAction(tester, 'Morning', 'Apply');

    expect(api.presetOrderCalls, 1);
    expect(api.lastPresetOrderName, 'Morning');

    // The acknowledged order is confirmed by a transient message.
    expect(find.text('Preset applied'), findsOneWidget);
  });

  testWidgets('updating a preset dispatches the current order', (tester) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    // Only the non-built-in preset offers Update.
    await _tapPresetAction(tester, 'Evening', 'Update');

    expect(api.updatePresetCalls, 1);
    expect(api.lastUpdateName, 'Evening');
    expect(api.lastUpdateOrder, ['weather', 'clock', 'news']);

    // The acknowledged update is confirmed by a transient message.
    expect(find.text('Preset updated'), findsOneWidget);
  });

  testWidgets('deleting a preset asks confirmation naming the preset; '
      'built-ins have no delete', (tester) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    expect(
      find.descendant(of: _section('Presets'), matching: find.text('Delete')),
      findsOneWidget,
    );

    await _tapPresetAction(tester, 'Evening', 'Delete');

    // The dialog names the preset before any delete call is made.
    expect(find.text('Delete preset "Evening"?'), findsOneWidget);
    expect(api.deletePresetCalls, 0);

    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deletePresetCalls, 1);
    expect(api.lastDeleteName, 'Evening');

    // The acknowledged delete is confirmed by a transient message.
    expect(find.text('Preset deleted'), findsOneWidget);
  });

  testWidgets('cancelling the preset delete confirmation sends no request', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    await _tapPresetAction(tester, 'Evening', 'Delete');

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.deletePresetCalls, 0);
    expect(find.text('Evening'), findsOneWidget);
  });

  testWidgets('a preset referenced by alarms names them', (tester) async {
    final alarms = _alarmController(
      _FakeAlarmApi([
        _alarm(
          id: 'alarm-1',
          name: 'Wake up',
          chromecastEnabled: true,
          boardTimeline: 'Morning',
        ),
        _alarm(
          id: 'alarm-2',
          name: 'Weekend',
          chromecastEnabled: true,
          boardTimeline: 'Morning',
        ),
        // A disabled Chromecast never references a preset, so
        // Evening stays unused despite the matching value.
        _alarm(
          id: 'alarm-3',
          name: 'Night owl',
          chromecastEnabled: false,
          boardTimeline: 'Evening',
        ),
        // A custom order matches no preset name exactly.
        _alarm(
          id: 'alarm-4',
          name: 'Custom',
          chromecastEnabled: true,
          boardTimeline: 'weather, clock',
        ),
      ]),
    );
    await _pumpScreen(tester, _FakeBoardApi(), alarmController: alarms);

    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Used by Wake up, Weekend'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
  });

  testWidgets('an unreferenced preset shows the not-in-use note', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeBoardApi());

    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
  });

  testWidgets('the annotation refreshes when the alarm list changes', (
    tester,
  ) async {
    final alarmApi = _FakeAlarmApi([]);
    final alarms = _alarmController(alarmApi);
    await _pumpScreen(tester, _FakeBoardApi(), alarmController: alarms);

    expect(find.text('Not used by any alarm'), findsNWidgets(2));

    alarmApi.alarms = [
      _alarm(
        id: 'alarm-1',
        name: 'Wake up',
        chromecastEnabled: true,
        boardTimeline: 'Morning',
      ),
    ];
    await alarms.load();
    await tester.pumpAndSettle();

    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Used by Wake up'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
  });

  testWidgets(
    'a failing preset action shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeBoardApi()
        ..deletePresetError = const HttpException(
          'API request failed (500): server rejected the delete',
        );
      await _pumpScreen(tester, api);

      await _tapPresetAction(tester, 'Evening', 'Delete');
      await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
      await tester.pumpAndSettle();

      expect(api.deletePresetCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the timeline.
      expect(find.text('weather'), findsOneWidget);
      expect(find.text('Morning'), findsOneWidget);
    },
  );
}

/// A board API whose only call — the timeline load — fails, counting
/// how many times it was dispatched.
class _FailingLoadApi implements BoardApi {
  int loadCalls = 0;

  @override
  Future<BoardTimelineResponse> getTimeline() {
    loadCalls++;
    return Future.error(const HttpException('server offline'));
  }

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) => throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views) =>
      throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) =>
      throw UnimplementedError();

  @override
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro) =>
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
