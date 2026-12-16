import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/view_groups.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/segment_timing_dialog.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The preset builder: a full route pushed from the board window
/// that composes a preset from the server's full view catalog —
/// including the calendar views — with drag-to-reorder, per-segment
/// timing, and per-segment removal. Creating opens it empty; editing
/// opens it prefilled with the stored preset's parsed segments. Saving is
/// acknowledge-based: the screen pops once the server acknowledges
/// the create or update, and keeps the composition on failure with
/// the error shown inline.
class PresetBuilderScreen extends StatefulWidget {
  const PresetBuilderScreen({super.key, this.presetName});

  /// The stored preset's name when editing; null composes a new
  /// preset.
  final String? presetName;

  @override
  State<PresetBuilderScreen> createState() => _PresetBuilderScreenState();
}

class _PresetBuilderScreenState extends State<PresetBuilderScreen> {
  final TextEditingController _nameController = TextEditingController();

  List<BoardPresetSegment> _segments = const [];

  /// A local save-gate explanation, shown inline: the composition or
  /// name the server would refuse, refused here without a request.
  String? _saveError;

  bool get _isEditing => widget.presetName != null;

  @override
  void initState() {
    super.initState();

    _nameController.text = widget.presetName ?? '';

    if (_isEditing) {
      _prefillFromStoredPreset();
    }
  }

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }

  /// Loads the stored preset's composition into the segment list.
  /// The board window has the timeline loaded before it pushes
  /// here; a missing timeline means a direct entry, so load once
  /// and prefill when it lands.
  void _prefillFromStoredPreset() {
    if (_storedPreset() != null) {
      _applyStoredSegments();
      return;
    }

    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await context.read<BoardController>().load();
      if (!mounted) return;
      _applyStoredSegments();
    });
  }

  void _applyStoredSegments() {
    final preset = _storedPreset();
    if (preset == null) return;

    setState(() {
      _segments = preset.segments;
    });
  }

  BoardPreset? _storedPreset() {
    final name = widget.presetName;
    if (name == null) return null;

    for (final preset
        in context.read<BoardController>().timeline?.presets ??
            const <BoardPreset>[]) {
      if (preset.name == name) return preset;
    }
    return null;
  }

  void _addView(String view) {
    setState(() {
      _segments = [..._segments, BoardPresetSegment(view: view)];
      _saveError = null;
    });
  }

  /// Moves a segment to [newIndex], which the reorder list already
  /// adjusts for the removed item, so a plain remove-then-insert
  /// lands it where the drag dropped it.
  void _reorder(int oldIndex, int newIndex) {
    setState(() {
      final segments = [..._segments];
      segments.insert(newIndex, segments.removeAt(oldIndex));
      _segments = segments;
      _saveError = null;
    });
  }

  void _removeSegment(int index) {
    setState(() {
      final segments = [..._segments]..removeAt(index);
      _segments = segments;
      _saveError = null;
    });
  }

  /// Opens the timing dialog for one segment and adopts its
  /// acknowledged timing. Canceling keeps the segment untouched.
  Future<void> _editTiming(int index) async {
    final updated = await showDialog<BoardPresetSegment>(
      context: context,
      builder: (_) => SegmentTimingDialog(segment: _segments[index]),
    );
    if (updated == null || !mounted) return;

    setState(() {
      final segments = [..._segments];
      segments[index] = updated;
      _segments = segments;
      _saveError = null;
    });
  }

  /// The local save gate: null when the save can dispatch, otherwise
  /// the explanation mirroring the server's refusals, so an empty or
  /// oversized composition or an invalid new name never reaches the
  /// server.
  String? _saveValidationError({required String name}) {
    if (_segments.isEmpty) {
      return 'A preset needs at least one view — '
          'compose one from the catalog before saving.';
    }

    if (_segments.length > _maxCompositionSize) {
      return 'A preset holds at most $_maxCompositionSize views — '
          'remove some before saving.';
    }

    if (!_isEditing &&
        !_presetNamePattern.hasMatch(name.trim().toLowerCase())) {
      return 'Preset names use lower-case letters, digits, and hyphens, '
          '1-32 characters, starting with a letter or digit.';
    }

    return null;
  }

  Future<void> _save() async {
    final controller = context.read<BoardController>();
    final name = _isEditing ? widget.presetName! : _nameController.text.trim();

    final error = _saveValidationError(name: name);
    if (error != null) {
      setState(() => _saveError = error);
      return;
    }

    setState(() => _saveError = null);

    final acknowledged = _isEditing
        ? await controller.updatePreset(name, _segments)
        : await controller.createPreset(name, _segments);

    if (!acknowledged || !mounted) return;

    showSuccessSnack(context, _isEditing ? 'Preset updated' : 'Preset created');
    context.pop();
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<BoardController>();
    final timeline = controller.timeline;

    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              PageHeader(
                title: _isEditing ? 'Edit preset' : 'New preset',
                subtitle: _isEditing
                    ? 'Change the views "${widget.presetName}" cycles through'
                    : 'Compose the views a preset cycles through',
                leading: IconButton(
                  icon: const Icon(Icons.arrow_back),
                  tooltip: 'Back',
                  onPressed: () => context.pop(),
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
              if (_saveError != null)
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: InlineError(
                    message: _saveError!,
                    onDismiss: () => setState(() => _saveError = null),
                  ),
                ),
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                child: SectionCard(
                  icon: Icons.label_outline,
                  title: 'Preset',
                  child: _isEditing
                      ? Text(widget.presetName!)
                      : TextField(
                          controller: _nameController,
                          decoration: const InputDecoration(
                            labelText: 'Preset name',
                          ),
                          onChanged: (_) {
                            if (_saveError != null) {
                              setState(() => _saveError = null);
                            }
                          },
                        ),
                ),
              ),
              if (timeline == null)
                const LoadingIndicator(message: 'Loading views')
              else ...[
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _OfferedViewsSection(
                    availableViews: timeline.availableViews,
                    onAdd: _addView,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _CompositionSection(
                    segments: _segments,
                    onReorder: _reorder,
                    onRemove: _removeSegment,
                    onEditTiming: _editTiming,
                  ),
                ),
              ],
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 4, 20, 24),
                child: FilledButton(
                  onPressed: _save,
                  child: Text(_isEditing ? 'Save preset' : 'Create preset'),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The offered catalog: every view the server's board timeline
/// exposes, grouped under headers labeled by their source, each with
/// an add action.
class _OfferedViewsSection extends StatelessWidget {
  const _OfferedViewsSection({
    required this.availableViews,
    required this.onAdd,
  });

  /// Every view name the server knows how to render.
  final List<String> availableViews;

  final ValueChanged<String> onAdd;

  @override
  Widget build(BuildContext context) {
    if (availableViews.isEmpty) {
      return const SectionCard(
        icon: Icons.dashboard_outlined,
        title: 'Views',
        child: EmptyState(message: 'No views available'),
      );
    }

    // Group by source label, keeping each group's first position and
    // its views' catalog order. The dot-less bus aliases fold into
    // one Bus group, and a group keeps one row per display label —
    // "bus" and "schedule" are the same panel, so only the first
    // one's row shows.
    final groups = <String, List<String>>{};
    for (final view in availableViews) {
      final members = groups.putIfAbsent(
        groupLabelForView(view),
        () => <String>[],
      );
      if (!members.any(
        (member) => displayNameForView(member) == displayNameForView(view),
      )) {
        members.add(view);
      }
    }

    final theme = Theme.of(context);

    return SectionCard(
      icon: Icons.dashboard_outlined,
      title: 'Views',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final group in groups.entries) ...[
            // A lone view that is its own group (weather) reads
            // better without a heading repeating its name.
            if (group.value.length > 1 ||
                displayNameForView(group.value.single) != group.key)
              Padding(
                padding: const EdgeInsets.only(top: 12, bottom: 4, left: 4),
                child: Text(
                  group.key,
                  style: theme.textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            for (final view in group.value)
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(
                  displayNameForView(view),
                  style: theme.textTheme.bodyMedium,
                ),
                trailing: IconButton(
                  icon: const Icon(Icons.add),
                  tooltip: 'Add $view',
                  onPressed: () => onAdd(view),
                ),
              ),
          ],
        ],
      ),
    );
  }
}

/// The composed preset: drag-to-reorder segment tiles, each with a
/// timing edit and a removal action and, when the segment carries
/// timing, the duration and refresh it plays with.
class _CompositionSection extends StatelessWidget {
  const _CompositionSection({
    required this.segments,
    required this.onReorder,
    required this.onRemove,
    required this.onEditTiming,
  });

  final List<BoardPresetSegment> segments;

  final void Function(int oldIndex, int newIndex) onReorder;
  final ValueChanged<int> onRemove;
  final ValueChanged<int> onEditTiming;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      icon: Icons.view_agenda_outlined,
      title: 'Composition',
      child: segments.isEmpty
          ? const EmptyState(message: 'No views composed yet')
          : ReorderableListView.builder(
              // The screen scrolls as one column, so the list gives
              // up its own scrolling and only handles reorder drags.
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              // The explicit handle drags immediately; the default
              // mobile handle only starts a drag after a long
              // press.
              buildDefaultDragHandles: false,
              itemCount: segments.length,
              onReorderItem: onReorder,
              itemBuilder: (context, index) {
                final segment = segments[index];
                final timing = segment.timingLabel();

                return ListTile(
                  key: ValueKey<int>(index),
                  contentPadding: EdgeInsets.zero,
                  leading: ReorderableDragStartListener(
                    index: index,
                    child: const Icon(Icons.drag_handle),
                  ),
                  title: Text(segment.view),
                  subtitle: timing == null ? null : Text(timing),
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      IconButton(
                        icon: const Icon(Icons.timer_outlined),
                        tooltip: 'Edit ${segment.view} timing',
                        onPressed: () => onEditTiming(index),
                      ),
                      IconButton(
                        icon: const Icon(Icons.close),
                        tooltip: 'Remove ${segment.view}',
                        onPressed: () => onRemove(index),
                      ),
                    ],
                  ),
                );
              },
            ),
    );
  }
}

/// The server's maximum composition size (its timeline max order):
/// a preset must compose between 1 and this many views.
const int _maxCompositionSize = 20;

/// The server's preset name rule, mirrored for the local gate: the
/// server lower-cases and trims before matching, so the check here
/// does the same and accepts upper-case names it would normalize.
final RegExp _presetNamePattern = RegExp(r'^[a-z0-9][a-z0-9-]{0,31}$');
