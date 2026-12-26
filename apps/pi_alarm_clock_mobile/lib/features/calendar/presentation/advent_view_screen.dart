import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/advent_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart'
    show pickDeviceImage, PickedImage;
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/video_render_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The name a media reference resolves to: the library item's name,
/// or a fallback when the item is no longer in the listing.
String mediaItemName(MediaController media, String? mediaId) {
  if (mediaId == null) return '';

  for (final item in media.items) {
    if (item.id == mediaId) return item.name;
  }

  return 'Unknown image';
}

/// The library item a media reference resolves to, or null when the
/// item is no longer in the listing — the thumbnail renders only for
/// items the library still serves a URL for.
MediaItem? mediaItem(MediaController media, String? mediaId) {
  if (mediaId == null) return null;

  for (final item in media.items) {
    if (item.id == mediaId) return item;
  }

  return null;
}

/// A row's media thumbnail: the item's preview image served from
/// the media server, and a tap on it expands the item's original in
/// the shared full-size preview.
class _MediaThumbnail extends StatelessWidget {
  const _MediaThumbnail({required this.item});

  final MediaItem item;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return GestureDetector(
      onTap: () => showExpandablePreview(context, url: item.url),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(8),
        child: ColoredBox(
          color: theme.colorScheme.surfaceContainerHighest,
          child: SizedBox(
            width: 40,
            height: 40,
            child: Image.network(
              item.previewUrl,
              fit: BoxFit.cover,
              // A thumbnail the media server cannot serve leaves the
              // placeholder instead of blank space.
              errorBuilder: (context, error, stackTrace) =>
                  const Center(child: Icon(Icons.image_outlined)),
            ),
          ),
        ),
      ),
    );
  }
}

/// The day's resolved image at preview size: a full-width card
/// large enough to read at first render, unlike the list thumbnail
/// the ledger and proposal rows use. A tap expands the item's
/// original in the shared full-size preview.
class _ResolvedImageCard extends StatelessWidget {
  const _ResolvedImageCard({required this.item});

  final MediaItem item;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return GestureDetector(
      onTap: () => showExpandablePreview(context, url: item.url),
      child: Card(
        clipBehavior: Clip.antiAlias,
        margin: EdgeInsets.zero,
        child: ColoredBox(
          color: theme.colorScheme.surfaceContainerHighest,
          child: AspectRatio(
            aspectRatio: 16 / 9,
            child: Image.network(
              item.previewUrl,
              fit: BoxFit.cover,
              // An image the media server cannot serve leaves the
              // card's placeholder instead of blank space.
              errorBuilder: (context, error, stackTrace) =>
                  const Center(child: Icon(Icons.image_outlined, size: 48)),
            ),
          ),
        ),
      ),
    );
  }
}

/// The per-date view for one calendar: the day browser and the
/// entry editor render for every calendar, and the advent ceremony
/// — the assignment ledger and the seasonal video render — renders
/// only for a calendar the listing acknowledges as advent type.
/// Every content call is scoped to the addressed calendar. The
/// image fields pick a media item from the library, with an inline
/// upload in the picker; nothing is typed as a filename. The state
/// comes from the [AdventController]; the screen only renders what
/// the server acknowledged.
class AdventViewScreen extends StatefulWidget {
  const AdventViewScreen({super.key, this.pickImage, this.calendarType});

  /// Overrides the device gallery pick so tests can upload without
  /// the platform picker; null uses [pickDeviceImage].
  final Future<PickedImage?> Function()? pickImage;

  /// The addressed calendar's type as the listing acknowledges it;
  /// the advent ceremony renders only when this is `advent`, so an
  /// unknown or missing type never offers it.
  final String? calendarType;

  @override
  State<AdventViewScreen> createState() => _AdventViewScreenState();
}

class _AdventViewScreenState extends State<AdventViewScreen>
    with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame. The load also adopts a
    // render that is still in flight, and the media library feeds
    // the picker and the ledger's media names.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<AdventController>().load();
      context.read<MediaController>().load();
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
    final controller = context.read<AdventController>();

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
    final controller = context.watch<AdventController>();
    final media = context.watch<MediaController>();
    final day = controller.day;
    final isAdvent = widget.calendarType == 'advent';

    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              PageHeader(
                title: 'Advent',
                leading: IconButton(
                  icon: const Icon(Icons.arrow_back),
                  tooltip: 'Back',
                  onPressed: () => context.pop(),
                ),
              ),
              if (controller.error != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(controller.error!),
                    onRetry: controller.load,
                    onDismiss: controller.dismissError,
                  ),
                ),
              if (controller.actionError != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(controller.actionError!),
                    onDismiss: controller.dismissActionError,
                  ),
                ),
              if (media.error != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(media.error!),
                    onRetry: media.load,
                    onDismiss: media.dismissError,
                  ),
                ),
              if (day == null)
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
                  child: controller.isLoading
                      ? const LoadingIndicator(message: 'Loading calendar')
                      : const EmptyState(message: 'Nothing to display yet'),
                )
              else ...[
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _DaySection(
                    day: day,
                    media: media,
                    onBrowse: controller.selectDate,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _EntrySection(
                    day: day,
                    onSubmitEntry: () => _editEntry(day.date),
                    onDeleteEntry: () => _confirmDeleteEntry(day.date),
                  ),
                ),
                if (isAdvent)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                    child: _AssignmentsSection(
                      media: media,
                      assignments: controller.assignments,
                      proposal: controller.proposal,
                      onGenerate: controller.proposeAssignments,
                      onApply: _applyProposal,
                      onDiscard: controller.discardProposal,
                      onPickMedia: _pickMedia,
                      onAssign: _assign,
                    ),
                  ),
              ],
              if (isAdvent)
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 24),
                  child: VideoRenderSection(
                    panel: controller.videoPanel,
                    date: controller.videoDate,
                    status: controller.videoStatus,
                    error: controller.videoError,
                    casting: controller.isCasting,
                    onPanelChanged: controller.selectVideoPanel,
                    onDateChanged: controller.selectVideoDate,
                    onRender: controller.renderVideo,
                    onCast: _castVideo,
                    onDismissError: controller.dismissVideoError,
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }

  /// Confirms deleting the entry pinned for [date] and dispatches
  /// only when the confirmation is given; the acknowledged delete is
  /// confirmed by a transient message.
  Future<void> _confirmDeleteEntry(String date) async {
    final controller = context.read<AdventController>();

    final confirmed = await confirmDestructive(context, 'the entry for $date');
    if (!confirmed) return;

    if (await controller.deleteEntry(date) && mounted) {
      showSuccessSnack(context, 'Entry deleted');
    }
  }

  /// Edits the selected date's entry through a dialog and dispatches
  /// the values the dialog acknowledged; the acknowledged edit is
  /// confirmed by a transient message.
  Future<void> _editEntry(String date) async {
    final controller = context.read<AdventController>();

    final values = await showDialog<_EntryValues>(
      context: context,
      builder: (dialogContext) => _EditEntryDialog(onPickMedia: _pickMedia),
    );

    if (values == null) return;

    final saved = await controller.setEntry(
      date,
      message: values.message,
      mediaId: values.mediaItem?.id,
    );

    if (saved && mounted) {
      showSuccessSnack(context, 'Entry saved');
    }
  }

  /// Casts the picked target's finished clip and confirms the
  /// acknowledged cast; a refusal settles as the section's inline
  /// error, explaining the not-ready reason.
  Future<void> _castVideo() async {
    final controller = context.read<AdventController>();

    final cast = await controller.castVideo();

    if (cast && mounted) {
      showSuccessSnack(context, 'Clip cast to Chromecast');
    }
  }

  /// Applies the previewed proposal and confirms the acknowledged
  /// merged ledger.
  Future<void> _applyProposal() async {
    final controller = context.read<AdventController>();

    final applied = await controller.applyProposal();

    if (applied && mounted) {
      showSuccessSnack(context, 'Assignment updated');
    }
  }

  /// Assigns the picked media item to [date] and confirms the
  /// acknowledged assignment.
  Future<void> _assign(String date, String mediaId) async {
    final controller = context.read<AdventController>();

    final assigned = await controller.assign(date, mediaId);

    if (assigned && mounted) {
      showSuccessSnack(context, 'Assignment updated');
    }
  }

  /// Opens the media library picker and answers with the picked
  /// item, or null when the picker was dismissed; the upload lives
  /// in the picker itself.
  Future<MediaItem?> _pickMedia() {
    return showModalBottomSheet<MediaItem>(
      context: context,
      // Root navigator so the sheet presents above the set-entry
      // dialog, which showDialog pushes on the root navigator; on the
      // shell's nested navigator it would render underneath it.
      useRootNavigator: true,
      showDragHandle: true,
      builder: (sheetContext) =>
          _LibraryPickerSheet(pickImage: widget.pickImage),
    );
  }
}

/// Wraps an inline error line with the screen's standard padding.
class _InlineErrorPadding extends StatelessWidget {
  const _InlineErrorPadding({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
      child: child,
    );
  }
}

/// The day view for the selected date: a date picker that dispatches
/// [onBrowse] with the picked date, and the day the server
/// acknowledged for it. The screen never guesses the day's content —
/// everything rendered here comes from the last acknowledged day
/// view, with media references resolved to library names.
class _DaySection extends StatelessWidget {
  const _DaySection({
    required this.day,
    required this.media,
    required this.onBrowse,
  });

  /// The acknowledged day view for the selected date.
  final CalendarDayStatus day;

  final MediaController media;

  final ValueChanged<String> onBrowse;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    // The pinned entry wins over the assignment; the day view names
    // both, so the entry's media link is the one the board shows.
    // The would-draw is the last resort, marked as not yet recorded.
    final wouldDraw = day.wouldDraw;
    final isWouldDraw =
        wouldDraw != null && day.entry == null && day.assignment == null;
    final mediaId = isWouldDraw
        ? wouldDraw.mediaId
        : day.entry?.mediaId ?? day.assignment?.mediaId;
    final resolved = mediaItem(media, mediaId);
    final message = day.entry?.message;

    return SectionCard(
      icon: Icons.event_outlined,
      title: 'Day',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          DateField(
            date: DateTime.parse(day.date),
            onPicked: (picked) => onBrowse(formatCalendarDate(picked)),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(child: Text(day.date, style: theme.textTheme.bodyLarge)),
              if (day.entry != null)
                Text(
                  'Pinned',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                )
              else if (day.assignment != null)
                Text(
                  'Assigned',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
            ],
          ),
          if (!day.available)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                'This date is not part of the calendar',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            )
          else if (day.entry == null && day.assignment == null)
            if (isWouldDraw) ...[
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'Would draw (not recorded yet)',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
              if (resolved != null) ...[
                const SizedBox(height: 8),
                _ResolvedImageCard(item: resolved),
              ],
            ] else
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'Nothing shows on this date',
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              )
          else ...[
            if (resolved != null) ...[
              _ResolvedImageCard(item: resolved),
              const SizedBox(height: 8),
            ],
            if (mediaId != null)
              Text(
                mediaItemName(media, mediaId),
                style: theme.textTheme.bodyMedium,
              ),
            if (message != null && message.isNotEmpty)
              Text(message, style: theme.textTheme.bodyMedium),
          ],
        ],
      ),
    );
  }
}

/// The pinned entry for the selected date, with actions to set (or
/// re-pin) it and to delete it. The day section already shows the
/// entry's content, so this section only states the pin status and
/// dispatches the actions through the screen.
class _EntrySection extends StatelessWidget {
  const _EntrySection({
    required this.day,
    required this.onSubmitEntry,
    required this.onDeleteEntry,
  });

  /// The acknowledged day view for the selected date.
  final CalendarDayStatus day;

  final VoidCallback onSubmitEntry;
  final VoidCallback onDeleteEntry;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return SectionCard(
      icon: Icons.push_pin_outlined,
      title: 'Entry',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            day.entry != null
                ? 'Pinned entry for ${day.date}'
                : 'No entry pinned for ${day.date}',
            style: theme.textTheme.bodyMedium?.copyWith(
              color: day.entry != null
                  ? null
                  : theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            children: [
              FilledButton(
                onPressed: onSubmitEntry,
                child: Text(day.entry != null ? 'Re-pin entry' : 'Set entry'),
              ),
              if (day.entry != null)
                TextButton(
                  onPressed: onDeleteEntry,
                  child: const Text('Delete entry'),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// The values the entry-edit dialog acknowledged: the entry's
/// message and the library item it shows (null for a message-only
/// entry).
class _EntryValues {
  const _EntryValues({required this.message, this.mediaItem});

  final String message;
  final MediaItem? mediaItem;
}

/// The dialog setting the selected date's entry. The image field is
/// a media picker over the library, so an entry names a library item
/// or nothing at all — never a typed filename. An entry with neither
/// a message nor an image keeps the dialog open.
class _EditEntryDialog extends StatefulWidget {
  const _EditEntryDialog({required this.onPickMedia});

  /// Opens the media library picker and answers with the picked
  /// item, or null when it was dismissed.
  final Future<MediaItem?> Function() onPickMedia;

  @override
  State<_EditEntryDialog> createState() => _EditEntryDialogState();
}

class _EditEntryDialogState extends State<_EditEntryDialog> {
  final TextEditingController _messageController = TextEditingController();

  /// The library item the entry shows; null keeps it message-only.
  MediaItem? _picked;

  @override
  void dispose() {
    _messageController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final picked = _picked;

    return AlertDialog(
      title: const Text('Entry'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            controller: _messageController,
            decoration: const InputDecoration(labelText: 'Message'),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(
                child: Text(
                  picked?.name ?? 'No image picked',
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: picked == null
                        ? theme.colorScheme.onSurfaceVariant
                        : null,
                  ),
                ),
              ),
              const SizedBox(width: 12),
              OutlinedButton(onPressed: _pick, child: const Text('Pick image')),
              if (picked != null)
                IconButton(
                  tooltip: 'Clear image',
                  icon: const Icon(Icons.close),
                  onPressed: () => setState(() => _picked = null),
                ),
            ],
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

  Future<void> _pick() async {
    final picked = await widget.onPickMedia();
    if (picked == null || !mounted) return;

    setState(() => _picked = picked);
  }

  void _save() {
    final message = _messageController.text.trim();

    if (message.isEmpty && _picked == null) return;

    Navigator.pop(context, _EntryValues(message: message, mediaItem: _picked));
  }
}

/// The calendar's date-to-media ledger plus a per-date assignment
/// row: a date picked from a date picker, a media item picked from
/// the library, and the Assign button. The rendered ledger is the
/// controller's acknowledged one — assigning dispatches and the list
/// settles on the ledger the server answers with. The random
/// proposal is pure preview state behind the explicit generate
/// button: nothing is recorded until it is applied.
class _AssignmentsSection extends StatefulWidget {
  const _AssignmentsSection({
    required this.media,
    required this.assignments,
    required this.proposal,
    required this.onGenerate,
    required this.onApply,
    required this.onDiscard,
    required this.onPickMedia,
    required this.onAssign,
  });

  final MediaController media;

  /// The acknowledged ledger.
  final List<CalendarAssignment> assignments;

  /// The random proposal awaiting apply or discard, null when none
  /// was generated or it was discarded.
  final List<CalendarAssignment>? proposal;

  /// Fetches the random proposal; the proposal lands as preview
  /// state and records nothing.
  final Future<bool> Function() onGenerate;

  /// Merges the proposal onto the ledger and saves it.
  final Future<void> Function() onApply;

  /// Clears the proposal preview, leaving the ledger untouched.
  final VoidCallback onDiscard;

  /// Opens the media library picker and answers with the picked
  /// item, or null when it was dismissed.
  final Future<MediaItem?> Function() onPickMedia;

  final void Function(String date, String mediaId) onAssign;

  @override
  State<_AssignmentsSection> createState() => _AssignmentsSectionState();
}

class _AssignmentsSectionState extends State<_AssignmentsSection> {
  DateTime? _selectedDate;

  /// The library item the row assigns; null dispatches nothing.
  MediaItem? _picked;

  @override
  Widget build(BuildContext context) {
    final picked = _picked;

    return SectionCard(
      icon: Icons.auto_awesome_outlined,
      title: 'Advent assignments',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: DateField(
                  date: _selectedDate,
                  onPicked: (picked) => setState(() => _selectedDate = picked),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: OutlinedButton(
                  onPressed: _pick,
                  child: Text(picked?.name ?? 'Pick image'),
                ),
              ),
              const SizedBox(width: 12),
              FilledButton(onPressed: _assign, child: const Text('Assign')),
            ],
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              onPressed: widget.onGenerate,
              icon: const Icon(Icons.shuffle_outlined),
              label: const Text('Generate random'),
            ),
          ),
          if (widget.proposal != null) ...[
            const SizedBox(height: 12),
            _ProposalPreview(
              media: widget.media,
              assignments: widget.assignments,
              proposal: widget.proposal!,
              onApply: widget.onApply,
              onDiscard: widget.onDiscard,
            ),
          ],
          if (widget.assignments.isEmpty)
            const EmptyState(message: 'No advent assignments yet')
          else
            for (final assignment in widget.assignments)
              Padding(
                padding: const EdgeInsets.only(top: 12),
                child: _LedgerRow(media: widget.media, assignment: assignment),
              ),
        ],
      ),
    );
  }

  Future<void> _pick() async {
    final picked = await widget.onPickMedia();
    if (picked == null || !mounted) return;

    setState(() => _picked = picked);
  }

  void _assign() {
    final date = _selectedDate;
    final picked = _picked;

    if (date == null || picked == null) return;

    setState(() {
      _selectedDate = null;
      _picked = null;
    });
    widget.onAssign(formatCalendarDate(date), picked.id);
  }
}

/// The random proposal previewed against the recorded ledger: every
/// proposed date with its item's thumbnail, the dates it would
/// change distinguished from the recorded assignments, and the
/// apply/discard actions. The ledger underneath stays untouched
/// until the proposal is applied.
class _ProposalPreview extends StatelessWidget {
  const _ProposalPreview({
    required this.media,
    required this.assignments,
    required this.proposal,
    required this.onApply,
    required this.onDiscard,
  });

  final MediaController media;

  /// The recorded ledger the proposal is previewed against.
  final List<CalendarAssignment> assignments;

  /// The proposed mapping, in the server's order.
  final List<CalendarAssignment> proposal;

  final Future<void> Function() onApply;
  final VoidCallback onDiscard;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final recorded = <String, String>{
      for (final assignment in assignments) assignment.date: assignment.mediaId,
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Proposed assignments — not recorded yet',
          style: theme.textTheme.titleSmall,
        ),
        for (final assignment in proposal)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: _ProposalRow(
              media: media,
              assignment: assignment,
              recordedMediaId: recorded[assignment.date],
            ),
          ),
        const SizedBox(height: 8),
        Row(
          children: [
            FilledButton(onPressed: onApply, child: const Text('Apply')),
            const SizedBox(width: 12),
            TextButton(onPressed: onDiscard, child: const Text('Discard')),
          ],
        ),
      ],
    );
  }
}

/// One proposed assignment: its date, item name, and thumbnail, with
/// a marker distinguishing it from the recorded ledger — a date it
/// would reassign reads "Would change", an unrecorded date reads
/// "New", and a date matching the ledger reads unmarked.
class _ProposalRow extends StatelessWidget {
  const _ProposalRow({
    required this.media,
    required this.assignment,
    required this.recordedMediaId,
  });

  final MediaController media;
  final CalendarAssignment assignment;

  /// The ledger's media ID for the proposed date, null when the
  /// date carries no recorded assignment.
  final String? recordedMediaId;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final item = mediaItem(media, assignment.mediaId);
    final marker = recordedMediaId == null
        ? 'New'
        : recordedMediaId == assignment.mediaId
        ? null
        : 'Would change';

    return Row(
      children: [
        if (item != null) ...[
          _MediaThumbnail(item: item),
          const SizedBox(width: 12),
        ],
        Expanded(
          child: Text(assignment.date, style: theme.textTheme.bodyMedium),
        ),
        Expanded(
          child: Text(
            mediaItemName(media, assignment.mediaId),
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ),
        if (marker != null)
          Text(
            marker,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.primary,
            ),
          ),
      ],
    );
  }
}

/// One recorded assignment: its date and media name, with the
/// item's thumbnail next to the date when the library still serves
/// the item.
class _LedgerRow extends StatelessWidget {
  const _LedgerRow({required this.media, required this.assignment});

  final MediaController media;
  final CalendarAssignment assignment;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final item = mediaItem(media, assignment.mediaId);

    return Row(
      children: [
        if (item != null) ...[
          _MediaThumbnail(item: item),
          const SizedBox(width: 12),
        ],
        Expanded(
          child: Text(assignment.date, style: theme.textTheme.bodyMedium),
        ),
        Expanded(
          child: Text(
            mediaItemName(media, assignment.mediaId),
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ),
      ],
    );
  }
}

/// The media library picker: every item with its name and
/// thumbnail — the thumbnail's tap expands the original in the
/// shared full-size preview, the row's tap picks the item — plus an
/// inline upload that adopts the acknowledged item into the
/// listing; a refusal is explained here, in the sheet, while the
/// picker is open.
class _LibraryPickerSheet extends StatefulWidget {
  const _LibraryPickerSheet({this.pickImage});

  /// Overrides the device gallery pick so tests can upload without
  /// the platform picker; null uses [pickDeviceImage].
  final Future<PickedImage?> Function()? pickImage;

  @override
  State<_LibraryPickerSheet> createState() => _LibraryPickerSheetState();
}

class _LibraryPickerSheetState extends State<_LibraryPickerSheet> {
  Future<void> _upload() async {
    final media = context.read<MediaController>();

    final picked = await (widget.pickImage ?? pickDeviceImage)();
    if (picked == null) return;

    await media.upload(filename: picked.filename, bytes: picked.bytes);
  }

  @override
  Widget build(BuildContext context) {
    final media = context.watch<MediaController>();
    final theme = Theme.of(context);
    final items = media.items;

    return SafeArea(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 4, 20, 8),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    'Pick an image',
                    style: theme.textTheme.titleMedium,
                  ),
                ),
                OutlinedButton.icon(
                  onPressed: _upload,
                  icon: const Icon(Icons.add_a_photo_outlined),
                  label: const Text('Upload'),
                ),
              ],
            ),
          ),
          if (media.actionError != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 8),
              child: InlineError(
                message: userMessage(media.actionError!),
                onDismiss: media.dismissActionError,
              ),
            ),
          Flexible(
            child: items.isEmpty
                ? const EmptyState(message: 'No images yet — upload one first')
                : ListView.builder(
                    shrinkWrap: true,
                    itemCount: items.length,
                    itemBuilder: (context, index) {
                      final item = items[index];

                      return ListTile(
                        leading: _MediaThumbnail(item: item),
                        title: Text(item.name),
                        onTap: () => Navigator.pop(context, item),
                      );
                    },
                  ),
          ),
          const SizedBox(height: 8),
        ],
      ),
    );
  }
}
