import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/media_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:provider/provider.dart';

MediaItem _item({
  required String id,
  required String name,
  List<String> referencedBy = const [],
}) {
  return MediaItem(
    id: id,
    name: name,
    byteSize: 2048,
    createdAt: DateTime.utc(2026, 1, 2, 3, 4, 5),
    url: 'http://10.0.0.2:9000/media/$id.jpg',
    previewUrl: 'http://10.0.0.2:9000/media/thumbs/$id.jpg',
    referencedBy: referencedBy,
  );
}

/// Fake [MediaApi] with per-endpoint errors, call counters, and the
/// last dispatched arguments, so the screen tests can assert what an
/// upload or delete dispatches and how the grid settles on the
/// acknowledged listing.
class _FakeMediaApi implements MediaApi {
  List<MediaItem> items = const [];

  /// The item a successful upload acknowledges.
  MediaItem uploadedItem = _item(id: 'media-3', name: 'uploaded.png');

  Object? listError;
  Object? uploadError;
  Object? deleteError;

  int listCalls = 0;
  int uploadCalls = 0;
  int deleteCalls = 0;

  String? lastUploadFilename;
  List<int>? lastUploadBytes;
  String? lastDeletedId;

  @override
  Future<List<MediaItem>> listMedia() async {
    listCalls++;
    if (listError != null) throw listError!;
    return items;
  }

  @override
  Future<MediaItem> uploadMedia({
    required String filename,
    required List<int> bytes,
  }) async {
    uploadCalls++;
    lastUploadFilename = filename;
    lastUploadBytes = bytes;
    if (uploadError != null) throw uploadError!;
    return uploadedItem;
  }

  @override
  Future<void> deleteMedia(String id) async {
    deleteCalls++;
    lastDeletedId = id;
    if (deleteError != null) throw deleteError!;
    items = items.where((item) => item.id != id).toList();
  }
}

/// The pick the screen's upload action runs: one image ready to
/// upload.
const _picked = (filename: 'door25.jpg', bytes: [1, 2, 3, 4]);

Future<PickedImage?> _pick() async => _picked;

/// Loads the controller the way the screen's first frame would.
Future<MediaController> _loadController(_FakeMediaApi api) async {
  final controller = MediaController(api);
  await controller.load();
  return controller;
}

/// Pumps the media library screen on a wide viewport so the grid
/// fits without scrolling.
Future<void> _pumpScreen(
  WidgetTester tester,
  MediaController controller, {
  Future<PickedImage?> Function()? pickImage,
}) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<MediaController>.value(
      value: controller,
      child: MaterialApp(home: MediaLibraryScreen(pickImage: pickImage)),
    ),
  );
  await tester.pumpAndSettle();
}

/// Scopes a finder to the tile card showing [name].
Finder _tile(String name) =>
    find.ancestor(of: find.text(name), matching: find.byType(Card)).first;

void main() {
  testWidgets('the grid renders acknowledged items with their link state', (
    tester,
  ) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png', referencedBy: ['Advent']),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    expect(find.text('Media library'), findsOneWidget);
    expect(find.text('door24.png'), findsOneWidget);
    expect(find.text('snow.jpg'), findsOneWidget);
    expect(find.text('Used by Advent'), findsOneWidget);
    expect(find.text('Unused'), findsOneWidget);
  });

  testWidgets('uploading adopts the acknowledged item into the grid', (
    tester,
  ) async {
    final api = _FakeMediaApi()
      ..items = [_item(id: 'media-1', name: 'door24.png')];
    await _pumpScreen(tester, await _loadController(api), pickImage: _pick);

    await tester.tap(find.byTooltip('Upload image'));
    await tester.pumpAndSettle();

    // The dispatch: the picked image uploads under its filename
    // and bytes.
    expect(api.uploadCalls, 1);
    expect(api.lastUploadFilename, _picked.filename);
    expect(api.lastUploadBytes, _picked.bytes);

    // The settle: the acknowledged item joins the grid and the
    // upload is confirmed by a transient message.
    expect(find.text('uploaded.png'), findsOneWidget);
    expect(find.text('door24.png'), findsOneWidget);
    expect(find.text('Image uploaded'), findsOneWidget);
  });

  testWidgets('a referenced item offers no delete', (tester) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png', referencedBy: ['Advent']),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    // Only the unreferenced item carries the delete affordance.
    expect(find.byTooltip('Delete image'), findsOneWidget);
    expect(
      find.descendant(
        of: _tile('door24.png'),
        matching: find.byTooltip('Delete image'),
      ),
      findsNothing,
    );
    expect(
      find.descendant(
        of: _tile('snow.jpg'),
        matching: find.byTooltip('Delete image'),
      ),
      findsOneWidget,
    );
  });

  testWidgets('an unused item deletes after confirmation', (tester) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png'),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    await tester.tap(
      find.descendant(
        of: _tile('door24.png'),
        matching: find.byTooltip('Delete image'),
      ),
    );
    await tester.pumpAndSettle();

    // The confirmation names the item and dispatches nothing
    // until it is given.
    expect(find.text('Delete door24.png?'), findsOneWidget);
    expect(api.deleteCalls, 0);

    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);
    expect(api.lastDeletedId, 'media-1');

    // The settle: the acknowledged listing drops the item and the
    // delete is confirmed by a transient message.
    expect(find.text('door24.png'), findsNothing);
    expect(find.text('snow.jpg'), findsOneWidget);
    expect(find.text('Image deleted'), findsOneWidget);
  });

  testWidgets('a cancelled confirmation dispatches no delete', (tester) async {
    final api = _FakeMediaApi()
      ..items = [_item(id: 'media-1', name: 'door24.png')];
    await _pumpScreen(tester, await _loadController(api));

    await tester.tap(find.byTooltip('Delete image'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(TextButton, 'Cancel'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 0);
    expect(find.text('door24.png'), findsOneWidget);
  });

  testWidgets('tapping a thumbnail expands the full-size preview', (
    tester,
  ) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png', referencedBy: ['Advent']),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    await tester.tap(
      find.descendant(of: _tile('door24.png'), matching: find.byType(Image)),
    );
    await tester.pumpAndSettle();

    // The preview covers the screen with the item's original and a
    // dismiss affordance.
    expect(find.byType(ExpandablePreview), findsOneWidget);
    expect(find.byTooltip('Close preview'), findsOneWidget);
  });

  testWidgets('dismissing the preview returns to the grid', (tester) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png', referencedBy: ['Advent']),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    await tester.tap(
      find.descendant(of: _tile('snow.jpg'), matching: find.byType(Image)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    // The preview is gone and the grid settles back on the
    // acknowledged items.
    expect(find.byType(ExpandablePreview), findsNothing);
    expect(find.text('door24.png'), findsOneWidget);
    expect(find.text('snow.jpg'), findsOneWidget);
  });

  testWidgets('a tile\'s actions still work after a preview', (tester) async {
    final api = _FakeMediaApi()
      ..items = [
        _item(id: 'media-1', name: 'door24.png'),
        _item(id: 'media-2', name: 'snow.jpg'),
      ];
    await _pumpScreen(tester, await _loadController(api));

    // Expand and dismiss the preview first: the tile's delete flow
    // must be untouched by it.
    await tester.tap(
      find.descendant(of: _tile('door24.png'), matching: find.byType(Image)),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Close preview'));
    await tester.pumpAndSettle();

    await tester.tap(
      find.descendant(
        of: _tile('door24.png'),
        matching: find.byTooltip('Delete image'),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);
    expect(api.lastDeletedId, 'media-1');
    expect(find.text('door24.png'), findsNothing);
  });

  testWidgets(
    'a rejected upload is explained inline without clearing the grid',
    (tester) async {
      final api = _FakeMediaApi()
        ..items = [_item(id: 'media-1', name: 'door24.png')]
        ..uploadError = ServerErrorException.fromResponse(
          http.Response(
            '{"error":"unsupported image: only JPEG and PNG images are stored"}',
            400,
          ),
        );
      await _pumpScreen(tester, await _loadController(api), pickImage: _pick);

      await tester.tap(find.byTooltip('Upload image'));
      await tester.pumpAndSettle();

      expect(api.uploadCalls, 1);

      // The refusal's own explanation shows inline and the grid
      // keeps the last acknowledged items.
      expect(
        find.text('unsupported image: only JPEG and PNG images are stored'),
        findsOneWidget,
      );
      expect(find.text('door24.png'), findsOneWidget);
      expect(find.text('Image uploaded'), findsNothing);
    },
  );

  testWidgets('a refused delete is explained inline and keeps the item', (
    tester,
  ) async {
    final api = _FakeMediaApi()
      ..items = [_item(id: 'media-1', name: 'door24.png')]
      ..deleteError = ServerErrorException.fromResponse(
        http.Response(
          '{"error":"delete refused: media item is referenced by Advent"}',
          409,
        ),
      );
    await _pumpScreen(tester, await _loadController(api));

    await tester.tap(find.byTooltip('Delete image'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await tester.pumpAndSettle();

    expect(api.deleteCalls, 1);

    // The 409's own explanation shows inline and the item stays.
    expect(
      find.text('delete refused: media item is referenced by Advent'),
      findsOneWidget,
    );
    expect(find.text('door24.png'), findsOneWidget);
    expect(find.text('Image deleted'), findsNothing);
  });
}
