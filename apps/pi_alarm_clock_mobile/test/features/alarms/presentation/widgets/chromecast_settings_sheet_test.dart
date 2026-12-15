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

/// Pumps the sheet with both controllers provided and returns the editor
/// so tests can assert on its state. The Sonos selection is set so
/// `buildAlarm` can produce an alarm without touching Sonos UI.
Future<AlarmEditorController> _pumpSheet(
  WidgetTester tester, {
  ChromecastDevicesResponse chromecastResponse = _devices,
}) async {
  final editor =
      AlarmEditorController(
          AlarmController(AlarmRepository(api: _FakeAlarmApi())),
        )
        ..setName('Wake up')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'Radio');

  final devices = DeviceOptionsController(
    _FakeDevicesApi()..chromecastResponse = chromecastResponse,
    StubBoardApi(),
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

void main() {
  testWidgets('enabling the service loads and shows the discovered devices', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    expect(editor.chromecastEnabled, isFalse);
    expect(find.text('Chromecast device'), findsNothing);

    await _toggleService(tester);

    expect(editor.chromecastEnabled, isTrue);
    expect(find.text('Chromecast device'), findsOneWidget);
    expect(find.text('Board timeline'), findsOneWidget);
    expect(find.text('Board intro'), findsOneWidget);

    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
    expect(find.text('Living room'), findsOneWidget);
    expect(find.text('Bedroom'), findsOneWidget);
  });

  testWidgets('selecting a device updates the editor state', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    expect(editor.selectedChromecastDeviceId, 'device-1');

    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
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
      find.widgetWithText(TextFormField, 'Board timeline'),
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

  testWidgets('a disabled toggle ignores the fields', (tester) async {
    final editor = await _pumpSheet(tester);

    await _toggleService(tester);

    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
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
      find.widgetWithText(TextFormField, 'Board timeline'),
      '07:00 Sunrise',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Board intro'),
      'Good morning',
    );
    await tester.pumpAndSettle();

    await _toggleService(tester);

    expect(editor.chromecastEnabled, isFalse);
    expect(find.text('Chromecast device'), findsNothing);
    expect(find.text('Board timeline'), findsNothing);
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
    expect(find.text('Chromecast device'), findsNothing);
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
    expect(find.text('Chromecast device'), findsNothing);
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
