import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/media_item.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/confirm_destructive.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/success_snack.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// One image picked from the device, ready to upload: the filename
/// the upload part carries and the image bytes.
typedef PickedImage = ({String filename, List<int> bytes});

/// Picks one image from the device's gallery; null when the user
/// cancels.
Future<PickedImage?> pickDeviceImage() async {
  final picked = await ImagePicker().pickImage(source: ImageSource.gallery);

  if (picked == null) return null;

  return (filename: picked.name, bytes: await picked.readAsBytes());
}

/// The media library screen: a grid of the server's items with
/// their thumbnails, each item's link state (the calendars
/// referencing it, or unreferenced), an upload action that picks an
/// image from the device, and a delete action for unreferenced items
/// — a referenced item offers no delete, and the server's 409 on a
/// refused delete is explained inline. The state comes from the
/// [MediaController]; the screen only renders what the server
/// acknowledged.
class MediaLibraryScreen extends StatefulWidget {
  const MediaLibraryScreen({super.key, this.pickImage});

  /// Overrides the device gallery pick so tests can upload without
  /// the platform picker; null uses [pickDeviceImage].
  final Future<PickedImage?> Function()? pickImage;

  @override
  State<MediaLibraryScreen> createState() => _MediaLibraryScreenState();
}

class _MediaLibraryScreenState extends State<MediaLibraryScreen> {
  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<MediaController>().load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<MediaController>();
    final items = controller.items;

    return Scaffold(
      body: Column(
        children: [
          // The screen is pushed, so it carries the way back rather
          // than relying on a tab or system back.
          PageHeader(
            title: 'Media library',
            subtitle: 'The images calendars draw from',
            leading: IconButton(
              tooltip: 'Back',
              icon: const Icon(Icons.arrow_back),
              onPressed: () => context.pop(),
            ),
            actions: [
              IconButton(
                tooltip: 'Upload image',
                icon: const Icon(Icons.add_a_photo_outlined),
                onPressed: _uploadImage,
              ),
            ],
          ),
          if (controller.error != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
              child: InlineError(
                message: userMessage(controller.error!),
                onRetry: controller.load,
                onDismiss: controller.dismissError,
              ),
            ),
          if (controller.actionError != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
              child: InlineError(
                message: userMessage(controller.actionError!),
                onDismiss: controller.dismissActionError,
              ),
            ),
          Expanded(
            child: controller.isLoading
                ? const LoadingIndicator(message: 'Loading media library')
                : items.isEmpty
                ? const EmptyState(message: 'No images yet')
                : RefreshIndicator(
                    onRefresh: controller.load,
                    child: GridView.builder(
                      padding: const EdgeInsets.fromLTRB(20, 0, 20, 20),
                      physics: const AlwaysScrollableScrollPhysics(),
                      gridDelegate:
                          const SliverGridDelegateWithMaxCrossAxisExtent(
                            maxCrossAxisExtent: 320,
                            mainAxisSpacing: 12,
                            crossAxisSpacing: 12,
                            childAspectRatio: 0.85,
                          ),
                      itemCount: items.length,
                      itemBuilder: (context, index) =>
                          _MediaTile(item: items[index]),
                    ),
                  ),
          ),
        ],
      ),
    );
  }

  /// Picks an image from the device and uploads it; the acknowledged
  /// item is adopted into the grid and confirmed by a transient
  /// message. A refusal keeps the grid and explains inline.
  Future<void> _uploadImage() async {
    final controller = context.read<MediaController>();

    final picked = await (widget.pickImage ?? pickDeviceImage)();
    if (picked == null) return;

    final uploaded = await controller.upload(
      filename: picked.filename,
      bytes: picked.bytes,
    );

    if (uploaded != null && mounted) {
      showSuccessSnack(context, 'Image uploaded');
    }
  }
}

/// One library tile: the thumbnail served from the media server,
/// the item's name, its link state, a tap on the thumbnail that
/// expands the item's original in the shared full-size preview, and
/// — only for an unreferenced item — a delete action confirmed
/// through the shared confirmation.
class _MediaTile extends StatelessWidget {
  const _MediaTile({required this.item});

  final MediaItem item;

  @override
  Widget build(BuildContext context) {
    final controller = context.read<MediaController>();
    final theme = Theme.of(context);
    final referenced = item.referencedBy;

    return Card(
      clipBehavior: Clip.antiAlias,
      margin: EdgeInsets.zero,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Expanded(
            child: GestureDetector(
              onTap: () =>
                  showExpandablePreview(context, originalUrl: item.url),
              child: ColoredBox(
                color: theme.colorScheme.surfaceContainerHighest,
                child: Image.network(
                  item.previewUrl,
                  fit: BoxFit.cover,
                  // A thumbnail the media server cannot serve leaves
                  // the tile's placeholder instead of blank space.
                  errorBuilder: (context, error, stackTrace) =>
                      const Center(child: Icon(Icons.image_outlined)),
                ),
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 8, 4, 8),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        item.name,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: theme.textTheme.titleSmall,
                      ),
                      Text(
                        referenced.isEmpty
                            ? 'Unused'
                            : 'Used by ${referenced.join(', ')}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
                // A referenced item offers no delete: the server
                // refuses it with 409, so the guard lives in the UI.
                if (referenced.isEmpty)
                  IconButton(
                    tooltip: 'Delete image',
                    icon: const Icon(Icons.delete_outline),
                    onPressed: () => _confirmDelete(context, controller),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  /// Confirms deleting [item] and dispatches only when the
  /// confirmation is given; the acknowledged delete is confirmed by
  /// a transient message.
  Future<void> _confirmDelete(
    BuildContext context,
    MediaController controller,
  ) async {
    final confirmed = await confirmDestructive(context, item.name);
    if (!confirmed) return;

    final deleted = await controller.delete(item.id);

    if (deleted && context.mounted) {
      showSuccessSnack(context, 'Image deleted');
    }
  }
}
