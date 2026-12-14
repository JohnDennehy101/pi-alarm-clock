import 'package:flutter/material.dart';

/// Shown on the home screen while an alarm is firing: one tap stops
/// everything the alarm controls, and each failed service's stop is
/// reported without hiding the others.
class AlarmStopCard extends StatelessWidget {
  const AlarmStopCard({
    super.key,
    required this.onStop,
    this.alarmName,
    this.alarmTime,
    this.isStopping = false,
    this.stopErrors = const [],
  });

  final VoidCallback onStop;
  final String? alarmName;
  final String? alarmTime;
  final bool isStopping;
  final List<String> stopErrors;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    return Card(
      color: colors.errorContainer,
      elevation: 0,
      clipBehavior: Clip.antiAlias,
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(Icons.alarm_on, color: colors.onErrorContainer, size: 20),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    alarmTime == null
                        ? 'ALARM FIRING'
                        : 'ALARM FIRING — $alarmTime',
                    style: theme.textTheme.labelMedium?.copyWith(
                      color: colors.onErrorContainer,
                      fontWeight: FontWeight.w600,
                      letterSpacing: 1,
                    ),
                  ),
                ),
              ],
            ),
            if (alarmName != null) ...[
              const SizedBox(height: 8),
              Text(
                alarmName!,
                style: theme.textTheme.titleMedium?.copyWith(
                  color: colors.onErrorContainer,
                ),
              ),
            ],
            const SizedBox(height: 12),
            FilledButton.icon(
              onPressed: isStopping ? null : onStop,
              icon: isStopping
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.stop),
              label: Text(isStopping ? 'Stopping…' : 'Stop alarm'),
            ),
            if (stopErrors.isNotEmpty) ...[
              const SizedBox(height: 12),
              for (final error in stopErrors)
                Text(
                  error,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: colors.onErrorContainer,
                  ),
                ),
            ],
          ],
        ),
      ),
    );
  }
}
