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

/// The calendar screen: the server's calendar list with the active
/// calendar identified; tapping a calendar activates it and the
/// screen settles on the list the server acknowledged. Each tile
/// carries edit, advent-view, and delete actions — the active
/// calendar offers no delete — and the header holds the create
/// action plus the entry point to the media library.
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

/// One calendar in the list: its name, date range, and content
/// summary, with the active calendar identified. Tapping the tile
/// activates the calendar; the trailing actions edit it, open its
/// advent view, and delete it — the active calendar offers no
/// delete, since the server refuses that with a 409.
class _CalendarTile extends StatelessWidget {
  const _CalendarTile({required this.calendar});

  final CalendarInfo calendar;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return InkWell(
      onTap: calendar.active ? null : () => _activate(context),
      child: SectionCard(
        icon: Icons.event_outlined,
        title: calendar.name,
        iconColor: calendar.active ? theme.colorScheme.primary : null,
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (calendar.active)
              Padding(
                padding: const EdgeInsets.only(right: 4),
                child: Text(
                  'Active',
                  style: theme.textTheme.labelMedium?.copyWith(
                    color: theme.colorScheme.primary,
                  ),
                ),
              ),
            IconButton(
              tooltip: 'Edit calendar',
              icon: const Icon(Icons.edit_outlined),
              onPressed: () => _pushCalendarBuilder(context, calendar.id),
            ),
            IconButton(
              tooltip: 'Advent view',
              icon: const Icon(Icons.auto_awesome),
              onPressed: () => context.push(
                Uri(
                  path: '/manage/calendar/advent',
                  queryParameters: {'calendar': calendar.id},
                ).toString(),
              ),
            ),
            // The active calendar offers no delete: the server
            // refuses it with 409, so the guard lives in the UI.
            if (!calendar.active)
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
              '${calendar.startDate} → ${calendar.endDate}',
              style: theme.textTheme.bodyMedium,
            ),
            const SizedBox(height: 4),
            Text(
              '${calendar.summary.poolItems} pool items · '
              '${calendar.summary.entries} entries · '
              '${calendar.summary.assignments} assignments',
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _activate(BuildContext context) {
    context.read<CalendarController>().activate(calendar.id);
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
