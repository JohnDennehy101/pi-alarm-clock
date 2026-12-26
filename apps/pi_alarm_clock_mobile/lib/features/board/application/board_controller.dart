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

  /// The last error from a timeline or preset edit — a test cast or
  /// a preset change — shown inline on the board screen.
  Object? _actionError;

  BoardTimelineResponse? get timeline => _timeline;

  /// Each offered view's preview URL for a live render of its board
  /// panel, empty until a timeline lands or when the server has no
  /// media base URL. Keyed by view name, so composed segments look
  /// their preview up the same way.
  Map<String, String> get viewPreviews => _timeline?.viewPreviews ?? const {};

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

  /// Cast a named preset to the idle board: sets the timeline order
  /// to the preset, so the paired Chromecast starts cycling it.
  /// Fires only from the preview's explicit test-cast action.
  /// Returns true when the server acknowledged the order.
  Future<bool> castPreset(String presetName) {
    return _runTimelineEdit(() => _boardApi.setTimelinePresetOrder(presetName));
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

  /// Delete a preset. Returns true when the server acknowledged the
  /// delete.
  Future<bool> deletePreset(String name) {
    return _runPresetChange(() => _boardApi.deletePreset(name));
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
