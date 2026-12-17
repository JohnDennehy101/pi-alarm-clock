import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/infra/media_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class _UploadRecord {
  const _UploadRecord(
    this.endpoint,
    this.fileField,
    this.filename,
    this.contentType,
    this.bytes,
  );

  final String endpoint;
  final String fileField;
  final String filename;
  final String contentType;
  final List<int> bytes;

  @override
  bool operator ==(Object other) {
    return other is _UploadRecord &&
        other.endpoint == endpoint &&
        other.fileField == fileField &&
        other.filename == filename &&
        other.contentType == contentType &&
        _bytesEqual(other.bytes, bytes);
  }

  @override
  int get hashCode {
    return Object.hash(
      endpoint,
      fileField,
      filename,
      contentType,
      Object.hashAll(bytes),
    );
  }

  static bool _bytesEqual(List<int> left, List<int> right) {
    if (left.length != right.length) return false;
    for (var i = 0; i < left.length; i++) {
      if (left[i] != right[i]) return false;
    }
    return true;
  }
}

/// Records every call the media service makes and answers with a
/// canned response, so tests can assert each call's method, path, and
/// multipart payload.
class _RecordingApiClient extends ApiClient {
  _RecordingApiClient({Object? body, int statusCode = 200})
    : response = http.Response(
        body is String ? body : jsonEncode(body ?? {}),
        statusCode,
      );

  final http.Response response;
  final gets = <String>[];
  final deletes = <String>[];
  final uploads = <_UploadRecord>[];

  @override
  Future<http.Response> get(String endpoint, {Duration? timeout}) async {
    gets.add(endpoint);
    return response;
  }

  @override
  Future<http.Response> delete(String endpoint, {Duration? timeout}) async {
    deletes.add(endpoint);
    return response;
  }

  @override
  Future<http.Response> postMultipartFile(
    String endpoint, {
    required String fileField,
    required String filename,
    required String contentType,
    required List<int> bytes,
    Duration? timeout,
  }) async {
    uploads.add(
      _UploadRecord(endpoint, fileField, filename, contentType, bytes),
    );
    return response;
  }
}

const _itemJson = {
  'id': 'media-1',
  'name': 'door24.png',
  'byteSize': 2048,
  'createdAt': '2026-01-02T03:04:05Z',
  'url': 'http://10.0.0.2:9000/media/media-1.jpg',
  'previewUrl': 'http://10.0.0.2:9000/media/thumbs/media-1.jpg',
  'referencedBy': ['Advent'],
};

void main() {
  group('MediaApiService listing', () {
    test('listMedia calls GET /api/v1/media and parses items with their '
        'preview URL and referencing calendars', () async {
      final api = _RecordingApiClient(
        body: {
          'items': [
            _itemJson,
            {
              ..._itemJson,
              'id': 'media-2',
              'name': 'snow.jpg',
              'referencedBy': <String>[],
            },
          ],
        },
      );
      final service = MediaApiService(api);

      final items = await service.listMedia();

      expect(api.gets, ['/api/v1/media']);
      expect(items, hasLength(2));
      expect(items.first.id, 'media-1');
      expect(items.first.name, 'door24.png');
      expect(items.first.byteSize, 2048);
      expect(items.first.createdAt, DateTime.utc(2026, 1, 2, 3, 4, 5));
      expect(items.first.url, 'http://10.0.0.2:9000/media/media-1.jpg');
      expect(
        items.first.previewUrl,
        'http://10.0.0.2:9000/media/thumbs/media-1.jpg',
      );
      expect(items.first.referencedBy, ['Advent']);
      expect(items.last.referencedBy, isEmpty);
    });

    test('listMedia parses an empty library as an empty list', () async {
      final api = _RecordingApiClient(body: {'items': <Object>[]});
      final service = MediaApiService(api);

      expect(await service.listMedia(), isEmpty);
    });

    test(
      'listMedia throws a FormatException when items is not a list',
      () async {
        final api = _RecordingApiClient(body: {'items': 'nope'});
        final service = MediaApiService(api);

        expect(service.listMedia(), throwsA(isA<FormatException>()));
      },
    );
  });

  group('MediaApiService upload', () {
    test('uploadMedia posts the multipart file part and adopts the '
        'acknowledged item', () async {
      final api = _RecordingApiClient(body: _itemJson, statusCode: 201);
      final service = MediaApiService(api);

      final item = await service.uploadMedia(
        filename: 'door24.png',
        bytes: [1, 2, 3, 4],
      );

      expect(api.uploads, [
        const _UploadRecord(
          '/api/v1/media',
          'file',
          'door24.png',
          'image/png',
          [1, 2, 3, 4],
        ),
      ]);
      expect(item.id, 'media-1');
      expect(item.name, 'door24.png');
      expect(item.referencedBy, ['Advent']);
    });

    test('uploadMedia carries an octet-stream type for an unknown '
        'extension', () async {
      final api = _RecordingApiClient(body: _itemJson, statusCode: 201);
      final service = MediaApiService(api);

      await service.uploadMedia(filename: 'photo.webp', bytes: const [9]);

      expect(api.uploads.single.contentType, 'application/octet-stream');
    });

    test(
      'a refused upload throws carrying the server\'s explanation',
      () async {
        final api = _RecordingApiClient(
          body: '{"error":"unsupported image: only JPEG and PNG images are stored"}',
          statusCode: 400,
        );
        final service = MediaApiService(api);

        expect(
          service.uploadMedia(filename: 'door.gif', bytes: const [1]),
          throwsA(
            isA<ServerErrorException>().having(
              (error) => error.serverError,
              'serverError',
              'unsupported image: only JPEG and PNG images are stored',
            ),
          ),
        );
      },
    );
  });

  group('MediaApiService delete', () {
    test('deleteMedia calls DELETE /api/v1/media/{id} and parses nothing '
        'on 204', () async {
      final api = _RecordingApiClient(body: '', statusCode: 204);
      final service = MediaApiService(api);

      await service.deleteMedia('media-1');

      expect(api.deletes, ['/api/v1/media/media-1']);
    });

    test('a referenced delete surfaces the 409 explanation naming the '
        'calendars', () async {
      final api = _RecordingApiClient(
        body: '{"error":"delete refused: media item is referenced by Advent"}',
        statusCode: 409,
      );
      final service = MediaApiService(api);

      expect(
        service.deleteMedia('media-1'),
        throwsA(
          isA<ServerErrorException>().having(
            (error) => error.serverError,
            'serverError',
            'delete refused: media item is referenced by Advent',
          ),
        ),
      );
      expect(api.deletes, ['/api/v1/media/media-1']);
    });
  });
}
