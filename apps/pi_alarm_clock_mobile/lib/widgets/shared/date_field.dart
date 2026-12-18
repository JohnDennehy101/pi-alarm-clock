import 'package:flutter/material.dart';

/// Formats [date] as `YYYY-MM-DD`, the date form the calendar API
/// speaks and the advent ledger keys its assignments by.
String formatCalendarDate(DateTime date) {
  final year = date.year.toString().padLeft(4, '0');
  final month = date.month.toString().padLeft(2, '0');
  final day = date.day.toString().padLeft(2, '0');

  return '$year-$month-$day';
}

/// A non-editable date field: it displays [date] (when null, the
/// [hintText] in the dense form or the floating [labelText] in the
/// labeled form) and opens the platform date picker on tap, dispatching
/// the picked day through [onPicked]. The picker offers no way to
/// type or reach a day outside [firstDate]..[lastDate], so a field
/// backed by this widget can never hold an invalid date.
class DateField extends StatelessWidget {
  const DateField({
    super.key,
    required this.onPicked,
    this.date,
    this.hintText = 'Pick a date',
    this.labelText,
    this.firstDate,
    this.lastDate,
  });

  /// The date the field displays; null shows the hint or label.
  final DateTime? date;

  final ValueChanged<DateTime> onPicked;

  final String hintText;

  /// A floating label above the field, matching the decorated
  /// dropdowns it shares a row with; null keeps the dense
  /// hint-only field.
  final String? labelText;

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

    final content = Text(
      date == null ? '' : formatCalendarDate(date!),
      style: theme.textTheme.bodyMedium,
    );

    return Semantics(
      button: true,
      child: InkWell(
        onTap: () => _pick(context),
        child: InputDecorator(
          // A labeled field keeps its label floating in every state
          // so its box stays the same height as the decorated
          // dropdowns it is aligned with.
          isEmpty: labelText == null && date == null,
          decoration: InputDecoration(
            isDense: labelText == null,
            labelText: labelText,
            hintText: hintText,
            suffixIcon: Icon(
              Icons.calendar_today_outlined,
              size: 18,
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          // The labeled field's content matches the dropdown's
          // minimum height so the two boxes align in a shared row.
          child: labelText == null
              ? content
              : SizedBox(
                  height: kMinInteractiveDimension,
                  child: Align(alignment: Alignment.centerLeft, child: content),
                ),
        ),
      ),
    );
  }
}
