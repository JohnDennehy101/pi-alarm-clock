import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/kasa_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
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
  KasaPlugsResponse kasaResponse = const KasaPlugsResponse(plugs: []);

  @override
  Future<KasaPlugsResponse> getKasaPlugs() => Future.value(kasaResponse);

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() =>
      throw UnimplementedError();

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();
}

const _plugs = KasaPlugsResponse(
  plugs: [
    KasaPlug(
      id: 'plug-1',
      alias: 'Lamp',
      model: 'HS110',
      ip: '192.168.1.50',
      isOn: false,
    ),
    KasaPlug(
      id: 'plug-2',
      alias: 'Coffee maker',
      model: 'KP115',
      ip: '192.168.1.51',
      isOn: false,
    ),
  ],
);

/// Pumps the sheet with both controllers provided and returns the editor
/// so tests can assert on its state. The Sonos selection is set so
/// `buildAlarm` can produce an alarm without touching Sonos UI.
Future<AlarmEditorController> _pumpSheet(
  WidgetTester tester, {
  KasaPlugsResponse kasaResponse = _plugs,
}) async {
  final editor =
      AlarmEditorController(
          AlarmController(AlarmRepository(api: _FakeAlarmApi())),
        )
        ..setName('Wake up')
        ..setSonosGroup('group-1')
        ..setRadioStation('radio-uri', 'Radio');

  final devices = DeviceOptionsController(
    _FakeDevicesApi()..kasaResponse = kasaResponse,
    StubBoardApi(),
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider.value(value: editor),
        ChangeNotifierProvider.value(value: devices),
      ],
      child: const MaterialApp(home: Scaffold(body: KasaSettingsSheet())),
    ),
  );
  await tester.pumpAndSettle();

  return editor;
}

void main() {
  testWidgets('enabling the service loads and shows the discovered plugs', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    expect(editor.kasaEnabled, isFalse);
    expect(find.text('Select plugs'), findsNothing);

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    expect(editor.kasaEnabled, isTrue);
    expect(find.text('Select plugs'), findsOneWidget);
    expect(find.text('Lamp'), findsOneWidget);
    expect(find.text('Coffee maker'), findsOneWidget);
  });

  testWidgets('checking and unchecking a plug updates the editor state', (
    tester,
  ) async {
    final editor = await _pumpSheet(tester);

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Lamp'));
    await tester.pumpAndSettle();
    expect(editor.selectedKasaPlugIds, contains('plug-1'));

    await tester.tap(find.text('Coffee maker'));
    await tester.pumpAndSettle();
    expect(editor.selectedKasaPlugIds, contains('plug-2'));

    await tester.tap(find.text('Lamp'));
    await tester.pumpAndSettle();
    expect(editor.selectedKasaPlugIds, ['plug-2']);
  });

  testWidgets('a disabled toggle ignores the plug list', (tester) async {
    final editor = await _pumpSheet(tester);

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Lamp'));
    await tester.pumpAndSettle();
    expect(editor.selectedKasaPlugIds, contains('plug-1'));

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    expect(editor.kasaEnabled, isFalse);
    expect(find.text('Select plugs'), findsNothing);
    expect(find.text('Lamp'), findsNothing);

    final alarm = editor.buildAlarm();
    expect(alarm.kasa.enabled, isFalse);
    expect(alarm.kasa.plugIds, isEmpty);
  });

  testWidgets('an empty discovery shows the unavailable state', (tester) async {
    await _pumpSheet(tester, kasaResponse: const KasaPlugsResponse(plugs: []));

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    expect(find.text('No Kasa plugs found.'), findsOneWidget);
    expect(find.text('Select plugs'), findsNothing);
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
        child: const MaterialApp(home: Scaffold(body: KasaSettingsSheet())),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byType(SwitchListTile));
    await tester.pumpAndSettle();

    expect(find.text('Retry'), findsOneWidget);
    expect(find.text('Select plugs'), findsNothing);
  });
}

class _FailingDevicesApi implements DevicesApi {
  @override
  Future<KasaPlugsResponse> getKasaPlugs() =>
      Future.error(const HttpException('503'));

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() =>
      throw UnimplementedError();

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();
}
