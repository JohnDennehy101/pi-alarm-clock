import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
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

/// Fake [ServicesApi] whose status loads can be made to fail
/// individually; the control methods are never exercised here.
class _FakeServicesApi implements ServicesApi {
  SonosResponse sonosResponse = const SonosResponse(
    status: SonosStatus(available: true, connected: true),
    speakers: [],
  );
  HueStatus hueResponse = const HueStatus(available: true, connected: true);
  KasaStatus kasaResponse = const KasaStatus(available: true, connected: true);
  KasaPlugsResponse kasaPlugsResponse = const KasaPlugsResponse(
    plugs: [
      KasaPlug(
        id: 'plug-1',
        alias: 'Desk lamp',
        model: 'HS100',
        ip: '10.0.0.10',
        isOn: false,
      ),
    ],
  );
  ChromecastStatusResponse chromecastResponse = const ChromecastStatusResponse(
    status: ChromecastStatus(available: true, connected: true),
    devices: [],
  );
  RadioStationsResponse audioStationsResponse = const RadioStationsResponse(
    stations: [],
  );
  AudioVolumeResponse audioVolumeResponse = const AudioVolumeResponse(
    volume: 42,
  );

  Object? sonosError;
  Object? hueError;
  Object? kasaError;
  Object? chromecastError;
  Object? audioError;
  Object? getVolumeError;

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
  Map<String, RadioStationsResponse> sonosGroupStationsResponses = {
    'group-1': const RadioStationsResponse(
      stations: [
        RadioStation(
          title: 'BBC Radio 4',
          uri: 'http://example.com/r4',
          metadata: 'meta-4',
        ),
      ],
    ),
  };

  Object? sonosGroupsError;
  Object? sonosGroupStationsError;

  /// Error shared by the play/radio/stop control calls.
  Object? sonosControlError;
  Object? setSonosGroupVolumeError;

  /// The volume the fake acknowledges for a volume PUT, which may
  /// differ from the requested value.
  int acknowledgedGroupVolume = 42;

  /// Error shared by the Hue on/off/brightness control calls.
  Object? hueControlError;

  /// The lights the fake reports on the lights read; the on/off
  /// control calls flip their state, so the settle refetch
  /// reflects the server's acknowledged state.
  List<HueLight> hueLights = const [
    HueLight(id: 'light-1', name: 'Desk lamp', isOn: true, brightness: 70),
  ];
  Object? getHueLightsError;
  int getHueLightsCalls = 0;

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

  /// The brightness the fake acknowledges for a brightness PUT,
  /// which may differ from the requested value.
  int acknowledgedHueBrightness = 55;

  int getSonosGroupsCalls = 0;
  int getSonosGroupRadioStationsCalls = 0;
  int turnHueOnCalls = 0;
  int turnHueOffCalls = 0;
  int setHueBrightnessCalls = 0;
  int turnKasaPlugOnCalls = 0;
  int turnKasaPlugOffCalls = 0;
  int getKasaPlugsCalls = 0;

  String? lastStationsGroupId;
  String? lastPlayGroupId;
  String? lastPlayUri;
  String? lastPlayMetadata;
  String? lastRadioGroupId;
  String? lastRadioName;
  String? lastStopGroupId;
  String? lastVolumeGroupId;
  int? lastVolumeRequested;
  int? lastBrightnessRequested;
  String? lastKasaPlugId;

  Object? discoverSonosError;
  Object? connectHueError;
  Object? connectKasaError;
  Object? discoverChromecastError;

  int sonosCalls = 0;
  int hueCalls = 0;
  int kasaCalls = 0;
  int chromecastCalls = 0;
  int audioCalls = 0;
  int getVolumeCalls = 0;

  int discoverSonosCalls = 0;
  int connectHueCalls = 0;
  int connectKasaCalls = 0;
  int discoverChromecastCalls = 0;

  @override
  Future<SonosResponse> getSonos() {
    sonosCalls++;
    if (sonosError != null) return Future.error(sonosError!);
    return Future.value(sonosResponse);
  }

  @override
  Future<HueStatus> getHue() {
    hueCalls++;
    if (hueError != null) return Future.error(hueError!);
    return Future.value(hueResponse);
  }

  @override
  Future<KasaStatus> getKasa() {
    kasaCalls++;
    if (kasaError != null) return Future.error(kasaError!);
    return Future.value(kasaResponse);
  }

  @override
  Future<ChromecastStatusResponse> getChromecast() {
    chromecastCalls++;
    if (chromecastError != null) return Future.error(chromecastError!);
    return Future.value(chromecastResponse);
  }

  @override
  Future<RadioStationsResponse> getAudioRadioStations() {
    audioCalls++;
    if (audioError != null) return Future.error(audioError!);
    return Future.value(audioStationsResponse);
  }

  @override
  Future<SonosResponse> discoverSonos() {
    discoverSonosCalls++;
    if (discoverSonosError != null) {
      return Future.error(discoverSonosError!);
    }
    return Future.value(sonosResponse);
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() {
    getSonosGroupsCalls++;
    if (sonosGroupsError != null) return Future.error(sonosGroupsError!);
    return Future.value(sonosGroupsResponse);
  }

  @override
  Future<ServiceMessageResponse> playSonosGroup(
    String groupId, {
    required String uri,
    String metadata = '',
  }) {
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
    lastRadioGroupId = groupId;
    lastRadioName = name;
    if (sonosControlError != null) return Future.error(sonosControlError!);
    return Future.value(
      const ServiceMessageResponse(message: 'radio playback started'),
    );
  }

  @override
  Future<RadioStationsResponse> getSonosGroupRadioStations(String groupId) {
    getSonosGroupRadioStationsCalls++;
    lastStationsGroupId = groupId;
    if (sonosGroupStationsError != null) {
      return Future.error(sonosGroupStationsError!);
    }
    return Future.value(
      sonosGroupStationsResponses[groupId] ??
          const RadioStationsResponse(stations: []),
    );
  }

  @override
  Future<HueStatus> connectHue() {
    connectHueCalls++;
    if (connectHueError != null) return Future.error(connectHueError!);
    return Future.value(hueResponse);
  }

  @override
  Future<HueLightsResponse> getHueLights() {
    getHueLightsCalls++;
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
  Future<KasaStatus> connectKasa() {
    connectKasaCalls++;
    if (connectKasaError != null) return Future.error(connectKasaError!);
    return Future.value(kasaResponse);
  }

  @override
  Future<KasaPlugsResponse> getKasaPlugs() {
    getKasaPlugsCalls++;
    if (kasaPlugsError != null) return Future.error(kasaPlugsError!);
    return Future.value(kasaPlugsResponse);
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId) {
    turnKasaPlugOnCalls++;
    lastKasaPlugId = plugId;
    if (kasaControlError != null) return Future.error(kasaControlError!);
    return Future.value(
      KasaSwitchResponse(message: 'plug switched on', plugId: plugId),
    );
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) {
    turnKasaPlugOffCalls++;
    lastKasaPlugId = plugId;
    if (kasaControlError != null) return Future.error(kasaControlError!);
    return Future.value(
      KasaSwitchResponse(message: 'plug switched off', plugId: plugId),
    );
  }

  @override
  Future<ChromecastStatusResponse> discoverChromecast() {
    discoverChromecastCalls++;
    if (discoverChromecastError != null) {
      return Future.error(discoverChromecastError!);
    }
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
  Future<AudioVolumeResponse> getVolume() {
    getVolumeCalls++;
    if (getVolumeError != null) return Future.error(getVolumeError!);
    return Future.value(audioVolumeResponse);
  }

  @override
  Future<AudioVolumeResponse> setVolume(int volume) =>
      throw UnimplementedError();
}

void main() {
  group('ServicesController.load', () {
    test('loads every service status', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();

      expect(controller.sonosStatus?.status.connected, isTrue);
      expect(controller.hueStatus?.connected, isTrue);
      expect(controller.kasaStatus?.connected, isTrue);
      expect(controller.chromecastStatus?.status.connected, isTrue);
      expect(controller.audioStations, isNotNull);
      // The audio volume is seeded from the server's current volume.
      expect(controller.audioVolume, 42);
      // The Hue state and brightness are seeded from the lights.
      expect(controller.hueLightsOn, isTrue);
      expect(controller.hueBrightness, 70);
      expect(
        [
          api.sonosCalls,
          api.hueCalls,
          api.kasaCalls,
          api.chromecastCalls,
          api.audioCalls,
          api.getVolumeCalls,
          api.getHueLightsCalls,
        ],
        [1, 1, 1, 1, 1, 1, 1],
      );
      expect(controller.isLoading, isFalse);
    });

    test(
      'an unavailable volume read leaves the volume unknown with its error',
      () async {
        const failure = HttpException('API request failed (503)');
        final api = _FakeServicesApi()..getVolumeError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.audioVolume, isNull);
        expect(controller.audioError, same(failure));
        expect(controller.audioStations, isNotNull);
      },
    );

    test(
      'a failing service records its error without affecting the others',
      () async {
        const failure = HttpException('503');
        final api = _FakeServicesApi()..hueError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.hueStatus, isNull);
        expect(controller.hueError, same(failure));
        expect(controller.sonosError, isNull);
        expect(controller.kasaError, isNull);
        expect(controller.chromecastError, isNull);
        expect(controller.audioError, isNull);
        expect(controller.sonosStatus, isNotNull);
        expect(controller.kasaStatus, isNotNull);
      },
    );

    test('a retry after failure clears the error and reloads', () async {
      final api = _FakeServicesApi()
        ..kasaError = const HttpException('connection refused');
      final controller = ServicesController(api);

      await controller.load();
      expect(controller.kasaError, isNotNull);
      expect(controller.kasaStatus, isNull);

      api.kasaError = null;
      await controller.load();

      expect(controller.kasaError, isNull);
      expect(controller.kasaStatus?.connected, isTrue);
      expect(api.kasaCalls, 2);
    });

    test('a stale status is cleared when the status call fails', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();
      expect(controller.sonosStatus, isNotNull);

      const failure = HttpException('503');
      api.sonosError = failure;
      await controller.load();

      expect(controller.sonosStatus, isNull);
      expect(controller.sonosError, same(failure));
    });
  });

  group('ServicesController connect actions', () {
    test(
      'a successful connect replaces the status and clears the error',
      () async {
        final api = _FakeServicesApi()..hueError = const HttpException('503');
        final controller = ServicesController(api);

        await controller.load();
        expect(controller.hueError, isNotNull);
        expect(controller.hueStatus, isNull);

        await controller.connectHue();

        expect(api.connectHueCalls, 1);
        expect(controller.hueError, isNull);
        expect(controller.hueStatus?.connected, isTrue);
      },
    );

    test('a failing connect records the error and clears the status', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();
      expect(controller.kasaStatus, isNotNull);

      const failure = HttpException('no plugs answered');
      api.connectKasaError = failure;
      await controller.connectKasa();

      expect(api.connectKasaCalls, 1);
      expect(controller.kasaStatus, isNull);
      expect(controller.kasaError, same(failure));
    });

    test('the rediscover actions dispatch their endpoints', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.rediscoverSonos();
      await controller.rediscoverChromecast();

      expect(api.discoverSonosCalls, 1);
      expect(api.discoverChromecastCalls, 1);
      expect(controller.sonosError, isNull);
      expect(controller.chromecastError, isNull);
      expect(controller.sonosStatus?.status.connected, isTrue);
      expect(controller.chromecastStatus?.status.connected, isTrue);
    });

    test('a failing rediscover records the error without touching the other services', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();

      const failure = HttpException('mDNS timed out');
      api.discoverSonosError = failure;
      await controller.rediscoverSonos();

      expect(api.discoverSonosCalls, 1);
      expect(controller.sonosStatus, isNull);
      expect(controller.sonosError, same(failure));
      expect(controller.hueError, isNull);
      expect(controller.kasaError, isNull);
    });
  });

  group('ServicesController Sonos controls', () {
    test('load selects the first group and loads its stations', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();

      expect(api.getSonosGroupsCalls, 1);
      expect(controller.sonosGroups, hasLength(2));
      expect(controller.selectedSonosGroupId, 'group-1');
      expect(api.lastStationsGroupId, 'group-1');
      expect(
        controller.sonosGroupStations?.stations.single.title,
        'BBC Radio 4',
      );
      expect(controller.sonosControlError, isNull);
    });

    test(
      'selectSonosGroup switches the group and reloads its stations',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        await controller.selectSonosGroup('group-2');

        expect(controller.selectedSonosGroupId, 'group-2');
        expect(api.lastStationsGroupId, 'group-2');
        expect(api.getSonosGroupRadioStationsCalls, 2);
        expect(controller.sonosGroupStations?.stations, isEmpty);

        // Re-selecting the current group is a no-op.
        await controller.selectSonosGroup('group-2');
        expect(api.getSonosGroupRadioStationsCalls, 2);
      },
    );

    test(
      'the play, radio, and stop controls dispatch to the selected group',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        await controller.playSonosRadio('BBC Radio 4');
        expect(api.lastRadioGroupId, 'group-1');
        expect(api.lastRadioName, 'BBC Radio 4');

        const station = RadioStation(
          title: 'BBC Radio 4',
          uri: 'http://example.com/r4',
          metadata: 'meta-4',
        );
        await controller.playSonosStream(station);
        expect(api.lastPlayGroupId, 'group-1');
        expect(api.lastPlayUri, 'http://example.com/r4');
        expect(api.lastPlayMetadata, 'meta-4');

        await controller.stopSonosGroup();
        expect(api.lastStopGroupId, 'group-1');
        expect(controller.sonosControlError, isNull);
      },
    );

    test(
      'a failing control records the inline error; a later success clears it',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        const failure = HttpException(
          'API request failed (500): speaker unreachable',
        );
        api.sonosControlError = failure;
        await controller.stopSonosGroup();
        expect(controller.sonosControlError, same(failure));

        api.sonosControlError = null;
        await controller.playSonosRadio('BBC Radio 4');
        expect(controller.sonosControlError, isNull);
      },
    );

    test('the volume control settles on the acknowledged volume', () async {
      final api = _FakeServicesApi()..acknowledgedGroupVolume = 33;
      final controller = ServicesController(api);
      await controller.load();

      await controller.setSonosGroupVolume(80);

      expect(api.lastVolumeGroupId, 'group-1');
      expect(api.lastVolumeRequested, 80);
      expect(controller.sonosGroupVolume, 33);
      expect(controller.sonosControlError, isNull);
    });

    test('a failing volume call keeps the last acknowledged volume', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);
      await controller.load();

      await controller.setSonosGroupVolume(50);
      expect(controller.sonosGroupVolume, 42);

      const failure = HttpException('API request failed (500)');
      api.setSonosGroupVolumeError = failure;
      await controller.setSonosGroupVolume(90);

      expect(api.lastVolumeRequested, 90);
      expect(controller.sonosControlError, same(failure));
      expect(controller.sonosGroupVolume, 42);
    });

    test(
      'a failing groups load records the error and clears the selection',
      () async {
        const failure = HttpException('API request failed (503)');
        final api = _FakeServicesApi()..sonosGroupsError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.sonosControlError, same(failure));
        expect(controller.sonosGroups, isEmpty);
        expect(controller.selectedSonosGroupId, isNull);
        expect(controller.sonosGroupStations, isNull);
      },
    );

    test(
      'a failing stations load records the error but keeps the group',
      () async {
        const failure = HttpException('API request failed (500)');
        final api = _FakeServicesApi()..sonosGroupStationsError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.selectedSonosGroupId, 'group-1');
        expect(controller.sonosGroupStations, isNull);
        expect(controller.sonosControlError, same(failure));
      },
    );
  });

  group('ServicesController Hue controls', () {
    test('the light controls dispatch the on and off endpoints', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);
      await controller.load();

      await controller.turnHueLightsOn();
      await controller.turnHueLightsOff();

      expect(api.turnHueOnCalls, 1);
      expect(api.turnHueOffCalls, 1);
      expect(controller.hueControlError, isNull);
    });

    test(
      'an unavailable lights read leaves the state unknown with its error',
      () async {
        const failure = HttpException('API request failed (503)');
        final api = _FakeServicesApi()..getHueLightsError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.hueLightsOn, isNull);
        expect(controller.hueBrightness, isNull);
        expect(controller.hueError, same(failure));
        // The status itself still loads.
        expect(controller.hueStatus?.connected, isTrue);
      },
    );

    test('the on and off controls settle on the lights\' state', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);
      await controller.load();
      expect(controller.hueLightsOn, isTrue);

      await controller.turnHueLightsOff();
      expect(controller.hueLightsOn, isFalse);

      await controller.turnHueLightsOn();
      expect(controller.hueLightsOn, isTrue);
      expect(api.getHueLightsCalls, 3);
    });

    test(
      'the brightness control settles on the acknowledged brightness',
      () async {
        final api = _FakeServicesApi()..acknowledgedHueBrightness = 60;
        final controller = ServicesController(api);
        await controller.load();

        await controller.setHueBrightness(80);

        expect(api.setHueBrightnessCalls, 1);
        expect(api.lastBrightnessRequested, 80);
        expect(controller.hueBrightness, 60);
        expect(controller.hueControlError, isNull);
      },
    );

    test(
      'a failing brightness call keeps the last acknowledged brightness',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        await controller.setHueBrightness(50);
        expect(controller.hueBrightness, api.acknowledgedHueBrightness);

        const failure = HttpException('API request failed (500)');
        api.hueControlError = failure;
        await controller.setHueBrightness(90);

        expect(api.lastBrightnessRequested, 90);
        expect(controller.hueControlError, same(failure));
        expect(controller.hueBrightness, api.acknowledgedHueBrightness);
      },
    );

    test(
      'a failing light control records the error and a retry clears it',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        const failure = HttpException('API request failed (503)');
        api.hueControlError = failure;
        await controller.turnHueLightsOff();
        expect(controller.hueControlError, same(failure));

        api.hueControlError = null;
        await controller.turnHueLightsOn();
        expect(api.turnHueOnCalls, 1);
        expect(controller.hueControlError, isNull);
      },
    );
  });

  group('ServicesController Kasa controls', () {
    test('load fetches the discovered plugs', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);

      await controller.load();

      expect(api.getKasaPlugsCalls, 1);
      expect(controller.kasaPlugs, hasLength(1));
      expect(controller.kasaPlugs.single.alias, 'Desk lamp');
      expect(controller.kasaControlError, isNull);
    });

    test(
      'a failing plugs load records the inline error and clears the plugs',
      () async {
        const failure = HttpException('API request failed (503)');
        final api = _FakeServicesApi()..kasaPlugsError = failure;
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.kasaPlugs, isEmpty);
        expect(controller.kasaControlError, same(failure));
        // The status itself still loads.
        expect(controller.kasaStatus?.connected, isTrue);
        expect(controller.kasaError, isNull);
      },
    );

    test('the plug controls dispatch on and off for the right plug', () async {
      final api = _FakeServicesApi();
      final controller = ServicesController(api);
      await controller.load();

      await controller.turnKasaPlugOn('plug-1');
      expect(api.turnKasaPlugOnCalls, 1);
      expect(api.lastKasaPlugId, 'plug-1');
      expect(controller.kasaControlError, isNull);

      await controller.turnKasaPlugOff('plug-1');
      expect(api.turnKasaPlugOffCalls, 1);
      expect(api.lastKasaPlugId, 'plug-1');
      expect(controller.kasaControlError, isNull);
    });

    test(
      'a failing plug control records the error and a retry clears it',
      () async {
        final api = _FakeServicesApi();
        final controller = ServicesController(api);
        await controller.load();

        const failure = HttpException(
          'API request failed (500): plug unreachable',
        );
        api.kasaControlError = failure;
        await controller.turnKasaPlugOn('plug-1');
        expect(controller.kasaControlError, same(failure));

        api.kasaControlError = null;
        await controller.turnKasaPlugOff('plug-1');
        expect(api.turnKasaPlugOffCalls, 1);
        expect(controller.kasaControlError, isNull);
      },
    );
  });
}
