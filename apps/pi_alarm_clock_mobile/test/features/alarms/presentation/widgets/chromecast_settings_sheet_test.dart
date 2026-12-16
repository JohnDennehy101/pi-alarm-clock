import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/chromecast_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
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
    BoardPreset(
      name: 'Interleaved',
      order: ['board.weather', 'board.calendar'],
      builtIn: false,
    ),
  ],
);

/// Board API serving [_presets], or failing when `presetError` is set.
class _PresetBoardApi extends StubBoardApi {
  _PresetBoardApi({this.presetError});

  final Object? presetError;

  @override
  Future<BoardPresetListResponse> listPresets() =>
      presetError != null ? Future.error(presetError!) : Future.value(_presets);
}

/// Pumps the sheet with both controllers provided and returns the editor
/// so tests can assert on its state. The Sonos selection is set so
/// `buildAlarm` can produce an alarm without touching Sonos UI.
Future<AlarmEditorController> _pumpSheet(
  WidgetTester tester, {
  ChromecastDevicesResponse chromecastResponse = _devices,
  Object? presetError,
  String boardTimeline = '',
}) async {
  final editor =
      AlarmEditorController(
          AlarmController(AlarmRepository(api: _FakeAlarmApi())),
        )
        ..setName('Wake up')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'Radio')
        ..setChromecastBoardTimeline(boardTimeline);

  final devices = DeviceOptionsController(
    _FakeDevicesApi()..chromecastResponse = chromecastResponse,
    _PresetBoardApi(presetError: presetError),
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider.value(value: editor),
        ChangeNotifierProvider.value(value: devices),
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

const _deviceDropdown = 'Chromecast device';
const _presetDropdown = 'Board timeline preset';
const _timelineField = 'Board timeline';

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

  testWidgets('text edits update the editor state', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Display offset (minutes)'),
      '15',
    );
    await tester.pumpAndSettle();
    expect(editor.chromecastDisplayOffsetMinutes, 15);

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Display duration (minutes)'),
      '30',
    );
    await tester.pumpAndSettle();
    expect(editor.chromecastDisplayDurationMinutes, 30);

    await tester.enterText(
      find.widgetWithText(TextFormField, _timelineField),
      '07:00 Sunrise',
    );
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardTimeline, '07:00 Sunrise');

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Board intro'),
      'Good morning',
    );
    await tester.pumpAndSettle();
    expect(editor.chromecastBoardIntro, 'Good morning');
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

  testWidgets('choosing a preset stores its name and hides the field', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Interleaved'));
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardTimeline, 'Interleaved');
    expect(find.text(_timelineField), findsNothing);
    expect(find.text('Custom…'), findsNothing);
  });

  testWidgets('a saved order matching a preset reselects that preset', (
    tester,
  ) async {
    await _pumpSheet(tester, boardTimeline: 'Sunrise');

    await _toggleService(tester);

    expect(_dropdownValue(tester, _presetDropdown), 'Sunrise');
    expect(find.text(_timelineField), findsNothing);
  });

  testWidgets('an unmatched saved order shows Custom with its raw value', (
    tester,
  ) async {
    await _pumpSheet(tester, boardTimeline: 'sunrise then bus');

    await _toggleService(tester);

    expect(
      _dropdownValue(tester, _presetDropdown),
      ChromecastSettingsSheet.customTimelineValue,
    );
    expect(
      tester
          .widget<TextFormField>(
            find.widgetWithText(TextFormField, _timelineField),
          )
          .initialValue,
      'sunrise then bus',
    );
  });

  testWidgets('moving back to Custom reveals an editable field', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Sunrise'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, _presetDropdown);
    await tester.tap(find.text('Custom…'));
    await tester.pumpAndSettle();

    final field = find.widgetWithText(TextFormField, _timelineField);
    expect(field, findsOneWidget);
    expect(editor.chromecastBoardTimeline, '');

    await tester.enterText(field, 'bus then weather');
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardTimeline, 'bus then weather');
  });

  testWidgets('a failed preset load still allows a custom order', (
    tester,
  ) async {
    final editor = await _pumpSheet(
      tester,
      presetError: const HttpException('503'),
    );

    await _toggleService(tester);

    expect(find.text('Retry'), findsOneWidget);
    expect(find.text(_presetDropdown), findsNothing);

    await tester.enterText(
      find.widgetWithText(TextFormField, _timelineField),
      'bus then weather',
    );
    await tester.pumpAndSettle();

    expect(editor.chromecastBoardTimeline, 'bus then weather');
  });

  testWidgets('a disabled toggle ignores the fields', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await _openDropdown(tester, _deviceDropdown);
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Display offset (minutes)'),
      '15',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Display duration (minutes)'),
      '30',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, _timelineField),
      '07:00 Sunrise',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Board intro'),
      'Good morning',
    );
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
    expect(alarm.chromecast.boardTimeline, '');
    expect(alarm.chromecast.boardIntro, '');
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
