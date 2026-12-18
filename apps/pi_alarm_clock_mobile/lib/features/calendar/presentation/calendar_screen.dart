import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The calendar screen: the server's calendar list, each tile
/// carrying its type, the alarms referencing it, and edit,
/// per-date-view, and delete actions. The server refuses the delete
/// of a calendar an alarm references with a 409 the screen shows
/// inline; the header holds the create action plus the entry point
/// to the media library.
class CalendarScreen extends StatefulWidget {
  const CalendarScreen({super.key});

  @override
  State<CalendarScreen> createState() => _CalendarScreenState();
}

class _CalendarScreenState extends State<CalendarScreen> {
  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<CalendarController>().load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<CalendarController>();

    return RefreshIndicator(
      onRefresh: controller.load,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            PageHeader(
              title: 'Calendar',
              subtitle: 'Manage the calendars the board renders',
              actions: [
                // The builder is pushed above the shell; no id
                // composes a new calendar.
                IconButton(
                  tooltip: 'New calendar',
                  icon: const Icon(Icons.add),
                  onPressed: () => _pushCalendarBuilder(context),
                ),
                // The media library is pushed above the shell.
                IconButton(
                  tooltip: 'Media library',
                  icon: const Icon(Icons.perm_media_outlined),
                  onPressed: () => context.push('/manage/calendar/media'),
                ),
                SettingsAction(),
              ],
            ),
            if (controller.error != null)
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                child: InlineError(
                  message: userMessage(controller.error!),
                  onRetry: controller.load,
                  onDismiss: controller.dismissError,
                ),
              ),
            if (controller.actionError != null)
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                child: InlineError(
                  message: userMessage(controller.actionError!),
                  onDismiss: controller.dismissActionError,
                ),
              ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
              child: controller.isLoading && controller.calendars.isEmpty
                  ? const LoadingIndicator(message: 'Loading calendars')
                  : controller.calendars.isEmpty
                  ? const EmptyState(message: 'No calendars yet')
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final calendar in controller.calendars)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 12),
                            child: _CalendarTile(calendar: calendar),
                          ),
                      ],
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

/// One calendar in the list: its name, type, date range, the alarms
/// referencing it, and its content summary. The trailing actions edit
/// it, open its per-date view, and delete it — the server refuses the
/// delete of a calendar an alarm references with a 409 the screen
/// shows inline.
class _CalendarTile extends StatelessWidget {
  const _CalendarTile({required this.calendar});

  final CalendarInfo calendar;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final metaStyle = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );

    return SectionCard(
      icon: Icons.event_outlined,
      title: calendar.name,
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            tooltip: 'Edit calendar',
            icon: const Icon(Icons.edit_outlined),
            onPressed: () => _pushCalendarBuilder(context, calendar.id),
          ),
          IconButton(
            tooltip: 'View dates',
            icon: const Icon(Icons.calendar_view_day),
            // The pushed per-date view gates its advent ceremony
            // sections on the listing's acknowledged type.
            onPressed: () => context.push(
              Uri(
                path: '/manage/calendar/advent',
                queryParameters: {
                  'calendar': calendar.id,
                  'type': calendar.type,
                },
              ).toString(),
            ),
          ),
          IconButton(
            tooltip: 'Delete calendar',
            icon: const Icon(Icons.delete_outline),
            onPressed: () => _confirmDelete(context),
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            _typeLabel(calendar.type),
            style: theme.textTheme.labelLarge?.copyWith(
              color: theme.colorScheme.primary,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            '${calendar.startDate} → ${calendar.endDate}',
            style: theme.textTheme.bodyMedium,
          ),
          const SizedBox(height: 4),
          Text(_associationLabel(), style: metaStyle),
          const SizedBox(height: 4),
          Text(_summaryLabel(), style: metaStyle),
        ],
      ),
    );
  }

  /// The type sentence the tile shows: the type with its first letter
  /// capitalized; an empty or unknown type stays visible as-is.
  static String _typeLabel(String type) {
    if (type.isEmpty) return type;

    return type[0].toUpperCase() + type.substring(1);
  }

  /// The association sentence the tile shows: no alarm, the one
  /// alarm's name, or the count of referencing alarms.
  String _associationLabel() {
    switch (calendar.alarms.length) {
      case 0:
        return 'Not used by any alarm';
      case 1:
        return 'Used by ${calendar.alarms.first.name}';
      default:
        return 'Used by ${calendar.alarms.length} alarms';
    }
  }

  /// The content summary the tile shows: each count with its noun,
  /// singular when the count is one and plural otherwise.
  String _summaryLabel() {
    final summary = calendar.summary;

    return '${_countLabel(summary.poolItems, 'pool item', 'pool items')} · '
        '${_countLabel(summary.entries, 'entry', 'entries')} · '
        '${_countLabel(summary.assignments, 'assignment', 'assignments')}';
  }

  /// A count with its noun: "1 pool item" singular, "2 pool items"
  /// plural.
  static String _countLabel(int count, String singular, String plural) {
    return count == 1 ? '$count $singular' : '$count $plural';
  }

  /// Confirms deleting this calendar and dispatches only when the
  /// confirmation is given; the acknowledged delete is confirmed by
  /// a transient message.
  Future<void> _confirmDelete(BuildContext context) async {
    final controller = context.read<CalendarController>();

    final confirmed = await confirmDestructive(
      context,
      'calendar "${calendar.name}"',
    );
    if (!confirmed) return;

    if (await controller.deleteCalendar(calendar.id) && context.mounted) {
      showSuccessSnack(context, 'Calendar deleted');
    }
  }
}

/// Pushes the calendar builder: a [calendarId] edits that stored
/// calendar, and no id composes a new one.
void _pushCalendarBuilder(BuildContext context, [String? calendarId]) {
  final location = Uri(
    path: '/manage/calendar/builder',
    queryParameters: calendarId == null ? null : {'calendar': calendarId},
  ).toString();

  context.push(location);
}
