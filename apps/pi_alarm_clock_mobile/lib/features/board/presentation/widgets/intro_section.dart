import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/presentation/widgets/board_section.dart';

/// The timeline's intro lines with an edit action that replaces the
/// whole intro through a dialog.
class IntroSection extends StatelessWidget {
  const IntroSection({super.key, required this.intro, required this.onEdit});

  /// The acknowledged intro lines.
  final List<String> intro;

  final VoidCallback onEdit;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return BoardSection(
      icon: Icons.subtitles_outlined,
      title: 'Intro',
      trailing: TextButton(onPressed: onEdit, child: const Text('Edit')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (intro.isEmpty)
            Text(
              'No intro lines',
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            )
          else
            for (final line in intro)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 2),
                child: Text(line, style: theme.textTheme.bodyMedium),
              ),
        ],
      ),
    );
  }
}
