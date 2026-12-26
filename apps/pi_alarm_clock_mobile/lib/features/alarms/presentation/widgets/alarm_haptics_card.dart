import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/minutes_options_field.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

/// The per-alarm haptics section: an on/off override for the firing
/// haptic plus its start-delay offset in minutes. The values are
/// device-local, buffered in the editor like the alarm's other
/// fields and persisted on save — so this card is pure presentational.
class AlarmHapticsCard extends StatelessWidget {
  const AlarmHapticsCard({
    super.key,
    required this.haptics,
    required this.onEnabledChanged,
    required this.onStartDelayMinutesChanged,
  });

  final AlarmHaptics haptics;
  final ValueChanged<bool> onEnabledChanged;
  final ValueChanged<int> onStartDelayMinutesChanged;

  /// Minute counts offered by the start-delay dropdown; the custom
  /// entry covers any other non-negative count.
  static const _delayMinuteOptions = <int>[0, 1, 2, 5, 10, 15];

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Card(
      elevation: 0,
      color: theme.colorScheme.surfaceContainerLow,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                const Icon(Icons.vibration),
                const SizedBox(width: 10),
                Text(
                  'Haptics',
                  style: theme.textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 4),
            Text(
              'Vibration when this alarm fires, on this device only.',
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text('Vibrate when this alarm fires'),
              value: haptics.enabled,
              onChanged: onEnabledChanged,
            ),
            MinutesOptionsField(
              label: 'Start delay (minutes)',
              options: _delayMinuteOptions,
              value: haptics.startDelayMinutes,
              onChanged: onStartDelayMinutesChanged,
            ),
          ],
        ),
      ),
    );
  }
}
