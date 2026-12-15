import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/intro_section.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/timeline_views_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The board screen: the timeline's views with content editing and
/// drag-to-reorder, the intro lines, and the preset list. Edits are
/// acknowledge-based — each one dispatches through the controller
/// and the screen renders whatever the server acknowledged.
class BoardScreen extends StatefulWidget {
  const BoardScreen({super.key});

  @override
  State<BoardScreen> createState() => _BoardScreenState();
}

class _BoardScreenState extends State<BoardScreen> {
  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<BoardController>().load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<BoardController>();
    final theme = Theme.of(context);
    final timeline = controller.timeline;

    return RefreshIndicator(
      onRefresh: controller.load,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const PageHeader(
              title: 'Board',
              subtitle: 'Manage what the display cycles through',
              actions: [SettingsAction()],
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
              child: timeline == null
                  ? Padding(
                      padding: const EdgeInsets.symmetric(vertical: 24),
                      child: Text(
                        controller.isLoading ? 'Loading timeline' : '',
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TimelineViewsSection(
                          order: timeline.order,
                          views: timeline.views,
                          onReorder: controller.setOrder,
                          onEditView: (view, settings) =>
                              _editView(view, settings),
                        ),
                        const SizedBox(height: 12),
                        IntroSection(intro: timeline.intro, onEdit: _editIntro),
                        const SizedBox(height: 12),
                        PresetsSection(
                          presets: timeline.presets,
                          onApply: controller.applyPreset,
                          onUpdate: controller.updatePreset,
                          onDelete: (name) => _confirmDeletePreset(name),
                          onSaveAs: controller.savePreset,
                        ),
                      ],
                    ),
            ),
          ],
        ),
      ),
    );
  }

  /// Confirms deleting the [name] preset and dispatches only when
  /// the confirmation is given.
  Future<void> _confirmDeletePreset(String name) async {
    final controller = context.read<BoardController>();

    final confirmed = await confirmDestructive(context, 'preset "$name"');
    if (confirmed) await controller.deletePreset(name);
  }

  /// Edits one view's timing through a dialog and dispatches the
  /// values the dialog acknowledged.
  Future<void> _editView(String view, BoardViewSettings settings) async {
    final controller = context.read<BoardController>();

    final values = await showDialog<_ViewSettingsValues>(
      context: context,
      builder: (dialogContext) =>
          _EditViewDialog(view: view, settings: settings),
    );

    if (values == null) return;

    await controller.updateView(
      view,
      durationSeconds: values.durationSeconds,
      refreshSeconds: values.refreshSeconds,
    );
  }

  /// Replaces the intro through a dialog: one line per entered row,
  /// an empty field clears the intro.
  Future<void> _editIntro() async {
    final controller = context.read<BoardController>();

    final lines = await showDialog<List<String>>(
      context: context,
      builder: (dialogContext) =>
          _EditIntroDialog(intro: controller.timeline?.intro ?? const []),
    );

    if (lines == null) return;

    await controller.setIntro(lines);
  }
}

/// The dialog editing one view's timing. It owns its text
/// controllers so they dispose with the dialog, not while its exit
/// animation still animates the fields. Invalid input keeps the
/// dialog open.
class _EditViewDialog extends StatefulWidget {
  const _EditViewDialog({required this.view, required this.settings});

  final String view;
  final BoardViewSettings settings;

  @override
  State<_EditViewDialog> createState() => _EditViewDialogState();
}

/// The values the view-edit dialog acknowledged: the view's new
/// timing in seconds.
class _ViewSettingsValues {
  const _ViewSettingsValues({
    required this.durationSeconds,
    required this.refreshSeconds,
  });

  final int durationSeconds;
  final int refreshSeconds;
}

class _EditViewDialogState extends State<_EditViewDialog> {
  late final TextEditingController _durationController = TextEditingController(
    text: '${widget.settings.durationSeconds}',
  );
  late final TextEditingController _refreshController = TextEditingController(
    text: '${widget.settings.refreshSeconds}',
  );

  @override
  void dispose() {
    _durationController.dispose();
    _refreshController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Edit ${widget.view}'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          TextField(
            controller: _durationController,
            keyboardType: TextInputType.number,
            decoration: const InputDecoration(labelText: 'Duration (seconds)'),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _refreshController,
            keyboardType: TextInputType.number,
            decoration: const InputDecoration(labelText: 'Refresh (seconds)'),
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
    final durationSeconds = int.tryParse(_durationController.text.trim());
    final refreshSeconds = int.tryParse(_refreshController.text.trim());

    if (durationSeconds == null || refreshSeconds == null) return;

    Navigator.pop(
      context,
      _ViewSettingsValues(
        durationSeconds: durationSeconds,
        refreshSeconds: refreshSeconds,
      ),
    );
  }
}

/// The dialog replacing the intro lines, one per entered row.
class _EditIntroDialog extends StatefulWidget {
  const _EditIntroDialog({required this.intro});

  final List<String> intro;

  @override
  State<_EditIntroDialog> createState() => _EditIntroDialogState();
}

class _EditIntroDialogState extends State<_EditIntroDialog> {
  late final TextEditingController _introController = TextEditingController(
    text: widget.intro.join('\n'),
  );

  @override
  void dispose() {
    _introController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Edit intro'),
      content: TextField(
        controller: _introController,
        maxLines: 5,
        decoration: const InputDecoration(
          labelText: 'Intro lines, one per row',
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: () {
            final text = _introController.text;

            Navigator.pop(
              context,
              text.trim().isEmpty ? <String>[] : text.split('\n'),
            );
          },
          child: const Text('Save'),
        ),
      ],
    );
  }
}
