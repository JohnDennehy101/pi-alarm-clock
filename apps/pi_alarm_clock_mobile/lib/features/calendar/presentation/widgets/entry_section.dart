import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/calendar_section.dart';

/// The pinned entry for the selected date, with actions to set (or
/// re-pin) it and to delete it. The day section already shows the
/// entry's content, so this section only states the pin status and
/// dispatches the actions through the controller.
class EntrySection extends StatelessWidget {
  const EntrySection({
    super.key,
    required this.day,
    required this.onSubmitEntry,
    required this.onDeleteEntry,
  });

  /// The acknowledged day view for the selected date.
  final CalendarDayStatus day;

  final VoidCallback onSubmitEntry;
  final VoidCallback onDeleteEntry;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return CalendarSection(
      icon: Icons.push_pin_outlined,
      title: 'Entry',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            day.pinned
                ? 'Pinned entry for ${day.date}'
                : 'No entry pinned for ${day.date}',
            style: theme.textTheme.bodyMedium?.copyWith(
              color: day.pinned ? null : theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            children: [
              FilledButton(
                onPressed: onSubmitEntry,
                child: Text(day.pinned ? 'Re-pin entry' : 'Set entry'),
              ),
              if (day.pinned)
                TextButton(
                  onPressed: onDeleteEntry,
                  child: const Text('Delete entry'),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
