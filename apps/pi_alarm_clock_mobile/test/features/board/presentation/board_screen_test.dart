import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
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
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:provider/provider.dart';

import '../../../helpers/mock_network_images.dart';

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
  List<BoardPreset>? presets,
  List<String>? order,
  Map<String, BoardViewSettings>? views,
  Map<String, String>? viewPreviews,
}) {
  return BoardTimelineResponse(
    views: views ?? const {},
    presets: presets ?? const [_presetMorning, _presetEvening],
    order: order ?? const ['weather', 'clock', 'news'],
    intro: const [],
    availableViews: const ['weather', 'clock', 'news'],
    viewPreviews: viewPreviews ?? const {},
  );
}

/// Fake [BoardApi] with per-endpoint errors, call counters, and the
/// last dispatched arguments, so the screen tests can assert what
/// each action dispatches and how the screen settles on the
/// acknowledged response.
class _FakeBoardApi implements BoardApi {
  BoardTimelineResponse timelineResponse = _timeline();

  /// When set, the timeline load holds its answer until the
  /// completer completes, so a test can observe the screen's
  /// loading state.
  Completer<void>? hold;

  /// The timeline the fake answers a test cast with.
  BoardTimelineResponse presetOrderResponse = _timeline();

  Object? presetOrderError;
  Object? deletePresetError;

  int getTimelineCalls = 0;

  /// Counts order calls so a test can assert the order fires only
  /// from the preview's explicit test-cast action, never from
  /// browsing the list or the preview.
  int presetOrderCalls = 0;
  int deletePresetCalls = 0;

  String? lastPresetOrderName;
  String? lastDeleteName;

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    getTimelineCalls++;
    if (hold != null) await hold!.future;
    return timelineResponse;
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) {
    presetOrderCalls++;
    lastPresetOrderName = presetName;
    if (presetOrderError != null) return Future.error(presetOrderError!);
    return Future.value(presetOrderResponse);
  }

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
  Future<void> deletePreset(String name) {
    deletePresetCalls++;
    lastDeleteName = name;
    if (deletePresetError != null) return Future.error(deletePresetError!);
    return Future.value();
  }
}

/// An alarm with overridable Chromecast settings, so a test decides
/// whether it references a preset through its stored reference.
Alarm _alarm({
  required String id,
  required String name,
  bool chromecastEnabled = false,
  String? boardTimelinePreset,
  String boardIntro = '',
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
      boardTimeline: '',
      boardIntro: boardIntro,
      boardTimelinePreset: boardTimelinePreset,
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

/// Pumps the board screen on a tall viewport so the preset list is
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

void main() {
  testWidgets('the screen renders the acknowledged preset list', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeBoardApi());

    expect(find.text('Morning'), findsOneWidget);
    expect(find.text('Evening'), findsOneWidget);

    // Each tile carries its composition summary and usage note.
    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('weather, clock, news'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('news, clock'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Not used by any alarm'),
      ),
      findsOneWidget,
    );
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
    expect(find.text('Morning'), findsOneWidget);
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
    'tapping a preset row applies nothing and shows no active preset',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpScreen(tester, api);

      // A tap on a preset row dispatches no order call: the list is
      // manage-only, so browsing it never touches the live board.
      await tester.tap(find.text('Morning'));
      await tester.pumpAndSettle();

      expect(api.presetOrderCalls, 0);
      expect(find.byIcon(Icons.check_circle), findsNothing);
      expect(find.text('Preset activated'), findsNothing);

      // The list still renders untouched.
      expect(find.text('Morning'), findsOneWidget);
      expect(find.text('Evening'), findsOneWidget);
    },
  );

  testWidgets('an in-use preset offers no delete', (tester) async {
    final alarms = _alarmController(
      _FakeAlarmApi([
        _alarm(
          id: 'alarm-1',
          name: 'Wake up',
          chromecastEnabled: true,
          boardTimelinePreset: 'Evening',
        ),
      ]),
    );
    await _pumpScreen(tester, _FakeBoardApi(), alarmController: alarms);

    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Used by Wake up'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Delete'),
      ),
      findsNothing,
    );
  });

  testWidgets('an unused preset deletes after confirmation', (tester) async {
    final api = _FakeBoardApi();
    await _pumpScreen(tester, api);

    await _tapPresetAction(tester, 'Evening', 'Delete');

    // The dialog names the preset before any delete call is made.
    expect(find.text('Delete preset "Evening"?'), findsOneWidget);
    expect(api.deletePresetCalls, 0);

    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deletePresetCalls, 1);
    expect(api.lastDeleteName, 'Evening');

    // The tile's delete action must not fall through to the tap-to-
    // activate gesture underneath it.
    expect(api.presetOrderCalls, 0);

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

  testWidgets('built-ins offer the preview only, never edit or delete', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeBoardApi());

    // Morning is the built-in: its tile offers the preview and no
    // edit or delete. The non-built-in Evening offers all three, so
    // the only Edit and Delete on the screen belong to it.
    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Preview'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(of: _presetTile('Morning'), matching: find.text('Edit')),
      findsNothing,
    );
    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Delete'),
      ),
      findsNothing,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Preview'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(of: _presetTile('Evening'), matching: find.text('Edit')),
      findsOneWidget,
    );
    expect(find.text('Preview'), findsNWidgets(2));
    expect(find.text('Edit'), findsOneWidget);
    expect(find.text('Delete'), findsOneWidget);
  });

  testWidgets('the preview action opens the step-through preview', (
    tester,
  ) async {
    final api = _FakeBoardApi()
      ..timelineResponse = _timeline(
        views: const {
          'news': BoardViewSettings(
            durationSeconds: 120,
            refreshSeconds: 600,
            kind: 'news',
          ),
          'clock': BoardViewSettings(
            durationSeconds: 60,
            refreshSeconds: 60,
            kind: 'clock',
          ),
        },
        viewPreviews: const {
          'news': 'http://board.local:8080/display/board.png?panel=news',
          'clock': 'http://board.local:8080/display/board.png?panel=clock',
        },
      );

    await withMockNetworkImages(() async {
      await _pumpScreen(tester, api);

      await _tapPresetAction(tester, 'Evening', 'Preview');

      // The dialog titles the preset and opens on its first step,
      // labeled with the catalog's default timing.
      final dialog = find.byType(AlertDialog);
      expect(dialog, findsOneWidget);
      expect(
        find.descendant(of: dialog, matching: find.text('Evening')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: dialog, matching: find.text('Step 1 of 2')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: dialog, matching: find.text('News')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: dialog, matching: find.text('2m every 10m')),
        findsOneWidget,
      );

      await tester.tap(
        find.descendant(of: dialog, matching: find.text('Next')),
      );
      await tester.pumpAndSettle();

      expect(
        find.descendant(of: dialog, matching: find.text('Step 2 of 2')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: dialog, matching: find.text('Clock')),
        findsOneWidget,
      );
      expect(
        find.descendant(of: dialog, matching: find.text('1m every 1m')),
        findsOneWidget,
      );
    });
  });

  testWidgets('the preview test cast fires only from the explicit action', (
    tester,
  ) async {
    final api = _FakeBoardApi();

    await withMockNetworkImages(() async {
      await _pumpScreen(tester, api);
      await _tapPresetAction(tester, 'Evening', 'Preview');

      // Browsing the preview — opening it and stepping through —
      // dispatches no order call.
      expect(api.presetOrderCalls, 0);
      final dialog = find.byType(AlertDialog);
      await tester.tap(
        find.descendant(of: dialog, matching: find.text('Next')),
      );
      await tester.pumpAndSettle();
      expect(api.presetOrderCalls, 0);

      await tester.tap(
        find.descendant(of: dialog, matching: find.text('Test on Chromecast')),
      );
      await tester.pumpAndSettle();

      expect(api.presetOrderCalls, 1);
      expect(api.lastPresetOrderName, 'Evening');

      // The dialog closes so the acknowledged outcome shows on the
      // board screen behind it.
      expect(find.byType(AlertDialog), findsNothing);
      expect(find.text('Casting Evening to the Chromecast'), findsOneWidget);
    });
  });

  testWidgets(
    'a failing test cast shows the inline error on the board screen',
    (tester) async {
      final api = _FakeBoardApi()
        ..presetOrderError = const HttpException(
          'API request failed (500): server rejected the order',
        );

      await withMockNetworkImages(() async {
        await _pumpScreen(tester, api);
        await _tapPresetAction(tester, 'Evening', 'Preview');

        await tester.tap(find.text('Test on Chromecast'));
        await tester.pumpAndSettle();

        expect(api.presetOrderCalls, 1);
        expect(find.byType(AlertDialog), findsNothing);
        expect(
          find.text('The alarm clock server returned an error.'),
          findsOneWidget,
        );

        // The screen still renders the preset list.
        expect(find.text('Morning'), findsOneWidget);
        expect(find.text('Evening'), findsOneWidget);
      });
    },
  );

  testWidgets('the window offers a create-preset action', (tester) async {
    await _pumpScreen(tester, _FakeBoardApi());

    // The action pushes the builder route; the navigation itself is
    // covered over the app's real route table.
    expect(find.text('New preset'), findsOneWidget);
  });

  testWidgets(
    'a 409 delete rejection is explained inline with the server\'s message',
    (tester) async {
      final api = _FakeBoardApi()
        ..deletePresetError = ServerErrorException.fromResponse(
          http.Response(
            '{"error":"preset Evening is used by alarm Wake up"}',
            409,
          ),
        );
      await _pumpScreen(tester, api);

      await _tapPresetAction(tester, 'Evening', 'Delete');
      await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
      await tester.pumpAndSettle();

      expect(api.deletePresetCalls, 1);

      // The server's own sentence explains the rejection inline.
      expect(
        find.text('preset Evening is used by alarm Wake up'),
        findsOneWidget,
      );

      // The screen still renders the preset list.
      expect(find.text('Evening'), findsOneWidget);
    },
  );

  testWidgets('the usage annotations refresh when the alarm list changes', (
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
        boardTimelinePreset: 'Morning',
      ),
      // A disabled Chromecast never references a preset.
      _alarm(
        id: 'alarm-2',
        name: 'Night owl',
        chromecastEnabled: false,
        boardTimelinePreset: 'Evening',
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

  testWidgets('usage counts timeline and intro preset references', (
    tester,
  ) async {
    final alarms = _alarmController(
      _FakeAlarmApi([
        // Timeline reference only.
        _alarm(
          id: 'alarm-1',
          name: 'Timeline only',
          chromecastEnabled: true,
          boardTimelinePreset: 'Morning',
        ),
        // Intro reference only.
        _alarm(
          id: 'alarm-2',
          name: 'Intro only',
          chromecastEnabled: true,
          boardIntro: 'Evening',
        ),
        // Both references name the same preset; counted once.
        _alarm(
          id: 'alarm-3',
          name: 'Both',
          chromecastEnabled: true,
          boardTimelinePreset: 'Morning',
          boardIntro: 'Morning',
        ),
        // Neither reference names a stored preset.
        _alarm(
          id: 'alarm-4',
          name: 'Neither',
          chromecastEnabled: true,
          boardTimelinePreset: 'morning-commute',
          boardIntro: 'advent-intro',
        ),
        // A disabled Chromecast never references a preset, whatever
        // its stored intro names.
        _alarm(
          id: 'alarm-5',
          name: 'Disabled',
          chromecastEnabled: false,
          boardIntro: 'Morning',
        ),
      ]),
    );
    await _pumpScreen(tester, _FakeBoardApi(), alarmController: alarms);

    expect(
      find.descendant(
        of: _presetTile('Morning'),
        matching: find.text('Used by Timeline only, Both'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: _presetTile('Evening'),
        matching: find.text('Used by Intro only'),
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Neither'), findsNothing);
    expect(find.textContaining('Disabled'), findsNothing);
  });

  testWidgets(
    'a failing preset delete shows an inline error without breaking the screen',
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

      // The screen still renders the preset list.
      expect(find.text('Morning'), findsOneWidget);
      expect(find.text('Evening'), findsOneWidget);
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
