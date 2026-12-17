import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The calendar screen: the server's calendar list with the active
/// calendar identified; tapping a calendar activates it and the
/// screen settles on the list the server acknowledged. The media
/// library is reached from the header.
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
                            child: _CalendarTile(
                              calendar: calendar,
                              onActivate: () => context
                                  .read<CalendarController>()
                                  .activate(calendar.id),
                            ),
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
/// activates the calendar.
class _CalendarTile extends StatelessWidget {
  const _CalendarTile({required this.calendar, required this.onActivate});

  final CalendarInfo calendar;

  final VoidCallback onActivate;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return InkWell(
      onTap: calendar.active ? null : onActivate,
      child: SectionCard(
        icon: Icons.event_outlined,
        title: calendar.name,
        iconColor: calendar.active ? theme.colorScheme.primary : null,
        trailing: calendar.active
            ? Text(
                'Active',
                style: theme.textTheme.labelMedium?.copyWith(
                  color: theme.colorScheme.primary,
                ),
              )
            : null,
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
}
