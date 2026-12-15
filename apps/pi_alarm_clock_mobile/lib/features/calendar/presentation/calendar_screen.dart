import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/advent_assignments_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/day_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/entry_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The calendar screen: the day view for the selected date with a
/// date browser, the pinned entry for that date, and the advent
/// assignment ledger. The advent image directory and the seasonal
/// video render live on the media subpage reached from the header.
/// Edits are acknowledge-based — each one dispatches through the
/// controller and the screen renders whatever the server
/// acknowledged. The render's status polling pauses while the app is
/// not in the foreground and resumes from the status endpoint on
/// return.
class CalendarScreen extends StatefulWidget {
  const CalendarScreen({super.key});

  @override
  State<CalendarScreen> createState() => _CalendarScreenState();
}

class _CalendarScreenState extends State<CalendarScreen>
    with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame. The load also adopts a
    // render that is still in flight, so reopening the app mid-render
    // resumes showing the status.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<CalendarController>().load();
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  /// The render keeps running server-side while the app is not in
  /// the foreground, so the status polling pauses in the background
  /// and resumes from the status endpoint on return.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final controller = context.read<CalendarController>();

    switch (state) {
      case AppLifecycleState.resumed:
        controller.resumeVideoPolling();
      case AppLifecycleState.inactive:
      case AppLifecycleState.hidden:
      case AppLifecycleState.paused:
      case AppLifecycleState.detached:
        controller.pauseVideoPolling();
    }
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<CalendarController>();
    final theme = Theme.of(context);
    final day = controller.day;

    return RefreshIndicator(
      onRefresh: controller.load,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            PageHeader(
              title: 'Calendar',
              subtitle: 'Browse the advent calendar and manage its content',
              actions: [
                // The image directory and the video render live on
                // the media subpage, pushed above the shell.
                IconButton(
                  tooltip: 'Calendar media',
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
              child: day == null
                  ? Padding(
                      padding: const EdgeInsets.symmetric(vertical: 24),
                      child: Text(
                        controller.isLoading ? 'Loading calendar' : '',
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        DaySection(day: day, onBrowse: controller.selectDate),
                        const SizedBox(height: 12),
                        EntrySection(
                          day: day,
                          onSubmitEntry: () => _editEntry(day.date),
                          onDeleteEntry: () => _confirmDeleteEntry(day.date),
                        ),
                        const SizedBox(height: 12),
                        AdventAssignmentsSection(
                          assignments: controller.assignments,
                          onAssign: _assignAdventImage,
                        ),
                      ],
                    ),
            ),
          ],
        ),
      ),
    );
  }

  /// Confirms deleting the entry pinned for [date] and dispatches
  /// only when the confirmation is given; the acknowledged delete is
  /// confirmed by a transient message.
  Future<void> _confirmDeleteEntry(String date) async {
    final controller = context.read<CalendarController>();

    final confirmed = await confirmDestructive(context, 'the entry for $date');
    if (!confirmed) return;

    if (await controller.deleteEntry(date) && mounted) {
      showSuccessSnack(context, 'Entry deleted');
    }
  }

  /// Edits the selected date's entry through a dialog and dispatches
  /// the values the dialog acknowledged; the acknowledged edit is
  /// confirmed by a transient message.
  Future<void> _editEntry(String date) async {
    final controller = context.read<CalendarController>();

    final values = await showDialog<_EntryValues>(
      context: context,
      builder: (dialogContext) => const _EditEntryDialog(),
    );

    if (values == null) return;

    final saved = await controller.setEntry(date, values.image, values.message);

    if (saved && mounted) {
      showSuccessSnack(context, 'Entry saved');
    }
  }

  /// Swaps the image assigned to [date] and confirms the
  /// acknowledged assignment.
  Future<void> _assignAdventImage(String date, String image) async {
    final controller = context.read<CalendarController>();

    final assigned = await controller.reassignAdventImage(date, image);

    if (assigned && mounted) {
      showSuccessSnack(context, 'Assignment updated');
    }
  }
}

/// The values the entry-edit dialog acknowledged: the entry's image
/// and message.
class _EntryValues {
  const _EntryValues({required this.image, required this.message});

  final String image;
  final String message;
}

/// The dialog setting the selected date's entry. It owns its text
/// controllers so they dispose with the dialog, not while its exit
/// animation still animates the fields. An empty image keeps the
/// dialog open.
class _EditEntryDialog extends StatefulWidget {
  const _EditEntryDialog();

  @override
  State<_EditEntryDialog> createState() => _EditEntryDialogState();
}

class _EditEntryDialogState extends State<_EditEntryDialog> {
  final TextEditingController _imageController = TextEditingController();
  final TextEditingController _messageController = TextEditingController();

  @override
  void dispose() {
    _imageController.dispose();
    _messageController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Entry'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          TextField(
            controller: _imageController,
            decoration: const InputDecoration(labelText: 'Image'),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _messageController,
            decoration: const InputDecoration(labelText: 'Message'),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(onPressed: _save, child: const Text('Save')),
      ],
    );
  }

  void _save() {
    final image = _imageController.text.trim();
    if (image.isEmpty) return;

    Navigator.pop(
      context,
      _EntryValues(image: image, message: _messageController.text.trim()),
    );
  }
}
