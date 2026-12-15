import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The services screen's always-available stop control: one tap
/// stops every service through the same stop calls the alarm stop
/// control makes. Each failed service's error is reported without
/// hiding the others.
class StopAllControl extends StatelessWidget {
  const StopAllControl({
    super.key,
    required this.onStopAll,
    this.onRetry,
    this.isStopping = false,
    this.errors = const [],
    this.onDismissError,
  });

  final VoidCallback onStopAll;
  final bool isStopping;

  /// Re-runs the composed stop from the error's Retry action;
  /// defaults to [onStopAll]. The services screen passes the bare
  /// controller call so a retry does not re-ask the confirmation.
  final VoidCallback? onRetry;

  /// One entry per service whose stop call failed during the last
  /// composed stop-all: the service's label and the caught error.
  final List<({String label, Object error})> errors;

  /// Clears the stop-all failure at [index]; null hides the dismiss
  /// affordance.
  final void Function(int index)? onDismissError;

  @override
  Widget build(BuildContext context) {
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
              // Retry re-runs the composed stop; the failures it
              // clears are the ones the last run collected.
              for (final (index, failure) in errors.indexed)
                Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: InlineError(
                    message: '${failure.label}: ${userMessage(failure.error)}',
                    onRetry: onRetry ?? onStopAll,
                    onDismiss: onDismissError == null
                        ? null
                        : () => onDismissError!(index),
                  ),
                ),
            ],
          ],
        ),
      ),
    );
  }
}
