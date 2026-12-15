import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/image_config_section.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/video_render_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The calendar's media subpage: the advent image directory and the
/// seasonal video render, pushed above the Manage shell the same way
/// settings is. The state comes from the shared [CalendarController]
/// the calendar screen loaded; the screen only renders what the
/// server acknowledged. The render's status polling is owned by the
/// controller and its lifecycle handling by the calendar screen, so
/// nothing here needs to re-load or re-poll.
class CalendarMediaScreen extends StatelessWidget {
  const CalendarMediaScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<CalendarController>();
    final theme = Theme.of(context);
    final config = controller.config;

    return Scaffold(
      body: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // The subpage is pushed, so it carries the way back
            // rather than relying on a tab or system back.
            PageHeader(
              title: 'Calendar media',
              subtitle: 'The advent image directory and the seasonal video',
              leading: IconButton(
                tooltip: 'Back',
                icon: const Icon(Icons.arrow_back),
                onPressed: () => context.pop(),
              ),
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
              child: config == null
                  ? Padding(
                      padding: const EdgeInsets.symmetric(vertical: 24),
                      child: Text(
                        controller.isLoading ? 'Loading calendar' : '',
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    )
                  : ImageConfigSection(
                      adventImages: config.adventImages,
                      onEdit: () => _editImages(context, controller),
                    ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
              child: VideoRenderSection(
                status: controller.videoStatus,
                error: controller.videoError,
                onRender: () => controller.renderVideo(),
                onDismissError: controller.dismissVideoError,
              ),
            ),
          ],
        ),
      ),
    );
  }

  /// Replaces the advent image directory through a dialog; the
  /// acknowledged edit is confirmed by a transient message.
  Future<void> _editImages(
    BuildContext context,
    CalendarController controller,
  ) async {
    final directory = await showDialog<String>(
      context: context,
      builder: (dialogContext) => _EditImagesDialog(
        adventImages: controller.config?.adventImages ?? '',
      ),
    );

    if (directory == null) return;

    final updated = await controller.updateImages(directory);

    if (updated && context.mounted) {
      showSuccessSnack(context, 'Image directory updated');
    }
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
