import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

/// Holds the board timeline's latest acknowledged state, the last
/// load error, and the last edit error. Every timeline and preset
/// mutation lands here and settles on the server's acknowledged
/// response; a failed mutation keeps the last acknowledged state
/// and records its error for the screen to show inline.
class BoardController extends ChangeNotifier {
  BoardController(this._boardApi);

  final BoardApi _boardApi;

  BoardTimelineResponse? _timeline;
  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from a timeline or preset edit, shown inline on
  /// the board screen.
  Object? _actionError;

  BoardTimelineResponse? get timeline => _timeline;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from a timeline or preset edit, if any.
  Object? get actionError => _actionError;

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

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      _timeline = await _boardApi.getTimeline();
    } catch (error) {
      _error = error;
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Update one view's timing and settle on the acknowledged timeline.
  /// Returns true when the server acknowledged the edit.
  Future<bool> updateView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) {
    return _runTimelineEdit(
      () => _boardApi.updateTimelineView(
        view,
        durationSeconds: durationSeconds,
        refreshSeconds: refreshSeconds,
      ),
    );
  }

  /// Set the view order and settle on the order the server
  /// acknowledged, not the dragged one. Returns true when the server
  /// acknowledged the edit.
  Future<bool> setOrder(List<String> views) {
    return _runTimelineEdit(() => _boardApi.setTimelineOrder(views));
  }

  /// Set the timeline order to a named preset. Returns true when the
  /// server acknowledged the edit.
  Future<bool> applyPreset(String presetName) {
    return _runTimelineEdit(() => _boardApi.setTimelinePresetOrder(presetName));
  }

  /// Replace the intro lines; an empty list clears them. Returns true
  /// when the server acknowledged the edit.
  Future<bool> setIntro(List<String> intro) {
    return _runTimelineEdit(() => _boardApi.setTimelineIntro(intro));
  }

  /// Save the current view order into an existing preset. Returns true
  /// when the server acknowledged the update.
  Future<bool> updatePresetFromOrder(String name) async {
    final segments = _currentOrderSegments();
    if (segments == null) return false;

    return _runPresetChange(() => _boardApi.updatePreset(name, segments));
  }

  /// Create a preset from an ordered segment list. Returns true when
  /// the server acknowledged the create.
  Future<bool> createPreset(String name, List<BoardPresetSegment> segments) {
    return _runPresetChange(() => _boardApi.createPreset(name, segments));
  }

  /// Save an ordered segment list into an existing preset. Returns
  /// true when the server acknowledged the update.
  Future<bool> updatePreset(String name, List<BoardPresetSegment> segments) {
    return _runPresetChange(() => _boardApi.updatePreset(name, segments));
  }

  /// Save the current view order as a named preset. Returns true when
  /// the server acknowledged the save.
  Future<bool> savePreset(String name) async {
    final segments = _currentOrderSegments();
    if (segments == null) return false;

    return _runPresetChange(() => _boardApi.createPreset(name, segments));
  }

  /// Delete a preset. Returns true when the server acknowledged the
  /// delete.
  Future<bool> deletePreset(String name) {
    return _runPresetChange(() => _boardApi.deletePreset(name));
  }

  /// The acknowledged timeline's order parsed into segments, or null
  /// when no timeline has been acknowledged yet.
  List<BoardPresetSegment>? _currentOrderSegments() {
    final order = _timeline?.order;
    if (order == null) return null;

    return order.map(BoardPresetSegment.fromExpression).toList();
  }

  /// Runs a timeline mutation and adopts the acknowledged timeline
  /// it answers with. Returns true when the server acknowledged it.
  Future<bool> _runTimelineEdit(
    Future<BoardTimelineResponse> Function() edit,
  ) async {
    var acknowledged = true;

    try {
      _timeline = await edit();
      _actionError = null;
    } catch (error) {
      _actionError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }

  /// Runs a preset mutation and reloads the timeline so the preset
  /// list reflects the server's acknowledged state — create and
  /// update answer with the preset alone, and delete with nothing.
  /// Returns true when the server acknowledged the change.
  Future<bool> _runPresetChange(Future<void> Function() change) async {
    var acknowledged = true;

    try {
      await change();
      _timeline = await _boardApi.getTimeline();
      _actionError = null;
    } catch (error) {
      _actionError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }
}
