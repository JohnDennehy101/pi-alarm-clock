import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:plugin_platform_interface/plugin_platform_interface.dart';
import 'package:video_player/video_player.dart';
import 'package:video_player_platform_interface/video_player_platform_interface.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/clip_player.dart';

/// Fake [VideoPlayerPlatform] with a fail-on-demand creation slot or a
/// post-creation load-error slot, a per-player event stream that
/// reports the clip as initialized, and call records for play, pause,
/// and dispose, so widget tests can assert the player renders the
/// addressed clip URL and settles on the error branch when the
/// platform refuses to create the player or fails the load.
/// Methods the widget never reaches throw through [noSuchMethod].
class _FakeVideoPlayerPlatform
    with MockPlatformInterfaceMixin
    implements VideoPlayerPlatform {
  /// When set, [createWithOptions] throws it instead of creating a
  /// player, standing in for a clip the platform cannot load.
  Object? createError;

  /// When set, the created player reports this error through its event
  /// stream instead of initializing: the shape a real platform uses
  /// for a clip that fails to load. The controller casts stream errors
  /// to [PlatformException], so this must be one.
  Object? loadError;

  /// The data source URI of the last clip that was created.
  Uri? lastCreatedUri;

  int createCalls = 0;
  int playCalls = 0;
  int pauseCalls = 0;

  final List<int> disposedPlayerIds = [];

  final Map<int, StreamController<VideoEvent>> _events = {};
  int _nextPlayerId = 1;

  @override
  Future<void> init() async {}

  @override
  Future<int?> createWithOptions(VideoCreationOptions options) async {
    createCalls++;
    if (createError != null) {
      throw createError!;
    }
    final uri = options.dataSource.uri;
    lastCreatedUri = uri == null ? null : Uri.parse(uri);
    final playerId = _nextPlayerId++;
    final events = StreamController<VideoEvent>();
    _events[playerId] = events;
    // The controller subscribes after creation; the single-subscription
    // controller buffers the event until then.
    if (loadError != null) {
      events.addError(loadError!);
    } else {
      events.add(
        VideoEvent(
          eventType: VideoEventType.initialized,
          duration: const Duration(seconds: 10),
        ),
      );
    }
    return playerId;
  }

  @override
  Stream<VideoEvent> videoEventsFor(int playerId) => _events[playerId]!.stream;

  @override
  Future<void> setPreventsDisplaySleepDuringVideoPlayback(
    int playerId,
    bool prevented,
  ) async {}

  @override
  Future<void> setLooping(int playerId, bool looping) async {}

  @override
  Future<void> setVolume(int playerId, double volume) async {}

  @override
  Future<void> setPlaybackSpeed(int playerId, double speed) async {}

  @override
  Future<void> play(int playerId) async {
    playCalls++;
  }

  @override
  Future<void> pause(int playerId) async {
    pauseCalls++;
  }

  @override
  Widget buildViewWithOptions(VideoViewOptions options) {
    return ColoredBox(
      key: const ValueKey<String>('video-surface'),
      color: Colors.black,
    );
  }

  @override
  Future<void> dispose(int playerId) async {
    disposedPlayerIds.add(playerId);
    await _events[playerId]?.close();
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} was not stubbed.');
}

const _clipUrl = 'http://pi.local:8080/clips/advent-reveal-2026-12-01.mp4';

/// Pumps [player] the way the workbench section hosts it — centered
/// and width-constrained — with a fresh fake platform instance, and
/// returns the fake for call assertions.
Future<_FakeVideoPlayerPlatform> _pumpPlayer(
  WidgetTester tester,
  Widget player,
) async {
  final fake = _FakeVideoPlayerPlatform();
  VideoPlayerPlatform.instance = fake;
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Center(child: SizedBox(width: 300, child: player)),
      ),
    ),
  );
  return fake;
}

void main() {
  testWidgets('renders the addressed clip once it loads', (tester) async {
    final fake = await _pumpPlayer(tester, ClipPlayer(clipUrl: _clipUrl));

    // The first frame lands before the platform reports initialized.
    expect(find.text('Loading the clip'), findsOneWidget);

    await tester.pumpAndSettle();

    expect(fake.createCalls, 1);
    expect(fake.lastCreatedUri, Uri.parse(_clipUrl));
    expect(find.text('Loading the clip'), findsNothing);
    expect(find.byKey(const ValueKey<String>('video-surface')), findsOneWidget);
    expect(find.byType(VideoPlayer), findsOneWidget);
  });

  testWidgets('the play/pause toggle drives the player', (tester) async {
    final fake = await _pumpPlayer(tester, ClipPlayer(clipUrl: _clipUrl));
    await tester.pumpAndSettle();

    // The controller pauses once while initializing.
    expect(fake.pauseCalls, 1);

    await tester.tap(find.byTooltip('Play'));
    await tester.pump();
    expect(fake.playCalls, 1);
    expect(find.byTooltip('Pause'), findsOneWidget);

    // Pausing cancels the position ticker, so the test ends with no
    // pending timer.
    await tester.tap(find.byTooltip('Pause'));
    await tester.pump();
    expect(fake.pauseCalls, 2);
    expect(find.byTooltip('Play'), findsOneWidget);
  });

  testWidgets('reports an unloadable clip without crashing', (tester) async {
    final fake = _FakeVideoPlayerPlatform();
    fake.createError = Exception('the platform cannot open this clip');
    VideoPlayerPlatform.instance = fake;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Center(
            child: SizedBox(width: 300, child: ClipPlayer(clipUrl: _clipUrl)),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('The clip could not be loaded.'), findsOneWidget);
    expect(find.byType(VideoPlayer), findsNothing);
    expect(find.byKey(const ValueKey<String>('video-surface')), findsNothing);
    // Creation failed before a player existed, so there is nothing to
    // dispose — and disposing the controller would stall on the
    // never-completed creation future.
    expect(fake.disposedPlayerIds, isEmpty);
  });

  testWidgets(
    'releases the platform player when the load fails after creation',
    (tester) async {
      final fake = _FakeVideoPlayerPlatform();
      fake.loadError = PlatformException(
        code: 'load-failed',
        message: 'the platform cannot open this clip',
      );
      VideoPlayerPlatform.instance = fake;
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: Center(
              child: SizedBox(width: 300, child: ClipPlayer(clipUrl: _clipUrl)),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('The clip could not be loaded.'), findsOneWidget);
      expect(find.byType(VideoPlayer), findsNothing);

      // The dispose chain stalls in the fake-async zone; runAsync hands
      // the pending microtasks to the real zone so the platform dispose
      // actually lands.
      await tester.runAsync(() => Future<void>.delayed(Duration.zero));

      expect(fake.disposedPlayerIds, [1]);
    },
  );

  testWidgets('disposes the player when the widget leaves the tree', (
    tester,
  ) async {
    final fake = await _pumpPlayer(tester, ClipPlayer(clipUrl: _clipUrl));
    await tester.pumpAndSettle();

    await tester.pumpWidget(
      const MaterialApp(home: Scaffold(body: SizedBox())),
    );
    // The controller's dispose chain stalls in the fake-async zone;
    // runAsync hands the pending microtasks to the real zone so the
    // platform dispose actually lands.
    await tester.runAsync(() => Future<void>.delayed(Duration.zero));

    expect(fake.disposedPlayerIds, [1]);
  });
}
