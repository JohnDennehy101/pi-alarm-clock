import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/audio_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/chromecast_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/hue_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/kasa_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/sonos_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/stop_all_control.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';

/// The services screen: one independent section per connected
/// service, each rendering its own status, last error, and
/// connect/rediscover action.
class ServicesScreen extends StatefulWidget {
  const ServicesScreen({super.key});

  @override
  State<ServicesScreen> createState() => _ServicesScreenState();
}

class _ServicesScreenState extends State<ServicesScreen> {
  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<ServicesController>().load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<ServicesController>();

    return RefreshIndicator(
      onRefresh: controller.load,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const PageHeader(
              title: 'Services',
              subtitle: 'Control and monitor the connected services',
              actions: [SettingsAction()],
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  // Unlike the home screen's stop card, this is
                  // always visible: it stops everything through the
                  // same calls, independent of any fire window.
                  StopAllControl(
                    onStopAll: controller.stopAll,
                    isStopping: controller.isStoppingAll,
                    errors: controller.stopAllErrors,
                  ),
                  const SizedBox(height: 12),
                  SonosServiceSection(
                    sonosStatus: controller.sonosStatus,
                    error: controller.sonosError,
                    isLoading: controller.isLoading,
                    onRediscover: controller.rediscoverSonos,
                    groups: controller.sonosGroups,
                    selectedGroupId: controller.selectedSonosGroupId,
                    groupStations: controller.sonosGroupStations,
                    groupVolume: controller.sonosGroupVolume,
                    isLoadingStations: controller.isLoadingSonosStations,
                    controlError: controller.sonosControlError,
                    onSelectGroup: controller.selectSonosGroup,
                    onPlayRadio: controller.playSonosRadio,
                    onPlayStream: controller.playSonosStream,
                    onStop: controller.stopSonosGroup,
                    onVolumeChanged: controller.setSonosGroupVolume,
                  ),
                  const SizedBox(height: 12),
                  HueServiceSection(
                    hueStatus: controller.hueStatus,
                    error: controller.hueError,
                    isLoading: controller.isLoading,
                    onConnect: controller.connectHue,
                    brightness: controller.hueBrightness,
                    controlError: controller.hueControlError,
                    onLightsOn: controller.turnHueLightsOn,
                    onLightsOff: controller.turnHueLightsOff,
                    onBrightnessChanged: controller.setHueBrightness,
                  ),
                  const SizedBox(height: 12),
                  KasaServiceSection(
                    kasaStatus: controller.kasaStatus,
                    error: controller.kasaError,
                    isLoading: controller.isLoading,
                    onConnect: controller.connectKasa,
                    plugs: controller.kasaPlugs,
                    controlError: controller.kasaControlError,
                    onPlugOn: controller.turnKasaPlugOn,
                    onPlugOff: controller.turnKasaPlugOff,
                  ),
                  const SizedBox(height: 12),
                  ChromecastServiceSection(
                    chromecastStatus: controller.chromecastStatus,
                    error: controller.chromecastError,
                    isLoading: controller.isLoading,
                    onRediscover: controller.rediscoverChromecast,
                    controlError: controller.chromecastControlError,
                    onDisplayBoard: controller.displayChromecastBoard,
                    onStopBoard: controller.stopChromecastBoard,
                  ),
                  const SizedBox(height: 12),
                  AudioServiceSection(
                    stations: controller.audioStations,
                    error: controller.audioError,
                    isLoading: controller.isLoading,
                    volume: controller.audioVolume,
                    controlError: controller.audioControlError,
                    onPlayStation: controller.playAudioRadio,
                    onStop: controller.stopAudio,
                    onVolumeChanged: controller.setAudioVolume,
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
