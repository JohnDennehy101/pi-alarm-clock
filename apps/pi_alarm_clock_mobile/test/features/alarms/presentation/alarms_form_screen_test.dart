import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_save_error.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_form_screen.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/alarm_device_section.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/alarm_haptics_card.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/chromecast_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/widgets/kasa_settings_sheet.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_device.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_light.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_group.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';
import '../../../helpers/haptic_feedback.dart';
import '../../../helpers/stub_board_api.dart';
import '../../../helpers/stub_calendar_api.dart';

class _FakeAlarmApi implements AlarmApi {
  _FakeAlarmApi(this.saveError);

  final Object saveError;

  @override
  Future<List<Alarm>> getAlarms() => Future.value([]);

  @override
  Future<Alarm> createAlarm(Alarm alarm) => Future.error(saveError);

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => throw UnimplementedError();

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

/// Board API serving [_preset] and the view catalog, for the alarm
/// form's preset picker and custom order picker.
class _PresetBoardApi extends StubBoardApi {
  @override
  Future<BoardPresetListResponse> listPresets() =>
      Future.value(const BoardPresetListResponse(presets: [_preset]));

  @override
  Future<BoardTimelineResponse> getTimeline() => Future.value(
    const BoardTimelineResponse(
      views: {},
      presets: [],
      order: [],
      intro: [],
      availableViews: ['board.weather', 'board.bus', 'board.calendar'],
    ),
  );
}

/// Board API serving a different preset list on each call and counting
/// the calls, so a test can prove the Chromecast sheet refetches the
/// list when it opens: the first listing's preset renders no calendar
/// view, the second listing's does.
class _RefetchingPresetBoardApi extends StubBoardApi {
  int listPresetsCalls = 0;

  @override
  Future<BoardPresetListResponse> listPresets() {
    listPresetsCalls += 1;

    return Future.value(
      BoardPresetListResponse(
        presets: [
          BoardPreset(
            name: 'Sunrise',
            order: listPresetsCalls == 1
                ? ['board.weather']
                : ['board.weather', 'calendar.reveal'],
            builtIn: true,
          ),
        ],
      ),
    );
  }

  @override
  Future<BoardTimelineResponse> getTimeline() => Future.value(
    const BoardTimelineResponse(
      views: {},
      presets: [],
      order: [],
      intro: [],
      availableViews: ['board.weather', 'calendar.reveal'],
    ),
  );
}

const _preset = BoardPreset(
  name: 'Sunrise',
  order: ['board.weather', 'board.bus'],
  builtIn: true,
);

const _chromecastDevices = ChromecastDevicesResponse(
  devices: [
    ChromecastDevice(
      id: 'device-1',
      name: 'Living room',
      ip: '192.168.1.60',
      port: 8009,
    ),
  ],
);

/// Alarm API that accepts a create and an update, records both, and
/// serves them back from `getAlarms` so a saved alarm can be reopened.
class _RecordingAlarmApi implements AlarmApi {
  Alarm? created;
  Alarm? updated;

  @override
  Future<List<Alarm>> getAlarms() =>
      Future.value(created == null ? [] : [created!]);

  @override
  Future<Alarm> createAlarm(Alarm alarm) {
    created = alarm;
    return Future.value(alarm);
  }

  @override
  Future<Alarm> updateAlarm(Alarm alarm) {
    updated = alarm;
    return Future.value(alarm);
  }

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

/// Alarm API mimicking the server assigning the alarm ID on create:
/// the stored alarm comes back under a different ID than the
/// client-generated one the app sent.
class _ServerAssigningAlarmApi implements AlarmApi {
  Alarm? created;

  @override
  Future<List<Alarm>> getAlarms() =>
      Future.value(created == null ? [] : [created!]);

  @override
  Future<Alarm> createAlarm(Alarm alarm) {
    final json = alarm.toJson();
    json['id'] = 'server-id-1';
    created = Alarm.fromJson(json);
    return Future.value(created!);
  }

  @override
  Future<Alarm> updateAlarm(Alarm alarm) => Future.value(alarm);

  @override
  Future<void> deleteAlarm(String id) => throw UnimplementedError();
}

/// An alarm shaped like one already stored on the server, with every
/// service disabled so the editor validates with just a name and a
/// day — the haptics tests save it without configuring devices.
Alarm _existingAlarm() {
  return Alarm(
    id: 'alarm-1',
    name: 'Wake up',
    time: '07:30',
    enabled: true,
    days: const ['monday'],
    sonos: const SonosSettings(
      enabled: false,
      target: SonosTarget(type: '', id: ''),
      source: AudioSource(type: ''),
      volume: 15,
      gradualVolume: false,
      volumeDuration: 2,
    ),
    hue: const HueSettings(
      enabled: false,
      lightIds: [],
      startBrightness: 5,
      brightness: 60,
      gradualBrightness: false,
      brightnessDuration: 2,
    ),
    kasa: const KasaSettings(enabled: false, plugIds: []),
    chromecast: const ChromecastSettings(
      enabled: false,
      deviceId: '',
      displayOffsetMinutes: 0,
      displayDurationMinutes: 0,
      boardTimeline: '',
      boardIntro: '',
    ),
  );
}

class _FakeDevicesApi implements DevicesApi {
  @override
  Future<KasaPlugsResponse> getKasaPlugs() =>
      Future.value(const KasaPlugsResponse(plugs: []));

  @override
  Future<ChromecastDevicesResponse> getChromecastDevices() =>
      Future.value(_chromecastDevices);

  @override
  Future<HueLightsResponse> getHueLights() =>
      Future.value(const HueLightsResponse(lights: [_hueLight]));

  @override
  Future<RadioStationsResponse> getSonosRadioStations(String groupId) =>
      throw UnimplementedError();

  @override
  Future<SonosGroupsResponse> getSonosGroups() =>
      Future.value(const SonosGroupsResponse(groups: [_group]));
}

const _group = SonosGroup(
  id: 'group-1',
  coordinatorId: 'speaker-1',
  members: [SonosGroupMember(speakerId: 'speaker-1', name: 'Kitchen')],
);

const _hueLight = HueLight(id: 'light-1', name: 'Bedroom', isOn: false);

/// The Sonos summary the device section shows for the current editor
/// state.
String _sonosSummary(WidgetTester tester) => tester
    .widget<AlarmDeviceSection>(find.byType(AlarmDeviceSection))
    .sonosSummary;

/// Scrolls the form down until the device section is built.
Future<void> _scrollToDeviceSection(WidgetTester tester) async {
  await tester.scrollUntilVisible(
    find.byType(AlarmDeviceSection),
    200,
    scrollable: find.byType(Scrollable).first,
  );
  await tester.pumpAndSettle();
}

/// Scrolls the form down until the haptics card is built.
Future<void> _scrollToHapticsCard(WidgetTester tester) async {
  await tester.scrollUntilVisible(
    find.byType(AlarmHapticsCard),
    200,
    scrollable: find.byType(Scrollable).first,
  );
  await tester.pumpAndSettle();
}

/// Pumps the new-alarm form with every provider the screen reads and
/// the given editor, so a test can seed any editor state.
Future<void> _pumpFormWithEditor(
  WidgetTester tester,
  AlarmEditorController editor,
) async {
  final alarmController = AlarmController(
    AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider<DeviceOptionsController>.value(
          value: DeviceOptionsController(_FakeDevicesApi(), StubBoardApi()),
        ),
        Provider<CalendarApi>.value(value: StubCalendarApi()),
        ChangeNotifierProvider<HapticsController>(
          create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        ),
        ChangeNotifierProvider<AlarmEditorController>.value(value: editor),
      ],
      child: const MaterialApp(home: AlarmFormScreen()),
    ),
  );
  await tester.pumpAndSettle();
}

/// Pumps the new-alarm form with every provider the screen reads and
/// a valid editor state, returning the editor so tests can assert on
/// the mapped save error.
Future<AlarmEditorController> _pumpForm(
  WidgetTester tester, {
  required Object saveError,
  FakeHapticsPreferencesStore? hapticsStore,
}) async {
  final alarmController = AlarmController(
    AlarmRepository(api: _FakeAlarmApi(saveError)),
  );

  final editor = AlarmEditorController(alarmController)
    ..setName('Wake up')
    ..setSonosGroup('group-1')
    ..setRadioStation('radio-uri', 'Radio')
    ..toggleDay('monday');

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider<DeviceOptionsController>.value(
          value: DeviceOptionsController(_FakeDevicesApi(), StubBoardApi()),
        ),
        Provider<CalendarApi>.value(value: StubCalendarApi()),
        ChangeNotifierProvider<HapticsController>(
          create: (_) =>
              HapticsController(hapticsStore ?? FakeHapticsPreferencesStore()),
        ),
        ChangeNotifierProvider<AlarmEditorController>.value(value: editor),
      ],
      child: const MaterialApp(home: AlarmFormScreen()),
    ),
  );
  await tester.pumpAndSettle();

  return editor;
}

/// Pumps the form, saves it, and returns the editor so tests can
/// assert on the mapped error.
Future<AlarmEditorController> _pumpFormAndSave(
  WidgetTester tester, {
  required Object saveError,
}) async {
  final editor = await _pumpForm(tester, saveError: saveError);

  await tester.tap(find.text('Create alarm'));
  await tester.pumpAndSettle();

  return editor;
}

Finder _dropdown(String label) => find.ancestor(
  of: find.text(label),
  matching: find.byType(DropdownButtonFormField<String>),
);

Future<void> _openDropdown(WidgetTester tester, String label) async {
  await tester.ensureVisible(_dropdown(label));
  await tester.pumpAndSettle();
  await tester.tap(_dropdown(label));
  await tester.pumpAndSettle();
}

/// Picks [view] from the Chromecast sheet's order picker "Add view…"
/// menu; the open menu's overlay entry comes last in tree order.
Future<void> _addView(WidgetTester tester, String view) async {
  final add = find.text('Add view…');
  await tester.ensureVisible(add);
  await tester.pumpAndSettle();
  await tester.tap(add);
  await tester.pumpAndSettle();
  await tester.tap(find.text(view).last);
  await tester.pumpAndSettle();
}

/// Pumps the form under a router so a successful save can pop. The
/// router loads [alarmId] into a fresh editor unless one is supplied.
Future<AlarmEditorController> _pumpRoutedForm(
  WidgetTester tester, {
  required AlarmApi api,
  AlarmEditorController? editor,
  String? alarmId,
  FakeHapticsPreferencesStore? hapticsStore,
  BoardApi? boardApi,
}) async {
  final alarmController = AlarmController(AlarmRepository(api: api));

  final editorController =
      editor ?? (AlarmEditorController(alarmController)..load(alarmId));

  // The form is pushed over a home destination so a successful save has
  // something to pop back to.
  final router = GoRouter(
    routes: [
      GoRoute(
        path: '/',
        builder: (context, state) => const Scaffold(body: Text('Alarms')),
      ),
      GoRoute(
        path: '/alarm',
        builder: (context, state) => AlarmFormScreen(alarmId: alarmId),
      ),
    ],
  );

  await tester.pumpWidget(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<AlarmController>.value(value: alarmController),
        ChangeNotifierProvider<DeviceOptionsController>.value(
          value: DeviceOptionsController(
            _FakeDevicesApi(),
            boardApi ?? _PresetBoardApi(),
          ),
        ),
        Provider<CalendarApi>.value(value: StubCalendarApi()),
        ChangeNotifierProvider<HapticsController>(
          create: (_) =>
              HapticsController(hapticsStore ?? FakeHapticsPreferencesStore()),
        ),
        ChangeNotifierProvider<AlarmEditorController>.value(
          value: editorController,
        ),
      ],
      child: MaterialApp.router(routerConfig: router),
    ),
  );
  await tester.pumpAndSettle();

  // router.push's future completes only when the route pops, so it is
  // fired without awaiting; pumpAndSettle runs the transition instead.
  router.push<void>('/alarm');
  await tester.pumpAndSettle();

  return editorController;
}

void main() {
  testWidgets('a 400 naming Kasa shows the error on the Kasa sheet', (
    tester,
  ) async {
    final editor = await _pumpFormAndSave(
      tester,
      saveError: HttpException(
        'API request failed (400): '
        '{"error":"at least one Kasa plug is required"}',
      ),
    );

    expect(editor.saveError?.section, AlarmEditorSection.kasa);
    expect(find.byType(KasaSettingsSheet), findsOneWidget);
    expect(find.text('at least one Kasa plug is required'), findsOneWidget);
  });

  testWidgets('an unmapped error shows the form-level banner', (tester) async {
    final editor = await _pumpFormAndSave(
      tester,
      saveError: HttpException(
        'API request failed (400): '
        '{"error":"alarm volume must be between 0 and 100"}',
      ),
    );

    expect(editor.saveError?.section, AlarmEditorSection.form);
    expect(find.text('alarm volume must be between 0 and 100'), findsOneWidget);
  });

  testWidgets('saving gives haptic feedback as the save dispatches', (
    tester,
  ) async {
    final haptics = recordHapticFeedback(tester);
    await _pumpForm(
      tester,
      saveError: HttpException(
        'API request failed (500): server rejected the save',
      ),
    );

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    // The haptic fires as the save dispatches.
    expect(haptics, ['HapticFeedbackType.mediumImpact']);
  });

  testWidgets('a chosen board preset saves as the alarm timeline', (
    tester,
  ) async {
    final api = _RecordingAlarmApi();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday');

    await _pumpRoutedForm(tester, api: api, editor: editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Chromecast device');
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Board timeline preset');
    await tester.tap(find.text('Sunrise'));
    await tester.pumpAndSettle();

    // The selection stores as a preset reference, not an expression.
    expect(editor.chromecastBoardTimelinePreset, 'Sunrise');
    expect(editor.chromecastBoardTimeline, '');

    await tester.tap(find.text('Done'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    expect(api.created!.chromecast.boardTimelinePreset, 'Sunrise');
    expect(api.created!.chromecast.boardTimeline, '');

    // Reopening the saved alarm selects the same preset rather than
    // falling back to a custom order.
    await _pumpRoutedForm(tester, api: api, alarmId: api.created!.id);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(
      tester
          .widget<DropdownButtonFormField<String>>(
            _dropdown('Board timeline preset'),
          )
          .initialValue,
      'Sunrise',
    );
    expect(find.text('Board timeline'), findsNothing);
  });

  testWidgets('reopening the Chromecast sheet refetches the preset list', (
    tester,
  ) async {
    final boardApi = _RefetchingPresetBoardApi();
    final api = _RecordingAlarmApi();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday')
          ..setChromecastEnabled(true)
          ..setChromecastBoardTimelinePreset('Sunrise');

    await _pumpRoutedForm(tester, api: api, editor: editor, boardApi: boardApi);
    await _scrollToDeviceSection(tester);

    // The first listing's preset renders no calendar view, so the
    // calendar picker stays hidden.
    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(boardApi.listPresetsCalls, 1);
    expect(find.text('Board calendar'), findsNothing);

    await tester.tap(find.text('Done'));
    await tester.pumpAndSettle();

    // The preset gained a calendar view between opens (edited from the
    // board window); reopening refetches the list instead of reusing
    // the app-scoped controller's cache, so the picker appears.
    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(boardApi.listPresetsCalls, 2);
    expect(find.text('Board calendar'), findsOneWidget);
  });

  testWidgets('a composed custom order saves as the alarm timeline', (
    tester,
  ) async {
    final api = _RecordingAlarmApi();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday');

    await _pumpRoutedForm(tester, api: api, editor: editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();

    // The empty stored timeline starts as a custom order; compose it
    // from the catalog.
    await _addView(tester, 'board.calendar');
    await _addView(tester, 'board.weather');
    expect(editor.chromecastBoardTimeline, 'board.calendar,board.weather');

    await tester.tap(find.text('Done'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    expect(
      api.created!.chromecast.boardTimeline,
      'board.calendar,board.weather',
    );
    expect(api.created!.chromecast.boardTimelinePreset, isNull);

    // Reopening the saved alarm shows the same views selected in the
    // same order, still as a custom order.
    await _pumpRoutedForm(tester, api: api, alarmId: api.created!.id);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(
      tester
          .widget<DropdownButtonFormField<String>>(
            _dropdown('Board timeline preset'),
          )
          .initialValue,
      ChromecastSettingsSheet.customTimelineValue,
    );
    expect(find.text('board.calendar'), findsOneWidget);
    expect(find.text('board.weather'), findsOneWidget);
    // Calendar was added first, so it must still render above weather.
    expect(
      tester.getRect(find.text('board.calendar')).top,
      lessThan(tester.getRect(find.text('board.weather')).top),
    );
  });

  testWidgets('choosing an intro and a duration saves both and reloads '
      'selected', (tester) async {
    final api = _RecordingAlarmApi();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday');

    await _pumpRoutedForm(tester, api: api, editor: editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Enable Chromecast display'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Chromecast device');
    await tester.tap(find.text('Living room'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Board intro');
    await tester.tap(find.text('Sunrise').last);
    await tester.pumpAndSettle();

    // The intro reveals the duration field, starting unset.
    final durationDropdown = _dropdown('Board intro duration (seconds)');
    expect(durationDropdown, findsOneWidget);
    expect(
      tester
          .widget<DropdownButtonFormField<String>>(durationDropdown)
          .initialValue,
      'Default',
    );

    await _openDropdown(tester, 'Board intro duration (seconds)');
    await tester.tap(find.text('60'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Done'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    expect(api.created!.chromecast.boardIntro, 'Sunrise');
    expect(api.created!.chromecast.boardIntroDuration, 60);

    // Reopening the saved alarm selects the same intro and duration.
    await _pumpRoutedForm(tester, api: api, alarmId: api.created!.id);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(
      tester
          .widget<DropdownButtonFormField<String>>(_dropdown('Board intro'))
          .initialValue,
      'Sunrise',
    );
    expect(
      tester
          .widget<DropdownButtonFormField<String>>(
            _dropdown('Board intro duration (seconds)'),
          )
          .initialValue,
      '60',
    );
  });

  testWidgets(
    'an alarm with no intro duration keeps it unset through an unedited '
    'save',
    (tester) async {
      final api = _RecordingAlarmApi();

      // Seed a stored alarm carrying an intro but no duration.
      final createEditor =
          AlarmEditorController(AlarmController(AlarmRepository(api: api)))
            ..setName('Wake up')
            ..setSonosGroup('group-1')
            ..setRadioStation('radio-uri', 'Radio')
            ..toggleDay('monday')
            ..setChromecastEnabled(true)
            ..setChromecastBoardIntro('Sunrise');

      await _pumpRoutedForm(tester, api: api, editor: createEditor);
      await tester.tap(find.text('Create alarm'));
      await tester.pumpAndSettle();

      expect(api.created!.chromecast.boardIntro, 'Sunrise');
      expect(api.created!.chromecast.boardIntroDuration, isNull);

      // Editing without touching the sheet saves the absence back.
      await _pumpRoutedForm(tester, api: api, alarmId: api.created!.id);
      await tester.tap(find.text('Save changes'));
      await tester.pumpAndSettle();

      expect(api.updated!.chromecast.boardIntro, 'Sunrise');
      expect(api.updated!.chromecast.boardIntroDuration, isNull);
    },
  );

  testWidgets('a stored custom intro duration round-trips unchanged', (
    tester,
  ) async {
    final api = _RecordingAlarmApi();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday')
          ..setChromecastEnabled(true)
          ..setChromecastBoardIntro('board.calendar')
          // A stored duration no offered option matches.
          ..setChromecastBoardIntroDuration(20);

    await _pumpRoutedForm(tester, api: api, editor: editor);
    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    expect(api.created!.chromecast.boardIntroDuration, 20);

    // Reopening shows the duration in the editable custom entry and
    // the same intro selected.
    await _pumpRoutedForm(tester, api: api, alarmId: api.created!.id);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Chromecast'));
    await tester.pumpAndSettle();

    expect(
      tester
          .widget<DropdownButtonFormField<String>>(_dropdown('Board intro'))
          .initialValue,
      'board.calendar',
    );
    final field = find.widgetWithText(
      TextFormField,
      'Board intro duration (seconds)',
    );
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '20');
  });

  testWidgets('the Sonos sheet toggle turns audio off and back on', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..toggleDay('monday');

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    // Enabled with nothing picked yet.
    expect(_sonosSummary(tester), 'Not configured');

    await tester.tap(find.text('Sonos'));
    await tester.pumpAndSettle();

    final enableSwitch = tester.widget<SwitchListTile>(
      find.ancestor(
        of: find.text('Enable Sonos audio'),
        matching: find.byType(SwitchListTile),
      ),
    );
    expect(enableSwitch.value, isTrue);

    // Turning it off hides the group and station pickers and the
    // summary shows Disabled.
    await tester.tap(find.text('Enable Sonos audio'));
    await tester.pumpAndSettle();

    expect(find.text('Sonos speaker group'), findsNothing);
    expect(_sonosSummary(tester), 'Disabled');

    await tester.tap(find.text('Enable Sonos audio'));
    await tester.pumpAndSettle();

    expect(find.text('Sonos speaker group'), findsOneWidget);
    expect(_sonosSummary(tester), 'Not configured');
  });

  testWidgets('a stored out-of-options volume duration stays editable', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..toggleDay('monday')
          ..setGradualVolume(true)
          // A stored duration no offered option matches.
          ..setVolumeDuration(4);

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Sonos'));
    await tester.pumpAndSettle();

    // The out-of-options value renders in the editable custom mode
    // instead of tripping the dropdown's exact-one-item assertion.
    final field = find.widgetWithText(
      TextFormField,
      'Volume increase duration (minutes)',
    );
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '4');
    expect(editor.volumeDuration, 4);
  });

  testWidgets('picking a volume duration option updates the editor', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..toggleDay('monday')
          ..setGradualVolume(true)
          ..setVolumeDuration(5);

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Sonos'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Volume increase duration (minutes)');
    await tester.tap(find.text('10').last);
    await tester.pumpAndSettle();

    expect(editor.volumeDuration, 10);
  });

  testWidgets('a stored out-of-options brightness duration stays editable', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..toggleDay('monday')
          ..setHueEnabled(true)
          ..setGradualBrightness(true)
          // A stored duration no offered option matches.
          ..setBrightnessDuration(4);

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Philips Hue'));
    await tester.pumpAndSettle();

    // The out-of-options value renders in the editable custom mode
    // instead of tripping the dropdown's exact-one-item assertion.
    final field = find.widgetWithText(
      TextFormField,
      'Brightness increase duration (minutes)',
    );
    expect(field, findsOneWidget);
    expect(tester.widget<TextFormField>(field).initialValue, '4');
    expect(editor.brightnessDuration, 4);
  });

  testWidgets('picking a brightness duration option updates the editor', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..toggleDay('monday')
          ..setHueEnabled(true)
          ..setGradualBrightness(true)
          ..setBrightnessDuration(5);

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    await tester.tap(find.text('Philips Hue'));
    await tester.pumpAndSettle();

    await _openDropdown(tester, 'Brightness increase duration (minutes)');
    await tester.tap(find.text('10').last);
    await tester.pumpAndSettle();

    expect(editor.brightnessDuration, 10);
  });

  testWidgets('an editor seeded with Sonos disabled opens the sheet off', (
    tester,
  ) async {
    final editor =
        AlarmEditorController(
            AlarmController(
              AlarmRepository(api: _FakeAlarmApi(HttpException('unused'))),
            ),
          )
          ..setName('Wake up')
          ..setSonosEnabled(false)
          ..toggleDay('monday');

    await _pumpFormWithEditor(tester, editor);
    await _scrollToDeviceSection(tester);

    expect(_sonosSummary(tester), 'Disabled');

    await tester.tap(find.text('Sonos'));
    await tester.pumpAndSettle();

    final enableSwitch = tester.widget<SwitchListTile>(
      find.ancestor(
        of: find.text('Enable Sonos audio'),
        matching: find.byType(SwitchListTile),
      ),
    );
    expect(enableSwitch.value, isFalse);
    expect(find.text('Sonos speaker group'), findsNothing);
  });

  testWidgets('creating an alarm persists its haptics under the '
      'server-assigned ID', (tester) async {
    final api = _ServerAssigningAlarmApi();
    final store = FakeHapticsPreferencesStore();
    final editor =
        AlarmEditorController(AlarmController(AlarmRepository(api: api)))
          ..setName('Wake up')
          ..setSonosGroup('group-1')
          ..setRadioStation('radio-uri', 'Radio')
          ..toggleDay('monday');

    await _pumpRoutedForm(
      tester,
      api: api,
      editor: editor,
      hapticsStore: store,
    );
    await _scrollToHapticsCard(tester);

    await tester.tap(find.text('Vibrate when this alarm fires'));
    await tester.pumpAndSettle();
    await _openDropdown(tester, 'Start delay (minutes)');
    await tester.tap(find.text('5').last);
    await tester.pumpAndSettle();

    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    // The server replaced the client-generated ID, and the haptics
    // key by the ID the save returned.
    expect(api.created!.id, 'server-id-1');
    expect(store.alarms, {
      'server-id-1': const AlarmHaptics(enabled: true, startDelayMinutes: 5),
    });
  });

  testWidgets('reopening an alarm loads its stored haptics into the card', (
    tester,
  ) async {
    final api = _RecordingAlarmApi()..created = _existingAlarm();
    final store = FakeHapticsPreferencesStore()
      ..alarms['alarm-1'] = const AlarmHaptics(
        enabled: true,
        startDelayMinutes: 5,
      );

    await _pumpRoutedForm(
      tester,
      api: api,
      alarmId: 'alarm-1',
      hapticsStore: store,
    );
    await _scrollToHapticsCard(tester);

    final toggle = tester.widget<SwitchListTile>(
      find.ancestor(
        of: find.text('Vibrate when this alarm fires'),
        matching: find.byType(SwitchListTile),
      ),
    );
    expect(toggle.value, isTrue);
    expect(
      tester
          .widget<DropdownButtonFormField<String>>(
            _dropdown('Start delay (minutes)'),
          )
          .initialValue,
      '5',
    );
  });

  testWidgets('saving an edit persists haptics under the existing alarm ID', (
    tester,
  ) async {
    final api = _RecordingAlarmApi()..created = _existingAlarm();
    final store = FakeHapticsPreferencesStore();

    await _pumpRoutedForm(
      tester,
      api: api,
      alarmId: 'alarm-1',
      hapticsStore: store,
    );
    await _scrollToHapticsCard(tester);

    await tester.tap(find.text('Vibrate when this alarm fires'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save changes'));
    await tester.pumpAndSettle();

    expect(api.updated, isNotNull);
    expect(
      store.alarms['alarm-1'],
      const AlarmHaptics(enabled: true, startDelayMinutes: 0),
    );
  });

  testWidgets('a failed save persists no haptics', (tester) async {
    final store = FakeHapticsPreferencesStore();
    await _pumpForm(
      tester,
      saveError: HttpException('API request failed (500): server rejected'),
      hapticsStore: store,
    );
    await _scrollToHapticsCard(tester);

    await tester.tap(find.text('Vibrate when this alarm fires'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Create alarm'));
    await tester.pumpAndSettle();

    expect(store.alarms, isEmpty);
  });
}
