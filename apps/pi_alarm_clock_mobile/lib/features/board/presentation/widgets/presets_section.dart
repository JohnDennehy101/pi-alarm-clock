import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The preset list with preset actions — apply a preset's order,
/// update a preset from the current order, delete one — plus saving
/// the current order as a new named preset. Built-in presets ship
/// with the server and cannot be updated or deleted.
class PresetsSection extends StatefulWidget {
  const PresetsSection({
    super.key,
    required this.presets,
    required this.usageByPreset,
    required this.onApply,
    required this.onUpdate,
    required this.onDelete,
    required this.onSaveAs,
  });

  final List<BoardPreset> presets;

  /// Alarm names referencing each preset, keyed by preset name.
  final Map<String, List<String>> usageByPreset;

  final ValueChanged<String> onApply;
  final ValueChanged<String> onUpdate;
  final ValueChanged<String> onDelete;

  /// Saves the current view order under [name].
  final ValueChanged<String> onSaveAs;

  @override
  State<PresetsSection> createState() => _PresetsSectionState();
}

class _PresetsSectionState extends State<PresetsSection> {
  final TextEditingController _nameController = TextEditingController();

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      icon: Icons.bookmarks_outlined,
      title: 'Presets',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _nameController,
                  decoration: const InputDecoration(
                    hintText: 'New preset name',
                    isDense: true,
                  ),
                  onSubmitted: _saveAs,
                ),
              ),
              const SizedBox(width: 12),
              FilledButton(
                onPressed: () => _saveAs(_nameController.text),
                child: const Text('Save current as preset'),
              ),
            ],
          ),
          if (widget.presets.isEmpty)
            const EmptyState(message: 'No presets saved yet')
          else
            for (final preset in widget.presets)
              PresetTile(
                preset: preset,
                usedBy: widget.usageByPreset[preset.name] ?? const [],
                onApply: widget.onApply,
                onUpdate: widget.onUpdate,
                onDelete: widget.onDelete,
              ),
        ],
      ),
    );
  }

  void _saveAs(String name) {
    final trimmed = name.trim();
    if (trimmed.isEmpty) return;

    _nameController.clear();
    widget.onSaveAs(trimmed);
  }
}

/// One preset's row: its name, the order it saves, and its actions.
/// Built-in presets ship with the server and only offer Apply.
class PresetTile extends StatelessWidget {
  const PresetTile({
    super.key,
    required this.preset,
    required this.usedBy,
    required this.onApply,
    required this.onUpdate,
    required this.onDelete,
  });

  final BoardPreset preset;

  /// Alarm names referencing this preset; empty means unused.
  final List<String> usedBy;

  final ValueChanged<String> onApply;
  final ValueChanged<String> onUpdate;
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
              if (preset.builtIn)
                Text(
                  'Built-in',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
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
          Wrap(
            spacing: 8,
            children: [
              TextButton(
                onPressed: () => onApply(preset.name),
                child: const Text('Apply'),
              ),
              if (!preset.builtIn) ...[
                TextButton(
                  onPressed: () => onUpdate(preset.name),
                  child: const Text('Update'),
                ),
                TextButton(
                  onPressed: () => onDelete(preset.name),
                  child: const Text('Delete'),
                ),
              ],
            ],
          ),
        ],
      ),
    );
  }
}
