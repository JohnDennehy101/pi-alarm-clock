import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The preset list: tapping a tile activates its preset, each tile
/// offers edit and delete actions, and delete is guarded by the
/// server's reference constraint. Built-in presets ship with the
/// server and offer activation only; delete is hidden while a
/// loaded alarm references the preset.
class PresetsSection extends StatelessWidget {
  const PresetsSection({
    super.key,
    required this.presets,
    required this.usageByPreset,
    required this.activePreset,
    required this.onActivate,
    required this.onEdit,
    required this.onDelete,
  });

  final List<BoardPreset> presets;

  /// Alarm names referencing each preset, keyed by preset name.
  final Map<String, List<String>> usageByPreset;

  /// The server-tracked active preset's name, or empty when the live
  /// timeline matches no preset.
  final String activePreset;

  final ValueChanged<String> onActivate;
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
              isActive: preset.name == activePreset,
              onActivate: onActivate,
              onEdit: onEdit,
              onDelete: onDelete,
            ),
        ],
      ),
    );
  }
}

/// One preset's tile: tapping it activates the preset. Shows its
/// name, the composition it saves, its alarm usage, and an active
/// indicator when the server tracks the preset as the live one.
class PresetTile extends StatelessWidget {
  const PresetTile({
    super.key,
    required this.preset,
    required this.usedBy,
    required this.isActive,
    required this.onActivate,
    required this.onEdit,
    required this.onDelete,
  });

  final BoardPreset preset;

  /// Alarm names referencing this preset; empty means unused.
  final List<String> usedBy;

  /// Whether the server tracks this preset as the active one.
  final bool isActive;

  final ValueChanged<String> onActivate;
  final ValueChanged<String> onEdit;
  final ValueChanged<String> onDelete;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: InkWell(
        onTap: () => onActivate(preset.name),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(preset.name, style: theme.textTheme.bodyLarge),
                ),
                if (isActive)
                  Tooltip(
                    message: 'Active preset',
                    child: Icon(
                      Icons.check_circle,
                      size: 20,
                      color: theme.colorScheme.primary,
                    ),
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
            // Built-ins cannot be edited, so they offer activation
            // only; the server refuses deleting a referenced preset,
            // so the app offers the action only where the delete can
            // land.
            if (!preset.builtIn)
              Align(
                alignment: Alignment.centerLeft,
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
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
                ),
              ),
          ],
        ),
      ),
    );
  }
}
