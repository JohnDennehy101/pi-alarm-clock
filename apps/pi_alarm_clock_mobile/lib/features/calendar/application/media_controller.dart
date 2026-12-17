import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/media_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';

/// Holds the media library's latest acknowledged state: the listing
/// of items with their link state. Every mutation lands here and
/// settles on the server's acknowledged response; a failed mutation
/// keeps the last acknowledged listing and records its error for the
/// screen to show inline — an upload refusal names its reason, and a
/// referenced delete carries the server's 409 explanation.
class MediaController extends ChangeNotifier {
  MediaController(this._mediaApi);

  final MediaApi _mediaApi;

  List<MediaItem> _items = const [];
  bool _isLoading = false;

  /// The last load error, stored as the caught object so the screen
  /// can map it to a friendly sentence.
  Object? _error;

  /// The last error from an upload or delete, stored as the caught
  /// object so the screen can map it to a friendly sentence.
  Object? _actionError;

  /// Every item the server holds, in the listing's order.
  List<MediaItem> get items => _items;

  bool get isLoading => _isLoading;

  /// The last load error, if any.
  Object? get error => _error;

  /// The last error from an upload or delete, if any.
  Object? get actionError => _actionError;

  /// Clears the last load error, dismissing its inline error line.
  void dismissError() {
    if (_error == null) return;

    _error = null;
    notifyListeners();
  }

  /// Clears the last upload or delete error, dismissing its inline
  /// error line.
  void dismissActionError() {
    if (_actionError == null) return;

    _actionError = null;
    notifyListeners();
  }

  /// Loads the library listing.
  Future<void> load() async {
    if (_isLoading) return;

    _isLoading = true;
    _error = null;

    notifyListeners();

    try {
      _items = await _mediaApi.listMedia();
    } catch (error) {
      _error = error;
    }

    _isLoading = false;

    notifyListeners();
  }

  /// Upload one image from the device and adopt the acknowledged
  /// item at the top of the grid. Returns true when the server
  /// acknowledged the upload; a refusal keeps the grid and records
  /// its explanation.
  Future<bool> upload({
    required String filename,
    required List<int> bytes,
  }) async {
    var acknowledged = true;

    try {
      final item = await _mediaApi.uploadMedia(
        filename: filename,
        bytes: bytes,
      );

      _items = [item, ..._items.where((existing) => existing.id != item.id)];
      _actionError = null;
    } catch (error) {
      _actionError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }

  /// Delete an unreferenced item and reload the listing, since the
  /// delete answers with nothing and the reload keeps the grid on
  /// the server's acknowledged state. Returns true when the server
  /// acknowledged the delete; a refusal (the 409 naming the
  /// referencing calendars) keeps the item and records the
  /// explanation.
  Future<bool> delete(String id) async {
    var acknowledged = true;

    try {
      await _mediaApi.deleteMedia(id);
      _items = await _mediaApi.listMedia();
      _actionError = null;
    } catch (error) {
      _actionError = error;
      acknowledged = false;
    }

    notifyListeners();
    return acknowledged;
  }
}
