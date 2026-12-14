import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/service_section_ids.dart';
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
/// connect/rediscover action. Sections collapse independently; the
/// optional [initiallyExpandedId] opens the screen with only that
/// section expanded (the home screen's status tiles target one).
class ServicesScreen extends StatefulWidget {
  const ServicesScreen({super.key, this.initiallyExpandedId});

  /// The section to expand on open, collapsing the others; null or
  /// an unknown id leaves every section expanded.
  final String? initiallyExpandedId;

  @override
  State<ServicesScreen> createState() => _ServicesScreenState();
}

class _ServicesScreenState extends State<ServicesScreen> {
  /// The collapsed sections; empty means every section is expanded.
  late Set<String> _collapsedSections;

  @override
  void initState() {
    super.initState();

    _collapsedSections = _collapsedFor(widget.initiallyExpandedId);

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<ServicesController>().load();
    });
  }

  @override
  void didUpdateWidget(covariant ServicesScreen oldWidget) {
    super.didUpdateWidget(oldWidget);

    // The nested Manage shell keeps this screen's state alive, so a
    // status-tile tap re-enters it with a new target instead of
    // rebuilding it.
    if (widget.initiallyExpandedId != oldWidget.initiallyExpandedId) {
      setState(() {
        _collapsedSections = _collapsedFor(widget.initiallyExpandedId);
      });
    }
  }

  static Set<String> _collapsedFor(String? expandedId) {
    if (expandedId == null || !ServiceSectionIds.all.contains(expandedId)) {
      return {};
    }
    return {...ServiceSectionIds.all}..remove(expandedId);
  }

  void _toggleSection(String sectionId) {
    setState(() {
      if (!_collapsedSections.remove(sectionId)) {
        _collapsedSections.add(sectionId);
      }
    });
  }

  bool _isExpanded(String sectionId) => !_collapsedSections.contains(sectionId);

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
                    isExpanded: _isExpanded(ServiceSectionIds.sonos),
                    onHeaderTap: () => _toggleSection(ServiceSectionIds.sonos),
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
                    isExpanded: _isExpanded(ServiceSectionIds.hue),
                    onHeaderTap: () => _toggleSection(ServiceSectionIds.hue),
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
                    isExpanded: _isExpanded(ServiceSectionIds.kasa),
                    onHeaderTap: () => _toggleSection(ServiceSectionIds.kasa),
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
                    isExpanded: _isExpanded(ServiceSectionIds.chromecast),
                    onHeaderTap: () =>
                        _toggleSection(ServiceSectionIds.chromecast),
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
                    isExpanded: _isExpanded(ServiceSectionIds.audio),
                    onHeaderTap: () => _toggleSection(ServiceSectionIds.audio),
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
