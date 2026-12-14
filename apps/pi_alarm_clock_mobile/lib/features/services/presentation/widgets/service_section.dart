import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The services feature's card shell over the shared [SectionCard]:
/// service name, status line, last error, and an optional
/// connect/rediscover action. [child] renders below the header for
/// service content. A collapsed section keeps its status line; only
/// [child] hides.
class ServiceSection extends StatelessWidget {
  const ServiceSection({
    super.key,
    required this.icon,
    required this.title,
    required this.statusLabel,
    required this.connected,
    this.error,
    this.statusError,
    this.onRetryError,
    this.onDismissError,
    this.connectLabel,
    this.onConnect,
    this.child,
    this.onHeaderTap,
    this.isExpanded = true,
  });

  final IconData icon;
  final String title;
  final String statusLabel;
  final bool connected;

  /// The last caught error to show against the service — a load or
  /// control failure the screen maps to a friendly sentence.
  final Object? error;

  /// Server-reported status error text, shown only when there is no
  /// caught [error].
  final String? statusError;

  /// Retry for the failed load; null hides the Retry action.
  final VoidCallback? onRetryError;

  /// Clears the shown caught error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  final String? connectLabel;
  final VoidCallback? onConnect;

  final Widget? child;

  /// Collapses/expands the section's controls when tapped; null
  /// leaves the header inert.
  final VoidCallback? onHeaderTap;

  /// Whether the section's controls are visible.
  final bool isExpanded;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final statusColor = connected
        ? theme.colorScheme.primary
        : theme.colorScheme.onSurfaceVariant;

    return SectionCard(
      icon: icon,
      iconColor: statusColor,
      title: title,
      trailing: onConnect != null && connectLabel != null
          ? TextButton(onPressed: onConnect, child: Text(connectLabel!))
          : null,
      onHeaderTap: onHeaderTap,
      isExpanded: isExpanded,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            statusLabel,
            style: theme.textTheme.bodyMedium?.copyWith(color: statusColor),
          ),
          if (error != null) ...[
            const SizedBox(height: 4),
            InlineError(
              message: userMessage(error!),
              onRetry: onRetryError,
              onDismiss: onDismissError,
            ),
          ] else if (statusError != null) ...[
            const SizedBox(height: 4),
            Text(
              statusError!,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
          ],
          // The child stays in the tree while collapsed so the
          // section's state survives collapse; offstage children
          // are laid out and painted nowhere.
          if (child != null) Offstage(offstage: !isExpanded, child: child!),
        ],
      ),
    );
  }
}

/// Maps a service's availability to the label shown under its name.
/// A failed request or the service's own error outranks a stale or
/// missing status.
String serviceStatusLabel({
  required bool hasStatus,
  bool? connected,
  bool? available,
  required bool hasError,
  required bool isLoading,
}) {
  if (connected == true) return 'Connected';
  if (hasError) return 'Unavailable';
  if (!hasStatus) return isLoading ? 'Checking' : 'Unknown';
  if (available == true) return 'Available';
  return 'Not connected';
}
