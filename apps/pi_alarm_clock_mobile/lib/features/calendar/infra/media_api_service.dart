import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/media_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class MediaApiService implements MediaApi {
  MediaApiService(this._apiClient);

  final ApiClient _apiClient;

  @override
  Future<List<MediaItem>> listMedia() async {
    final response = await _apiClient.get('/api/v1/media');

    final decoded = _parseObject(response);
    final items = decoded['items'];

    if (items is! List) {
      throw const FormatException(
        'Expected the media listing to carry an items list.',
      );
    }

    return items
        .map((item) => MediaItem.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<MediaItem> uploadMedia({
    required String filename,
    required List<int> bytes,
  }) async {
    final response = await _apiClient.postMultipartFile(
      '/api/v1/media',
      fileField: 'file',
      filename: filename,
      contentType: _contentTypeOf(filename),
      bytes: bytes,
    );

    return MediaItem.fromJson(_parseObject(response));
  }

  @override
  Future<void> deleteMedia(String id) async {
    final response = await _apiClient.delete(
      '/api/v1/media/${Uri.encodeComponent(id)}',
    );

    // A successful delete answers 204 with no body; a referenced
    // delete answers 409 with the server's explanation, which
    // _ensureOk carries on the thrown exception.
    _ensureOk(response);
  }

  /// The MIME type the upload's file part carries. The server decides
  /// support by sniffing the bytes, so the type is only a guess from
  /// the filename extension.
  String _contentTypeOf(String filename) {
    final extension = filename.split('.').last.toLowerCase();

    return switch (extension) {
      'jpg' || 'jpeg' => 'image/jpeg',
      'png' => 'image/png',
      _ => 'application/octet-stream',
    };
  }

  void _ensureOk(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }
  }

  Map<String, dynamic> _parseObject(http.Response response) {
    _ensureOk(response);

    final decoded = jsonDecode(response.body);

    if (decoded is! Map<String, dynamic>) {
      throw const FormatException(
        'Expected the API response to be a JSON object.',
      );
    }

    return decoded;
  }
}
