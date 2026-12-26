import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/audio_volume_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_display_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_stop_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/hue_brightness_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_switch_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/service_message_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/sonos_group_volume_response.dart';

/// Typed calls for the server's service-control endpoints: Sonos
/// groups, Hue lights, Kasa plugs, the Chromecast board, and the
/// server audio service.
abstract interface class ServicesApi {
  // Sonos

  Future<SonosResponse> getSonos();

  Future<SonosResponse> discoverSonos();

  Future<SonosGroupsResponse> getSonosGroups();

  Future<ServiceMessageResponse> playSonosGroup(
    String groupId, {
    required String uri,
    String metadata = '',
  });

  Future<ServiceMessageResponse> stopSonosGroup(String groupId);

  Future<SonosGroupVolumeResponse> setSonosGroupVolume(
    String groupId,
    int volume,
  );

  Future<ServiceMessageResponse> playSonosGroupRadio(
    String groupId,
    String name,
  );

  Future<RadioStationsResponse> getSonosGroupRadioStations(String groupId);

  // Hue

  Future<HueStatus> getHue();

  Future<HueStatus> connectHue();

  Future<HueLightsResponse> getHueLights();

  Future<ServiceMessageResponse> turnHueOn();

  Future<ServiceMessageResponse> turnHueOff();

  Future<HueBrightnessResponse> setHueBrightness(int brightness);

  // Kasa

  Future<KasaStatus> getKasa();

  Future<KasaStatus> connectKasa();

  Future<KasaPlugsResponse> getKasaPlugs();

  Future<KasaSwitchResponse> turnKasaPlugOn(String plugId);

  Future<KasaSwitchResponse> turnKasaPlugOff(String plugId);

  // Chromecast

  Future<ChromecastStatusResponse> getChromecast();

  Future<ChromecastStatusResponse> discoverChromecast();

  Future<ChromecastDisplayResponse> displayChromecast({
    String deviceId = '',
    int windowMinutes = 0,
    String stopNumber = '',
    String boardTimeline = '',
    String boardIntro = '',
    String sessionStart = '',
  });

  Future<ChromecastStopResponse> stopChromecast({String deviceId = ''});

  // Audio

  Future<ServiceMessageResponse> playAudioRadio(String station);

  Future<ServiceMessageResponse> playAudioFile(String filename);

  Future<ServiceMessageResponse> stopAudio();

  Future<AudioVolumeResponse> getVolume();

  Future<AudioVolumeResponse> setVolume(int volume);

  Future<RadioStationsResponse> getAudioRadioStations();
}
