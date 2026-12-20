import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';
import 'package:visibility_detector/visibility_detector.dart';

import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/view_groups.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/segment_timing_dialog.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The preset builder: a full route pushed from the board window
/// that composes a preset from the server's full view catalog —
/// including the calendar views — with drag-to-reorder, per-segment
/// timing, and per-segment removal. A preview-calendar choice (no
/// calendar plus the server's calendars, defaulting to none) applies
/// only to the calendar views' preview URLs, appended as the render's
/// calendar parameter; a failed calendar listing keeps the choice at
/// none and the calendar previews render the no-content state.
/// Creating opens it empty; editing opens it prefilled with the
/// stored preset's parsed segments. Saving is acknowledge-based: the
/// screen pops once the server acknowledges the create or update, and
/// keeps the composition on failure with the error shown inline.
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

  /// The server's calendars, offered as preview-calendar choices;
  /// empty while the listing loads or after it failed.
  List<CalendarInfo> _calendars = const [];

  /// The chosen preview-calendar id; null is no calendar, the
  /// default, leaving the calendar views' previews on the server's
  /// no-content state.
  String? _previewCalendarId;

  /// A local save-gate explanation, shown inline: the composition or
  /// name the server would refuse, refused here without a request.
  String? _saveError;

  bool get _isEditing => widget.presetName != null;

  @override
  void initState() {
    super.initState();

    _nameController.text = widget.presetName ?? '';

    // The listing read needs the inherited providers, so it starts
    // after the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadCalendars());

    if (_isEditing) {
      _prefillFromStoredPreset();
    }
  }

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }

  /// Loads the preview-calendar listing. A failure keeps the choice
  /// at no calendar: the calendar views' previews simply render the
  /// no-content state.
  Future<void> _loadCalendars() async {
    try {
      final calendars = await context.read<CalendarApi>().listCalendars();
      if (!mounted) return;
      setState(() => _calendars = calendars);
    } catch (_) {
      // The choice stays at no calendar; nothing to explain — the
      // previews degrade on their own.
    }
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

  /// The preview URLs with the chosen calendar appended to the
  /// calendar views' URLs as the render's calendar parameter; the
  /// other views' URLs pass through unchanged.
  Map<String, String> _previewUrlsWithCalendar(
    Map<String, String> viewPreviews,
  ) {
    final calendarId = _previewCalendarId;
    if (calendarId == null) return viewPreviews;

    return {
      for (final entry in viewPreviews.entries)
        entry.key: isCalendarView(entry.key)
            ? _withCalendarParameter(entry.value, calendarId)
            : entry.value,
    };
  }

  String _withCalendarParameter(String url, String calendarId) {
    final uri = Uri.parse(url);
    return uri
        .replace(
          queryParameters: {...uri.queryParameters, 'calendar': calendarId},
        )
        .toString();
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<BoardController>();
    final timeline = controller.timeline;
    final viewPreviews = _previewUrlsWithCalendar(controller.viewPreviews);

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
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                child: SectionCard(
                  icon: Icons.event_outlined,
                  title: 'Calendar previews',
                  child: DropdownButtonFormField<String>(
                    initialValue: _previewCalendarId,
                    decoration: const InputDecoration(
                      labelText: 'Preview calendar',
                    ),
                    items: [
                      // The null entry is the default choice: the
                      // calendar views' previews render the server's
                      // no-content state.
                      const DropdownMenuItem<String>(
                        value: null,
                        child: Text('No calendar'),
                      ),
                      for (final calendar in _calendars)
                        DropdownMenuItem<String>(
                          value: calendar.id,
                          child: Text(calendar.name),
                        ),
                    ],
                    onChanged: (calendarId) {
                      setState(() => _previewCalendarId = calendarId);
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
                    viewPreviews: viewPreviews,
                    onAdd: _addView,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _CompositionSection(
                    segments: _segments,
                    viewPreviews: viewPreviews,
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
    required this.viewPreviews,
    required this.onAdd,
  });

  /// Every view name the server knows how to render.
  final List<String> availableViews;

  /// Each offered view's preview URL, keyed by view name.
  final Map<String, String> viewPreviews;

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
                leading: _ViewPreview(
                  url: viewPreviews[view],
                  width: 96,
                  height: 54,
                ),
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
    required this.viewPreviews,
    required this.onReorder,
    required this.onRemove,
    required this.onEditTiming,
  });

  final List<BoardPresetSegment> segments;

  /// Each view's preview URL, keyed by view name; composed segments
  /// look their preview up the same way the catalog does.
  final Map<String, String> viewPreviews;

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
                  leading: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      ReorderableDragStartListener(
                        index: index,
                        child: const Icon(Icons.drag_handle),
                      ),
                      const SizedBox(width: 10),
                      _ViewPreview(
                        url: viewPreviews[segment.view],
                        width: 64,
                        height: 36,
                      ),
                    ],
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

/// A view's live board-panel preview: the server's single-panel
/// render of the view, fetched only once the tile scrolls into view
/// so opening the builder does not fire every panel at once. A view
/// with no preview URL, or one whose render fails to load, degrades
/// to a neutral placeholder — the tile keeps its name and actions
/// and the view stays composable. A loaded preview expands
/// full-screen on tap; a placeholder does not expand.
class _ViewPreview extends StatefulWidget {
  const _ViewPreview({
    required this.url,
    required this.width,
    required this.height,
  });

  /// The view's preview URL, null when the server offers none.
  final String? url;

  final double width;
  final double height;

  @override
  State<_ViewPreview> createState() => _ViewPreviewState();
}

class _ViewPreviewState extends State<_ViewPreview> {
  /// Stable across rebuilds so the visibility registry keeps
  /// tracking this tile rather than a fresh entry each frame.
  final UniqueKey _visibilityKey = UniqueKey();

  /// Whether the fetch has started; set the first time the tile is
  /// on screen and never unset, so a scrolled-past preview stays
  /// loaded.
  bool _fetchStarted = false;

  /// Whether the render finished loading and whether it failed —
  /// only a loaded preview expands on tap; a failing one keeps its
  /// placeholder and stays inert.
  bool _loaded = false;
  bool _failed = false;

  @override
  Widget build(BuildContext context) {
    final url = widget.url;

    if (url == null) return _placeholder(context);

    return VisibilityDetector(
      key: _visibilityKey,
      onVisibilityChanged: (info) {
        if (!_fetchStarted && info.visibleFraction > 0) {
          setState(() => _fetchStarted = true);
        }
      },
      child: _fetchStarted ? _previewImage(url) : _placeholder(context),
    );
  }

  Widget _previewImage(String url) {
    return ClipRRect(
      borderRadius: BorderRadius.circular(8),
      child: GestureDetector(
        onTap: _loaded && !_failed
            ? () => showExpandablePreview(context, url: url)
            : null,
        child: Image.network(
          url,
          width: widget.width,
          height: widget.height,
          fit: BoxFit.cover,
          frameBuilder: (context, child, frame, wasSynchronouslyLoaded) {
            if (frame != null) _markLoaded();
            return child;
          },
          // A render the media server cannot serve — an unconfigured
          // upstream, for example — leaves the neutral placeholder
          // instead of an error.
          errorBuilder: (context, error, stackTrace) {
            _markFailed();
            return _placeholder(context);
          },
        ),
      ),
    );
  }

  /// Records a finished load after the frame, so the tile rebuilds
  /// with its tap-to-expand enabled; the image callbacks run during
  /// build, so the state change waits for the frame to end.
  void _markLoaded() {
    if (_loaded) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) setState(() => _loaded = true);
    });
  }

  /// Records a failed load the same way, so the tile rebuilds with
  /// its tap-to-expand disabled.
  void _markFailed() {
    if (_failed) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) setState(() => _failed = true);
    });
  }

  Widget _placeholder(BuildContext context) {
    final theme = Theme.of(context);

    return ColoredBox(
      color: theme.colorScheme.surfaceContainerHighest,
      child: SizedBox(
        width: widget.width,
        height: widget.height,
        child: Center(
          child: Icon(
            Icons.image_outlined,
            size: 18,
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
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
