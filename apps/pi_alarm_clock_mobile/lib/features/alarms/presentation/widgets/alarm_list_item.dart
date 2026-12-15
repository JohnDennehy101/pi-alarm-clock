import 'package:flutter/material.dart';

import '../../domain/models/alarm.dart';

/// One alarm's card: its time, name, and schedule, the enable
/// toggle, and the delete action.
class AlarmListItem extends StatelessWidget {
  const AlarmListItem({
    super.key,
    required this.alarm,
    required this.scheduleText,
    required this.onTap,
    required this.onEnabledChanged,
    required this.onDelete,
  });

  final Alarm alarm;
  final String scheduleText;
  final VoidCallback onTap;
  final ValueChanged<bool> onEnabledChanged;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Material(
      color: theme.colorScheme.surfaceContainerLow,
      borderRadius: BorderRadius.circular(20),
      child: InkWell(
        borderRadius: BorderRadius.circular(20),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      alarm.time,
                      style: theme.textTheme.headlineMedium?.copyWith(
                        fontWeight: FontWeight.w500,
                        color: alarm.enabled
                            ? theme.colorScheme.onSurface
                            : theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(alarm.name, style: theme.textTheme.titleSmall),
                    const SizedBox(height: 6),
                    Text(
                      scheduleText,
                      style: theme.textTheme.labelSmall?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ],
                ),
              ),
              IconButton(
                onPressed: onDelete,
                icon: const Icon(Icons.delete),
                tooltip: 'Delete alarm',
              ),
              Switch(value: alarm.enabled, onChanged: onEnabledChanged),
            ],
          ),
        ),
      ),
    );
  }
}
