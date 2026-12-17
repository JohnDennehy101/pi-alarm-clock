import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_draft.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_info.dart';

/// Holds the calendar list's latest acknowledged state. Every
/// mutation lands here and settles on the server's acknowledged
/// response: activation adopts the list the activate call answers
/// with, create and update adopt the acknowledged calendar in place,
/// and an acknowledged delete removes the calendar from the list. A
/// failed mutation keeps the last acknowledged list and records its
/// error for the screen to show inline — a refused delete carries
/// the server's explanation (the active calendar cannot be deleted).
class CalendarController extends ChangeNotifier {
  CalendarController(this._calendarApi);

  final CalendarApi _calendarApi;

  List<CalendarInfo> _calendars = const [];
  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from a calendar edit, stored as the caught
  /// object so the screen can map it to a friendly sentence.
  Object? _actionError;

  /// Every calendar the server holds, in the listing's order.
  List<CalendarInfo> get calendars => _calendars;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from a calendar edit, if any.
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

  /// Loads the calendar listing.
  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      _calendars = await _calendarApi.listCalendars();
    } catch (error) {
      _error = error;
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Reads the addressed stored calendar with its ordered pool —
  /// the builder's edit variant prefills name, range, and pool from
  /// here, since the listing carries only content counts. The read
  /// leaves the list state untouched; a failure propagates to the
  /// caller.
  Future<CalendarInfo> fetchCalendar(String id) {
    return _calendarApi.getCalendar(id);
  }

  /// Make the addressed calendar active and adopt the list the
  /// activate call acknowledges, so the active flag follows the
  /// server without a second read. Returns true when the server
  /// acknowledged the activation.
  Future<bool> activate(String id) {
    return _runEdit(() async {
      _calendars = await _calendarApi.activateCalendar(id);
    });
  }

  /// Create a calendar and adopt the acknowledged calendar at the
  /// top of the list. Returns true when the server acknowledged the
  /// create.
  Future<bool> createCalendar(CalendarDraft draft) {
    return _runEdit(() async {
      final created = await _calendarApi.createCalendar(draft);

      _calendars = [created, ..._calendars.where((c) => c.id != created.id)];
    });
  }

  /// Update the addressed calendar and adopt the acknowledged
  /// calendar in its place. Returns true when the server
  /// acknowledged the update.
  Future<bool> updateCalendar(String id, CalendarDraft draft) {
    return _runEdit(() async {
      final updated = await _calendarApi.updateCalendar(id, draft);

      _calendars = [
        for (final calendar in _calendars)
          if (calendar.id == updated.id) updated else calendar,
      ];
    });
  }

  /// Delete an inactive calendar and drop it from the list, since
  /// the delete answers with nothing. Returns true when the server
  /// acknowledged the delete; a refusal (the 409 for the active
  /// calendar) keeps the list and records the explanation.
  Future<bool> deleteCalendar(String id) {
    return _runEdit(() async {
      await _calendarApi.deleteCalendar(id);

      _calendars = _calendars.where((calendar) => calendar.id != id).toList();
    });
  }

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
