import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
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

/// Fake [ServicesApi] whose status loads can be made to fail
/// individually; the control methods are never exercised here.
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
    stations: [],
  );

  Object? sonosError;
  Object? hueError;
  Object? kasaError;
  Object? chromecastError;
  Object? audioError;

  int sonosCalls = 0;
  int hueCalls = 0;
  int kasaCalls = 0;
  int chromecastCalls = 0;
  int audioCalls = 0;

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
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> turnHueOn() => throw UnimplementedError();

  @override
  Future<ServiceMessageResponse> turnHueOff() => throw UnimplementedError();

  @override
  Future<HueBrightnessResponse> setHueBrightness(int brightness) =>
      throw UnimplementedError();

  @override
  Future<KasaPlugsResponse> getKasaPlugs() => throw UnimplementedError();

  @override
  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId) =>
      throw UnimplementedError();

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) =>
      throw UnimplementedError();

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
      expect(
        [
          api.sonosCalls,
          api.hueCalls,
          api.kasaCalls,
          api.chromecastCalls,
          api.audioCalls,
        ],
        [1, 1, 1, 1, 1],
      );
      expect(controller.isLoading, isFalse);
    });

    test(
      'a failing service records its error without affecting the others',
      () async {
        final api = _FakeServicesApi()..hueError = const HttpException('503');
        final controller = ServicesController(api);

        await controller.load();

        expect(controller.hueStatus, isNull);
        expect(controller.hueError, contains('503'));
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

      api.sonosError = const HttpException('503');
      await controller.load();

      expect(controller.sonosStatus, isNull);
      expect(controller.sonosError, contains('503'));
    });
  });
}
