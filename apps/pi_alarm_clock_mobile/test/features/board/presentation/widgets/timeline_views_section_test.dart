import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/timeline_views_section.dart';

const _map = BoardViewSettings(
  durationSeconds: 15,
  refreshSeconds: 20,
  kind: 'bus',
);

const _schedule = BoardViewSettings(
  durationSeconds: 20,
  refreshSeconds: 30,
  kind: 'bus',
);

const _weather = BoardViewSettings(
  durationSeconds: 30,
  refreshSeconds: 60,
  kind: 'weather',
);

const _grid = BoardViewSettings(
  durationSeconds: 25,
  refreshSeconds: 45,
  kind: 'calendar',
);

/// An order spanning three sources plus an undotted view, so the
/// rendered rows are: Bus header, Map, Schedule, Weather header,
/// weather, Calendar header, Grid.
const _order = ['bus.map', 'bus.schedule', 'weather', 'calendar.grid'];

const _views = {
  'bus.map': _map,
  'bus.schedule': _schedule,
  'weather': _weather,
  'calendar.grid': _grid,
};

/// Pumps the section on a tall viewport so every row is visible,
/// capturing the order each [onReorder] dispatch. Returns a getter
/// for the latest dispatched order.
Future<List<String>? Function()> _pumpSection(
  WidgetTester tester, {
  List<String> order = _order,
}) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  List<String>? lastOrder;
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: SingleChildScrollView(
          child: TimelineViewsSection(
            order: order,
            views: _views,
            onReorder: (dispatched) => lastOrder = dispatched,
            onEditView: (_, _) {},
          ),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
  return () => lastOrder;
}

Finder _viewTile(String view) => find.byKey(ValueKey(view));

Finder _dragHandle(String view) => find.descendant(
  of: _viewTile(view),
  matching: find.byIcon(Icons.drag_handle),
);

void main() {
  testWidgets('views render under their source headers with short names', (
    tester,
  ) async {
    await _pumpSection(tester);

    // One header per source run, labeled by the capitalized source.
    expect(find.text('Bus'), findsOneWidget);
    expect(find.text('Weather'), findsOneWidget);
    expect(find.text('Calendar'), findsOneWidget);

    // Tiles show short names, never the dotted view names; the
    // undotted view keeps its own name.
    expect(find.text('Map'), findsOneWidget);
    expect(find.text('Schedule'), findsOneWidget);
    expect(find.text('Grid'), findsOneWidget);
    expect(find.text('weather'), findsOneWidget);
    expect(find.text('bus.map'), findsNothing);
    expect(find.text('bus.schedule'), findsNothing);
    expect(find.text('calendar.grid'), findsNothing);

    // The timing subtitle is unchanged.
    expect(find.text('bus · 15s every 20s'), findsOneWidget);
    expect(find.text('weather · 30s every 60s'), findsOneWidget);
  });

  testWidgets('group header rows are not draggable', (tester) async {
    await _pumpSection(tester);

    // Every view tile carries exactly one drag handle; the header
    // rows carry none, so the listener count matches the views, not
    // the rendered rows.
    expect(find.byType(ReorderableDragStartListener), findsNWidgets(4));
    expect(find.text('Bus'), findsOneWidget);
  });

  testWidgets('dragging a view across header boundaries dispatches the '
      'correct flat order', (tester) async {
    final lastOrder = await _pumpSection(tester);

    // Drag the Map tile's handle down past the last row, across
    // the Weather and Calendar header boundaries.
    final start = tester.getCenter(_dragHandle('bus.map'));
    final endY = tester.getBottomLeft(_viewTile('calendar.grid')).dy + 40;
    final gesture = await tester.startGesture(start);
    await tester.pump();
    for (var step = 0; step < 8; step++) {
      await gesture.moveBy(Offset(0, (endY - start.dy) / 8));
      await tester.pump(const Duration(milliseconds: 50));
    }
    await tester.pumpAndSettle();
    await gesture.up();
    await tester.pumpAndSettle();

    expect(lastOrder(), [
      'bus.schedule',
      'weather',
      'calendar.grid',
      'bus.map',
    ]);
  });

  testWidgets('dragging a view up across a header boundary dispatches the '
      'correct flat order', (tester) async {
    final lastOrder = await _pumpSection(tester);

    // Drag the weather tile's handle up onto the Schedule tile's
    // row, across the Weather header boundary.
    final start = tester.getCenter(_dragHandle('weather'));
    final endY = tester.getCenter(_viewTile('bus.schedule')).dy;
    final gesture = await tester.startGesture(start);
    await tester.pump();
    for (var step = 0; step < 6; step++) {
      await gesture.moveBy(Offset(0, (endY - start.dy) / 6));
      await tester.pump(const Duration(milliseconds: 50));
    }
    await tester.pumpAndSettle();
    await gesture.up();
    await tester.pumpAndSettle();

    expect(lastOrder(), [
      'bus.map',
      'weather',
      'bus.schedule',
      'calendar.grid',
    ]);
  });
}
