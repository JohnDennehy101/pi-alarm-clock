import 'package:flutter/material.dart';

/// The one next-alarm card, used by Home and Alarms. With no [time]
/// it renders the no-alarm empty state; with an [onTap] the card is
/// tappable and grows a footer affordance.
class NextAlarmCard extends StatelessWidget {
  const NextAlarmCard({
    super.key,
    this.time,
    this.name,
    this.dayLabel,
    this.dateLabel,
    this.scheduleLabel,
    this.onTap,
  });

  /// The next alarm's time (e.g. "07:30"); null means no upcoming alarm.
  final String? time;

  /// The alarm's name, shown under the time when provided.
  final String? name;

  /// A short weekday label, right-aligned under the time.
  final String? dayLabel;

  /// A formatted date for one-off alarms, right-aligned under the time.
  final String? dateLabel;

  /// The alarm's schedule description, right-aligned under the time.
  final String? scheduleLabel;

  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;
    final hasAlarm = time != null;

    return Card(
      color: colors.primaryContainer,
      elevation: 0,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(18),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    'NEXT ALARM',
                    style: theme.textTheme.labelMedium?.copyWith(
                      color: colors.onPrimaryContainer,
                      fontWeight: FontWeight.w600,
                      letterSpacing: 1,
                    ),
                  ),
                  Icon(
                    hasAlarm ? Icons.alarm : Icons.alarm_off,
                    color: colors.onPrimaryContainer,
                    size: 20,
                  ),
                ],
              ),
              const SizedBox(height: 12),
              if (hasAlarm) ...[
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          time!,
                          style: theme.textTheme.displayMedium?.copyWith(
                            color: colors.onPrimaryContainer,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        if (name != null)
                          Text(
                            name!,
                            style: theme.textTheme.titleMedium?.copyWith(
                              color: colors.onPrimaryContainer,
                            ),
                          ),
                      ],
                    ),
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        if (dayLabel != null)
                          Text(
                            dayLabel!,
                            style: theme.textTheme.bodyMedium?.copyWith(
                              color: colors.onPrimaryContainer,
                            ),
                          ),
                        if (dateLabel != null)
                          Text(
                            dateLabel!,
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: colors.onPrimaryContainer,
                            ),
                          ),
                        if (scheduleLabel != null)
                          Text(
                            scheduleLabel!,
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: colors.onPrimaryContainer,
                            ),
                          ),
                      ],
                    ),
                  ],
                ),
              ] else ...[
                Text(
                  'No upcoming alarms',
                  style: theme.textTheme.titleLarge?.copyWith(
                    color: colors.onPrimaryContainer,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  'Create an alarm to get started.',
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: colors.onPrimaryContainer,
                  ),
                ),
              ],
              if (onTap != null) ...[
                const SizedBox(height: 12),
                Divider(
                  color: colors.onPrimaryContainer.withValues(alpha: 0.2),
                ),
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Text(
                      'View all alarms',
                      style: theme.textTheme.labelLarge?.copyWith(
                        color: colors.onPrimaryContainer,
                      ),
                    ),
                    Icon(
                      Icons.arrow_forward,
                      color: colors.onPrimaryContainer,
                      size: 18,
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
