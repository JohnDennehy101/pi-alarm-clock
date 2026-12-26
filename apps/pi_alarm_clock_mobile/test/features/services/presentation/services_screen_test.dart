import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_light.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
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
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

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
    status: ChromecastStatus(
      available: true,
      connected: true,
      selectedDeviceId: 'cast-1',
    ),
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

  SonosGroupsResponse sonosGroupsResponse = const SonosGroupsResponse(
    groups: [
      SonosGroup(
        id: 'group-1',
        coordinatorId: 'R:1',
        members: [SonosGroupMember(speakerId: 'R:1', name: 'Kitchen')],
      ),
      SonosGroup(
        id: 'group-2',
        coordinatorId: 'R:2',
        members: [SonosGroupMember(speakerId: 'R:2', name: 'Office')],
      ),
    ],
  );
  RadioStationsResponse sonosGroupStationsResponse =
      const RadioStationsResponse(
        stations: [
          RadioStation(
            title: 'BBC Radio 4',
            uri: 'http://example.com/r4',
            metadata: 'meta-4',
          ),
        ],
      );

  Object? sonosError;
  Object? hueError;
  Object? kasaError;
  Object? chromecastError;
  Object? audioError;
  Object? sonosGroupsError;
  Object? sonosGroupStationsError;

  /// Error shared by the Sonos play/radio/stop control calls.
  Object? sonosControlError;
  Object? setSonosGroupVolumeError;

  /// Error shared by the Hue on/off/brightness control calls.
  Object? hueControlError;

  /// The lights the fake reports on the lights read; the on/off
  /// control calls flip their state, so the settle refetch
  /// reflects the server's acknowledged state.
  List<HueLight> hueLights = const [
    HueLight(id: 'light-1', name: 'Desk lamp', isOn: true, brightness: 70),
  ];
  Object? getHueLightsError;

  void _setHueLightsOn(bool isOn) {
    hueLights = [
      for (final light in hueLights)
        HueLight(
          id: light.id,
          name: light.name,
          isOn: isOn,
          brightness: light.brightness,
        ),
    ];
  }

  Object? kasaPlugsError;

  /// Error shared by the Kasa plug on/off control calls.
  Object? kasaControlError;

  /// Error shared by the Chromecast display/stop control calls.
  Object? chromecastControlError;

  /// Error shared by the audio play/stop/volume control calls.
  Object? audioControlError;

  /// The current volume the fake reports on the volume read.
  AudioVolumeResponse audioVolumeResponse = const AudioVolumeResponse(
    volume: 42,
  );
  Object? getVolumeError;

  /// The discovered plugs; the fake flips a plug's state when the
  /// on/off call succeeds, mirroring the fixed server that updates
  /// the cached plug after a switch, so the settle refetch returns
  /// the acknowledged state instead of snapping back.
  List<KasaPlug> kasaPlugs = const [
    KasaPlug(
      id: 'plug-1',
      alias: 'Desk lamp',
      model: 'HS100',
      ip: '10.0.0.10',
      isOn: false,
    ),
    KasaPlug(
      id: 'plug-2',
      alias: 'Floor fan',
      model: 'EP25',
      ip: '10.0.0.11',
      isOn: true,
    ),
  ];

  int turnKasaPlugOnCalls = 0;
  int turnKasaPlugOffCalls = 0;
  int getKasaPlugsCalls = 0;
  String? lastKasaPlugId;

  /// The volume the fake acknowledges for a group volume PUT.
  int acknowledgedGroupVolume = 33;

  /// The brightness the fake acknowledges for a brightness PUT.
  int acknowledgedHueBrightness = 55;

  /// The volume the fake acknowledges for an audio volume PUT.
  int acknowledgedAudioVolume = 66;

  int discoverSonosCalls = 0;
  int connectHueCalls = 0;
  int connectKasaCalls = 0;
  int discoverChromecastCalls = 0;
  int playSonosCalls = 0;
  int radioSonosCalls = 0;
  int stopSonosCalls = 0;
  int setSonosGroupVolumeCalls = 0;
  int turnHueOnCalls = 0;
  int turnHueOffCalls = 0;
  int setHueBrightnessCalls = 0;
  int displayChromecastCalls = 0;
  int stopChromecastCalls = 0;
  int playAudioCalls = 0;
  int stopAudioCalls = 0;
  int getVolumeCalls = 0;
  int setAudioVolumeCalls = 0;

  String? lastDisplayDeviceId;
  String? lastStopDeviceId;

  String? lastPlayGroupId;
  String? lastPlayUri;
  String? lastPlayMetadata;
  String? lastRadioGroupId;
  String? lastRadioName;
  String? lastStopGroupId;
  String? lastVolumeGroupId;
  int? lastVolumeRequested;
  int? lastBrightnessRequested;
  String? lastAudioStation;
  int? lastAudioVolumeRequested;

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
  Future<SonosGroupsResponse> getSonosGroups() {
    if (sonosGroupsError != null) return Future.error(sonosGroupsError!);
    return Future.value(sonosGroupsResponse);
  }

  @override
  Future<ServiceMessageResponse> playSonosGroup(
    String groupId, {
    required String uri,
    String metadata = '',
  }) {
    playSonosCalls++;
    lastPlayGroupId = groupId;
    lastPlayUri = uri;
    lastPlayMetadata = metadata;
    if (sonosControlError != null) return Future.error(sonosControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'playback started'),
    );
  }

  @override
  Future<ServiceMessageResponse> stopSonosGroup(String groupId) {
    stopSonosCalls++;
    lastStopGroupId = groupId;
    if (sonosControlError != null) return Future.error(sonosControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'playback stopped'),
    );
  }

  @override
  Future<SonosGroupVolumeResponse> setSonosGroupVolume(
    String groupId,
    int volume,
  ) {
    setSonosGroupVolumeCalls++;
    lastVolumeGroupId = groupId;
    lastVolumeRequested = volume;
    if (setSonosGroupVolumeError != null) {
      return Future.error(setSonosGroupVolumeError!);
    }
    return Future.value(
      SonosGroupVolumeResponse(
        message: 'group volume updated',
        volume: acknowledgedGroupVolume,
      ),
    );
  }

  @override
  Future<ServiceMessageResponse> playSonosGroupRadio(
    String groupId,
    String name,
  ) {
    radioSonosCalls++;
    lastRadioGroupId = groupId;
    lastRadioName = name;
    if (sonosControlError != null) return Future.error(sonosControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'radio playback started'),
    );
  }

  @override
  Future<RadioStationsResponse> getSonosGroupRadioStations(String groupId) {
    if (sonosGroupStationsError != null) {
      return Future.error(sonosGroupStationsError!);
    }
    return Future.value(sonosGroupStationsResponse);
  }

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
  Future<HueLightsResponse> getHueLights() {
    if (getHueLightsError != null) return Future.error(getHueLightsError!);
    return Future.value(HueLightsResponse(lights: hueLights));
  }

  @override
  Future<ServiceMessageResponse> turnHueOn() {
    turnHueOnCalls++;
    if (hueControlError != null) return Future.error(hueControlError!);
    _setHueLightsOn(true);
    return Future.value(
      const ServiceMessageResponse(message: 'Hue lights switched on'),
    );
  }

  @override
  Future<ServiceMessageResponse> turnHueOff() {
    turnHueOffCalls++;
    if (hueControlError != null) return Future.error(hueControlError!);
    _setHueLightsOn(false);
    return Future.value(
      const ServiceMessageResponse(message: 'Hue lights switched off'),
    );
  }

  @override
  Future<HueBrightnessResponse> setHueBrightness(int brightness) {
    setHueBrightnessCalls++;
    lastBrightnessRequested = brightness;
    if (hueControlError != null) return Future.error(hueControlError!);
    return Future.value(
      HueBrightnessResponse(
        message: 'Brightness updated',
        brightness: acknowledgedHueBrightness,
      ),
    );
  }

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
  Future<KasaPlugsResponse> getKasaPlugs() {
    getKasaPlugsCalls++;
    if (kasaPlugsError != null) return Future.error(kasaPlugsError!);
    return Future.value(KasaPlugsResponse(plugs: kasaPlugs));
  }

  void _setPlugState(String plugId, bool isOn) {
    kasaPlugs = [
      for (final plug in kasaPlugs)
        if (plug.id == plugId)
          KasaPlug(
            id: plug.id,
            alias: plug.alias,
            model: plug.model,
            ip: plug.ip,
            isOn: isOn,
          )
        else
          plug,
    ];
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId) {
    turnKasaPlugOnCalls++;
    lastKasaPlugId = plugId;
    if (kasaControlError != null) return Future.error(kasaControlError!);
    _setPlugState(plugId, true);
    return Future.value(
      KasaSwitchResponse(message: 'plug switched on', plugId: plugId),
    );
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) {
    turnKasaPlugOffCalls++;
    lastKasaPlugId = plugId;
    if (kasaControlError != null) return Future.error(kasaControlError!);
    _setPlugState(plugId, false);
    return Future.value(
      KasaSwitchResponse(message: 'plug switched off', plugId: plugId),
    );
  }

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
  }) {
    displayChromecastCalls++;
    lastDisplayDeviceId = deviceId;
    if (chromecastControlError != null) {
      return Future.error(chromecastControlError!);
    }
    return Future.value(
      const ChromecastDisplayResponse(
        message: 'Board displayed on Chromecast',
        deviceId: 'cast-1',
        windowMinutes: 1,
        sessionStart: '',
      ),
    );
  }

  @override
  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''}) {
    stopChromecastCalls++;
    lastStopDeviceId = deviceId;
    if (chromecastControlError != null) {
      return Future.error(chromecastControlError!);
    }
    return Future.value(
      const ChromecastStopResponse(
        message: 'Chromecast board stopped',
        deviceId: 'cast-1',
      ),
    );
  }

  @override
  Future<ServiceMessageResponse> playAudioRadio(String station) {
    playAudioCalls++;
    lastAudioStation = station;
    if (audioControlError != null) return Future.error(audioControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'Playback started'),
    );
  }

  @override
  Future<ServiceMessageResponse> playAudioFile(String filename) =>
      throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> stopAudio() {
    stopAudioCalls++;
    if (audioControlError != null) return Future.error(audioControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'Playback stopped'),
    );
  }

  @override
  Future<AudioVolumeResponse> getVolume() {
    getVolumeCalls++;
    if (getVolumeError != null) return Future.error(getVolumeError!);
    return Future.value(audioVolumeResponse);
  }

  @override
  Future<AudioVolumeResponse> setVolume(int volume) {
    setAudioVolumeCalls++;
    lastAudioVolumeRequested = volume;
    if (audioControlError != null) return Future.error(audioControlError!);
    return Future.value(AudioVolumeResponse(volume: acknowledgedAudioVolume));
  }

  @override
  Future<RadioStationsResponse> getAudioRadioStations() {
    if (audioError != null) return Future.error(audioError!);
    return Future.value(audioStationsResponse);
  }
}

/// Pumps the services screen on a tall viewport so every section is
/// visible without scrolling, inside a Scaffold like the app shell
/// hosts it in.
Future<void> _pumpScreen(WidgetTester tester, _FakeServicesApi api) async {
  tester.view.physicalSize = const Size(1000, 4400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<ServicesController>.value(
      value: ServicesController(api),
      child: ChangeNotifierProvider<HapticsController>(
        create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        child: MaterialApp(home: Scaffold(body: ServicesScreen())),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(ServiceSection, title);

Finder _plugSwitch(String alias) => find.descendant(
  of: find.widgetWithText(SwitchListTile, alias),
  matching: find.byType(Switch),
);

/// Taps the section headed by [title] to toggle its expansion.
Future<void> _toggleSection(WidgetTester tester, String title) async {
  await tester.tap(
    find.descendant(of: _section(title), matching: find.text(title)),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('each section renders from the fake services', (tester) async {
    await _pumpScreen(tester, _FakeServicesApi());

    // The sections are collapsed by default; their status lines
    // render regardless.
    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Philips Hue'), findsOneWidget);
    expect(find.text('Kasa'), findsOneWidget);
    expect(find.text('Chromecast'), findsOneWidget);
    expect(find.text('Audio'), findsOneWidget);

    expect(find.text('Connected'), findsNWidgets(4));
    expect(find.text('2 radio stations'), findsOneWidget);
  });

  testWidgets(
    'the screen carries no inset of its own; the Manage shell owns it',
    (tester) async {
      await _pumpScreen(tester, _FakeServicesApi());

      // ServicesScreen renders inside ManageScreen's single SafeArea in
      // the app (asserted in test/app/navigation/manage_screen_test.dart),
      // so pumped on its own it applies no inset: system padding leaves
      // the header where it is. If a screen-level SafeArea were ever
      // re-added, this test and the shell's single-inset test would both
      // fail.
      final headerY = tester.getTopLeft(find.text('Services')).dy;

      tester.view.padding = FakeViewPadding(top: 24);
      await tester.pump();

      expect(tester.getTopLeft(find.text('Services')).dy, headerY);
    },
  );

  testWidgets('sections are collapsed by default and show only their status', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakeServicesApi());

    // Every section is collapsed to its status line, visible
    // without scrolling.
    expect(find.text('Connected'), findsNWidgets(4));
    expect(find.text('2 radio stations'), findsOneWidget);

    // No section's controls are on screen.
    expect(find.text('Brightness'), findsNothing);
    expect(find.text('Volume'), findsNothing);
    expect(find.text('Radio stations'), findsNothing);
    expect(find.text('Display board'), findsNothing);
    expect(find.byType(Switch), findsNothing);

    // The stop-all control sits outside the sections.
    expect(find.text('Stop all services'), findsOneWidget);
  });

  testWidgets('expanding one section collapses the other', (tester) async {
    await _pumpScreen(tester, _FakeServicesApi());

    await _toggleSection(tester, 'Sonos');
    expect(find.text('Volume'), findsOneWidget);

    await _toggleSection(tester, 'Philips Hue');

    // The Sonos section collapsed when Hue expanded.
    expect(find.text('Brightness'), findsOneWidget);
    expect(find.text('Volume'), findsNothing);
  });

  testWidgets(
    'an expanded section keeps its acknowledged control state across collapse',
    (tester) async {
      final api = _FakeServicesApi();
      await _pumpScreen(tester, api);

      await _toggleSection(tester, 'Kasa');
      await tester.tap(_plugSwitch('Desk lamp'));
      await tester.pumpAndSettle();
      expect(tester.widget<Switch>(_plugSwitch('Desk lamp')).value, isTrue);

      await _toggleSection(tester, 'Kasa'); // collapse
      await _toggleSection(tester, 'Kasa'); // expand again

      // The acknowledged switch state survived the round trip.
      expect(tester.widget<Switch>(_plugSwitch('Desk lamp')).value, isTrue);
      expect(api.turnKasaPlugOnCalls, 1);
    },
  );

  testWidgets('a section with an error shows it without affecting the others', (
    tester,
  ) async {
    final api = _FakeServicesApi()
      ..hueError = const HttpException(
        'API request failed (503): bridge unreachable',
      );

    await _pumpScreen(tester, api);

    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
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

  testWidgets(
    'the Sonos controls dispatch play, radio, and stop to the selected group',
    (tester) async {
      final api = _FakeServicesApi();
      await _pumpScreen(tester, api);
      await _toggleSection(tester, 'Sonos');

      // The first group is selected automatically and its stations
      // are listed.
      expect(find.text('Kitchen'), findsOneWidget);
      expect(find.text('BBC Radio 4'), findsOneWidget);

      // Tapping a station plays it through Sonos's radio catalogue.
      await tester.tap(find.text('BBC Radio 4'));
      await tester.pumpAndSettle();

      expect(api.radioSonosCalls, 1);
      expect(api.lastRadioGroupId, 'group-1');
      expect(api.lastRadioName, 'BBC Radio 4');

      // The trailing action plays the station's stream URI directly.
      await tester.tap(find.byTooltip('Play BBC Radio 4 stream'));
      await tester.pumpAndSettle();

      expect(api.playSonosCalls, 1);
      expect(api.lastPlayGroupId, 'group-1');
      expect(api.lastPlayUri, 'http://example.com/r4');
      expect(api.lastPlayMetadata, 'meta-4');

      await tester.tap(
        find.descendant(of: _section('Sonos'), matching: find.text('Stop')),
      );
      await tester.pumpAndSettle();

      expect(api.stopSonosCalls, 1);
      expect(api.lastStopGroupId, 'group-1');
    },
  );

  testWidgets('the volume slider settles on the acknowledged volume', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Sonos');

    final slider = find.descendant(
      of: _section('Sonos'),
      matching: find.byType(Slider),
    );

    await tester.drag(slider, const Offset(-300, 0));
    await tester.pumpAndSettle();

    expect(api.setSonosGroupVolumeCalls, 1);
    expect(api.lastVolumeGroupId, 'group-1');
    expect(api.lastVolumeRequested, isNotNull);

    // The slider settles to the volume the server acknowledged, not
    // the requested value.
    expect(tester.widget<Slider>(slider).value, 33);

    // The acknowledged edit is confirmed by a transient message.
    expect(find.text('Volume updated'), findsOneWidget);
  });

  testWidgets(
    'a failing Sonos control shows an inline error without affecting the others',
    (tester) async {
      final api = _FakeServicesApi()
        ..sonosControlError = const HttpException(
          'API request failed (500): speaker unreachable',
        );
      await _pumpScreen(tester, api);
      await _toggleSection(tester, 'Sonos');

      await tester.tap(
        find.descendant(of: _section('Sonos'), matching: find.text('Stop')),
      );
      await tester.pumpAndSettle();

      expect(api.stopSonosCalls, 1);
      expect(
        find.descendant(
          of: _section('Sonos'),
          matching: find.text('The alarm clock server returned an error.'),
        ),
        findsOneWidget,
      );

      // The control failure does not mark the service unavailable,
      // and the other sections are untouched.
      expect(find.text('Connected'), findsNWidgets(4));
    },
  );

  testWidgets('the Hue controls dispatch lights on, off, and brightness', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Philips Hue');

    await tester.tap(
      find.descendant(of: _section('Philips Hue'), matching: find.text('On')),
    );
    await tester.pumpAndSettle();

    expect(api.turnHueOnCalls, 1);

    await tester.tap(
      find.descendant(of: _section('Philips Hue'), matching: find.text('Off')),
    );
    await tester.pumpAndSettle();

    expect(api.turnHueOffCalls, 1);

    final slider = find.descendant(
      of: _section('Philips Hue'),
      matching: find.byType(Slider),
    );
    await tester.drag(slider, const Offset(-300, 0));
    await tester.pumpAndSettle();

    expect(api.setHueBrightnessCalls, 1);
    expect(api.lastBrightnessRequested, isNotNull);

    // The slider settles to the brightness the server acknowledged,
    // not the requested value.
    expect(tester.widget<Slider>(slider).value, api.acknowledgedHueBrightness);

    // The acknowledged edit is confirmed by a transient message.
    expect(find.text('Brightness updated'), findsOneWidget);
  });

  testWidgets('the Hue section shows the loaded lights state', (tester) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Philips Hue');

    // The lights are on, so the On control shows the state.
    expect(find.widgetWithText(FilledButton, 'On'), findsOneWidget);

    // A successful off changes the shown state.
    await tester.tap(
      find.descendant(of: _section('Philips Hue'), matching: find.text('Off')),
    );
    await tester.pumpAndSettle();

    expect(api.turnHueOffCalls, 1);
    expect(find.widgetWithText(FilledButton, 'Off'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'On'), findsNothing);
  });

  testWidgets('the brightness slider seeds from the lights', (tester) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Philips Hue');

    final slider = find.descendant(
      of: _section('Philips Hue'),
      matching: find.byType(Slider),
    );

    // The load seeds the slider from the lights' brightness,
    // dispatching nothing on its own.
    expect(tester.widget<Slider>(slider).value, 70);
    expect(api.setHueBrightnessCalls, 0);
  });

  testWidgets(
    'an unavailable lights read leaves the brightness slider at its minimum',
    (tester) async {
      final api = _FakeServicesApi()
        ..getHueLightsError = const HttpException(
          'API request failed (503): bridge unreachable',
        );
      await _pumpScreen(tester, api);
      await _toggleSection(tester, 'Philips Hue');

      final slider = find.descendant(
        of: _section('Philips Hue'),
        matching: find.byType(Slider),
      );

      // The unknown brightness presents the minimum, not the
      // maximum.
      expect(tester.widget<Slider>(slider).value, 1);
      expect(api.setHueBrightnessCalls, 0);
    },
  );

  testWidgets('a failing Hue control shows an inline error', (tester) async {
    final api = _FakeServicesApi()
      ..hueControlError = const HttpException(
        'API request failed (503): bridge unreachable',
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Philips Hue');

    await tester.tap(
      find.descendant(of: _section('Philips Hue'), matching: find.text('Off')),
    );
    await tester.pumpAndSettle();

    expect(api.turnHueOffCalls, 1);
    expect(
      find.descendant(
        of: _section('Philips Hue'),
        matching: find.text('The alarm clock server returned an error.'),
      ),
      findsOneWidget,
    );

    // The control failure does not mark the service unavailable,
    // and the other sections are untouched.
    expect(find.text('Connected'), findsNWidgets(4));
  });

  testWidgets(
    'the Kasa plug switches dispatch on and off and settle on the acknowledged state',
    (tester) async {
      final api = _FakeServicesApi();
      await _pumpScreen(tester, api);
      await _toggleSection(tester, 'Kasa');

      // Both discovered plugs render with their discovered state.
      expect(tester.widget<Switch>(_plugSwitch('Desk lamp')).value, isFalse);
      expect(tester.widget<Switch>(_plugSwitch('Floor fan')).value, isTrue);
      expect(api.getKasaPlugsCalls, 1);

      await tester.tap(_plugSwitch('Desk lamp'));
      await tester.pumpAndSettle();

      expect(api.turnKasaPlugOnCalls, 1);
      expect(api.lastKasaPlugId, 'plug-1');
      // The switch response carries no state, so the settle comes
      // from a plug-list refetch that reports the acknowledged on.
      expect(api.getKasaPlugsCalls, 2);
      expect(tester.widget<Switch>(_plugSwitch('Desk lamp')).value, isTrue);

      await tester.tap(_plugSwitch('Floor fan'));
      await tester.pumpAndSettle();

      expect(api.turnKasaPlugOffCalls, 1);
      expect(api.lastKasaPlugId, 'plug-2');
      expect(api.getKasaPlugsCalls, 3);
      expect(tester.widget<Switch>(_plugSwitch('Floor fan')).value, isFalse);
    },
  );

  testWidgets('a failing Kasa control shows an inline error', (tester) async {
    final api = _FakeServicesApi()
      ..kasaControlError = const HttpException(
        'API request failed (500): plug unreachable',
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Kasa');

    await tester.tap(_plugSwitch('Desk lamp'));
    await tester.pumpAndSettle();

    expect(api.turnKasaPlugOnCalls, 1);
    expect(api.lastKasaPlugId, 'plug-1');
    expect(
      find.descendant(
        of: _section('Kasa'),
        matching: find.text('The alarm clock server returned an error.'),
      ),
      findsOneWidget,
    );

    // The switch keeps the last acknowledged state, the control
    // failure does not mark the service unavailable, and the other
    // sections are untouched.
    expect(tester.widget<Switch>(_plugSwitch('Desk lamp')).value, isFalse);
    expect(find.text('Connected'), findsNWidgets(4));
  });

  testWidgets('the Chromecast controls dispatch board display and stop', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Chromecast');

    await tester.tap(
      find.descendant(
        of: _section('Chromecast'),
        matching: find.text('Display board'),
      ),
    );
    await tester.pumpAndSettle();

    expect(api.displayChromecastCalls, 1);
    // The control targets the server's selected device.
    expect(api.lastDisplayDeviceId, 'cast-1');

    await tester.tap(
      find.descendant(of: _section('Chromecast'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopChromecastCalls, 1);
    expect(api.lastStopDeviceId, 'cast-1');
  });

  testWidgets('a failing Chromecast control shows an inline error', (
    tester,
  ) async {
    final api = _FakeServicesApi()
      ..chromecastControlError = const HttpException(
        'API request failed (503): Chromecast unreachable',
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Chromecast');

    await tester.tap(
      find.descendant(of: _section('Chromecast'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopChromecastCalls, 1);
    expect(
      find.descendant(
        of: _section('Chromecast'),
        matching: find.text('The alarm clock server returned an error.'),
      ),
      findsOneWidget,
    );

    // The control failure does not mark the service unavailable,
    // and the other sections are untouched.
    expect(find.text('Connected'), findsNWidgets(4));
  });

  testWidgets('the audio slider seeds from the server\'s current volume', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    final slider = find.descendant(
      of: _section('Audio'),
      matching: find.byType(Slider),
    );

    // The load seeds the slider from the volume read, dispatching
    // nothing on its own.
    expect(tester.widget<Slider>(slider).value, 42);
    expect(api.getVolumeCalls, 1);
    expect(api.setAudioVolumeCalls, 0);
  });

  testWidgets(
    'an unavailable volume read leaves the audio slider at its minimum',
    (tester) async {
      final api = _FakeServicesApi()
        ..getVolumeError = ServerErrorException.fromResponse(
          http.Response('{"error":"no Sonos speaker connected"}', 503),
        );
      await _pumpScreen(tester, api);
      await _toggleSection(tester, 'Audio');

      final slider = find.descendant(
        of: _section('Audio'),
        matching: find.byType(Slider),
      );

      // The unknown volume presents the minimum, not the maximum.
      expect(tester.widget<Slider>(slider).value, 0);
      expect(api.setAudioVolumeCalls, 0);
      expect(
        find.descendant(
          of: _section('Audio'),
          matching: find.text('no Sonos speaker connected'),
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets('the audio controls dispatch station play, stop, and volume', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    // The station list from the radio-stations endpoint is playable.
    expect(find.text('BBC'), findsOneWidget);
    await tester.tap(find.text('BBC'));
    await tester.pumpAndSettle();

    expect(api.playAudioCalls, 1);
    expect(api.lastAudioStation, 'BBC');

    await tester.tap(
      find.descendant(of: _section('Audio'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 1);

    final slider = find.descendant(
      of: _section('Audio'),
      matching: find.byType(Slider),
    );
    await tester.drag(slider, const Offset(-300, 0));
    await tester.pumpAndSettle();

    expect(api.setAudioVolumeCalls, 1);
    expect(api.lastAudioVolumeRequested, isNotNull);

    // The slider settles to the volume the server acknowledged, not
    // the requested value.
    expect(tester.widget<Slider>(slider).value, api.acknowledgedAudioVolume);

    // The acknowledged edit is confirmed by a transient message.
    expect(find.text('Volume updated'), findsOneWidget);
  });

  testWidgets('a successful station play shows the station as playing, and '
      'stop clears it', (tester) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    await tester.tap(find.text('BBC'));
    await tester.pumpAndSettle();

    expect(api.playAudioCalls, 1);
    expect(api.lastAudioStation, 'BBC');
    expect(find.text('Now playing: BBC'), findsOneWidget);

    await tester.tap(
      find.descendant(of: _section('Audio'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 1);
    expect(find.text('Now playing: BBC'), findsNothing);
  });

  testWidgets('a failing station play shows the server\'s message and no '
      'now-playing line', (tester) async {
    final api = _FakeServicesApi()
      ..audioControlError = ServerErrorException.fromResponse(
        http.Response('{"error":"no Sonos speaker connected"}', 503),
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    await tester.tap(find.text('BBC'));
    await tester.pumpAndSettle();

    expect(api.playAudioCalls, 1);
    expect(api.lastAudioStation, 'BBC');
    expect(
      find.descendant(
        of: _section('Audio'),
        matching: find.text('no Sonos speaker connected'),
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Now playing:'), findsNothing);
  });

  testWidgets('a failing audio control shows an inline error', (tester) async {
    final api = _FakeServicesApi()
      ..audioControlError = const HttpException(
        'API request failed (503): audio unreachable',
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    await tester.tap(
      find.descendant(of: _section('Audio'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 1);
    expect(
      find.descendant(
        of: _section('Audio'),
        matching: find.text('The alarm clock server returned an error.'),
      ),
      findsOneWidget,
    );

    // The control failure does not mark the service unavailable,
    // and the other sections are untouched.
    expect(find.text('Connected'), findsNWidgets(4));
  });

  testWidgets("an audio control error carrying the server's message shows "
      'it instead of the generic sentence', (tester) async {
    final api = _FakeServicesApi()
      ..audioControlError = ServerErrorException.fromResponse(
        http.Response('{"error":"no Sonos speaker connected"}', 503),
      );
    await _pumpScreen(tester, api);
    await _toggleSection(tester, 'Audio');

    await tester.tap(
      find.descendant(of: _section('Audio'), matching: find.text('Stop')),
    );
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 1);
    expect(
      find.descendant(
        of: _section('Audio'),
        matching: find.text('no Sonos speaker connected'),
      ),
      findsOneWidget,
    );
    expect(
      find.text('The alarm clock server returned an error.'),
      findsNothing,
    );
  });

  testWidgets('the stop-all control asks confirmation naming the target, then '
      'dispatches the same stop calls the alarm stop uses', (tester) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);

    await tester.tap(find.text('Stop all services'));
    await tester.pumpAndSettle();

    // The dialog names the target before any stop call is made.
    expect(find.text('Stop all services?'), findsOneWidget);
    expect(api.stopAudioCalls, 0);
    expect(api.stopSonosCalls, 0);

    await tester.tap(find.widgetWithText(FilledButton, 'Stop all'));
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 1);
    // The selected group is stopped through the group stop call.
    expect(api.stopSonosCalls, 1);
    expect(api.lastStopGroupId, 'group-1');
    expect(api.turnHueOffCalls, 1);
    // Only the plug that is on is switched off.
    expect(api.turnKasaPlugOffCalls, 1);
    expect(api.lastKasaPlugId, 'plug-2');
    expect(api.stopChromecastCalls, 1);
    expect(api.lastStopDeviceId, 'cast-1');
  });

  testWidgets('cancelling the stop-all confirmation sends no stop calls', (
    tester,
  ) async {
    final api = _FakeServicesApi();
    await _pumpScreen(tester, api);

    await tester.tap(find.text('Stop all services'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.stopAudioCalls, 0);
    expect(api.stopSonosCalls, 0);
    expect(api.turnHueOffCalls, 0);
    expect(api.turnKasaPlugOffCalls, 0);
    expect(api.stopChromecastCalls, 0);
  });

  testWidgets(
    'one failing service in the stop-all control does not block the others',
    (tester) async {
      final api = _FakeServicesApi()
        ..audioControlError = const HttpException(
          'API request failed (503): audio unreachable',
        );
      await _pumpScreen(tester, api);

      await tester.tap(find.text('Stop all services'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Stop all'));
      await tester.pumpAndSettle();

      // The failure is reported against the stop control...
      expect(find.textContaining('Audio:'), findsOneWidget);

      // ...and the other services were still stopped.
      expect(api.stopSonosCalls, 1);
      expect(api.turnHueOffCalls, 1);
      expect(api.turnKasaPlugOffCalls, 1);
      expect(api.stopChromecastCalls, 1);

      // Retry re-runs the composed stop directly, without asking
      // for the confirmation again.
      await tester.tap(find.text('Retry'));
      await tester.pumpAndSettle();
      expect(api.stopSonosCalls, 2);
      expect(find.byType(AlertDialog), findsNothing);
    },
  );
}
