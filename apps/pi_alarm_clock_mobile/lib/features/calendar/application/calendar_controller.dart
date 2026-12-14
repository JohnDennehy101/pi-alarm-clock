import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_day_status.dart';

/// Holds the calendar's latest acknowledged state: the config, the
/// selected date's day view, and the advent assignment ledger. Every
/// mutation lands here and settles on the server's acknowledged
/// response; a failed mutation keeps the last acknowledged state
/// and records its error for the screen to show inline.
class CalendarController extends ChangeNotifier {
  CalendarController(this._calendarApi);

  final CalendarApi _calendarApi;

  CalendarConfigSettings? _config;
  CalendarDayStatus? _day;
  Map<String, String> _assignments = const {};
  bool _isLoading = false;
  String? _error;

  /// The last error from a calendar edit, shown inline on the
  /// calendar screen.
  String? _actionError;

  CalendarConfigSettings? get config => _config;

  CalendarDayStatus? get day => _day;

  /// The advent season's date-to-image ledger.
  Map<String, String> get assignments => _assignments;

  bool get isLoading => _isLoading;

  String? get error => _error;

  /// The last error from a calendar edit, if any.
  String? get actionError => _actionError;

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
      _error = error.toString();
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Point the advent content at a new image directory and settle
  /// on the acknowledged config.
  Future<void> updateImages(String adventImages) {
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
      _actionError = error.toString();
    }

    notifyListeners();
  }

  /// Pin or re-pin the entry for a date and settle on the day the
  /// server acknowledged.
  Future<void> setEntry(String date, String image, String message) {
    return _runEdit(() async {
      _day = await _calendarApi.putEntry(date, image, message);
    });
  }

  /// Unpin the entry for a date and reload its day view, since the
  /// delete answers with nothing.
  Future<void> deleteEntry(String date) {
    return _runEdit(() async {
      await _calendarApi.deleteEntry(date);
      _day = await _calendarApi.getDay(date: date);
    });
  }

  /// Swap the image assigned to a date and reload the assignment
  /// ledger so it reflects the server's acknowledged state.
  Future<void> reassignAdventImage(String date, String image) {
    return _runEdit(() async {
      await _calendarApi.putAdventAssignment(date, image);
      _assignments = await _calendarApi.listAdventAssignments();
    });
  }

  Future<void> _runEdit(Future<void> Function() edit) async {
    try {
      await edit();
      _actionError = null;
    } catch (error) {
      _actionError = error.toString();
    }

    notifyListeners();
  }
}
