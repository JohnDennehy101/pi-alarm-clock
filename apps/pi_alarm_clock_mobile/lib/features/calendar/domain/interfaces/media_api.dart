import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';

/// Typed calls for the server's media library endpoints: listing the
/// held items with their link state, uploading an image from the
/// device as a multipart request, and deleting an item (refused with
/// the server's explanation while a calendar references it).
abstract interface class MediaApi {
  /// Every item the server holds, each with its preview URL and the
  /// calendars referencing it; empty when the library is empty.
  Future<List<MediaItem>> listMedia();

  /// Upload one image as the "file" part of a multipart request;
  /// answers with the acknowledged item. A refusal (an unsupported
  /// or over-cap file) throws carrying the server's explanation.
  Future<MediaItem> uploadMedia({
    required String filename,
    required List<int> bytes,
  });

  /// Delete an unreferenced item; the server refuses a referenced
  /// delete with 409 naming the referencing calendars.
  Future<void> deleteMedia(String id);
}
