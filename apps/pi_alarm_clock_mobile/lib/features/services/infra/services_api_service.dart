import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/audio_volume_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_display_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/hue_brightness_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/sonos_group_volume_response.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class ServicesApiService implements ServicesApi {
  ServicesApiService(this._apiClient);

  final ApiClient _apiClient;

  // The display-board handler runs synchronously through cast connect
  // retries and a cold video encode, work that can outlast the client's
  // default request timeout. Waiting it out keeps the app from reporting
  // failure for a board that still displays; a timed-out server keeps
  // working and caches its result, so an immediate retry succeeds.
  static const _displayBoardTimeout = Duration(seconds: 60);

  // Sonos

  @override
  Future<SonosResponse> getSonos() async {
    final response = await _apiClient.get('/api/v1/devices/sonos');

    return SonosResponse.fromJson(_parseObject(response));
  }

  @override
  Future<SonosResponse> discoverSonos() async {
    final response = await _apiClient.post(
      '/api/v1/devices/sonos/discover',
      {},
    );

    return SonosResponse.fromJson(_parseObject(response));
  }

  @override
  Future<SonosGroupsResponse> getSonosGroups() async {
    final response = await _apiClient.get('/api/v1/devices/sonos/groups');

    return SonosGroupsResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> playSonosGroup(
    String groupId, {
    required String uri,
    String metadata = '',
  }) async {
    final response = await _apiClient.post(_sonosGroupPath(groupId, 'play'), {
      'uri': uri,
      'metadata': metadata,
    });

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> stopSonosGroup(String groupId) async {
    final response = await _apiClient.post(
      _sonosGroupPath(groupId, 'stop'),
      {},
    );

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<SonosGroupVolumeResponse> setSonosGroupVolume(
    String groupId,
    int volume,
  ) async {
    final response = await _apiClient.put(_sonosGroupPath(groupId, 'volume'), {
      'volume': volume,
    });

    return SonosGroupVolumeResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> playSonosGroupRadio(
    String groupId,
    String name,
  ) async {
    final response = await _apiClient.post(_sonosGroupPath(groupId, 'radio'), {
      'name': name,
    });

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<RadioStationsResponse> getSonosGroupRadioStations(
    String groupId,
  ) async {
    final response = await _apiClient.get(
      _sonosGroupPath(groupId, 'radio-stations'),
    );

    return RadioStationsResponse.fromJson(_parseObject(response));
  }

  String _sonosGroupPath(String groupId, String action) {
    final encodedGroupId = Uri.encodeComponent(groupId);

    return '/api/v1/devices/sonos/groups/$encodedGroupId/$action';
  }

  // Hue

  @override
  Future<HueStatus> getHue() async {
    final response = await _apiClient.get('/api/v1/devices/hue');

    return HueStatus.fromJson(_parseObject(response));
  }

  @override
  Future<HueStatus> connectHue() async {
    final response = await _apiClient.post('/api/v1/devices/hue/connect', {});

    return HueStatus.fromJson(_parseObject(response));
  }

  @override
  Future<HueLightsResponse> getHueLights() async {
    final response = await _apiClient.get('/api/v1/devices/hue/lights');

    return HueLightsResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> turnHueOn() async {
    final response = await _apiClient.post('/api/v1/devices/hue/lights/on', {});

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> turnHueOff() async {
    final response = await _apiClient.post(
      '/api/v1/devices/hue/lights/off',
      {},
    );

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<HueBrightnessResponse> setHueBrightness(int brightness) async {
    final response = await _apiClient.put(
      '/api/v1/devices/hue/lights/brightness',
      {'brightness': brightness},
    );

    return HueBrightnessResponse.fromJson(_parseObject(response));
  }

  // Kasa

  @override
  Future<KasaStatus> getKasa() async {
    final response = await _apiClient.get('/api/v1/devices/kasa');

    return KasaStatus.fromJson(_parseObject(response));
  }

  @override
  Future<KasaStatus> connectKasa() async {
    final response = await _apiClient.post('/api/v1/devices/kasa/connect', {});

    return KasaStatus.fromJson(_parseObject(response));
  }

  @override
  Future<KasaPlugsResponse> getKasaPlugs() async {
    final response = await _apiClient.get('/api/v1/devices/kasa/plugs');

    return KasaPlugsResponse.fromJson(_parseList(response));
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId) async {
    final response = await _apiClient.post('/api/v1/devices/kasa/plugs/on', {
      'plugId': plugId,
    });

    return KasaSwitchResponse.fromJson(_parseObject(response));
  }

  @override
  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId) async {
    final response = await _apiClient.post('/api/v1/devices/kasa/plugs/off', {
      'plugId': plugId,
    });

    return KasaSwitchResponse.fromJson(_parseObject(response));
  }

  // Chromecast

  @override
  Future<ChromecastStatusResponse> getChromecast() async {
    final response = await _apiClient.get('/api/v1/devices/chromecast');

    return ChromecastStatusResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ChromecastStatusResponse> discoverChromecast() async {
    final response = await _apiClient.post(
      '/api/v1/devices/chromecast/discover',
      {},
    );

    return ChromecastStatusResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ChromecastDisplayResponse> displayChromecast({
    String deviceId = '',
    int windowMinutes = 0,
    String stopNumber = '',
    String boardTimeline = '',
    String boardIntro = '',
    String sessionStart = '',
  }) async {
    final response = await _apiClient.post(
      '/api/v1/devices/chromecast/display',
      {
        'deviceId': deviceId,
        'windowMinutes': windowMinutes,
        'stopNumber': stopNumber,
        'boardTimeline': boardTimeline,
        'boardIntro': boardIntro,
        'sessionStart': sessionStart,
      },
      timeout: _displayBoardTimeout,
    );

    return ChromecastDisplayResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''}) async {
    final response = await _apiClient.post('/api/v1/devices/chromecast/stop', {
      'deviceId': deviceId,
    });

    return ChromecastStopResponse.fromJson(_parseObject(response));
  }

  // Audio

  @override
  Future<ServiceMessageResponse> playAudioRadio(String station) async {
    final response = await _apiClient.post('/api/v1/audio/play', {
      'type': 'radio',
      'station': station,
    });

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> playAudioFile(String filename) async {
    final response = await _apiClient.post('/api/v1/audio/play', {
      'type': 'file',
      'filename': filename,
    });

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<ServiceMessageResponse> stopAudio() async {
    final response = await _apiClient.post('/api/v1/audio/stop', {});

    return ServiceMessageResponse.fromJson(_parseObject(response));
  }

  @override
  Future<AudioVolumeResponse> getVolume() async {
    final response = await _apiClient.get('/api/v1/audio/volume');

    return AudioVolumeResponse.fromJson(_parseObject(response));
  }

  @override
  Future<AudioVolumeResponse> setVolume(int volume) async {
    final response = await _apiClient.put('/api/v1/audio/volume', {
      'volume': volume,
    });

    return AudioVolumeResponse.fromJson(_parseObject(response));
  }

  @override
  Future<RadioStationsResponse> getAudioRadioStations() async {
    final response = await _apiClient.get('/api/v1/audio/radio-stations');

    // Unlike the per-group stations endpoint, this route answers with a
    // bare array whose entries keep the Go field names (Title/URI/Metadata).
    final stations = _parseList(response)
        .map((item) => RadioStation.fromJson(item as Map<String, dynamic>))
        .toList();

    return RadioStationsResponse(stations: stations);
  }

  Map<String, dynamic> _parseObject(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }

    final decoded = jsonDecode(response.body);

    if (decoded is! Map<String, dynamic>) {
      throw const FormatException(
        'Expected the API response to be a JSON object.',
      );
    }

    return decoded;
  }

  List<dynamic> _parseList(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }

    final decoded = jsonDecode(response.body);

    if (decoded is! List) {
      throw const FormatException(
        'Expected the API response to be a JSON array.',
      );
    }

    return decoded;
  }
}
