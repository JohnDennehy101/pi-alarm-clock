import 'package:flutter/material.dart';

/// Formats [date] as `YYYY-MM-DD`, the date form the calendar API
/// speaks and the advent ledger keys its assignments by.
String formatCalendarDate(DateTime date) {
  final year = date.year.toString().padLeft(4, '0');
  final month = date.month.toString().padLeft(2, '0');
  final day = date.day.toString().padLeft(2, '0');

  return '$year-$month-$day';
}

/// A non-editable date field: it displays [date] (or [hintText]
/// when null) and opens the platform date picker on tap, dispatching
/// the picked day through [onPicked]. The picker offers no way to
/// type or reach a day outside [firstDate]..[lastDate], so a field
/// backed by this widget can never hold an invalid date.
class DateField extends StatelessWidget {
  const DateField({
    super.key,
    required this.onPicked,
    this.date,
    this.hintText = 'Pick a date',
    this.firstDate,
    this.lastDate,
  });

  /// The date the field displays; null shows [hintText].
  final DateTime? date;

  final ValueChanged<DateTime> onPicked;

  final String hintText;

  /// The picker's range; defaults to ten years around today, which
  /// covers browsing past and upcoming advent seasons.
  final DateTime? firstDate;
  final DateTime? lastDate;

  Future<void> _pick(BuildContext context) async {
    final today = DateUtils.dateOnly(DateTime.now());
    final first = firstDate ?? DateTime(today.year - 10);
    final last = lastDate ?? DateTime(today.year + 10, DateTime.december, 31);

    var initial = date ?? today;
    if (initial.isBefore(first)) initial = first;
    if (initial.isAfter(last)) initial = last;

    final selected = await showDatePicker(
      context: context,
      initialDate: initial,
      firstDate: first,
      lastDate: last,
    );

    if (selected != null) onPicked(selected);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Semantics(
      button: true,
      child: InkWell(
        onTap: () => _pick(context),
        child: InputDecorator(
          isEmpty: date == null,
          decoration: InputDecoration(
            isDense: true,
            hintText: hintText,
            suffixIcon: Icon(
              Icons.calendar_today_outlined,
              size: 18,
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          child: Text(
            date == null ? '' : formatCalendarDate(date!),
            style: theme.textTheme.bodyMedium,
          ),
        ),
      ),
    );
  }
}
