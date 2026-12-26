import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_video_status.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/clip_player.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/date_field.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The panels the render endpoint draws calendar clips for: the
/// human-facing label and the panel name the server accepts.
const _panelOptions = <(String, String)>[
  ('calendar.reveal', 'Reveal'),
  ('calendar.countdown', 'Countdown'),
];

/// The section width below which the panel, date, and render
/// controls stack vertically instead of sharing one row: a phone in
/// portrait (~412dp) stacks, while a tablet or desktop width keeps
/// the row.
const _stackBelowWidth = 600.0;

/// The render workbench: the panel and date pickers with the render
/// trigger, the generating indicator while the polled status is not
/// resolved, and — only on a ready status — the in-app player for
/// the finished clip and the cast action. A failed or unavailable
/// status shows inline with retry instead of reading as generating.
/// The render itself runs server-side, so the section only ever
/// reflects what the status endpoint acknowledged.
class VideoRenderSection extends StatelessWidget {
  const VideoRenderSection({
    super.key,
    required this.panel,
    required this.date,
    required this.status,
    required this.error,
    required this.onPanelChanged,
    required this.onDateChanged,
    required this.onRender,
    required this.onCast,
    this.casting = false,
    this.onDismissError,
  });

  /// The workbench's picked render panel; null leaves the server's
  /// default (reveal) in play.
  final String? panel;

  /// The workbench's picked render date (YYYY-MM-DD); null leaves
  /// the server's default in play.
  final String? date;

  /// The last render status the status endpoint acknowledged; null
  /// until a render was triggered or an in-flight one was found.
  final CalendarVideoStatus? status;

  /// The last error from triggering, polling, or casting the render,
  /// stored as the caught object so the section can map it to a
  /// friendly sentence.
  final Object? error;

  final ValueChanged<String?> onPanelChanged;

  /// Dispatches the picked render date in YYYY-MM-DD form.
  final ValueChanged<String> onDateChanged;

  final VoidCallback onRender;

  /// Sends the cast for the picked panel and date; a refusal lands
  /// as [error] and renders inline.
  final VoidCallback onCast;

  /// True while the cast connect-and-load is in flight; the cast
  /// action shows its pending state and dispatches nothing.
  final bool casting;

  /// Clears the last render error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final status = this.status;
    final state = status?.state;

    return SectionCard(
      icon: Icons.movie_outlined,
      title: 'Video render',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Below [_stackBelowWidth] the panel, date, and render
          // trigger stack vertically; at or above it they share one
          // row, the date field's floating label matching the panel
          // dropdown's height so the three align.
          LayoutBuilder(
            builder: (context, constraints) {
              final panelControl = DropdownButtonHideUnderline(
                child: InputDecorator(
                  decoration: const InputDecoration(labelText: 'Panel'),
                  child: DropdownButton<String>(
                    value: panel ?? _panelOptions.first.$1,
                    isExpanded: true,
                    items: [
                      for (final option in _panelOptions)
                        DropdownMenuItem(
                          value: option.$1,
                          child: Text(option.$2),
                        ),
                    ],
                    onChanged: onPanelChanged,
                  ),
                ),
              );
              final dateControl = DateField(
                date: date == null ? null : DateTime.parse(date!),
                onPicked: (picked) => onDateChanged(formatCalendarDate(picked)),
                labelText: 'Render date',
              );
              final renderControl = FilledButton(
                onPressed: onRender,
                child: const Text('Render video'),
              );
              if (constraints.maxWidth < _stackBelowWidth) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    panelControl,
                    const SizedBox(height: 12),
                    dateControl,
                    const SizedBox(height: 12),
                    renderControl,
                  ],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  Expanded(child: panelControl),
                  const SizedBox(width: 12),
                  Expanded(child: dateControl),
                  const SizedBox(width: 12),
                  renderControl,
                ],
              );
            },
          ),
          const SizedBox(height: 12),
          if (error != null)
            // Retry re-triggers the render; the render itself runs
            // server-side, so a failed trigger, poll, or cast is
            // retryable.
            InlineError(
              message: userMessage(error!),
              onRetry: onRender,
              onDismiss: onDismissError,
            )
          else if (state == 'failed')
            // A failed encode shows inline with retry instead of
            // reading as a stuck generating indicator.
            InlineError(
              message: 'The clip for ${status!.date} failed to render',
              onRetry: onRender,
            )
          else if (state == 'unavailable')
            InlineError(
              message: 'Video rendering is unavailable',
              onRetry: onRender,
            )
          else if (state == 'ready')
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  'Clip ready for ${status!.date}',
                  style: theme.textTheme.bodyMedium,
                ),
                const SizedBox(height: 8),
                ClipPlayer(clipUrl: status.url),
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: OutlinedButton.icon(
                    // The connect-and-load holds the request, so the
                    // pending state shows from the tap until the
                    // server answers and the button dispatches
                    // nothing while it runs.
                    onPressed: casting ? null : onCast,
                    icon: casting
                        ? const SizedBox(
                            width: 16,
                            height: 16,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.cast),
                    label: Text(casting ? 'Casting' : 'Cast clip'),
                  ),
                ),
              ],
            )
          else if (status != null)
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
                    state == 'encoding'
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
