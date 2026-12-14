import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';

/// Holds the board timeline's latest acknowledged state and the last
/// load error. The editing actions land here with the board screen.
class BoardController extends ChangeNotifier {
  BoardController(this._boardApi);

  final BoardApi _boardApi;

  BoardTimelineResponse? _timeline;
  bool _isLoading = false;
  String? _error;

  BoardTimelineResponse? get timeline => _timeline;

  bool get isLoading => _isLoading;

  String? get error => _error;

  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      _timeline = await _boardApi.getTimeline();
    } catch (error) {
      _error = error.toString();
    }

    _isLoading = false;

    notifyListeners();
  }
}
