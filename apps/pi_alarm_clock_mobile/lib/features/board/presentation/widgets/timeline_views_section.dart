import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/board_section.dart';

/// The timeline's view list: drag-to-reorder tiles, each showing the
/// view's kind and timing with an edit action. The rendered order is
/// the controller's acknowledged order, never a local drag result —
/// [onReorder] dispatches the dragged order and the list settles
/// when the server answers.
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
    return BoardSection(
      icon: Icons.view_agenda_outlined,
      title: 'Views',
      child: ReorderableListView.builder(
        // The board screen scrolls as one column, so the list gives
        // up its own scrolling and only handles reorder drags.
        shrinkWrap: true,
        physics: const NeverScrollableScrollPhysics(),
        buildDefaultDragHandles: false,
        itemCount: order.length,
        // onReorderItem's newIndex is already adjusted for the
        // removed item, so no offset math is needed here.
        onReorderItem: (oldIndex, newIndex) {
          final dragged = [...order];
          final moved = dragged.removeAt(oldIndex);
          dragged.insert(newIndex, moved);
          onReorder(dragged);
        },
        itemBuilder: (context, index) {
          final view = order[index];
          final settings = views[view];

          return ListTile(
            key: ValueKey(view),
            contentPadding: EdgeInsets.zero,
            leading: ReorderableDragStartListener(
              index: index,
              child: const Icon(Icons.drag_handle),
            ),
            title: Text(view),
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
