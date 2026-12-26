import 'dart:async';

import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_assignment.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';

/// Holds one calendar's advent view state: the selected date's day
/// view, the calendar's assignment ledger, the random assignment
/// proposal previewed against it, and the seasonal video render's
/// status. Every content call is scoped to the addressed
/// calendar. Every mutation lands here and settles on the server's
/// acknowledged response; a failed mutation keeps the last
/// acknowledged state and records its error for the screen to show
/// inline. The render is poll-based: triggering it starts polling
/// the status endpoint, which pauses when the app is not in the
/// foreground and resumes from the status endpoint again.
class AdventController extends ChangeNotifier {
  AdventController(
    this._calendarApi, {
    this.calendarId,
    this.videoPollInterval = const Duration(seconds: 5),
  });

  final CalendarApi _calendarApi;

  /// The addressed calendar; the content reads and writes are
  /// meaningless without it, so a null id makes them no-ops.
  final String? calendarId;

  /// How often the render status endpoint is polled while a clip
  /// is still rendering.
  final Duration videoPollInterval;

  CalendarDayStatus? _day;
  List<CalendarAssignment> _assignments = const [];

  /// The random proposal awaiting apply or discard, in the
  /// assignments' list shape. Pure preview state: the ledger is
  /// untouched until the proposal is applied.
  List<CalendarAssignment>? _proposal;

  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from a content edit, stored as the caught
  /// object so the screen can map it to a friendly sentence.
  Object? _actionError;

  Timer? _videoPollTimer;

  /// Bumped whenever polling starts or stops, so a status answer
  /// that lands after polling stopped is discarded instead of
  /// restarting the loop.
  int _videoPollGeneration = 0;

  /// The workbench's picked render panel; null leaves the server's
  /// default in play.
  String? _videoPanel;

  /// The workbench's picked render date (YYYY-MM-DD); null leaves
  /// the server's default in play.
  String? _videoDate;

  /// The last render status the status endpoint acknowledged; null
  /// until a render was triggered or an in-flight one was found.
  CalendarVideoStatus? _videoStatus;

  /// The last error from triggering or polling the render, stored
  /// as the caught object so the screen can map it to a friendly
  /// sentence.
  Object? _videoError;

  /// True while a cast connect-and-load is in flight; the cast
  /// handler holds the request, so the pending state runs from the
  /// tap until the server answers.
  bool _isCasting = false;

  CalendarDayStatus? get day => _day;

  /// The addressed calendar's assignment ledger, in the listing's
  /// order.
  List<CalendarAssignment> get assignments => _assignments;

  /// The random proposal awaiting apply, null when none was
  /// fetched or it was discarded. Nothing is recorded server-side
  /// until the proposal is applied.
  List<CalendarAssignment>? get proposal => _proposal;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from a content edit, if any.
  Object? get actionError => _actionError;

  /// The workbench's picked render panel, null while the server's
  /// default applies.
  String? get videoPanel => _videoPanel;

  /// The workbench's picked render date (YYYY-MM-DD), null while
  /// the server's default applies.
  String? get videoDate => _videoDate;

  /// The last render status the status endpoint acknowledged.
  CalendarVideoStatus? get videoStatus => _videoStatus;

  /// True while the status endpoint is being polled for an in-flight
  /// render.
  bool get isPollingVideoStatus => _videoPollTimer != null;

  /// The last error from triggering or polling the render, if any.
  Object? get videoError => _videoError;

  /// True while the cast connect-and-load is in flight.
  bool get isCasting => _isCasting;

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

  /// Loads the day view for [date] — today when none is given, the
  /// server requires one — and the calendar's assignment ledger.
  Future<void> load({String? date}) async {
    final calendarId = this.calendarId;

    if (calendarId == null || _isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      final results = await Future.wait([
        _calendarApi.getDay(
          calendarId,
          date: date ?? formatCalendarDate(DateTime.now()),
        ),
        _calendarApi.listAssignments(calendarId),
      ]);

      _day = results[0] as CalendarDayStatus;
      _assignments = results[1] as List<CalendarAssignment>;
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

  /// Show the addressed calendar's day view for [date].
  Future<void> selectDate(String date) async {
    final calendarId = this.calendarId;

    if (calendarId == null) return;

    try {
      _day = await _calendarApi.getDay(calendarId, date: date);
      _actionError = null;
    } catch (error) {
      _actionError = error;
    }

    notifyListeners();
  }

  /// Pin or re-pin the addressed calendar's entry for a date and
  /// reload its day view, since the put answers with the stored
  /// entry, not the resolved day. A null [mediaId] stores a
  /// message-only entry. Returns true when the server acknowledged
  /// the edit.
  Future<bool> setEntry(
    String date, {
    required String message,
    String? mediaId,
  }) {
    final calendarId = this.calendarId;

    if (calendarId == null) return Future.value(false);

    return _runEdit(() async {
      await _calendarApi.putEntry(
        calendarId,
        date,
        message: message,
        mediaId: mediaId,
      );
      _day = await _calendarApi.getDay(calendarId, date: date);
    });
  }

  /// Unpin the addressed calendar's entry for a date and reload its
  /// day view, since the delete answers with nothing. Returns true
  /// when the server acknowledged the delete.
  Future<bool> deleteEntry(String date) {
    final calendarId = this.calendarId;

    if (calendarId == null) return Future.value(false);

    return _runEdit(() async {
      await _calendarApi.deleteEntry(calendarId, date);
      _day = await _calendarApi.getDay(calendarId, date: date);
    });
  }

  /// Assign [mediaId] to [date], merging it into the calendar's
  /// current ledger — the endpoint replaces the whole set — and
  /// adopt the acknowledged ledger. Returns true when the server
  /// acknowledged the edit.
  Future<bool> assign(String date, String mediaId) {
    final calendarId = this.calendarId;

    if (calendarId == null) return Future.value(false);

    return _runEdit(() async {
      _assignments = await _calendarApi.putAssignments(calendarId, {
        for (final assignment in _assignments)
          assignment.date: assignment.mediaId,
        date: mediaId,
      });
    });
  }

  /// Fetch the addressed calendar's random proposal and hold it as
  /// preview state — the ledger is untouched until the proposal is
  /// applied or discarded. Returns true when the proposal loaded.
  Future<bool> proposeAssignments() async {
    final calendarId = this.calendarId;

    if (calendarId == null) return Future.value(false);

    return _runEdit(() async {
      _proposal = await _calendarApi.proposeRandomAssignments(calendarId);
    });
  }

  /// Merge the proposal onto the recorded ledger — it wins on the
  /// dates it covers, recorded assignments on uncovered dates are
  /// carried through — save the merged ledger through the
  /// assignments PUT, and adopt the acknowledged ledger. Does
  /// nothing without a proposal; a failed save keeps both the
  /// ledger and the proposal for a retry or a discard. Returns true
  /// when the server acknowledged the save.
  Future<bool> applyProposal() async {
    final calendarId = this.calendarId;
    final proposal = _proposal;

    if (calendarId == null || proposal == null) {
      return Future.value(false);
    }

    return _runEdit(() async {
      final merged = <String, String>{
        for (final assignment in _assignments)
          assignment.date: assignment.mediaId,
        for (final assignment in proposal) assignment.date: assignment.mediaId,
      };
      _assignments = await _calendarApi.putAssignments(calendarId, merged);
      _proposal = null;
    });
  }

  /// Clear the proposal preview, leaving the ledger untouched.
  void discardProposal() {
    if (_proposal == null) return;

    _proposal = null;
    notifyListeners();
  }

  /// Pick the workbench render's panel. Changing the pick resets
  /// the shown status and stops any poll, since a status for
  /// another target says nothing about this one.
  void selectVideoPanel(String? panel) {
    if (panel == _videoPanel) return;

    _videoPanel = panel;
    _resetVideoState();
  }

  /// Pick the workbench render's date (YYYY-MM-DD), with the same
  /// reset semantics as [selectVideoPanel].
  void selectVideoDate(String? date) {
    if (date == _videoDate) return;

    _videoDate = date;
    _resetVideoState();
  }

  /// Trigger the seasonal video render for the picked panel and
  /// date and poll the status endpoint until the clip resolves. The
  /// trigger and a failing status poll stop the polling and record
  /// their error; the render itself runs server-side either way.
  Future<void> renderVideo() async {
    final calendarId = this.calendarId;

    if (calendarId == null) return;

    _cancelVideoPoll();

    try {
      await _calendarApi.renderVideo(
        calendarId,
        panel: _videoPanel,
        date: _videoDate,
      );
      _videoError = null;
    } catch (error) {
      _videoError = error;
      notifyListeners();
      return;
    }

    await _pollVideoStatus();
  }

  /// Cast the picked panel and date's finished clip to the paired
  /// Chromecast device. Only a ready clip casts: the server refuses
  /// an encoding, failed, or missing clip, and the refusal surfaces
  /// as the video error for the screen to explain inline. The
  /// connect-and-load holds the request, so [isCasting] shows the
  /// pending state from the tap until the server answers. Returns
  /// true when the cast was acknowledged.
  Future<bool> castVideo() async {
    final calendarId = this.calendarId;

    if (calendarId == null) return Future.value(false);

    _isCasting = true;
    notifyListeners();

    var acknowledged = true;

    try {
      await _calendarApi.castVideo(
        calendarId,
        panel: _videoPanel,
        date: _videoDate,
      );
      _videoError = null;
    } catch (error) {
      _videoError = error;
      acknowledged = false;
    }

    _isCasting = false;
    notifyListeners();
    return acknowledged;
  }

  /// Stop polling because the app is not in the foreground. The
  /// render keeps running server-side; [resumeVideoPolling] picks it
  /// back up from the status endpoint.
  void pauseVideoPolling() {
    if (_videoPollTimer == null) return;

    _cancelVideoPoll();

    notifyListeners();
  }

  /// Resume polling from the status endpoint when the app returns to
  /// the foreground. Does nothing unless the last known status says
  /// the clip is still rendering.
  Future<void> resumeVideoPolling() async {
    final status = _videoStatus;

    if (status == null ||
        _isSettledVideoState(status.state) ||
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
    final calendarId = this.calendarId;

    if (calendarId == null) return;

    CalendarVideoStatus status;

    try {
      status = await _calendarApi.getVideoStatus(
        calendarId,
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
      case _videoStateFailed:
      case _videoStateUnavailable:
        // Settled states show as they are; a failure shows inline
        // with retry rather than reading as an in-flight render.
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

    final calendarId = this.calendarId;

    if (calendarId == null) return;

    try {
      final status = await _calendarApi.getVideoStatus(
        calendarId,
        panel: _videoPanel,
        date: _videoDate,
      );

      if (generation != _videoPollGeneration) return;

      _videoStatus = status;
      _videoError = null;

      if (_isSettledVideoState(status.state)) {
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

  /// Clears the shown render state — status and error — and stops
  /// polling, for when the workbench target changes.
  void _resetVideoState() {
    _cancelVideoPoll();
    _videoStatus = null;
    _videoError = null;
    notifyListeners();
  }

  /// True once the status endpoint's answer settles: a finished
  /// clip or a terminal failure stops the poll; anything still
  /// rendering (missing, encoding) keeps it alive.
  static bool _isSettledVideoState(String state) {
    return state == _videoStateReady ||
        state == _videoStateFailed ||
        state == _videoStateUnavailable;
  }

  @override
  void dispose() {
    _cancelVideoPoll();
    super.dispose();
  }

  static const _videoStateEncoding = 'encoding';
  static const _videoStateReady = 'ready';
  static const _videoStateFailed = 'failed';
  static const _videoStateUnavailable = 'unavailable';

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
