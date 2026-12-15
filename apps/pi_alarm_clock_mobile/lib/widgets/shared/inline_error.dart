import 'package:flutter/material.dart';

/// One inline error line: the message, an optional Retry action, and
/// an optional dismiss affordance.
class InlineError extends StatelessWidget {
  const InlineError({
    super.key,
    required this.message,
    this.onRetry,
    this.onDismiss,
  });

  final String message;

  /// When non-null, shows a Retry action that dispatches it.
  final VoidCallback? onRetry;

  /// When non-null, shows a dismiss affordance that dispatches it.
  final VoidCallback? onDismiss;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    return Row(
      children: [
        Icon(Icons.error_outline, size: 18, color: colors.error),
        const SizedBox(width: 8),
        Expanded(
          child: Text(
            message,
            style: theme.textTheme.bodySmall?.copyWith(color: colors.error),
          ),
        ),
        if (onRetry != null)
          TextButton(onPressed: onRetry, child: const Text('Retry')),
        if (onDismiss != null)
          IconButton(
            onPressed: onDismiss,
            icon: const Icon(Icons.close, size: 18),
            tooltip: 'Dismiss',
            // The explicit constraint keeps the small icon's tap
            // target at the 48dp minimum.
            constraints: const BoxConstraints(minWidth: 48, minHeight: 48),
          ),
      ],
    );
  }
}
