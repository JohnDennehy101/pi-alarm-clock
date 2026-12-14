import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/advent_assignments_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/day_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/entry_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/image_config_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/video_render_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';

/// The calendar screen: the day view for the selected date with a
/// date browser, the pinned entry for that date, the advent
/// assignment ledger, the advent image directory, and the seasonal
/// video render. Edits are acknowledge-based — each one dispatches
/// through the controller and the screen renders whatever the server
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
    final config = controller.config;
    final day = controller.day;

    return RefreshIndicator(
      onRefresh: controller.load,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const PageHeader(
              title: 'Calendar',
              subtitle: 'Browse the advent calendar and manage its content',
              actions: [SettingsAction()],
            ),
            if (controller.error != null) _ErrorText(controller.error!),
            if (controller.actionError != null)
              _ErrorText(controller.actionError!),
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
                          onDeleteEntry: () => controller.deleteEntry(day.date),
                        ),
                        const SizedBox(height: 12),
                        AdventAssignmentsSection(
                          assignments: controller.assignments,
                          onAssign: controller.reassignAdventImage,
                        ),
                        if (config != null) ...[
                          const SizedBox(height: 12),
                          ImageConfigSection(
                            adventImages: config.adventImages,
                            onEdit: _editImages,
                          ),
                        ],
                      ],
                    ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
              child: VideoRenderSection(
                status: controller.videoStatus,
                error: controller.videoError,
                onRender: () => controller.renderVideo(),
              ),
            ),
          ],
        ),
      ),
    );
  }

  /// Edits the selected date's entry through a dialog and dispatches
  /// the values the dialog acknowledged.
  Future<void> _editEntry(String date) async {
    final controller = context.read<CalendarController>();

    final values = await showDialog<_EntryValues>(
      context: context,
      builder: (dialogContext) => const _EditEntryDialog(),
    );

    if (values == null) return;

    await controller.setEntry(date, values.image, values.message);
  }

  /// Replaces the advent image directory through a dialog.
  Future<void> _editImages() async {
    final controller = context.read<CalendarController>();

    final directory = await showDialog<String>(
      context: context,
      builder: (dialogContext) => _EditImagesDialog(
        adventImages: controller.config?.adventImages ?? '',
      ),
    );

    if (directory == null) return;

    await controller.updateImages(directory);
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

/// The dialog replacing the advent image directory. An empty
/// directory keeps the dialog open — the server rejects it.
class _EditImagesDialog extends StatefulWidget {
  const _EditImagesDialog({required this.adventImages});

  final String adventImages;

  @override
  State<_EditImagesDialog> createState() => _EditImagesDialogState();
}

class _EditImagesDialogState extends State<_EditImagesDialog> {
  late final TextEditingController _directoryController = TextEditingController(
    text: widget.adventImages,
  );

  @override
  void dispose() {
    _directoryController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Edit advent images'),
      content: TextField(
        controller: _directoryController,
        decoration: const InputDecoration(labelText: 'Advent image directory'),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: () {
            final directory = _directoryController.text.trim();
            if (directory.isEmpty) return;

            Navigator.pop(context, directory);
          },
          child: const Text('Save'),
        ),
      ],
    );
  }
}

/// The inline error line shown under the page header.
class _ErrorText extends StatelessWidget {
  const _ErrorText(this.message);

  final String message;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
      child: Text(
        message,
        style: theme.textTheme.bodySmall?.copyWith(
          color: theme.colorScheme.error,
        ),
      ),
    );
  }
}
