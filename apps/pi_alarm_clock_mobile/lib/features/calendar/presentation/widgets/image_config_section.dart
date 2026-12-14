import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/calendar/presentation/widgets/calendar_section.dart';

/// The advent image directory the content is drawn from, with an
/// edit action that replaces it through a dialog.
class ImageConfigSection extends StatelessWidget {
  const ImageConfigSection({
    super.key,
    required this.adventImages,
    required this.onEdit,
  });

  /// The acknowledged advent image directory.
  final String adventImages;

  final VoidCallback onEdit;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return CalendarSection(
      icon: Icons.image_outlined,
      title: 'Images',
      trailing: TextButton(onPressed: onEdit, child: const Text('Edit')),
      child: Text(adventImages, style: theme.textTheme.bodyMedium),
    );
  }
}
