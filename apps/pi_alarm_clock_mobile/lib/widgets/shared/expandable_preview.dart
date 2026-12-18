import 'package:flutter/material.dart';

/// The full-size view of an image: the stored original from the
/// media server, pannable and zoomable, on a dark backdrop with a
/// close affordance.
class ExpandablePreview extends StatelessWidget {
  const ExpandablePreview({super.key, required this.originalUrl});

  /// The fetchable URL of the image's stored original.
  final String originalUrl;

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: Colors.black,
      child: Stack(
        children: [
          Positioned.fill(
            child: InteractiveViewer(
              child: Center(
                child: Image.network(
                  originalUrl,
                  fit: BoxFit.contain,
                  // An image the media server cannot serve leaves a
                  // placeholder instead of blank space.
                  errorBuilder: (context, error, stackTrace) => const Icon(
                    Icons.image_outlined,
                    color: Colors.white54,
                    size: 64,
                  ),
                ),
              ),
            ),
          ),
          Positioned(
            top: 4,
            right: 4,
            child: IconButton(
              tooltip: 'Close preview',
              icon: const Icon(Icons.close),
              color: Colors.white,
              onPressed: () => Navigator.pop(context),
            ),
          ),
        ],
      ),
    );
  }
}

/// Shows [ExpandablePreview] for the image at [originalUrl] in a
/// full-screen dialog; the close button dismisses it and the call
/// completes once the preview is gone.
Future<void> showExpandablePreview(
  BuildContext context, {
  required String originalUrl,
}) {
  return showDialog<void>(
    context: context,
    builder: (dialogContext) => Dialog.fullscreen(
      backgroundColor: Colors.black,
      child: ExpandablePreview(originalUrl: originalUrl),
    ),
  );
}
