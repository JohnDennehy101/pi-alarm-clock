import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_save_error.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/domain/models/alarm_haptics.dart';

class AlarmEditorController extends ChangeNotifier {
  AlarmEditorController(this._alarmController);

  final AlarmController _alarmController;

  static const weekdays = [
    'monday',
    'tuesday',
    'wednesday',
    'thursday',
    'friday',
    'saturday',
    'sunday',
  ];

  String _name = '';
  int _hour = 7;
  int _minute = 30;
  bool _enabled = true;
  bool _isOneOff = false;
  DateTime? _date;
  final Set<String> _selectedDays = {};

  // Sonos settings. Enabled by default: the server's migration default
  // and its decoding of an absent flag both treat Sonos as enabled.
  bool _sonosEnabled = true;
  String? _selectedSonosGroupId;
  String? _selectedRadioUri;
  String? _selectedRadioName;
  int _sonosVolume = 15;
  bool _gradualVolume = false;
  int _volumeDuration = 2;

  // Hue settings
  bool _hueEnabled = false;
  final Set<String> _selectedHueLightIds = {};
  int _hueStartBrightness = 5;
  int _hueBrightness = 60;
  bool _gradualBrightness = false;
  int _brightnessDuration = 2;

  // Kasa settings
  bool _kasaEnabled = false;
  final Set<String> _selectedKasaPlugIds = {};

  // Chromecast settings
  bool _chromecastEnabled = false;
  String _selectedChromecastDeviceId = '';
  int _chromecastDisplayOffsetMinutes = 0;
  int _chromecastDisplayDurationMinutes = 0;

  // The calendar the board cast renders; null references no calendar.
  String? _chromecastCalendarId;

  // The board timeline selection is mutually exclusive: either a
  // stored preset reference or a custom-order expression, never both
  // (the server rejects an alarm carrying both).
  String? _chromecastBoardTimelinePreset;
  String _chromecastBoardTimeline = '';
  String _chromecastBoardIntro = '';

  // The intro duration override in whole seconds; null leaves the
  // resolved intro views' default durations in place.
  int? _chromecastBoardIntroDuration;

  // The device-local haptics for this alarm: buffered here like the
  // other fields and persisted by the form screen after a successful
  // save, keyed by the alarm ID the server assigns.
  AlarmHaptics _haptics = AlarmHaptics.defaults;

  // Existing alarm state
  Alarm? _existingAlarm;
  bool _isLoading = false;
  bool _notFound = false;

  // Error from the last failed save attempt, mapped to the editor
  // section that should display it.
  AlarmSaveError? _saveError;

  String get name => _name;
  int get hour => _hour;
  int get minute => _minute;
  bool get enabled => _enabled;
  bool get isOneOff => _isOneOff;
  DateTime? get date => _date;
  Set<String> get selectedDays => Set.unmodifiable(_selectedDays);

  bool get sonosEnabled => _sonosEnabled;
  String? get selectedSonosGroupId => _selectedSonosGroupId;
  String? get selectedRadioUri => _selectedRadioUri;
  String? get selectedRadioName => _selectedRadioName;
  int get sonosVolume => _sonosVolume;
  bool get gradualVolume => _gradualVolume;
  int get volumeDuration => _volumeDuration;

  bool get hueEnabled => _hueEnabled;
  Set<String> get selectedHueLightIds => Set.unmodifiable(_selectedHueLightIds);
  int get hueStartBrightness => _hueStartBrightness;
  int get hueBrightness => _hueBrightness;
  bool get gradualBrightness => _gradualBrightness;
  int get brightnessDuration => _brightnessDuration;

  bool get kasaEnabled => _kasaEnabled;
  Set<String> get selectedKasaPlugIds => Set.unmodifiable(_selectedKasaPlugIds);

  bool get chromecastEnabled => _chromecastEnabled;
  String get selectedChromecastDeviceId => _selectedChromecastDeviceId;
  int get chromecastDisplayOffsetMinutes => _chromecastDisplayOffsetMinutes;
  int get chromecastDisplayDurationMinutes => _chromecastDisplayDurationMinutes;
  String? get chromecastCalendarId => _chromecastCalendarId;
  String? get chromecastBoardTimelinePreset => _chromecastBoardTimelinePreset;
  String get chromecastBoardTimeline => _chromecastBoardTimeline;
  String get chromecastBoardIntro => _chromecastBoardIntro;
  int? get chromecastBoardIntroDuration => _chromecastBoardIntroDuration;

  AlarmHaptics get haptics => _haptics;

  Alarm? get existingAlarm => _existingAlarm;
  bool get isLoading => _isLoading;
  bool get notFound => _notFound;
  bool get isEditing => _existingAlarm != null;
  AlarmSaveError? get saveError => _saveError;

  void setName(String value) {
    _name = value;
  }

  void setTime(int hour, int minute) {
    _hour = hour;
    _minute = minute;
    notifyListeners();
  }

  void setEnabled(bool value) {
    _enabled = value;
    notifyListeners();
  }

  void setOneOff(bool value) {
    _isOneOff = value;
    notifyListeners();
  }

  void setDate(DateTime? value) {
    _date = value;
    notifyListeners();
  }

  void toggleDay(String day) {
    if (!_selectedDays.add(day)) {
      _selectedDays.remove(day);
    }
    notifyListeners();
  }

  void setSonosEnabled(bool value) {
    _sonosEnabled = value;
    notifyListeners();
  }

  void setSonosGroup(String? groupId) {
    _selectedSonosGroupId = groupId;
    _selectedRadioUri = null;
    _selectedRadioName = null;
    notifyListeners();
  }

  void setRadioStation(String? uri, String? name) {
    _selectedRadioUri = uri;
    _selectedRadioName = name;
    notifyListeners();
  }

  void setSonosVolume(int value) {
    _sonosVolume = value;
    notifyListeners();
  }

  void setGradualVolume(bool value) {
    _gradualVolume = value;
    notifyListeners();
  }

  void setVolumeDuration(int value) {
    _volumeDuration = value;
    notifyListeners();
  }

  void setHueEnabled(bool value) {
    _hueEnabled = value;
    notifyListeners();
  }

  void toggleHueLight(String lightId, bool selected) {
    if (selected) {
      _selectedHueLightIds.add(lightId);
    } else {
      _selectedHueLightIds.remove(lightId);
    }
    notifyListeners();
  }

  void setHueStartBrightness(int value) {
    _hueStartBrightness = value;
    notifyListeners();
  }

  void setHueBrightness(int value) {
    _hueBrightness = value;
    notifyListeners();
  }

  void setGradualBrightness(bool value) {
    _gradualBrightness = value;
    notifyListeners();
  }

  void setBrightnessDuration(int value) {
    _brightnessDuration = value;
    notifyListeners();
  }

  void setKasaEnabled(bool value) {
    _kasaEnabled = value;
    notifyListeners();
  }

  void toggleKasaPlug(String plugId, bool selected) {
    if (selected) {
      _selectedKasaPlugIds.add(plugId);
    } else {
      _selectedKasaPlugIds.remove(plugId);
    }
    notifyListeners();
  }

  void setChromecastEnabled(bool value) {
    _chromecastEnabled = value;
    notifyListeners();
  }

  void setChromecastDevice(String deviceId) {
    _selectedChromecastDeviceId = deviceId;
    notifyListeners();
  }

  void setChromecastDisplayOffsetMinutes(int value) {
    _chromecastDisplayOffsetMinutes = value;
    notifyListeners();
  }

  void setChromecastDisplayDurationMinutes(int value) {
    _chromecastDisplayDurationMinutes = value;
    notifyListeners();
  }

  void setChromecastCalendarId(String? value) {
    _chromecastCalendarId = value;
    notifyListeners();
  }

  /// Selects the custom-order expression, clearing any preset
  /// reference: the two selections are mutually exclusive.
  void setChromecastBoardTimeline(String value) {
    _chromecastBoardTimelinePreset = null;
    _chromecastBoardTimeline = value;
    notifyListeners();
  }

  /// Selects the stored preset reference, clearing any custom-order
  /// expression: the two selections are mutually exclusive.
  void setChromecastBoardTimelinePreset(String? name) {
    _chromecastBoardTimelinePreset = name;
    _chromecastBoardTimeline = '';
    notifyListeners();
  }

  void setChromecastBoardIntro(String value) {
    _chromecastBoardIntro = value;
    notifyListeners();
  }

  void setChromecastBoardIntroDuration(int? value) {
    _chromecastBoardIntroDuration = value;
    notifyListeners();
  }

  /// Replaces the whole haptics value — used when the form loads the
  /// stored entry for an alarm being edited.
  void setHaptics(AlarmHaptics value) {
    _haptics = value;
    notifyListeners();
  }

  void setHapticsEnabled(bool value) {
    _haptics = AlarmHaptics(
      enabled: value,
      startDelayMinutes: _haptics.startDelayMinutes,
    );
    notifyListeners();
  }

  void setHapticsStartDelayMinutes(int value) {
    _haptics = AlarmHaptics(
      enabled: _haptics.enabled,
      startDelayMinutes: value,
    );
    notifyListeners();
  }

  void setSaveError(AlarmSaveError? error) {
    _saveError = error;
    notifyListeners();
  }

  Future<void> load(String? alarmId) async {
    if (alarmId == null) return;

    _isLoading = true;
    _notFound = false;
    notifyListeners();

    var alarm = _findAlarm(alarmId);

    if (alarm == null) {
      await _alarmController.load();
      alarm = _findAlarm(alarmId);
    }

    if (alarm == null) {
      _notFound = true;
      _isLoading = false;
      notifyListeners();
      return;
    }

    _populateFromAlarm(alarm);

    _isLoading = false;
    notifyListeners();
  }

  Alarm? _findAlarm(String alarmId) {
    for (final alarm in _alarmController.alarms) {
      if (alarm.id == alarmId) return alarm;
    }
    return null;
  }

  void _populateFromAlarm(Alarm alarm) {
    _existingAlarm = alarm;

    _name = alarm.name;

    final timeParts = alarm.time.split(':');
    _hour = int.parse(timeParts[0]);
    _minute = int.parse(timeParts[1]);

    _enabled = alarm.enabled;
    _isOneOff = alarm.date != null;
    _date = alarm.date;

    _selectedDays
      ..clear()
      ..addAll(alarm.days);

    final sonos = alarm.sonos;
    _sonosEnabled = sonos.enabled;
    _selectedSonosGroupId = sonos.target.id;
    _selectedRadioUri = sonos.source.uri;
    _selectedRadioName = sonos.source.name;
    _sonosVolume = sonos.volume;
    _gradualVolume = sonos.gradualVolume;
    _volumeDuration = sonos.volumeDuration;

    final hue = alarm.hue;
    _hueEnabled = hue.enabled;
    _selectedHueLightIds
      ..clear()
      ..addAll(hue.lightIds);
    _hueStartBrightness = hue.startBrightness;
    _hueBrightness = hue.brightness;
    _gradualBrightness = hue.gradualBrightness;
    _brightnessDuration = hue.brightnessDuration;

    final kasa = alarm.kasa;
    _kasaEnabled = kasa.enabled;
    _selectedKasaPlugIds
      ..clear()
      ..addAll(kasa.plugIds);

    final chromecast = alarm.chromecast;
    _chromecastEnabled = chromecast.enabled;
    _selectedChromecastDeviceId = chromecast.deviceId;
    _chromecastDisplayOffsetMinutes = chromecast.displayOffsetMinutes;
    _chromecastDisplayDurationMinutes = chromecast.displayDurationMinutes;
    _chromecastCalendarId = chromecast.calendarId;
    _chromecastBoardTimelinePreset = chromecast.boardTimelinePreset;
    _chromecastBoardTimeline = chromecast.boardTimeline;
    _chromecastBoardIntro = chromecast.boardIntro;
    _chromecastBoardIntroDuration = chromecast.boardIntroDuration;
  }

  String? validate() {
    if (_isOneOff && _date == null) {
      return 'Please select a date.';
    }

    if (!_isOneOff && _selectedDays.isEmpty) {
      return 'Please select at least one day.';
    }

    if (_sonosEnabled &&
        (_selectedSonosGroupId == null ||
            _selectedRadioUri == null ||
            _selectedRadioUri!.isEmpty)) {
      return 'Select a Sonos group and radio station.';
    }

    if (_hueEnabled && _selectedHueLightIds.isEmpty) {
      return 'Select at least one Hue light.';
    }

    return null;
  }

  Alarm buildAlarm() {
    final existing = _existingAlarm;

    // A disabled Sonos stores empty target and source strings; the
    // server skips its Sonos validation when the flag is off.
    final sonos = SonosSettings(
      enabled: _sonosEnabled,
      target: _sonosEnabled
          ? SonosTarget(type: 'group', id: _selectedSonosGroupId!)
          : const SonosTarget(type: '', id: ''),
      source: _sonosEnabled
          ? AudioSource(
              type: 'radio',
              uri: _selectedRadioUri,
              name: _selectedRadioName,
            )
          : const AudioSource(type: ''),
      volume: _sonosVolume,
      gradualVolume: _gradualVolume,
      volumeDuration: _volumeDuration,
    );

    final hue = HueSettings(
      enabled: _hueEnabled,
      lightIds: _hueEnabled ? _selectedHueLightIds.toList() : [],
      startBrightness: _hueStartBrightness,
      brightness: _hueBrightness,
      gradualBrightness: _gradualBrightness,
      brightnessDuration: _brightnessDuration,
    );

    final kasa = KasaSettings(
      enabled: _kasaEnabled,
      plugIds: _kasaEnabled ? _selectedKasaPlugIds.toList() : [],
    );

    final chromecast = ChromecastSettings(
      enabled: _chromecastEnabled,
      deviceId: _chromecastEnabled ? _selectedChromecastDeviceId : '',
      displayOffsetMinutes: _chromecastEnabled
          ? _chromecastDisplayOffsetMinutes
          : 0,
      displayDurationMinutes: _chromecastEnabled
          ? _chromecastDisplayDurationMinutes
          : 0,
      calendarId: _chromecastEnabled ? _chromecastCalendarId : null,
      boardTimeline: _chromecastEnabled ? _chromecastBoardTimeline : '',
      boardTimelinePreset: _chromecastEnabled
          ? _chromecastBoardTimelinePreset
          : null,
      boardIntro: _chromecastEnabled ? _chromecastBoardIntro : '',
      boardIntroDuration: _chromecastEnabled
          ? _chromecastBoardIntroDuration
          : null,
    );

    return Alarm(
      id: existing?.id ?? const Uuid().v4(),
      name: _name.trim(),
      time:
          '${_hour.toString().padLeft(2, '0')}:'
          '${_minute.toString().padLeft(2, '0')}',
      enabled: _enabled,
      days: _isOneOff ? [] : weekdays.where(_selectedDays.contains).toList(),
      date: _isOneOff ? _date : null,
      sonos: sonos,
      hue: hue,
      kasa: kasa,
      chromecast: chromecast,
      createdAt: existing?.createdAt,
      updatedAt: existing?.updatedAt,
    );
  }
}
