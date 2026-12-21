import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/models/alarm.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/chromecast_devices_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/hue_lights_response.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plugs_response.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_groups_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';

/// Shortest fire window the app treats as firing. The window is
/// display-only heuristics; erring toward showing the stop control
/// longer is safer than hiding it while the alarm is still live.
const _minimumFireWindow = Duration(minutes: 30);

/// How often the controller re-evaluates the firing window, so an
/// alarm's window opening while the app is open shows the firing
/// presentation without a refresh.
const _firingEvaluationInterval = Duration(seconds: 15);

const _weekdayNames = [
  'monday',
  'tuesday',
  'wednesday',
  'thursday',
  'friday',
  'saturday',
  'sunday',
];

/// The device whose home status tile can show a failed status load.
enum HomeDeviceStatus { pi, sonos, hue, kasa, chromecast }

class HomeController extends ChangeNotifier {
  HomeController(
    this._homeApi,
    this._alarmApi,
    this._servicesApi,
    this._devicesApi, {
    required this._hapticsController,
    this._firingHaptic = HapticFeedback.heavyImpact,
    DateTime Function()? clock,
  }) : _clock = clock ?? DateTime.now {
    _firingTick = Timer.periodic(_firingEvaluationInterval, (_) => _tick());
  }

  final HomeApi _homeApi;
  final AlarmApi _alarmApi;
  final ServicesApi _servicesApi;
  final DevicesApi _devicesApi;

  /// The device's haptics state: the master switch gates the firing
  /// haptic, and the firing alarm's own override and start delay come
  /// from its per-alarm entry.
  final HapticsController _hapticsController;

  /// The haptic fired when an alarm starts firing. Injectable so a
  /// test counts dispatches without the platform channel.
  final VoidCallback _firingHaptic;

  final DateTime Function() _clock;

  Timer? _firingTick;

  HealthStatus? _healthStatus;
  SonosResponse? _sonosResponse;
  HueStatus? _hueStatus;
  KasaStatus? _kasaStatus;
  ChromecastStatusResponse? _chromecastResponse;
  List<Alarm> _alarms = [];
  Alarm? _firingAlarm;

  /// Kasa plug display names by plug id, resolved when an alarm starts
  /// firing so the stop rows name plugs the way the alarm form does. A
  /// plug absent from the map renders the generic label.
  Map<String, String> _kasaPlugAliases = {};

  /// Sonos target display names by target id — group ids and member
  /// speaker ids — resolved when an alarm starts firing. A target
  /// absent from the map renders the generic label.
  Map<String, String> _sonosTargetNames = {};

  /// Hue light display names by light id, resolved when an alarm
  /// starts firing. A light absent from the map renders the generic
  /// label.
  Map<String, String> _hueLightNames = {};

  /// Chromecast display names by device id, resolved when an alarm
  /// starts firing. A device absent from the map renders the generic
  /// label.
  Map<String, String> _chromecastDeviceNames = {};

  /// The target-name fetch started by the latest firing transition.
  /// [load] awaits it so a load that opens a fire window settles with
  /// the names resolved; the tick and alarm pushes start it without
  /// awaiting.
  Future<void>? _pendingNameRefresh;

  /// Set in [dispose] so an in-flight alias fetch cannot notify after
  /// the controller is gone.
  bool _disposed = false;

  /// The last error from each device status load, stored as the
  /// caught object so the screen can map it to a friendly sentence.
  Object? _healthError;
  Object? _sonosError;
  Object? _hueError;
  Object? _kasaError;
  Object? _chromecastError;
  Object? _alarmsError;

  bool _isLoading = false;

  bool _isStopping = false;

  /// One entry per service whose stop call failed during the last
  /// composed stop: the service's label and the caught error.
  List<({String label, Object error})> _stopErrors = const [];

  final Set<String> _stoppingTargetKeys = {};
  final Set<String> _stoppedTargetKeys = {};
  final Map<String, Object> _stopTargetErrors = {};

  /// Fire windows the user has fully stopped, keyed by alarm and
  /// window start. The window itself stays open for the alarm's
  /// longest duration, but once every service is stopped there is
  /// nothing left to present.
  final Map<String, DateTime> _dismissedFiringWindows = {};

  HealthStatus? get healthStatus => _healthStatus;
  SonosResponse? get sonosResponse => _sonosResponse;
  HueStatus? get hueStatus => _hueStatus;
  KasaStatus? get kasaStatus => _kasaStatus;
  ChromecastStatusResponse? get chromecastResponse => _chromecastResponse;
  List<Alarm> get alarms => List.unmodifiable(_alarms);

  /// The alarm whose fire window contains the current time, if any.
  Alarm? get firingAlarm => _firingAlarm;

  bool get isAlarmFiring => _firingAlarm != null;

  /// The last error from each device status load, if any.
  Object? get healthError => _healthError;
  Object? get sonosError => _sonosError;
  Object? get hueError => _hueError;
  Object? get kasaError => _kasaError;
  Object? get chromecastError => _chromecastError;
  Object? get alarmsError => _alarmsError;

  /// Clears the last status load error for [device], dismissing its
  /// error line without touching the other devices'.
  void dismissDeviceStatusError(HomeDeviceStatus device) {
    switch (device) {
      case HomeDeviceStatus.pi:
        _healthError = null;
      case HomeDeviceStatus.sonos:
        _sonosError = null;
      case HomeDeviceStatus.hue:
        _hueError = null;
      case HomeDeviceStatus.kasa:
        _kasaError = null;
      case HomeDeviceStatus.chromecast:
        _chromecastError = null;
    }

    notifyListeners();
  }

  bool get isLoading => _isLoading;

  /// Whether a composed stop is in flight.
  bool get isStopping => _isStopping;

  /// One entry per service whose stop call failed during the last
  /// composed stop: the service's label and the caught error. Empty
  /// when every stop succeeded.
  List<({String label, Object error})> get stopErrors =>
      List.unmodifiable(_stopErrors);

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

  /// The last error from stopping [target]'s service, if any.
  Object? alarmServiceError(AlarmStopTarget target) =>
      _stopTargetErrors[target.key];

  /// The resolved display name of a Sonos group or speaker target, or
  /// null when the listing has not resolved it — the stop rows render
  /// the generic label then.
  String? sonosTargetName(String targetId) => _sonosTargetNames[targetId];

  /// The resolved display name of a Hue light, or null when the
  /// listing has not resolved it.
  String? hueLightName(String lightId) => _hueLightNames[lightId];

  /// The resolved display name of a Chromecast device, or null when
  /// the listing has not resolved it.
  String? chromecastDeviceName(String deviceId) =>
      _chromecastDeviceNames[deviceId];

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;

    _healthError = null;
    _sonosError = null;
    _hueError = null;
    _kasaError = null;
    _chromecastError = null;
    _alarmsError = null;
    _stopErrors = const [];
    _stoppingTargetKeys.clear();
    _stoppedTargetKeys.clear();
    _stopTargetErrors.clear();

    notifyListeners();

    await Future.wait([
      _loadHealth(),
      _loadSonos(),
      _loadHue(),
      _loadKasa(),
      _loadChromecast(),
      _loadAlarms(),
    ]);

    _updateFiringAlarm();

    final pendingRefresh = _pendingNameRefresh;
    if (pendingRefresh != null) {
      await pendingRefresh;
      _pendingNameRefresh = null;
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Replaces the cached alarm list with [alarms] and re-evaluates
  /// the firing state against it. The bootstrap pushes
  /// [AlarmController]'s list through here on every mutation: the
  /// firing tick only sees this cache, so without the push an alarm
  /// saved after launch would never fire its panel until a manual
  /// refresh.
  void replaceAlarms(List<Alarm> alarms) {
    _alarms = List.of(alarms);

    final wasFiring = _firingAlarm;
    _updateFiringAlarm();

    if (!identical(wasFiring, _firingAlarm)) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _firingTick?.cancel();
    _firingTick = null;
    super.dispose();
  }

  /// Stop everything the firing alarm controls, one call per shown
  /// row: the Sonos target with the audio backstop folded in (or the
  /// audio backstop alone when no Sonos target is configured), the
  /// Hue lights, the alarm's selected Kasa plugs, and the Chromecast
  /// board. The calls run concurrently and each failure is collected
  /// into [stopErrors] without aborting the others.
  Future<void> stopFiringAlarm() async {
    final alarm = _firingAlarm;
    if (alarm == null || _isStopping) return;

    _isStopping = true;
    _stopErrors = const [];
    _stopTargetErrors.clear();
    notifyListeners();

    final errors = <({String label, Object error})>[];

    await Future.wait([
      for (final target in _stopTargetsFor(alarm))
        _stopTarget(alarm, target, errors),
    ]);

    _stopErrors = errors;
    _isStopping = false;
    _dismissFiringIfFullyStopped();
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
    _dismissFiringIfFullyStopped();

    notifyListeners();
  }

  /// Ends the firing presentation once every service the firing alarm
  /// controls has stopped, even though the fire window is still open:
  /// nothing is running, so there is nothing left to stop. Stopping one
  /// row at a time dismisses on the last one landing. Partial stops and
  /// failures leave the presentation up.
  void _dismissFiringIfFullyStopped() {
    final alarm = _firingAlarm;
    if (alarm == null) return;

    final targets = _stopTargetsFor(alarm);
    if (targets.isEmpty) return;
    if (!targets.every((target) => _stoppedTargetKeys.contains(target.key))) {
      return;
    }

    final start = _fireWindowStart(alarm, _clock());
    if (start != null) {
      _dismissedFiringWindows[_firingWindowKey(alarm, start)] = start;
    }

    _firingAlarm = null;
    _stopErrors = const [];
    _stoppingTargetKeys.clear();
    _stoppedTargetKeys.clear();
    _stopTargetErrors.clear();
  }

  String _firingWindowKey(Alarm alarm, DateTime start) {
    return '${alarm.id}|${start.toIso8601String()}';
  }

  /// The targets [alarm] controls that the stop control acts on: one
  /// row per configured target, named as the alarm settings name it,
  /// and no row for unconfigured services. The audio backstop folds
  /// into the Sonos row's call when the alarm has a Sonos target;
  /// without one, the audio row carries it alone.
  List<AlarmStopTarget> _stopTargetsFor(Alarm alarm) {
    final sonosTarget = alarm.sonos.target;
    final sonosConfigured = alarm.sonos.enabled && sonosTarget.id.isNotEmpty;

    return [
      if (sonosConfigured)
        AlarmStopTarget(
          AlarmStopService.sonos,
          name: _sonosTargetNames[sonosTarget.id],
        )
      else
        const AlarmStopTarget(AlarmStopService.audio),
      if (alarm.hue.enabled)
        AlarmStopTarget(
          AlarmStopService.hue,
          name: _hueRowName(alarm.hue.lightIds),
        ),
      if (alarm.kasa.enabled)
        for (final plugId in alarm.kasa.plugIds)
          AlarmStopTarget(
            AlarmStopService.kasa,
            plugId: plugId,
            name: _kasaPlugAliases[plugId],
          ),
      if (alarm.chromecast.enabled)
        AlarmStopTarget(
          AlarmStopService.chromecast,
          name: _chromecastDeviceNames[alarm.chromecast.deviceId],
        ),
    ];
  }

  /// The Hue row's display name: the configured lights' resolved
  /// names joined, or null — leaving the generic label — when any
  /// light is unresolved.
  String? _hueRowName(List<String> lightIds) {
    if (lightIds.isEmpty) return null;

    final names = <String>[];
    for (final lightId in lightIds) {
      final name = _hueLightNames[lightId];
      if (name == null) return null;
      names.add(name);
    }
    return names.join(' + ');
  }

  /// Runs one target's stop call, records its outcome, and appends a
  /// label-and-error entry to [errors] when it fails.
  Future<void> _stopTarget(
    Alarm alarm,
    AlarmStopTarget target, [
    List<({String label, Object error})>? errors,
  ]) async {
    final key = target.key;
    _stoppingTargetKeys.add(key);

    try {
      switch (target.service) {
        case AlarmStopService.audio:
          await _servicesApi.stopAudio();
        case AlarmStopService.sonos:
          // The audio backstop folds into the Sonos row's call: the
          // server's audio service may be playing alongside the
          // target. Speaker targets have no stop endpoint, so their
          // row carries the backstop alone.
          await Future.wait([
            if (alarm.sonos.target.type == 'group')
              _servicesApi.stopSonosGroup(alarm.sonos.target.id),
            _servicesApi.stopAudio(),
          ]);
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
      _stopTargetErrors[key] = error;
      errors?.add((label: target.label, error: error));
    } finally {
      _stoppingTargetKeys.remove(key);
    }
  }

  Future<void> _loadHealth() async {
    try {
      _healthStatus = await _homeApi.getHealth();
    } catch (error) {
      _healthError = error;
    }
  }

  Future<void> _loadSonos() async {
    try {
      _sonosResponse = await _homeApi.getSonos();
    } catch (error) {
      _sonosError = error;
    }
  }

  Future<void> _loadHue() async {
    try {
      _hueStatus = await _homeApi.getHue();
    } catch (error) {
      _hueError = error;
    }
  }

  Future<void> _loadKasa() async {
    try {
      _kasaStatus = await _servicesApi.getKasa();
    } catch (error) {
      _kasaError = error;
    }
  }

  Future<void> _loadChromecast() async {
    try {
      _chromecastResponse = await _servicesApi.getChromecast();
    } catch (error) {
      _chromecastError = error;
    }
  }

  Future<void> _loadAlarms() async {
    try {
      _alarms = await _alarmApi.getAlarms();
    } catch (error) {
      _alarmsError = error;
    }
  }

  /// Re-runs the firing evaluation against the cached alarm list.
  /// Listeners hear about it only when the firing state itself
  /// changes, so a tick that finds nothing new rebuilds nothing.
  void _tick() {
    final wasFiring = _firingAlarm;

    _updateFiringAlarm();

    if (!identical(wasFiring, _firingAlarm)) notifyListeners();
  }

  void _updateFiringAlarm() {
    final now = _clock();
    final previous = _firingAlarm;

    // Dismissals only need to outlive their own window; anything older
    // can never match again.
    _dismissedFiringWindows.removeWhere(
      (_, start) => now.isAfter(start.add(const Duration(days: 2))),
    );

    _firingAlarm = null;

    for (final alarm in _alarms) {
      final start = _fireWindowStart(alarm, now);

      if (start == null) continue;
      if (_dismissedFiringWindows.containsKey(_firingWindowKey(alarm, start))) {
        continue;
      }

      _firingAlarm = alarm;
      break;
    }

    // A newly firing alarm fires its haptic and names its targets on
    // the stop rows, so resolve their display names from the
    // discovered device listings.
    final firing = _firingAlarm;
    if (firing != null && !identical(previous, firing)) {
      _dispatchFiringHaptic(firing);
      _pendingNameRefresh = _refreshTargetNames(firing);
    }
  }

  /// Resolves the firing alarm's target display names — Sonos group
  /// or speaker, Hue lights, Kasa plugs, Chromecast device — from the
  /// discovered device listings, each only for the services the alarm
  /// has enabled. Cosmetic only: a failed listing keeps the previous
  /// names, and an unresolved id renders the generic label on the
  /// stop rows.
  Future<void> _refreshTargetNames(Alarm alarm) async {
    await Future.wait([
      if (alarm.sonos.enabled) _refreshSonosTargetNames(),
      if (alarm.hue.enabled) _refreshHueLightNames(),
      if (alarm.kasa.enabled) _refreshKasaPlugAliases(),
      if (alarm.chromecast.enabled) _refreshChromecastDeviceNames(),
    ]);
  }

  /// Resolves the discovered Sonos groups' and their member speakers'
  /// display names by target id, so the stop rows name the alarm's
  /// Sonos target the way the alarm form does. Cosmetic only: a
  /// failed fetch keeps the previous names or the generic label.
  Future<void> _refreshSonosTargetNames() async {
    final SonosGroupsResponse response;
    try {
      response = await _devicesApi.getSonosGroups();
    } on Object {
      // Cosmetic only: keep the previous names or the generic label.
      return;
    }

    if (_disposed) return;

    final names = <String, String>{
      for (final group in response.groups) group.id: group.name,
      for (final group in response.groups)
        for (final member in group.members) member.speakerId: member.name,
    };
    if (mapEquals(_sonosTargetNames, names)) return;

    _sonosTargetNames = names;
    notifyListeners();
  }

  /// Resolves the discovered Hue lights' display names by light id.
  /// Cosmetic only: a failed fetch keeps the previous names or the
  /// generic label.
  Future<void> _refreshHueLightNames() async {
    final HueLightsResponse response;
    try {
      response = await _devicesApi.getHueLights();
    } on Object {
      // Cosmetic only: keep the previous names or the generic label.
      return;
    }

    if (_disposed) return;

    final names = {for (final light in response.lights) light.id: light.name};
    if (mapEquals(_hueLightNames, names)) return;

    _hueLightNames = names;
    notifyListeners();
  }

  /// Resolves the discovered Chromecast devices' display names by
  /// device id. Cosmetic only: a failed fetch keeps the previous
  /// names or the generic label.
  Future<void> _refreshChromecastDeviceNames() async {
    final ChromecastDevicesResponse response;
    try {
      response = await _devicesApi.getChromecastDevices();
    } on Object {
      // Cosmetic only: keep the previous names or the generic label.
      return;
    }

    if (_disposed) return;

    final names = {
      for (final device in response.devices) device.id: device.name,
    };
    if (mapEquals(_chromecastDeviceNames, names)) return;

    _chromecastDeviceNames = names;
    notifyListeners();
  }

  /// Fires the newly firing alarm's haptic, gated by the device's
  /// master switch and the alarm's own override, delayed by the
  /// alarm's start-delay offset. The override read is async, so the
  /// dispatch starts without awaiting, like the alias refresh; a
  /// dispose before the read or the delay elapses cancels it. The
  /// master switch is read when the haptic fires, so turning it off
  /// during the delay silences the haptic.
  Future<void> _dispatchFiringHaptic(Alarm alarm) async {
    final haptics = await _hapticsController.hapticsForAlarm(alarm.id);
    if (_disposed || !haptics.enabled) return;

    final delay = Duration(minutes: haptics.startDelayMinutes);
    if (delay == Duration.zero) {
      _hapticsController.feedback(_firingHaptic);
      return;
    }

    Timer(delay, () {
      if (_disposed) return;
      _hapticsController.feedback(_firingHaptic);
    });
  }

  /// Resolves the discovered Kasa plugs' display names by plug id for
  /// the stop rows. Cosmetic only: a failed fetch leaves the previous
  /// names, or the generic label, in place, and stop calls still
  /// dispatch the plug ids.
  Future<void> _refreshKasaPlugAliases() async {
    final KasaPlugsResponse response;
    try {
      response = await _devicesApi.getKasaPlugs();
    } on Object {
      // Cosmetic only: keep the previous names or the generic label.
      return;
    }

    if (_disposed) return;

    final aliases = {for (final plug in response.plugs) plug.id: plug.alias};
    if (mapEquals(_kasaPlugAliases, aliases)) return;

    _kasaPlugAliases = aliases;
    notifyListeners();
  }

  /// The start of [alarm]'s fire window containing [now], or null when
  /// [now] is outside it or the alarm is not schedulable.
  ///
  /// The window starts at the alarm's fire time and lasts the longest
  /// of its configured action durations (gradual Sonos volume, gradual
  /// Hue brightness, Chromecast board display) or [_minimumFireWindow],
  /// whichever is longer. Schedule matching mirrors the server
  /// scheduler: a one-off alarm's fixed date, or any listed weekday.
  DateTime? _fireWindowStart(Alarm alarm, DateTime now) {
    if (!alarm.enabled) return null;

    final parts = alarm.time.split(':');
    if (parts.length != 2) return null;

    final hour = int.tryParse(parts[0]);
    final minute = int.tryParse(parts[1]);

    if (hour == null ||
        minute == null ||
        hour < 0 ||
        hour > 23 ||
        minute < 0 ||
        minute > 59) {
      return null;
    }

    final window = _fireWindow(alarm);

    if (alarm.date != null) {
      final date = alarm.date!;
      final start = DateTime(date.year, date.month, date.day, hour, minute);

      return _withinFireWindow(start, window, now) ? start : null;
    }

    if (alarm.days.isEmpty) return null;

    final days = alarm.days.map((day) => day.toLowerCase()).toSet();

    // Check yesterday as well so a late fire whose window crosses
    // midnight still shows as firing after midnight.
    final today = DateTime(now.year, now.month, now.day);

    for (final day in [today, today.subtract(const Duration(days: 1))]) {
      if (!days.contains(_weekdayNames[day.weekday - 1])) continue;

      final start = DateTime(day.year, day.month, day.day, hour, minute);

      if (_withinFireWindow(start, window, now)) return start;
    }

    return null;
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
