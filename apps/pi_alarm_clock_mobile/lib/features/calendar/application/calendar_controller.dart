import 'dart:async';

import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';

/// Holds the calendar's latest acknowledged state: the config, the
/// selected date's day view, the advent assignment ledger, and the
/// seasonal video render's status. Every mutation lands here and
/// settles on the server's acknowledged response; a failed mutation
/// keeps the last acknowledged state and records its error for the
/// screen to show inline. The render is poll-based: triggering it
/// starts polling the status endpoint, which pauses when the screen
/// is not visible and resumes from the status endpoint again.
class CalendarController extends ChangeNotifier {
  CalendarController(
    this._calendarApi, {
    this.videoPollInterval = const Duration(seconds: 5),
  });

  final CalendarApi _calendarApi;

  /// How often the render status endpoint is polled while a clip
  /// is still rendering.
  final Duration videoPollInterval;

  CalendarConfigSettings? _config;
  CalendarDayStatus? _day;
  Map<String, String> _assignments = const {};
  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from a calendar edit, shown inline on the
  /// calendar screen.
  Object? _actionError;

  Timer? _videoPollTimer;

  /// Bumped whenever polling starts or stops, so a status answer
  /// that lands after polling stopped is discarded instead of
  /// restarting the loop.
  int _videoPollGeneration = 0;

  String? _videoPanel;
  String? _videoDate;

  /// The last render status the status endpoint acknowledged; null
  /// until a render was triggered or an in-flight one was found.
  CalendarVideoStatus? _videoStatus;

  /// The last error from triggering or polling the render, stored
  /// as the caught object so the screen can map it to a friendly
  /// sentence.
  Object? _videoError;

  CalendarConfigSettings? get config => _config;

  CalendarDayStatus? get day => _day;

  /// The advent season's date-to-image ledger.
  Map<String, String> get assignments => _assignments;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from a calendar edit, if any.
  Object? get actionError => _actionError;

  /// The last render status the status endpoint acknowledged.
  CalendarVideoStatus? get videoStatus => _videoStatus;

  /// True while the status endpoint is being polled for an in-flight
  /// render.
  bool get isPollingVideoStatus => _videoPollTimer != null;

  /// The last error from triggering or polling the render, if any.
  Object? get videoError => _videoError;

  /// Clears the last load error, dismissing its inline error line.
  void dismissError() {
    if (_error == null) return;

    _error = null;
    notifyListeners();
  }

  /// Clears the last edit error, dismissing its inline error line.
  void dismissActionError() {
    if (_actionError == null) return;

    _actionError = null;
    notifyListeners();
  }

  /// Clears the last render error, dismissing its inline error line.
  void dismissVideoError() {
    if (_videoError == null) return;

    _videoError = null;
    notifyListeners();
  }

  /// Loads the config, the day view for [date], and the current
  /// season's advent assignments. The server defaults the day to
  /// today when no date is given.
  Future<void> load({String? date}) async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      final results = await Future.wait([
        _calendarApi.getConfig(),
        _calendarApi.getDay(date: date),
        _calendarApi.listAdventAssignments(),
      ]);

      _config = results[0] as CalendarConfigSettings;
      _day = results[1] as CalendarDayStatus;
      _assignments = results[2] as Map<String, String>;
    } catch (error) {
      _error = error;
    }

    _isLoading = false;

    notifyListeners();

    // A render may be in flight from before an app restart; the
    // status endpoint says so. Checked after the load settles so a
    // failing status never fails the load.
    await _adoptInFlightRender();
  }

  /// Point the advent content at a new image directory and settle
  /// on the acknowledged config. Returns true when the server
  /// acknowledged the edit.
  Future<bool> updateImages(String adventImages) {
    return _runEdit(() async {
      _config = await _calendarApi.updateImages(adventImages);
    });
  }

  /// Show the day view for [date].
  Future<void> selectDate(String date) async {
    try {
      _day = await _calendarApi.getDay(date: date);
      _actionError = null;
    } catch (error) {
      _actionError = error;
    }

    notifyListeners();
  }

  /// Pin or re-pin the entry for a date and settle on the day the
  /// server acknowledged. Returns true when the server acknowledged
  /// the edit.
  Future<bool> setEntry(String date, String image, String message) {
    return _runEdit(() async {
      _day = await _calendarApi.putEntry(date, image, message);
    });
  }

  /// Unpin the entry for a date and reload its day view, since the
  /// delete answers with nothing. Returns true when the server
  /// acknowledged the delete.
  Future<bool> deleteEntry(String date) {
    return _runEdit(() async {
      await _calendarApi.deleteEntry(date);
      _day = await _calendarApi.getDay(date: date);
    });
  }

  /// Swap the image assigned to a date and reload the assignment
  /// ledger so it reflects the server's acknowledged state. Returns
  /// true when the server acknowledged the edit.
  Future<bool> reassignAdventImage(String date, String image) {
    return _runEdit(() async {
      await _calendarApi.putAdventAssignment(date, image);
      _assignments = await _calendarApi.listAdventAssignments();
    });
  }

  /// Trigger the seasonal video render for one panel and poll the
  /// status endpoint until the clip is ready. The trigger and a
  /// failing status poll stop the polling and record their error;
  /// the render itself runs server-side either way.
  Future<void> renderVideo({String? panel, String? date}) async {
    _cancelVideoPoll();

    try {
      await _calendarApi.renderVideo(panel: panel, date: date);
      _videoError = null;
    } catch (error) {
      _videoError = error;
      notifyListeners();
      return;
    }

    _videoPanel = panel;
    _videoDate = date;

    await _pollVideoStatus();
  }

  /// Stop polling because the calendar screen is not visible. The
  /// render keeps running server-side; [resumeVideoPolling] picks it
  /// back up from the status endpoint.
  void pauseVideoPolling() {
    if (_videoPollTimer == null) return;

    _cancelVideoPoll();

    notifyListeners();
  }

  /// Resume polling from the status endpoint when the calendar
  /// screen becomes visible again. Does nothing unless the last
  /// known status says the clip is still rendering.
  Future<void> resumeVideoPolling() async {
    final status = _videoStatus;

    if (status == null ||
        status.state == _videoStateReady ||
        _videoPollTimer != null) {
      return;
    }

    await _pollVideoStatus();
  }

  /// Adopt a render that is already in flight — after an app
  /// restart, the status endpoint is the only witness — and keep
  /// polling it while the server is still encoding. A status that
  /// says nothing is rendering leaves the video state untouched.
  Future<void> _adoptInFlightRender() async {
    CalendarVideoStatus status;

    try {
      status = await _calendarApi.getVideoStatus(
        panel: _videoPanel,
        date: _videoDate,
      );
    } catch (_) {
      // The video is auxiliary state; a failing status check must
      // not taint the load's acknowledged state or error.
      return;
    }

    switch (status.state) {
      case _videoStateEncoding:
        _videoStatus = status;
        _videoError = null;
        _cancelVideoPoll();
        _videoPollTimer = Timer(videoPollInterval, _pollVideoStatus);
      case _videoStateReady:
        _videoStatus = status;
        _videoError = null;
      default:
        // Missing: nothing is rendering, so there is nothing to
        // show or poll.
        break;
    }

    notifyListeners();
  }

  Future<void> _pollVideoStatus() async {
    final generation = ++_videoPollGeneration;

    try {
      final status = await _calendarApi.getVideoStatus(
        panel: _videoPanel,
        date: _videoDate,
      );

      if (generation != _videoPollGeneration) return;

      _videoStatus = status;
      _videoError = null;

      if (status.state == _videoStateReady) {
        _cancelVideoPoll();
      } else {
        _videoPollTimer = Timer(videoPollInterval, _pollVideoStatus);
      }
    } catch (error) {
      if (generation != _videoPollGeneration) return;

      _videoError = error;
      _cancelVideoPoll();
    }

    notifyListeners();
  }

  void _cancelVideoPoll() {
    _videoPollGeneration++;
    _videoPollTimer?.cancel();
    _videoPollTimer = null;
  }

  @override
  void dispose() {
    _cancelVideoPoll();
    super.dispose();
  }

  static const _videoStateEncoding = 'encoding';
  static const _videoStateReady = 'ready';

  /// Runs an edit and settles on the server's acknowledged state.
  /// Returns true when the server acknowledged it.
  Future<bool> _runEdit(Future<void> Function() edit) async {
    var acknowledged = true;

    try {
      await edit();
      _actionError = null;
    } catch (error) {
      _actionError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }
}
