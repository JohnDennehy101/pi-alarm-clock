import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart'
    show PickedImage, pickDeviceImage;
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The date in the YYYY-MM-DD form the server stores ranges in.
String _isoDate(DateTime date) {
  String two(int value) => value.toString().padLeft(2, '0');

  return '${date.year.toString().padLeft(4, '0')}-${two(date.month)}-'
      '${two(date.day)}';
}

/// The calendar builder: a full route pushed from the calendar list
/// that composes a new calendar, or — opened with a stored
/// calendar's id — edits it, prefilled with the stored name, type,
/// range, and pool. The target content is a pool picked from the
/// media library, with an inline upload, drag-to-reorder, and per-item
/// removal. A local save gate mirrors the server's refusals — an
/// empty name, an unchosen type, an inverted range, an empty pool —
/// explained without a request. Saving is acknowledge-based: the screen pops once the
/// server acknowledges the create or update, and keeps the
/// composition on failure with the error shown inline.
class CalendarBuilderScreen extends StatefulWidget {
  const CalendarBuilderScreen({super.key, this.calendarId, this.pickImage});

  /// The stored calendar's id when editing; null composes a new
  /// calendar.
  final String? calendarId;

  /// Overrides the device gallery pick so tests can upload without
  /// the platform picker; null uses [pickDeviceImage].
  final Future<PickedImage?> Function()? pickImage;

  @override
  State<CalendarBuilderScreen> createState() => _CalendarBuilderScreenState();
}

class _CalendarBuilderScreenState extends State<CalendarBuilderScreen> {
  final TextEditingController _nameController = TextEditingController();

  /// The chosen calendar type; null until the selector picks one, so
  /// a new calendar saves only after an explicit choice and the edit
  /// variant prefills the stored type.
  String? _type;

  /// The inclusive range; both dates default to today, so an inverted
  /// range only reaches the save gate through a picker choice.
  DateTime _startDate = DateTime.now();
  DateTime _endDate = DateTime.now();

  /// The pool as media items, in the order the server will store.
  List<MediaItem> _pool = const [];

  /// A local save-gate explanation, shown inline: the composition
  /// the server would refuse, refused here without a request.
  String? _saveError;

  /// The edit variant's prefill failure, shown inline with a retry;
  /// null until a prefill has run or failed.
  Object? _loadError;

  /// Whether the edit variant's prefill has settled, so the screen
  /// shows the loading state instead of half-prefilled fields.
  bool _prefilled = false;

  bool get _isEditing => widget.calendarId != null;

  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame. The edit variant's prefill
    // loads the media library itself before resolving the pool.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (_isEditing) {
        _prefillFromStoredCalendar();
      } else {
        context.read<MediaController>().load();
      }
    });
  }

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }

  /// Loads the media library and the stored calendar, prefilled from
  /// the single-calendar read (the listing carries only content
  /// counts). A failed read explains inline with a retry; a failed
  /// library load surfaces through the media controller's own error.
  Future<void> _prefillFromStoredCalendar() async {
    final media = context.read<MediaController>();

    await media.load();
    if (!mounted) return;

    try {
      final calendar = await context.read<CalendarController>().fetchCalendar(
        widget.calendarId!,
      );
      if (!mounted) return;

      setState(() {
        _nameController.text = calendar.name;
        _type = calendar.type;
        _startDate = DateTime.parse(calendar.startDate);
        _endDate = DateTime.parse(calendar.endDate);
        _pool = [
          for (final mediaId in calendar.pool)
            for (final item in media.items)
              if (item.id == mediaId) item,
        ];
        _prefilled = true;
      });
    } catch (error) {
      if (!mounted) return;

      setState(() {
        _loadError = error;
        _prefilled = true;
      });
    }
  }

  /// Opens the media library picker; every toggle reports the full
  /// selected order, which the pool then adopts.
  Future<void> _openLibraryPicker() async {
    await showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (context) => _LibraryPickerSheet(
        initialPool: [for (final item in _pool) item.id],
        onChanged: _applyPoolSelection,
      ),
    );
  }

  /// Adopts the picker's selection as the pool, resolving each id
  /// against the loaded library and keeping the selected order.
  void _applyPoolSelection(List<String> mediaIds) {
    final items = context.read<MediaController>().items;

    setState(() {
      _pool = [
        for (final mediaId in mediaIds)
          for (final item in items)
            if (item.id == mediaId) item,
      ];
      _saveError = null;
    });
  }

  /// Picks an image from the device, uploads it, and adopts the
  /// acknowledged item into the pool; a refusal keeps the pool and
  /// explains inline through the media controller.
  Future<void> _uploadImage() async {
    final media = context.read<MediaController>();

    final picked = await (widget.pickImage ?? pickDeviceImage)();
    if (picked == null) return;

    final uploaded = await media.upload(
      filename: picked.filename,
      bytes: picked.bytes,
    );
    if (uploaded == null || !mounted) return;

    setState(() {
      _pool = [..._pool.where((item) => item.id != uploaded.id), uploaded];
      _saveError = null;
    });
  }

  /// Picks one end of the range; canceling keeps the current date.
  Future<void> _pickDate({required bool isStart}) async {
    final picked = await showDatePicker(
      context: context,
      initialDate: isStart ? _startDate : _endDate,
      firstDate: DateTime(2000),
      lastDate: DateTime(2100),
    );
    if (picked == null || !mounted) return;

    setState(() {
      if (isStart) {
        _startDate = picked;
      } else {
        _endDate = picked;
      }
      _saveError = null;
    });
  }

  /// Moves a pool item to [newIndex], which the reorder list already
  /// adjusts for the removed item, so a plain remove-then-insert
  /// lands it where the drag dropped it.
  void _reorder(int oldIndex, int newIndex) {
    setState(() {
      final pool = [..._pool];
      pool.insert(newIndex, pool.removeAt(oldIndex));
      _pool = pool;
      _saveError = null;
    });
  }

  void _removePoolItem(int index) {
    setState(() {
      _pool = [..._pool]..removeAt(index);
      _saveError = null;
    });
  }

  /// The local save gate: null when the save can dispatch, otherwise
  /// the explanation mirroring the server's refusals, so an empty
  /// name, an inverted range, or an empty pool never reaches the
  /// server.
  String? _saveValidationError({required String name}) {
    if (name.isEmpty) {
      return 'Name the calendar before saving.';
    }

    if (_type == null) {
      return "Choose the calendar's type before saving.";
    }

    if (_endDate.isBefore(_startDate)) {
      return 'The end date must fall on or after the start date.';
    }

    if (_pool.isEmpty) {
      return 'A calendar needs at least one image in its content pool.';
    }

    return null;
  }

  Future<void> _save() async {
    final controller = context.read<CalendarController>();
    final name = _nameController.text.trim();

    final error = _saveValidationError(name: name);
    if (error != null) {
      setState(() => _saveError = error);
      return;
    }

    setState(() => _saveError = null);

    final draft = CalendarDraft(
      name: name,
      type: _type,
      startDate: _isoDate(_startDate),
      endDate: _isoDate(_endDate),
      pool: [for (final item in _pool) item.id],
    );

    final acknowledged = _isEditing
        ? await controller.updateCalendar(widget.calendarId!, draft)
        : await controller.createCalendar(draft);

    if (!acknowledged || !mounted) return;

    showSuccessSnack(
      context,
      _isEditing ? 'Calendar updated' : 'Calendar created',
    );
    context.pop();
  }

  /// The type selector: standard or advent, with nothing selected
  /// until the user chooses, so the create variant never saves an
  /// implicit type and the edit variant shows the stored one.
  Widget get _typeSelector {
    return SegmentedButton<String>(
      segments: const [
        ButtonSegment<String>(
          value: 'standard',
          label: Text('Standard'),
          icon: Icon(Icons.wb_sunny_outlined),
        ),
        ButtonSegment<String>(
          value: 'advent',
          label: Text('Advent'),
          icon: Icon(Icons.card_giftcard),
        ),
      ],
      selected: _type == null ? const <String>{} : {_type!},
      emptySelectionAllowed: true,
      showSelectedIcon: false,
      onSelectionChanged: (selection) {
        setState(() {
          // emptySelectionAllowed lets a tap on the chosen segment
          // clear the selection, so the set can arrive empty.
          _type = selection.isEmpty ? null : selection.first;
          _saveError = null;
        });
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<CalendarController>();
    final media = context.watch<MediaController>();

    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              PageHeader(
                title: _isEditing ? 'Edit calendar' : 'New calendar',
                subtitle: _isEditing
                    ? 'Change the type, name, range, and content pool'
                    : 'Compose a calendar and its content pool',
                leading: IconButton(
                  icon: const Icon(Icons.arrow_back),
                  tooltip: 'Back',
                  onPressed: () => context.pop(),
                ),
              ),
              if (controller.actionError != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(controller.actionError!),
                    onDismiss: controller.dismissActionError,
                  ),
                ),
              if (media.error != null || media.actionError != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(media.actionError ?? media.error!),
                    onRetry: media.load,
                    onDismiss: () {
                      media.dismissError();
                      media.dismissActionError();
                    },
                  ),
                ),
              if (_loadError != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: userMessage(_loadError!),
                    onRetry: _prefillFromStoredCalendar,
                    onDismiss: () => setState(() => _loadError = null),
                  ),
                ),
              if (_saveError != null)
                _InlineErrorPadding(
                  child: InlineError(
                    message: _saveError!,
                    onDismiss: () => setState(() => _saveError = null),
                  ),
                ),
              if (_isEditing && !_prefilled)
                const LoadingIndicator(message: 'Loading calendar')
              else ...[
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: SectionCard(
                    icon: Icons.event_outlined,
                    title: 'Calendar',
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TextField(
                          controller: _nameController,
                          decoration: const InputDecoration(
                            labelText: 'Calendar name',
                          ),
                          onChanged: (_) {
                            if (_saveError != null) {
                              setState(() => _saveError = null);
                            }
                          },
                        ),
                        const SizedBox(height: 16),
                        Text(
                          'Calendar type',
                          style: Theme.of(context).textTheme.bodyMedium,
                        ),
                        const SizedBox(height: 8),
                        _typeSelector,
                      ],
                    ),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _DateRangeSection(
                    startDate: _startDate,
                    endDate: _endDate,
                    onPickStart: () => _pickDate(isStart: true),
                    onPickEnd: () => _pickDate(isStart: false),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                  child: _PoolSection(
                    pool: _pool,
                    onPickFromLibrary: _openLibraryPicker,
                    onUpload: _uploadImage,
                    onReorder: _reorder,
                    onRemove: _removePoolItem,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 4, 20, 24),
                  child: FilledButton(
                    onPressed: _save,
                    child: Text(
                      _isEditing ? 'Save calendar' : 'Create calendar',
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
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

/// The inclusive date range as two picker rows: tapping a row opens
/// the date picker for that end.
class _DateRangeSection extends StatelessWidget {
  const _DateRangeSection({
    required this.startDate,
    required this.endDate,
    required this.onPickStart,
    required this.onPickEnd,
  });

  final DateTime startDate;
  final DateTime endDate;
  final VoidCallback onPickStart;
  final VoidCallback onPickEnd;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      icon: Icons.date_range_outlined,
      title: 'Date range',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _DateRow(label: 'Start date', date: startDate, onTap: onPickStart),
          const Divider(height: 24),
          _DateRow(label: 'End date', date: endDate, onTap: onPickEnd),
        ],
      ),
    );
  }
}

class _DateRow extends StatelessWidget {
  const _DateRow({
    required this.label,
    required this.date,
    required this.onTap,
  });

  final String label;
  final DateTime date;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Row(
          children: [
            Expanded(child: Text(label, style: theme.textTheme.bodyLarge)),
            Text(
              _isoDate(date),
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.primary,
              ),
            ),
          ],
        ),
      ),
    );
  }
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
      onTap: () => showExpandablePreview(context, originalUrl: item.url),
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

/// The target content: the pool picked from the media library, with
/// an inline upload, drag-to-reorder, per-item removal, and each
/// item's thumbnail expanding its original on tap.
class _PoolSection extends StatelessWidget {
  const _PoolSection({
    required this.pool,
    required this.onPickFromLibrary,
    required this.onUpload,
    required this.onReorder,
    required this.onRemove,
  });

  final List<MediaItem> pool;
  final VoidCallback onPickFromLibrary;
  final VoidCallback onUpload;
  final void Function(int oldIndex, int newIndex) onReorder;
  final ValueChanged<int> onRemove;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      icon: Icons.photo_library_outlined,
      title: 'Content pool',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: 8,
            children: [
              OutlinedButton.icon(
                onPressed: onPickFromLibrary,
                icon: const Icon(Icons.add_circle_outline),
                label: const Text('Pick from library'),
              ),
              OutlinedButton.icon(
                onPressed: onUpload,
                icon: const Icon(Icons.add_a_photo_outlined),
                label: const Text('Upload'),
              ),
            ],
          ),
          const SizedBox(height: 12),
          if (pool.isEmpty)
            const EmptyState(message: 'No images in the pool yet')
          else
            ReorderableListView.builder(
              // The screen scrolls as one column, so the list gives
              // up its own scrolling and only handles reorder drags.
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              // The explicit handle drags immediately; the default
              // mobile handle only starts a drag after a long press.
              buildDefaultDragHandles: false,
              itemCount: pool.length,
              onReorderItem: onReorder,
              itemBuilder: (context, index) {
                final item = pool[index];

                return ListTile(
                  key: ValueKey<String>(item.id),
                  contentPadding: EdgeInsets.zero,
                  leading: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      ReorderableDragStartListener(
                        index: index,
                        child: const Icon(Icons.drag_handle),
                      ),
                      const SizedBox(width: 8),
                      _MediaThumbnail(item: item),
                    ],
                  ),
                  title: Text(item.name),
                  trailing: IconButton(
                    tooltip: 'Remove from pool',
                    icon: const Icon(Icons.close),
                    onPressed: () => onRemove(index),
                  ),
                );
              },
            ),
        ],
      ),
    );
  }
}

/// The media library picker: every item with its name and thumbnail
/// — the thumbnail's tap expands the original, the row's tap adds
/// or removes the item from the pool. The selection is local to the
/// sheet and reported to the builder on every toggle, so closing
/// the sheet leaves the pool holding exactly the checked items in
/// check order.
class _LibraryPickerSheet extends StatefulWidget {
  const _LibraryPickerSheet({
    required this.initialPool,
    required this.onChanged,
  });

  /// The pool's media IDs when the sheet opens, in pool order.
  final List<String> initialPool;

  /// Reports the full selected ID order on every toggle.
  final ValueChanged<List<String>> onChanged;

  @override
  State<_LibraryPickerSheet> createState() => _LibraryPickerSheetState();
}

class _LibraryPickerSheetState extends State<_LibraryPickerSheet> {
  late final List<String> _selected = [...widget.initialPool];

  void _toggle(MediaItem item) {
    setState(() {
      if (_selected.remove(item.id)) {
        // Removed; nothing else to report.
      } else {
        _selected.add(item.id);
      }
      widget.onChanged([..._selected]);
    });
  }

  @override
  Widget build(BuildContext context) {
    final items = context.watch<MediaController>().items;
    final theme = Theme.of(context);

    return SafeArea(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 4, 20, 8),
            child: Text('Pick pool images', style: theme.textTheme.titleMedium),
          ),
          Flexible(
            child: items.isEmpty
                ? const EmptyState(message: 'No images yet — upload one first')
                : ListView.builder(
                    shrinkWrap: true,
                    itemCount: items.length,
                    itemBuilder: (context, index) {
                      final item = items[index];
                      final selected = _selected.contains(item.id);

                      return ListTile(
                        leading: _MediaThumbnail(item: item),
                        title: Text(item.name),
                        trailing: Icon(
                          selected
                              ? Icons.check_circle
                              : Icons.add_circle_outline,
                          color: selected ? theme.colorScheme.primary : null,
                        ),
                        onTap: () => _toggle(item),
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
