import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The advent season's date-to-image ledger plus a per-date
/// assignment row: a date picked from a date picker, an image file
/// name, and the Assign button. The rendered ledger is the
/// controller's acknowledged one — assigning dispatches and the list
/// refreshes when the server answers.
class AdventAssignmentsSection extends StatefulWidget {
  const AdventAssignmentsSection({
    super.key,
    required this.assignments,
    required this.onAssign,
  });

  /// The acknowledged ledger, keyed by date in YYYY-MM-DD form.
  final Map<String, String> assignments;

  final void Function(String date, String image) onAssign;

  @override
  State<AdventAssignmentsSection> createState() =>
      _AdventAssignmentsSectionState();
}

class _AdventAssignmentsSectionState extends State<AdventAssignmentsSection> {
  DateTime? _selectedDate;
  final TextEditingController _imageController = TextEditingController();

  @override
  void dispose() {
    _imageController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return SectionCard(
      icon: Icons.auto_awesome_outlined,
      title: 'Advent assignments',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: DateField(
                  date: _selectedDate,
                  onPicked: (picked) => setState(() => _selectedDate = picked),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: TextField(
                  controller: _imageController,
                  decoration: const InputDecoration(
                    hintText: 'Image file',
                    isDense: true,
                  ),
                  onSubmitted: _assign,
                ),
              ),
              const SizedBox(width: 12),
              FilledButton(
                onPressed: () => _assign(_imageController.text),
                child: const Text('Assign'),
              ),
            ],
          ),
          if (widget.assignments.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(
                'No advent assignments yet',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            )
          else
            for (final entry in _sortedAssignments)
              Padding(
                padding: const EdgeInsets.only(top: 12),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(entry.key, style: theme.textTheme.bodyMedium),
                    ),
                    Expanded(
                      child: Text(
                        entry.value,
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
        ],
      ),
    );
  }

  Iterable<MapEntry<String, String>> get _sortedAssignments {
    final keys = widget.assignments.keys.toList()..sort();

    return [for (final key in keys) MapEntry(key, widget.assignments[key]!)];
  }

  void _assign(String rawImage) {
    final date = _selectedDate;
    final image = rawImage.trim();

    if (date == null || image.isEmpty) return;

    setState(() => _selectedDate = null);
    _imageController.clear();
    widget.onAssign(formatCalendarDate(date), image);
  }
}
