import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_save_error.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/chromecast_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:provider/provider.dart';

import '../../../../helpers/stub_board_api.dart';

class _FakeAlarmApi implements AlarmApi {
  @override
  Future<List<Alarm>> getAlarms() => Future.value([]);

  @override
  Future<Alarm> createAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

class _FakeDevicesApi implements DevicesApi {
  ChromecastDevicesResponse chromecastResponse =
      const ChromecastDevicesResponse(devices: []);

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() =>
      Future.value(chromecastResponse);

  @override
  Future<KasaPlugsResponse> getKasaPlugs() => throw UnimplementedError();

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();
}

/// A stored calendar the alarm's calendar picker offers.
CalendarInfo _calendar(String id, String name) => CalendarInfo(
  id: id,
  name: name,
  type: 'standard',
  startDate: '2026-01-01',
  endDate: '2026-12-31',
  summary: const CalendarContentSummary(
    poolItems: 0,
    entries: 0,
    assignments: 0,
  ),
);

/// Fake [CalendarApi] answering the editor's calendar listing — empty
/// by default, so a test that does not care about the picker still
/// has the provider the sheet mounts — or failing it when
/// `listError` is set. Unused endpoints throw [UnimplementedError].
class _FakeCalendarApi implements CalendarApi {
  _FakeCalendarApi({this.calendars = const [], this.listError});

  final List<CalendarInfo> calendars;

  /// When set, the listing fails with it, so the picker keeps the
  /// stored reference and explains the failure inline.
  final Object? listError;

  int listCalls = 0;

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    listCalls++;
    if (listError != null) return Future.error(listError!);
    return Future.value(calendars);
  }

  @override
  Future<CalendarInfo> getCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<void> deleteCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) =>
      throw UnimplementedError();

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) => throw UnimplementedError();

  @override
  Future<void> deleteEntry(String calendarId, String date) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) => throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(
    String calendarId,
  ) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) =>
      throw UnimplementedError();
}

const _devices = ChromecastDevicesResponse(
  devices: [
    ChromecastDevice(
      id: 'device-1',
      name: 'Living room',
      ip: '192.168.1.60',
      port: 8009,
    ),
    ChromecastDevice(
      id: 'device-2',
      name: 'Bedroom',
      ip: '192.168.1.61',
      port: 8009,
    ),
  ],
);

const _presets = BoardPresetListResponse(
  presets: [
    BoardPreset(
      name: 'Sunrise',
      order: ['board.weather', 'board.bus'],
      builtIn: true,
    ),
    // Interleaved carries a calendar view, so the calendar picker
    // gating tests can choose it; Sunrise renders none.
    BoardPreset(
      name: 'Interleaved',
      order: ['board.weather', 'calendar.reveal'],
      builtIn: false,
    ),
  ],
);

/// The view catalog served by [_PresetBoardApi]: 'moon.map' is
/// deliberately absent so tests can exercise unknown segments, and
/// 'calendar.reveal' carries the calendar source prefix so tests can
/// compose orders the calendar picker gates on.
const _availableViews = <String>[
  'board.weather',
  'board.bus',
  'board.calendar',
  'calendar.reveal',
  'map',
];

/// Board API serving [_presets] and the view catalog, or failing the
/// preset list or timeline when `presetError` or `timelineError` is
/// set. Lets tests compose custom orders from the catalog and assert
/// the editor's stored expression.
class _PresetBoardApi extends StubBoardApi {
  _PresetBoardApi({this.presetError, this.timelineError});

  final Object? presetError;
  final Object? timelineError;

  @override
  Future<BoardPresetListResponse> listPresets() =>
      presetError != null ? Future.error(presetError!) : Future.value(_presets);

  @override
  Future<BoardTimelineResponse> getTimeline() => timelineError != null
      ? Future.error(timelineError!)
      : Future.value(
          const BoardTimelineResponse(
            views: {},
            presets: [],
            order: [],
            intro: [],
            availableViews: _availableViews,
          ),
        );
}

/// Pumps the sheet with both controllers provided and returns the editor
/// so tests can assert on its state. The Sonos selection is set so
/// `buildAlarm` can produce an alarm without touching Sonos UI. The
/// board timeline selection seeds either the custom-order expression
/// (`boardTimeline`) or the preset reference (`boardTimelinePreset`),
/// never both. The calendar listing serves [calendars] (empty by
/// default) or fails with [calendarError]; [calendarId] seeds the
/// stored calendar reference.
Future<AlarmEditorController> _pumpSheet(
  WidgetTester tester, {
  ChromecastDevicesResponse chromecastResponse = _devices,
  Object? presetError,
  Object? timelineError,
  String boardTimeline = '',
  String? boardTimelinePreset,
  String boardIntro = '',
  int? boardIntroDuration,
  int displayOffset = 0,
  int displayDuration = 0,
  List<CalendarInfo> calendars = const [],
  Object? calendarError,
  String? calendarId,
}) async {
  final editor =
      AlarmEditorController(
          AlarmController(AlarmRepository(api: _FakeAlarmApi())),
        )
        ..setName('Wake up')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'Radio')
        ..setChromecastBoardTimeline(boardTimeline)
        ..setChromecastBoardIntro(boardIntro)
        ..setChromecastBoardIntroDuration(boardIntroDuration)
        ..setChromecastDisplayOffsetMinutes(displayOffset)
        ..setChromecastDisplayDurationMinutes(displayDuration)
        ..setChromecastCalendarId(calendarId);

  // Seeding after the timeline: the preset setter clears the custom
  // expression, and the two selections are mutually exclusive.
  if (boardTimelinePreset != null) {
    editor.setChromecastBoardTimelinePreset(boardTimelinePreset);
  }

  final devices = DeviceOptionsController(
    _FakeDevicesApi()..chromecastResponse = chromecastResponse,
    _PresetBoardApi(presetError: presetError, timelineError: timelineError),
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider.value(value: editor),
        ChangeNotifierProvider.value(value: devices),
        Provider<CalendarApi>.value(
          value: _FakeCalendarApi(
            calendars: calendars,
            listError: calendarError,
          ),
        ),
      ],
      child: const MaterialApp(home: Scaffold(body: ChromecastSettingsSheet())),
    ),
  );
  await tester.pumpAndSettle();

  return editor;
}

Future<void> _toggleService(WidgetTester tester) async {
  // Text field focus can scroll the toggle out of the clipped viewport,
  // so make sure it is visible before tapping.
  await tester.ensureVisible(find.byType(SwitchListTile));
  await tester.pumpAndSettle();
  await tester.tap(find.byType(SwitchListTile));
  await tester.pumpAndSettle();
}

Finder _dropdown(String label) => find.ancestor(
  of: find.text(label),
  matching: find.byType(DropdownButtonFormField<String>),
);

Future<void> _openDropdown(WidgetTester tester, String label) async {
  await tester.ensureVisible(_dropdown(label));
  await tester.pumpAndSettle();
  await tester.tap(_dropdown(label));
  await tester.pumpAndSettle();
}

String? _dropdownValue(WidgetTester tester, String label) => tester
    .widget<DropdownButtonFormField<String>>(_dropdown(label))
    .initialValue;

/// Opens the offered-options menu behind the editable minute field's
/// suffix arrow, scoped to that field so other arrows do not collide.
Future<void> _openCustomMinuteMenu(WidgetTester tester, String label) async {
  final arrow = find.descendant(
    of: find.widgetWithText(TextFormField, label),
    matching: find.byIcon(Icons.arrow_drop_down),
  );
  await tester.ensureVisible(arrow);
  await tester.pumpAndSettle();
  await tester.tap(arrow);
  await tester.pumpAndSettle();
}

/// Picks [view] from the order picker's "Add view…" menu. The open
/// menu's overlay entry comes last in tree order (same tap pattern as
/// the minute-field custom entry).
Future<void> _addView(WidgetTester tester, String view) async {
  final add = find.text('Add view…');
  await tester.ensureVisible(add);
  await tester.pumpAndSettle();
  await tester.tap(add);
  await tester.pumpAndSettle();
  await tester.tap(find.text(view).last);
  await tester.pumpAndSettle();
}

/// Drags the segment at [fromIndex] onto the handle at [toIndex]. Both
/// handles are scrolled into view first: the sheet clips its content,
/// and a drop outside the viewport hit-tests nothing, silently
/// cancelling the reorder.
Future<void> _moveSegment(
  WidgetTester tester,
  int fromIndex,
  int toIndex,
) async {
  final handles = find.byIcon(Icons.drag_handle);
  await tester.ensureVisible(handles.at(fromIndex));
  await tester.pumpAndSettle();
  await tester.ensureVisible(handles.at(toIndex));
  await tester.pumpAndSettle();
  final from = tester.getCenter(handles.at(fromIndex));
  final to = tester.getCenter(handles.at(toIndex));
  await tester.timedDragFrom(
    from,
    Offset(0, to.dy - from.dy),
    const Duration(milliseconds: 300),
  );
  await tester.pumpAndSettle();
}

Future<void> _removeSegment(WidgetTester tester, String segment) async {
  final remove = find.byTooltip('Remove $segment');
  await tester.ensureVisible(remove);
  await tester.pumpAndSettle();
  await tester.tap(remove);
  await tester.pumpAndSettle();
}

/// Opens the timing dialog behind a segment's timer action.
Future<void> _openSegmentTiming(WidgetTester tester, String view) async {
  final edit = find.byTooltip('Edit $view timing');
  await tester.ensureVisible(edit);
  await tester.pumpAndSettle();
  await tester.tap(edit);
  await tester.pumpAndSettle();
}

/// Picks [option] in the timing dialog's [field] dropdown — "Duration"
/// is the first dropdown, "Refresh" the second — and saves. The open
/// menu's item renders above the dropdown's own selected text, so the
/// last match is the menu's.
Future<void> _pickTimingAndSave(
  WidgetTester tester, {
  required String field,
  required String option,
}) async {
  final dropdowns = find.descendant(
    of: find.byType(AlertDialog),
    matching: find.byType(DropdownButtonFormField<String>),
  );
  final dropdown = field == 'Duration' ? dropdowns.first : dropdowns.last;
  await tester.tap(dropdown);
  await tester.pumpAndSettle();
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
  await tester.tap(find.text('Save'));
  await tester.pumpAndSettle();
}

const _deviceDropdown = 'Chromecast device';
const _calendarDropdown = 'Board calendar';
const _presetDropdown = 'Board timeline preset';
const _timelineField = 'Board timeline';
const _introDropdown = 'Board intro';
const _introDurationDropdown = 'Board intro duration (seconds)';
const _offsetDropdown = 'Display offset (minutes)';
const _durationDropdown = 'Display duration (minutes)';

void main() {
  testWidgets('enabling the service loads and shows the discovered devices', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    expect(editor.chromecastEnabled, isFalse);
    expect(find.text('Chromecast device'), findsNothing);

    await _toggleService(tester);

    expect(editor.chromecastEnabled, isTrue);
    expect(find.text(_deviceDropdown), findsOneWidget);
    expect(find.text(_offsetDropdown), findsOneWidget);
    expect(find.text(_durationDropdown), findsOneWidget);
    expect(find.text(_presetDropdown), findsOneWidget);
    expect(find.text(_timelineField), findsOneWidget);
    expect(find.text('Board intro'), findsOneWidget);

    await _openDropdown(tester, _deviceDropdown);
    expect(find.text('Living room'), findsOneWidget);
    expect(find.text('Bedroom'), findsOneWidget);
  });

  testWidgets('selecting a device updates the editor state', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _deviceDropdown);
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    expect(editor.selectedChromecastDeviceId, 'device-1');

    await _openDropdown(tester, _deviceDropdown);
    await tester.tap(find.text('Bedroom'));
    await tester.pumpAndSettle();

    expect(editor.selectedChromecastDeviceId, 'device-2');
  });

  testWidgets('choosing None saves an empty intro', (tester) async {
    final editor = await _pumpSheet(tester, boardIntro: 'Sunrise');

    await _toggleService(tester);

    expect(_dropdownValue(tester, _introDropdown), 'Sunrise');

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('None').last);
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardIntro, '');
    expect(editor.buildAlarm().chromecast.boardIntro, '');

    // Reloading with the empty intro reselects "None".
    await _pumpSheet(tester);
    await _toggleService(tester);
    expect(_dropdownValue(tester, _introDropdown), '');
  });

  testWidgets('choosing a preset or view saves its name and reloads selected', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('Interleaved').last);
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntro, 'Interleaved');

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('map').last);
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntro, 'map');
    expect(editor.buildAlarm().chromecast.boardIntro, 'map');

    await _pumpSheet(tester, boardIntro: 'map');
    await _toggleService(tester);
    expect(_dropdownValue(tester, _introDropdown), 'map');
  });

  testWidgets(
    'a stored multi-view intro appears as its own entry and round-trips '
    'unchanged',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardIntro: 'board.weather,board.bus',
      );

      await _toggleService(tester);

      expect(_dropdownValue(tester, _introDropdown), 'board.weather,board.bus');

      // The unmatched expression is offered as its own entry.
      await _openDropdown(tester, _introDropdown);
      expect(find.text('board.weather,board.bus'), findsNWidgets(2));
      await tester.tapAt(const Offset(10, 10));
      await tester.pumpAndSettle();

      expect(
        editor.buildAlarm().chromecast.boardIntro,
        'board.weather,board.bus',
      );
    },
  );

  testWidgets(
    'a failed options load retains and saves back the stored intro with '
    'the failure shown',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardIntro: 'weather,bus.map',
        presetError: const HttpException('503'),
        timelineError: const HttpException('503'),
      );

      await _toggleService(tester);

      // Retry twice in the timeline section (presets, then the picker's
      // catalog) and twice in the intro field, each explaining the
      // failure where it matters.
      expect(find.text('Retry'), findsNWidgets(4));

      // With no options loaded, the stored intro is its own entry and
      // saves back unchanged.
      expect(_dropdownValue(tester, _introDropdown), 'weather,bus.map');
      expect(editor.buildAlarm().chromecast.boardIntro, 'weather,bus.map');
    },
  );

  testWidgets('choosing an intro reveals the duration field; choosing '
      'None hides it', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    // With no intro there is nothing for the duration to override.
    expect(find.text(_introDurationDropdown), findsNothing);

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('map').last);
    await tester.pumpAndSettle();
    expect(find.text(_introDurationDropdown), findsOneWidget);

    // The unset state starts at Default: the views' default durations
    // apply.
    expect(_dropdownValue(tester, _introDurationDropdown), 'Default');
    expect(editor.chromecastBoardIntroDuration, isNull);

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('None').last);
    await tester.pumpAndSettle();
    expect(find.text(_introDurationDropdown), findsNothing);
  });

  testWidgets('choosing an intro and duration saves both and reloads '
      'selected', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('Interleaved').last);
    await tester.pumpAndSettle();

    await _openDropdown(tester, _introDurationDropdown);
    await tester.tap(find.text('30'));
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntroDuration, 30);

    final saved = editor.buildAlarm().chromecast;
    expect(saved.boardIntro, 'Interleaved');
    expect(saved.boardIntroDuration, 30);

    // Reloading with the stored pair reselects both.
    await _pumpSheet(tester, boardIntro: 'Interleaved', boardIntroDuration: 30);
    await _toggleService(tester);
    expect(_dropdownValue(tester, _introDropdown), 'Interleaved');
    expect(_dropdownValue(tester, _introDurationDropdown), '30');
  });

  testWidgets('choosing Default clears the stored duration', (tester) async {
    final editor = await _pumpSheet(
      tester,
      boardIntro: 'map',
      boardIntroDuration: 30,
    );

    await _toggleService(tester);

    await _openDropdown(tester, _introDurationDropdown);
    await tester.tap(find.text('Default'));
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardIntroDuration, isNull);
    expect(editor.buildAlarm().chromecast.boardIntroDuration, isNull);
    expect(_dropdownValue(tester, _introDurationDropdown), 'Default');
  });

  testWidgets('a custom intro duration round-trips', (tester) async {
    final editor = await _pumpSheet(
      tester,
      boardIntro: 'map',
      boardIntroDuration: 30,
    );

    await _toggleService(tester);

    await _openDropdown(tester, _introDurationDropdown);
    await tester.tap(find.text('Custom…').last);
    await tester.pumpAndSettle();

    // The same field became the editable input, pre-filled with the
    // value the dropdown had stored.
    final field = find.widgetWithText(TextFormField, _introDurationDropdown);
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '30');

    await tester.enterText(field, '20');
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntroDuration, 20);

    // The suffix menu returns to the offered options.
    await _openCustomMinuteMenu(tester, _introDurationDropdown);
    await tester.tap(find.text('45'));
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntroDuration, 45);
    expect(_dropdownValue(tester, _introDurationDropdown), '45');

    // A reload with the typed value shows it in editable mode.
    await _pumpSheet(tester, boardIntro: 'map', boardIntroDuration: 20);
    await _toggleService(tester);
    expect(
      tester
          .widget<TextFormField>(
            find.widgetWithText(TextFormField, _introDurationDropdown),
          )
          .initialValue,
      '20',
    );
  });

  testWidgets('a stored out-of-options intro duration shows through the custom '
      'entry and saves back unchanged', (tester) async {
    final editor = await _pumpSheet(
      tester,
      boardIntro: 'map',
      boardIntroDuration: 7,
    );

    await _toggleService(tester);

    final field = find.widgetWithText(TextFormField, _introDurationDropdown);
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '7');

    // Saving without further edits keeps the stored value.
    expect(editor.buildAlarm().chromecast.boardIntroDuration, 7);
  });

  testWidgets(
    'choosing offered minute options stores them and reloads selected',
    (tester) async {
      final editor = await _pumpSheet(tester);

      await _toggleService(tester);

      await _openDropdown(tester, _offsetDropdown);
      await tester.tap(find.text('5'));
      await tester.pumpAndSettle();
      expect(editor.chromecastDisplayOffsetMinutes, 5);

      // Duration starts at 0, outside its offered options, so the
      // field starts in editable custom mode; the suffix menu picks
      // the option.
      expect(
        find.widgetWithText(TextFormField, _durationDropdown),
        findsOneWidget,
      );
      await _openCustomMinuteMenu(tester, _durationDropdown);
      await tester.tap(find.text('30'));
      await tester.pumpAndSettle();
      expect(editor.chromecastDisplayDurationMinutes, 30);
      expect(
        find.widgetWithText(TextFormField, _durationDropdown),
        findsNothing,
      );
      expect(_dropdownValue(tester, _durationDropdown), '30');

      // Reloading with the same values reselects the same options.
      await _pumpSheet(tester, displayOffset: 5, displayDuration: 30);
      await _toggleService(tester);
      expect(_dropdownValue(tester, _offsetDropdown), '5');
      expect(_dropdownValue(tester, _durationDropdown), '30');
    },
  );

  testWidgets('choosing Custom and typing a value round-trips', (tester) async {
    final editor = await _pumpSheet(tester, displayDuration: 30);

    await _toggleService(tester);

    await _openDropdown(tester, _durationDropdown);
    // The timeline dropdown's closed field also reads "Custom…"; the
    // open menu's overlay entry comes last in tree order (same tap
    // pattern as the board screen tests).
    await tester.tap(find.text('Custom…').last);
    await tester.pumpAndSettle();

    // The same field became the editable input, pre-filled with the
    // value the dropdown had stored.
    expect(editor.chromecastDisplayDurationMinutes, 30);
    final field = find.widgetWithText(TextFormField, _durationDropdown);
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '30');

    await tester.enterText(field, '20');
    await tester.pumpAndSettle();
    expect(editor.chromecastDisplayDurationMinutes, 20);

    // The suffix menu returns to the offered options.
    await _openCustomMinuteMenu(tester, _durationDropdown);
    await tester.tap(find.text('15'));
    await tester.pumpAndSettle();
    expect(editor.chromecastDisplayDurationMinutes, 15);
    expect(_dropdownValue(tester, _durationDropdown), '15');

    // A reload with the typed value shows it in editable mode.
    await _pumpSheet(tester, displayDuration: 20);
    await _toggleService(tester);
    expect(
      tester
          .widget<TextFormField>(
            find.widgetWithText(TextFormField, _durationDropdown),
          )
          .initialValue,
      '20',
    );
  });

  testWidgets(
    'a stored out-of-options value shows through the custom entry and '
    'saves back unchanged',
    (tester) async {
      final editor = await _pumpSheet(tester, displayOffset: 7);

      await _toggleService(tester);

      final field = find.widgetWithText(TextFormField, _offsetDropdown);
      expect(field, findsOneWidget);
      expect(tester.widget<TextFormField>(field).initialValue, '7');

      // Typing an intermediate value that lands inside the offered
      // options keeps the field editable (7 -> 1 on the way to 12).
      await tester.enterText(field, '1');
      await tester.pumpAndSettle();
      expect(editor.chromecastDisplayOffsetMinutes, 1);
      expect(
        find.widgetWithText(TextFormField, _offsetDropdown),
        findsOneWidget,
      );

      await tester.enterText(field, '12');
      await tester.pumpAndSettle();
      expect(editor.chromecastDisplayOffsetMinutes, 12);

      // Saving without further edits keeps the stored value.
      expect(editor.buildAlarm().chromecast.displayOffsetMinutes, 12);
    },
  );

  testWidgets('choosing a calendar saves the reference and reloads selected', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [
        _calendar('cal-advent', 'Advent 2026'),
        _calendar('cal-office', 'Office hours'),
      ],
      // The picker only shows for a composition with a calendar view.
      boardTimeline: 'calendar.reveal',
    );

    await _toggleService(tester);

    await _openDropdown(tester, _calendarDropdown);
    expect(find.text('Advent 2026'), findsOneWidget);
    expect(find.text('Office hours'), findsOneWidget);

    await tester.tap(find.text('Advent 2026'));
    await tester.pumpAndSettle();

    expect(editor.chromecastCalendarId, 'cal-advent');
    expect(editor.buildAlarm().chromecast.calendarId, 'cal-advent');

    // Saving then reloading the alarm shows the same calendar selected.
    await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      calendarId: 'cal-advent',
      boardTimeline: 'calendar.reveal',
    );
    await _toggleService(tester);
    expect(_dropdownValue(tester, _calendarDropdown), 'cal-advent');
  });

  testWidgets('choosing None saves no reference', (tester) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      calendarId: 'cal-advent',
      boardTimeline: 'calendar.reveal',
    );

    await _toggleService(tester);
    expect(_dropdownValue(tester, _calendarDropdown), 'cal-advent');

    await _openDropdown(tester, _calendarDropdown);
    // The intro field's closed state also reads "None"; the open
    // menu's overlay entry comes last in tree order.
    await tester.tap(find.text('None').last);
    await tester.pumpAndSettle();

    expect(editor.chromecastCalendarId, isNull);
    expect(editor.buildAlarm().chromecast.calendarId, isNull);
  });

  testWidgets(
    'a failed calendar listing keeps the stored reference saving back '
    'unchanged, with the failure shown',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        calendarId: 'cal-advent',
        calendarError: const HttpException('503'),
        boardTimeline: 'calendar.reveal',
      );

      await _toggleService(tester);

      // The failure explains itself inline with a retry; nothing else
      // in the section failed.
      expect(find.text('Retry'), findsOneWidget);

      // The stored reference is its own entry, stays selected, and
      // saves back unchanged.
      expect(_dropdownValue(tester, _calendarDropdown), 'cal-advent');
      expect(editor.buildAlarm().chromecast.calendarId, 'cal-advent');
    },
  );

  testWidgets('a rejected save names the calendar field inline', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      boardTimeline: 'calendar.reveal',
    );

    await _toggleService(tester);

    // The server's validation error for an unknown reference, as the
    // save mapping routes it to the Chromecast section.
    editor.setSaveError(
      const AlarmSaveError(
        section: AlarmEditorSection.chromecast,
        message:
            'Chromecast calendar ID "no-such-calendar": calendar not found',
      ),
    );
    await tester.pumpAndSettle();

    expect(
      find.textContaining('Chromecast calendar ID "no-such-calendar"'),
      findsOneWidget,
    );
  });

  testWidgets('the calendar picker is hidden for a composition without '
      'calendar views', (tester) async {
    await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
    );

    await _toggleService(tester);

    // The empty custom order renders no calendar view...
    expect(find.text(_calendarDropdown), findsNothing);

    // ...and so does a preset without one.
    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Sunrise'));
    await tester.pumpAndSettle();

    expect(find.text(_calendarDropdown), findsNothing);
  });

  testWidgets('the calendar picker appears when a calendar view joins the '
      'composition and disappears when none remains', (tester) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
    );

    await _toggleService(tester);

    expect(find.text(_calendarDropdown), findsNothing);

    // Adding a calendar view to the custom order reveals the picker.
    await _addView(tester, 'calendar.reveal');

    expect(editor.chromecastBoardTimeline, 'calendar.reveal');
    expect(find.text(_calendarDropdown), findsOneWidget);

    // Removing it hides the picker again.
    await _removeSegment(tester, 'calendar.reveal');

    expect(editor.chromecastBoardTimeline, '');
    expect(find.text(_calendarDropdown), findsNothing);
  });

  testWidgets('the calendar picker follows the chosen preset\'s composition', (
    tester,
  ) async {
    await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      boardTimelinePreset: 'Sunrise',
    );

    await _toggleService(tester);

    // Sunrise renders no calendar view...
    expect(find.text(_calendarDropdown), findsNothing);

    // ...while Interleaved interleaves one.
    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Interleaved'));
    await tester.pumpAndSettle();

    expect(find.text(_calendarDropdown), findsOneWidget);
  });

  testWidgets('a hidden calendar picker saves the stored reference unchanged', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      calendarId: 'cal-advent',
    );

    await _toggleService(tester);

    // The empty custom order renders no calendar view, so the picker
    // is hidden...
    expect(find.text(_calendarDropdown), findsNothing);

    // ...and the stored reference still saves back as is.
    expect(editor.buildAlarm().chromecast.calendarId, 'cal-advent');
  });

  testWidgets('an unloaded preset list keeps the calendar picker visible', (
    tester,
  ) async {
    await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      boardTimelinePreset: 'Sunrise',
      presetError: const HttpException('503'),
    );

    await _toggleService(tester);

    // The stored preset is absent from the failed list, so the
    // composition is unknown and the picker stays visible rather than
    // hiding a stored reference.
    expect(find.text(_calendarDropdown), findsOneWidget);
  });

  testWidgets('the timeline dropdown offers the presets plus Custom', (
    tester,
  ) async {
    await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _presetDropdown);

    expect(find.text('Sunrise'), findsOneWidget);
    expect(find.text('Interleaved'), findsOneWidget);
    // Twice: the closed field shows the current choice as well as the menu.
    expect(find.text('Custom…'), findsWidgets);
  });

  testWidgets('choosing a preset stores its reference and hides the field', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Interleaved'));
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardTimelinePreset, 'Interleaved');
    expect(editor.chromecastBoardTimeline, '');
    expect(find.text(_timelineField), findsNothing);

    // Saving then reloading the alarm shows the same preset selected.
    final saved = editor.buildAlarm().chromecast;
    expect(saved.boardTimelinePreset, 'Interleaved');
    expect(saved.boardTimeline, '');

    await _pumpSheet(tester, boardTimelinePreset: 'Interleaved');
    await _toggleService(tester);
    expect(_dropdownValue(tester, _presetDropdown), 'Interleaved');
    expect(find.text(_timelineField), findsNothing);
  });

  testWidgets('a saved preset reference reselects that preset', (tester) async {
    await _pumpSheet(tester, boardTimelinePreset: 'Sunrise');

    await _toggleService(tester);

    expect(_dropdownValue(tester, _presetDropdown), 'Sunrise');
    expect(find.text(_timelineField), findsNothing);
  });

  testWidgets('an unmatched saved order shows Custom with its raw segments', (
    tester,
  ) async {
    await _pumpSheet(tester, boardTimeline: 'board.bus,sunrise then bus');

    await _toggleService(tester);

    expect(
      _dropdownValue(tester, _presetDropdown),
      ChromecastSettingsSheet.customTimelineValue,
    );
    // The raw segments render verbatim as the selected list.
    expect(find.text('board.bus'), findsOneWidget);
    expect(find.text('sunrise then bus'), findsOneWidget);
  });

  testWidgets('moving back to Custom reveals the order picker', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Sunrise'));
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardTimelinePreset, 'Sunrise');

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Custom…'));
    await tester.pumpAndSettle();

    // The reference is dropped for the custom order.
    expect(editor.chromecastBoardTimelinePreset, isNull);
    expect(editor.chromecastBoardTimeline, '');
    expect(find.text('No views selected.'), findsOneWidget);

    await _addView(tester, 'board.bus');
    await _addView(tester, 'board.weather');
    expect(editor.chromecastBoardTimeline, 'board.bus,board.weather');
    expect(editor.chromecastBoardTimelinePreset, isNull);
  });

  testWidgets(
    'composing an order from the catalog saves it and reloads with the '
    'same views in the same order',
    (tester) async {
      final editor = await _pumpSheet(tester);

      await _toggleService(tester);

      await _addView(tester, 'board.calendar');
      await _addView(tester, 'board.weather');
      await _addView(tester, 'board.bus');
      expect(
        editor.chromecastBoardTimeline,
        'board.calendar,board.weather,board.bus',
      );

      // Drag-to-reorder moves the first segment after the second.
      await _moveSegment(tester, 0, 1);
      expect(
        editor.chromecastBoardTimeline,
        'board.weather,board.calendar,board.bus',
      );

      expect(
        editor.buildAlarm().chromecast.boardTimeline,
        'board.weather,board.calendar,board.bus',
      );

      // Reloading with the stored order shows the same views selected
      // in the same order.
      await _pumpSheet(
        tester,
        boardTimeline: 'board.weather,board.calendar,board.bus',
      );
      await _toggleService(tester);

      expect(
        _dropdownValue(tester, _presetDropdown),
        ChromecastSettingsSheet.customTimelineValue,
      );
      final tops = [
        tester.getRect(find.text('board.weather')).top,
        tester.getRect(find.text('board.calendar')).top,
        tester.getRect(find.text('board.bus')).top,
      ];
      expect(tops[0], lessThan(tops[1]));
      expect(tops[1], lessThan(tops[2]));
    },
  );

  testWidgets('a stored non-preset order round-trips unchanged', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      boardTimeline: 'board.bus,board.weather',
    );

    await _toggleService(tester);

    expect(find.text('board.bus'), findsOneWidget);
    expect(find.text('board.weather'), findsOneWidget);

    expect(
      editor.buildAlarm().chromecast.boardTimeline,
      'board.bus,board.weather',
    );
  });

  testWidgets(
    'per-view timing in a stored segment survives reorder and removal '
    'edits',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardTimeline: 'board.weather:30,board.bus,board.calendar',
      );

      await _toggleService(tester);

      expect(find.text('board.weather:30'), findsOneWidget);

      await _moveSegment(tester, 0, 2);
      expect(
        editor.chromecastBoardTimeline,
        'board.bus,board.calendar,board.weather:30',
      );

      await _removeSegment(tester, 'board.bus');
      expect(editor.chromecastBoardTimeline, 'board.calendar,board.weather:30');
    },
  );

  testWidgets('a stored duration shows on the row', (tester) async {
    await _pumpSheet(tester, boardTimeline: 'board.weather:1m');

    await _toggleService(tester);

    // The segment parses into its view name and timing label rather
    // than rendering as one raw string.
    expect(find.text('board.weather'), findsOneWidget);
    expect(find.text('1m'), findsOneWidget);
  });

  testWidgets(
    "the timing dialog sets a custom segment's duration and it saves",
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardTimeline: 'board.weather,board.bus',
      );

      await _toggleService(tester);

      await _openSegmentTiming(tester, 'board.weather');
      await _pickTimingAndSave(tester, field: 'Duration', option: '1 minute');

      // The chosen duration lands in the stored expression in the
      // server's duration grammar, and the row shows the timing.
      expect(editor.chromecastBoardTimeline, 'board.weather:1m,board.bus');
      expect(find.text('1m'), findsOneWidget);
      expect(
        editor.buildAlarm().chromecast.boardTimeline,
        'board.weather:1m,board.bus',
      );

      // A view with timing still counts as in the order, so the add
      // menu never offers it again: the one "board.weather" match is
      // the segment row behind the open menu.
      final add = find.text('Add view…');
      await tester.ensureVisible(add);
      await tester.pumpAndSettle();
      await tester.tap(add);
      await tester.pumpAndSettle();
      expect(find.text('board.weather'), findsOneWidget);
      await tester.tapAt(const Offset(10, 10));
      await tester.pumpAndSettle();
    },
  );

  testWidgets('canceling the timing dialog leaves the segment untouched', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester, boardTimeline: 'board.weather');

    await _toggleService(tester);

    await _openSegmentTiming(tester, 'board.weather');
    await tester.tap(find.text('Duration'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('5 minutes').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardTimeline, 'board.weather');
    expect(find.text('5m'), findsNothing);
  });

  testWidgets(
    'a segment naming an unknown view appears in the selected list and '
    'round-trips',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardTimeline: 'board.weather,moon.map',
      );

      await _toggleService(tester);

      expect(find.text('moon.map'), findsOneWidget);

      // The unknown view is not in the catalog, so the add menu never
      // offers it again.
      final add = find.text('Add view…');
      await tester.ensureVisible(add);
      await tester.pumpAndSettle();
      await tester.tap(add);
      await tester.pumpAndSettle();
      // The open menu shows only catalog views left to add.
      expect(find.text('moon.map'), findsOneWidget);
      expect(find.text('map'), findsOneWidget);
      await tester.tapAt(const Offset(10, 10));
      await tester.pumpAndSettle();

      // Removing it works like any other segment.
      await _removeSegment(tester, 'moon.map');
      expect(editor.chromecastBoardTimeline, 'board.weather');
    },
  );

  testWidgets('a failed preset load still allows a custom order', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      presetError: const HttpException('503'),
    );

    await _toggleService(tester);

    // Retry in the timeline section and in the intro field, each of
    // which explains the failure where it matters.
    expect(find.text('Retry'), findsNWidgets(2));
    expect(find.text(_presetDropdown), findsNothing);

    await _addView(tester, 'board.bus');
    await _addView(tester, 'board.weather');

    expect(editor.chromecastBoardTimeline, 'board.bus,board.weather');
  });

  testWidgets(
    'a failed preset load retains and saves back a stored reference with '
    'the failure shown',
    (tester) async {
      final editor = await _pumpSheet(
        tester,
        boardTimelinePreset: 'Sunrise',
        presetError: const HttpException('503'),
      );

      await _toggleService(tester);

      // Retry in the timeline section and in the intro field, each of
      // which explains the failure where it matters.
      expect(find.text('Retry'), findsNWidgets(2));

      // The stored reference is its own entry, stays selected, and
      // saves back unchanged; the custom picker stays hidden.
      expect(_dropdownValue(tester, _presetDropdown), 'Sunrise');
      expect(find.text(_timelineField), findsNothing);

      final saved = editor.buildAlarm().chromecast;
      expect(saved.boardTimelinePreset, 'Sunrise');
      expect(saved.boardTimeline, '');

      // The failure still offers a way to switch to a custom order.
      await _openDropdown(tester, _presetDropdown);
      await tester.tap(find.text('Custom…').last);
      await tester.pumpAndSettle();

      expect(editor.chromecastBoardTimelinePreset, isNull);
      expect(find.text('No views selected.'), findsOneWidget);
    },
  );

  testWidgets('a failed catalog load leaves presets selectable and the stored '
      'timeline unchanged', (tester) async {
    final editor = await _pumpSheet(
      tester,
      boardTimeline: 'board.bus,board.weather',
      timelineError: const HttpException('503'),
    );

    await _toggleService(tester);

    // Retry in the picker and in the intro field, each of which
    // explains the failure where it matters.
    expect(find.text('Retry'), findsNWidgets(2));
    // No views can be added while the catalog is unavailable.
    expect(find.text('Add view…'), findsNothing);

    // The presets loaded and stay selectable: the dropdown still
    // offers both preset names.
    await _openDropdown(tester, _presetDropdown);
    expect(find.text('Sunrise'), findsOneWidget);
    expect(find.text('Interleaved'), findsOneWidget);
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();

    // The stored segments still render, and saving without edits
    // keeps the expression unchanged.
    expect(find.text('board.bus'), findsOneWidget);
    expect(find.text('board.weather'), findsOneWidget);
    expect(
      editor.buildAlarm().chromecast.boardTimeline,
      'board.bus,board.weather',
    );
  });

  testWidgets('a disabled toggle ignores the fields', (tester) async {
    final editor = await _pumpSheet(
      tester,
      calendars: [_calendar('cal-advent', 'Advent 2026')],
      calendarId: 'cal-advent',
    );

    await _toggleService(tester);

    await _openDropdown(tester, _deviceDropdown);
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, _offsetDropdown);
    await tester.tap(find.text('5'));
    await tester.pumpAndSettle();

    await _openCustomMinuteMenu(tester, _durationDropdown);
    await tester.tap(find.text('30'));
    await tester.pumpAndSettle();

    await _addView(tester, 'board.weather');

    // A preset selection is dropped by the disabled toggle too.
    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Sunrise'));
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardTimelinePreset, 'Sunrise');

    await _openDropdown(tester, _introDropdown);
    await tester.tap(find.text('Sunrise').last);
    await tester.pumpAndSettle();

    await _openDropdown(tester, _introDurationDropdown);
    // The display duration dropdown also reads "30"; the open menu's
    // overlay entry comes last.
    await tester.tap(find.text('30').last);
    await tester.pumpAndSettle();

    await _toggleService(tester);

    expect(editor.chromecastEnabled, isFalse);
    expect(find.text(_deviceDropdown), findsNothing);
    expect(find.text(_timelineField), findsNothing);
    expect(find.text('Board intro'), findsNothing);

    final alarm = editor.buildAlarm();
    expect(alarm.chromecast.enabled, isFalse);
    expect(alarm.chromecast.deviceId, '');
    expect(alarm.chromecast.displayOffsetMinutes, 0);
    expect(alarm.chromecast.displayDurationMinutes, 0);
    expect(alarm.chromecast.calendarId, isNull);
    expect(alarm.chromecast.boardTimeline, '');
    expect(alarm.chromecast.boardTimelinePreset, isNull);
    expect(alarm.chromecast.boardIntro, '');
    expect(alarm.chromecast.boardIntroDuration, isNull);
  });

  testWidgets('an empty discovery shows the unavailable state', (tester) async {
    await _pumpSheet(
      tester,
      chromecastResponse: const ChromecastDevicesResponse(devices: []),
    );

    await _toggleService(tester);

    expect(find.text('No Chromecast devices found.'), findsOneWidget);
    expect(find.text(_deviceDropdown), findsNothing);
  });

  testWidgets('a failed load shows an inline retry', (tester) async {
    final devices = DeviceOptionsController(
      _FailingDevicesApi(),
      StubBoardApi(),
    );
    final editor =
        AlarmEditorController(
            AlarmController(AlarmRepository(api: _FakeAlarmApi())),
          )
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio');

    await tester.pumpWidget(
      MultiProvider(
        providers: [
          ChangeNotifierProvider.value(value: editor),
          ChangeNotifierProvider.value(value: devices),
        ],
        child: const MaterialApp(
          home: Scaffold(body: ChromecastSettingsSheet()),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await _toggleService(tester);

    expect(find.text('Retry'), findsOneWidget);
    expect(find.text(_deviceDropdown), findsNothing);
  });
}

class _FailingDevicesApi implements DevicesApi {
  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() =>
      Future.error(const HttpException('503'));

  @override
  Future<KasaPlugsResponse> getKasaPlugs() => throw UnimplementedError();

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();
}
