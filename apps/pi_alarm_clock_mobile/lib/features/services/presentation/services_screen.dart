import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/service_section_ids.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/audio_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/chromecast_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/hue_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/kasa_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/sonos_service_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/stop_all_control.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';

/// The services screen: one collapsible section per connected
/// service, each rendering its own status, last error, and
/// connect/rediscover action. Sections are collapsed by default and
/// at most one is expanded at a time; the optional
/// [initiallyExpandedId] opens the screen with only that section
/// expanded (the home screen's status tiles target one).
class ServicesScreen extends StatefulWidget {
  const ServicesScreen({super.key, this.initiallyExpandedId});

  /// The section to expand on open, collapsing the others; null or
  /// an unknown id leaves every section collapsed.
  final String? initiallyExpandedId;

  @override
  State<ServicesScreen> createState() => _ServicesScreenState();
}

class _ServicesScreenState extends State<ServicesScreen> {
  /// The id of the one expanded section; null leaves every section
  /// collapsed to its status line.
  late String? _expandedSection;

  @override
  void initState() {
    super.initState();

    _expandedSection = _expandedFor(widget.initiallyExpandedId);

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
        _expandedSection = _expandedFor(widget.initiallyExpandedId);
      });
    }
  }

  static String? _expandedFor(String? sectionId) =>
      ServiceSectionIds.all.contains(sectionId) ? sectionId : null;

  /// Confirms the composed stop and dispatches only when the
  /// confirmation is given; the haptic fires as the stop calls
  /// dispatch.
  Future<void> _confirmStopAll() async {
    final controller = context.read<ServicesController>();

    final confirmed = await confirmDestructive(
      context,
      'all services',
      title: 'Stop all services?',
      message: 'Every connected service will be stopped.',
      confirmLabel: 'Stop all',
    );
    if (!confirmed) return;

    HapticFeedback.mediumImpact();
    await controller.stopAll();
  }

  /// Re-runs the composed stop without the confirmation; the haptic
  /// fires as the stop calls dispatch.
  void _retryStopAll() {
    HapticFeedback.mediumImpact();
    context.read<ServicesController>().stopAll();
  }

  /// Stops the selected Sonos group; the haptic fires as the stop
  /// call dispatches.
  void _stopSonos() {
    HapticFeedback.mediumImpact();
    context.read<ServicesController>().stopSonosGroup();
  }

  /// Stops the board on the Chromecast; the haptic fires as the stop
  /// call dispatches.
  void _stopChromecastBoard() {
    HapticFeedback.mediumImpact();
    context.read<ServicesController>().stopChromecastBoard();
  }

  /// Stops the server audio service; the haptic fires as the stop
  /// call dispatches.
  void _stopAudio() {
    HapticFeedback.mediumImpact();
    context.read<ServicesController>().stopAudio();
  }

  /// Sets the selected group's volume and confirms the volume the
  /// server acknowledged.
  Future<void> _setSonosGroupVolume(int volume) async {
    final controller = context.read<ServicesController>();

    final set = await controller.setSonosGroupVolume(volume);

    if (set && mounted) {
      showSuccessSnack(context, 'Volume updated');
    }
  }

  /// Sets the lights' brightness and confirms the brightness the
  /// server acknowledged.
  Future<void> _setHueBrightness(int brightness) async {
    final controller = context.read<ServicesController>();

    final set = await controller.setHueBrightness(brightness);

    if (set && mounted) {
      showSuccessSnack(context, 'Brightness updated');
    }
  }

  /// Sets the audio volume and confirms the volume the server
  /// acknowledged.
  Future<void> _setAudioVolume(int volume) async {
    final controller = context.read<ServicesController>();

    final set = await controller.setAudioVolume(volume);

    if (set && mounted) {
      showSuccessSnack(context, 'Volume updated');
    }
  }

  void _toggleSection(String sectionId) {
    setState(() {
      // Expanding a section collapses the previously expanded one.
      _expandedSection = _expandedSection == sectionId ? null : sectionId;
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<ServicesController>();

    return Scaffold(
      body: SafeArea(
        child: RefreshIndicator(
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
                        onStopAll: _confirmStopAll,
                        onRetry: _retryStopAll,
                        isStopping: controller.isStoppingAll,
                        errors: controller.stopAllErrors,
                        onDismissError: controller.dismissStopAllError,
                      ),
                      const SizedBox(height: 12),
                      SonosServiceSection(
                        sonosStatus: controller.sonosStatus,
                        error: controller.sonosError,
                        statusError: controller.sonosStatus?.status.error,
                        onRetryError: controller.load,
                        onDismissError: controller.dismissSonosError,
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
                        onStop: _stopSonos,
                        onVolumeChanged: _setSonosGroupVolume,
                        isExpanded: _expandedSection == ServiceSectionIds.sonos,
                        onHeaderTap: () =>
                            _toggleSection(ServiceSectionIds.sonos),
                      ),
                      const SizedBox(height: 12),
                      HueServiceSection(
                        hueStatus: controller.hueStatus,
                        error: controller.hueError,
                        statusError: controller.hueStatus?.error,
                        onRetryError: controller.load,
                        onDismissError: controller.dismissHueError,
                        isLoading: controller.isLoading,
                        onConnect: controller.connectHue,
                        brightness: controller.hueBrightness,
                        lightsOn: controller.hueLightsOn,
                        controlError: controller.hueControlError,
                        onLightsOn: controller.turnHueLightsOn,
                        onLightsOff: controller.turnHueLightsOff,
                        onBrightnessChanged: _setHueBrightness,
                        isExpanded: _expandedSection == ServiceSectionIds.hue,
                        onHeaderTap: () =>
                            _toggleSection(ServiceSectionIds.hue),
                      ),
                      const SizedBox(height: 12),
                      KasaServiceSection(
                        kasaStatus: controller.kasaStatus,
                        error: controller.kasaError,
                        statusError: controller.kasaStatus?.error,
                        onRetryError: controller.load,
                        onDismissError: controller.dismissKasaError,
                        isLoading: controller.isLoading,
                        onConnect: controller.connectKasa,
                        plugs: controller.kasaPlugs,
                        controlError: controller.kasaControlError,
                        onPlugOn: controller.turnKasaPlugOn,
                        onPlugOff: controller.turnKasaPlugOff,
                        isExpanded: _expandedSection == ServiceSectionIds.kasa,
                        onHeaderTap: () =>
                            _toggleSection(ServiceSectionIds.kasa),
                      ),
                      const SizedBox(height: 12),
                      ChromecastServiceSection(
                        chromecastStatus: controller.chromecastStatus,
                        error: controller.chromecastError,
                        statusError: controller.chromecastStatus?.status.error,
                        onRetryError: controller.load,
                        onDismissError: controller.dismissChromecastError,
                        isLoading: controller.isLoading,
                        onRediscover: controller.rediscoverChromecast,
                        controlError: controller.chromecastControlError,
                        onDisplayBoard: controller.displayChromecastBoard,
                        onStopBoard: _stopChromecastBoard,
                        isExpanded:
                            _expandedSection == ServiceSectionIds.chromecast,
                        onHeaderTap: () =>
                            _toggleSection(ServiceSectionIds.chromecast),
                      ),
                      const SizedBox(height: 12),
                      AudioServiceSection(
                        stations: controller.audioStations,
                        error: controller.audioError,
                        onRetryError: controller.load,
                        onDismissError: controller.dismissAudioError,
                        isLoading: controller.isLoading,
                        volume: controller.audioVolume,
                        nowPlaying: controller.nowPlayingStation,
                        controlError: controller.audioControlError,
                        onPlayStation: controller.playAudioRadio,
                        onStop: _stopAudio,
                        onVolumeChanged: _setAudioVolume,
                        isExpanded: _expandedSection == ServiceSectionIds.audio,
                        onHeaderTap: () =>
                            _toggleSection(ServiceSectionIds.audio),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
