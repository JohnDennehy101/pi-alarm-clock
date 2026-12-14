import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';

/// Holds each service's latest status and last error. Each service
/// loads independently so one failing endpoint cannot blank the
/// others.
class ServicesController extends ChangeNotifier {
  ServicesController(this._servicesApi);

  final ServicesApi _servicesApi;

  SonosResponse? _sonosStatus;
  HueStatus? _hueStatus;
  KasaStatus? _kasaStatus;
  ChromecastStatusResponse? _chromecastStatus;
  RadioStationsResponse? _audioStations;

  String? _sonosError;
  String? _hueError;
  String? _kasaError;
  String? _chromecastError;
  String? _audioError;

  bool _isLoading = false;

  SonosResponse? get sonosStatus => _sonosStatus;
  HueStatus? get hueStatus => _hueStatus;
  KasaStatus? get kasaStatus => _kasaStatus;
  ChromecastStatusResponse? get chromecastStatus => _chromecastStatus;
  RadioStationsResponse? get audioStations => _audioStations;

  String? get sonosError => _sonosError;
  String? get hueError => _hueError;
  String? get kasaError => _kasaError;
  String? get chromecastError => _chromecastError;
  String? get audioError => _audioError;

  bool get isLoading => _isLoading;

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;

    _sonosError = null;
    _hueError = null;
    _kasaError = null;
    _chromecastError = null;
    _audioError = null;

    notifyListeners();

    await Future.wait([
      _loadSonos(),
      _loadHue(),
      _loadKasa(),
      _loadChromecast(),
      _loadAudioStations(),
    ]);

    _isLoading = false;

    notifyListeners();
  }

  /// Rediscover Sonos speakers and adopt the discovered status.
  Future<void> rediscoverSonos() async {
    try {
      _sonosStatus = await _servicesApi.discoverSonos();
      _sonosError = null;
    } catch (error) {
      _sonosStatus = null;
      _sonosError = error.toString();
    }

    notifyListeners();
  }

  /// Run the Hue bridge's connect handshake and adopt the result.
  Future<void> connectHue() async {
    try {
      _hueStatus = await _servicesApi.connectHue();
      _hueError = null;
    } catch (error) {
      _hueStatus = null;
      _hueError = error.toString();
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
      _kasaError = error.toString();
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
      _chromecastError = error.toString();
    }

    notifyListeners();
  }

  Future<void> _loadSonos() async {
    try {
      _sonosStatus = await _servicesApi.getSonos();
    } catch (error) {
      _sonosStatus = null;
      _sonosError = error.toString();
    }
  }

  Future<void> _loadHue() async {
    try {
      _hueStatus = await _servicesApi.getHue();
    } catch (error) {
      _hueStatus = null;
      _hueError = error.toString();
    }
  }

  Future<void> _loadKasa() async {
    try {
      _kasaStatus = await _servicesApi.getKasa();
    } catch (error) {
      _kasaStatus = null;
      _kasaError = error.toString();
    }
  }

  Future<void> _loadChromecast() async {
    try {
      _chromecastStatus = await _servicesApi.getChromecast();
    } catch (error) {
      _chromecastStatus = null;
      _chromecastError = error.toString();
    }
  }

  Future<void> _loadAudioStations() async {
    try {
      _audioStations = await _servicesApi.getAudioRadioStations();
    } catch (error) {
      _audioStations = null;
      _audioError = error.toString();
    }
  }
}
