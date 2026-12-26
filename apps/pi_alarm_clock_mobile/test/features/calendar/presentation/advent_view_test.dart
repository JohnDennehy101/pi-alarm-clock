import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:plugin_platform_interface/plugin_platform_interface.dart';
import 'package:provider/provider.dart';
import 'package:video_player_platform_interface/video_player_platform_interface.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/advent_controller.dart';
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
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/advent_view_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart'
    show PickedImage;
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/clip_player.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

const _advent = CalendarInfo(
  id: 'advent',
  name: 'Advent',
  type: 'advent',
  startDate: '2025-12-01',
  endDate: '2025-12-24',
  summary: CalendarContentSummary(poolItems: 3, entries: 1, assignments: 2),
);

const _standard = CalendarInfo(
  id: 'standard',
  name: 'Birthdays',
  type: 'standard',
  startDate: '2025-01-01',
  endDate: '2025-12-31',
  summary: CalendarContentSummary(poolItems: 1, entries: 0, assignments: 0),
);

/// The day the fake loads with: the selected date shows nothing and
/// has no pinned entry.
const _bareDay = CalendarDayStatus(date: '2025-12-01', available: true);

/// The day the fake answers an entry put (and its reload) with. Its
/// message and media link differ from the values the dialog requests
/// so the tests prove the screen settles on the server's state.
const _acknowledgedEntryDay = CalendarDayStatus(
  date: '2025-12-01',
  available: true,
  entry: CalendarEntry(
    date: '2025-12-01',
    mediaId: 'media-server',
    message: 'server acknowledged message',
  ),
);

/// A day for another date, used by the browse test: the acknowledged
/// answer carries an entry with a library media link and a message.
const _browsedDay = CalendarDayStatus(
  date: '2025-12-15',
  available: true,
  entry: CalendarEntry(
    date: '2025-12-15',
    mediaId: 'media-15',
    message: 'door fifteen',
  ),
);

/// A day with a recorded assignment and no entry: the assignment is
/// the day's resolved content.
const _assignedDay = CalendarDayStatus(
  date: '2025-12-24',
  available: true,
  assignment: CalendarAssignment(date: '2025-12-24', mediaId: 'media-24'),
);

/// The proposal the fake answers the random endpoint with: it
/// reassigns 12-01 (recorded as media-01), adds unrecorded 12-02,
/// and deliberately skips 12-24 so the apply test proves uncovered
/// recorded assignments survive the merge.
const _proposal = [
  CalendarAssignment(date: '2025-12-01', mediaId: 'media-24'),
  CalendarAssignment(date: '2025-12-02', mediaId: 'media-01'),
];

/// The day the fake answers for an unassigned in-range date: the
/// would-draw the day endpoint reports, recorded by nothing.
const _wouldDrawDay = CalendarDayStatus(
  date: '2025-12-01',
  available: true,
  wouldDraw: CalendarAssignment(date: '2025-12-01', mediaId: 'media-01'),
);

MediaItem _item(String id, String name) => MediaItem(
  id: id,
  name: name,
  byteSize: 1024,
  createdAt: DateTime.utc(2025, 12, 1),
  url: 'https://server/media/$id',
  previewUrl: 'https://server/media/thumbs/$id',
  referencedBy: const ['Advent'],
);

/// Fake [CalendarApi] covering the advent view's scoped content
/// endpoints and the calendar list (for the navigation test), with
/// per-endpoint errors, call counters, last dispatched arguments,
/// and stateful answers that mirror the server: an entry put and a
/// delete clear or set the day, an assignment put merges into the
/// ledger, the random endpoint answers the fixture proposal, the
/// video status answers a queued list of statuses, and the cast
/// records its target and answers from its error slot.
class _FakeCalendarApi implements CalendarApi {
  CalendarDayStatus day = _bareDay;

  List<CalendarAssignment> assignments = const [
    CalendarAssignment(date: '2025-12-01', mediaId: 'media-01'),
    CalendarAssignment(date: '2025-12-24', mediaId: 'media-24'),
  ];

  /// When set, the load's answers are held until the completer
  /// completes, so a test can observe the screen's loading state.
  Completer<void>? hold;

  Object? dayError;
  Object? putEntryError;
  Object? deleteEntryError;
  Object? putAssignmentsError;
  Object? proposeError;

  /// The proposal the random endpoint answers with.
  List<CalendarAssignment> proposal = _proposal;

  int dayCalls = 0;
  int assignmentCalls = 0;
  int putEntryCalls = 0;
  int deleteEntryCalls = 0;
  int putAssignmentsCalls = 0;
  int listCalls = 0;
  int proposeCalls = 0;

  String? lastProposeCalendarId;

  String? lastDayCalendarId;
  String? lastDayDate;
  String? lastEntryCalendarId;
  String? lastEntryDate;
  String? lastEntryMessage;
  String? lastEntryMediaId;
  String? lastDeletedEntryCalendarId;
  String? lastDeletedEntryDate;
  String? lastAssignCalendarId;
  Map<String, String>? lastAssignments;

  /// The statuses the fake answers render-status polls with, in
  /// order; the last one repeats once the list runs out. Empty means
  /// nothing is rendering, the way the status endpoint answers a
  /// cold start.
  List<CalendarVideoStatus> videoStatuses = const [];

  Object? videoRenderError;
  Object? videoStatusError;
  Object? videoCastError;

  /// When set, the cast answer is held until the completer
  /// completes, so a test can observe the button's pending state.
  Completer<void>? castHold;

  int videoRenderCalls = 0;
  int videoStatusCalls = 0;
  int videoCastCalls = 0;

  String? lastRenderPanel;
  String? lastRenderDate;
  String? lastCastCalendarId;
  String? lastCastPanel;
  String? lastCastDate;

  /// How many times a non-empty [videoStatuses] list was consumed,
  /// so the load's adoption call (which sees the empty list) does
  /// not shift the answers the render test lines up.
  int _videoStatusIndex = 0;

  @override
  Future<CalendarDayStatus> getDay(String calendarId, {required String date}) {
    dayCalls++;
    lastDayCalendarId = calendarId;
    lastDayDate = date;

    if (hold != null) return hold!.future.then((_) => Future.value(day));
    if (dayError != null) return Future.error(dayError!);

    return Future.value(day);
  }

  @override
  Future<List<CalendarAssignment>> listAssignments(String calendarId) {
    assignmentCalls++;

    if (hold != null) {
      return hold!.future.then((_) => Future.value(assignments));
    }

    return Future.value(assignments);
  }

  @override
  Future<CalendarEntry> putEntry(
    String calendarId,
    String date, {
    required String message,
    String? mediaId,
  }) {
    putEntryCalls++;
    lastEntryCalendarId = calendarId;
    lastEntryDate = date;
    lastEntryMessage = message;
    lastEntryMediaId = mediaId;

    if (putEntryError != null) return Future.error(putEntryError!);

    day = _acknowledgedEntryDay;

    return Future.value(
      CalendarEntry(date: date, mediaId: mediaId, message: message),
    );
  }

  @override
  Future<void> deleteEntry(String calendarId, String date) {
    deleteEntryCalls++;
    lastDeletedEntryCalendarId = calendarId;
    lastDeletedEntryDate = date;

    if (deleteEntryError != null) return Future.error(deleteEntryError!);

    day = _bareDay;

    return Future.value();
  }

  @override
  Future<List<CalendarAssignment>> putAssignments(
    String calendarId,
    Map<String, String> assignments,
  ) {
    putAssignmentsCalls++;
    lastAssignCalendarId = calendarId;
    lastAssignments = Map.of(assignments);

    if (putAssignmentsError != null) {
      return Future.error(putAssignmentsError!);
    }

    this.assignments = [
      for (final entry in assignments.entries)
        CalendarAssignment(date: entry.key, mediaId: entry.value),
    ]..sort((a, b) => a.date.compareTo(b.date));

    return Future.value(this.assignments);
  }

  @override
  Future<List<CalendarAssignment>> proposeRandomAssignments(String calendarId) {
    proposeCalls++;
    lastProposeCalendarId = calendarId;

    if (proposeError != null) return Future.error(proposeError!);

    return Future.value(proposal);
  }

  @override
  Future<CalendarVideoStatus> renderVideo(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    videoRenderCalls++;
    lastRenderPanel = panel;
    lastRenderDate = date;

    if (videoRenderError != null) return Future.error(videoRenderError!);

    return Future.value(
      const CalendarVideoStatus(
        panel: 'calendar.reveal',
        date: '2025-12-24',
        url: 'https://server/v/1',
        state: 'encoding',
      ),
    );
  }

  @override
  Future<CalendarVideoStatus> getVideoStatus(
    String calendarId, {
    String? panel,
    String? date,
  }) {
    videoStatusCalls++;

    if (videoStatusError != null) return Future.error(videoStatusError!);

    if (videoStatuses.isEmpty) {
      return Future.value(
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-01',
          url: '',
          state: 'missing',
        ),
      );
    }

    final index = _videoStatusIndex.clamp(0, videoStatuses.length - 1);
    _videoStatusIndex++;

    return Future.value(videoStatuses[index]);
  }

  @override
  Future<void> castVideo(String calendarId, {String? panel, String? date}) {
    videoCastCalls++;
    lastCastCalendarId = calendarId;
    lastCastPanel = panel;
    lastCastDate = date;

    if (videoCastError != null) return Future.error(videoCastError!);

    final hold = castHold;
    if (hold != null) return hold.future;

    return Future.value();
  }

  /// The listing the calendar list serves; the navigation tests
  /// swap in a standard calendar to reach its per-date view.
  List<CalendarInfo> calendars = const [_advent];

  @override
  Future<List<CalendarInfo>> listCalendars() {
    listCalls++;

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
}

/// Fake [MediaApi] serving the picker's listing and an upload that
/// adopts the acknowledged item, so a picker test can assert the
/// upload and the refusal paths without the platform gallery.
class _FakeMediaApi implements MediaApi {
  List<MediaItem> items = [
    _item('media-01', 'door01.png'),
    _item('media-15', 'door15.png'),
    _item('media-24', 'door24.png'),
    _item('media-server', 'server-door.png'),
  ];

  MediaItem uploaded = _item('media-new', 'new-door.png');

  Object? uploadError;

  int uploadCalls = 0;

  String? lastUploadFilename;

  @override
  Future<List<MediaItem>> listMedia() => Future.value(items);

  @override
  Future<MediaItem> uploadMedia({
    required String filename,
    required List<int> bytes,
  }) {
    uploadCalls++;
    lastUploadFilename = filename;

    if (uploadError != null) return Future.error(uploadError!);

    items = [uploaded, ...items.where((item) => item.id != uploaded.id)];

    return Future.value(uploaded);
  }

  @override
  Future<void> deleteMedia(String id) => throw UnimplementedError();
}

/// Fake [VideoPlayerPlatform] that reports every created player as
/// initialized, so a workbench test can assert the ready section
/// hosts a player for the addressed clip URL. Methods the widget
/// never reaches throw through [noSuchMethod].
class _FakeVideoPlayerPlatform
    with MockPlatformInterfaceMixin
    implements VideoPlayerPlatform {
  /// The data source URI of the last clip that was created.
  Uri? lastCreatedUri;

  int createCalls = 0;

  final Map<int, StreamController<VideoEvent>> _events = {};
  int _nextPlayerId = 1;

  @override
  Future<void> init() async {}

  @override
  Future<int?> createWithOptions(VideoCreationOptions options) async {
    createCalls++;
    final uri = options.dataSource.uri;
    lastCreatedUri = uri == null ? null : Uri.parse(uri);
    final playerId = _nextPlayerId++;
    final events = StreamController<VideoEvent>();
    _events[playerId] = events;
    // The controller subscribes after creation; the single-subscription
    // controller buffers the event until then.
    events.add(
      VideoEvent(
        eventType: VideoEventType.initialized,
        duration: const Duration(seconds: 10),
      ),
    );
    return playerId;
  }

  @override
  Stream<VideoEvent> videoEventsFor(int playerId) => _events[playerId]!.stream;

  @override
  Widget buildViewWithOptions(VideoViewOptions options) {
    return ColoredBox(
      key: const ValueKey<String>('video-surface'),
      color: Colors.black,
    );
  }

  @override
  Future<void> dispose(int playerId) async {
    await _events[playerId]?.close();
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} was not stubbed.');
}

/// Installs the fake video platform, so the workbench's ready state
/// can initialize its player, and returns it for call assertions.
_FakeVideoPlayerPlatform _installFakeVideoPlatform() {
  final fake = _FakeVideoPlayerPlatform();
  VideoPlayerPlatform.instance = fake;
  return fake;
}

/// Pumps the advent view on a tall viewport so every section is
/// visible without scrolling, with the controllers the screen reads
/// provided the way the app provides them.
Future<void> _pumpScreen(
  WidgetTester tester, {
  required _FakeCalendarApi calendarApi,
  _FakeMediaApi? mediaApi,
  Future<PickedImage?> Function()? pickImage,
  String calendarId = 'advent',
  String calendarType = 'advent',
  bool nestedNavigator = false,
}) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  final media = MediaController(mediaApi ?? _FakeMediaApi());

  final screen = Scaffold(
    body: AdventViewScreen(pickImage: pickImage, calendarType: calendarType),
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<AdventController>.value(
          value: AdventController(
            calendarApi,
            calendarId: calendarId,
            videoPollInterval: const Duration(milliseconds: 50),
          ),
        ),
        ChangeNotifierProvider<MediaController>.value(value: media),
      ],
      child: MaterialApp(
        // The app shell (go_router's StatefulShellRoute) hosts each
        // branch in a nested navigator: dialogs default to the root
        // navigator while sheets default to the nearest one.
        home: nestedNavigator
            ? Navigator(
                onGenerateRoute: (settings) => MaterialPageRoute<void>(
                  settings: settings,
                  builder: (_) => screen,
                ),
              )
            : screen,
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _section(String title) => find.widgetWithText(SectionCard, title);

/// Matches plain [Text] widgets with [text]. The date field's
/// displayed value is a plain [Text], so it matches too.
Finder _label(String text) =>
    find.byWidgetPredicate((widget) => widget is Text && widget.data == text);

/// Opens the date field inside [section] and commits [compactDate]
/// (the picker's US m/d/yyyy input format) through its input mode,
/// which is exact regardless of the day the calendar grid opens on.
Future<void> _pickDate(
  WidgetTester tester,
  Finder section,
  String compactDate,
) async {
  await tester.tap(
    find.descendant(of: section, matching: find.byType(DateField)),
  );
  await tester.pumpAndSettle();

  final dialog = find.byType(DatePickerDialog);
  expect(dialog, findsOneWidget);

  // Switch from the calendar grid to the input field.
  await tester.tap(
    find.descendant(of: dialog, matching: find.byIcon(Icons.edit_outlined)),
  );
  await tester.pumpAndSettle();

  await tester.enterText(
    find.descendant(of: dialog, matching: find.byType(TextField)),
    compactDate,
  );
  await tester.tap(find.text('OK'));
  await tester.pumpAndSettle();
}

Future<void> _tapInSection(
  WidgetTester tester,
  String title,
  String label,
) async {
  await tester.tap(
    find.descendant(of: _section(title), matching: find.text(label)),
  );
  await tester.pumpAndSettle();
}

/// Opens the media picker from [section]'s pick button and taps the
/// library item named [itemName] in the sheet.
Future<void> _pickMediaFrom(
  WidgetTester tester,
  Finder section,
  String itemName,
) async {
  await tester.tap(
    find.descendant(of: section, matching: find.text('Pick image')),
  );
  await tester.pumpAndSettle();

  await tester.tap(
    find.descendant(
      of: find.byType(BottomSheet),
      matching: find.text(itemName),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    'the view renders the day, entry, ledger, and video sections with the '
    'ledger resolving media names',
    (tester) async {
      await _pumpScreen(tester, calendarApi: _FakeCalendarApi());

      expect(find.text('Advent'), findsOneWidget);
      expect(_section('Day'), findsOneWidget);
      expect(_section('Entry'), findsOneWidget);
      expect(_section('Advent assignments'), findsOneWidget);
      expect(_section('Video render'), findsOneWidget);

      // The acknowledged day: nothing shows and no entry is pinned.
      expect(_label('2025-12-01'), findsNWidgets(3));
      expect(find.text('Nothing shows on this date'), findsOneWidget);
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);

      // The ledger rows resolve their media IDs to library names.
      expect(find.text('door01.png'), findsOneWidget);
      expect(find.text('door24.png'), findsOneWidget);

      // The workbench form: the panel picker defaults to the server's
      // reveal default, no render date is picked yet, and the render
      // starts from its trigger button.
      expect(find.text('Reveal'), findsOneWidget);
      expect(find.text('Render date'), findsOneWidget);
      expect(find.text('Render video'), findsOneWidget);
    },
  );

  testWidgets('a pending load shows the shared loading indicator', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..hold = Completer<void>();
    tester.view.physicalSize = const Size(1000, 2400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      MultiProvider(
        providers: [
          ChangeNotifierProvider<AdventController>.value(
            value: AdventController(api, calendarId: 'advent'),
          ),
          ChangeNotifierProvider<MediaController>.value(
            value: MediaController(_FakeMediaApi()),
          ),
        ],
        child: MaterialApp(
          home: Scaffold(body: AdventViewScreen(calendarType: 'advent')),
        ),
      ),
    );
    await tester.pump();

    // The spinner animates forever, so the test advances with a
    // plain pump while the screen waits on the load.
    expect(find.byType(LoadingIndicator), findsOneWidget);
    expect(find.text('Loading calendar'), findsOneWidget);

    api.hold!.complete();
    await tester.pumpAndSettle();

    expect(find.byType(LoadingIndicator), findsNothing);
    expect(_section('Advent assignments'), findsOneWidget);
  });

  testWidgets('a failing load shows the error without breaking the screen', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..dayError = const HttpException('offline');
    await _pumpScreen(tester, calendarApi: api);

    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Advent'), findsOneWidget);
  });

  testWidgets('picking a date dispatches the scoped day read and renders the '
      'acknowledged day', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);
    api.day = _browsedDay;

    await _pickDate(tester, _section('Day'), '12/15/2025');

    expect(api.dayCalls, 2);
    expect(api.lastDayCalendarId, 'advent');
    expect(api.lastDayDate, '2025-12-15');

    // The screen settles on the day the server acknowledged, not
    // the requested date's guess: the resolved media name and the
    // entry's message show.
    expect(_label('2025-12-15'), findsNWidgets(2));
    expect(find.text('door15.png'), findsOneWidget);
    expect(find.text('door fifteen'), findsOneWidget);
    expect(find.text('Nothing shows on this date'), findsNothing);
  });

  testWidgets('a failing browse shows an inline error and keeps the last day', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    api.dayError = const HttpException(
      'API request failed (400): date must be YYYY-MM-DD',
    );

    await _pickDate(tester, _section('Day'), '12/15/2025');

    expect(api.dayCalls, 2);
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );

    // The screen still renders the last acknowledged day.
    expect(_label('2025-12-01'), findsNWidgets(3));
  });

  testWidgets(
    'the day section renders the resolved image at preview size with the '
    'day\'s state',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, calendarApi: api);

      // A recorded assignment resolves its item: the preview-sized
      // card carries it and the day states the assignment.
      api.day = _assignedDay;
      await _pickDate(tester, _section('Day'), '12/24/2025');

      expect(find.text('Assigned'), findsOneWidget);
      expect(
        find.descendant(of: _section('Day'), matching: find.text('door24.png')),
        findsOneWidget,
      );

      // The resolved image renders at preview size — a full-width
      // card, not the 40-pixel list thumbnail the ledger rows use.
      final image = find.descendant(
        of: _section('Day'),
        matching: find.byType(Image),
      );
      expect(image, findsOneWidget);
      final size = tester.getSize(image);
      expect(size.width, greaterThan(400));
      expect(size.height, greaterThan(200));

      // A pinned entry wins over the assignment and states the pin.
      api.day = _acknowledgedEntryDay;
      await _pickDate(tester, _section('Day'), '12/01/2025');

      expect(find.text('Pinned'), findsOneWidget);
      expect(find.text('Assigned'), findsNothing);
      expect(
        find.descendant(of: _section('Day'), matching: find.byType(Image)),
        findsOneWidget,
      );
    },
  );

  testWidgets('an unassigned day shows the would-draw image at preview size '
      'marked as not recorded', (tester) async {
    final api = _FakeCalendarApi()..day = _wouldDrawDay;
    await _pumpScreen(tester, calendarApi: api);

    expect(find.text('Would draw (not recorded yet)'), findsOneWidget);
    expect(find.text('Nothing shows on this date'), findsNothing);

    final image = find.descendant(
      of: _section('Day'),
      matching: find.byType(Image),
    );
    expect(image, findsOneWidget);
    final size = tester.getSize(image);
    expect(size.width, greaterThan(400));
    expect(size.height, greaterThan(200));

    // Browsing the would-draw records nothing.
    expect(api.putAssignmentsCalls, 0);
  });

  testWidgets('a day with nothing to show renders no thumbnail', (
    tester,
  ) async {
    await _pumpScreen(tester, calendarApi: _FakeCalendarApi());

    expect(find.text('Nothing shows on this date'), findsOneWidget);
    expect(
      find.descendant(of: _section('Day'), matching: find.byType(Image)),
      findsNothing,
    );
  });

  testWidgets('the ledger rows render their assignment thumbnails', (
    tester,
  ) async {
    await _pumpScreen(tester, calendarApi: _FakeCalendarApi());

    // The fake's two ledger rows each carry their item's thumbnail;
    // the test environment cannot fetch the media server, so they
    // settle on the placeholder.
    expect(
      find.descendant(
        of: _section('Advent assignments'),
        matching: find.byIcon(Icons.image_outlined),
      ),
      findsNWidgets(2),
    );
  });

  testWidgets('tapping the day image card or a ledger row thumbnail expands '
      'the full-size preview', (tester) async {
    final api = _FakeCalendarApi()..day = _wouldDrawDay;
    await _pumpScreen(tester, calendarApi: api);

    await tester.tap(
      find.descendant(of: _section('Day'), matching: find.byType(Image)).first,
    );
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsOneWidget);
    expect(find.byTooltip('Close preview'), findsOneWidget);

    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsNothing);

    // The ledger row's thumbnail expands the preview too.
    await tester.tap(
      find
          .descendant(
            of: _section('Advent assignments'),
            matching: find.byType(Image),
          )
          .first,
    );
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsOneWidget);
  });

  testWidgets(
    'pinning an entry dispatches the picked media item and message for the '
    'selected date and settles on the acknowledged day',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, calendarApi: api);

      await _tapInSection(tester, 'Entry', 'Set entry');

      final dialog = find.byType(AlertDialog);
      await tester.enterText(
        find.descendant(of: dialog, matching: find.byType(TextField)),
        'my message',
      );

      // The image field is a picker over the library, not a typed
      // filename: the sheet's item is picked and shown in the dialog.
      await _pickMediaFrom(tester, dialog, 'door01.png');
      expect(
        find.descendant(of: dialog, matching: find.text('door01.png')),
        findsOneWidget,
      );

      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.putEntryCalls, 1);
      expect(api.lastEntryCalendarId, 'advent');
      expect(api.lastEntryDate, '2025-12-01');
      expect(api.lastEntryMessage, 'my message');
      expect(api.lastEntryMediaId, 'media-01');

      // The screen settles on the day the server acknowledged, not
      // the requested values, and the action flips to re-pin.
      expect(find.text('server-door.png'), findsOneWidget);
      expect(find.text('server acknowledged message'), findsOneWidget);
      expect(find.text('my message'), findsNothing);
      expect(find.text('Re-pin entry'), findsOneWidget);

      // The acknowledged edit is confirmed by a transient message.
      expect(find.text('Entry saved'), findsOneWidget);
    },
  );

  testWidgets('the media picker sheet presents on the root navigator above the '
      'set-entry dialog and returns the pick to it', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api, nestedNavigator: true);

    await _tapInSection(tester, 'Entry', 'Set entry');

    final dialog = find.byType(AlertDialog);
    await tester.tap(
      find.descendant(of: dialog, matching: find.text('Pick image')),
    );
    await tester.pumpAndSettle();

    // The dialog defaults to the root navigator; the sheet must join
    // it there, otherwise it renders under the dialog's barrier and
    // its items cannot be tapped.
    final sheetTitle = find.text('Pick an image');
    expect(sheetTitle, findsOneWidget);
    expect(
      identical(
        Navigator.of(tester.element(sheetTitle)),
        Navigator.of(tester.element(dialog)),
      ),
      isTrue,
    );

    await tester.tap(
      find.descendant(
        of: find.byType(BottomSheet),
        matching: find.text('door01.png'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(BottomSheet), findsNothing);
    expect(
      find.descendant(of: dialog, matching: find.text('door01.png')),
      findsOneWidget,
    );
  });

  testWidgets(
    'an entry with neither a message nor a picked image keeps the dialog '
    'open without dispatching',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, calendarApi: api);

      await _tapInSection(tester, 'Entry', 'Set entry');

      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.putEntryCalls, 0);
      expect(find.byType(AlertDialog), findsOneWidget);
    },
  );

  testWidgets(
    'a failing entry edit shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakeCalendarApi()
        ..putEntryError = const HttpException(
          'API request failed (400): server rejected the entry',
        );
      await _pumpScreen(tester, calendarApi: api);

      await _tapInSection(tester, 'Entry', 'Set entry');

      await tester.enterText(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.byType(TextField),
        ),
        'my message',
      );
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(api.putEntryCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged state.
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
    },
  );

  testWidgets(
    'deleting an entry asks confirmation naming the date, then dispatches '
    'the scoped delete and reloads the day view',
    (tester) async {
      final api = _FakeCalendarApi()..day = _acknowledgedEntryDay;
      await _pumpScreen(tester, calendarApi: api);

      await _tapInSection(tester, 'Entry', 'Delete entry');

      // The dialog names the entry's date before any delete call.
      expect(find.text('Delete the entry for 2025-12-01?'), findsOneWidget);
      expect(api.deleteEntryCalls, 0);

      await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
      await tester.pumpAndSettle();

      expect(api.deleteEntryCalls, 1);
      expect(api.lastDeletedEntryCalendarId, 'advent');
      expect(api.lastDeletedEntryDate, '2025-12-01');

      // The delete answers with nothing, so the controller reloads
      // the day view; the entry is gone from the screen.
      expect(api.dayCalls, 2);
      expect(api.lastDayDate, '2025-12-01');
      expect(find.text('No entry pinned for 2025-12-01'), findsOneWidget);
      expect(find.text('server-door.png'), findsNothing);
      expect(find.text('Delete entry'), findsNothing);

      // The acknowledged delete is confirmed by a transient message.
      expect(find.text('Entry deleted'), findsOneWidget);
    },
  );

  testWidgets('cancelling the entry delete confirmation sends no request', (
    tester,
  ) async {
    final api = _FakeCalendarApi()..day = _acknowledgedEntryDay;
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Entry', 'Delete entry');

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.deleteEntryCalls, 0);
    expect(api.dayCalls, 1);
    expect(find.text('Delete entry'), findsOneWidget);
  });

  testWidgets(
    'assigning dispatches the picked media item for the date and settles '
    'on the acknowledged ledger',
    (tester) async {
      final api = _FakeCalendarApi();
      await _pumpScreen(tester, calendarApi: api);

      final section = _section('Advent assignments');
      await _pickDate(tester, section, '12/25/2025');
      await _pickMediaFrom(tester, section, 'door01.png');
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentsCalls, 1);
      expect(api.lastAssignCalendarId, 'advent');
      expect(api.lastAssignments, {
        '2025-12-01': 'media-01',
        '2025-12-24': 'media-24',
        '2025-12-25': 'media-01',
      });

      // The ledger settles on the ledger the server answered with:
      // the new row shows with its resolved media name.
      expect(find.text('2025-12-25'), findsOneWidget);
      expect(find.text('door01.png'), findsNWidgets(2));

      // The acknowledged assignment is confirmed by a transient
      // message.
      expect(find.text('Assignment updated'), findsOneWidget);
    },
  );

  testWidgets(
    'a failing assignment shows an inline error and keeps the ledger',
    (tester) async {
      final api = _FakeCalendarApi()
        ..putAssignmentsError = const HttpException(
          'API request failed (400): media is required',
        );
      await _pumpScreen(tester, calendarApi: api);

      final section = _section('Advent assignments');
      await _pickDate(tester, section, '12/25/2025');
      await _pickMediaFrom(tester, section, 'door01.png');
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      expect(api.putAssignmentsCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The screen still renders the last acknowledged ledger.
      expect(find.text('door01.png'), findsOneWidget);
      expect(find.text('door24.png'), findsOneWidget);
      expect(find.text('2025-12-25'), findsNothing);
    },
  );

  testWidgets('no proposal appears without the generate button', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    // Nothing was generated, so the preview — with its apply and
    // discard actions — is absent entirely.
    expect(api.proposeCalls, 0);
    expect(find.text('Proposed assignments — not recorded yet'), findsNothing);
    expect(find.text('Apply'), findsNothing);
    expect(find.text('Discard'), findsNothing);
    expect(find.text('Generate random'), findsOneWidget);
  });

  testWidgets('generating previews the proposal against the ledger without '
      'recording it', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Advent assignments', 'Generate random');

    expect(api.proposeCalls, 1);
    expect(api.lastProposeCalendarId, 'advent');

    // The proposal is preview state: nothing was recorded.
    expect(api.putAssignmentsCalls, 0);
    expect(
      find.text('Proposed assignments — not recorded yet'),
      findsOneWidget,
    );

    // Each proposed date renders with its resolved item's name
    // and a thumbnail, and the dates the proposal would reassign
    // or newly assign are distinguished from the ledger.
    expect(
      find.descendant(
        of: _section('Advent assignments'),
        matching: find.text('2025-12-02'),
      ),
      findsOneWidget,
    );
    expect(find.text('Would change'), findsOneWidget);
    expect(find.text('New'), findsOneWidget);
    expect(
      find.descendant(
        of: _section('Advent assignments'),
        matching: find.byType(Image),
      ),
      findsNWidgets(4),
    );

    // The ledger underneath is untouched: both recorded rows still
    // render their items, and the proposal's rows add their own
    // names beside them.
    expect(find.text('door01.png'), findsNWidgets(2));
    expect(find.text('door24.png'), findsNWidgets(2));
  });

  testWidgets('a failing generate shows an inline error without a preview', (
    tester,
  ) async {
    final api = _FakeCalendarApi()
      ..proposeError = const HttpException(
        'API request failed (404): calendar not found',
      );
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Advent assignments', 'Generate random');

    expect(api.proposeCalls, 1);
    expect(
      find.text('The alarm clock server returned an error.'),
      findsOneWidget,
    );
    expect(find.text('Proposed assignments — not recorded yet'), findsNothing);
    expect(find.text('Apply'), findsNothing);
  });

  testWidgets('applying updates the covered dates while uncovered assignments '
      'persist', (tester) async {
    // 12-15 is recorded but skipped by the proposal, so it must
    // survive the merge; 12-01 is reassigned and 12-02 added.
    final api = _FakeCalendarApi()
      ..assignments = const [
        CalendarAssignment(date: '2025-12-01', mediaId: 'media-01'),
        CalendarAssignment(date: '2025-12-15', mediaId: 'media-15'),
      ];
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Advent assignments', 'Generate random');
    expect(api.putAssignmentsCalls, 0);

    await _tapInSection(tester, 'Advent assignments', 'Apply');

    // The merge saves through the assignments PUT: the proposal
    // wins on the dates it covers, the uncovered recorded
    // assignment is carried through.
    expect(api.putAssignmentsCalls, 1);
    expect(api.lastAssignCalendarId, 'advent');
    expect(api.lastAssignments, {
      '2025-12-01': 'media-24',
      '2025-12-02': 'media-01',
      '2025-12-15': 'media-15',
    });

    // The screen settles on the acknowledged ledger and the
    // preview is gone.
    expect(find.text('Proposed assignments — not recorded yet'), findsNothing);
    expect(find.text('Apply'), findsNothing);
    expect(find.text('door15.png'), findsOneWidget);

    // The acknowledged save is confirmed by a transient message.
    expect(find.text('Assignment updated'), findsOneWidget);
  });

  testWidgets('discarding restores the ledger untouched', (tester) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Advent assignments', 'Generate random');
    expect(
      find.text('Proposed assignments — not recorded yet'),
      findsOneWidget,
    );

    await _tapInSection(tester, 'Advent assignments', 'Discard');

    // The preview is gone and nothing was recorded; the ledger is
    // the last acknowledged one.
    expect(find.text('Proposed assignments — not recorded yet'), findsNothing);
    expect(find.text('Apply'), findsNothing);
    expect(api.putAssignmentsCalls, 0);
    expect(find.text('door01.png'), findsOneWidget);
    expect(find.text('door24.png'), findsOneWidget);
  });

  testWidgets(
    'the picker uploads from the device and adopts the acknowledged item',
    (tester) async {
      final api = _FakeCalendarApi();
      final mediaApi = _FakeMediaApi();
      await _pumpScreen(
        tester,
        calendarApi: api,
        mediaApi: mediaApi,
        pickImage: () async =>
            (filename: 'new-door.png', bytes: const [1, 2, 3]),
      );

      final section = _section('Advent assignments');
      await tester.tap(
        find.descendant(of: section, matching: find.text('Pick image')),
      );
      await tester.pumpAndSettle();

      // The upload runs inside the sheet and the acknowledged item
      // joins the listing there.
      await tester.tap(
        find.descendant(
          of: find.byType(BottomSheet),
          matching: find.text('Upload'),
        ),
      );
      await tester.pumpAndSettle();

      expect(mediaApi.uploadCalls, 1);
      expect(mediaApi.lastUploadFilename, 'new-door.png');
      expect(find.text('new-door.png'), findsOneWidget);

      // The uploaded item can be picked like any library item.
      await tester.tap(
        find.descendant(
          of: find.byType(BottomSheet),
          matching: find.text('new-door.png'),
        ),
      );
      await tester.pumpAndSettle();

      await _pickDate(tester, section, '12/25/2025');
      await _tapInSection(tester, 'Advent assignments', 'Assign');

      // The assignment carries the uploaded item's ID, and the
      // acknowledged ledger shows its resolved name.
      expect(api.putAssignmentsCalls, 1);
      expect(api.lastAssignments?['2025-12-25'], 'media-new');
      expect(find.text('new-door.png'), findsOneWidget);
    },
  );

  testWidgets('a refused upload is explained in the picker and keeps it open', (
    tester,
  ) async {
    final mediaApi = _FakeMediaApi()
      ..uploadError = const HttpException(
        'API request failed (413): file is over the size cap',
      );
    await _pumpScreen(
      tester,
      calendarApi: _FakeCalendarApi(),
      mediaApi: mediaApi,
      pickImage: () async => (filename: 'huge.png', bytes: const [1, 2, 3]),
    );

    final section = _section('Advent assignments');
    await tester.tap(
      find.descendant(of: section, matching: find.text('Pick image')),
    );
    await tester.pumpAndSettle();

    await tester.tap(
      find.descendant(
        of: find.byType(BottomSheet),
        matching: find.text('Upload'),
      ),
    );
    await tester.pumpAndSettle();

    expect(mediaApi.uploadCalls, 1);
    expect(
      find.descendant(
        of: find.byType(BottomSheet),
        matching: find.text('The alarm clock server returned an error.'),
      ),
      findsOneWidget,
    );

    // The sheet stays open and the listing is untouched.
    expect(find.byType(BottomSheet), findsOneWidget);
    expect(find.text('new-door.png'), findsNothing);
  });

  testWidgets('the pick-image sheet rows render thumbnails whose tap expands '
      'the preview without picking', (tester) async {
    await _pumpScreen(tester, calendarApi: _FakeCalendarApi());

    final section = _section('Advent assignments');
    await tester.tap(
      find.descendant(of: section, matching: find.text('Pick image')),
    );
    await tester.pumpAndSettle();

    // Every offered row carries its item's thumbnail; the test
    // environment cannot fetch the media server, so each settles on
    // the placeholder.
    expect(
      find.descendant(
        of: find.byType(BottomSheet),
        matching: find.byIcon(Icons.image_outlined),
      ),
      findsNWidgets(4),
    );

    final doorRow = find.ancestor(
      of: find.descendant(
        of: find.byType(BottomSheet),
        matching: find.text('door01.png'),
      ),
      matching: find.byType(ListTile),
    );
    await tester.tap(
      find.descendant(of: doorRow, matching: find.byType(Image)),
    );
    await tester.pumpAndSettle();

    // The thumbnail's tap expands the item's original...
    expect(find.byType(ExpandablePreview), findsOneWidget);

    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    expect(find.byType(ExpandablePreview), findsNothing);

    // ...without picking the row: the sheet stays open.
    expect(find.byType(BottomSheet), findsOneWidget);

    // Selection stays usable: tapping the row still picks the item,
    // closing the sheet and settling the pick button on its name.
    await tester.tap(
      find.descendant(
        of: find.byType(BottomSheet),
        matching: find.text('door01.png'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(BottomSheet), findsNothing);
    expect(
      find.descendant(of: section, matching: find.text('Pick image')),
      findsNothing,
    );
    // The pick button settles on the picked item's name (the ledger
    // row's own name match is not a button).
    expect(find.widgetWithText(OutlinedButton, 'door01.png'), findsOneWidget);
  });

  testWidgets('the workbench inputs and render trigger share one aligned row', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    final section = _section('Video render');
    final decorators = find.descendant(
      of: section,
      matching: find.byType(InputDecorator),
    );
    expect(decorators, findsNWidgets(2));

    // The panel dropdown and the date field boxes align exactly.
    final panelBox = tester.getRect(decorators.at(0));
    final dateBox = tester.getRect(decorators.at(1));
    expect(dateBox.top, panelBox.top);
    expect(dateBox.bottom, panelBox.bottom);

    // The render trigger sits in the same row, vertically centered
    // against the inputs.
    final trigger = find.descendant(
      of: section,
      matching: find.widgetWithText(FilledButton, 'Render video'),
    );
    final triggerBox = tester.getRect(trigger);
    expect(triggerBox.top, greaterThanOrEqualTo(panelBox.top));
    expect(triggerBox.bottom, lessThanOrEqualTo(panelBox.bottom));
    expect(triggerBox.centerLeft.dy, (panelBox.top + panelBox.bottom) / 2);

    // Picking a date keeps the alignment: the labeled field's box
    // does not change height between its empty and filled states.
    await _pickDate(tester, section, '12/24/2025');

    final filledDateBox = tester.getRect(decorators.at(1));
    expect(filledDateBox.top, panelBox.top);
    expect(filledDateBox.bottom, panelBox.bottom);
  });

  testWidgets(
    'picking panel and date and triggering shows generating until ready, '
    'then offers the player and the cast',
    (tester) async {
      final videoPlatform = _installFakeVideoPlatform();

      final api = _FakeCalendarApi();
      await _pumpScreen(tester, calendarApi: api);

      // Set after the load so the in-flight adoption at load time
      // sees nothing rendering.
      api.videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.countdown',
          date: '2025-12-24',
          url: '',
          state: 'encoding',
        ),
        const CalendarVideoStatus(
          panel: 'calendar.countdown',
          date: '2025-12-24',
          url: 'http://pi.local:8080/clips/countdown-2025-12-24.mp4',
          state: 'ready',
        ),
      ];

      // The workbench target: the countdown panel and the render date.
      await tester.tap(
        find.descendant(
          of: _section('Video render'),
          matching: find.byType(DropdownButton<String>),
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Countdown'));
      await tester.pumpAndSettle();

      await _pickDate(tester, _section('Video render'), '12/24/2025');

      await tester.tap(
        find.descendant(
          of: _section('Video render'),
          matching: find.text('Render video'),
        ),
      );
      // Flush the trigger and the first status poll without settling:
      // the encoding status keeps the spinner alive, which never
      // settles on its own.
      await tester.pump();
      await tester.pump();

      expect(api.videoRenderCalls, 1);
      expect(api.lastRenderPanel, 'calendar.countdown');
      expect(api.lastRenderDate, '2025-12-24');

      // The clip reads as generating, and neither the player nor
      // the cast is offered while it is.
      expect(find.text('Encoding the 2025-12-24 clip'), findsOneWidget);
      expect(find.byType(ClipPlayer), findsNothing);
      expect(find.text('Cast clip'), findsNothing);

      // The loop runs until the clip is ready, then stops and offers
      // the player for the returned URL and the cast.
      await tester.pumpAndSettle();

      expect(find.text('Encoding the 2025-12-24 clip'), findsNothing);
      expect(find.text('Clip ready for 2025-12-24'), findsOneWidget);
      expect(find.byType(ClipPlayer), findsOneWidget);
      expect(
        tester.widget<ClipPlayer>(find.byType(ClipPlayer)).clipUrl,
        'http://pi.local:8080/clips/countdown-2025-12-24.mp4',
      );
      expect(videoPlatform.createCalls, 1);
      expect(
        videoPlatform.lastCreatedUri,
        Uri.parse('http://pi.local:8080/clips/countdown-2025-12-24.mp4'),
      );
      expect(find.text('Cast clip'), findsOneWidget);
    },
  );

  testWidgets('a failed render shows inline with retry and offers neither the '
      'player nor the cast', (tester) async {
    final api = _FakeCalendarApi()
      ..videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: '',
          state: 'failed',
        ),
      ];
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Video render', 'Render video');

    // The failure shows inline with retry — not as a stuck
    // generating indicator — and neither the player nor the cast
    // is offered.
    expect(
      find.text('The clip for 2025-12-24 failed to render'),
      findsOneWidget,
    );
    expect(find.text('Encoding the 2025-12-24 clip'), findsNothing);
    expect(find.byType(ClipPlayer), findsNothing);
    expect(find.text('Cast clip'), findsNothing);

    // Retry re-triggers the render.
    await _tapInSection(tester, 'Video render', 'Retry');

    expect(api.videoRenderCalls, 2);
    expect(
      find.text('The clip for 2025-12-24 failed to render'),
      findsOneWidget,
    );
  });

  testWidgets(
    'an unavailable render shows inline with retry without offering the '
    'player or the cast',
    (tester) async {
      final api = _FakeCalendarApi()
        ..videoStatuses = [
          const CalendarVideoStatus(
            panel: 'calendar.reveal',
            date: '2025-12-24',
            url: '',
            state: 'unavailable',
          ),
        ];
      await _pumpScreen(tester, calendarApi: api);

      await _tapInSection(tester, 'Video render', 'Render video');

      expect(find.text('Video rendering is unavailable'), findsOneWidget);
      expect(find.text('Render queued for 2025-12-24'), findsNothing);
      expect(find.byType(ClipPlayer), findsNothing);
      expect(find.text('Cast clip'), findsNothing);
    },
  );

  testWidgets('casting a ready clip dispatches the scoped cast, confirms the '
      'acknowledged cast, and a refusal is explained inline', (tester) async {
    _installFakeVideoPlatform();

    final api = _FakeCalendarApi()
      ..videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: 'http://pi.local:8080/clips/reveal-2025-12-24.mp4',
          state: 'ready',
        ),
      ];
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Video render', 'Render video');
    await tester.pumpAndSettle();

    expect(api.videoCastCalls, 0);

    // An acknowledged cast dispatches the scoped cast call and is
    // confirmed by a transient message.
    await _tapInSection(tester, 'Video render', 'Cast clip');

    expect(api.videoCastCalls, 1);
    expect(api.lastCastCalendarId, 'advent');
    expect(api.lastCastPanel, isNull);
    expect(api.lastCastDate, isNull);
    expect(find.text('Clip cast to Chromecast'), findsOneWidget);

    // A refusal explains the server's own reason inline in place of
    // the ready state, and dismissing it offers the clip again.
    api.videoCastError = ServerErrorException.fromResponse(
      http.Response('{"error":"the clip is encoding"}', 409),
    );
    await _tapInSection(tester, 'Video render', 'Cast clip');

    expect(api.videoCastCalls, 2);
    expect(find.text('the clip is encoding'), findsOneWidget);
    expect(find.text('Cast clip'), findsNothing);

    await tester.tap(
      find.descendant(
        of: _section('Video render'),
        matching: find.byTooltip('Dismiss'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Clip ready for 2025-12-24'), findsOneWidget);
    expect(find.text('Cast clip'), findsOneWidget);
  });

  testWidgets('the cast button shows pending until the connect-and-load '
      'answers, then confirms the acknowledged cast', (tester) async {
    _installFakeVideoPlatform();

    final api = _FakeCalendarApi()
      ..videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: 'http://pi.local:8080/clips/reveal-2025-12-24.mp4',
          state: 'ready',
        ),
      ]
      ..castHold = Completer<void>();
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Video render', 'Render video');
    await tester.pumpAndSettle();

    // The tap shows the pending state immediately, while the
    // connect-and-load is still running.
    await tester.tap(
      find.descendant(
        of: _section('Video render'),
        matching: find.text('Cast clip'),
      ),
    );
    await tester.pump();
    await tester.pump();

    expect(api.videoCastCalls, 1);
    expect(find.text('Casting'), findsOneWidget);
    expect(find.text('Cast clip'), findsNothing);

    // The pending button dispatches nothing on further taps.
    await tester.tap(find.text('Casting'));
    await tester.pump();

    expect(api.videoCastCalls, 1);

    // The acknowledged cast settles the pending state and is
    // confirmed by a transient message.
    api.castHold!.complete();
    await tester.pumpAndSettle();

    expect(find.text('Casting'), findsNothing);
    expect(find.text('Cast clip'), findsOneWidget);
    expect(find.text('Clip cast to Chromecast'), findsOneWidget);
  });

  testWidgets('a cast that outlasts the connect is explained inline rather '
      'than left pending', (tester) async {
    _installFakeVideoPlatform();

    final api = _FakeCalendarApi()
      ..videoStatuses = [
        const CalendarVideoStatus(
          panel: 'calendar.reveal',
          date: '2025-12-24',
          url: 'http://pi.local:8080/clips/reveal-2025-12-24.mp4',
          state: 'ready',
        ),
      ]
      ..videoCastError = TimeoutException('the connect-and-load timed out');
    await _pumpScreen(tester, calendarApi: api);

    await _tapInSection(tester, 'Video render', 'Render video');
    await tester.pumpAndSettle();

    await _tapInSection(tester, 'Video render', 'Cast clip');

    expect(api.videoCastCalls, 1);
    expect(
      find.text('The alarm clock server took too long to respond.'),
      findsOneWidget,
    );

    // The failure clears the pending state instead of leaving a
    // stuck spinner.
    expect(find.text('Casting'), findsNothing);
  });

  testWidgets('the workbench keeps working while the status poll pauses in the '
      'background and resumes on return', (tester) async {
    _installFakeVideoPlatform();

    final api = _FakeCalendarApi();
    await _pumpScreen(tester, calendarApi: api);

    api.videoStatuses = [
      const CalendarVideoStatus(
        panel: 'calendar.reveal',
        date: '2025-12-24',
        url: '',
        state: 'encoding',
      ),
      const CalendarVideoStatus(
        panel: 'calendar.reveal',
        date: '2025-12-24',
        url: 'http://pi.local:8080/clips/reveal-2025-12-24.mp4',
        state: 'ready',
      ),
    ];

    await tester.tap(
      find.descendant(
        of: _section('Video render'),
        matching: find.text('Render video'),
      ),
    );
    // Flush the trigger and the first status poll without settling:
    // the encoding status keeps the spinner alive, which never
    // settles on its own.
    await tester.pump();
    await tester.pump();
    expect(find.text('Encoding the 2025-12-24 clip'), findsOneWidget);

    // The background pauses the poll: time passing while away
    // fires no more status reads.
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
    await tester.pumpAndSettle();

    final callsWhilePaused = api.videoStatusCalls;
    await tester.pump(const Duration(seconds: 30));
    expect(api.videoStatusCalls, callsWhilePaused);

    // Returning resumes the poll from the status endpoint, and the
    // loop still settles on the ready clip.
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await tester.pumpAndSettle();

    expect(api.videoStatusCalls, greaterThan(callsWhilePaused));
    expect(find.text('Clip ready for 2025-12-24'), findsOneWidget);
    expect(find.byType(ClipPlayer), findsOneWidget);
    expect(find.text('Cast clip'), findsOneWidget);
  });

  testWidgets(
    'the advent view is reachable from a calendar tile, addressed to that '
    'calendar',
    (tester) async {
      final api = _FakeCalendarApi();

      tester.view.physicalSize = const Size(1000, 2400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      // The real route table's calendar branch: the list screen with
      // the advent route as the app wires it.
      final router = GoRouter(
        initialLocation: '/manage/calendar',
        routes: [
          GoRoute(
            path: '/manage/calendar',
            builder: (context, state) => const Scaffold(body: CalendarScreen()),
            routes: [
              GoRoute(
                path: 'advent',
                builder: (context, state) => ChangeNotifierProvider(
                  create: (context) => AdventController(
                    context.read<CalendarApi>(),
                    calendarId: state.uri.queryParameters['calendar'],
                  ),
                  child: AdventViewScreen(
                    calendarType: state.uri.queryParameters['type'],
                  ),
                ),
              ),
            ],
          ),
        ],
      );

      await tester.pumpWidget(
        MultiProvider(
          providers: [
            Provider<CalendarApi>.value(value: api),
            ChangeNotifierProvider<CalendarController>.value(
              value: CalendarController(api),
            ),
            ChangeNotifierProvider<MediaController>.value(
              value: MediaController(_FakeMediaApi()),
            ),
          ],
          child: MaterialApp.router(routerConfig: router),
        ),
      );
      await tester.pumpAndSettle();

      // The main window shows only the calendar list: no advent-only
      // content, and the tile carries the per-date view entry point.
      expect(find.text('Nothing shows on this date'), findsNothing);
      expect(
        find.descendant(
          of: _section('Advent'),
          matching: find.byTooltip('View dates'),
        ),
        findsOneWidget,
      );

      // The tile action opens the advent view.
      await tester.tap(
        find.descendant(
          of: _section('Advent'),
          matching: find.byTooltip('View dates'),
        ),
      );
      await tester.pumpAndSettle();

      // The pushed view renders for the addressed calendar, with its
      // content reads scoped to that calendar, and the listing's
      // acknowledged advent type unlocks the ceremony sections.
      expect(_section('Advent assignments'), findsOneWidget);
      expect(_section('Video render'), findsOneWidget);
      expect(api.lastDayCalendarId, 'advent');
    },
  );

  testWidgets(
    'a standard calendar\u2019s tile opens its per-date view without the '
    'advent ceremony',
    (tester) async {
      final api = _FakeCalendarApi()..calendars = const [_standard];

      tester.view.physicalSize = const Size(1000, 2400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      final router = GoRouter(
        initialLocation: '/manage/calendar',
        routes: [
          GoRoute(
            path: '/manage/calendar',
            builder: (context, state) => const Scaffold(body: CalendarScreen()),
            routes: [
              GoRoute(
                path: 'advent',
                builder: (context, state) => ChangeNotifierProvider(
                  create: (context) => AdventController(
                    context.read<CalendarApi>(),
                    calendarId: state.uri.queryParameters['calendar'],
                  ),
                  child: AdventViewScreen(
                    calendarType: state.uri.queryParameters['type'],
                  ),
                ),
              ),
            ],
          ),
        ],
      );

      await tester.pumpWidget(
        MultiProvider(
          providers: [
            Provider<CalendarApi>.value(value: api),
            ChangeNotifierProvider<CalendarController>.value(
              value: CalendarController(api),
            ),
            ChangeNotifierProvider<MediaController>.value(
              value: MediaController(_FakeMediaApi()),
            ),
          ],
          child: MaterialApp.router(routerConfig: router),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(
        find.descendant(
          of: _section('Birthdays'),
          matching: find.byTooltip('View dates'),
        ),
      );
      await tester.pumpAndSettle();

      // The day and entry sections render, the ceremony does not.
      expect(_section('Day'), findsOneWidget);
      expect(_section('Entry'), findsOneWidget);
      expect(_section('Advent assignments'), findsNothing);
      expect(_section('Video render'), findsNothing);
      expect(api.lastDayCalendarId, 'standard');
    },
  );

  testWidgets(
    'a standard calendar shows only the day and entry sections with the '
    'advent ceremony absent',
    (tester) async {
      await _pumpScreen(
        tester,
        calendarApi: _FakeCalendarApi(),
        calendarType: 'standard',
      );

      expect(_section('Day'), findsOneWidget);
      expect(_section('Entry'), findsOneWidget);
      expect(_section('Advent assignments'), findsNothing);
      expect(_section('Video render'), findsNothing);
      expect(find.text('Render video'), findsNothing);
      expect(find.text('No advent assignments yet'), findsNothing);
    },
  );

  testWidgets('the day and entry actions work for a standard calendar', (
    tester,
  ) async {
    final api = _FakeCalendarApi();
    await _pumpScreen(
      tester,
      calendarApi: api,
      calendarId: 'standard',
      calendarType: 'standard',
    );

    // Browsing dispatches the scoped day read and settles on the
    // acknowledged day.
    api.day = _browsedDay;
    await _pickDate(tester, _section('Day'), '12/15/2025');

    expect(api.dayCalls, 2);
    expect(api.lastDayCalendarId, 'standard');
    expect(api.lastDayDate, '2025-12-15');
    expect(find.text('door fifteen'), findsOneWidget);

    // Pinning an entry dispatches the scoped put and settles on
    // the acknowledged day the fake answers the reload with. The
    // browsed day already carries an entry, so the action is a
    // re-pin.
    await _tapInSection(tester, 'Entry', 'Re-pin entry');

    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      'my message',
    );
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(api.putEntryCalls, 1);
    expect(api.lastEntryCalendarId, 'standard');
    expect(api.lastEntryDate, '2025-12-15');
    expect(api.lastEntryMessage, 'my message');
    expect(find.text('server acknowledged message'), findsOneWidget);
    expect(find.text('Re-pin entry'), findsOneWidget);
  });
}
