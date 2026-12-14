import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';

/// Shortest fire window the app treats as firing. The window is
/// display-only heuristics; erring toward showing the stop control
/// longer is safer than hiding it while the alarm is still live.
const _minimumFireWindow = Duration(minutes: 30);

const _weekdayNames = [
  'monday',
  'tuesday',
  'wednesday',
  'thursday',
  'friday',
  'saturday',
  'sunday',
];

class HomeController extends ChangeNotifier {
  HomeController(
    this._homeApi,
    this._alarmApi,
    this._servicesApi, {
    DateTime Function()? clock,
  }) : _clock = clock ?? DateTime.now;

  final HomeApi _homeApi;
  final AlarmApi _alarmApi;
  final ServicesApi _servicesApi;
  final DateTime Function() _clock;

  HealthStatus? _healthStatus;
  SonosResponse? _sonosResponse;
  HueStatus? _hueStatus;
  List<Alarm> _alarms = [];
  Alarm? _firingAlarm;

  String? _healthError;
  String? _sonosError;
  String? _hueError;
  String? _alarmsError;

  bool _isLoading = false;

  bool _isStopping = false;
  List<String> _stopErrors = const [];

  final Set<String> _stoppingTargetKeys = {};
  final Set<String> _stoppedTargetKeys = {};
  final Map<String, String> _stopTargetErrors = {};

  HealthStatus? get healthStatus => _healthStatus;
  SonosResponse? get sonosResponse => _sonosResponse;
  HueStatus? get hueStatus => _hueStatus;
  List<Alarm> get alarms => List.unmodifiable(_alarms);

  /// The alarm whose fire window contains the current time, if any.
  Alarm? get firingAlarm => _firingAlarm;

  bool get isAlarmFiring => _firingAlarm != null;

  String? get healthError => _healthError;
  String? get sonosError => _sonosError;
  String? get hueError => _hueError;
  String? get alarmsError => _alarmsError;

  bool get isLoading => _isLoading;

  /// Whether a composed stop is in flight.
  bool get isStopping => _isStopping;

  /// One entry per service whose stop call failed during the last
  /// composed stop, formatted as "Service: error". Empty when every
  /// stop succeeded.
  List<String> get stopErrors => List.unmodifiable(_stopErrors);

  /// One row per service the firing alarm controls, in the same order
  /// as the composed stop calls them. Empty when no alarm is firing.
  List<AlarmStopTarget> get alarmStopTargets {
    final alarm = _firingAlarm;
    if (alarm == null) return const [];
    return _stopTargetsFor(alarm);
  }

  bool isStoppingAlarmService(AlarmStopTarget target) =>
      _stoppingTargetKeys.contains(target.key);

  bool isAlarmServiceStopped(AlarmStopTarget target) =>
      _stoppedTargetKeys.contains(target.key);

  String? alarmServiceError(AlarmStopTarget target) =>
      _stopTargetErrors[target.key];

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;

    _healthError = null;
    _sonosError = null;
    _hueError = null;
    _alarmsError = null;
    _stopErrors = const [];
    _stoppingTargetKeys.clear();
    _stoppedTargetKeys.clear();
    _stopTargetErrors.clear();

    notifyListeners();

    await Future.wait([_loadHealth(), _loadSonos(), _loadHue(), _loadAlarms()]);

    _updateFiringAlarm();

    _isLoading = false;

    notifyListeners();
  }

  /// Stop everything the firing alarm controls: the server audio
  /// service, the alarm's Sonos group, Hue lights, the alarm's
  /// selected Kasa plugs, and the Chromecast board. The calls run
  /// concurrently and each failure is collected into [stopErrors]
  /// without aborting the others.
  Future<void> stopFiringAlarm() async {
    final alarm = _firingAlarm;
    if (alarm == null || _isStopping) return;

    _isStopping = true;
    _stopErrors = const [];
    _stopTargetErrors.clear();
    notifyListeners();

    final errors = <String>[];

    await Future.wait([
      for (final target in _stopTargetsFor(alarm))
        _stopTarget(alarm, target, errors),
    ]);

    _stopErrors = errors;
    _isStopping = false;
    notifyListeners();
  }

  /// Stop a single service of the firing alarm through the same call
  /// the composed stop makes for it. Other services are untouched.
  Future<void> stopAlarmService(AlarmStopTarget target) async {
    final alarm = _firingAlarm;
    if (alarm == null ||
        _isStopping ||
        _stoppingTargetKeys.contains(target.key)) {
      return;
    }

    _stoppingTargetKeys.add(target.key);
    notifyListeners();

    await _stopTarget(alarm, target);

    notifyListeners();
  }

  /// The services [alarm] controls that the stop control acts on. The
  /// Sonos row exists only for group targets: speakers have no stop
  /// endpoint and rely on the audio backstop.
  List<AlarmStopTarget> _stopTargetsFor(Alarm alarm) => [
    // Audio stop is the backstop: it covers alarms with no Sonos
    // group, which play through the server's audio service.
    const AlarmStopTarget(AlarmStopService.audio),
    if (alarm.sonos.target.type == 'group')
      const AlarmStopTarget(AlarmStopService.sonos),
    if (alarm.hue.enabled) const AlarmStopTarget(AlarmStopService.hue),
    if (alarm.kasa.enabled)
      for (final plugId in alarm.kasa.plugIds)
        AlarmStopTarget(AlarmStopService.kasa, plugId: plugId),
    if (alarm.chromecast.enabled)
      const AlarmStopTarget(AlarmStopService.chromecast),
  ];

  /// Runs one target's stop call, records its outcome, and appends a
  /// "Service: error" entry to [errors] when it fails.
  Future<void> _stopTarget(
    Alarm alarm,
    AlarmStopTarget target, [
    List<String>? errors,
  ]) async {
    final key = target.key;
    _stoppingTargetKeys.add(key);

    try {
      switch (target.service) {
        case AlarmStopService.audio:
          await _servicesApi.stopAudio();
        case AlarmStopService.sonos:
          await _servicesApi.stopSonosGroup(alarm.sonos.target.id);
        case AlarmStopService.hue:
          await _servicesApi.turnHueOff();
        case AlarmStopService.kasa:
          await _servicesApi.turnKasaPlugOff(target.plugId!);
        case AlarmStopService.chromecast:
          await _servicesApi.stopChromecast(
            deviceId: alarm.chromecast.deviceId,
          );
      }
      _stoppedTargetKeys.add(key);
      _stopTargetErrors.remove(key);
    } catch (error) {
      _stoppedTargetKeys.remove(key);
      _stopTargetErrors[key] = '$error';
      errors?.add('${target.label}: $error');
    } finally {
      _stoppingTargetKeys.remove(key);
    }
  }

  Future<void> _loadHealth() async {
    try {
      _healthStatus = await _homeApi.getHealth();
    } catch (error) {
      _healthError = error.toString();
    }
  }

  Future<void> _loadSonos() async {
    try {
      _sonosResponse = await _homeApi.getSonos();
    } catch (error) {
      _sonosError = error.toString();
    }
  }

  Future<void> _loadHue() async {
    try {
      _hueStatus = await _homeApi.getHue();
    } catch (error) {
      _hueError = error.toString();
    }
  }

  Future<void> _loadAlarms() async {
    try {
      _alarms = await _alarmApi.getAlarms();
    } catch (error) {
      _alarmsError = error.toString();
    }
  }

  void _updateFiringAlarm() {
    final now = _clock();

    _firingAlarm = null;

    for (final alarm in _alarms) {
      if (_isAlarmFiring(alarm, now)) {
        _firingAlarm = alarm;
        break;
      }
    }
  }

  /// Whether [alarm] is enabled and [now] falls inside its fire window.
  ///
  /// The window starts at the alarm's fire time and lasts the longest
  /// of its configured action durations (gradual Sonos volume, gradual
  /// Hue brightness, Chromecast board display) or [_minimumFireWindow],
  /// whichever is longer. Schedule matching mirrors the server
  /// scheduler: a one-off alarm's fixed date, or any listed weekday.
  bool _isAlarmFiring(Alarm alarm, DateTime now) {
    if (!alarm.enabled) return false;

    final parts = alarm.time.split(':');
    if (parts.length != 2) return false;

    final hour = int.tryParse(parts[0]);
    final minute = int.tryParse(parts[1]);

    if (hour == null ||
        minute == null ||
        hour < 0 ||
        hour > 23 ||
        minute < 0 ||
        minute > 59) {
      return false;
    }

    final window = _fireWindow(alarm);

    if (alarm.date != null) {
      final date = alarm.date!;
      final start = DateTime(date.year, date.month, date.day, hour, minute);

      return _withinFireWindow(start, window, now);
    }

    if (alarm.days.isEmpty) return false;

    final days = alarm.days.map((day) => day.toLowerCase()).toSet();

    // Check yesterday as well so a late fire whose window crosses
    // midnight still shows as firing after midnight.
    final today = DateTime(now.year, now.month, now.day);

    for (final day in [today, today.subtract(const Duration(days: 1))]) {
      if (!days.contains(_weekdayNames[day.weekday - 1])) continue;

      final start = DateTime(day.year, day.month, day.day, hour, minute);

      if (_withinFireWindow(start, window, now)) return true;
    }

    return false;
  }

  bool _withinFireWindow(DateTime start, Duration window, DateTime now) {
    return !now.isBefore(start) && now.isBefore(start.add(window));
  }

  Duration _fireWindow(Alarm alarm) {
    var longest = Duration.zero;

    Duration longer(Duration candidate) {
      return candidate > longest ? candidate : longest;
    }

    if (alarm.sonos.gradualVolume) {
      longest = longer(Duration(minutes: alarm.sonos.volumeDuration));
    }

    if (alarm.hue.gradualBrightness) {
      longest = longer(Duration(minutes: alarm.hue.brightnessDuration));
    }

    if (alarm.chromecast.enabled) {
      longest = longer(
        Duration(minutes: alarm.chromecast.displayDurationMinutes),
      );
    }

    return longest > _minimumFireWindow ? longest : _minimumFireWindow;
  }
}
