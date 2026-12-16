import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_light.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';

class DeviceOptionsController extends ChangeNotifier {
  DeviceOptionsController(this._devicesApi, this._boardApi);

  final DevicesApi _devicesApi;
  final BoardApi _boardApi;

  List<SonosGroup> _sonosGroups = [];
  List<HueLight> _hueLights = [];
  List<KasaPlug> _kasaPlugs = [];
  List<ChromecastDevice> _chromecastDevices = [];
  List<BoardPreset> _boardPresets = [];
  List<String> _boardViews = [];

  bool _isLoadingSonosGroups = false;
  bool _isLoadingHueLights = false;
  bool _isLoadingKasaPlugs = false;
  bool _isLoadingChromecastDevices = false;
  bool _isLoadingBoardPresets = false;
  bool _isLoadingBoardViews = false;

  bool _sonosGroupsLoaded = false;
  bool _hueLightsLoaded = false;
  bool _kasaPlugsLoaded = false;
  bool _chromecastDevicesLoaded = false;
  bool _boardPresetsLoaded = false;
  bool _boardViewsLoaded = false;

  final Map<String, List<RadioStation>> _radioStations = {};
  final Set<String> _loadingRadioGroups = {};
  final Map<String, String> _radioErrors = {};

  String? _sonosError;
  String? _hueError;
  String? _kasaError;
  String? _chromecastError;
  String? _boardPresetsError;
  String? _boardViewsError;

  List<RadioStation> radioStationsForGroup(String groupId) =>
      List.unmodifiable(_radioStations[groupId] ?? []);

  bool isLoadingRadioStations(String groupId) =>
      _loadingRadioGroups.contains(groupId);

  String? radioStationsError(String groupId) => _radioErrors[groupId];

  List<SonosGroup> get sonosGroups => List.unmodifiable(_sonosGroups);
  List<HueLight> get hueLights => List.unmodifiable(_hueLights);
  List<KasaPlug> get kasaPlugs => List.unmodifiable(_kasaPlugs);
  List<ChromecastDevice> get chromecastDevices =>
      List.unmodifiable(_chromecastDevices);
  List<BoardPreset> get boardPresets => List.unmodifiable(_boardPresets);

  /// Every board view name the server can render, from the board
  /// timeline's `availableViews`.
  List<String> get boardViews => List.unmodifiable(_boardViews);

  bool get isLoadingSonosGroups => _isLoadingSonosGroups;
  bool get isLoadingHueLights => _isLoadingHueLights;
  bool get isLoadingKasaPlugs => _isLoadingKasaPlugs;
  bool get isLoadingChromecastDevices => _isLoadingChromecastDevices;
  bool get isLoadingBoardPresets => _isLoadingBoardPresets;
  bool get isLoadingBoardViews => _isLoadingBoardViews;

  String? get sonosError => _sonosError;
  String? get hueError => _hueError;
  String? get kasaError => _kasaError;
  String? get chromecastError => _chromecastError;
  String? get boardPresetsError => _boardPresetsError;
  String? get boardViewsError => _boardViewsError;

  Future<void> loadSonosGroups({bool force = false}) async {
    if (_isLoadingSonosGroups) return;
    if (_sonosGroupsLoaded && !force) return;

    _isLoadingSonosGroups = true;
    _sonosError = null;
    notifyListeners();

    try {
      final response = await _devicesApi.getSonosGroups();

      _sonosGroups = response.groups;
      _sonosGroupsLoaded = true;
    } catch (error) {
      _sonosError = error.toString();
    } finally {
      _isLoadingSonosGroups = false;
      notifyListeners();
    }
  }

  Future<void> loadSonosRadioStations(
    String groupId, {
    bool force = false,
  }) async {
    if (_loadingRadioGroups.contains(groupId)) return;

    if (_radioStations.containsKey(groupId) && !force) return;

    _loadingRadioGroups.add(groupId);
    _radioErrors.remove(groupId);
    notifyListeners();

    try {
      final response = await _devicesApi.getSonosRadioStations(groupId);

      _radioStations[groupId] = response.playableStations;
    } catch (error) {
      _radioErrors[groupId] = error.toString();
    } finally {
      _loadingRadioGroups.remove(groupId);
      notifyListeners();
    }
  }

  Future<void> loadHueLights({bool force = false}) async {
    if (_isLoadingHueLights) return;
    if (_hueLightsLoaded && !force) return;

    _isLoadingHueLights = true;
    _hueError = null;
    notifyListeners();

    try {
      final response = await _devicesApi.getHueLights();

      _hueLights = response.lights;
      _hueLightsLoaded = true;
    } catch (error) {
      _hueError = error.toString();
    } finally {
      _isLoadingHueLights = false;
      notifyListeners();
    }
  }

  Future<void> loadKasaPlugs({bool force = false}) async {
    if (_isLoadingKasaPlugs) return;
    if (_kasaPlugsLoaded && !force) return;

    _isLoadingKasaPlugs = true;
    _kasaError = null;
    notifyListeners();

    try {
      final response = await _devicesApi.getKasaPlugs();

      _kasaPlugs = response.plugs;
      _kasaPlugsLoaded = true;
    } catch (error) {
      _kasaError = error.toString();
    } finally {
      _isLoadingKasaPlugs = false;
      notifyListeners();
    }
  }

  Future<void> loadChromecastDevices({bool force = false}) async {
    if (_isLoadingChromecastDevices) return;
    if (_chromecastDevicesLoaded && !force) return;

    _isLoadingChromecastDevices = true;
    _chromecastError = null;
    notifyListeners();

    try {
      final response = await _devicesApi.getChromecastDevices();

      _chromecastDevices = response.devices;
      _chromecastDevicesLoaded = true;
    } catch (error) {
      _chromecastError = error.toString();
    } finally {
      _isLoadingChromecastDevices = false;
      notifyListeners();
    }
  }

  Future<void> loadBoardPresets({bool force = false}) async {
    if (_isLoadingBoardPresets) return;
    if (_boardPresetsLoaded && !force) return;

    _isLoadingBoardPresets = true;
    _boardPresetsError = null;
    notifyListeners();

    try {
      final response = await _boardApi.listPresets();

      _boardPresets = response.presets;
      _boardPresetsLoaded = true;
    } catch (error) {
      _boardPresetsError = error.toString();
    } finally {
      _isLoadingBoardPresets = false;
      notifyListeners();
    }
  }

  /// Loads the view catalog through the board timeline endpoint. Kept
  /// separate from [loadBoardPresets] so a failure of either degrades
  /// the other independently.
  Future<void> loadBoardViews({bool force = false}) async {
    if (_isLoadingBoardViews) return;
    if (_boardViewsLoaded && !force) return;

    _isLoadingBoardViews = true;
    _boardViewsError = null;
    notifyListeners();

    try {
      final response = await _boardApi.getTimeline();

      _boardViews = response.availableViews;
      _boardViewsLoaded = true;
    } catch (error) {
      _boardViewsError = error.toString();
    } finally {
      _isLoadingBoardViews = false;
      notifyListeners();
    }
  }
}
