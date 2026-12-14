import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// The Manage tab's shell: a segmented control over the services,
/// board, and calendar sub-views. The nested stateful shell keeps
/// each sub-view's state alive while the user switches between
/// them; the sub-views are not tabs of their own.
class ManageScreen extends StatelessWidget {
  const ManageScreen({super.key, required this.nestedShell});

  final StatefulNavigationShell nestedShell;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(20, 16, 20, 0),
          child: SegmentedButton<int>(
            key: const ValueKey<String>('manage-subview-switch'),
            segments: const [
              ButtonSegment<int>(value: 0, label: Text('Services')),
              ButtonSegment<int>(value: 1, label: Text('Board')),
              ButtonSegment<int>(value: 2, label: Text('Calendar')),
            ],
            selected: {nestedShell.currentIndex},
            showSelectedIcon: false,
            onSelectionChanged: (selection) {
              final index = selection.first;
              nestedShell.goBranch(
                index,
                initialLocation: index == nestedShell.currentIndex,
              );
            },
          ),
        ),
        const SizedBox(height: 4),
        Expanded(child: nestedShell),
      ],
    );
  }
}
