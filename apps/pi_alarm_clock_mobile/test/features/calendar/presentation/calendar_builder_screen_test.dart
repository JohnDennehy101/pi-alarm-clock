import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/media_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_entry.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_builder_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:provider/provider.dart';

final _santa = MediaItem(
  id: 'media-1',
  name: 'santa',
  byteSize: 2048,
  createdAt: DateTime.utc(2026, 1, 2, 3, 4, 5),
  url: 'http://10.0.0.2:9000/media/media-1.jpg',
  previewUrl: 'http://10.0.0.2:9000/media/thumbs/media-1.jpg',
  referencedBy: [],
);

final _reindeer = MediaItem(
  id: 'media-2',
  name: 'reindeer',
  byteSize: 4096,
  createdAt: DateTime.utc(2026, 1, 3, 3, 4, 5),
  url: 'http://10.0.0.2:9000/media/media-2.jpg',
  previewUrl: 'http://10.0.0.2:9000/media/thumbs/media-2.jpg',
  referencedBy: [],
);

final _door25 = MediaItem(
  id: 'media-9',
  name: 'door25',
  byteSize: 8192,
  createdAt: DateTime.utc(2026, 1, 4, 3, 4, 5),
  url: 'http://10.0.0.2:9000/media/media-9.jpg',
  previewUrl: 'http://10.0.0.2:9000/media/thumbs/media-9.jpg',
  referencedBy: [],
);

/// The stored calendar the edit variant prefills from: its name,
/// range, and ordered pool.
const _stored = CalendarInfo(
  id: 'summer-1',
  name: 'Summer',
  type: 'standard',
  startDate: '2026-06-01',
  endDate: '2026-08-31',
  summary: CalendarContentSummary(poolItems: 2, entries: 0, assignments: 0),
  pool: ['media-2', 'media-1'],
);

/// Fake [CalendarApi] covering the surfaces the builder touches: the
/// single-calendar read the edit prefill runs, and the create/update
/// calls with their captured drafts and acknowledged answers. Every
/// other endpoint is unimplemented.
class _FakeCalendarApi implements CalendarApi {
  List<CalendarInfo> calendars = const [];

  /// The stored calendar getCalendar answers with.
  CalendarInfo? fetched;

  /// The calendars create and update acknowledge with.
  CalendarInfo? created;
  CalendarInfo? updated;

  Object? fetchError;
  Object? createError;
  Object? updateError;

  int listCalls = 0;
  int fetchCalls = 0;
  int createCalls = 0;
  int updateCalls = 0;

  final fetchedIds = <String>[];
  final createdDrafts = <CalendarDraft>[];
  final updatedIds = <String>[];
  final updatedDrafts = <CalendarDraft>[];

  @override
  Future<List<CalendarInfo>> listCalendars() async {
    listCalls++;

    return calendars;
  }

  @override
  Future<CalendarInfo> getCalendar(String id) async {
    fetchedIds.add(id);
    fetchCalls++;

    if (fetchError != null) throw fetchError!;

    return fetched!;
  }

  @override
  Future<CalendarInfo> createCalendar(CalendarDraft draft) async {
    createdDrafts.add(draft);
    createCalls++;

    if (createError != null) throw createError!;

    return created!;
  }

  @override
  Future<CalendarInfo> updateCalendar(String id, CalendarDraft draft) async {
    updatedIds.add(id);
    updatedDrafts.add(draft);
    updateCalls++;

    if (updateError != null) throw updateError!;

    return updated!;
  }

  @override
  Future<void> deleteCalendar(String id) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<void> deleteEntry(String calendarId, String date) {
    throw UnimplementedError();
  }

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) {
    throw UnimplementedError();
  }

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) {
    throw UnimplementedError();
  }

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(String calendarId) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    throw UnimplementedError();
  }

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) {
    throw UnimplementedError();
  }
}

/// Fake [MediaApi] covering the surfaces the builder touches: the
/// library listing the picker and the prefill resolve against, and
/// the upload with its captured arguments and acknowledged item.
/// Delete is unimplemented — the builder never deletes.
class _FakeMediaApi implements MediaApi {
  List<MediaItem> items = [_santa, _reindeer];

  /// The item a successful upload acknowledges.
  MediaItem uploadedItem = _door25;

  Object? listError;
  Object? uploadError;

  int listCalls = 0;
  int uploadCalls = 0;

  String? lastUploadFilename;
  List<int>? lastUploadBytes;

  @override
  Future<List<MediaItem>> listMedia() async {
    listCalls++;

    if (listError != null) throw listError!;

    return items;
  }

  @override
  Future<MediaItem> uploadMedia({
    required String filename,
    required List<int> bytes,
  }) async {
    uploadCalls++;
    lastUploadFilename = filename;
    lastUploadBytes = bytes;

    if (uploadError != null) throw uploadError!;

    return uploadedItem;
  }

  @override
  Future<void> deleteMedia(String id) {
    throw UnimplementedError();
  }
}

/// The pick the upload action runs: one image ready to upload.
const _picked = (filename: 'door25.jpg', bytes: [1, 2, 3, 4]);

Future<PickedImage?> _pick() async => _picked;

/// Sets a tall viewport so the builder's column fits without
/// scrolling.
void _setupViewport(WidgetTester tester) {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);
}

/// The provider wiring the app gives the builder: the list controller
/// and the media library controller, both on the fakes.
Widget _wrap(
  CalendarController calendars,
  MediaController media,
  Widget child,
) {
  return MultiProvider(
    providers: [
      ChangeNotifierProvider<CalendarController>.value(value: calendars),
      ChangeNotifierProvider<MediaController>.value(value: media),
    ],
    child: child,
  );
}

/// Pumps the builder on a bare MaterialApp, the create variant by
/// default; [calendarId] switches it to the edit variant.
Future<void> _pumpBuilder(
  WidgetTester tester, {
  required _FakeCalendarApi calendars,
  required _FakeMediaApi media,
  String? calendarId,
  Future<PickedImage?> Function()? pickImage,
}) async {
  _setupViewport(tester);

  await tester.pumpWidget(
    _wrap(
      CalendarController(calendars),
      MediaController(media),
      MaterialApp(
        home: CalendarBuilderScreen(
          calendarId: calendarId,
          pickImage: pickImage,
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

/// Pumps the routed tree the list screen navigates within: the
/// calendar list with the builder pushed above it, so a composed
/// calendar's acknowledged adoption lands on the list the task says
/// it appears in.
Future<void> _pumpRouted(
  WidgetTester tester, {
  required _FakeCalendarApi calendars,
  required _FakeMediaApi media,
}) async {
  _setupViewport(tester);

  final router = GoRouter(
    initialLocation: '/manage/calendar',
    routes: [
      GoRoute(
        path: '/manage/calendar',
        builder: (context, state) => const Scaffold(body: CalendarScreen()),
        routes: [
          GoRoute(
            path: 'builder',
            builder: (context, state) => CalendarBuilderScreen(
              calendarId: state.uri.queryParameters['calendar'],
              pickImage: _pick,
            ),
          ),
        ],
      ),
    ],
  );

  await tester.pumpWidget(
    _wrap(
      CalendarController(calendars),
      MediaController(media),
      MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();
}

/// Pumps the builder alone on a router, so its save's pop has a
/// router to pop through.
Future<void> _pumpRoutedBuilder(
  WidgetTester tester, {
  required _FakeCalendarApi calendars,
  required _FakeMediaApi media,
  String? calendarId,
  Future<PickedImage?> Function()? pickImage,
}) async {
  _setupViewport(tester);

  final router = GoRouter(
    initialLocation: '/manage/calendar',
    routes: [
      GoRoute(
        path: '/manage/calendar',
        builder: (context, state) => const Scaffold(body: Text('List')),
      ),
      GoRoute(
        path: '/builder',
        builder: (context, state) =>
            CalendarBuilderScreen(calendarId: calendarId, pickImage: pickImage),
      ),
    ],
  );

  await tester.pumpWidget(
    _wrap(
      CalendarController(calendars),
      MediaController(media),
      MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();

  // The builder is a pushed route in production, so the test pushes
  // it over the list for its save to pop back to.
  router.push('/builder');
  await tester.pumpAndSettle();
}

/// Opens the library picker sheet from the builder's pool section.
Future<void> _openPicker(WidgetTester tester) async {
  await tester.tap(find.text('Pick from library'));
  await tester.pumpAndSettle();
}

/// Dismisses the picker sheet through its barrier.
Future<void> _closePicker(WidgetTester tester) async {
  await tester.tapAt(const Offset(10, 10));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('a composed calendar saves and appears in the list', (
    tester,
  ) async {
    final calendars = _FakeCalendarApi()
      ..created = const CalendarInfo(
        id: 'new-1',
        name: 'Summer',
        type: 'standard',
        startDate: '2026-06-01',
        endDate: '2026-08-31',
        summary: CalendarContentSummary(
          poolItems: 2,
          entries: 0,
          assignments: 0,
        ),
      );
    final media = _FakeMediaApi();

    await _pumpRouted(tester, calendars: calendars, media: media);

    expect(find.text('No calendars yet'), findsOneWidget);

    await tester.tap(find.byTooltip('New calendar'));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField), 'Summer');
    await tester.tap(find.text('Standard'));
    await tester.pumpAndSettle();

    await _openPicker(tester);
    await tester.tap(find.text('santa'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('reindeer'));
    await tester.pumpAndSettle();
    await _closePicker(tester);

    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();

    // The acknowledged create adopts into the list the screen shows.
    expect(calendars.createCalls, 1);
    final draft = calendars.createdDrafts.single;
    expect(draft.name, 'Summer');
    expect(draft.type, 'standard');
    expect(draft.pool, ['media-1', 'media-2']);

    expect(find.text('Summer'), findsOneWidget);
    expect(find.textContaining('2 pool items'), findsOneWidget);
  });

  testWidgets('edit mode prefills name, type, range, and pool', (tester) async {
    final calendars = _FakeCalendarApi()..fetched = _stored;
    final media = _FakeMediaApi();

    await _pumpBuilder(
      tester,
      calendars: calendars,
      media: media,
      calendarId: 'summer-1',
    );

    expect(calendars.fetchedIds, ['summer-1']);
    expect(find.text('Edit calendar'), findsOneWidget);
    expect(find.text('Summer'), findsOneWidget);
    // The stored calendar's type shows as the selector's choice.
    final selector = tester.widget<SegmentedButton<String>>(
      find.byType(SegmentedButton<String>),
    );
    expect(selector.selected, contains('standard'));
    expect(find.text('2026-06-01'), findsOneWidget);
    expect(find.text('2026-08-31'), findsOneWidget);

    // The pool renders in the stored order, not the library's.
    final reindeerY = tester.getTopLeft(find.text('reindeer')).dy;
    final santaY = tester.getTopLeft(find.text('santa')).dy;
    expect(reindeerY, lessThan(santaY));
  });

  testWidgets('an invalid state is explained without a request', (
    tester,
  ) async {
    final calendars = _FakeCalendarApi();
    final media = _FakeMediaApi();

    await _pumpBuilder(tester, calendars: calendars, media: media);

    // The empty name never reaches the server.
    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();
    expect(find.text('Name the calendar before saving.'), findsOneWidget);
    expect(calendars.createCalls, 0);

    // The unchosen type never reaches the server either.
    await tester.enterText(find.byType(TextField), 'Summer');
    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();
    expect(
      find.text("Choose the calendar's type before saving."),
      findsOneWidget,
    );
    expect(calendars.createCalls, 0);

    // The empty pool never reaches the server.
    await tester.tap(find.text('Standard'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();
    expect(
      find.text('A calendar needs at least one image in its content pool.'),
      findsOneWidget,
    );
    expect(calendars.createCalls, 0);

    // The inverted range never reaches the server: start on the 28th
    // of this month, end on the 15th.
    await tester.tap(find.text('Start date'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('28').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('End date'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('15'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();
    expect(
      find.text('The end date must fall on or after the start date.'),
      findsOneWidget,
    );
    expect(calendars.createCalls, 0);
    expect(calendars.updateCalls, 0);
  });

  testWidgets('a chosen type round-trips through create and edit', (
    tester,
  ) async {
    // The create variant saves the chosen type on the draft.
    final createApi = _FakeCalendarApi()
      ..created = const CalendarInfo(
        id: 'advent-1',
        name: 'Holidays',
        type: 'advent',
        startDate: '2026-12-01',
        endDate: '2026-12-24',
        summary: CalendarContentSummary(
          poolItems: 1,
          entries: 0,
          assignments: 0,
        ),
      );
    final media = _FakeMediaApi();

    await _pumpRoutedBuilder(
      tester,
      calendars: createApi,
      media: media,
      pickImage: _pick,
    );

    await tester.enterText(find.byType(TextField), 'Holidays');
    await tester.tap(find.text('Advent'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Upload'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();

    expect(createApi.createCalls, 1);
    expect(createApi.createdDrafts.single.type, 'advent');

    // The edit variant prefills the stored type and saves the changed
    // one on the update draft.
    final updateApi = _FakeCalendarApi()
      ..fetched = _stored
      ..updated = const CalendarInfo(
        id: 'summer-1',
        name: 'Summer',
        type: 'advent',
        startDate: '2026-06-01',
        endDate: '2026-08-31',
        summary: CalendarContentSummary(
          poolItems: 2,
          entries: 0,
          assignments: 0,
        ),
      );

    await _pumpRoutedBuilder(
      tester,
      calendars: updateApi,
      media: _FakeMediaApi(),
      calendarId: 'summer-1',
    );

    // The stored type shows as the selector's choice before the swap.
    final selector = tester.widget<SegmentedButton<String>>(
      find.byType(SegmentedButton<String>),
    );
    expect(selector.selected, contains('standard'));

    await tester.tap(find.text('Advent'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save calendar'));
    await tester.pumpAndSettle();

    expect(updateApi.updateCalls, 1);
    expect(updateApi.updatedDrafts.single.type, 'advent');
  });

  testWidgets('tapping the chosen segment clears the type', (tester) async {
    final calendars = _FakeCalendarApi()..fetched = _stored;

    await _pumpRoutedBuilder(
      tester,
      calendars: calendars,
      media: _FakeMediaApi(),
      calendarId: 'summer-1',
    );

    // Tapping the prefilled segment clears the selection instead of
    // throwing on an empty selection.
    await tester.tap(find.text('Standard'));
    await tester.pumpAndSettle();

    final selector = tester.widget<SegmentedButton<String>>(
      find.byType(SegmentedButton<String>),
    );
    expect(selector.selected, isEmpty);

    await tester.tap(find.text('Save calendar'));
    await tester.pumpAndSettle();

    expect(
      find.text("Choose the calendar's type before saving."),
      findsOneWidget,
    );
    expect(calendars.updateCalls, 0);
  });

  testWidgets('pool picks are uploaded and retained through reorder', (
    tester,
  ) async {
    final calendars = _FakeCalendarApi()
      ..created = const CalendarInfo(
        id: 'new-1',
        name: 'Holiday',
        type: 'standard',
        startDate: '2026-12-01',
        endDate: '2026-12-24',
        summary: CalendarContentSummary(
          poolItems: 2,
          entries: 0,
          assignments: 0,
        ),
      );
    final media = _FakeMediaApi();

    await _pumpRoutedBuilder(
      tester,
      calendars: calendars,
      media: media,
      pickImage: _pick,
    );

    // The inline upload adopts the acknowledged item into the pool.
    await tester.tap(find.text('Upload'));
    await tester.pumpAndSettle();

    expect(media.uploadCalls, 1);
    expect(media.lastUploadFilename, 'door25.jpg');
    expect(media.lastUploadBytes, _picked.bytes);
    expect(find.text('door25'), findsOneWidget);

    // A library pick joins behind the uploaded item.
    await _openPicker(tester);
    await tester.tap(find.text('santa'));
    await tester.pumpAndSettle();
    await _closePicker(tester);

    // Dragging the second item's handle above the first reorders the
    // pool, and the save dispatches the reordered order. The drag
    // steps so the reorderable list sees the drag start before the
    // move crosses the slot boundary.
    final gesture = await tester.startGesture(
      tester.getCenter(find.byIcon(Icons.drag_handle).last),
    );
    await tester.pump();
    await gesture.moveBy(const Offset(0, -30));
    await tester.pump();
    await gesture.moveBy(const Offset(0, -60));
    await tester.pumpAndSettle();
    await gesture.up();
    await tester.pumpAndSettle();

    final santaY = tester.getTopLeft(find.text('santa')).dy;
    final doorY = tester.getTopLeft(find.text('door25')).dy;
    expect(santaY, lessThan(doorY));

    await tester.enterText(find.byType(TextField), 'Holiday');
    await tester.tap(find.text('Standard'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Create calendar'));
    await tester.pumpAndSettle();

    expect(calendars.createCalls, 1);
    expect(calendars.createdDrafts.single.pool, ['media-1', 'media-9']);
  });

  testWidgets('pool rows render thumbnails that expand the full-size preview', (
    tester,
  ) async {
    final calendars = _FakeCalendarApi()..fetched = _stored;
    final media = _FakeMediaApi();

    await _pumpBuilder(
      tester,
      calendars: calendars,
      media: media,
      calendarId: 'summer-1',
    );

    // Both pool rows carry their item's thumbnail. The test
    // environment cannot fetch the media server, so each settles on
    // its placeholder.
    expect(find.byType(ListTile), findsNWidgets(2));
    expect(
      find.descendant(
        of: find.byType(ListTile),
        matching: find.byIcon(Icons.image_outlined),
      ),
      findsNWidgets(2),
    );

    final santaRow = find
        .ancestor(of: find.text('santa'), matching: find.byType(ListTile))
        .first;
    await tester.tap(
      find.descendant(of: santaRow, matching: find.byType(Image)),
    );
    await tester.pumpAndSettle();

    // The thumbnail's tap expands the item's original.
    expect(find.byType(ExpandablePreview), findsOneWidget);
    expect(find.byTooltip('Close preview'), findsOneWidget);

    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsNothing);
    expect(find.text('santa'), findsOneWidget);
  });

  testWidgets(
    'picker rows render thumbnails whose tap expands the preview without toggling',
    (tester) async {
      final calendars = _FakeCalendarApi();
      final media = _FakeMediaApi();

      await _pumpBuilder(tester, calendars: calendars, media: media);
      await _openPicker(tester);

      // Each offered row carries its thumbnail; the test environment
      // cannot fetch it, so it settles on the placeholder.
      expect(
        find.descendant(
          of: find.byType(BottomSheet),
          matching: find.byIcon(Icons.image_outlined),
        ),
        findsNWidgets(2),
      );

      final santaRow = find
          .ancestor(of: find.text('santa'), matching: find.byType(ListTile))
          .first;
      await tester.tap(
        find.descendant(of: santaRow, matching: find.byType(Image)),
      );
      await tester.pumpAndSettle();

      expect(find.byType(ExpandablePreview), findsOneWidget);

      await tester.tap(find.byTooltip('Close preview'));
      await tester.pumpAndSettle();

      // The thumbnail's tap did not toggle the row's selection.
      expect(find.byIcon(Icons.check_circle), findsNothing);

      // Selection stays usable: tapping the row still checks it.
      await tester.tap(find.text('santa'));
      await tester.pumpAndSettle();
      expect(find.byIcon(Icons.check_circle), findsOneWidget);
    },
  );

  testWidgets('pool rows stay removable with their thumbnails in place', (
    tester,
  ) async {
    final calendars = _FakeCalendarApi();
    final media = _FakeMediaApi();

    await _pumpRoutedBuilder(
      tester,
      calendars: calendars,
      media: media,
      pickImage: _pick,
    );

    // The inline upload adopts the acknowledged item into the pool.
    await tester.tap(find.text('Upload'));
    await tester.pumpAndSettle();
    expect(find.text('door25'), findsOneWidget);

    // The remove action still lands on its row beside the thumbnail.
    await tester.tap(find.byTooltip('Remove from pool'));
    await tester.pumpAndSettle();

    expect(find.text('door25'), findsNothing);
    expect(find.text('No images in the pool yet'), findsOneWidget);
  });

  testWidgets('a failed prefill explains inline with a retry', (tester) async {
    final calendars = _FakeCalendarApi()
      ..fetchError = HttpException('server offline');
    final media = _FakeMediaApi();

    await _pumpBuilder(
      tester,
      calendars: calendars,
      media: media,
      calendarId: 'summer-1',
    );

    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Edit calendar'), findsOneWidget);
  });
}
