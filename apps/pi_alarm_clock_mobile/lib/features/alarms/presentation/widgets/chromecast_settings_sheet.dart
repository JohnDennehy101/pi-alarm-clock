import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/view_groups.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/segment_timing_dialog.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/alarm_save_error.dart';
import '../../application/device_options_controller.dart';
import 'device_settings_sheet_shell.dart';

class ChromecastSettingsSheet extends StatelessWidget {
  const ChromecastSettingsSheet({super.key});

  /// Dropdown entry standing for a hand-typed custom value rather
  /// than one picked from the offered options. Not a valid preset
  /// name or minute count, so a stored value can never resolve to it
  /// by accident.
  static const customTimelineValue = '__custom__';

  /// Minute counts offered by the display offset dropdown. A UX
  /// convenience, not a server capability: the server accepts any
  /// non-negative minute count, which the custom entry covers.
  static const _offsetMinuteOptions = <int>[0, 1, 2, 5, 10, 15];

  static const _durationMinuteOptions = <int>[5, 10, 15, 30, 45, 60, 90];

  /// Second counts offered by the board intro duration dropdown. A UX
  /// convenience, not a server capability: the server accepts any
  /// positive duration up to the timeline maximum, which the custom
  /// entry covers.
  static const _introDurationOptions = <int>[10, 15, 30, 45, 60, 120];

  @override
  Widget build(BuildContext context) {
    final editor = context.watch<AlarmEditorController>();
    final controller = context.watch<DeviceOptionsController>();

    return DeviceSettingsSheetShell(
      title: 'Chromecast settings',
      child: _buildOptions(context, editor, controller),
    );
  }

  Widget _buildOptions(
    BuildContext context,
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    final saveError = editor.saveError;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (saveError?.section == AlarmEditorSection.chromecast) ...[
          InlineError(message: saveError!.message),
          const SizedBox(height: 16),
        ],

        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Enable Chromecast display'),
          value: editor.chromecastEnabled,
          onChanged: (value) async {
            editor.setChromecastEnabled(value);

            if (value) {
              await Future.wait([
                controller.loadChromecastDevices(),
                controller.loadBoardPresets(),
                controller.loadBoardViews(),
              ]);
            }
          },
        ),

        if (editor.chromecastEnabled) ...[
          const SizedBox(height: 16),

          if (controller.isLoadingChromecastDevices)
            const LoadingIndicator()
          else if (controller.chromecastError != null)
            InlineError(
              message: controller.chromecastError!,
              onRetry: () => controller.loadChromecastDevices(force: true),
            )
          else if (controller.chromecastDevices.isEmpty)
            const EmptyState(message: 'No Chromecast devices found.')
          else ...[
            DropdownButtonFormField<String>(
              initialValue:
                  controller.chromecastDevices.any(
                    (device) => device.id == editor.selectedChromecastDeviceId,
                  )
                  ? editor.selectedChromecastDeviceId
                  : null,
              decoration: const InputDecoration(
                labelText: 'Chromecast device',
                border: OutlineInputBorder(),
              ),
              items: controller.chromecastDevices.map((device) {
                return DropdownMenuItem<String>(
                  value: device.id,
                  child: Text(device.name),
                );
              }).toList(),
              onChanged: (deviceId) {
                if (deviceId != null) {
                  editor.setChromecastDevice(deviceId);
                }
              },
            ),

            const SizedBox(height: 16),

            _MinutesOptionsField(
              label: 'Display offset (minutes)',
              options: _offsetMinuteOptions,
              value: editor.chromecastDisplayOffsetMinutes,
              onChanged: editor.setChromecastDisplayOffsetMinutes,
            ),

            const SizedBox(height: 16),

            _MinutesOptionsField(
              label: 'Display duration (minutes)',
              options: _durationMinuteOptions,
              value: editor.chromecastDisplayDurationMinutes,
              onChanged: editor.setChromecastDisplayDurationMinutes,
            ),

            const SizedBox(height: 16),

            _boardTimelineOptions(context, editor, controller),

            const SizedBox(height: 16),

            // The calendar picker only makes sense for a composition
            // that renders a calendar view; a hidden picker leaves
            // the stored reference saving back unchanged.
            if (_compositionHasCalendarView(editor, controller)) ...[
              _CalendarOptionsField(
                calendarId: editor.chromecastCalendarId,
                onChanged: editor.setChromecastCalendarId,
              ),
              const SizedBox(height: 16),
            ],

            _boardIntroOptions(editor, controller),
          ],
        ],
      ],
    );
  }

  /// The preset picker plus the order picker it reveals. The stored
  /// preset reference selects a preset; a null reference is a custom
  /// order edited through [_TimelineOrderPicker]. A stored reference
  /// the loaded list does not contain (for example the list failed to
  /// load) still gets its own entry, so it stays selected and saves
  /// back unchanged.
  Widget _boardTimelineOptions(
    BuildContext context,
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    if (controller.isLoadingBoardPresets) {
      return const LoadingIndicator();
    }

    final savedPreset = editor.chromecastBoardTimelinePreset;
    final isCustom = savedPreset == null;
    final orphaned =
        savedPreset != null &&
        !controller.boardPresets.any((preset) => preset.name == savedPreset);

    // Without a loaded list and without a stored reference there is
    // nothing to choose from, so the dropdown stays hidden and the
    // custom picker alone carries the section.
    final showDropdown =
        !isCustom || orphaned || controller.boardPresets.isNotEmpty;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (controller.boardPresetsError != null) ...[
          InlineError(
            message: controller.boardPresetsError!,
            onRetry: () => controller.loadBoardPresets(force: true),
          ),
          const SizedBox(height: 16),
        ],
        if (showDropdown) ...[
          DropdownButtonFormField<String>(
            initialValue: isCustom ? customTimelineValue : savedPreset,
            decoration: const InputDecoration(
              labelText: 'Board timeline preset',
              border: OutlineInputBorder(),
            ),
            items: [
              // A stored reference absent from the loaded list still
              // has to be the selected value, so it gets its own entry.
              if (savedPreset != null && orphaned)
                DropdownMenuItem<String>(
                  value: savedPreset,
                  child: Text(savedPreset),
                ),
              for (final preset in controller.boardPresets)
                DropdownMenuItem<String>(
                  value: preset.name,
                  child: Text(preset.name),
                ),
              const DropdownMenuItem<String>(
                value: customTimelineValue,
                child: Text('Custom…'),
              ),
            ],
            onChanged: (value) {
              if (value == null) return;
              if (value == customTimelineValue) {
                // Moving to "Custom…" clears the stored selection so
                // the stored value keeps agreeing with the selection
                // it implies.
                editor.setChromecastBoardTimeline('');
              } else {
                editor.setChromecastBoardTimelinePreset(value);
              }
            },
          ),
          if (isCustom) const SizedBox(height: 16),
        ],
        if (isCustom) _boardTimelinePicker(context, editor, controller),
      ],
    );
  }

  /// The intro picker: "None", the loaded preset names, and the
  /// loaded view names, each stored as the entry's own string (empty
  /// for "None"). A stored intro equal to an entry selects it; anything
  /// else gets its own entry holding the raw value, so an unmatched
  /// expression stays selected and saves back unchanged.
  Widget _boardIntroOptions(
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    if (controller.isLoadingBoardPresets || controller.isLoadingBoardViews) {
      return const LoadingIndicator();
    }

    final presetError = controller.boardPresetsError;
    final viewError = controller.boardViewsError;

    // Presets first, then views, deduplicated: a name in both lists
    // resolves to the same stored string, so a collision cannot change
    // behavior either way.
    final options = <String>{
      ...controller.boardPresets.map((preset) => preset.name),
      ...controller.boardViews,
    }.toList();

    final stored = editor.chromecastBoardIntro;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (presetError != null)
          InlineError(
            message: presetError,
            onRetry: () => controller.loadBoardPresets(force: true),
          ),
        if (viewError != null)
          InlineError(
            message: viewError,
            onRetry: () => controller.loadBoardViews(force: true),
          ),
        if (presetError != null || viewError != null)
          const SizedBox(height: 16),
        DropdownButtonFormField<String>(
          initialValue: stored,
          decoration: const InputDecoration(
            labelText: 'Board intro',
            border: OutlineInputBorder(),
          ),
          items: [
            const DropdownMenuItem<String>(value: '', child: Text('None')),
            for (final option in options)
              DropdownMenuItem<String>(value: option, child: Text(option)),
            // A stored intro matching no entry still has to be the
            // selected value, so it gets its own entry.
            if (stored.isNotEmpty && !options.contains(stored))
              DropdownMenuItem<String>(value: stored, child: Text(stored)),
          ],
          onChanged: (value) {
            if (value != null) editor.setChromecastBoardIntro(value);
          },
        ),
        // The duration only makes sense for an intro that plays, so
        // it rides along with the intro field.
        if (stored.isNotEmpty) ...[
          const SizedBox(height: 16),
          _IntroDurationField(
            options: _introDurationOptions,
            value: editor.chromecastBoardIntroDuration,
            onChanged: editor.setChromecastBoardIntroDuration,
          ),
        ],
      ],
    );
  }

  /// The structured custom-order editor over the raw segments of the
  /// stored timeline expression, plus the catalog failure that leaves
  /// its add menu empty when the view load failed.
  Widget _boardTimelinePicker(
    BuildContext context,
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    final catalogError = controller.boardViewsError;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (catalogError != null) ...[
          InlineError(
            message: catalogError,
            onRetry: () => controller.loadBoardViews(force: true),
          ),
          const SizedBox(height: 16),
        ],
        _TimelineOrderPicker(
          availableViews: controller.boardViews,
          segments: _timelineSegments(editor.chromecastBoardTimeline),
          onChanged: (segments) =>
              editor.setChromecastBoardTimeline(segments.join(',')),
          onEditTiming: (index) => _editTimelineTiming(context, editor, index),
        ),
      ],
    );
  }

  /// Opens the timing dialog for the segment at [index] of the stored
  /// custom order and adopts its timing. Canceling keeps the segment
  /// untouched.
  Future<void> _editTimelineTiming(
    BuildContext context,
    AlarmEditorController editor,
    int index,
  ) async {
    final segments = _timelineSegments(editor.chromecastBoardTimeline);
    final segment = BoardPresetSegment.fromExpression(segments[index]);

    final updated = await showDialog<BoardPresetSegment>(
      context: context,
      builder: (_) => SegmentTimingDialog(segment: segment),
    );
    if (updated == null) return;

    final next = [...segments];
    next[index] = updated.toExpression();
    editor.setChromecastBoardTimeline(next.join(','));
  }
}

/// Parses a stored segment into its editable form, or null when the
/// expression is malformed and must render verbatim without timing
/// edits.
BoardPresetSegment? _parseSegment(String raw) {
  try {
    return BoardPresetSegment.fromExpression(raw);
  } on FormatException {
    return null;
  }
}

/// Whether the alarm's board composition renders a calendar view, so
/// the calendar picker is offered. A custom order is always known —
/// its stored expression's segments are checked directly. A chosen
/// preset is checked against the loaded list: while the list loads
/// the picker stays hidden, and a stored preset the loaded list does
/// not contain leaves the composition unknown, so the picker stays
/// visible rather than hiding a stored calendar reference.
bool _compositionHasCalendarView(
  AlarmEditorController editor,
  DeviceOptionsController controller,
) {
  final presetName = editor.chromecastBoardTimelinePreset;

  if (presetName == null) {
    return _timelineSegments(editor.chromecastBoardTimeline)
        .any(_isCalendarViewSegment);
  }

  if (controller.isLoadingBoardPresets) return false;

  for (final preset in controller.boardPresets) {
    if (preset.name == presetName) {
      return preset.order.any(_isCalendarViewSegment);
    }
  }

  return true;
}

/// Whether one stored segment expression names a calendar view: its
/// parsed view — or the raw segment when the expression is malformed
/// — carries the calendar source prefix.
bool _isCalendarViewSegment(String expression) {
  return isCalendarView(_parseSegment(expression)?.view ?? expression);
}

/// The calendar the alarm's board cast renders: a "None" entry plus
/// the server's calendars, stored as the alarm's calendar reference
/// (empty meaning no calendar). The listing loads once the field
/// mounts — it only exists while the Chromecast display is enabled.
/// A load failure explains itself inline with a retry and keeps the
/// stored selection: a stored reference the loaded list does not
/// contain gets its own entry (labelled by its id), so it stays
/// selected and saves back unchanged, like the board intro field's
/// unmatched stored value.
class _CalendarOptionsField extends StatefulWidget {
  const _CalendarOptionsField({
    required this.calendarId,
    required this.onChanged,
  });

  /// The stored calendar reference, or null when the alarm references
  /// no calendar.
  final String? calendarId;

  final ValueChanged<String?> onChanged;

  @override
  State<_CalendarOptionsField> createState() => _CalendarOptionsFieldState();
}

class _CalendarOptionsFieldState extends State<_CalendarOptionsField> {
  List<CalendarInfo> _calendars = const [];
  bool _isLoading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    // The listing loads once the field is attached, not during build.
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  Future<void> _load() async {
    try {
      final calendars = await context.read<CalendarApi>().listCalendars();
      if (!mounted) return;
      setState(() {
        _calendars = calendars;
        _error = null;
        _isLoading = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = error.toString();
        _isLoading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_isLoading) return const LoadingIndicator();

    final stored = widget.calendarId;
    final orphaned =
        stored != null && !_calendars.any((calendar) => calendar.id == stored);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (_error != null) ...[
          InlineError(message: _error!, onRetry: _load),
          const SizedBox(height: 16),
        ],
        DropdownButtonFormField<String>(
          initialValue: stored ?? '',
          decoration: const InputDecoration(
            labelText: 'Board calendar',
            border: OutlineInputBorder(),
          ),
          items: [
            const DropdownMenuItem<String>(value: '', child: Text('None')),
            for (final calendar in _calendars)
              DropdownMenuItem<String>(
                value: calendar.id,
                child: Text(calendar.name),
              ),
            // A stored reference absent from the loaded list still
            // has to be the selected value, so it gets its own entry.
            if (stored != null && orphaned)
              DropdownMenuItem<String>(value: stored, child: Text(stored)),
          ],
          onChanged: (value) {
            if (value == null) return;
            // The empty entry is the no-calendar state.
            widget.onChanged(value.isEmpty ? null : value);
          },
        ),
      ],
    );
  }
}

/// Splits a stored timeline expression into its raw comma-separated
/// segments, verbatim: per-view timing (`weather:30`), aliases, and
/// unknown views survive exactly as stored.
List<String> _timelineSegments(String expression) {
  if (expression.isEmpty) return const [];
  return expression.split(',');
}

/// The custom board timeline as a structured order: the stored
/// expression's raw segments as a drag-to-reorder list with timing
/// and remove actions, plus a menu adding views from the server's
/// catalog. Segments that parse carry their view name and timing as
/// the row and a timing edit; a malformed segment renders verbatim
/// and offers only reorder and removal, so unknown views still show
/// up and round-trip; only catalog views can be added. Every mutation
/// rewrites the whole segment list, and [onChanged] joins it back
/// into the stored expression string.
class _TimelineOrderPicker extends StatelessWidget {
  const _TimelineOrderPicker({
    required this.availableViews,
    required this.segments,
    required this.onChanged,
    required this.onEditTiming,
  });

  /// Every view name the server can render, offered for adding.
  final List<String> availableViews;

  /// The stored expression's raw segments, in order.
  final List<String> segments;

  final ValueChanged<List<String>> onChanged;

  /// Requests the timing edit of the segment at the given index.
  final ValueChanged<int> onEditTiming;

  @override
  Widget build(BuildContext context) {
    // A view already in the order is not offered again; a segment
    // carrying timing matches by its parsed view name, so it does
    // not make its view addable a second time. Unknown segments are
    // absent from the catalog and so never appear here.
    final inOrder = {
      for (final segment in segments) _parseSegment(segment)?.view ?? segment,
    };
    final addable = availableViews
        .where((view) => !inOrder.contains(view))
        .toList();

    return InputDecorator(
      decoration: const InputDecoration(
        labelText: 'Board timeline',
        border: OutlineInputBorder(),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (segments.isEmpty)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 8),
              child: Text('No views selected.'),
            )
          else
            ReorderableListView.builder(
              // The sheet scrolls as one column, so the list gives up
              // its own scrolling and only handles reorder drags.
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              buildDefaultDragHandles: false,
              itemCount: segments.length,
              // onReorderItem's newIndex is already adjusted for the
              // removed item, so no offset math is needed here.
              onReorderItem: (oldIndex, newIndex) {
                final moved = [...segments];
                moved.insert(newIndex, moved.removeAt(oldIndex));
                onChanged(moved);
              },
              itemBuilder: (context, index) {
                final raw = segments[index];
                final segment = _parseSegment(raw);
                final timing = segment?.timingLabel();

                return ListTile(
                  key: ValueKey<String>(raw),
                  contentPadding: EdgeInsets.zero,
                  leading: ReorderableDragStartListener(
                    index: index,
                    child: const Icon(Icons.drag_handle),
                  ),
                  title: Text(segment?.view ?? raw),
                  subtitle: timing == null ? null : Text(timing),
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      // A malformed expression has no parsed timing
                      // to edit, so the row offers only removal.
                      if (segment != null)
                        IconButton(
                          icon: const Icon(Icons.timer_outlined),
                          tooltip: 'Edit ${segment.view} timing',
                          onPressed: () => onEditTiming(index),
                        ),
                      IconButton(
                        icon: const Icon(Icons.close),
                        tooltip: 'Remove ${segment?.view ?? raw}',
                        onPressed: () {
                          final updated = [...segments]..removeAt(index);
                          onChanged(updated);
                        },
                      ),
                    ],
                  ),
                );
              },
            ),
          if (addable.isNotEmpty)
            Align(
              alignment: Alignment.centerLeft,
              child: PopupMenuButton<String>(
                tooltip: 'Add view',
                onSelected: (view) => onChanged([...segments, view]),
                itemBuilder: (context) => [
                  for (final view in addable)
                    PopupMenuItem<String>(value: view, child: Text(view)),
                ],
                child: const Text('Add view…'),
              ),
            ),
        ],
      ),
    );
  }
}

/// The dropdown entry leaving the intro duration unset: the resolved
/// intro views' default durations apply.
const _defaultIntroDuration = 'Default';

const _introDurationLabel = 'Board intro duration (seconds)';

/// One field that overrides how long the board intro plays: a dropdown
/// of the offered second counts with a Default entry for the unset
/// state, and picking "Custom…" turns the same field into a
/// digits-only text input carrying a suffix menu for switching back
/// to an option. A stored duration outside the options starts the
/// field in that editable mode showing the value, so it stays visible
/// and saves back unchanged.
class _IntroDurationField extends StatefulWidget {
  const _IntroDurationField({
    required this.options,
    required this.value,
    required this.onChanged,
  });

  final List<int> options;

  /// The stored override in seconds, or null for the resolved views'
  /// default durations.
  final int? value;
  final ValueChanged<int?> onChanged;

  @override
  State<_IntroDurationField> createState() => _IntroDurationFieldState();
}

class _IntroDurationFieldState extends State<_IntroDurationField> {
  /// True once the user picked the custom entry or typed into an
  /// out-of-options value; the field stays in editable mode until an
  /// offered option or Default is picked again.
  bool _customPicked = false;

  final FocusNode _customFocusNode = FocusNode();

  bool get _isCustom =>
      _customPicked ||
      (widget.value != null && !widget.options.contains(widget.value));

  @override
  void dispose() {
    _customFocusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (!_isCustom) {
      return DropdownButtonFormField<String>(
        initialValue: widget.value == null
            ? _defaultIntroDuration
            : '${widget.value}',
        decoration: InputDecoration(
          labelText: _introDurationLabel,
          border: const OutlineInputBorder(),
        ),
        items: [
          const DropdownMenuItem<String>(
            value: _defaultIntroDuration,
            child: Text(_defaultIntroDuration),
          ),
          for (final option in widget.options)
            DropdownMenuItem<String>(value: '$option', child: Text('$option')),
          const DropdownMenuItem<String>(
            value: ChromecastSettingsSheet.customTimelineValue,
            child: Text('Custom…'),
          ),
        ],
        onChanged: (selected) {
          if (selected == null) return;
          if (selected == ChromecastSettingsSheet.customTimelineValue) {
            setState(() => _customPicked = true);
            // The text field mounts on the next frame; requesting
            // focus once it is attached opens the keyboard right away.
            WidgetsBinding.instance.addPostFrameCallback((_) {
              _customFocusNode.requestFocus();
            });
          } else if (selected == _defaultIntroDuration) {
            widget.onChanged(null);
          } else {
            widget.onChanged(int.parse(selected));
          }
        },
      );
    }

    return TextFormField(
      focusNode: _customFocusNode,
      initialValue: '${widget.value ?? ''}',
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      decoration: InputDecoration(
        labelText: _introDurationLabel,
        border: const OutlineInputBorder(),
        suffixIcon: PopupMenuButton<String>(
          icon: const Icon(Icons.arrow_drop_down),
          onSelected: (selected) {
            if (selected == _defaultIntroDuration) {
              setState(() => _customPicked = false);
              widget.onChanged(null);
              return;
            }
            final seconds = int.tryParse(selected);
            if (seconds == null) return;
            setState(() => _customPicked = false);
            widget.onChanged(seconds);
          },
          itemBuilder: (context) => [
            const PopupMenuItem<String>(
              value: _defaultIntroDuration,
              child: Text(_defaultIntroDuration),
            ),
            for (final option in widget.options)
              PopupMenuItem<String>(value: '$option', child: Text('$option')),
          ],
        ),
      ),
      onChanged: (text) {
        // Latch editable mode: an intermediate typed value that
        // happens to land inside the options (7 -> 1 on the way to
        // 12) must not swap the field to a dropdown mid-edit. An
        // empty field is the unset state, like the Default entry.
        _customPicked = true;
        widget.onChanged(int.tryParse(text));
      },
    );
  }
}

/// One field that sets a minute count: a dropdown of the offered
/// options, and picking "Custom…" turns the same field into a
/// digits-only text input carrying a suffix menu for switching back
/// to an option. A stored value outside the options starts the field
/// in that editable mode showing the value, so it stays visible and
/// saves back unchanged.
class _MinutesOptionsField extends StatefulWidget {
  const _MinutesOptionsField({
    required this.label,
    required this.options,
    required this.value,
    required this.onChanged,
  });

  final String label;

  final List<int> options;

  final int value;
  final ValueChanged<int> onChanged;

  @override
  State<_MinutesOptionsField> createState() => _MinutesOptionsFieldState();
}

class _MinutesOptionsFieldState extends State<_MinutesOptionsField> {
  /// True once the user picked the custom entry or typed into an
  /// out-of-options value; the field stays in editable mode until an
  /// offered option is picked again.
  bool _customPicked = false;

  final FocusNode _customFocusNode = FocusNode();

  bool get _isCustom => _customPicked || !widget.options.contains(widget.value);

  @override
  void dispose() {
    _customFocusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (!_isCustom) {
      return DropdownButtonFormField<String>(
        initialValue: '${widget.value}',
        decoration: InputDecoration(
          labelText: widget.label,
          border: const OutlineInputBorder(),
        ),
        items: [
          for (final option in widget.options)
            DropdownMenuItem<String>(value: '$option', child: Text('$option')),
          const DropdownMenuItem<String>(
            value: ChromecastSettingsSheet.customTimelineValue,
            child: Text('Custom…'),
          ),
        ],
        onChanged: (selected) {
          if (selected == null) return;
          final minutes = int.tryParse(selected);
          if (minutes == null) {
            setState(() => _customPicked = true);
            // The text field mounts on the next frame; requesting
            // focus once it is attached opens the keyboard right away.
            WidgetsBinding.instance.addPostFrameCallback((_) {
              _customFocusNode.requestFocus();
            });
          } else {
            widget.onChanged(minutes);
          }
        },
      );
    }

    return TextFormField(
      focusNode: _customFocusNode,
      initialValue: '${widget.value}',
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      decoration: InputDecoration(
        labelText: widget.label,
        border: const OutlineInputBorder(),
        suffixIcon: PopupMenuButton<String>(
          icon: const Icon(Icons.arrow_drop_down),
          onSelected: (selected) {
            final minutes = int.tryParse(selected);
            if (minutes == null) return;
            setState(() => _customPicked = false);
            widget.onChanged(minutes);
          },
          itemBuilder: (context) => [
            for (final option in widget.options)
              PopupMenuItem<String>(value: '$option', child: Text('$option')),
          ],
        ),
      ),
      onChanged: (text) {
        // Latch editable mode: an intermediate typed value that
        // happens to land inside the options (7 -> 1 on the way to
        // 12) must not swap the field to a dropdown mid-edit.
        _customPicked = true;
        widget.onChanged(int.tryParse(text) ?? 0);
      },
    );
  }
}
