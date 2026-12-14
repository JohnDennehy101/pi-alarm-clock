import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The seasonal video render: a trigger button until a render was
/// started, then the polled status — progress while the clip is
/// still rendering, the clip's URL once it is ready, or the failure
/// inline. The render itself runs server-side, so the screen only
/// ever reflects what the status endpoint acknowledged.
class VideoRenderSection extends StatelessWidget {
  const VideoRenderSection({
    super.key,
    required this.status,
    required this.error,
    required this.onRender,
    this.onDismissError,
  });

  /// The last render status the status endpoint acknowledged; null
  /// until a render was triggered or an in-flight one was found.
  final CalendarVideoStatus? status;

  /// The last error from triggering or polling the render, stored
  /// as the caught object so the screen can map it to a friendly
  /// sentence.
  final Object? error;

  final VoidCallback onRender;

  /// Clears the last render error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final status = this.status;

    return SectionCard(
      icon: Icons.movie_outlined,
      title: 'Video render',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (error != null)
            // Retry re-triggers the render; the render itself runs
            // server-side, so a failed trigger or poll is retryable.
            InlineError(
              message: userMessage(error!),
              onRetry: onRender,
              onDismiss: onDismissError,
            )
          else if (status == null)
            FilledButton(onPressed: onRender, child: const Text('Render video'))
          else if (status.state == 'ready')
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Clip ready for ${status.date}',
                  style: theme.textTheme.bodyMedium,
                ),
                const SizedBox(height: 4),
                Text(
                  status.url,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            )
          else
            Row(
              children: [
                const SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    status.state == 'encoding'
                        ? 'Encoding the ${status.date} clip'
                        : 'Render queued for ${status.date}',
                    style: theme.textTheme.bodyMedium,
                  ),
                ),
              ],
            ),
        ],
      ),
    );
  }
}
