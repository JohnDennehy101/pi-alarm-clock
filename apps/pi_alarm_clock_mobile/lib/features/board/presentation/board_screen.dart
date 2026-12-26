import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/preset_preview.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/presets_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/settings_action.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The board screen: the manage-only preset list, a per-preset edit
/// action opening the builder route, and a guarded per-preset delete.
/// Edits are acknowledge-based — each one dispatches through the
/// controller and the screen renders whatever the server acknowledged.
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
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
              child: FilledButton.icon(
                onPressed: _openBuilder,
                icon: const Icon(Icons.add),
                label: const Text('New preset'),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
              child: timeline == null
                  ? controller.isLoading
                        ? const LoadingIndicator(message: 'Loading timeline')
                        : const EmptyState(message: 'Nothing to display yet')
                  : PresetsSection(
                      presets: timeline.presets,
                      usageByPreset: _presetUsage(timeline.presets, alarms),
                      onPreview: (preset) => showPresetPreview(
                        context,
                        preset: preset,
                        viewPreviews: timeline.viewPreviews,
                        views: timeline.views,
                        onTestCast: () => _testCast(preset),
                      ),
                      onEdit: (name) => _openBuilder(presetName: name),
                      onDelete: (name) => _confirmDeletePreset(name),
                    ),
            ),
          ],
        ),
      ),
    );
  }

  /// The alarms referencing each preset: an alarm uses a preset when
  /// its Chromecast settings are enabled and either its stored
  /// timeline preset or its board intro names it, so custom orders
  /// never attribute to a preset. An alarm naming the same preset
  /// through both references is counted once.
  Map<String, List<String>> _presetUsage(
    List<BoardPreset> presets,
    List<Alarm> alarms,
  ) {
    return {
      for (final preset in presets)
        preset.name: [
          for (final alarm in alarms)
            if (alarm.chromecast.enabled &&
                (alarm.chromecast.boardTimelinePreset == preset.name ||
                    alarm.chromecast.boardIntro == preset.name))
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

  /// Casts [preset] to the idle board through the preview's explicit
  /// test action; the acknowledged order confirms by a transient
  /// message, and a refusal lands as the controller's inline error.
  Future<void> _testCast(BoardPreset preset) async {
    final controller = context.read<BoardController>();

    if (await controller.castPreset(preset.name) && mounted) {
      showSuccessSnack(context, 'Casting ${preset.name} to the Chromecast');
    }
  }

  /// Pushes the preset builder: a [presetName] edits that stored
  /// preset, and no name composes a new one.
  void _openBuilder({String? presetName}) {
    final location = Uri(
      path: '/manage/board/builder',
      queryParameters: presetName == null ? null : {'preset': presetName},
    ).toString();

    context.push(location);
  }
}
