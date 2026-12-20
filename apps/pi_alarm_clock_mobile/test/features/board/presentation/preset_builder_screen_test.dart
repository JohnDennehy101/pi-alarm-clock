import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/preset_builder_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:provider/provider.dart';
import 'package:visibility_detector/visibility_detector.dart';

import '../../../helpers/mock_network_images.dart';

/// The server's real view catalog, so the offered-groups tests
/// exercise the shape the app meets in production.
const _catalog = <String>[
  'weather',
  'bus',
  'schedule',
  'bus.map',
  'bus.progress',
  'calendar.countdown',
  'calendar.grid',
  'calendar.reveal',
  'calendar.content',
];

/// Builds a timeline response over the full catalog with the given
/// presets and per-view preview URLs.
BoardTimelineResponse _timeline({
  List<BoardPreset> presets = const [],
  Map<String, String> viewPreviews = const {},
}) {
  return BoardTimelineResponse(
    views: const {},
    presets: presets,
    order: const ['weather'],
    intro: const [],
    availableViews: _catalog,
    viewPreviews: viewPreviews,
  );
}

/// The media-server preview URL the server hands for [view].
String _previewUrl(String view) =>
    'http://10.0.0.2:9123/display/board.png?panel=$view';

/// The preview URLs for the whole catalog, as a server with a media
/// base URL would offer them.
Map<String, String> _allPreviews() => {
  for (final view in _catalog) view: _previewUrl(view),
};

/// A stored calendar the preview-calendar picker offers.
CalendarInfo _calendar(String id, String name) => CalendarInfo(
  id: id,
  name: name,
  type: 'advent',
  startDate: '2026-11-29',
  endDate: '2026-12-24',
  summary: const CalendarContentSummary(
    poolItems: 0,
    entries: 0,
    assignments: 0,
  ),
);

/// Fake [CalendarApi] answering the builder's preview-calendar
/// listing — empty by default, so a test that does not care about
/// the picker still has the provider the screen reads. Unused
/// endpoints throw [UnimplementedError].
class _FakeCalendarApi implements CalendarApi {
  _FakeCalendarApi({this.calendars = const [], this.listError});

  final List<CalendarInfo> calendars;

  /// When set, the listing fails with it, so the builder's choice
  /// stays at no calendar.
  final Object? listError;

  int listCalls = 0;

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    listCalls++;
    if (listError != null) return Future.error(listError!);
    return Future.value(calendars);
  }

  @override
  Future<CalendarInfo> getCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) =>
      throw UnimplementedError();

  @override
  Future<void> deleteCalendar(String id) => throw UnimplementedError();

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) =>
      throw UnimplementedError();

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) => throw UnimplementedError();

  @override
  Future<void> deleteEntry(String calendarId, String date) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) =>
      throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) => throw UnimplementedError();

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(
    String calendarId,
  ) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) => throw UnimplementedError();

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) =>
      throw UnimplementedError();
}

/// Fake [BoardApi] capturing preset create/update dispatches and
/// modelling the server storing them, so the builder tests can
/// assert what a save dispatches and how a reopened builder settles
/// on the stored composition. Unused endpoints throw
/// [UnimplementedError].
class _FakeBoardApi implements BoardApi {
  BoardTimelineResponse timelineResponse = _timeline();

  Object? createError;
  Object? updateError;

  int createPresetCalls = 0;
  int updatePresetCalls = 0;

  String? lastCreatedName;
  List<BoardPresetSegment>? lastCreatedSegments;
  String? lastUpdatedName;
  List<BoardPresetSegment>? lastUpdatedSegments;

  @override
  Future<BoardTimelineResponse> getTimeline() async => timelineResponse;

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) async {
    createPresetCalls++;
    lastCreatedName = name;
    lastCreatedSegments = segments;
    if (createError != null) throw createError!;

    final preset = _storedPreset(name, segments);
    timelineResponse = _timeline(
      presets: [...timelineResponse.presets, preset],
    );
    return preset;
  }

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) async {
    updatePresetCalls++;
    lastUpdatedName = name;
    lastUpdatedSegments = segments;
    if (updateError != null) throw updateError!;

    final preset = _storedPreset(name, segments);
    timelineResponse = _timeline(
      presets: [
        for (final existing in timelineResponse.presets)
          if (existing.name != name) existing else preset,
      ],
    );
    return preset;
  }

  BoardPreset _storedPreset(String name, List<BoardPresetSegment> segments) {
    return BoardPreset(
      name: name,
      order: segments.map((segment) => segment.toExpression()).toList(),
      builtIn: false,
    );
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(String presetName) =>
      throw UnimplementedError();

  @override
  Future<BoardPresetListResponse> listPresets() => throw UnimplementedError();

  @override
  Future<BoardPreset> getPreset(String name) => throw UnimplementedError();

  @override
  Future<void> deletePreset(String name) => throw UnimplementedError();
}

/// Pumps the builder over a dummy root route so its post-save pop
/// lands somewhere real, with the controller's timeline already
/// loaded. A [presetName] opens the edit variant.
Future<void> _pumpBuilder(
  WidgetTester tester, {
  required _FakeBoardApi api,
  CalendarApi? calendarApi,
  String? presetName,
}) async {
  final calendars = calendarApi ?? _FakeCalendarApi();
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final controller = BoardController(api);
  await controller.load();

  final router = GoRouter(
    initialLocation: '/',
    routes: [
      GoRoute(
        path: '/',
        builder: (context, state) =>
            const Scaffold(body: Center(child: Text('Board window'))),
      ),
      GoRoute(
        path: '/builder',
        builder: (context, state) =>
            PresetBuilderScreen(presetName: presetName),
      ),
    ],
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<BoardController>.value(value: controller),
        Provider<CalendarApi>.value(value: calendars),
      ],
      child: MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();

  router.push('/builder');
  await tester.pumpAndSettle();
}

Finder _compositionSection() => find.widgetWithText(SectionCard, 'Composition');

Finder _viewsSection() => find.widgetWithText(SectionCard, 'Views');

/// Lets the previews inside [scope] finish loading. The mock's PNG
/// decodes on the real event loop, outside the fake-async pumps, so
/// the wait hands the real zone a turn before pumping the frames the
/// completed loads schedule.
Future<void> _settlePreviewLoads(WidgetTester tester, Finder scope) async {
  for (var attempt = 0; attempt < 20; attempt++) {
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 25)),
    );
    await tester.pumpAndSettle();

    final previews = tester.widgetList<GestureDetector>(
      find.descendant(of: scope, matching: find.byType(GestureDetector)),
    );
    if (previews.isNotEmpty && previews.every((g) => g.onTap != null)) return;
  }
}

/// The neutral placeholder every preview-less or failing tile falls
/// back to.
Finder _previewPlaceholder() => find.byIcon(Icons.image_outlined);

/// The preview URLs the images inside [scope] fetch, in rendered
/// order.
List<String> _renderedPreviewUrls(WidgetTester tester, Finder scope) => [
  for (final image in tester.widgetList<Image>(
    find.descendant(of: scope, matching: find.byType(Image)),
  ))
    (image.image as NetworkImage).url,
];

/// The composed segment tiles' titles, in rendered order — the
/// view names the builder will save.
List<String> _segmentTitles(WidgetTester tester) {
  final tiles = find.descendant(
    of: _compositionSection(),
    matching: find.byType(ListTile),
  );

  return [
    for (final element in tester.elementList(tiles))
      ((element.widget as ListTile).title as Text).data!,
  ];
}

/// Adds a catalog view by its add action.
Future<void> _addView(WidgetTester tester, String view) async {
  await tester.tap(find.byTooltip('Add $view'));
  await tester.pumpAndSettle();
}

/// Opens the timing dialog of a composed segment.
Future<void> _openTimingEditor(WidgetTester tester, String view) async {
  await tester.tap(find.byTooltip('Edit $view timing'));
  await tester.pumpAndSettle();
}

/// Picks [option] in the timing dialog's [field] dropdown —
/// "Duration" is the first dropdown, "Refresh" the second.
Future<void> _pickTimingOption(
  WidgetTester tester, {
  required String field,
  required String option,
}) async {
  final dropdowns = find.descendant(
    of: find.byType(AlertDialog),
    matching: find.byType(DropdownButtonFormField<String>),
  );
  final dropdown = field == 'Duration' ? dropdowns.first : dropdowns.last;
  await tester.tap(dropdown);
  await tester.pumpAndSettle();

  // The open menu's item renders above the dropdown's own selected
  // text, so the last match is the menu's.
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
}

/// Picks [option] in the preview-calendar dropdown.
Future<void> _pickPreviewCalendar(WidgetTester tester, String option) async {
  await tester.tap(find.byType(DropdownButtonFormField<String>));
  await tester.pumpAndSettle();

  // The open menu's item renders above the dropdown's own selected
  // text, so the last match is the menu's.
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
}

/// The `calendar` query parameter of a preview URL, null when the
/// URL carries none — the server's no-content state.
String? _calendarParameter(String url) =>
    Uri.parse(url).queryParameters['calendar'];

/// The rendered preview URL whose own panel parameter is [panel] —
/// the rendered rows fold the bus aliases, so catalog positions do
/// not line up with rendered order.
String _previewUrlForPanel(List<String> urls, String panel) =>
    urls.firstWhere((url) => Uri.parse(url).queryParameters['panel'] == panel);

void main() {
  setUp(() {
    // The controller's 500ms debounce schedules a Timer, which the
    // fake-async test binding neither fires nor forgives; a zero
    // interval fires the visibility callbacks at the end of every
    // frame instead.
    VisibilityDetectorController.instance.updateInterval = Duration.zero;
  });

  testWidgets(
    'the offered catalog renders every available view grouped by source',
    (tester) async {
      await _pumpBuilder(tester, api: _FakeBoardApi());

      // The dot-less bus aliases fold into one Bus group with Map,
      // Progress, and a single Schedule row — no lowercase alias
      // rows and no separate Schedule group.
      expect(find.text('Bus'), findsOneWidget);
      expect(find.text('Schedule'), findsOneWidget);
      expect(find.text('Map'), findsOneWidget);
      expect(find.text('Progress'), findsOneWidget);
      expect(find.text('bus'), findsNothing);
      expect(find.text('schedule'), findsNothing);

      // The lone weather view renders as itself, without a heading
      // repeating its name.
      expect(find.text('Weather'), findsOneWidget);

      // The calendar views keep their group heading and are offered
      // alongside the rest.
      expect(find.text('Calendar'), findsOneWidget);
      expect(find.text('Countdown'), findsOneWidget);
      expect(find.text('Grid'), findsOneWidget);
      expect(find.text('Reveal'), findsOneWidget);
      expect(find.text('Content'), findsOneWidget);
      expect(find.byTooltip('Add calendar.grid'), findsOneWidget);
      expect(find.byTooltip('Add calendar.countdown'), findsOneWidget);
      expect(find.byTooltip('Add calendar.reveal'), findsOneWidget);
      expect(find.byTooltip('Add calendar.content'), findsOneWidget);

      // No flat dotted view name renders as a tile title.
      expect(find.text('bus.map'), findsNothing);

      // The group headings read as headings: larger than the item
      // titles beneath them.
      final heading = tester.widget<Text>(find.text('Bus'));
      final item = tester.widget<Text>(find.text('Map'));
      expect(heading.style!.fontSize!, greaterThan(item.style!.fontSize!));
    },
  );

  testWidgets('offered views render their preview images', (tester) async {
    final api = _FakeBoardApi()
      ..timelineResponse = _timeline(viewPreviews: _allPreviews());

    await withMockNetworkImages(() async {
      await _pumpBuilder(tester, api: api);

      // Every offered tile fetches its view's live panel render
      // once the tile is on screen — none settles for a placeholder.
      final scope = _viewsSection();
      expect(_renderedPreviewUrls(tester, scope), [
        _previewUrl('weather'),
        _previewUrl('bus'),
        _previewUrl('bus.map'),
        _previewUrl('bus.progress'),
        _previewUrl('calendar.countdown'),
        _previewUrl('calendar.grid'),
        _previewUrl('calendar.reveal'),
        _previewUrl('calendar.content'),
      ]);
      expect(
        find.descendant(of: scope, matching: _previewPlaceholder()),
        findsNothing,
      );
    });
  });

  testWidgets(
    'a view without a preview URL keeps its placeholder and stays composable',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpBuilder(tester, api: api);

      // No preview URLs at all: every tile shows the neutral
      // placeholder beside its name and add action.
      expect(
        find.descendant(of: _viewsSection(), matching: _previewPlaceholder()),
        findsNWidgets(8),
      );

      await _addView(tester, 'weather');

      // The composed tile carries the same placeholder beside its
      // actions.
      expect(
        find.descendant(
          of: _compositionSection(),
          matching: _previewPlaceholder(),
        ),
        findsOneWidget,
      );

      await tester.enterText(find.byType(TextField), 'no-previews');
      await tester.tap(find.text('Create preset'));
      await tester.pumpAndSettle();

      // The preset saves regardless.
      expect(api.createPresetCalls, 1);
      expect(
        api.lastCreatedSegments!.map((segment) => segment.toExpression()),
        ['weather'],
      );
    },
  );

  testWidgets(
    'a preview that fails to load degrades to the placeholder and stays composable',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(tester, api: api);

        // Every render 404s: the tiles fall back to the neutral
        // placeholder instead of an error.
        expect(
          find.descendant(of: _viewsSection(), matching: _previewPlaceholder()),
          findsNWidgets(8),
        );

        await _addView(tester, 'bus.map');
        await tester.enterText(find.byType(TextField), 'broken-previews');
        await tester.tap(find.text('Create preset'));
        await tester.pumpAndSettle();

        expect(api.createPresetCalls, 1);
        expect(
          api.lastCreatedSegments!.map((segment) => segment.toExpression()),
          ['bus.map'],
        );
      }, failUrls: {for (final view in _catalog) _previewUrl(view)});
    },
  );

  testWidgets(
    'a composed segment shows its preview without disturbing reorder or timing edits',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(tester, api: api);

        await _addView(tester, 'weather');
        await _addView(tester, 'bus.map');

        // Both composed tiles carry their preview beside the drag,
        // timing, and removal actions.
        expect(_renderedPreviewUrls(tester, _compositionSection()), [
          _previewUrl('weather'),
          _previewUrl('bus.map'),
        ]);

        // Timing still edits and adopts onto the tile.
        await _openTimingEditor(tester, 'weather');
        await _pickTimingOption(tester, field: 'Duration', option: '1 minute');
        await tester.tap(find.text('Save'));
        await tester.pumpAndSettle();
        expect(find.text('1m'), findsOneWidget);

        // Reorder still moves the tile.
        final start = tester.getCenter(
          find
              .descendant(
                of: _compositionSection(),
                matching: find.byIcon(Icons.drag_handle),
              )
              .first,
        );
        final endY = tester.getBottomLeft(find.text('bus.map')).dy + 40;
        final gesture = await tester.startGesture(start);
        await tester.pump();
        for (var step = 0; step < 8; step++) {
          await gesture.moveBy(Offset(0, (endY - start.dy) / 8));
          await tester.pump(const Duration(milliseconds: 50));
        }
        await tester.pumpAndSettle();
        await gesture.up();
        await tester.pumpAndSettle();

        // The reorder kept the timing label and both previews.
        expect(_segmentTitles(tester), ['bus.map', 'weather']);
        expect(find.text('1m'), findsOneWidget);
        expect(_renderedPreviewUrls(tester, _compositionSection()), [
          _previewUrl('bus.map'),
          _previewUrl('weather'),
        ]);

        await tester.enterText(find.byType(TextField), 'Composed');
        await tester.tap(find.text('Create preset'));
        await tester.pumpAndSettle();

        expect(api.createPresetCalls, 1);
        expect(
          api.lastCreatedSegments!.map((segment) => segment.toExpression()),
          ['bus.map', 'weather:1m'],
        );
      });
    },
  );

  testWidgets('calendar views are offered and savable', (tester) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'calendar.grid');

    // The added view lands in the composed list.
    expect(find.text('calendar.grid'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'board-views');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    // The create dispatches the named, composed preset and the
    // builder pops back to where it was opened from.
    expect(api.createPresetCalls, 1);
    expect(api.lastCreatedName, 'board-views');
    expect(api.lastCreatedSegments!.map((segment) => segment.toExpression()), [
      'calendar.grid',
    ]);
    expect(find.text('Board window'), findsOneWidget);
    expect(find.text('Preset created'), findsOneWidget);
  });

  testWidgets(
    'a composed preset saves and reopens with the same views in the same order',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpBuilder(tester, api: api);

      await _addView(tester, 'weather');
      await _addView(tester, 'calendar.grid');
      expect(_segmentTitles(tester), ['weather', 'calendar.grid']);

      await tester.enterText(find.byType(TextField), 'Mixed');
      await tester.tap(find.text('Create preset'));
      await tester.pumpAndSettle();
      expect(api.createPresetCalls, 1);

      // Reopening the stored preset in the builder prefills it with
      // the same views in the same order.
      await _pumpBuilder(tester, api: api, presetName: 'Mixed');
      expect(_segmentTitles(tester), ['weather', 'calendar.grid']);
    },
  );

  testWidgets(
    "a stored preset's segments prefill the builder and round-trip through update",
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(
          presets: const [
            BoardPreset(
              name: 'Evening',
              order: ['bus.map:90s:30s', 'weather'],
              builtIn: false,
            ),
          ],
        );

      await _pumpBuilder(tester, api: api, presetName: 'Evening');

      // The edit variant shows the stored name as fixed text, not a
      // field, and the parsed segments with their stored timing.
      expect(find.text('Edit preset'), findsOneWidget);
      expect(find.text('Evening'), findsOneWidget);
      expect(find.byType(TextField), findsNothing);
      expect(_segmentTitles(tester), ['bus.map', 'weather']);
      expect(find.text('90s every 30s'), findsOneWidget);

      await tester.tap(find.text('Save preset'));
      await tester.pumpAndSettle();

      // The update dispatches the parsed segments unchanged, and the
      // builder pops on the acknowledgement.
      expect(api.updatePresetCalls, 1);
      expect(api.lastUpdatedName, 'Evening');
      expect(
        api.lastUpdatedSegments!.map((segment) => segment.toExpression()),
        ['bus.map:90s:30s', 'weather'],
      );
      expect(find.text('Board window'), findsOneWidget);
      expect(find.text('Preset updated'), findsOneWidget);
    },
  );

  testWidgets(
    'drag-to-reorder moves a segment and the save carries the new order',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpBuilder(tester, api: api);

      await _addView(tester, 'weather');
      await _addView(tester, 'bus.map');
      await _addView(tester, 'calendar.grid');
      expect(_segmentTitles(tester), ['weather', 'bus.map', 'calendar.grid']);

      // Drag the first tile's handle past the last tile. The drag
      // needs pumped steps between the moves so the list tracks the
      // gesture and commits the reorder on release.
      final start = tester.getCenter(
        find
            .descendant(
              of: _compositionSection(),
              matching: find.byIcon(Icons.drag_handle),
            )
            .first,
      );
      final endY = tester.getBottomLeft(find.text('calendar.grid')).dy + 40;
      final gesture = await tester.startGesture(start);
      await tester.pump();
      for (var step = 0; step < 8; step++) {
        await gesture.moveBy(Offset(0, (endY - start.dy) / 8));
        await tester.pump(const Duration(milliseconds: 50));
      }
      await tester.pumpAndSettle();
      await gesture.up();
      await tester.pumpAndSettle();

      // The reorder is local until the save dispatches it.
      expect(_segmentTitles(tester), ['bus.map', 'calendar.grid', 'weather']);
      expect(api.createPresetCalls, 0);

      await tester.enterText(find.byType(TextField), 'Shuffled');
      await tester.tap(find.text('Create preset'));
      await tester.pumpAndSettle();

      expect(api.createPresetCalls, 1);
      expect(
        api.lastCreatedSegments!.map((segment) => segment.toExpression()),
        ['bus.map', 'calendar.grid', 'weather'],
      );
    },
  );

  testWidgets('a segment can be removed and the save carries the rest', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'weather');
    await _addView(tester, 'bus.map');

    await tester.tap(find.byTooltip('Remove weather'));
    await tester.pumpAndSettle();

    expect(_segmentTitles(tester), ['bus.map']);
    expect(
      find.text('Weather'),
      findsOneWidget,
    ); // still offered in the catalog

    await tester.enterText(find.byType(TextField), 'one-view');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    expect(api.createPresetCalls, 1);
    expect(api.lastCreatedSegments!.map((segment) => segment.toExpression()), [
      'bus.map',
    ]);
  });

  testWidgets('an empty composition starts with the empty state', (
    tester,
  ) async {
    await _pumpBuilder(tester, api: _FakeBoardApi());

    expect(find.text('No views composed yet'), findsOneWidget);
  });

  testWidgets(
    'saving an empty composition explains locally and sends nothing',
    (tester) async {
      final api = _FakeBoardApi();
      await _pumpBuilder(tester, api: api);

      await tester.enterText(find.byType(TextField), 'empty-preset');
      await tester.tap(find.text('Create preset'));
      await tester.pumpAndSettle();

      // The guard explains the empty composition and no request went
      // out; the builder stays open.
      expect(
        find.text(
          'A preset needs at least one view — compose one from the '
          'catalog before saving.',
        ),
        findsOneWidget,
      );
      expect(api.createPresetCalls, 0);
      expect(find.text('New preset'), findsOneWidget);
    },
  );

  testWidgets('a composition beyond the server maximum is explained locally', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    // The server holds at most 20 views per preset; push past it.
    for (var i = 0; i < 21; i++) {
      await _addView(tester, 'weather');
    }

    await tester.enterText(find.byType(TextField), 'big-preset');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    expect(
      find.text('A preset holds at most 20 views — remove some before saving.'),
      findsOneWidget,
    );
    expect(api.createPresetCalls, 0);
    expect(find.text('New preset'), findsOneWidget);
  });

  testWidgets('an invalid name shows the rule before any request', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'weather');
    await tester.enterText(find.byType(TextField), 'Bad Name!');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    // The name rule is explained locally and nothing was sent.
    expect(
      find.text(
        'Preset names use lower-case letters, digits, and hyphens, '
        '1-32 characters, starting with a letter or digit.',
      ),
      findsOneWidget,
    );
    expect(api.createPresetCalls, 0);
    expect(find.text('New preset'), findsOneWidget);
  });

  testWidgets('offered timings save with the preset and reappear on reopen', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'weather');
    await _openTimingEditor(tester, 'weather');
    await _pickTimingOption(tester, field: 'Duration', option: '1 minute');
    await _pickTimingOption(tester, field: 'Refresh', option: '30 seconds');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    // The dialog adopts onto the tile, rendered the way the
    // server renders durations.
    expect(find.byType(AlertDialog), findsNothing);
    expect(find.text('1m every 30s'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'Timed');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    expect(api.createPresetCalls, 1);
    expect(api.lastCreatedSegments!.map((segment) => segment.toExpression()), [
      'weather:1m:30s',
    ]);

    // Reopening the stored preset recovers the timing.
    await _pumpBuilder(tester, api: api, presetName: 'Timed');
    expect(find.text('1m every 30s'), findsOneWidget);
  });

  testWidgets('a custom timing round-trips through save and reopen', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'weather');
    await _openTimingEditor(tester, 'weather');
    await _pickTimingOption(tester, field: 'Duration', option: 'Custom…');

    // The custom field reveals, and an off-list value is accepted.
    await tester.enterText(find.byType(TextFormField), '45');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.text('45s'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'Odd');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    expect(api.lastCreatedSegments!.map((segment) => segment.toExpression()), [
      'weather:45s',
    ]);

    await _pumpBuilder(tester, api: api, presetName: 'Odd');
    expect(find.text('45s'), findsOneWidget);
  });

  testWidgets('an invalid custom timing is explained without a request', (
    tester,
  ) async {
    final api = _FakeBoardApi();
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'weather');
    await _openTimingEditor(tester, 'weather');
    await _pickTimingOption(tester, field: 'Duration', option: 'Custom…');
    await tester.enterText(find.byType(TextFormField), '0');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    // The dialog explains the field and stays open; no request was
    // sent and the composition is untouched.
    expect(
      find.text('Enter a whole number of seconds above 0'),
      findsOneWidget,
    );
    expect(find.byType(AlertDialog), findsOneWidget);
    expect(api.createPresetCalls, 0);

    // Canceling keeps the segment untimed.
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(_segmentTitles(tester), ['weather']);
  });

  testWidgets("reordering retains the retained segments' timings", (
    tester,
  ) async {
    final api = _FakeBoardApi()
      ..timelineResponse = _timeline(
        presets: const [
          BoardPreset(
            name: 'Timed',
            order: ['weather:1m:30s', 'bus.map:90s'],
            builtIn: false,
          ),
        ],
      );

    await _pumpBuilder(tester, api: api, presetName: 'Timed');

    // Drag the first tile past the last.
    final start = tester.getCenter(
      find
          .descendant(
            of: _compositionSection(),
            matching: find.byIcon(Icons.drag_handle),
          )
          .first,
    );
    final endY = tester.getBottomLeft(find.text('bus.map')).dy + 40;
    final gesture = await tester.startGesture(start);
    await tester.pump();
    for (var step = 0; step < 8; step++) {
      await gesture.moveBy(Offset(0, (endY - start.dy) / 8));
      await tester.pump(const Duration(milliseconds: 50));
    }
    await tester.pumpAndSettle();
    await gesture.up();
    await tester.pumpAndSettle();

    // Both tiles keep their stored timing through the reorder.
    expect(_segmentTitles(tester), ['bus.map', 'weather']);
    expect(find.text('90s'), findsOneWidget);
    expect(find.text('1m every 30s'), findsOneWidget);

    await tester.tap(find.text('Save preset'));
    await tester.pumpAndSettle();

    expect(api.updatePresetCalls, 1);
    expect(api.lastUpdatedSegments!.map((segment) => segment.toExpression()), [
      'bus.map:90s',
      'weather:1m:30s',
    ]);
  });

  testWidgets(
    'the preview calendar defaults to none and the calendar previews stay parameter-less',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(
          tester,
          api: api,
          calendarApi: _FakeCalendarApi(
            calendars: [_calendar('advent', 'Advent')],
          ),
        );

        // The default choice is no calendar, and every preview URL
        // — calendar views included — carries no calendar parameter,
        // so the calendar previews render the no-content state.
        expect(find.text('No calendar'), findsOneWidget);
        for (final url in _renderedPreviewUrls(tester, _viewsSection())) {
          expect(_calendarParameter(url), isNull);
        }
      });
    },
  );

  testWidgets(
    'choosing a calendar refetches the calendar previews with the calendar parameter',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(
          tester,
          api: api,
          calendarApi: _FakeCalendarApi(
            calendars: [
              _calendar('advent', 'Advent'),
              _calendar('summer', 'Summer'),
            ],
          ),
        );

        await _pickPreviewCalendar(tester, 'Advent');

        // The listing offered the server's calendars and the choice
        // landed: the closed dropdown now shows the picked calendar.
        expect(find.text('Advent'), findsOneWidget);

        // The calendar views' previews refetch with the calendar
        // parameter — the render of the chosen calendar's content —
        // and switching to the other calendar moves them again.
        final urls = _renderedPreviewUrls(tester, _viewsSection());
        for (final view in const ['calendar.countdown', 'calendar.grid']) {
          expect(_calendarParameter(_previewUrlForPanel(urls, view)), 'advent');
        }

        await _pickPreviewCalendar(tester, 'Summer');

        final refetched = _renderedPreviewUrls(tester, _viewsSection());
        expect(
          _calendarParameter(_previewUrlForPanel(refetched, 'calendar.reveal')),
          'summer',
        );
      });
    },
  );

  testWidgets(
    'non-calendar previews do not change when the preview calendar changes',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(
          tester,
          api: api,
          calendarApi: _FakeCalendarApi(
            calendars: [_calendar('advent', 'Advent')],
          ),
        );

        final before = _renderedPreviewUrls(tester, _viewsSection());

        await _pickPreviewCalendar(tester, 'Advent');

        // The non-calendar views keep their exact URLs; only the
        // calendar views' previews gained the parameter. The rendered
        // rows fold the bus aliases, so the calendar check reads the
        // URL's own panel parameter rather than the catalog order.
        final after = _renderedPreviewUrls(tester, _viewsSection());
        expect(after, hasLength(before.length));
        for (var i = 0; i < before.length; i++) {
          final panel = Uri.parse(before[i]).queryParameters['panel']!;
          if (panel.startsWith('calendar.')) {
            expect(_calendarParameter(after[i]), 'advent');
          } else {
            expect(after[i], before[i]);
          }
        }
      });
    },
  );

  testWidgets(
    'a failed calendar listing keeps the choice at none and the calendar previews parameter-less',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());
      final calendarApi = _FakeCalendarApi(
        listError: const HttpException('boom'),
      );

      await withMockNetworkImages(() async {
        await _pumpBuilder(tester, api: api, calendarApi: calendarApi);

        // The listing failed once, the choice stayed at no calendar
        // with nothing to offer, and the previews kept degrading to
        // the no-content state.
        expect(calendarApi.listCalls, 1);
        expect(find.text('No calendar'), findsOneWidget);
        for (final url in _renderedPreviewUrls(tester, _viewsSection())) {
          expect(_calendarParameter(url), isNull);
        }
      });
    },
  );

  testWidgets('a failing create keeps the composition and explains inline', (
    tester,
  ) async {
    final api = _FakeBoardApi()
      ..createError = const HttpException(
        'API request failed (500): server rejected the create',
      );
    await _pumpBuilder(tester, api: api);

    await _addView(tester, 'calendar.grid');
    await tester.enterText(find.byType(TextField), 'Broken');
    await tester.tap(find.text('Create preset'));
    await tester.pumpAndSettle();

    expect(api.createPresetCalls, 1);

    // The raw exception text stays out of the UI; the mapped
    // sentence explains the failure, and the builder stays open
    // with its composition intact.
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Broken'), findsOneWidget);
    expect(_segmentTitles(tester), ['calendar.grid']);
  });

  testWidgets('tapping an offered view preview expands it full-screen', (
    tester,
  ) async {
    final api = _FakeBoardApi()
      ..timelineResponse = _timeline(viewPreviews: _allPreviews());

    await withMockNetworkImages(() async {
      await _pumpBuilder(tester, api: api);
      await _settlePreviewLoads(tester, _viewsSection());

      // Tap the weather tile's loaded preview.
      await tester.tap(
        find
            .descendant(of: _viewsSection(), matching: find.byType(Image))
            .first,
      );
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsOneWidget);

      // Dismissing returns to the builder with its actions usable.
      await tester.tap(find.byTooltip('Close preview'));
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsNothing);
      expect(find.text('New preset'), findsOneWidget);

      await _addView(tester, 'weather');
      expect(_segmentTitles(tester), ['weather']);
    });
  });

  testWidgets('tapping a composed segment preview expands it full-screen', (
    tester,
  ) async {
    final api = _FakeBoardApi()
      ..timelineResponse = _timeline(viewPreviews: _allPreviews());

    await withMockNetworkImages(() async {
      await _pumpBuilder(tester, api: api);
      await _addView(tester, 'weather');
      await _settlePreviewLoads(tester, _compositionSection());

      await tester.tap(
        find
            .descendant(of: _compositionSection(), matching: find.byType(Image))
            .first,
      );
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsOneWidget);

      await tester.tap(find.byTooltip('Close preview'));
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsNothing);

      // The tile's actions still work after the dismiss.
      await tester.tap(find.byTooltip('Remove weather'));
      await tester.pumpAndSettle();
      expect(_segmentTitles(tester), isEmpty);
    });
  });

  testWidgets(
    'a preview that fails to load keeps its placeholder and does not expand',
    (tester) async {
      final api = _FakeBoardApi()
        ..timelineResponse = _timeline(viewPreviews: _allPreviews());

      await withMockNetworkImages(() async {
        await _pumpBuilder(tester, api: api);

        // Every render 404s: the offered tiles keep their
        // placeholders, and tapping one expands nothing.
        final offered = find.descendant(
          of: _viewsSection(),
          matching: _previewPlaceholder(),
        );
        expect(offered, findsNWidgets(8));

        await tester.tap(offered.first);
        await tester.pumpAndSettle();
        expect(find.byType(ExpandablePreview), findsNothing);

        // A composed segment's failing preview is inert too.
        await _addView(tester, 'bus.map');

        final composed = find.descendant(
          of: _compositionSection(),
          matching: _previewPlaceholder(),
        );
        expect(composed, findsOneWidget);

        await tester.tap(composed);
        await tester.pumpAndSettle();
        expect(find.byType(ExpandablePreview), findsNothing);
      }, failUrls: {for (final view in _catalog) _previewUrl(view)});
    },
  );
}
