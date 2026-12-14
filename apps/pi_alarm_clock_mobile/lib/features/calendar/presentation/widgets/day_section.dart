import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/calendar_section.dart';

/// The day view for the selected date: a date browser that
/// dispatches [onBrowse] with the entered date, and the day the
/// server acknowledged for it. The screen never guesses the day's
/// content — everything rendered here comes from the last
/// acknowledged day view.
class DaySection extends StatefulWidget {
  const DaySection({super.key, required this.day, required this.onBrowse});

  /// The acknowledged day view for the selected date.
  final CalendarDayStatus day;

  final ValueChanged<String> onBrowse;

  @override
  State<DaySection> createState() => _DaySectionState();
}

class _DaySectionState extends State<DaySection> {
  final TextEditingController _dateController = TextEditingController();

  @override
  void dispose() {
    _dateController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final day = widget.day;

    return CalendarSection(
      icon: Icons.event_outlined,
      title: 'Day',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _dateController,
                  decoration: const InputDecoration(
                    hintText: 'YYYY-MM-DD',
                    isDense: true,
                  ),
                  onSubmitted: _browse,
                ),
              ),
              const SizedBox(width: 12),
              FilledButton(
                onPressed: () => _browse(_dateController.text),
                child: const Text('Go'),
              ),
            ],
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(child: Text(day.date, style: theme.textTheme.bodyLarge)),
              if (day.pinned)
                Text(
                  'Pinned',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
            ],
          ),
          if (!day.available)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                'This date is not part of the advent season',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            )
          else if (day.image == null)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                'Nothing shows on this date',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            )
          else ...[
            Text(day.image!, style: theme.textTheme.bodyMedium),
            if (day.message != null)
              Text(day.message!, style: theme.textTheme.bodyMedium),
          ],
        ],
      ),
    );
  }

  void _browse(String rawDate) {
    final trimmed = rawDate.trim();
    if (trimmed.isEmpty) return;

    widget.onBrowse(trimmed);
  }
}
