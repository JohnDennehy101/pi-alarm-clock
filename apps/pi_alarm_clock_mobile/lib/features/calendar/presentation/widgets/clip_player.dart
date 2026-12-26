import 'package:flutter/material.dart';
import 'package:video_player/video_player.dart';

import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';

/// The in-app player for a finished render clip: loads the clip's
/// URL into an embedded [VideoPlayer] with a play/pause toggle, or
/// reports the clip as unloadable inline instead of crashing. The
/// clip is served by the LAN media server over plain HTTP, which the
/// app's network security config permits app-wide.
class ClipPlayer extends StatefulWidget {
  const ClipPlayer({super.key, required this.clipUrl});

  /// The fetchable URL of the finished clip, as the video status
  /// endpoint reported it.
  final String clipUrl;

  @override
  State<ClipPlayer> createState() => _ClipPlayerState();
}

class _ClipPlayerState extends State<ClipPlayer> {
  VideoPlayerController? _controller;
  bool _loading = true;
  Object? _loadError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final VideoPlayerController controller;
    try {
      controller = VideoPlayerController.networkUrl(Uri.parse(widget.clipUrl));
    } catch (error) {
      _reportLoadError(error);
      return;
    }
    try {
      await controller.initialize();
    } catch (error) {
      _reportLoadError(error);
      // The platform reports a failed load through its event stream,
      // which leaves a player on the platform that dispose() must
      // release; the error description is set exactly in that case.
      // A controller whose creation itself failed holds no player,
      // and disposing it would stall on the never-completed creation
      // future.
      if (controller.value.errorDescription != null) {
        await controller.dispose();
      }
      return;
    }
    if (!mounted) {
      await controller.dispose();
      return;
    }
    setState(() {
      _controller = controller..addListener(_onControllerUpdate);
      _loading = false;
    });
  }

  void _reportLoadError(Object error) {
    if (mounted) {
      setState(() {
        _loadError = error;
        _loading = false;
      });
    }
  }

  void _onControllerUpdate() {
    if (mounted) {
      setState(() {});
    }
  }

  @override
  void dispose() {
    final controller = _controller;
    if (controller != null) {
      controller
        ..removeListener(_onControllerUpdate)
        ..dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = _controller;

    if (_loadError != null) {
      return InlineError(message: 'The clip could not be loaded.');
    }

    if (_loading || controller == null) {
      return const Row(
        children: [
          SizedBox(
            width: 16,
            height: 16,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
          SizedBox(width: 12),
          Text('Loading the clip'),
        ],
      );
    }

    return Column(
      children: [
        // The platform reports the clip's size once initialized;
        // aspectRatio falls back to a safe positive value until then.
        AspectRatio(
          aspectRatio: controller.value.aspectRatio,
          child: VideoPlayer(controller),
        ),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            IconButton(
              tooltip: controller.value.isPlaying ? 'Pause' : 'Play',
              icon: Icon(
                controller.value.isPlaying
                    ? Icons.pause_circle_filled
                    : Icons.play_circle_fill,
              ),
              onPressed: () {
                if (controller.value.isPlaying) {
                  controller.pause();
                } else {
                  controller.play();
                }
              },
            ),
          ],
        ),
      ],
    );
  }
}
