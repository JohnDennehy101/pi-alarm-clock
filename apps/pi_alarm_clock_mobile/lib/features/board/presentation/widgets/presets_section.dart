import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The preset list: each tile shows the preset's name, composition,
/// and alarm usage, with a preview action plus edit and delete;
/// delete is guarded by the server's reference constraint. Built-in
/// presets ship with the server and offer the preview only. The list
/// is manage-only — tapping a row applies nothing to the live board
/// and no preset is identified as active.
class PresetsSection extends StatelessWidget {
  const PresetsSection({
    super.key,
    required this.presets,
    required this.usageByPreset,
    required this.onPreview,
    required this.onEdit,
    required this.onDelete,
  });

  final List<BoardPreset> presets;

  /// Alarm names referencing each preset, keyed by preset name.
  final Map<String, List<String>> usageByPreset;

  final ValueChanged<BoardPreset> onPreview;
  final ValueChanged<String> onEdit;
  final ValueChanged<String> onDelete;

  @override
  Widget build(BuildContext context) {
    if (presets.isEmpty) {
      return const SectionCard(
        icon: Icons.bookmarks_outlined,
        title: 'Presets',
        child: EmptyState(message: 'No presets saved yet'),
      );
    }

    return SectionCard(
      icon: Icons.bookmarks_outlined,
      title: 'Presets',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final preset in presets)
            PresetTile(
              preset: preset,
              usedBy: usageByPreset[preset.name] ?? const [],
              onPreview: onPreview,
              onEdit: onEdit,
              onDelete: onDelete,
            ),
        ],
      ),
    );
  }
}

/// One preset's tile: its name, the composition it saves, its alarm
/// usage, and its actions — the step-through preview for every
/// preset, plus edit and delete for presets that are not built in.
/// The tile carries no tap action: the list never applies a preset
/// to the live board.
class PresetTile extends StatelessWidget {
  const PresetTile({
    super.key,
    required this.preset,
    required this.usedBy,
    required this.onPreview,
    required this.onEdit,
    required this.onDelete,
  });

  final BoardPreset preset;

  /// Alarm names referencing this preset; empty means unused.
  final List<String> usedBy;

  final ValueChanged<BoardPreset> onPreview;
  final ValueChanged<String> onEdit;
  final ValueChanged<String> onDelete;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(preset.name, style: theme.textTheme.bodyLarge),
              ),
              if (preset.builtIn) ...[
                const SizedBox(width: 8),
                Text(
                  'Built-in',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ],
          ),
          Text(
            preset.order.join(', '),
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          Text(
            usedBy.isEmpty
                ? 'Not used by any alarm'
                : 'Used by ${usedBy.join(', ')}',
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          // Every preset offers the step-through preview; built-ins
          // cannot be edited, so they offer nothing else, and the
          // server refuses deleting a referenced preset, so the app
          // offers the action only where the delete can land.
          Align(
            alignment: Alignment.centerLeft,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextButton(
                  onPressed: () => onPreview(preset),
                  child: const Text('Preview'),
                ),
                if (!preset.builtIn) ...[
                  TextButton(
                    onPressed: () => onEdit(preset.name),
                    child: const Text('Edit'),
                  ),
                  if (usedBy.isEmpty)
                    TextButton(
                      onPressed: () => onDelete(preset.name),
                      child: const Text('Delete'),
                    ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}
