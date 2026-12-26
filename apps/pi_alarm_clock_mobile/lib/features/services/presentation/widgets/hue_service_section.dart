import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Hue section: bridge status, last error, and a connect action
/// that runs the bridge's pairing handshake, plus manual controls
/// for the lights — on/off and an acknowledge-based brightness
/// slider. The loaded on/off state shows on the controls: the
/// control matching the lights' current state renders filled.
class HueServiceSection extends StatefulWidget {
  const HueServiceSection({
    super.key,
    required this.hueStatus,
    required this.error,
    required this.isLoading,
    required this.onConnect,
    required this.brightness,
    required this.controlError,
    required this.onLightsOn,
    required this.onLightsOff,
    required this.onBrightnessChanged,
    required this.lightsOn,
    this.statusError,
    this.onRetryError,
    this.onDismissError,
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final HueStatus? hueStatus;

  /// The last error from the Hue status load, shown inline.
  final Object? error;
  final bool isLoading;
  final VoidCallback onConnect;

  /// The brightness acknowledged or reported for the lights; null
  /// while unknown, which presents the slider at its minimum.
  final int? brightness;

  /// Whether the lights are currently on, loaded from the lights'
  /// own state; null while unknown.
  final bool? lightsOn;

  /// The last error from a Hue control action, shown inline.
  final Object? controlError;

  /// Server-reported status error text, shown when there is no
  /// caught error.
  final String? statusError;

  /// Retry for the failed status load; null hides the Retry action.
  final VoidCallback? onRetryError;

  /// Clears the shown caught error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  final VoidCallback onLightsOn;
  final VoidCallback onLightsOff;
  final ValueChanged<int> onBrightnessChanged;

  final bool isExpanded;
  final VoidCallback? onHeaderTap;

  @override
  State<HueServiceSection> createState() => _HueServiceSectionState();
}

class _HueServiceSectionState extends State<HueServiceSection> {
  /// The slider position while the user is dragging it; cleared on
  /// release so the slider settles to the acknowledged brightness.
  double? _dragBrightness;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    // The server accepts brightness from 1 to 100.
    final brightness = (_dragBrightness ?? widget.brightness?.toDouble() ?? 1)
        .clamp(1.0, 100.0);

    return ServiceSection(
      icon: Icons.lightbulb_outline,
      title: 'Philips Hue',
      statusLabel: serviceStatusLabel(
        hasStatus: widget.hueStatus != null,
        connected: widget.hueStatus?.connected,
        available: widget.hueStatus?.available,
        hasError: widget.error != null || widget.statusError != null,
        isLoading: widget.isLoading,
      ),
      connected: widget.hueStatus?.connected ?? false,
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: widget.controlError ?? widget.error,
      statusError: widget.statusError,
      onRetryError: widget.onRetryError,
      onDismissError: widget.onDismissError,
      connectLabel: 'Connect',
      onConnect: widget.onConnect,
      isExpanded: widget.isExpanded,
      onHeaderTap: widget.onHeaderTap,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SizedBox(height: 8),
          Row(
            children: [
              Text('Brightness', style: theme.textTheme.bodyMedium),
              const Spacer(),
              Text('${brightness.round()}', style: theme.textTheme.bodyMedium),
            ],
          ),
          Slider(
            value: brightness,
            min: 1,
            max: 100,
            divisions: 99,
            label: '${brightness.round()}',
            onChanged: (value) => setState(() => _dragBrightness = value),
            onChangeEnd: (value) {
              setState(() => _dragBrightness = null);
              widget.onBrightnessChanged(value.round());
            },
          ),
          Row(
            children: [
              Expanded(
                child: widget.lightsOn == true
                    ? FilledButton.icon(
                        onPressed: widget.onLightsOn,
                        icon: const Icon(Icons.lightbulb),
                        label: const Text('On'),
                      )
                    : OutlinedButton.icon(
                        onPressed: widget.onLightsOn,
                        icon: const Icon(Icons.lightbulb),
                        label: const Text('On'),
                      ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: widget.lightsOn == false
                    ? FilledButton.icon(
                        onPressed: widget.onLightsOff,
                        icon: const Icon(Icons.lightbulb_outline),
                        label: const Text('Off'),
                      )
                    : OutlinedButton.icon(
                        onPressed: widget.onLightsOff,
                        icon: const Icon(Icons.lightbulb_outline),
                        label: const Text('Off'),
                      ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
