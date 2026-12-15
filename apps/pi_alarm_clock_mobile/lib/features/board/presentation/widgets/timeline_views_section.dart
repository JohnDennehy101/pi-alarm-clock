import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The timeline's view list: drag-to-reorder tiles, each showing the
/// view's short name and timing with an edit action. Views are grouped
/// under non-draggable header rows by source — the `.`-prefix of the
/// view name, where an undotted view is its own group — so the list
/// reads as Bus/Weather/Calendar sections instead of flat dotted
/// names. The rendered order is the controller's acknowledged order,
/// never a local drag result — [onReorder] dispatches the dragged
/// order and the list settles when the server answers.
class TimelineViewsSection extends StatelessWidget {
  const TimelineViewsSection({
    super.key,
    required this.order,
    required this.views,
    required this.onReorder,
    required this.onEditView,
  });

  /// The acknowledged view order.
  final List<String> order;

  /// Per-view timing settings, keyed by view name.
  final Map<String, BoardViewSettings> views;

  final ValueChanged<List<String>> onReorder;
  final void Function(String view, BoardViewSettings settings) onEditView;

  @override
  Widget build(BuildContext context) {
    // Header rows share the reorderable list's index space with the
    // view rows but carry no drag handle, so both reorder indices are
    // mapped back to view-order positions that skip the headers.
    final rows = _rowsFor(order);

    return SectionCard(
      icon: Icons.view_agenda_outlined,
      title: 'Views',
      child: ReorderableListView.builder(
        // The board screen scrolls as one column, so the list gives
        // up its own scrolling and only handles reorder drags.
        shrinkWrap: true,
        physics: const NeverScrollableScrollPhysics(),
        buildDefaultDragHandles: false,
        itemCount: rows.length,
        // onReorderItem's newIndex is already adjusted for the
        // removed item, so no offset math is needed here.
        onReorderItem: (oldIndex, newIndex) {
          final dragged = [...order];
          final moved = dragged.removeAt(_viewCountBefore(rows, oldIndex));
          final targetRow = newIndex >= oldIndex ? newIndex + 1 : newIndex;
          var insertAt = _viewCountBefore(rows, targetRow);
          // The dragged row sat before the target slot and is gone,
          // so it no longer counts among the views before it.
          if (newIndex >= oldIndex) insertAt--;
          dragged.insert(insertAt, moved);
          onReorder(dragged);
        },
        itemBuilder: (context, index) {
          final row = rows[index];
          if (row is _HeaderRow) {
            final theme = Theme.of(context);
            return Padding(
              key: ValueKey('group-header-$index'),
              padding: EdgeInsets.only(
                top: index == 0 ? 0 : 12,
                bottom: 4,
                left: 4,
              ),
              child: Text(
                row.label,
                style: theme.textTheme.labelMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                  fontWeight: FontWeight.w600,
                ),
              ),
            );
          }

          final view = (row as _ViewRow).view;
          final settings = views[view];

          return ListTile(
            key: ValueKey(view),
            contentPadding: EdgeInsets.zero,
            leading: ReorderableDragStartListener(
              index: index,
              child: const Icon(Icons.drag_handle),
            ),
            title: Text(_shortName(view)),
            subtitle: settings == null
                ? null
                : Text(
                    '${settings.kind} · ${settings.durationSeconds}s every '
                    '${settings.refreshSeconds}s',
                  ),
            trailing: IconButton(
              icon: const Icon(Icons.edit_outlined),
              tooltip: 'Edit $view',
              onPressed: settings == null
                  ? null
                  : () => onEditView(view, settings),
            ),
          );
        },
      ),
    );
  }
}

/// One rendered row of the view list: a group header or a view tile.
sealed class _Row {
  const _Row();
}

/// A non-draggable group header labeled by a view source.
class _HeaderRow extends _Row {
  const _HeaderRow(this.label);

  final String label;
}

/// A drag-to-reorder tile for one view.
class _ViewRow extends _Row {
  const _ViewRow(this.view);

  final String view;
}

/// Interleaves a group header before the first view of each run whose
/// source differs from the previous view's.
List<_Row> _rowsFor(List<String> order) {
  return [
    for (var i = 0; i < order.length; i++) ...[
      if (i == 0 || _sourceOf(order[i - 1]) != _sourceOf(order[i]))
        _HeaderRow(_labelFor(_sourceOf(order[i]))),
      _ViewRow(order[i]),
    ],
  ];
}

/// The number of view rows before [rowIndex] in the rendered rows.
int _viewCountBefore(List<_Row> rows, int rowIndex) {
  var count = 0;
  for (var i = 0; i < rowIndex; i++) {
    if (rows[i] is _ViewRow) count++;
  }
  return count;
}

/// The view's source: its `.`-prefix, or the view itself when it has
/// no prefix.
String _sourceOf(String view) {
  final dot = view.indexOf('.');
  return dot < 0 ? view : view.substring(0, dot);
}

/// A group's display label: the capitalized source.
String _labelFor(String source) {
  return source.isEmpty
      ? source
      : source[0].toUpperCase() + source.substring(1);
}

/// A tile's title: the capitalized name after the source prefix
/// ("bus.map" → "Map"); an undotted view keeps its own name.
String _shortName(String view) {
  final dot = view.indexOf('.');
  if (dot < 0) return view;
  final name = view.substring(dot + 1);
  return name.isEmpty ? view : name[0].toUpperCase() + name.substring(1);
}
