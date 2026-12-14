import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_station.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Sonos section: service status, last error, and a rediscover
/// action, plus manual controls for the selected group — play, stop,
/// an acknowledge-based volume slider, and radio playback from the
/// group's station list.
class SonosServiceSection extends StatefulWidget {
  const SonosServiceSection({
    super.key,
    required this.sonosStatus,
    required this.error,
    required this.isLoading,
    required this.onRediscover,
    required this.groups,
    required this.selectedGroupId,
    required this.groupStations,
    required this.groupVolume,
    required this.isLoadingStations,
    required this.controlError,
    required this.onSelectGroup,
    required this.onPlayRadio,
    required this.onPlayStream,
    required this.onStop,
    required this.onVolumeChanged,
    this.statusError,
    this.onRetryError,
    this.onDismissError,
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final SonosResponse? sonosStatus;

  /// The last error from the Sonos status load, shown inline.
  final Object? error;
  final bool isLoading;
  final VoidCallback onRediscover;

  final List<SonosGroup> groups;
  final String? selectedGroupId;
  final RadioStationsResponse? groupStations;

  /// The last volume the server acknowledged for the selected group.
  final int? groupVolume;

  final bool isLoadingStations;

  /// The last error from a Sonos control action, shown inline.
  final Object? controlError;

  /// Server-reported status error text, shown when there is no
  /// caught error.
  final String? statusError;

  /// Retry for the failed status load; null hides the Retry action.
  final VoidCallback? onRetryError;

  /// Clears the shown caught error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  final ValueChanged<String> onSelectGroup;
  final ValueChanged<String> onPlayRadio;
  final ValueChanged<RadioStation> onPlayStream;
  final VoidCallback onStop;
  final ValueChanged<int> onVolumeChanged;

  final bool isExpanded;
  final VoidCallback? onHeaderTap;

  @override
  State<SonosServiceSection> createState() => _SonosServiceSectionState();
}

class _SonosServiceSectionState extends State<SonosServiceSection> {
  /// The slider position while the user is dragging it; cleared on
  /// release so the slider settles to the acknowledged volume.
  double? _dragVolume;

  @override
  Widget build(BuildContext context) {
    final status = widget.sonosStatus?.status;
    final hasGroup =
        widget.selectedGroupId != null &&
        widget.groups.any((group) => group.id == widget.selectedGroupId);

    return ServiceSection(
      icon: Icons.speaker,
      title: 'Sonos',
      statusLabel: serviceStatusLabel(
        hasStatus: status != null,
        connected: status?.connected,
        available: status?.available,
        hasError: widget.error != null || widget.statusError != null,
        isLoading: widget.isLoading,
      ),
      connected: status?.connected ?? false,
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: widget.controlError ?? widget.error,
      statusError: widget.statusError,
      onRetryError: widget.onRetryError,
      onDismissError: widget.onDismissError,
      connectLabel: 'Rediscover',
      onConnect: widget.onRediscover,
      isExpanded: widget.isExpanded,
      onHeaderTap: widget.onHeaderTap,
      child: _buildControls(hasGroup),
    );
  }

  Widget _buildControls(bool hasGroup) {
    if (widget.groups.isEmpty) {
      return const Padding(
        padding: EdgeInsets.fromLTRB(0, 8, 0, 4),
        child: Text('No Sonos groups found.'),
      );
    }

    final theme = Theme.of(context);
    final volume = (_dragVolume ?? widget.groupVolume?.toDouble() ?? 100).clamp(
      0.0,
      100.0,
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SizedBox(height: 8),
        // The field only reads its value at first build, so the key
        // recreates it when the selection changes underneath.
        DropdownButtonFormField<String>(
          key: ValueKey(widget.selectedGroupId),
          initialValue: hasGroup ? widget.selectedGroupId : null,
          decoration: const InputDecoration(
            labelText: 'Group',
            border: OutlineInputBorder(),
          ),
          items: [
            for (final group in widget.groups)
              DropdownMenuItem(value: group.id, child: Text(group.name)),
          ],
          onChanged: (groupId) {
            if (groupId != null) widget.onSelectGroup(groupId);
          },
        ),
        if (hasGroup) ...[
          const SizedBox(height: 12),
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
          if (widget.isLoadingStations)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 8),
              child: LinearProgressIndicator(),
            )
          else if ((widget.groupStations?.stations ?? const []).isEmpty)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 4),
              child: Text('No radio stations found.'),
            )
          else
            for (final station in widget.groupStations!.stations)
              ListTile(
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: Text(station.title),
                onTap: () => widget.onPlayRadio(station.title),
                trailing: IconButton(
                  icon: const Icon(Icons.play_arrow),
                  tooltip: 'Play ${station.title} stream',
                  onPressed: () => widget.onPlayStream(station),
                ),
              ),
        ],
      ],
    );
  }
}
