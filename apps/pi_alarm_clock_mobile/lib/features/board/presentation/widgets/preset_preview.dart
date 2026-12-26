import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_view_settings.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/view_groups.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/expandable_preview.dart';

/// A preset's step-through preview: one composition step at a time,
/// each showing its view's live-rendered board panel with the full
/// timing it plays with — duration and refresh, each from the
/// segment's stored override or the view's catalog default — plus a
/// step position indicator, navigable previous and next. The preview
/// only watches the composition; casting it to the paired Chromecast
/// happens solely through the explicit test-cast action
/// ([onTestCast]), never as a side effect of browsing.
class PresetPreview extends StatefulWidget {
  const PresetPreview({
    super.key,
    required this.preset,
    required this.viewPreviews,
    required this.views,
    this.onTestCast,
  });

  /// The preset whose composition steps through.
  final BoardPreset preset;

  /// Each view's preview URL, keyed by view name; a step whose view
  /// has no URL shows a neutral placeholder.
  final Map<String, String> viewPreviews;

  /// The catalog's per-view timing settings, keyed by view name; a
  /// step without a timing override labels itself with its view's
  /// entry here.
  final Map<String, BoardViewSettings> views;

  /// The explicit test-cast action: casts the preset to the paired
  /// Chromecast so it can be watched cycling between alarms. Null
  /// hides the action — browsing the preview never casts on its own.
  final VoidCallback? onTestCast;

  @override
  State<PresetPreview> createState() => _PresetPreviewState();
}

class _PresetPreviewState extends State<PresetPreview> {
  /// The step on show; starts at the composition's first step.
  int _step = 0;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final segments = widget.preset.segments;

    if (segments.isEmpty) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 24),
        child: Center(child: Text('This preset has no steps')),
      );
    }

    final segment = segments[_step];
    final timing = _timingLabel(segment);

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          // The board renders every panel at 1280x720, so the preview
          // box keeps that aspect and the whole panel shows.
          child: AspectRatio(aspectRatio: 16 / 9, child: _stepImage(segment)),
        ),
        const SizedBox(height: 12),
        Text(
          displayNameForView(segment.view),
          style: theme.textTheme.titleMedium,
        ),
        if (timing != null) ...[
          const SizedBox(height: 4),
          Text(
            timing,
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
        const SizedBox(height: 12),
        Text(
          'Step ${_step + 1} of ${segments.length}',
          textAlign: TextAlign.center,
          style: theme.textTheme.bodySmall?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
        const SizedBox(height: 8),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            TextButton.icon(
              onPressed: _step > 0 ? () => setState(() => _step--) : null,
              icon: const Icon(Icons.chevron_left),
              label: const Text('Previous'),
            ),
            TextButton.icon(
              onPressed: _step < segments.length - 1
                  ? () => setState(() => _step++)
                  : null,
              icon: const Icon(Icons.chevron_right),
              label: const Text('Next'),
            ),
          ],
        ),
        if (widget.onTestCast != null) ...[
          const SizedBox(height: 12),
          // The one deliberate cast affordance: browsing the preview
          // never casts, only this button does.
          FilledButton.icon(
            onPressed: widget.onTestCast,
            icon: const Icon(Icons.cast),
            label: const Text('Test on Chromecast'),
          ),
        ],
      ],
    );
  }

  /// The step's full timing: duration and refresh, each taken from
  /// the segment's stored override or falling back to the view's
  /// catalog default — so a step with only a duration override still
  /// shows the refresh it plays with. A panel with no refresh (the
  /// video panels) shows its duration alone; null when neither the
  /// segment nor the catalog knows the duration.
  String? _timingLabel(BoardPresetSegment segment) {
    final settings = _viewSettings(segment.view);
    final duration = segment.durationSeconds ?? settings?.durationSeconds;
    if (duration == null) return null;

    final refresh = segment.refreshSeconds ?? settings?.refreshSeconds;
    if (refresh == null || refresh <= 0) {
      return BoardPresetSegment.formatSeconds(duration);
    }

    return '${BoardPresetSegment.formatSeconds(duration)} '
        'every ${BoardPresetSegment.formatSeconds(refresh)}';
  }

  /// The catalog timing settings for [view], trying the stored name,
  /// its canonical name, and the panel's aliases — the server keys
  /// timing settings by canonical name, which a stored segment name
  /// may not match.
  BoardViewSettings? _viewSettings(String view) {
    for (final name in viewNameCandidates(view)) {
      final settings = widget.views[name];
      if (settings != null) return settings;
    }

    return null;
  }

  /// The step's live-rendered board panel, contained so the whole
  /// panel shows; a view with no preview URL, or one whose render
  /// fails to load, degrades to a neutral placeholder. A rendered
  /// panel opens the full-screen viewer on tap.
  Widget _stepImage(BoardPresetSegment segment) {
    final url = _previewUrl(segment.view);

    if (url == null) return _placeholder();

    return GestureDetector(
      onTap: () => showExpandablePreview(context, url: url),
      child: Image.network(
        url,
        fit: BoxFit.contain,
        errorBuilder: (context, error, stackTrace) => _placeholder(),
      ),
    );
  }

  /// The preview URL for [view], trying the stored name, its
  /// canonical name, and the panel's aliases — the server keys
  /// preview URLs by offered names, which a stored segment name
  /// may not match.
  String? _previewUrl(String view) {
    for (final name in viewNameCandidates(view)) {
      final url = widget.viewPreviews[name];
      if (url != null) return url;
    }

    return null;
  }

  Widget _placeholder() {
    final theme = Theme.of(context);

    return ColoredBox(
      color: theme.colorScheme.surfaceContainerHighest,
      child: Center(
        child: Icon(
          Icons.image_outlined,
          size: 32,
          color: theme.colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }
}

/// The preview dialog's content width: wide enough to read the board
/// panel, finite so the dialog's intrinsic-width pass stays stable
/// before the render loads; narrow screens clamp it down.
const _previewWidth = 480.0;

/// Shows [PresetPreview] for [preset] in a dialog titled with the
/// preset's name; the call completes once the preview is dismissed.
/// [onTestCast] fires from the preview's explicit test-cast action,
/// which dismisses the dialog first so the outcome — a confirmation
/// or an inline error — shows on the screen behind it.
Future<void> showPresetPreview(
  BuildContext context, {
  required BoardPreset preset,
  required Map<String, String> viewPreviews,
  required Map<String, BoardViewSettings> views,
  VoidCallback? onTestCast,
}) {
  return showDialog<void>(
    context: context,
    builder: (dialogContext) => AlertDialog(
      title: Text(preset.name),
      content: SizedBox(
        width: _previewWidth,
        child: PresetPreview(
          preset: preset,
          viewPreviews: viewPreviews,
          views: views,
          onTestCast: onTestCast == null
              ? null
              : () {
                  Navigator.of(dialogContext).pop();
                  onTestCast();
                },
        ),
      ),
    ),
  );
}
