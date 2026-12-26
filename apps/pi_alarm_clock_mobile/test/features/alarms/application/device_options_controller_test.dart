import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';

import '../../../helpers/stub_board_api.dart';

/// Fake [DevicesApi] whose Kasa/Chromecast loads can be made to fail or
/// return empty lists; the Sonos/Hue methods are never exercised here.
class _FakeDevicesApi implements DevicesApi {
  KasaPlugsResponse kasaResponse = const KasaPlugsResponse(plugs: []);

  ChromecastDevicesResponse chromecastResponse =
      const ChromecastDevicesResponse(devices: []);

  Object? kasaError;
  Object? chromecastError;

  int kasaCalls = 0;
  int chromecastCalls = 0;

  @override
  Future<KasaPlugsResponse> getKasaPlugs() {
    kasaCalls++;
    if (kasaError != null) {
      return Future.error(kasaError!);
    }
    return Future.value(kasaResponse);
  }

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() {
    chromecastCalls++;
    if (chromecastError != null) {
      return Future.error(chromecastError!);
    }
    return Future.value(chromecastResponse);
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() => throw UnimplementedError();

  @override
  Future<HueLightsResponse> getHueLights() => throw UnimplementedError();

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();
}

/// Fake board API exercising only the preset-list and timeline
/// endpoints, so those loads can be made to fail or return empty lists
/// while any other board call fails loudly.
class _FakeBoardApi extends StubBoardApi {
  BoardPresetListResponse presetResponse = const BoardPresetListResponse(
    presets: [],
  );

  Object? listPresetsError;

  int listPresetsCalls = 0;

  BoardTimelineResponse timelineResponse = _timelineResponse();

  Object? getTimelineError;

  int getTimelineCalls = 0;

  @override
  Future<BoardPresetListResponse> listPresets() {
    listPresetsCalls++;
    if (listPresetsError != null) {
      return Future.error(listPresetsError!);
    }
    return Future.value(presetResponse);
  }

  @override
  Future<BoardTimelineResponse> getTimeline() {
    getTimelineCalls++;
    if (getTimelineError != null) {
      return Future.error(getTimelineError!);
    }
    return Future.value(timelineResponse);
  }
}

/// A timeline response carrying [availableViews], for view-catalog
/// reads.
BoardTimelineResponse _timelineResponse({
  List<String> availableViews = const ['weather', 'bus.map'],
}) {
  return BoardTimelineResponse(
    views: const {},
    presets: const [],
    order: availableViews,
    intro: const [],
    availableViews: availableViews,
  );
}

void main() {
  group('DeviceOptionsController.loadKasaPlugs', () {
    test('loads discovered plugs', () async {
      final api = _FakeDevicesApi()
        ..kasaResponse = KasaPlugsResponse(
          plugs: const [
            KasaPlug(
              id: 'plug-1',
              alias: 'Lamp',
              model: 'HS110',
              ip: '192.168.1.50',
              isOn: true,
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
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadKasaPlugs();

      expect(controller.kasaPlugs.map((plug) => plug.id), ['plug-1', 'plug-2']);
      expect(controller.kasaError, isNull);
      expect(controller.isLoadingKasaPlugs, isFalse);
    });

    test('an empty discovery clears the options without an error', () async {
      final api = _FakeDevicesApi();
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadKasaPlugs();

      expect(controller.kasaPlugs, isEmpty);
      expect(controller.kasaError, isNull);
    });

    test('a failed load keeps options empty and records the error', () async {
      final api = _FakeDevicesApi()..kasaError = const HttpException('503');
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadKasaPlugs();

      expect(controller.kasaPlugs, isEmpty);
      expect(controller.kasaError, contains('503'));
      expect(controller.isLoadingKasaPlugs, isFalse);
    });

    test('a retry after failure reloads the plugs', () async {
      final api = _FakeDevicesApi()..kasaError = const HttpException('503');
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadKasaPlugs();
      expect(controller.kasaError, isNotNull);

      api
        ..kasaError = null
        ..kasaResponse = const KasaPlugsResponse(
          plugs: [
            KasaPlug(
              id: 'plug-1',
              alias: 'Lamp',
              model: 'HS110',
              ip: '192.168.1.50',
              isOn: false,
            ),
          ],
        );

      await controller.loadKasaPlugs();

      expect(api.kasaCalls, 2);
      expect(controller.kasaError, isNull);
      expect(controller.kasaPlugs.single.id, 'plug-1');
    });

    test('a successful load is not repeated without force', () async {
      final api = _FakeDevicesApi();
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadKasaPlugs();
      await controller.loadKasaPlugs();

      expect(api.kasaCalls, 1);

      await controller.loadKasaPlugs(force: true);

      expect(api.kasaCalls, 2);
    });
  });

  group('DeviceOptionsController.loadChromecastDevices', () {
    test('loads discovered devices', () async {
      final api = _FakeDevicesApi()
        ..chromecastResponse = ChromecastDevicesResponse(
          devices: const [
            ChromecastDevice(
              id: 'cast-1',
              name: 'Living room',
              ip: '192.168.1.60',
              port: 8009,
            ),
          ],
        );
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadChromecastDevices();

      expect(controller.chromecastDevices.single.id, 'cast-1');
      expect(controller.chromecastDevices.single.name, 'Living room');
      expect(controller.chromecastError, isNull);
      expect(controller.isLoadingChromecastDevices, isFalse);
    });

    test('an empty discovery clears the options without an error', () async {
      final api = _FakeDevicesApi();
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadChromecastDevices();

      expect(controller.chromecastDevices, isEmpty);
      expect(controller.chromecastError, isNull);
    });

    test('a failed load keeps options empty and records the error', () async {
      final api = _FakeDevicesApi()
        ..chromecastError = const HttpException('503');
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadChromecastDevices();

      expect(controller.chromecastDevices, isEmpty);
      expect(controller.chromecastError, contains('503'));
      expect(controller.isLoadingChromecastDevices, isFalse);
    });

    test('a successful load is not repeated without force', () async {
      final api = _FakeDevicesApi();
      final controller = DeviceOptionsController(api, _FakeBoardApi());

      await controller.loadChromecastDevices();
      await controller.loadChromecastDevices();

      expect(api.chromecastCalls, 1);

      await controller.loadChromecastDevices(force: true);

      expect(api.chromecastCalls, 2);
    });
  });

  test('a failing Kasa load does not block the Chromecast load', () async {
    final api = _FakeDevicesApi()
      ..kasaError = const HttpException('503')
      ..chromecastResponse = ChromecastDevicesResponse(
        devices: const [
          ChromecastDevice(
            id: 'cast-1',
            name: 'Living room',
            ip: '192.168.1.60',
            port: 8009,
          ),
        ],
      );
    final controller = DeviceOptionsController(api, _FakeBoardApi());

    await controller.loadKasaPlugs();
    await controller.loadChromecastDevices();

    expect(controller.kasaError, isNotNull);
    expect(controller.chromecastDevices.single.id, 'cast-1');
    expect(controller.chromecastError, isNull);
  });

  group('DeviceOptionsController.loadBoardPresets', () {
    test('loads the preset list', () async {
      final api = _FakeBoardApi()
        ..presetResponse = const BoardPresetListResponse(
          presets: [
            BoardPreset(
              name: 'interleaved',
              order: ['weather', 'bus.map'],
              builtIn: true,
            ),
            BoardPreset(name: 'commute', order: ['bus.map'], builtIn: false),
          ],
        );
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardPresets();

      expect(controller.boardPresets.map((preset) => preset.name), [
        'interleaved',
        'commute',
      ]);
      expect(controller.boardPresetsError, isNull);
      expect(controller.isLoadingBoardPresets, isFalse);
    });

    test('a failed load reports the error without throwing', () async {
      final api = _FakeBoardApi()
        ..listPresetsError = const HttpException('503');
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardPresets();

      expect(controller.boardPresets, isEmpty);
      expect(controller.boardPresetsError, contains('503'));
      expect(controller.isLoadingBoardPresets, isFalse);
    });

    test('an empty preset list is surfaced as empty, not an error', () async {
      final controller = DeviceOptionsController(
        _FakeDevicesApi(),
        _FakeBoardApi(),
      );

      await controller.loadBoardPresets();

      expect(controller.boardPresets, isEmpty);
      expect(controller.boardPresetsError, isNull);
      expect(controller.isLoadingBoardPresets, isFalse);
    });

    test('a successful load is not repeated without force', () async {
      final api = _FakeBoardApi();
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardPresets();
      await controller.loadBoardPresets();

      expect(api.listPresetsCalls, 1);

      await controller.loadBoardPresets(force: true);

      expect(api.listPresetsCalls, 2);
    });

    test('a retry after failure reloads the presets', () async {
      final api = _FakeBoardApi()
        ..listPresetsError = const HttpException('503');
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardPresets();
      expect(controller.boardPresetsError, isNotNull);

      api.listPresetsError = null;

      await controller.loadBoardPresets();

      expect(api.listPresetsCalls, 2);
      expect(controller.boardPresetsError, isNull);
      expect(controller.boardPresets, isEmpty);
    });
  });

  group('DeviceOptionsController.loadBoardViews', () {
    test('loads the view catalog from the timeline response', () async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timelineResponse(
          availableViews: const ['weather', 'bus.map', 'calendar'],
        );
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardViews();

      expect(api.getTimelineCalls, 1);
      expect(controller.boardViews, ['weather', 'bus.map', 'calendar']);
      expect(controller.boardViewsError, isNull);
      expect(controller.isLoadingBoardViews, isFalse);
    });

    test('a failed load reports the error without throwing', () async {
      final api = _FakeBoardApi()
        ..getTimelineError = const HttpException('503');
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardViews();

      expect(controller.boardViews, isEmpty);
      expect(controller.boardViewsError, contains('503'));
      expect(controller.isLoadingBoardViews, isFalse);
    });

    test('a failed view load leaves the presets read unaffected', () async {
      final api = _FakeBoardApi()
        ..presetResponse = const BoardPresetListResponse(
          presets: [
            BoardPreset(name: 'commute', order: ['bus.map'], builtIn: false),
          ],
        )
        ..getTimelineError = const HttpException('503');
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardPresets();
      await controller.loadBoardViews();

      expect(controller.boardPresets.map((preset) => preset.name), ['commute']);
      expect(controller.boardPresetsError, isNull);
      expect(controller.boardViewsError, isNotNull);
    });

    test('an empty view catalog is surfaced as empty, not an error', () async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timelineResponse(availableViews: const []);
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardViews();

      expect(controller.boardViews, isEmpty);
      expect(controller.boardViewsError, isNull);
      expect(controller.isLoadingBoardViews, isFalse);
    });

    test('a successful load is not repeated without force', () async {
      final api = _FakeBoardApi();
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardViews();
      await controller.loadBoardViews();

      expect(api.getTimelineCalls, 1);

      await controller.loadBoardViews(force: true);

      expect(api.getTimelineCalls, 2);
    });

    test('a retry after failure reloads the view catalog', () async {
      final api = _FakeBoardApi()
        ..getTimelineError = const HttpException('503');
      final controller = DeviceOptionsController(_FakeDevicesApi(), api);

      await controller.loadBoardViews();
      expect(controller.boardViewsError, isNotNull);

      api.getTimelineError = null;

      await controller.loadBoardViews();

      expect(api.getTimelineCalls, 2);
      expect(controller.boardViewsError, isNull);
      expect(controller.boardViews, ['weather', 'bus.map']);
    });
  });
}
