import 'package:flutter/material.dart';

/// The services screen's always-available stop control: one tap
/// stops every service through the same stop calls the alarm stop
/// control makes. Each failed service's error is reported without
/// hiding the others.
class StopAllControl extends StatelessWidget {
  const StopAllControl({
    super.key,
    required this.onStopAll,
    this.isStopping = false,
    this.errors = const [],
  });

  final VoidCallback onStopAll;
  final bool isStopping;
  final List<String> errors;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            FilledButton.icon(
              onPressed: isStopping ? null : onStopAll,
              icon: isStopping
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.stop),
              label: Text(isStopping ? 'Stopping…' : 'Stop all services'),
            ),
            if (errors.isNotEmpty) ...[
              const SizedBox(height: 12),
              for (final error in errors)
                Text(
                  error,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.error,
                  ),
                ),
            ],
          ],
        ),
      ),
    );
  }
}
