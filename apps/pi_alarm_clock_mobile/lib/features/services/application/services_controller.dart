import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';

/// Holds each service's latest status and last error. Each service
/// loads independently so one failing endpoint cannot blank the
/// others.
class ServicesController extends ChangeNotifier {
  ServicesController(this._servicesApi);

  final ServicesApi _servicesApi;

  SonosResponse? _sonosStatus;
  HueStatus? _hueStatus;
  KasaStatus? _kasaStatus;
  List<KasaPlug> _kasaPlugs = const [];
  ChromecastStatusResponse? _chromecastStatus;
  RadioStationsResponse? _audioStations;

  /// The last brightness acknowledged or reported for the Hue
  /// lights; null while unknown.
  int? _hueBrightness;

  /// Whether the Hue lights are currently on, loaded from the
  /// lights' own state; null while unknown.
  bool? _hueLightsOn;

  List<SonosGroup> _sonosGroups = const [];
  String? _selectedSonosGroupId;
  RadioStationsResponse? _sonosGroupStations;
  int? _sonosGroupVolume;
  bool _isLoadingSonosStations = false;

  /// The last error from each service's status load, stored as the
  /// caught object so the screen can map it to a friendly sentence.
  Object? _sonosError;
  Object? _hueError;
  Object? _kasaError;
  Object? _chromecastError;
  Object? _audioError;

  /// The last error from a Sonos control action (groups, stations,
  /// play, stop, volume), shown against the Sonos section.
  Object? _sonosControlError;

  /// The last error from a Hue control action (lights on/off,
  /// brightness), shown against the Hue section.
  Object? _hueControlError;

  /// The last error from a Kasa control action (plug on/off) or a
  /// failed plug load, shown against the Kasa section.
  Object? _kasaControlError;

  /// The last error from a Chromecast control action (board
  /// display, stop), shown against the Chromecast section.
  Object? _chromecastControlError;

  /// The last error from an audio control action (station
  /// playback, stop, volume), shown against the audio section.
  Object? _audioControlError;

  /// The last volume the server acknowledged for the server audio
  /// service. Null while unknown.
  int? _audioVolume;

  /// The station the server acknowledged playing on the audio
  /// service; null when nothing is playing or unknown.
  String? _nowPlayingStation;

  bool _isLoading = false;

  /// Whether a composed stop-all is in flight.
  bool _isStoppingAll = false;

  /// One entry per service whose stop call failed during the last
  /// composed stop-all: the service's label and the caught error.
  /// Empty when every stop succeeded.
  List<({String label, Object error})> _stopAllErrors = const [];

  SonosResponse? get sonosStatus => _sonosStatus;
  HueStatus? get hueStatus => _hueStatus;
  KasaStatus? get kasaStatus => _kasaStatus;

  /// The discovered plugs available for manual control.
  List<KasaPlug> get kasaPlugs => _kasaPlugs;
  ChromecastStatusResponse? get chromecastStatus => _chromecastStatus;
  RadioStationsResponse? get audioStations => _audioStations;

  /// The Sonos groups available for manual control.
  List<SonosGroup> get sonosGroups => _sonosGroups;

  /// The group the manual controls act on, auto-selected on load.
  String? get selectedSonosGroupId => _selectedSonosGroupId;

  /// The selected group's radio stations, for radio playback.
  RadioStationsResponse? get sonosGroupStations => _sonosGroupStations;

  /// The last volume the server acknowledged for the selected group.
  int? get sonosGroupVolume => _sonosGroupVolume;

  /// The last brightness acknowledged or reported for the Hue
  /// lights; null while unknown.
  int? get hueBrightness => _hueBrightness;

  /// Whether the Hue lights are currently on, loaded from the
  /// lights' own state; null while unknown.
  bool? get hueLightsOn => _hueLightsOn;

  bool get isLoadingSonosStations => _isLoadingSonosStations;

  /// The last error from each service's status load, if any.
  Object? get sonosError => _sonosError;
  Object? get hueError => _hueError;
  Object? get kasaError => _kasaError;
  Object? get chromecastError => _chromecastError;
  Object? get audioError => _audioError;

  /// The last error from a Sonos control action, if any.
  Object? get sonosControlError => _sonosControlError;

  /// The last error from a Hue control action, if any.
  Object? get hueControlError => _hueControlError;

  /// The last error from a Kasa control action, if any.
  Object? get kasaControlError => _kasaControlError;

  /// The last error from a Chromecast control action, if any.
  Object? get chromecastControlError => _chromecastControlError;

  /// The last error from an audio control action, if any.
  Object? get audioControlError => _audioControlError;

  /// The last volume the server acknowledged for the server audio
  /// service.
  int? get audioVolume => _audioVolume;

  /// The station the server acknowledged playing on the audio
  /// service; null when nothing is playing or unknown.
  String? get nowPlayingStation => _nowPlayingStation;

  bool get isLoading => _isLoading;

  /// Whether a composed stop-all is in flight.
  bool get isStoppingAll => _isStoppingAll;

  /// One entry per service whose stop call failed during the last
  /// composed stop-all: the service's label and the caught error.
  /// Empty when every stop succeeded.
  List<({String label, Object error})> get stopAllErrors =>
      List.unmodifiable(_stopAllErrors);

  /// Clears the Sonos section's last load and control errors,
  /// dismissing its inline error lines.
  void dismissSonosError() {
    _sonosError = null;
    _sonosControlError = null;
    notifyListeners();
  }

  /// Clears the Hue section's last load and control errors,
  /// dismissing its inline error lines.
  void dismissHueError() {
    _hueError = null;
    _hueControlError = null;
    notifyListeners();
  }

  /// Clears the Kasa section's last load and control errors,
  /// dismissing its inline error lines.
  void dismissKasaError() {
    _kasaError = null;
    _kasaControlError = null;
    notifyListeners();
  }

  /// Clears the Chromecast section's last load and control errors,
  /// dismissing its inline error lines.
  void dismissChromecastError() {
    _chromecastError = null;
    _chromecastControlError = null;
    notifyListeners();
  }

  /// Clears the audio section's last load and control errors,
  /// dismissing its inline error lines.
  void dismissAudioError() {
    _audioError = null;
    _audioControlError = null;
    notifyListeners();
  }

  /// Clears the stop-all failure at [index], dismissing its inline
  /// error line.
  void dismissStopAllError(int index) {
    if (index < 0 || index >= _stopAllErrors.length) return;

    _stopAllErrors = [..._stopAllErrors]..removeAt(index);
    notifyListeners();
  }

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;

    _sonosError = null;
    _hueError = null;
    _kasaError = null;
    _chromecastError = null;
    _audioError = null;
    _sonosControlError = null;
    _hueControlError = null;
    _kasaControlError = null;
    _chromecastControlError = null;
    _audioControlError = null;
    _stopAllErrors = const [];

    notifyListeners();

    await Future.wait([
      _loadSonos(),
      _loadHue(),
      _loadKasa(),
      _loadChromecast(),
      _loadAudioStations(),
      _loadAudioVolume(),
      _loadSonosGroups(),
    ]);

    _isLoading = false;

    notifyListeners();
  }

  /// Stop every service through the same stop calls the alarm stop
  /// control makes: the server audio service, the selected Sonos
  /// group, Hue lights, the Kasa plugs that are on, and the
  /// Chromecast board. Always available, independent of any alarm's
  /// fire window. The calls run concurrently and each failure is
  /// collected into [stopAllErrors] without aborting the others.
  Future<void> stopAll() async {
    if (_isStoppingAll) return;

    _isStoppingAll = true;
    _stopAllErrors = const [];
    notifyListeners();

    final errors = <({String label, Object error})>[];
    var plugsSwitchedOff = false;

    final stops = <Future<void>>[
      // Audio stop is the backstop for playback that isn't on a
      // Sonos group.
      _stopAllCall('Audio', _servicesApi.stopAudio, errors),
      _stopAllCall('Hue lights', _servicesApi.turnHueOff, errors),
      _stopAllCall(
        'Chromecast',
        () => _servicesApi.stopChromecast(deviceId: _chromecastDeviceId),
        errors,
      ),
    ];

    final groupId = _selectedSonosGroupId;
    if (groupId != null) {
      stops.add(
        _stopAllCall(
          'Sonos',
          () => _servicesApi.stopSonosGroup(groupId),
          errors,
        ),
      );
    }

    for (final plug in _kasaPlugs.where((plug) => plug.isOn)) {
      plugsSwitchedOff = true;
      stops.add(
        _stopAllCall(
          'Kasa plug ${plug.id}',
          () => _servicesApi.turnKasaPlugOff(plug.id),
          errors,
        ),
      );
    }

    await Future.wait(stops);

    if (plugsSwitchedOff) {
      // Refresh so the plug switches settle on the server's
      // acknowledged state — the switch response carries no state.
      await _loadKasaPlugs();
    }

    _stopAllErrors = errors;
    _isStoppingAll = false;
    notifyListeners();
  }

  /// Runs one stop call of the composed stop-all, appending a
  /// label-and-error entry to [errors] when it fails.
  Future<void> _stopAllCall(
    String label,
    Future<Object?> Function() stop,
    List<({String label, Object error})> errors,
  ) async {
    try {
      await stop();
    } catch (error) {
      errors.add((label: label, error: error));
    }
  }

  /// Rediscover Sonos speakers and adopt the discovered status.
  Future<void> rediscoverSonos() async {
    try {
      _sonosStatus = await _servicesApi.discoverSonos();
      _sonosError = null;
    } catch (error) {
      _sonosStatus = null;
      _sonosError = error;
    }

    notifyListeners();
  }

  /// Switch the controlled Sonos group and load its radio stations.
  Future<void> selectSonosGroup(String groupId) async {
    if (groupId == _selectedSonosGroupId) return;

    _selectedSonosGroupId = groupId;
    _sonosGroupVolume = null;
    _sonosGroupStations = null;
    _sonosControlError = null;

    notifyListeners();

    await _loadSonosGroupStations();
  }

  /// Play [stationName] on the selected group through Sonos's radio
  /// catalogue, the same path a radio alarm takes.
  Future<void> playSonosRadio(String stationName) {
    return _runSonosControl((groupId) {
      return _servicesApi.playSonosGroupRadio(groupId, stationName);
    });
  }

  /// Play [station]'s stream URI directly on the selected group.
  Future<void> playSonosStream(RadioStation station) {
    return _runSonosControl((groupId) {
      return _servicesApi.playSonosGroup(
        groupId,
        uri: station.uri,
        metadata: station.metadata,
      );
    });
  }

  /// Stop playback on the selected group.
  Future<void> stopSonosGroup() {
    return _runSonosControl((groupId) => _servicesApi.stopSonosGroup(groupId));
  }

  /// Set the selected group's volume and settle on the volume the
  /// server acknowledged, not the requested value — the speakers are
  /// shared with other household users. Returns true when the server
  /// acknowledged the edit.
  Future<bool> setSonosGroupVolume(int volume) async {
    final groupId = _selectedSonosGroupId;
    if (groupId == null) return false;

    var acknowledged = true;

    try {
      final response = await _servicesApi.setSonosGroupVolume(groupId, volume);
      _sonosGroupVolume = response.volume;
      _sonosControlError = null;
    } catch (error) {
      _sonosControlError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }

  Future<void> _runSonosControl(
    Future<ServiceMessageResponse> Function(String groupId) action,
  ) async {
    final groupId = _selectedSonosGroupId;
    if (groupId == null) return;

    try {
      await action(groupId);
      _sonosControlError = null;
    } catch (error) {
      _sonosControlError = error;
    }

    notifyListeners();
  }

  /// Switch the Hue lights on.
  Future<void> turnHueLightsOn() {
    return _runHueControl(_servicesApi.turnHueOn);
  }

  /// Switch the Hue lights off.
  Future<void> turnHueLightsOff() {
    return _runHueControl(_servicesApi.turnHueOff);
  }

  /// Set the lights' brightness and settle on the brightness the
  /// server acknowledged, not the requested value — the lights are
  /// shared with other household users. Returns true when the server
  /// acknowledged the edit.
  Future<bool> setHueBrightness(int brightness) async {
    var acknowledged = true;

    try {
      final response = await _servicesApi.setHueBrightness(brightness);
      _hueBrightness = response.brightness;
      _hueControlError = null;
    } catch (error) {
      _hueControlError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }

  Future<void> _runHueControl(
    Future<ServiceMessageResponse> Function() action,
  ) async {
    try {
      await action();
      _hueControlError = null;
    } catch (error) {
      _hueControlError = error;
      notifyListeners();
      return;
    }

    // The on/off response carries no state, so settle on the
    // lights' own state.
    await _loadHueLights();
    notifyListeners();
  }

  /// Run the Hue bridge's connect handshake and adopt the result.
  Future<void> connectHue() async {
    try {
      _hueStatus = await _servicesApi.connectHue();
      _hueError = null;
    } catch (error) {
      _hueStatus = null;
      _hueError = error;
    }

    notifyListeners();
  }

  /// Rediscover Kasa plugs and adopt the discovered status.
  Future<void> connectKasa() async {
    try {
      _kasaStatus = await _servicesApi.connectKasa();
      _kasaError = null;
    } catch (error) {
      _kasaStatus = null;
      _kasaError = error;
    }

    notifyListeners();
  }

  /// Display the board on the Chromecast, targeting the server's
  /// selected device when one is known.
  Future<void> displayChromecastBoard() {
    return _runChromecastControl(
      () => _servicesApi.displayChromecast(deviceId: _chromecastDeviceId),
    );
  }

  /// Stop the board on the Chromecast, targeting the server's
  /// selected device when one is known.
  Future<void> stopChromecastBoard() {
    return _runChromecastControl(
      () => _servicesApi.stopChromecast(deviceId: _chromecastDeviceId),
    );
  }

  /// The server's selected Chromecast device, or empty so the
  /// server falls back to its own selection.
  String get _chromecastDeviceId =>
      _chromecastStatus?.status.selectedDeviceId ?? '';

  Future<void> _runChromecastControl(Future<Object?> Function() action) async {
    try {
      await action();
      _chromecastControlError = null;
    } catch (error) {
      _chromecastControlError = error;
    }

    notifyListeners();
  }

  /// Play [stationName] on the server audio service through the
  /// radio catalogue, the same path a radio alarm takes. A
  /// successful play shows [stationName] as the station now
  /// playing.
  Future<void> playAudioRadio(String stationName) {
    return _runAudioControl(
      () => _servicesApi.playAudioRadio(stationName),
      onSuccess: () => _nowPlayingStation = stationName,
    );
  }

  /// Stop playback on the server audio service. A successful stop
  /// clears the now-playing indication.
  Future<void> stopAudio() {
    return _runAudioControl(
      _servicesApi.stopAudio,
      onSuccess: () => _nowPlayingStation = null,
    );
  }

  /// Set the audio volume and settle on the volume the server
  /// acknowledged, not the requested value — the audio is shared
  /// with other household users. Returns true when the server
  /// acknowledged the edit.
  Future<bool> setAudioVolume(int volume) async {
    var acknowledged = true;

    try {
      final response = await _servicesApi.setVolume(volume);
      _audioVolume = response.volume;
      _audioControlError = null;
    } catch (error) {
      _audioControlError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }

  Future<void> _runAudioControl(
    Future<Object?> Function() action, {
    void Function()? onSuccess,
  }) async {
    try {
      await action();
      _audioControlError = null;
      onSuccess?.call();
    } catch (error) {
      _audioControlError = error;
    }

    notifyListeners();
  }

  /// Rediscover Chromecast devices and adopt the discovered status.
  Future<void> rediscoverChromecast() async {
    try {
      _chromecastStatus = await _servicesApi.discoverChromecast();
      _chromecastError = null;
    } catch (error) {
      _chromecastStatus = null;
      _chromecastError = error;
    }

    notifyListeners();
  }

  Future<void> _loadSonos() async {
    try {
      _sonosStatus = await _servicesApi.getSonos();
    } catch (error) {
      _sonosStatus = null;
      _sonosError = error;
    }
  }

  Future<void> _loadHue() async {
    try {
      _hueStatus = await _servicesApi.getHue();
    } catch (error) {
      _hueStatus = null;
      _hueError = error;
    }

    await _loadHueLights();
  }

  /// Seeds the lights' on/off state and brightness from the lights
  /// themselves. When the read fails, both stay unknown: the
  /// controls show no state and the brightness slider presents its
  /// minimum. The status load is untouched.
  Future<void> _loadHueLights() async {
    try {
      final lights = (await _servicesApi.getHueLights()).lights;
      _hueLightsOn = lights.isEmpty ? null : lights.any((l) => l.isOn);

      // The lights may report different brightnesses; the control
      // sets them all to one value, so seed their average.
      final levels = lights
          .map((light) => light.brightness)
          .whereType<double>()
          .toList();
      _hueBrightness = levels.isEmpty
          ? null
          : (levels.reduce((a, b) => a + b) / levels.length).round();
    } catch (error) {
      _hueLightsOn = null;
      _hueBrightness = null;
      _hueError = error;
    }
  }

  Future<void> _loadKasa() async {
    try {
      _kasaStatus = await _servicesApi.getKasa();
    } catch (error) {
      _kasaStatus = null;
      _kasaError = error;
    }

    await _loadKasaPlugs();
  }

  Future<void> _loadKasaPlugs() async {
    try {
      _kasaPlugs = (await _servicesApi.getKasaPlugs()).plugs;
    } catch (error) {
      _kasaPlugs = const [];
      _kasaControlError = error;
    }
  }

  /// Switch the plug with [plugId] on, then refresh the plug list
  /// so the switch settles on the server's acknowledged state — the
  /// switch response carries no state of its own.
  Future<void> turnKasaPlugOn(String plugId) {
    return _runKasaControl(plugId, _servicesApi.turnKasaPlugOn);
  }

  /// Switch the plug with [plugId] off, then refresh the plug list
  /// so the switch settles on the server's acknowledged state.
  Future<void> turnKasaPlugOff(String plugId) {
    return _runKasaControl(plugId, _servicesApi.turnKasaPlugOff);
  }

  Future<void> _runKasaControl(
    String plugId,
    Future<KasaSwitchResponse> Function(String plugId) action,
  ) async {
    try {
      await action(plugId);
      _kasaControlError = null;
      await _loadKasaPlugs();
    } catch (error) {
      _kasaControlError = error;
    }

    notifyListeners();
  }

  Future<void> _loadChromecast() async {
    try {
      _chromecastStatus = await _servicesApi.getChromecast();
    } catch (error) {
      _chromecastStatus = null;
      _chromecastError = error;
    }
  }

  Future<void> _loadAudioStations() async {
    try {
      _audioStations = await _servicesApi.getAudioRadioStations();
    } catch (error) {
      _audioStations = null;
      _audioError = error;
    }
  }

  /// Seed the audio volume from the server's current volume. When
  /// the read fails (no speaker connected), the volume stays unknown
  /// and the slider presents its minimum. The now-playing state is
  /// untouched: the server has no playback read, so only the
  /// acknowledged play and stop calls move it.
  Future<void> _loadAudioVolume() async {
    try {
      _audioVolume = (await _servicesApi.getVolume()).volume;
    } catch (error) {
      _audioVolume = null;
      _audioError = error;
    }
  }

  Future<void> _loadSonosGroups() async {
    try {
      _sonosGroups = (await _servicesApi.getSonosGroups()).groups;
    } catch (error) {
      _sonosGroups = const [];
      _selectedSonosGroupId = null;
      _sonosGroupStations = null;
      _sonosGroupVolume = null;
      _sonosControlError = error;
      return;
    }

    // Keep the selection while the group still exists; otherwise
    // fall back to the first group so the controls stay usable.
    final selectionStillValid = _sonosGroups.any(
      (group) => group.id == _selectedSonosGroupId,
    );
    if (!selectionStillValid) {
      _selectedSonosGroupId = _sonosGroups.isEmpty
          ? null
          : _sonosGroups.first.id;
      _sonosGroupVolume = null;
    }

    if (_selectedSonosGroupId == null) {
      _sonosGroupStations = null;
      return;
    }

    await _loadSonosGroupStations();
  }

  Future<void> _loadSonosGroupStations() async {
    final groupId = _selectedSonosGroupId;
    if (groupId == null) return;

    _isLoadingSonosStations = true;
    notifyListeners();

    try {
      _sonosGroupStations = await _servicesApi.getSonosGroupRadioStations(
        groupId,
      );
    } catch (error) {
      _sonosGroupStations = null;
      _sonosControlError = error;
    }

    _isLoadingSonosStations = false;
    notifyListeners();
  }
}
