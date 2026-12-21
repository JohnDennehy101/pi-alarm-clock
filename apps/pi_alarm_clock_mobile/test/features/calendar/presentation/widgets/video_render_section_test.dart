import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/video_render_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';

void main() {
  Future<void> pumpSection(WidgetTester tester, double width) async {
    tester.view.physicalSize = Size(width, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: VideoRenderSection(
            panel: null,
            date: null,
            status: null,
            error: null,
            onPanelChanged: (_) {},
            onDateChanged: (_) {},
            onRender: () {},
            onCast: () {},
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  // The panel control's decorated box (the dropdown sits inside an
  // InputDecorator whose floating label adds height above it).
  final panelBox = find.ancestor(
    of: find.byType(DropdownButton<String>),
    matching: find.byType(InputDecorator),
  );
  final dateBox = find.byType(DateField);
  final renderBox = find.widgetWithText(FilledButton, 'Render video');

  testWidgets('controls stack vertically below the breakpoint', (tester) async {
    await pumpSection(tester, 400);

    final panel = tester.getRect(panelBox);
    final date = tester.getRect(dateBox);
    final render = tester.getRect(renderBox);

    expect(panel.bottom, lessThan(date.top));
    expect(date.bottom, lessThan(render.top));
    expect(date.left, panel.left);
    expect(render.left, panel.left);
    expect(render.width, panel.width);
  });

  testWidgets('controls share one row at or above the breakpoint', (
    tester,
  ) async {
    await pumpSection(tester, 900);

    final panel = tester.getRect(panelBox);
    final date = tester.getRect(dateBox);
    final render = tester.getRect(renderBox);

    expect(panel.right, lessThan(date.left));
    expect(date.right, lessThan(render.left));
    expect((panel.center.dy - date.center.dy).abs(), lessThan(1));
    expect((date.center.dy - render.center.dy).abs(), lessThan(1));
  });
}
