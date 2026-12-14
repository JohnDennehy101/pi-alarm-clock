import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/audio_volume_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_display_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/hue_brightness_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/sonos_group_volume_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/services_screen.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';
import 'package:provider/provider.dart';

/// Fake [ServicesApi] with per-endpoint errors and call counters,
/// so the screen tests can exercise one failing service at a time
/// and assert what each connect action dispatches.
class _FakeServicesApi implements ServicesApi {
  SonosResponse sonosResponse = const SonosResponse(
    status: SonosStatus(available: true, connected: true),
    speakers: [],
  );
  HueStatus hueResponse = const HueStatus(available: true, connected: true);
  KasaStatus kasaResponse = const KasaStatus(available: true, connected: true);
  ChromecastStatusResponse chromecastResponse = const ChromecastStatusResponse(
    status: ChromecastStatus(available: true, connected: true),
    devices: [],
  );
  RadioStationsResponse audioStationsResponse = const RadioStationsResponse(
    stations: [
      RadioStation(title: 'BBC', uri: 'http://example.com/bbc', metadata: ''),
      RadioStation(
        title: 'Radio 4',
        uri: 'http://example.com/r4',
        metadata: '',
      ),
    ],
  );

  Object? sonosError;
  Object? hueError;
  Object? kasaError;
  Object? chromecastError;
  Object? audioError;

  int discoverSonosCalls = 0;
  int connectHueCalls = 0;
  int connectKasaCalls = 0;
  int discoverChromecastCalls = 0;

  @override
  Future<SonosResponse> getSonos() {
    if (sonosError != null) return Future.error(sonosError!);
    return Future.value(sonosResponse);
  }

  @override
  Future<SonosResponse> discoverSonos() {
    discoverSonosCalls++;
    return Future.value(sonosResponse);
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> playSonosGroup(
    String groupId, {
    required String uri,
    String metadata = '',
  }) => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> stopSonosGroup(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupVolumeResponse> setSonosGroupVolume(
    String groupId,
    int volume,
  ) => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> playSonosGroupRadio(
    String groupId,
    String name,
  ) => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosGroupRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<HueStatus> getHue() {
    if (hueError != null) return Future.error(hueError!);
    return Future.value(hueResponse);
  }

  @override
  Future<HueStatus> connectHue() {
    connectHueCalls++;
    return Future.value(const HueStatus(available: true, connected: true));
  }

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> turnHueOn() => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> turnHueOff() => throw UnimplementedError();

  @override
  Future<HueBrightnessResponse> setHueBrightness(int brightness) =>
      throw UnimplementedError();

  @override
  Future<KasaStatus> getKasa() {
    if (kasaError != null) return Future.error(kasaError!);
    return Future.value(kasaResponse);
  }

  @override
  Future<KasaStatus> connectKasa() {
    connectKasaCalls++;
    return Future.value(const KasaStatus(available: true, connected: true));
  }

  @override
  Future<KasaPlugsResponse> getKasaPlugs() => throw UnimplementedError();

  @override
  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId) =>
      throw UnimplementedError();

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) =>
      throw UnimplementedError();

  @override
  Future<ChromecastStatusResponse> getChromecast() {
    if (chromecastError != null) return Future.error(chromecastError!);
    return Future.value(chromecastResponse);
  }

  @override
  Future<ChromecastStatusResponse> discoverChromecast() {
    discoverChromecastCalls++;
    return Future.value(chromecastResponse);
  }

  @override
  Future<ChromecastDisplayResponse> displayChromecast({
    String deviceId = '',
    int windowMinutes = 0,
    String stopNumber = '',
    String boardTimeline = '',
    String boardIntro = '',
    String sessionStart = '',
  }) => throw UnimplementedError();

  @override
  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''}) =>
      throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> playAudioRadio(String station) =>
      throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> playAudioFile(String filename) =>
      throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> stopAudio() => throw UnimplementedError();

  @override
  Future<AudioVolumeResponse> setVolume(int volume) =>
      throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getAudioRadioStations() {
    if (audioError != null) return Future.error(audioError!);
    return Future.value(audioStationsResponse);
  }
}

/// Pumps the services screen on a tall viewport so every section is
/// visible without scrolling.
Future<void> _pumpScreen(WidgetTester tester, _FakeServicesApi api) async {
  tester.view.physicalSize = const Size(1000, 2200);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<ServicesController>.value(
      value: ServicesController(api),
      child: const MaterialApp(home: ServicesScreen()),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(ServiceSection, title);

void main() {
  testWidgets('each section renders from the fake services', (tester) async {
    await _pumpScreen(tester, _FakeServicesApi());

    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Philips Hue'), findsOneWidget);
    expect(find.text('Kasa'), findsOneWidget);
    expect(find.text('Chromecast'), findsOneWidget);
    expect(find.text('Audio'), findsOneWidget);

    expect(find.text('Connected'), findsNWidgets(4));
    expect(find.text('2 radio stations'), findsOneWidget);
  });

  testWidgets('a section with an error shows it without affecting the others', (
    tester,
  ) async {
    final api = _FakeServicesApi()
      ..hueError = const HttpException(
        'API request failed (503): bridge unreachable',
      );

    await _pumpScreen(tester, api);

    expect(find.textContaining('503'), findsOneWidget);
    expect(find.text('Unavailable'), findsOneWidget);

    // The other services still render their healthy status.
    expect(find.text('Connected'), findsNWidgets(3));
    expect(find.text('2 radio stations'), findsOneWidget);
  });

  testWidgets('the connect actions dispatch to the controller', (tester) async {
    final api = _FakeServicesApi()
      ..hueResponse = const HueStatus(available: true, connected: false);

    await _pumpScreen(tester, api);

    // The Hue bridge is discovered but not connected yet.
    expect(find.text('Available'), findsOneWidget);

    await tester.tap(
      find.descendant(
        of: _section('Philips Hue'),
        matching: find.text('Connect'),
      ),
    );
    await tester.pumpAndSettle();

    expect(api.connectHueCalls, 1);
    // The section reflects the acknowledged connect result.
    expect(find.text('Connected'), findsNWidgets(4));

    await tester.tap(
      find.descendant(of: _section('Kasa'), matching: find.text('Connect')),
    );
    await tester.tap(
      find.descendant(of: _section('Sonos'), matching: find.text('Rediscover')),
    );
    await tester.tap(
      find.descendant(
        of: _section('Chromecast'),
        matching: find.text('Rediscover'),
      ),
    );
    await tester.pumpAndSettle();

    expect(api.connectKasaCalls, 1);
    expect(api.discoverSonosCalls, 1);
    expect(api.discoverChromecastCalls, 1);
  });
}
