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
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_form_screen.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/kasa_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:provider/provider.dart';

import '../../../helpers/haptic_feedback.dart';

class _FakeAlarmApi implements AlarmApi {
  _FakeAlarmApi(this.saveError);

  final Object saveError;

  @override
  Future<List<Alarm>> getAlarms() => Future.value([]);

  @override
  Future<Alarm> createAlarm(Alarm alarm) => Future.error(saveError);

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

class _FakeDevicesApi implements DevicesApi {
  @override
  Future<KasaPlugsResponse> getKasaPlugs() =>
      Future.value(const KasaPlugsResponse(plugs: []));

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

/// Pumps the new-alarm form with every provider the screen reads and
/// a valid editor state, returning the editor so tests can assert on
/// the mapped save error.
Future<AlarmEditorController> _pumpForm(
  WidgetTester tester, {
  required Object saveError,
}) async {
  final alarmController = AlarmController(
    AlarmRepository(api: _FakeAlarmApi(saveError)),
  );

  final editor = AlarmEditorController(alarmController)
    ..setName('Wake up')
    ..setSonosGroup('group-1')
    ..setRadioStation('radio-uri', 'Radio')
    ..toggleDay('monday');

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider<DeviceOptionsController>.value(
          value: DeviceOptionsController(_FakeDevicesApi()),
        ),
        ChangeNotifierProvider<AlarmEditorController>.value(value: editor),
      ],
      child: const MaterialApp(home: AlarmFormScreen()),
    ),
  );
  await tester.pumpAndSettle();

  return editor;
}

/// Pumps the form, saves it, and returns the editor so tests can
/// assert on the mapped error.
Future<AlarmEditorController> _pumpFormAndSave(
  WidgetTester tester, {
  required Object saveError,
}) async {
  final editor = await _pumpForm(tester, saveError: saveError);

  await tester.tap(find.text('Create alarm'));
  await tester.pumpAndSettle();

  return editor;
}

void main() {
  testWidgets('a 400 naming Kasa shows the error on the Kasa sheet', (
    tester,
  ) async {
    final editor = await _pumpFormAndSave(
      tester,
      saveError: HttpException(
        'API request failed (400): '
        '{"error":"at least one Kasa plug is required"}',
      ),
    );

    expect(editor.saveError?.section, AlarmEditorSection.kasa);
    expect(find.byType(KasaSettingsSheet), findsOneWidget);
    expect(find.text('at least one Kasa plug is required'), findsOneWidget);
  });

  testWidgets('an unmapped error shows the form-level banner', (tester) async {
    final editor = await _pumpFormAndSave(
      tester,
      saveError: HttpException(
        'API request failed (400): '
        '{"error":"alarm volume must be between 0 and 100"}',
      ),
    );

    expect(editor.saveError?.section, AlarmEditorSection.form);
    expect(find.text('alarm volume must be between 0 and 100'), findsOneWidget);
  });

  testWidgets('saving gives haptic feedback as the save dispatches', (
    tester,
  ) async {
    final haptics = recordHapticFeedback(tester);
    await _pumpForm(
      tester,
      saveError: HttpException(
        'API request failed (500): server rejected the save',
      ),
    );

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    // The haptic fires as the save dispatches.
    expect(haptics, ['HapticFeedbackType.mediumImpact']);
  });
}
