import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The audio section: the server audio service's availability from
/// its radio-station endpoint, plus manual controls — station
/// playback, stop, and an acknowledge-based volume slider. Playback
/// runs on the server's audio service (through its Sonos speakers),
/// not on the Pi, so there is no connect action.
class AudioServiceSection extends StatefulWidget {
  const AudioServiceSection({
    super.key,
    required this.stations,
    required this.error,
    required this.isLoading,
    required this.volume,
    required this.nowPlaying,
    required this.controlError,
    required this.onPlayStation,
    required this.onStop,
    required this.onVolumeChanged,
    this.onRetryError,
    this.onDismissError,
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final RadioStationsResponse? stations;

  /// The last error from the audio status load, shown inline.
  final Object? error;
  final bool isLoading;

  /// The last volume the server acknowledged for the server audio
  /// service.
  final int? volume;

  /// The station the server acknowledged playing; null when
  /// nothing is playing or unknown.
  final String? nowPlaying;

  /// The last error from an audio control action, shown inline.
  final Object? controlError;

  /// Retry for the failed status load; null hides the Retry action.
  final VoidCallback? onRetryError;

  /// Clears the shown caught error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  final ValueChanged<String> onPlayStation;
  final VoidCallback onStop;
  final ValueChanged<int> onVolumeChanged;

  final bool isExpanded;
  final VoidCallback? onHeaderTap;

  @override
  State<AudioServiceSection> createState() => _AudioServiceSectionState();
}

class _AudioServiceSectionState extends State<AudioServiceSection> {
  /// The slider position while the user is dragging it; cleared on
  /// release so the slider settles to the acknowledged volume.
  double? _dragVolume;

  @override
  Widget build(BuildContext context) {
    final stationCount = widget.stations?.stations.length;

    return ServiceSection(
      icon: Icons.music_note,
      title: 'Audio',
      statusLabel: widget.error != null
          ? 'Unavailable'
          : stationCount == null
          ? (widget.isLoading ? 'Checking' : 'Unknown')
          : '$stationCount radio stations',
      connected: widget.error == null && stationCount != null,
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: widget.controlError ?? widget.error,
      onRetryError: widget.onRetryError,
      onDismissError: widget.onDismissError,
      isExpanded: widget.isExpanded,
      onHeaderTap: widget.onHeaderTap,
      child: _buildControls(),
    );
  }

  Widget _buildControls() {
    final theme = Theme.of(context);
    // An unknown volume presents the slider at its minimum, never
    // at a maximum the server never acknowledged.
    final volume = (_dragVolume ?? widget.volume?.toDouble() ?? 0).clamp(
      0.0,
      100.0,
    );
    final stations = widget.stations?.stations ?? const [];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SizedBox(height: 8),
        if (widget.nowPlaying != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Text(
              'Now playing: ${widget.nowPlaying}',
              style: theme.textTheme.bodyMedium,
            ),
          ),
        Row(
          children: [
            Text('Volume', style: theme.textTheme.bodyMedium),
            const Spacer(),
            Text('${volume.round()}', style: theme.textTheme.bodyMedium),
          ],
        ),
        Slider(
          value: volume,
          min: 0,
          max: 100,
          divisions: 100,
          label: '${volume.round()}',
          onChanged: (value) => setState(() => _dragVolume = value),
          onChangeEnd: (value) {
            setState(() => _dragVolume = null);
            widget.onVolumeChanged(value.round());
          },
        ),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: TextButton.icon(
            onPressed: widget.onStop,
            icon: const Icon(Icons.stop),
            label: const Text('Stop'),
          ),
        ),
        const SizedBox(height: 4),
        Text('Radio stations', style: theme.textTheme.bodySmall),
        if (stations.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 4),
            child: Text('No radio stations found.'),
          )
        else
          for (final station in stations)
            ListTile(
              dense: true,
              contentPadding: EdgeInsets.zero,
              title: Text(station.title),
              onTap: () => widget.onPlayStation(station.title),
            ),
      ],
    );
  }
}
