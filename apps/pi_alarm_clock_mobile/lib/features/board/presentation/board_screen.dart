import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/intro_section.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/timeline_views_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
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
    final alarms = context.watch<AlarmController>().alarms;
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
                  ? controller.isLoading
                        ? const LoadingIndicator(message: 'Loading timeline')
                        : const EmptyState(message: 'Nothing to display yet')
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TimelineViewsSection(
                          order: timeline.order,
                          views: timeline.views,
                          onReorder: _reorderViews,
                          onEditView: (view, settings) =>
                              _editView(view, settings),
                        ),
                        const SizedBox(height: 12),
                        IntroSection(intro: timeline.intro, onEdit: _editIntro),
                        const SizedBox(height: 12),
                        PresetsSection(
                          presets: timeline.presets,
                          usageByPreset: _presetUsage(timeline.presets, alarms),
                          onApply: _applyPreset,
                          onUpdate: _updatePreset,
                          onDelete: (name) => _confirmDeletePreset(name),
                          onSaveAs: _savePreset,
                        ),
                      ],
                    ),
            ),
          ],
        ),
      ),
    );
  }

  /// The alarms referencing each preset: an alarm uses a preset when
  /// its Chromecast settings are enabled and its board timeline is
  /// exactly the preset's name, so custom orders and raw view names
  /// are never attributed to a preset.
  Map<String, List<String>> _presetUsage(
    List<BoardPreset> presets,
    List<Alarm> alarms,
  ) {
    return {
      for (final preset in presets)
        preset.name: [
          for (final alarm in alarms)
            if (alarm.chromecast.enabled &&
                alarm.chromecast.boardTimeline == preset.name)
              alarm.name,
        ],
    };
  }

  /// Confirms deleting the [name] preset and dispatches only when
  /// the confirmation is given; the acknowledged delete is confirmed
  /// by a transient message.
  Future<void> _confirmDeletePreset(String name) async {
    final controller = context.read<BoardController>();

    final confirmed = await confirmDestructive(context, 'preset "$name"');
    if (!confirmed) return;

    if (await controller.deletePreset(name) && mounted) {
      showSuccessSnack(context, 'Preset deleted');
    }
  }

  /// Applies [name]'s order and confirms the acknowledged result.
  Future<void> _applyPreset(String name) async {
    final controller = context.read<BoardController>();

    if (await controller.applyPreset(name) && mounted) {
      showSuccessSnack(context, 'Preset applied');
    }
  }

  /// Saves the current order into [name] and confirms the
  /// acknowledged result.
  Future<void> _updatePreset(String name) async {
    final controller = context.read<BoardController>();

    if (await controller.updatePresetFromOrder(name) && mounted) {
      showSuccessSnack(context, 'Preset updated');
    }
  }

  /// Saves the current order as a new preset named [name] and
  /// confirms the acknowledged result.
  Future<void> _savePreset(String name) async {
    final controller = context.read<BoardController>();

    if (await controller.savePreset(name) && mounted) {
      showSuccessSnack(context, 'Preset saved');
    }
  }

  /// Dispatches the dragged order and confirms the order the server
  /// acknowledged.
  Future<void> _reorderViews(List<String> order) async {
    final controller = context.read<BoardController>();

    if (await controller.setOrder(order) && mounted) {
      showSuccessSnack(context, 'Order updated');
    }
  }

  /// Edits one view's timing through a dialog and dispatches the
  /// values the dialog acknowledged; the acknowledged edit is
  /// confirmed by a transient message.
  Future<void> _editView(String view, BoardViewSettings settings) async {
    final controller = context.read<BoardController>();

    final values = await showDialog<_ViewSettingsValues>(
      context: context,
      builder: (dialogContext) =>
          _EditViewDialog(view: view, settings: settings),
    );

    if (values == null) return;

    final updated = await controller.updateView(
      view,
      durationSeconds: values.durationSeconds,
      refreshSeconds: values.refreshSeconds,
    );

    if (updated && mounted) {
      showSuccessSnack(context, '$view updated');
    }
  }

  /// Replaces the intro through a dialog: one line per entered row,
  /// an empty field clears the intro. The acknowledged edit is
  /// confirmed by a transient message.
  Future<void> _editIntro() async {
    final controller = context.read<BoardController>();

    final lines = await showDialog<List<String>>(
      context: context,
      builder: (dialogContext) =>
          _EditIntroDialog(intro: controller.timeline?.intro ?? const []),
    );

    if (lines == null) return;

    if (await controller.setIntro(lines) && mounted) {
      showSuccessSnack(context, 'Intro updated');
    }
  }
}

/// The common timing values the view-edit dialog offers, keyed by
/// the label shown in the dropdown.
const Map<String, int> _commonTimings = {
  '30 seconds': 30,
  '1 minute': 60,
  '2 minutes': 120,
  '5 minutes': 300,
};

/// The dropdown entry that reveals the custom-seconds field.
const String _customTiming = 'Custom…';

/// The dropdown label for [seconds], or [_customTiming] when no
/// common value matches.
String _timingLabel(int seconds) {
  for (final entry in _commonTimings.entries) {
    if (entry.value == seconds) return entry.key;
  }
  return _customTiming;
}

/// The dialog editing one view's timing: duration and refresh are
/// picked from common values, with a validated custom option for
/// anything else. It owns its text controllers so they dispose with
/// the dialog, not while its exit animation still animates the
/// fields. Invalid input keeps the dialog open.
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
  final _formKey = GlobalKey<FormState>();

  late String _durationChoice = _timingLabel(widget.settings.durationSeconds);
  late String _refreshChoice = _timingLabel(widget.settings.refreshSeconds);
  late final TextEditingController _durationCustom = TextEditingController(
    text: '${widget.settings.durationSeconds}',
  );
  late final TextEditingController _refreshCustom = TextEditingController(
    text: '${widget.settings.refreshSeconds}',
  );

  @override
  void dispose() {
    _durationCustom.dispose();
    _refreshCustom.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Edit ${widget.view}'),
      content: Form(
        key: _formKey,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            _buildPicker(
              'Duration',
              _durationChoice,
              _durationCustom,
              (choice) => setState(() => _durationChoice = choice),
            ),
            const SizedBox(height: 12),
            _buildPicker(
              'Refresh',
              _refreshChoice,
              _refreshCustom,
              (choice) => setState(() => _refreshChoice = choice),
            ),
          ],
        ),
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

  /// Builds one timing's dropdown, plus the custom-seconds field it
  /// reveals when [_customTiming] is selected.
  Widget _buildPicker(
    String label,
    String choice,
    TextEditingController customController,
    ValueChanged<String> onChoiceChanged,
  ) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        DropdownButtonFormField<String>(
          initialValue: choice,
          decoration: InputDecoration(labelText: label),
          items: [
            for (final entry in _commonTimings.entries)
              DropdownMenuItem(value: entry.key, child: Text(entry.key)),
            const DropdownMenuItem(
              value: _customTiming,
              child: Text(_customTiming),
            ),
          ],
          onChanged: (value) {
            if (value != null) onChoiceChanged(value);
          },
        ),
        if (choice == _customTiming)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: TextFormField(
              controller: customController,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(labelText: '$label (seconds)'),
              validator: _validateCustomSeconds,
            ),
          ),
      ],
    );
  }

  /// The custom field's gate: a whole number of seconds above zero.
  String? _validateCustomSeconds(String? value) {
    final seconds = int.tryParse(value?.trim() ?? '');
    if (seconds == null || seconds <= 0) {
      return 'Enter a whole number of seconds above 0';
    }
    return null;
  }

  void _save() {
    if (!_formKey.currentState!.validate()) return;

    Navigator.pop(
      context,
      _ViewSettingsValues(
        durationSeconds: _secondsFor(_durationChoice, _durationCustom.text),
        refreshSeconds: _secondsFor(_refreshChoice, _refreshCustom.text),
      ),
    );
  }

  /// The seconds [choice] stands for: its common value, or the
  /// validated custom field's text.
  int _secondsFor(String choice, String customText) => choice == _customTiming
      ? int.parse(customText.trim())
      : _commonTimings[choice]!;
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
